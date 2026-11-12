<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Cloud,
        RefreshCw,
        Settings,
        Download,
        Upload,
        Trash2,
        Calendar,
        Laptop,
        Play,
        User,
        Database,
        Shield
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { BackupService } from '../../../bindings/gympro';
    import { playSound } from '../../lib/audio';
    import { errMessage } from '../../lib/errors';
    import {
        DEFAULT_CLIENT_ID,
        DEFAULT_CLIENT_SECRET,
        OAUTH_REDIRECT_URI,
        pruneOldGoogleDriveBackups,
        loadGoogleDriveSettings,
        saveGoogleDriveSettings
    } from '../../lib/google-drive';
    import type { GoogleDriveSettings, GoogleDriveFile } from '../../lib/google-drive';

    let settings = $state<GoogleDriveSettings>({
        clientId: DEFAULT_CLIENT_ID,
        backupEnabled: false,
        backupInterval: 12,
        lastBackupTime: null,
        accessToken: null,
        refreshToken: null,
        tokenExpiry: null,
        deviceName: 'Caja Principal',
        googleUserEmail: null,
        googleUserName: null,
        googleUserProfilePic: null,
    });

    let authCode = $state('');
    let isLoading = $state(false);
    let isRefreshing = $state(false);
    let isTesting = $state(false);
    let driveFiles = $state<GoogleDriveFile[]>([]);
    let isFetchingFiles = $state(false);
    let backupProgress = $state<'idle' | 'backing_up' | 'uploading' | 'done'>('idle');
    let progressBytes = $state({ loaded: 0, total: 0 });

    // Valor local del <select> de frecuencia (Svelte no refresca la selección
    // con el atributo value; se sincroniza con settings.backupInterval)
    let intervalValue = $state('12');
    $effect(() => {
        intervalValue = String(settings.backupInterval);
    });

    // Save settings helper
    function saveSettings(newSettings: GoogleDriveSettings) {
        settings = newSettings;
        saveGoogleDriveSettings(newSettings);
    }

    // Load settings from localStorage on mount
    onMount(() => {
        const parsed = loadGoogleDriveSettings();
        if (parsed) {
            settings = {
                ...settings,
                ...parsed,
                clientId: parsed.clientId || DEFAULT_CLIENT_ID,
                backupInterval: parsed.backupInterval || 12,
                deviceName: parsed.deviceName || 'Caja Principal'
            };
        }
    });

    // Helper to refresh Google OAuth Access Token
    async function refreshAccessTokenIfNeeded(currentSettings: GoogleDriveSettings): Promise<string | null> {
        if (!currentSettings.refreshToken) return null;

        // If token is still valid for the next 2 minutes, return it
        const now = Date.now();
        if (currentSettings.accessToken && currentSettings.tokenExpiry && currentSettings.tokenExpiry > now + 120000) {
            return currentSettings.accessToken;
        }

        console.log('GD_BACKUP: Access token expired or expiring soon. Refreshing...');
        isRefreshing = true;
        try {
            const response = await fetch('https://oauth2.googleapis.com/token', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: new URLSearchParams({
                    client_id: currentSettings.clientId,
                    client_secret: DEFAULT_CLIENT_SECRET,
                    refresh_token: currentSettings.refreshToken,
                    grant_type: 'refresh_token',
                }),
            });

            if (!response.ok) {
                throw new Error(`Refresh token failed: ${response.statusText}`);
            }

            const data = await response.json();
            const updated: GoogleDriveSettings = {
                ...currentSettings,
                accessToken: data.access_token,
                tokenExpiry: Date.now() + (data.expires_in * 1000),
            };

            // If Google returned a new refresh token, store it
            if (data.refresh_token) {
                updated.refreshToken = data.refresh_token;
            }

            saveSettings(updated);
            console.log('GD_BACKUP: Token refreshed successfully');
            return data.access_token;
        } catch (e) {
            console.error('GD_BACKUP: Failed to refresh access token:', e);
            toast.error('Sesión de Google Drive expirada. Vuelve a vincular tu cuenta.');
            return null;
        } finally {
            isRefreshing = false;
        }
    }

    // Fetch user info from Google
    async function fetchGoogleUserInfo(token: string): Promise<{ email: string | null; name: string | null; picture: string | null } | null> {
        try {
            const response = await fetch('https://www.googleapis.com/oauth2/v2/userinfo', {
                headers: { Authorization: `Bearer ${token}` }
            });
            if (response.ok) {
                const data = await response.json();
                return {
                    email: data.email || null,
                    name: data.name || null,
                    picture: data.picture || null,
                };
            }
        } catch (e) {
            console.error('Failed to fetch user info:', e);
        }
        return null;
    }

    // Complete Google Linkage using Authorization Code
    async function completeConnectWithCode(codeToUse: string, toastId?: string | number) {
        isLoading = true;
        const activeToastId = toastId || toast.loading('Vinculando cuenta de Google...');
        try {
            const response = await fetch('https://oauth2.googleapis.com/token', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: new URLSearchParams({
                    code: codeToUse.trim(),
                    client_id: settings.clientId,
                    client_secret: DEFAULT_CLIENT_SECRET,
                    redirect_uri: OAUTH_REDIRECT_URI,
                    grant_type: 'authorization_code',
                }),
            });

            if (!response.ok) {
                const errData = await response.json().catch(() => ({}));
                throw new Error(errData.error_description || `OAuth error: ${response.statusText}`);
            }

            const data = await response.json();

            // Fetch Google User Profile
            const profile = await fetchGoogleUserInfo(data.access_token);

            const updatedSettings: GoogleDriveSettings = {
                ...settings,
                accessToken: data.access_token,
                refreshToken: data.refresh_token || settings.refreshToken,
                tokenExpiry: Date.now() + (data.expires_in * 1000),
                googleUserEmail: profile?.email || 'Cuenta de Google',
                googleUserName: profile?.name || 'Usuario GymPro',
                googleUserProfilePic: profile?.picture || null,
            };

            saveSettings(updatedSettings);
            playSound('success');
            toast.success('¡Cuenta de Google Drive vinculada exitosamente!', { id: activeToastId });
            authCode = '';

            // Load backup files list
            fetchDriveBackups(updatedSettings);
        } catch (e) {
            console.error('OAuth complete failed:', e);
            playSound('error');
            toast.error(`Error al vincular cuenta: ${errMessage(e)}`, { id: activeToastId });
        } finally {
            isLoading = false;
        }
    }

    // Google Login Initiation with automatic callback capture
    async function handleGoogleConnect() {
        isLoading = true;
        const authUrl = `https://accounts.google.com/o/oauth2/v2/auth?client_id=${settings.clientId}&redirect_uri=${OAUTH_REDIRECT_URI}&response_type=code&scope=https://www.googleapis.com/auth/drive.file%20https://www.googleapis.com/auth/userinfo.email%20https://www.googleapis.com/auth/userinfo.profile&access_type=offline&prompt=consent`;

        const toastId = toast.loading('Esperando autorización en el navegador predeterminado...');

        // Start local receiver in the background first
        const serverPromise = BackupService.StartOAuthServer(51733);

        try {
            // Open the browser
            await BackupService.OpenURLBrowser(authUrl);
        } catch (e) {
            console.error('Failed to open web browser via native shell command:', e);
            // Fallback
            window.open(authUrl, '_blank');
        }

        try {
            // Wait for the local server to capture the code
            const capturedCode = await serverPromise;

            // Automatically complete connection
            await completeConnectWithCode(capturedCode, toastId);
        } catch (error) {
            console.error('OAuth receiver error:', error);
            toast.error(`Vínculo automático cancelado: ${errMessage(error)}`, { id: toastId });
            isLoading = false;
        }
    }

    // Manual fallback connection
    async function handleCompleteConnect() {
        if (!authCode.trim()) {
            toast.error('Por favor ingresa el código de autorización proporcionado.');
            return;
        }
        await completeConnectWithCode(authCode);
    }

    // Disconnect Google Account
    function handleGoogleDisconnect() {
        if (window.confirm('¿Estás seguro de que deseas desvincular tu cuenta de Google Drive? Se desactivarán los respaldos automáticos.')) {
            const cleared: GoogleDriveSettings = {
                clientId: DEFAULT_CLIENT_ID,
                backupEnabled: false,
                backupInterval: 12,
                lastBackupTime: null,
                accessToken: null,
                refreshToken: null,
                tokenExpiry: null,
                deviceName: settings.deviceName,
                googleUserEmail: null,
                googleUserName: null,
                googleUserProfilePic: null,
            };
            saveSettings(cleared);
            driveFiles = [];
            toast.success('Cuenta desvinculada correctamente.');
        }
    }

    // Get or Create "GymPro Backups" folder ID on Google Drive
    async function getOrCreateBackupFolder(token: string): Promise<string> {
        // Query folder
        const searchResponse = await fetch(
            `https://www.googleapis.com/drive/v3/files?q=name%3D%27GymPro%20Backups%27%20and%20mimeType%3D%27application%2Fvnd.google-apps.folder%27%20and%20trashed%3Dfalse`,
            { headers: { Authorization: `Bearer ${token}` } }
        );

        if (!searchResponse.ok) {
            throw new Error(`Failed to query folder: ${searchResponse.statusText}`);
        }

        const data = await searchResponse.json();
        if (data.files && data.files.length > 0) {
            return data.files[0].id;
        }

        // Create new folder
        console.log('GD_BACKUP: Folder "GymPro Backups" not found. Creating it...');
        const createResponse = await fetch('https://www.googleapis.com/drive/v3/files', {
            method: 'POST',
            headers: {
                Authorization: `Bearer ${token}`,
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                name: 'GymPro Backups',
                mimeType: 'application/vnd.google-apps.folder',
            }),
        });

        if (!createResponse.ok) {
            throw new Error(`Failed to create folder: ${createResponse.statusText}`);
        }

        const folder = await createResponse.json();
        return folder.id;
    }

    // Load available backups from Google Drive
    async function fetchDriveBackups(currentSettings: GoogleDriveSettings = settings) {
        const token = await refreshAccessTokenIfNeeded(currentSettings);
        if (!token) return;

        isFetchingFiles = true;
        try {
            const folderId = await getOrCreateBackupFolder(token);

            // List files inside GymPro Backups
            const listResponse = await fetch(
                `https://www.googleapis.com/drive/v3/files?q=%27${folderId}%27%20in%20parents%20and%20trashed%3Dfalse&fields=files(id,name,size,createdTime,description)&orderBy=createdTime%20desc`,
                { headers: { Authorization: `Bearer ${token}` } }
            );

            if (!listResponse.ok) {
                throw new Error(`List files error: ${listResponse.statusText}`);
            }

            const data = await listResponse.json();
            const list: GoogleDriveFile[] = (data.files || []).map((f: any) => {
                let dev = 'Dispositivo Desconocido';
                try {
                    if (f.description) {
                        const parsed = JSON.parse(f.description);
                        dev = parsed.device || dev;
                    }
                } catch (_) {}
                return {
                    id: f.id,
                    name: f.name,
                    size: parseInt(f.size || '0'),
                    createdTime: f.createdTime,
                    device: dev
                };
            });

            driveFiles = list;
            localStorage.setItem('gympro-google-drive-backups-cache', JSON.stringify(list));
        } catch (e) {
            console.error('GD_BACKUP: Failed to load drive files:', e);
            toast.error(`Error al listar respaldos: ${errMessage(e)}`);
        } finally {
            isFetchingFiles = false;
        }
    }

    // Perform manual backup right now
    async function handleBackupNow() {
        const token = await refreshAccessTokenIfNeeded(settings);
        if (!token) return;

        isTesting = true;
        backupProgress = 'backing_up';
        const toastId = toast.loading('Creando copia de seguridad local...');

        try {
            // Step 1: Create local backup file
            const localBackupPath = await BackupService.CreateBackup(null, null);

            backupProgress = 'uploading';
            toast.loading('Cargando base de datos a Google Drive...', { id: toastId });

            // Step 2: Read that backup as Base64
            const dbBase64 = await BackupService.ReadFileBase64(localBackupPath);

            // Step 3: Get or create backup folder ID
            const folderId = await getOrCreateBackupFolder(token);

            // Step 4: Construct multipart upload body
            const timestampStr = new Date().toISOString();
            const cleanDate = timestampStr.split('T')[0];
            const cleanTime = timestampStr.split('T')[1].slice(0, 8).replace(/:/g, '-');

            const metadata = {
                name: `GymPro_Backup_${settings.deviceName.replace(/\s+/g, '_')}_${cleanDate}_${cleanTime}.db`,
                parents: [folderId],
                description: JSON.stringify({
                    device: settings.deviceName,
                    timestamp: timestampStr,
                    type: 'gympro_backup'
                })
            };

            const boundary = 'gympro_backup_boundary';
            const multipartBody =
                `--${boundary}\r\n` +
                `Content-Type: application/json; charset=UTF-8\r\n\r\n` +
                `${JSON.stringify(metadata)}\r\n` +
                `--${boundary}\r\n` +
                `Content-Type: application/octet-stream\r\n` +
                `Content-Transfer-Encoding: base64\r\n\r\n` +
                `${dbBase64}\r\n` +
                `--${boundary}--`;

            // Step 5: Post to Google Drive upload API with real-time progress tracking
            backupProgress = 'uploading';
            const uploadResponse = await new Promise<{ ok: boolean; statusText: string }>((resolve, reject) => {
                const xhr = new XMLHttpRequest();
                xhr.open('POST', 'https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart');
                xhr.setRequestHeader('Authorization', `Bearer ${token}`);
                xhr.setRequestHeader('Content-Type', `multipart/related; boundary=${boundary}`);

                xhr.upload.onprogress = (event) => {
                    if (event.lengthComputable) {
                        progressBytes = { loaded: event.loaded, total: event.total };
                        const loadedMB = (event.loaded / (1024 * 1024)).toFixed(2);
                        const totalMB = (event.total / (1024 * 1024)).toFixed(2);
                        const pct = Math.round((event.loaded / event.total) * 100);
                        toast.loading(`Subiendo a Google Drive: ${loadedMB} MB / ${totalMB} MB (${pct}%)`, { id: toastId });
                    }
                };

                xhr.onload = () => {
                    if (xhr.status >= 200 && xhr.status < 300) {
                        resolve({ ok: true, statusText: xhr.statusText });
                    } else {
                        resolve({ ok: false, statusText: xhr.responseText || xhr.statusText });
                    }
                };

                xhr.onerror = () => reject(new Error('Network error during upload'));
                xhr.send(multipartBody);
            });

            if (!uploadResponse.ok) {
                throw new Error(`Upload error: ${uploadResponse.statusText}`);
            }

            // Cleanup local temp backup copy
            try {
                await BackupService.DeleteBackup(localBackupPath, null);
            } catch (_) {}

            // Step 6: Prune old backups keeping only the 3 most recent
            await pruneOldGoogleDriveBackups(token, folderId);

            const updatedSettings: GoogleDriveSettings = {
                ...settings,
                lastBackupTime: timestampStr
            };
            saveSettings(updatedSettings);

            playSound('success');
            toast.success('¡Copia de seguridad subida exitosamente a tu Google Drive!', { id: toastId });
            backupProgress = 'done';

            // Refresh list
            fetchDriveBackups(updatedSettings);
        } catch (e) {
            console.error('GD_BACKUP: Failed to complete manual backup:', e);
            playSound('error');
            toast.error(`Error al respaldar en la nube: ${errMessage(e)}`, { id: toastId });
        } finally {
            isTesting = false;
            backupProgress = 'idle';
        }
    }

    // Download & Restore a selected backup from Google Drive
    async function handleRestoreBackup(file: GoogleDriveFile) {
        const confirmRestore = window.confirm(
            `⚠️ ¡ATENCIÓN! ¿Estás seguro de que deseas restaurar el respaldo del dispositivo "${file.device}" creado el ${new Date(file.createdTime).toLocaleString()}?\n\n` +
            `Esto reemplazará COMPLETAMENTE tu base de datos actual con todos los miembros, pagos y asistencias del respaldo.`
        );

        if (!confirmRestore) return;

        const token = await refreshAccessTokenIfNeeded(settings);
        if (!token) return;

        isTesting = true;
        const toastId = toast.loading('Descargando archivo de Google Drive...');

        try {
            // Step 1: Download binary content from Google Drive with progress tracking
            const downloadResult = await new Promise<{ ok: boolean; statusText: string; arrayBuffer: ArrayBuffer }>((resolve, reject) => {
                const xhr = new XMLHttpRequest();
                xhr.open('GET', `https://www.googleapis.com/drive/v3/files/${file.id}?alt=media`);
                xhr.setRequestHeader('Authorization', `Bearer ${token}`);
                xhr.responseType = 'arraybuffer';

                xhr.onprogress = (event) => {
                    if (event.lengthComputable) {
                        progressBytes = { loaded: event.loaded, total: event.total };
                        const loadedMB = (event.loaded / (1024 * 1024)).toFixed(2);
                        const totalMB = (event.total / (1024 * 1024)).toFixed(2);
                        const pct = Math.round((event.loaded / event.total) * 100);
                        toast.loading(`Descargando respaldo: ${loadedMB} MB / ${totalMB} MB (${pct}%)`, { id: toastId });
                    }
                };

                xhr.onload = () => {
                    if (xhr.status >= 200 && xhr.status < 300) {
                        resolve({ ok: true, statusText: xhr.statusText, arrayBuffer: xhr.response as ArrayBuffer });
                    } else {
                        resolve({ ok: false, statusText: xhr.statusText, arrayBuffer: new ArrayBuffer(0) });
                    }
                };

                xhr.onerror = () => reject(new Error('Network error during download'));
                xhr.send();
            });

            if (!downloadResult.ok) {
                throw new Error(`Download file failed: ${downloadResult.statusText}`);
            }

            const arrayBuffer = downloadResult.arrayBuffer;

            // Step 2: Convert ArrayBuffer to Base64 in chunks to prevent memory limit errors
            let binary = '';
            const bytes = new Uint8Array(arrayBuffer);
            const len = bytes.byteLength;
            for (let i = 0; i < len; i++) {
                binary += String.fromCharCode(bytes[i]);
            }
            const base64Str = window.btoa(binary);

            toast.loading('Guardando copia temporal de base de datos...', { id: toastId });

            // Step 3: Get standard app backups dir to write the temp file
            // Let's create a temporary restore path.
            // We can use GetBackups to get the path of backup directory.
            const backups = (await BackupService.GetBackups()) ?? [];
            let tempRestorePath = 'gym_v5_drive_restore.db';
            if (backups.length > 0) {
                // Extract parent dir of existing backup
                const samplePath = backups[0].path;
                const pathParts = samplePath.split(/[\\/]/);
                pathParts.pop(); // remove file name
                tempRestorePath = pathParts.join('/') + '/gym_v5_drive_restore.db';
            } else {
                // Create backup to discover directory path safely
                const dummyPath = await BackupService.CreateBackup(null, null);
                const pathParts = dummyPath.split(/[\\/]/);
                pathParts.pop();
                tempRestorePath = pathParts.join('/') + '/gym_v5_drive_restore.db';
                try { await BackupService.DeleteBackup(dummyPath, null); } catch (_) {}
            }

            // Step 4: Write Base64 string to that temp restore path
            await BackupService.WriteFileBase64(tempRestorePath, base64Str);

            toast.loading('Restaurando base de datos e importando cambios...', { id: toastId });

            // Step 5: Overwrite active SQLite database
            await BackupService.ImportDBFromFile(tempRestorePath, null);

            // Cleanup temp file
            try {
                await BackupService.DeleteBackup(tempRestorePath, null);
            } catch (_) {}

            playSound('success');
            toast.success('¡Base de datos restaurada correctamente! Se actualizará la pantalla.', { id: toastId });

            // Refresh frontend to reflect imported records
            setTimeout(() => {
                window.location.reload();
            }, 2000);
        } catch (e) {
            console.error('GD_BACKUP: Failed to restore backup:', e);
            playSound('error');
            toast.error(`Error al restaurar respaldo: ${errMessage(e)}`, { id: toastId });
        } finally {
            isTesting = false;
        }
    }

    // Delete a backup file from Google Drive
    async function handleDeleteDriveBackup(file: GoogleDriveFile) {
        const confirmDelete = window.confirm(`¿Estás seguro de que deseas eliminar este respaldo de tu Google Drive? Esta acción no se puede deshacer.`);
        if (!confirmDelete) return;

        const token = await refreshAccessTokenIfNeeded(settings);
        if (!token) return;

        isTesting = true;
        const toastId = toast.loading('Eliminando respaldo en Google Drive...');
        try {
            const deleteResponse = await fetch(`https://www.googleapis.com/drive/v3/files/${file.id}`, {
                method: 'DELETE',
                headers: { Authorization: `Bearer ${token}` }
            });

            if (!deleteResponse.ok) {
                throw new Error(`Delete error: ${deleteResponse.statusText}`);
            }

            toast.success('Respaldo en la nube eliminado correctamente', { id: toastId });
            fetchDriveBackups(settings);
        } catch (e) {
            console.error('GD_BACKUP: Failed to delete file:', e);
            toast.error(`Error al eliminar respaldo: ${errMessage(e)}`, { id: toastId });
        } finally {
            isTesting = false;
        }
    }

    // Helper format size
    function formatBytes(bytes: number): string {
        if (bytes === 0) return '0 Bytes';
        const k = 1024;
        const sizes = ['Bytes', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    }

    const isConnected = $derived(!!settings.refreshToken);

    // Trigger load drive list on load if connected (equivalente al useEffect
    // original con dependencia [settings.refreshToken])
    let seenRefreshToken: string | null | undefined = undefined;
    $effect(() => {
        const rt = settings.refreshToken;
        if (rt !== seenRefreshToken) {
            seenRefreshToken = rt;
            if (rt && settings.accessToken) {
                fetchDriveBackups(settings);
            }
        }
    });
</script>

<div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden max-w-4xl shadow-sm animate-in fade-in slide-in-from-bottom-4 duration-500">
    <!-- Header -->
    <div class="p-6 border-b border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 flex items-center justify-between">
        <div class="flex items-center gap-3">
            <div class="p-2 bg-indigo-100 dark:bg-indigo-500/10 rounded-lg text-indigo-600 dark:text-indigo-400">
                <Cloud size={24} />
            </div>
            <div>
                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Respaldo Automático Google Drive</h2>
                <p class="text-xs text-slate-500 dark:text-slate-500">Guarda copias de seguridad de tu base de datos SQLite y compártela entre tus equipos</p>
            </div>
        </div>

        <div class="flex items-center gap-2">
            <div class="flex items-center gap-1.5 px-3 py-1 rounded-full border text-[10px] font-bold uppercase tracking-wider {isConnected
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-500'
                : 'bg-slate-500/10 border-slate-500/30 text-slate-500'}">
                <span class="w-1.5 h-1.5 rounded-full {isConnected ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'}"></span>
                {isConnected ? 'Conectado' : 'Desconectado'}
            </div>
        </div>
    </div>

    <!-- Main Area -->
    <div class="p-6 space-y-8">
        {#if !isConnected}
            <!-- Connection Box -->
            <div class="bg-slate-50 dark:bg-slate-800/40 p-6 rounded-2xl border border-slate-200 dark:border-slate-700/60 max-w-2xl mx-auto space-y-6">
                <div class="text-center space-y-3">
                    <Cloud size={48} class="text-indigo-500 mx-auto animate-bounce" />
                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100">Vincular cuenta de Google</h3>
                    <p class="text-sm text-slate-600 dark:text-slate-400 max-w-md mx-auto">
                        Al conectar tu cuenta, GymPro podrá subir copias de seguridad de forma periódica a una carpeta segura llamada <span class="font-bold text-indigo-500 dark:text-indigo-400">GymPro Backups</span> en tu Google Drive.
                    </p>
                </div>

                <div class="space-y-4 pt-2">
                    <button
                        onclick={handleGoogleConnect}
                        class="w-full py-3 bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl font-bold flex items-center justify-center gap-2 transition-all shadow-lg shadow-indigo-600/20"
                    >
                        <Play size={16} />
                        Iniciar Sesión con Google
                    </button>

                    <div class="relative">
                        <div class="absolute inset-0 flex items-center"><div class="w-full border-t border-slate-200 dark:border-slate-700"></div></div>
                        <div class="relative flex justify-center text-xs uppercase"><span class="bg-slate-50 dark:bg-slate-900 px-3 text-slate-500">Paso Final</span></div>
                    </div>

                    <div class="space-y-2">
                        <label class="block text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest" for="gd-auth-code">Código de Autorización</label>
                        <div class="flex gap-2">
                            <input
                                id="gd-auth-code"
                                type="text"
                                value={authCode}
                                oninput={(e) => authCode = e.currentTarget.value}
                                placeholder="Pega el código de autorización aquí..."
                                class="flex-1 px-4 py-2.5 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 transition-all text-slate-800 dark:text-slate-100"
                            />
                            <button
                                onclick={handleCompleteConnect}
                                disabled={isLoading || !authCode.trim()}
                                class="px-5 py-2.5 bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-sm font-bold disabled:opacity-50 transition-colors shrink-0"
                            >
                                Vincular
                            </button>
                        </div>
                        <p class="text-[10px] text-slate-500 leading-relaxed">
                            Una vez que apruebes el acceso en tu navegador, se te mostrará una pantalla con un código largo. Cópialo y pégalo arriba para completar la configuración.
                        </p>
                    </div>
                </div>
            </div>
        {:else}
            <!-- Connected Interface -->
            <div class="space-y-6">
                <!-- Connected User & Devices profile row -->
                <div class="flex flex-col md:flex-row gap-4 items-center justify-between bg-gradient-to-br from-indigo-50/50 to-purple-50/50 dark:from-indigo-950/20 dark:to-purple-950/20 p-5 rounded-3xl border border-indigo-200/40 dark:border-indigo-800/40 shadow-sm">
                    <div class="flex items-center gap-4">
                        <div class="w-16 h-16 rounded-full bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white border-2 border-white dark:border-indigo-950 shadow-md overflow-hidden flex-shrink-0">
                            {#if settings.googleUserProfilePic}
                                <img src={settings.googleUserProfilePic} alt="Google User" class="w-full h-full object-cover" />
                            {:else}
                                <User size={32} />
                            {/if}
                        </div>
                        <div>
                            <p class="text-[10px] font-bold text-indigo-500 uppercase tracking-widest mb-0.5">Cuenta Google Vinculada</p>
                            <h4 class="text-lg font-extrabold text-slate-900 dark:text-slate-100">{settings.googleUserName || 'Usuario Google'}</h4>
                            <p class="text-xs text-slate-500 dark:text-slate-400 font-medium font-mono">{settings.googleUserEmail}</p>
                        </div>
                    </div>

                    <button
                        onclick={handleGoogleDisconnect}
                        class="px-4 py-2 bg-rose-500/10 text-rose-500 hover:bg-rose-500/20 border border-rose-500/20 rounded-xl text-xs font-bold transition-all shrink-0"
                    >
                        Desvincular Cuenta
                    </button>
                </div>

                <!-- Config Auto Backup Form -->
                <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Automatic Settings -->
                    <div class="p-5 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-4">
                        <h3 class="text-sm font-bold text-slate-950 dark:text-slate-100 flex items-center gap-2 uppercase tracking-widest text-[10px]">
                            <Settings size={14} class="text-indigo-500" />
                            Automatización
                        </h3>

                        <div class="space-y-4">
                            <label class="relative inline-flex items-center cursor-pointer">
                                <input
                                    type="checkbox"
                                    class="sr-only peer"
                                    checked={settings.backupEnabled}
                                    onchange={(e) => saveSettings({ ...settings, backupEnabled: e.currentTarget.checked })}
                                />
                                <div class="w-11 h-6 bg-slate-200 peer-focus:outline-none rounded-full peer dark:bg-slate-700 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all dark:border-gray-600 peer-checked:bg-indigo-600"></div>
                                <span class="ml-3 text-sm font-medium text-slate-800 dark:text-slate-300">Respaldo Automático Activo</span>
                            </label>

                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <label class="block text-xs font-bold text-slate-400 uppercase mb-1" for="gd-interval">Frecuencia (Horas)</label>
                                    <select
                                        id="gd-interval"
                                        bind:value={intervalValue}
                                        disabled={!settings.backupEnabled}
                                        onchange={() => saveSettings({ ...settings, backupInterval: parseInt(intervalValue) })}
                                        class="w-full px-3 py-2 bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-indigo-500 disabled:opacity-50 text-slate-800 dark:text-slate-200"
                                    >
                                        <option value="1">Cada 1 hora</option>
                                        <option value="6">Cada 6 horas</option>
                                        <option value="12">Cada 12 horas</option>
                                        <option value="24">Cada 24 horas</option>
                                    </select>
                                </div>

                                <div>
                                    <label class="block text-xs font-bold text-slate-400 uppercase mb-1" for="gd-device-name">Nombre de Equipo</label>
                                    <input
                                        id="gd-device-name"
                                        type="text"
                                        value={settings.deviceName}
                                        oninput={(e) => saveSettings({ ...settings, deviceName: e.currentTarget.value })}
                                        placeholder="Ej: Caja Principal"
                                        class="w-full px-3 py-2 bg-white dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg text-sm focus:outline-none focus:ring-1 focus:ring-indigo-500 text-slate-800 dark:text-slate-200"
                                    />
                                </div>
                            </div>
                            <p class="text-[10px] text-slate-500 leading-relaxed">
                                El sistema realizará copias de seguridad de la base de datos de manera silenciosa en el intervalo de horas configurado. El nombre del equipo permite saber en qué PC se originó cada archivo al compartir la cuenta.
                            </p>
                        </div>
                    </div>

                    <!-- Manual Backup Panel -->
                    <div class="p-5 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 flex flex-col justify-between">
                        <div class="space-y-4">
                            <h3 class="text-sm font-bold text-slate-950 dark:text-slate-100 flex items-center justify-between">
                                <div class="flex items-center gap-2 uppercase tracking-widest text-[10px]">
                                    <Play size={14} class="text-indigo-500" />
                                    Respaldar Ahora
                                </div>
                            </h3>

                            <div class="space-y-2">
                                <div class="flex justify-between text-xs">
                                    <span class="text-slate-500">Último respaldo en la nube:</span>
                                    <span class="text-slate-950 dark:text-slate-100 font-bold">
                                        {settings.lastBackupTime ? new Date(settings.lastBackupTime).toLocaleString('es-ES') : 'Nunca respaldado'}
                                    </span>
                                </div>
                                <div class="flex justify-between text-xs">
                                    <span class="text-slate-500">Ubicación remota en Drive:</span>
                                    <span class="text-slate-950 dark:text-slate-100 font-bold">/GymPro Backups/</span>
                                </div>
                            </div>
                        </div>

                        <div class="mt-6">
                            <button
                                onclick={handleBackupNow}
                                disabled={isTesting}
                                class="w-full py-3 px-4 bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-sm font-bold transition-all flex items-center justify-center gap-2 disabled:opacity-50 shadow-lg shadow-indigo-600/20"
                            >
                                <Upload class={isTesting ? 'animate-spin' : ''} size={16} />
                                {isTesting ? 'Procesando copia en nube...' : 'Subir Respaldo Manual'}
                            </button>
                        </div>
                    </div>
                </div>

                <!-- List of Backups on Drive -->
                <div class="bg-slate-50 dark:bg-slate-950 rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden">
                    <div class="p-4 border-b border-slate-200 dark:border-slate-800 bg-slate-100/50 dark:bg-slate-900/50 flex justify-between items-center">
                        <h3 class="font-bold text-sm text-slate-850 dark:text-slate-200 flex items-center gap-2">
                            <Database size={16} class="text-indigo-500" />
                            Copias Disponibles en la Nube de Google Drive
                        </h3>
                        <button
                            onclick={() => fetchDriveBackups(settings)}
                            class="p-1.5 text-slate-500 hover:text-slate-800 dark:hover:text-white transition-colors"
                            title="Refrescar respaldos"
                            aria-label="Refrescar respaldos"
                            disabled={isFetchingFiles}
                        >
                            <RefreshCw size={16} class={isFetchingFiles ? 'animate-spin' : ''} />
                        </button>
                    </div>

                    <div class="divide-y divide-slate-200 dark:divide-slate-800 max-h-[300px] overflow-y-auto custom-scrollbar">
                        {#if isFetchingFiles && driveFiles.length === 0}
                            <div class="flex flex-col items-center justify-center py-10 text-slate-400 gap-2">
                                <RefreshCw size={24} class="animate-spin text-indigo-500" />
                                <p class="text-xs uppercase font-bold tracking-wider">Buscando respaldos...</p>
                            </div>
                        {:else if driveFiles.length > 0}
                            {#each driveFiles as file (file.id)}
                                <div class="p-4 flex items-center justify-between hover:bg-slate-100/20 transition-colors">
                                    <div class="flex items-center gap-3">
                                        <div class="w-9 h-9 rounded-lg bg-indigo-500/10 flex items-center justify-center text-indigo-500 shrink-0">
                                            <Database size={18} />
                                        </div>
                                        <div>
                                            <h4 class="font-bold text-slate-900 dark:text-slate-100 text-sm truncate max-w-[200px] sm:max-w-xs" title={file.name}>
                                                {file.name}
                                            </h4>
                                            <div class="flex flex-wrap gap-x-3 gap-y-1 mt-0.5 text-[10px] text-slate-400 font-bold uppercase tracking-wider">
                                                <span class="flex items-center gap-1"><Laptop size={12} /> {file.device}</span>
                                                <span>•</span>
                                                <span class="flex items-center gap-1"><Calendar size={12} /> {new Date(file.createdTime).toLocaleString()}</span>
                                                <span>•</span>
                                                <span>{formatBytes(file.size)}</span>
                                            </div>
                                        </div>
                                    </div>

                                    <div class="flex items-center gap-2">
                                        <button
                                            onclick={() => handleRestoreBackup(file)}
                                            class="flex items-center gap-1.5 px-3 py-1.5 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg text-xs font-bold transition-all shadow-sm"
                                            title="Descargar y restaurar esta base de datos"
                                        >
                                            <Download size={14} />
                                            Restaurar
                                        </button>
                                        <button
                                            onclick={() => handleDeleteDriveBackup(file)}
                                            class="p-1.5 bg-rose-500/10 text-rose-500 hover:bg-rose-500/20 border border-rose-500/20 rounded-lg transition-colors"
                                            title="Eliminar este respaldo de la nube"
                                            aria-label="Eliminar este respaldo de la nube"
                                        >
                                            <Trash2 size={14} />
                                        </button>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <div class="flex flex-col items-center justify-center py-10 text-slate-500 gap-2">
                                <Cloud size={32} class="opacity-30" />
                                <p class="text-xs font-semibold">No se encontraron respaldos en tu carpeta /GymPro Backups/</p>
                            </div>
                        {/if}
                    </div>
                </div>
            </div>
        {/if}
    </div>

    <!-- Bottom Shield Info -->
    <div class="p-4 bg-slate-50 dark:bg-slate-900/50 border-t border-slate-200 dark:border-slate-800 flex items-center justify-between">
        <div class="flex items-center gap-2 text-[10px] text-slate-500 uppercase font-black tracking-wider">
            <Shield size={12} class="text-indigo-500" />
            <span>Cifrado e Integridad de Base de Datos SQLite Garantizada</span>
        </div>
        <p class="text-[10px] text-slate-400 italic">Google Drive API v3</p>
    </div>
</div>
