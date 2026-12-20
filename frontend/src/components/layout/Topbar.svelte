<script lang="ts">
    import { onMount } from 'svelte';
    import { push, router } from 'svelte-spa-router';
    import {
        Bell,
        User,
        Palette,
        Check,
        Cloud,
        RefreshCw,
        AlertCircle,
        Loader2,
        Printer,
        X,
        Settings,
        LogOut,
        BicepsFlexed,
        Users,
        Lock,
        Sparkles,
        QrCode,
        RefreshCcw,
        CheckCircle2,
        Monitor,
        ChevronDown,
        WifiOff,
        TriangleAlert,
    } from 'lucide-svelte';
    import { WhatsAppIcon, GoogleDriveIcon, CloudflareIcon } from '../BrandIcons';
    import { toast } from 'svelte-sonner';
    import { Screens, Window } from '@wailsio/runtime';
    import { app } from '../../lib/app-store.svelte';
    import { connectivity } from '../../lib/connectivity.svelte';
    import { LOGO_EFFECT_OPTIONS, logoEffectClass } from '../../lib/logoEffect';
    import { onEvent } from '../../lib/events';
    import { errMessage } from '../../lib/errors';
    import { performCloudSync, refreshCloudStatus, parseServerTime } from '../../lib/cloud-sync';
    import {
        pruneOldGoogleDriveBackups,
        DEFAULT_CLIENT_ID,
        DEFAULT_CLIENT_SECRET,
        type GoogleDriveSettings,
        type GoogleDriveFile,
    } from '../../lib/google-drive';
    import {
        WhatsappService,
        UserService,
        PrinterService,
        BackupService,
    } from '../../../bindings/gympro';
    import type { LoginRequest, PrinterInfo } from '../../../bindings/gympro/internal/models/models.js';
    import type { UserSwitchInfo } from '../../../bindings/gympro/internal/services/models.js';

    // ---- Menús desplegables ----
    let showAccentMenu = $state(false);
    let showLogoEffectMenu = $state(false);
    let showNotifications = $state(false);
    let showWhatsappHistory = $state(false);
    let showUserMenu = $state(false);
    let showSyncHistory = $state(false);
    let showLogoutConfirm = $state(false);
    let showUserSwitcher = $state(false);

    // ---- Cambio de usuario ----
    let availableUsers = $state<UserSwitchInfo[]>([]);
    let switchPassword = $state('');
    let switchError = $state('');
    let selectedSwitchUser = $state<UserSwitchInfo | null>(null);
    let expandedLogId = $state<string | null>(null);
    let editingName = $state(false);
    let tempName = $state('');
    // Confirmación en dos pasos del "Volver a vincular" del estado conectado.
    let confirmRelink = $state(false);

    const isAdmin = $derived(app.user?.role?.toLowerCase() === 'admin');
    const unreadCount = $derived(app.notifications.filter((n) => !n.read).length);

    // ---- Selector de resolución (solo desarrollo) ----
    // En release la UI se adapta a la resolución nativa del sistema.
    const isDev = import.meta.env.DEV;
    const devResolutions = [
        { label: 'HD', w: 1280, h: 720 },
        { label: 'WXGA', w: 1366, h: 768 },
        { label: 'HD+', w: 1600, h: 900 },
        { label: 'Full HD', w: 1920, h: 1080 },
    ];
    let systemResolution = $state<{ width: number; height: number } | null>(null);
    let currentWinSize = $state<{ width: number; height: number } | null>(null);
    let resizingWindow = $state(false);
    let showResolutionMenu = $state(false);

    async function detectSystemResolution() {
        try {
            const screen = await Screens.GetCurrent();
            systemResolution = { width: screen.Size.Width, height: screen.Size.Height };
        } catch {
            try {
                const primary = await Screens.GetPrimary();
                systemResolution = { width: primary.Size.Width, height: primary.Size.Height };
            } catch {
                systemResolution = null;
            }
        }
    }

    async function refreshWinSize() {
        try {
            const s = await Window.Size();
            currentWinSize = { width: s.width, height: s.height };
        } catch {
            currentWinSize = null;
        }
    }

    function isActiveResolution(w: number, h: number) {
        if (!currentWinSize) return false;
        return Math.abs(currentWinSize.width - w) <= 8 && Math.abs(currentWinSize.height - h) <= 8;
    }

    async function applyDevResolution(w: number, h: number) {
        resizingWindow = true;
        try {
            try {
                await Window.UnMaximise();
            } catch {
                /* ya está en estado normal */
            }
            await Window.SetSize(w, h);
            await Window.Center();
            currentWinSize = { width: w, height: h };
            showResolutionMenu = false;
        } catch (e) {
            console.error('No se pudo redimensionar la ventana:', e);
            toast.error('No se pudo redimensionar la ventana');
        } finally {
            resizingWindow = false;
        }
    }

    const resolutionOptions = $derived.by(() => {
        const opts: { key: string; label: string; w: number; h: number; system?: boolean }[] = [];
        if (systemResolution) {
            opts.push({ key: 'system', label: 'Tu monitor', w: systemResolution.width, h: systemResolution.height, system: true });
        }
        for (const r of devResolutions) {
            opts.push({ key: `${r.w}x${r.h}`, label: r.label, w: r.w, h: r.h });
        }
        return opts;
    });

    const currentResolutionLabel = $derived.by(() => {
        if (!currentWinSize) return 'Resolución';
        return `${currentWinSize.width} × ${currentWinSize.height}`;
    });

    function closeTopbarMenus() {
        showAccentMenu = false;
        showLogoEffectMenu = false;
        showNotifications = false;
        showWhatsappHistory = false;
        showUserMenu = false;
        showSyncHistory = false;
        showLogoutConfirm = false;
        showUserSwitcher = false;
        showGdMenu = false;
        showResolutionMenu = false;
    }

    // Los desplegables del topbar no deben sobrevivir a un cambio de página.
    $effect(() => {
        void router.location;
        closeTopbarMenus();
    });

    // ---- WhatsApp ----
    async function handleStartWhatsapp() {
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. WhatsApp no está disponible.');
            return;
        }
        const toastId = toast.loading('Iniciando WhatsApp...');
        try {
            app.setWhatsappStatus('connecting');
            await WhatsappService.StartWhatsApp(true);
            toast.success('WhatsApp iniciado · Escanea el QR cuando aparezca', { id: toastId });
        } catch (error: unknown) {
            const errorMsg = errMessage(error);
            if (errorMsg.includes('ya se está iniciando') || errorMsg.includes('Motor ya activo')) {
                toast.info('WhatsApp ya se está iniciando. Espera un momento...', { id: toastId });
            } else {
                toast.error(`Error al iniciar: ${errorMsg}`, { id: toastId });
            }
            app.setWhatsappStatus('disconnected');
        }
    }

    async function handleLogoutWhatsapp() {
        try {
            // El backend arranca el motor tras limpiar la sesión, así que el QR
            // nuevo aparece solo (sin pulsar "Generar Código QR").
            app.setWhatsappQr(null);
            await WhatsappService.LogoutWhatsApp();
            toast.success('Sesión cerrada · Generando nuevo código QR...');
        } catch (error) {
            toast.error('Error al cerrar sesión');
        }
    }

    // Sesión corrupta (Bad MAC): borra la sesión guardada y arranca de nuevo el
    // motor para mostrar un QR limpio, sin pasar por dos pasos manuales.
    async function handleRelinkWhatsapp() {
        const toastId = toast.loading('Reiniciando sesión de WhatsApp...');
        try {
            await WhatsappService.ClearWhatsappSession();
            app.setWhatsappSessionError(null);
            app.setWhatsappQr(null);
            await WhatsappService.StartWhatsApp(true);
            toast.success('Escanea el nuevo código QR para volver a vincular', { id: toastId });
        } catch (error) {
            toast.error(`No se pudo reiniciar WhatsApp: ${errMessage(error)}`, { id: toastId });
        }
    }

    async function handleResetWhatsapp() {
        try {
            app.setWhatsappQr(null);
            await WhatsappService.ClearWhatsappSession();
            toast.success('Sesión eliminada · Generando nuevo código QR...');
            // Arranca de inmediato para mostrar el QR sin un paso extra.
            await WhatsappService.StartWhatsApp(true);
        } catch (error) {
            toast.error('Error al limpiar sesión de WhatsApp');
        }
    }

    // Abre el panel de WhatsApp. Si no hay cuenta conectada, arranca el motor
    // para que el QR se genere automáticamente al abrir el modal.
    function toggleWhatsappPanel() {
        const opening = !showWhatsappHistory;
        showWhatsappHistory = opening;
        showNotifications = false;
        showAccentMenu = false;
        showGdMenu = false;
        showLogoEffectMenu = false;
        confirmRelink = false;
        if (opening && app.whatsappStatus !== 'connected' && connectivity.online) {
            WhatsappService.StartWhatsApp(null).catch((error) => {
                console.warn('No se pudo iniciar WhatsApp al abrir el panel:', error);
            });
        }
    }

    async function handleVerifyWhatsapp() {
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede probar WhatsApp.');
            return;
        }
        const toastId = toast.loading('Probando conexión con WhatsApp...');
        try {
            const isLinked = await WhatsappService.IsWhatsAppLinked();
            if (isLinked) {
                toast.success('WhatsApp está conectado y funcional', { id: toastId });
                await WhatsappService.StartWhatsApp(null);
            } else {
                toast.warning('WhatsApp no está vinculado', { id: toastId });
            }
        } catch (error) {
            toast.error('Error al probar la conexión', { id: toastId });
        }
    }

    const parsedWaClientInfo = $derived.by(() => {
        const info = app.whatsappClientInfo;
        if (!info) return null;
        const parts = info.split('||');
        if (parts.length >= 2) {
            return {
                name: parts[0] || `+${parts[1]}`,
                phone: parts[1] || '',
                profilePic: (parts[2] || null) as string | null,
            };
        }
        return { name: info, phone: '', profilePic: null as string | null };
    });

    const waProfileName = $derived(
        app.whatsappDisplayName ||
            parsedWaClientInfo?.name ||
            parsedWaClientInfo?.phone ||
            '',
    );
    let failedWaPhotoUrl = $state<string | null>(null);
    const waPhotoUrl = $derived(
        parsedWaClientInfo?.profilePic && parsedWaClientInfo.profilePic !== failedWaPhotoUrl
            ? parsedWaClientInfo.profilePic
            : null,
    );
    const showWaProfile = $derived(
        app.whatsappStatus === 'connected' &&
            !!parsedWaClientInfo &&
            !app.whatsappSessionError &&
            (!!waProfileName || !!waPhotoUrl),
    );
    const waInitials = $derived(
        (waProfileName || 'WA')
            .split(/\s+/)
            .filter(Boolean)
            .slice(0, 2)
            .map((part) => part[0]?.toUpperCase() ?? '')
            .join('') || 'WA',
    );

    // ---- Foto del usuario (rutas locales se leen como base64) ----
    let resolvedPhoto = $state<string | null>(null);
    $effect(() => {
        const url = app.user?.photo_url ?? '';
        let cancelled = false;
        if (!url) {
            resolvedPhoto = null;
            return;
        }
        if (url.startsWith('http') || url.startsWith('data:')) {
            resolvedPhoto = url;
            return;
        }
        resolvedPhoto = null;
        PrinterService.ReadFileAsBase64(url)
            .then((dataUrl) => {
                // El servicio ya devuelve una data URL con su mime correcto.
                if (!cancelled) resolvedPhoto = dataUrl;
            })
            .catch(() => {
                if (!cancelled) resolvedPhoto = null;
            });
        return () => {
            cancelled = true;
        };
    });

    // ---- Google Drive ----
    let gdSettings = $state<GoogleDriveSettings | null>(null);
    let gdBackups = $state<GoogleDriveFile[]>([]);
    let showGdMenu = $state(false);
    let isGdFetching = $state(false);
    let isGdBackingUp = $state(false);
    let gdProgressPct = $state(0);

    // Si el respaldo con Google se desactiva desde Datos, el menú abierto
    // deja de tener sentido.
    $effect(() => {
        if (!app.googleDriveEnabled) showGdMenu = false;
    });

    function loadGdData() {
        // Google Drive está desactivado por defecto; sin esto se leería el
        // token y el caché aunque la tarjeta no exista en la interfaz.
        if (!app.googleDriveEnabled) return;
        const storedSettings = localStorage.getItem('gympro-google-drive-settings');
        if (storedSettings) {
            try {
                gdSettings = JSON.parse(storedSettings);
            } catch (_) {}
        } else {
            gdSettings = null;
        }

        const storedBackups = localStorage.getItem('gympro-google-drive-backups-cache');
        if (storedBackups) {
            try {
                gdBackups = JSON.parse(storedBackups);
            } catch (_) {}
        } else {
            gdBackups = [];
        }
    }

    async function fetchGdBackupsLive() {
        if (!connectivity.online) return;
        const stored = localStorage.getItem('gympro-google-drive-settings');
        if (!stored) return;
        let currentSettings: GoogleDriveSettings;
        try {
            currentSettings = JSON.parse(stored);
        } catch (_) {
            return;
        }
        if (!currentSettings || !currentSettings.refreshToken || !currentSettings.googleUserEmail) return;

        isGdFetching = true;
        try {
            // 1. Refresh token
            const refreshResponse = await fetch('https://oauth2.googleapis.com/token', {
                method: 'POST',
                headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
                body: new URLSearchParams({
                    client_id: currentSettings.clientId || DEFAULT_CLIENT_ID,
                    client_secret: DEFAULT_CLIENT_SECRET,
                    refresh_token: currentSettings.refreshToken as string,
                    grant_type: 'refresh_token',
                }),
            });

            if (!refreshResponse.ok) return;
            const authData = await refreshResponse.json();
            const freshToken = authData.access_token;

            const updatedSettings = {
                ...currentSettings,
                accessToken: freshToken,
                tokenExpiry: Date.now() + authData.expires_in * 1000,
            };
            localStorage.setItem('gympro-google-drive-settings', JSON.stringify(updatedSettings));
            gdSettings = updatedSettings;

            // 2. Query folder ID
            const searchResponse = await fetch(
                `https://www.googleapis.com/drive/v3/files?q=name%3D%27GymPro%20Backups%27%20and%20mimeType%3D%27application%2Fvnd.google-apps.folder%27%20and%20trashed%3Dfalse`,
                { headers: { Authorization: `Bearer ${freshToken}` } }
            );
            if (!searchResponse.ok) return;
            const searchData = await searchResponse.json();
            const folder = searchData.files?.[0];
            if (!folder) return;

            // 3. List backups
            const listResponse = await fetch(
                `https://www.googleapis.com/drive/v3/files?q=%27${folder.id}%27%20in%20parents%20and%20trashed%3Dfalse&fields=files(id,name,size,createdTime,description)&orderBy=createdTime%20desc`,
                { headers: { Authorization: `Bearer ${freshToken}` } }
            );
            if (!listResponse.ok) return;
            const listData = await listResponse.json();
            const list: GoogleDriveFile[] = (listData.files || []).map((f: any) => {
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
                    device: dev,
                };
            });
            gdBackups = list;
            localStorage.setItem('gympro-google-drive-backups-cache', JSON.stringify(list));
        } catch (err) {
            console.error(err);
        } finally {
            isGdFetching = false;
        }
    }

    function handleGdDisconnect() {
        if (
            window.confirm(
                '¿Estás seguro de que deseas desvincular tu cuenta de Google Drive? Se desactivarán los respaldos automáticos.'
            )
        ) {
            const stored = localStorage.getItem('gympro-google-drive-settings');
            let deviceName = 'Caja Principal';
            if (stored) {
                try {
                    deviceName = JSON.parse(stored).deviceName || deviceName;
                } catch (_) {}
            }
            const cleared: GoogleDriveSettings = {
                clientId: DEFAULT_CLIENT_ID,
                backupEnabled: false,
                backupInterval: 12,
                lastBackupTime: null,
                accessToken: null,
                refreshToken: null,
                tokenExpiry: null,
                deviceName,
                googleUserEmail: null,
                googleUserName: null,
                googleUserProfilePic: null,
            };
            localStorage.setItem('gympro-google-drive-settings', JSON.stringify(cleared));
            gdSettings = cleared;
            gdBackups = [];
            toast.success('Cuenta de Google Drive desvinculada correctamente.');
        }
    }

    async function triggerManualBackupFromTopbar() {
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede respaldar en Google Drive.');
            return;
        }
        const stored = localStorage.getItem('gympro-google-drive-settings');
        if (!stored) {
            toast.error('Por favor vincula tu cuenta de Google Drive desde el ícono de Drive en la barra superior.');
            return;
        }
        let currentSettings: GoogleDriveSettings;
        try {
            currentSettings = JSON.parse(stored);
        } catch (_) {
            return;
        }

        if (!currentSettings || !currentSettings.googleUserEmail) {
            toast.error('Por favor vincula tu cuenta de Google Drive desde el ícono de Drive en la barra superior.');
            return;
        }

        isGdBackingUp = true;
        gdProgressPct = 0;
        const toastId = toast.loading('Iniciando respaldo en la nube...');

        try {
            // 1. Refresh token
            const refreshResponse = await fetch('https://oauth2.googleapis.com/token', {
                method: 'POST',
                headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
                body: new URLSearchParams({
                    client_id: currentSettings.clientId || DEFAULT_CLIENT_ID,
                    client_secret: DEFAULT_CLIENT_SECRET,
                    refresh_token: currentSettings.refreshToken as string,
                    grant_type: 'refresh_token',
                }),
            });

            if (!refreshResponse.ok) {
                throw new Error('No se pudo refrescar el token de Google');
            }
            const authData = await refreshResponse.json();
            const freshToken = authData.access_token;

            const updatedSettings = {
                ...currentSettings,
                accessToken: freshToken,
                tokenExpiry: Date.now() + authData.expires_in * 1000,
            };
            localStorage.setItem('gympro-google-drive-settings', JSON.stringify(updatedSettings));
            gdSettings = updatedSettings;

            // 2. Create local backup file
            toast.loading('Generando copia de base de datos...', { id: toastId });
            const localBackupPath = await BackupService.CreateBackup(null, null);

            // 3. Read Base64 content
            const dbBase64 = await BackupService.ReadFileBase64(localBackupPath);

            // 4. Query folder
            const searchResponse = await fetch(
                `https://www.googleapis.com/drive/v3/files?q=name%3D%27GymPro%20Backups%27%20and%20mimeType%3D%27application%2Fvnd.google-apps.folder%27%20and%20trashed%3Dfalse`,
                { headers: { Authorization: `Bearer ${freshToken}` } }
            );
            if (!searchResponse.ok) throw new Error('Error al buscar la carpeta de respaldos');
            const searchData = await searchResponse.json();
            let folderId = searchData.files?.[0]?.id;

            if (!folderId) {
                const createResponse = await fetch('https://www.googleapis.com/drive/v3/files', {
                    method: 'POST',
                    headers: {
                        Authorization: `Bearer ${freshToken}`,
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({
                        name: 'GymPro Backups',
                        mimeType: 'application/vnd.google-apps.folder',
                    }),
                });
                if (!createResponse.ok) throw new Error('Error al crear la carpeta de respaldos');
                const folder = await createResponse.json();
                folderId = folder.id;
            }

            // 5. Construct multipart body
            const timestampStr = new Date().toISOString();
            const cleanDate = timestampStr.split('T')[0];
            const cleanTime = timestampStr.split('T')[1].slice(0, 8).replace(/:/g, '-');
            const metadata = {
                name: `GymPro_Backup_${currentSettings.deviceName.replace(/\s+/g, '_')}_${cleanDate}_${cleanTime}.db`,
                parents: [folderId],
                description: JSON.stringify({
                    device: currentSettings.deviceName,
                    timestamp: timestampStr,
                    type: 'gympro_backup',
                }),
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

            // 6. Post with XMLHttpRequest progress tracking
            await new Promise<void>((resolve, reject) => {
                const xhr = new XMLHttpRequest();
                xhr.open('POST', 'https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart');
                xhr.setRequestHeader('Authorization', `Bearer ${freshToken}`);
                xhr.setRequestHeader('Content-Type', `multipart/related; boundary=${boundary}`);

                xhr.upload.onprogress = (event) => {
                    if (event.lengthComputable) {
                        const pct = Math.round((event.loaded / event.total) * 100);
                        gdProgressPct = pct;
                        const loadedMB = (event.loaded / (1024 * 1024)).toFixed(2);
                        const totalMB = (event.total / (1024 * 1024)).toFixed(2);
                        toast.loading(`Subiendo a Google Drive: ${loadedMB} MB / ${totalMB} MB (${pct}%)`, {
                            id: toastId,
                        });
                    }
                };

                xhr.onload = () => {
                    if (xhr.status >= 200 && xhr.status < 300) {
                        resolve();
                    } else {
                        reject(new Error(xhr.statusText || 'Error de subida'));
                    }
                };

                xhr.onerror = () => reject(new Error('Error de red durante la subida'));
                xhr.send(multipartBody);
            });

            // Cleanup local temp backup copy
            try {
                await BackupService.DeleteBackup(localBackupPath, null);
            } catch (_) {}

            // Step 7: Prune old backups keeping only the 3 most recent
            await pruneOldGoogleDriveBackups(freshToken, folderId);

            const finalSettings = {
                ...currentSettings,
                lastBackupTime: timestampStr,
            };
            localStorage.setItem('gympro-google-drive-settings', JSON.stringify(finalSettings));
            gdSettings = finalSettings;

            toast.success('¡Copia de seguridad subida exitosamente a Google Drive!', { id: toastId });

            fetchGdBackupsLive();
        } catch (e: unknown) {
            console.error(e);
            toast.error(`Error al respaldar en la nube: ${errMessage(e)}`, { id: toastId });
        } finally {
            isGdBackingUp = false;
            gdProgressPct = 0;
        }
    }

    // ---- Historial de sincronización ----
    interface SyncLogEntry {
        time: string;
        status: string;
        details: string;
        table: string;
        action: string;
        records: number;
    }

    interface CloudSyncSummary {
        pushed?: Record<string, number> | null;
        pulled?: Record<string, number> | null;
        deletedApplied?: number;
        pushOmitido?: boolean;
    }

    const syncTableLabels: Record<string, string> = {
        members: 'Clientes',
        payments: 'Pagos',
        attendance: 'Asistencias',
        sales: 'Ventas',
        sale_items: 'Detalle de ventas',
        products: 'Productos',
        categories: 'Categorías',
        users: 'Usuarios',
        roles: 'Roles',
        pricing_plans: 'Planes',
        audit_logs: 'Auditoría',
    };

    let syncLogs = $state<SyncLogEntry[]>([]);
    let prevIsSyncing = app.isSyncing;
    let isManualSync = $state(false);
    // Hora local del equipo (PC) en que terminó el último sync, en lugar de la
    // marca de tiempo del servidor (UTC) que trae cloudStatus.lastSync.
    let lastSyncLocal = $state<string | null>(null);

    // Marca del servidor interpretada como UTC y mostrada en hora local.
    const lastSyncServerLabel = $derived.by(() => {
        const date = parseServerTime(app.cloudStatus.lastSync);
        return date
            ? date.toLocaleString('es-ES', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
            : null;
    });

    // Resumen del último lote sincronizado: las entradas de un mismo sync
    // comparten la marca de tiempo, así que basta agrupar por la más reciente.
    const lastSyncBatch = $derived.by(() => {
        if (syncLogs.length === 0) return [] as SyncLogEntry[];
        const latest = syncLogs[0].time;
        return syncLogs.filter((log) => log.time === latest);
    });
    const lastSyncRecords = $derived(lastSyncBatch.reduce((total, log) => total + log.records, 0));
    const lastSyncFailed = $derived(lastSyncBatch.some((log) => log.status === 'error'));

    function addSyncLogs(entries: SyncLogEntry[]) {
        syncLogs = [...entries, ...syncLogs].slice(0, 50);
    }

    function addSyncSummary(summary: CloudSyncSummary) {
        const time = new Date().toLocaleTimeString('es-ES', {
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
        });
        const entries: SyncLogEntry[] = [];

        for (const [action, rows] of [['push', summary.pushed], ['pull', summary.pulled]] as const) {
            for (const [table, records] of Object.entries(rows ?? {})) {
                if (!Number.isFinite(records) || records <= 0) continue;
                const label = syncTableLabels[table] ?? table;
                const singular = records === 1;
                const direction = action === 'push' ? (singular ? 'subido' : 'subidos') : singular ? 'descargado' : 'descargados';
                entries.push({
                    time,
                    status: 'success',
                    details: `${label}: ${records} ${singular ? 'registro' : 'registros'} ${direction}`,
                    table,
                    action,
                    records,
                });
            }
        }

        if (summary.deletedApplied && summary.deletedApplied > 0) {
            entries.push({
                time,
                status: 'success',
                details: `${summary.deletedApplied} ${summary.deletedApplied === 1 ? 'registro eliminado' : 'registros eliminados'}`,
                table: 'sync',
                action: 'delete',
                records: summary.deletedApplied,
            });
        }

        if (summary.pushOmitido) {
            entries.push({
                time,
                status: 'info',
                details: 'Subida omitida por el freno de reintentos',
                table: 'sync',
                action: 'sync',
                records: 0,
            });
        }

        if (entries.length === 0) {
            entries.push({
                time,
                status: 'success',
                details: 'Todo al día',
                table: 'sync',
                action: 'sync',
                records: 0,
            });
        }

        addSyncLogs(entries);
    }

    // Sincronización manual contra el Worker + D1 de Cloudflare.
    async function handleManualSync() {
        if (app.isSyncing || !app.cloudStatus.configured) return;
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede sincronizar con la nube.');
            return;
        }
        isManualSync = true;
        const toastId = toast.loading('Sincronizando con Cloudflare D1...');
        try {
            const result = await performCloudSync(false);
            if (result && !result.ok) {
                throw new Error('El motor de sync reportó un resultado no exitoso');
            }
            const status = await refreshCloudStatus();
            const syncedAt = parseServerTime(status.lastSync);
            toast.success(
                syncedAt
                    ? `Sincronizado con Cloudflare · ${syncedAt.toLocaleTimeString('es-ES', { hour: '2-digit', minute: '2-digit' })}`
                    : 'Sincronizado con Cloudflare',
                { id: toastId },
            );
        } catch (e) {
            toast.error(`Error al sincronizar: ${errMessage(e)}`, { id: toastId });
        } finally {
            isManualSync = false;
        }
    }

    // ---- Cambio de usuario ----
    async function loadUsers() {
        try {
            availableUsers = (await UserService.GetUsersForSwitch()) ?? [];
        } catch (e) {
            console.error('Failed to load users for switching:', e);
        }
    }

    async function handleSwitchUser(targetUser: UserSwitchInfo) {
        showUserMenu = false;

        if (!targetUser.has_password) {
            // User has no password - switch directly
            try {
                const response = await UserService.Login({ username: targetUser.username, password: '' } satisfies LoginRequest);
                if (response) {
                    app.login({ ...response.user, permissions: response.permissions } as any);
                }
                toast.success(`✅ Sesión cambiada a ${targetUser.full_name}`);
                push('/');
            } catch (error) {
                toast.error('Error al cambiar de usuario');
            }
        } else {
            // User has password - show password prompt
            selectedSwitchUser = targetUser;
            switchPassword = '';
            switchError = '';
            showUserSwitcher = true;
        }
    }

    async function confirmSwitchUser() {
        if (!selectedSwitchUser || !switchPassword) {
            switchError = 'Ingresa la contraseña';
            return;
        }

        try {
            const response = await UserService.Login(
                { username: selectedSwitchUser.username, password: switchPassword } satisfies LoginRequest
            );
            if (response) {
                app.login({ ...response.user, permissions: response.permissions } as any);
            }
            toast.success(`✅ Sesión cambiada a ${selectedSwitchUser.full_name}`);
            showUserSwitcher = false;
            selectedSwitchUser = null;
            switchPassword = '';
            push('/');
        } catch (error: unknown) {
            switchError = errMessage(error) || 'Contraseña incorrecta';
        }
    }

    // ---- Impresora ----
    let isPrinterModalOpen = $state(false);
    let availablePrinters = $state<PrinterInfo[]>([]);
    let isLoadingPrinters = $state(false);

    async function loadPrinters() {
        isLoadingPrinters = true;
        try {
            availablePrinters = (await PrinterService.GetPrinters()) ?? [];
        } catch (error) {
            console.error('Error loading printers:', error);
            toast.error('Error al cargar la lista de impresoras');
        } finally {
            isLoadingPrinters = false;
        }
    }

    function handleLogout() {
        app.logout();
        showUserMenu = false;
        showLogoutConfirm = false;
        push('/login');
        toast.info('Sesión cerrada correctamente');
    }

    const accentOptions = [
        '#ef4444', // Red (Default)
        '#f97316', // Orange
        '#f59e0b', // Amber
        '#eab308', // Yellow
        '#84cc16', // Lime
        '#22c55e', // Green
        '#10b981', // Emerald
        '#14b8a6', // Teal
        '#06b6d4', // Cyan
        '#0ea5e9', // Sky
        '#3b82f6', // Blue
        '#6366f1', // Indigo
        '#8b5cf6', // Violet
        '#a855f7', // Purple
        '#d946ef', // Fuchsia
        '#ec4899', // Pink
        '#f43f5e', // Rose
        '#64748b', // Slate
        '#71717a', // Zinc
        '#ffffff', // White
    ];

    function formatDistanceToNow(timestamp: string) {
        const now = new Date();
        const then = new Date(timestamp);
        const diff = now.getTime() - then.getTime();
        const seconds = Math.floor(diff / 1000);
        const minutes = Math.floor(seconds / 60);
        const hours = Math.floor(minutes / 60);
        const days = Math.floor(hours / 24);

        if (days > 0) return `Hace ${days} d`;
        if (hours > 0) return `Hace ${hours} h`;
        if (minutes > 0) return `Hace ${minutes} m`;
        return 'Ahora';
    }

    const waSteps = [
        'Abre WhatsApp en tu teléfono',
        'Ve a Ajustes → Dispositivos Vinculados',
        'Toca Vincular un dispositivo',
        'Apunta la cámara al código QR',
    ];

    onMount(() => {
        loadGdData();
        loadUsers();
        // Refleja de inmediato el estado de Cloudflare (URL/dispositivo/configurado).
        refreshCloudStatus().catch(() => {});

        if (isDev) {
            void refreshWinSize();
            void detectSystemResolution();
        }

        const offSync = onEvent<{
            message: string;
        }>('d1-sync-progress', (payload) => {
            const mensaje = payload?.message ?? '';
            if (!mensaje) return;
            // Hora real del equipo (PC), no la del servidor.
            const time = new Date().toLocaleTimeString('es-ES', {
                hour: '2-digit',
                minute: '2-digit',
                second: '2-digit',
            });

            addSyncLogs([
                {
                    time,
                    status: 'info',
                    details: mensaje,
                    table: 'sync',
                    action: 'sync',
                    records: 0,
                },
            ]);
        });

        const offSyncComplete = onEvent<CloudSyncSummary>('d1-sync-complete', addSyncSummary);
        const offSyncError = onEvent<{ message?: string }>('d1-sync-error', (payload) => {
            addSyncLogs([
                {
                    time: new Date().toLocaleTimeString('es-ES', {
                        hour: '2-digit',
                        minute: '2-digit',
                        second: '2-digit',
                    }),
                    status: 'error',
                    details: !connectivity.online
                        ? 'Sin conexión a internet. Los cambios se enviarán cuando vuelva la conexión.'
                        : payload?.message || 'Error en la sincronización con Cloudflare',
                    table: 'sync',
                    action: 'sync',
                    records: 0,
                },
            ]);
        });

        window.addEventListener('focus', loadGdData);
        const onResize = () => void refreshWinSize();
        if (isDev) window.addEventListener('resize', onResize);
        return () => {
            offSync();
            offSyncComplete();
            offSyncError();
            window.removeEventListener('focus', loadGdData);
            window.removeEventListener('resize', onResize);
        };
    });

    $effect(() => {
        const isSyncing = app.isSyncing;
        if (prevIsSyncing !== isSyncing) {
            if (!isSyncing) {
                // Hora real del equipo (PC) en el instante en que terminó el sync.
                lastSyncLocal = new Date().toLocaleString('es-ES', {
                    day: '2-digit',
                    month: 'short',
                    hour: '2-digit',
                    minute: '2-digit',
                });
                if (syncLogs.length === 0) {
                    // El motor no emitió avisos (raro): dejamos constancia de la finalización.
                    syncLogs = [
                        {
                            time: new Date().toLocaleTimeString('es-ES', {
                                hour: '2-digit',
                                minute: '2-digit',
                                second: '2-digit',
                            }),
                            status: 'success',
                            details: 'Sincronización completada',
                            table: 'sync',
                            action: 'sync',
                            records: 0,
                        },
                        ...syncLogs,
                    ].slice(0, 50);
                }
            }
            prevIsSyncing = isSyncing;
        }
    });
</script>

<header
    class="h-16 glossy-topbar px-4 md:px-6 flex items-center justify-between sticky top-0 z-[60] relative transition-colors duration-200"
>
    <div class="flex items-center gap-2 md:gap-3 min-w-0">
        <!-- GymPro Banner - Only in Tabs Mode -->
        {#if app.navigationMode === 'tabs'}
            <div class="flex items-center gap-2 md:gap-3 min-w-0">
                <div class="flex items-center gap-2 md:gap-3 group/logo flex-shrink-0">
                    <div
                        class="flex-shrink-0 w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center {logoEffectClass(app.logoEffect)}"
                    >
                        <BicepsFlexed class="w-4 h-4 text-white" />
                    </div>
                    <span class="font-semibold text-sm tracking-tight text-slate-900 dark:text-slate-100 hidden sm:inline">
                        GymPro
                    </span>
                </div>
                <!-- Logo Effect Dropdown -->
                <div class="relative hidden lg:block shrink-0">
                    <button
                        onclick={() => {
                            showLogoEffectMenu = !showLogoEffectMenu;
                            showNotifications = false;
                            showAccentMenu = false;
                            showWhatsappHistory = false;
                            showGdMenu = false;
                            showSyncHistory = false;
                        }}
                        class="p-1.5 rounded-lg bg-slate-900/50 border border-slate-800 text-slate-400 hover:text-white hover:bg-indigo-600 transition-all focus-visible:outline-none shrink-0"
                        title="Cambiar efecto del logo"
                    >
                        <Sparkles size={16} />
                    </button>
                    {#if showLogoEffectMenu}
                        <!-- svelte-ignore a11y_click_events_have_key_events -->
                        <!-- svelte-ignore a11y_no_static_element_interactions -->
                        <div class="fixed inset-0 z-10" onclick={() => (showLogoEffectMenu = false)}></div>
                        <div
                            class="absolute right-0 top-full mt-2 w-52 bg-slate-900 border border-slate-700 rounded-xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-150"
                        >
                            <div class="p-3 border-b border-slate-800 bg-slate-800/50">
                                <p class="text-[11px] uppercase font-bold tracking-wider text-slate-400">
                                    Efecto del logo
                                </p>
                            </div>
                            <div class="p-1.5 max-h-72 overflow-y-auto custom-scrollbar">
                                {#each LOGO_EFFECT_OPTIONS as opt (opt.value)}
                                    <button
                                        onclick={() => {
                                            app.setLogoEffect(opt.value);
                                            showLogoEffectMenu = false;
                                        }}
                                        class="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-left text-xs font-semibold transition-all {app.logoEffect ===
                                        opt.value
                                            ? 'bg-indigo-600/20 text-indigo-300 border border-indigo-500/40'
                                            : 'text-slate-300 hover:bg-slate-800'}"
                                    >
                                        <span
                                            class="w-3.5 h-3.5 rounded-full bg-gradient-to-br from-indigo-500 to-purple-600 shrink-0 {logoEffectClass(
                                                opt.value,
                                            )}"
                                        ></span>
                                        <span class="flex-1">{opt.label}</span>
                                        {#if app.logoEffect === opt.value}
                                            <Check size={14} class="text-indigo-400" />
                                        {/if}
                                    </button>
                                {/each}
                            </div>
                        </div>
                    {/if}
                </div>
            </div>
        {/if}

        {#if isDev}
            <!-- Selector de resolución (solo desarrollo) -->
            <div class="relative shrink-0">
                <button
                    type="button"
                    onclick={() => {
                        showResolutionMenu = !showResolutionMenu;
                        showWhatsappHistory = false;
                        showNotifications = false;
                        showAccentMenu = false;
                        showGdMenu = false;
                        showLogoEffectMenu = false;
                        showUserMenu = false;
                    }}
                    class="flex items-center gap-2 px-2.5 py-2 rounded-xl bg-slate-900/50 border border-slate-800 text-slate-400 hover:text-white hover:bg-slate-900 transition-all"
                    title="Resolución de la ventana (desarrollo)"
                    aria-haspopup="menu"
                    aria-expanded={showResolutionMenu}
                >
                    <Monitor size={18} />
                    <span class="hidden lg:inline text-[11px] font-medium tabular-nums">{currentResolutionLabel}</span>
                    <ChevronDown size={14} class="hidden lg:block shrink-0 transition-transform {showResolutionMenu ? 'rotate-180' : ''}" />
                </button>

                {#if showResolutionMenu}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="fixed inset-0 z-10" onclick={() => (showResolutionMenu = false)}></div>
                    <div class="absolute left-0 top-full mt-2 w-56 bg-slate-900 border border-slate-700 rounded-xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-150 origin-top-left">
                        <div class="px-3 py-2 border-b border-slate-800">
                            <p class="text-[10px] uppercase font-bold tracking-wider text-slate-400">Resolución · dev</p>
                        </div>
                        <div class="p-1.5">
                            {#each resolutionOptions as opt (opt.key)}
                                <button
                                    type="button"
                                    disabled={resizingWindow}
                                    onclick={() => applyDevResolution(opt.w, opt.h)}
                                    class="w-full flex items-center justify-between gap-3 px-3 py-2 rounded-lg text-left text-xs transition-colors disabled:opacity-50 {isActiveResolution(
                                        opt.w,
                                        opt.h,
                                    )
                                        ? 'bg-slate-800 text-white'
                                        : 'text-slate-300 hover:bg-slate-800/60'}"
                                >
                                    <span class="flex flex-col">
                                        <span class="font-medium">{opt.label}</span>
                                        <span class="text-[10px] text-slate-500 tabular-nums">{opt.w} × {opt.h}</span>
                                    </span>
                                    {#if isActiveResolution(opt.w, opt.h)}
                                        <Check size={14} class="text-indigo-400 shrink-0" />
                                    {/if}
                                </button>
                            {/each}
                        </div>
                    </div>
                {/if}
            </div>
        {/if}
    </div>

    <div class="topbar-brand flex items-center justify-center gap-2 md:gap-3 min-w-0">
        <div class="logo-badge p-1 rounded-md flex-shrink-0">
            <img src={app.logo || '/logo.png'} alt="" class="logo-img h-12 w-12 object-contain" />
        </div>
        <div class="topbar-brand-copy min-w-0">
            <div class="flex items-center gap-1.5 text-[11px] text-slate-500 dark:text-slate-400">
                <span>GymPro</span>
                <span aria-hidden="true">/</span>
                <span class="font-semibold text-slate-800 dark:text-slate-200 truncate">{app.title}</span>
            </div>
            <p class="hidden md:block text-[11px] text-slate-500 dark:text-slate-400 truncate">{app.appName || 'GymPro'}</p>
        </div>
    </div>

    <div class="flex items-center gap-2 md:gap-3 lg:gap-4">
        <!-- WhatsApp Status and History Indicator -->
        <div class="relative">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                role="button"
                tabindex="0"
                class="flex items-center p-2 rounded-xl bg-slate-900/50 border border-slate-800 group transition-all cursor-pointer hover:bg-slate-900"
                onclick={toggleWhatsappPanel}
                title={app.whatsappSessionError
                    ? 'WhatsApp: sesión corrupta, reescanear el QR'
                    : !connectivity.online
                      ? 'Sin conexión a internet'
                      : app.whatsappMessage || 'Historial de WhatsApp'}
            >
                <div class="relative flex items-center gap-2">
                    <div class="relative">
                        {#if showWaProfile}
                            <div
                                class="w-6 h-6 rounded-full overflow-hidden bg-slate-800 border border-slate-700 flex items-center justify-center text-[10px] font-bold text-emerald-400 shrink-0"
                            >
                                {#if waPhotoUrl}
                                    <img
                                        src={waPhotoUrl}
                                        alt={waProfileName || 'WhatsApp'}
                                        class="w-full h-full object-cover"
                                        onerror={() => (failedWaPhotoUrl = waPhotoUrl)}
                                    />
                                {:else}
                                    {waInitials}
                                {/if}
                            </div>
                        {:else}
                            <WhatsAppIcon
                                size={20}
                                class="transition-all duration-300 {app.whatsappStatus === 'connected'
                                    ? 'text-emerald-400'
                                    : app.whatsappStatus === 'connecting'
                                      ? 'text-amber-400 animate-pulse'
                                      : app.whatsappStatus === 'qr'
                                        ? 'text-indigo-400'
                                        : 'text-slate-500 hover:text-slate-400'}"
                            />
                        {/if}
                        <!-- Status Dot -->
                        <span class="absolute -top-1 -right-1 flex h-2.5 w-2.5">
                            {#if app.whatsappSessionError}
                                <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-red-500"></span>
                            {:else}
                                <span
                                    class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75 {app.whatsappStatus ===
                                    'connected'
                                        ? 'bg-emerald-400'
                                        : app.whatsappStatus === 'connecting'
                                          ? 'bg-amber-400'
                                          : app.whatsappStatus === 'qr'
                                            ? 'bg-indigo-400'
                                            : 'bg-slate-500'}"></span>
                                <span
                                    class="relative inline-flex rounded-full h-2.5 w-2.5 {app.whatsappStatus === 'connected'
                                        ? 'bg-emerald-500'
                                        : app.whatsappStatus === 'connecting'
                                          ? 'bg-amber-500'
                                          : app.whatsappStatus === 'qr'
                                            ? 'bg-indigo-500'
                                            : 'bg-slate-600'}"></span>
                            {/if}
                        </span>
                    </div>
                    {#if showWaProfile && waProfileName}
                        <span class="text-xs font-semibold text-slate-100 max-w-[140px] truncate">
                            {waProfileName}
                        </span>
                    {/if}
                </div>
            </div>

            {#if showWhatsappHistory}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-10" onclick={() => (showWhatsappHistory = false)}></div>
                <div
                    class="fixed left-1/2 -translate-x-1/2 top-[72px] w-[720px] max-w-[calc(100vw-1.5rem)] bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-200"
                >
                    <!-- Header -->
                    <div class="p-4 border-b border-slate-800 flex justify-between items-center bg-slate-800/50">
                        <h3 class="font-bold text-slate-100 flex items-center gap-2 min-w-0">
                            {#if showWaProfile}
                                <div
                                    class="w-6 h-6 rounded-full overflow-hidden bg-slate-800 border border-slate-700 flex items-center justify-center text-[10px] font-bold text-emerald-400 shrink-0"
                                >
                                    {#if waPhotoUrl}
                                        <img
                                            src={waPhotoUrl}
                                            alt={waProfileName || 'WhatsApp'}
                                            class="w-full h-full object-cover"
                                            onerror={() => (failedWaPhotoUrl = waPhotoUrl)}
                                        />
                                    {:else}
                                        {waInitials}
                                    {/if}
                                </div>
                                <span class="truncate">{waProfileName || 'WhatsApp'}</span>
                            {:else}
                                <WhatsAppIcon size={16} class="text-emerald-400" />
                                WhatsApp
                            {/if}
                        </h3>
                        <div class="flex items-center gap-3">
                            {#if app.whatsappStatus === 'connected' && app.whatsappHistory.length > 0}
                                <button
                                    onclick={() => app.clearWhatsappHistory()}
                                    class="text-[11px] text-slate-400 hover:text-rose-400 transition-colors uppercase font-bold tracking-wider"
                                >
                                    Limpiar
                                </button>
                            {/if}
                        </div>
                    </div>

                    <div class="max-h-[600px] overflow-y-auto custom-scrollbar">
                        <!-- Aviso de sesión corrupta: puede estar "connected" pero inservible -->
                        {#if app.whatsappSessionError}
                            <div class="p-4 space-y-3">
                                <div class="flex items-start gap-2 rounded-lg bg-red-500/10 border border-red-500/30 px-3 py-2.5 text-[11px] text-red-300">
                                    <TriangleAlert size={15} class="shrink-0 mt-0.5" />
                                    <div class="space-y-1.5">
                                        <p class="font-bold">{app.whatsappSessionError}</p>
                                        <p class="text-red-300/80">
                                            Mientras esté corrupta, los recibos y mensajes se aceptan pero
                                            expiran sin entregarse. Reescanear el QR restablece el envío.
                                        </p>
                                        <button
                                            type="button"
                                            class="mt-1 inline-flex items-center gap-1.5 rounded-md bg-red-500/20 hover:bg-red-500/30 border border-red-500/40 px-2.5 py-1 text-[11px] font-semibold text-red-200 transition-colors"
                                            onclick={handleRelinkWhatsapp}
                                        >
                                            Volver a vincular
                                        </button>
                                    </div>
                                </div>
                            </div>
                        {/if}
                        <!-- Disconnected State - QR Code & Instructions -->
                        {#if app.whatsappStatus !== 'connected'}
                            <div class="p-4 space-y-4">
                                {#if !connectivity.online}
                                    <div class="flex items-center gap-2 rounded-lg bg-amber-500/10 border border-amber-500/20 px-2.5 py-2 text-[11px] text-amber-300">
                                        <WifiOff size={13} class="shrink-0" />
                                        <span>Sin conexión a internet. WhatsApp no puede vincularse ni enviar mensajes.</span>
                                    </div>
                                {/if}
                                <!-- QR Code Display -->
                                <div class="flex justify-center">
                                    <div
                                        class="relative p-4 bg-slate-800/50 rounded-2xl border-2 border-dashed border-slate-700 flex items-center justify-center w-56 h-56 overflow-hidden"
                                    >
                                        {#if app.whatsappQr}
                                            <div class="relative z-10 p-2 bg-white rounded-xl shadow-xl">
                                                <img
                                                    src={app.whatsappQr}
                                                    alt="WhatsApp QR"
                                                    class="w-44 h-44 bg-white rounded-lg"
                                                />
                                            </div>
                                        {:else}
                                            <div class="text-center p-4 space-y-3 opacity-50">
                                                <div
                                                    class="w-12 h-12 bg-slate-700 rounded-full flex items-center justify-center mx-auto"
                                                >
                                                    <QrCode size={24} class="text-slate-400" />
                                                </div>
                                                <p class="text-[11px] font-bold text-slate-400">
                                                    Generando código QR...
                                                </p>
                                            </div>
                                        {/if}
                                        {#if app.whatsappStatus === 'qr'}
                                            <div
                                                class="absolute inset-0 bg-emerald-500/5 pointer-events-none animate-pulse"></div>
                                        {/if}
                                    </div>
                                </div>

                                <!-- Instructions -->
                                <div class="bg-slate-800/30 p-3 rounded-xl border border-slate-800">
                                    <h4 class="text-[11px] font-bold text-slate-300 mb-2 flex items-center gap-2">
                                        <span class="w-1 h-2 bg-indigo-500 rounded-full"></span>
                                        Cómo vincular
                                    </h4>
                                    <ul class="space-y-2">
                                        {#each waSteps as step, i}
                                            <li class="flex items-start gap-2 text-[11px] text-slate-400">
                                                <span
                                                    class="w-4 h-4 rounded-full bg-indigo-500/10 border border-indigo-500/20 text-indigo-400 flex items-center justify-center text-[9px] font-bold shrink-0 mt-0.5"
                                                >
                                                    {i + 1}
                                                </span>
                                                <span>{step}</span>
                                            </li>
                                        {/each}
                                    </ul>
                                </div>

                                <!-- Error/Reset Warning -->
                                {#if app.whatsappMessage && app.whatsappMessage.includes('No se pudo conectar')}
                                    <div class="bg-amber-500/10 border border-amber-500/20 rounded-xl p-3 flex flex-col gap-2">
                                        <p class="text-amber-400 font-bold text-[11px] flex items-center gap-2">
                                            <RefreshCcw size={12} class="animate-spin" />
                                            Conflicto en el servicio detectado
                                        </p>
                                        <button
                                            onclick={handleResetWhatsapp}
                                            class="w-full py-2 bg-amber-600 hover:bg-amber-700 text-white rounded-lg text-[11px] font-bold transition-all"
                                        >
                                            Limpiar y Reintentar
                                        </button>
                                    </div>
                                {/if}

                                <!-- Connecting Status -->
                                {#if app.whatsappStatus === 'connecting'}
                                    <div
                                        class="p-3 bg-indigo-500/5 rounded-xl border border-indigo-500/10 text-center animate-pulse"
                                    >
                                        <p class="text-[11px] text-indigo-400 font-bold">
                                            {app.whatsappMessage || 'Conectando con el motor...'}
                                        </p>
                                    </div>
                                {/if}

                                <!-- Action Buttons -->
                                <div class="space-y-2">
                                    <button
                                        onclick={handleStartWhatsapp}
                                        disabled={app.whatsappStatus === 'connecting'}
                                        class="w-full py-2.5 bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 text-white rounded-xl font-bold flex items-center justify-center gap-2 transition-all text-xs disabled:from-slate-500 disabled:to-slate-600"
                                    >
                                        {#if app.whatsappStatus === 'connecting'}
                                            <div
                                                class="w-3.5 h-3.5 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                                            <span>Iniciando...</span>
                                        {:else}
                                            <QrCode size={14} />
                                            <span>Generar Código QR</span>
                                        {/if}
                                    </button>
                                    {#if app.whatsappStatus === 'connecting'}
                                        <button
                                            onclick={handleLogoutWhatsapp}
                                            class="w-full py-2 text-slate-400 hover:text-rose-400 text-[11px] font-bold transition-colors flex items-center justify-center gap-1"
                                        >
                                            <RefreshCcw size={10} />
                                            Forzar reinicio
                                        </button>
                                    {/if}
                                </div>
                            </div>
                        {/if}

                        <!-- Connected State -->
                        {#if app.whatsappStatus === 'connected'}
                            <!-- Perfil + acciones a la izquierda, historial lateral a la derecha -->
                            <div class="flex flex-col lg:flex-row">
                                <div class="flex-1 min-w-0 p-4 space-y-3 lg:border-r lg:border-slate-800">
                                <!-- Account Details -->
                                <div class="flex items-center gap-3 p-3 bg-slate-800/40 rounded-xl border border-slate-800">
                                    <div
                                        class="w-10 h-10 rounded-full bg-slate-800 flex items-center justify-center text-emerald-400 font-bold border border-slate-700 overflow-hidden shrink-0"
                                    >
                                        {#if parsedWaClientInfo?.profilePic}
                                            <img
                                                src={parsedWaClientInfo.profilePic}
                                                alt="WhatsApp Pic"
                                                class="w-full h-full object-cover"
                                            />
                                        {:else}
                                            WA
                                        {/if}
                                    </div>
                                    <div class="flex-1 min-w-0">
                                        <p class="text-[10px] text-slate-500 font-medium">Cuenta conectada</p>
                                        {#if editingName}
                                            <div class="flex items-center gap-1">
                                                <!-- svelte-ignore a11y_autofocus -->
                                                <input
                                                    type="text"
                                                    value={tempName}
                                                    oninput={(e) => (tempName = e.currentTarget.value)}
                                                    onkeydown={(e) => {
                                                        if (e.key === 'Enter') {
                                                            app.setWhatsappDisplayName(tempName);
                                                            editingName = false;
                                                        } else if (e.key === 'Escape') editingName = false;
                                                    }}
                                                    class="flex-1 text-sm font-bold text-slate-100 bg-slate-800 border border-slate-600 rounded px-2 py-0.5 outline-none focus:border-emerald-500 text-xs"
                                                    placeholder="Nombre del perfil"
                                                    autofocus
                                                />
                                                <button
                                                    onclick={() => {
                                                        app.setWhatsappDisplayName(tempName);
                                                        editingName = false;
                                                    }}
                                                    class="text-emerald-400 hover:text-emerald-300 text-xs font-bold"
                                                >
                                                    OK
                                                </button>
                                            </div>
                                        {:else}
                                            <!-- svelte-ignore a11y_click_events_have_key_events -->
                                            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                                            <p
                                                class="text-sm font-bold text-slate-100 truncate cursor-pointer hover:text-emerald-400 transition-colors"
                                                onclick={() => {
                                                    tempName = app.whatsappDisplayName || parsedWaClientInfo?.phone || '';
                                                    editingName = true;
                                                }}
                                            >
                                                {app.whatsappDisplayName ||
                                                    parsedWaClientInfo?.name ||
                                                    parsedWaClientInfo?.phone ||
                                                    'WhatsApp Activo'}
                                            </p>
                                        {/if}
                                    </div>
                                </div>

                                <!-- Action Buttons -->
                                <div class="grid grid-cols-2 gap-2">
                                    <button
                                        onclick={handleVerifyWhatsapp}
                                        class="py-2 px-3 bg-emerald-600/10 hover:bg-emerald-600/20 text-emerald-400 rounded-xl text-[11px] font-bold transition-all flex items-center justify-center gap-1.5 border border-emerald-500/20"
                                    >
                                        <CheckCircle2 size={12} />
                                        Verificar
                                    </button>
                                    <button
                                        onclick={handleLogoutWhatsapp}
                                        class="py-2 px-3 bg-slate-800 hover:bg-rose-500/10 text-slate-400 hover:text-rose-400 rounded-xl text-[11px] font-bold transition-all flex items-center justify-center gap-1.5 border border-slate-700 hover:border-rose-500/20"
                                    >
                                        <LogOut size={12} />
                                        Cerrar Sesión
                                    </button>
                                </div>

                                <!-- Volver a vincular: siempre disponible, con confirmación
                                     porque borra la sesión y obliga a escanear un QR nuevo. -->
                                {#if confirmRelink}
                                    <div class="rounded-xl border border-slate-700 bg-slate-800/40 p-3 space-y-2">
                                        <p class="text-[11px] text-slate-300">
                                            Se borrará la sesión guardada y tendrás que escanear un QR nuevo para
                                            volver a vincular este equipo.
                                        </p>
                                        <div class="grid grid-cols-2 gap-2">
                                            <button
                                                type="button"
                                                onclick={() => (confirmRelink = false)}
                                                class="py-2 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 text-[11px] font-bold transition-colors"
                                            >
                                                Cancelar
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => {
                                                    confirmRelink = false;
                                                    handleRelinkWhatsapp();
                                                }}
                                                class="py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white text-[11px] font-bold transition-colors"
                                            >
                                                Sí, revincular
                                            </button>
                                        </div>
                                    </div>
                                {:else}
                                    <button
                                        type="button"
                                        onclick={() => (confirmRelink = true)}
                                        class="w-full py-2 text-slate-500 hover:text-slate-300 text-[11px] font-bold transition-colors flex items-center justify-center gap-1.5"
                                    >
                                        <RefreshCcw size={11} />
                                        Volver a vincular
                                    </button>
                                {/if}
                            </div>
                        <!-- Columna derecha: historial de mensajes, lateral al perfil -->
                        <div class="lg:w-80 p-3 space-y-2 border-t lg:border-t-0 border-slate-800">
                            <!-- Recent Logs -->
                            <div class="p-3 border-t border-slate-800 space-y-2">
                                <p class="text-[10px] uppercase font-bold text-slate-500 tracking-wider">
                                    Últimos Mensajes
                                </p>
                                {#if app.whatsappHistory.length === 0}
                                    <div
                                        class="text-center py-4 text-slate-500 text-[11px] bg-slate-900 border border-slate-800 rounded-xl"
                                    >
                                        No hay mensajes recientes
                                    </div>
                                {:else}
                                    <div class="space-y-1.5 max-h-[300px] overflow-y-auto custom-scrollbar">
                                        {#each app.whatsappHistory.slice(0, 15) as log (log.id)}
                                            <!-- svelte-ignore a11y_click_events_have_key_events -->
                                            <!-- svelte-ignore a11y_no_static_element_interactions -->
                                            <div
                                                role="button"
                                                tabindex="0"
                                                onclick={() => (expandedLogId = expandedLogId === log.id ? null : log.id)}
                                                class="p-2 hover:bg-slate-800/40 rounded-lg border border-slate-800/50 flex flex-col gap-1 text-[11px] transition-all cursor-pointer"
                                            >
                                                <div class="flex justify-between items-center">
                                                    <span
                                                        class="text-slate-300 font-bold truncate max-w-[140px]"
                                                        title={log.recipientName}>{log.recipientName}</span
                                                    >
                                                    <span
                                                        class="text-[9px] font-bold px-1.5 py-0.5 rounded uppercase shrink-0 {log.status ===
                                                        'success'
                                                            ? 'bg-emerald-500/10 text-emerald-400'
                                                            : 'bg-rose-500/10 text-rose-500'}"
                                                    >
                                                        {log.status === 'success' ? 'Enviado' : 'Fallido'}
                                                    </span>
                                                </div>
                                                <div class="flex justify-between items-center text-[9px] text-slate-500">
                                                    <span>
                                                        {log.type === 'payment'
                                                            ? 'Recibo'
                                                            : log.type === 'reminder'
                                                              ? 'Recordatorio'
                                                              : log.type === 'notice'
                                                                ? 'Aviso'
                                                                : 'Prueba'}{" "}
                                                        · {log.phoneNumber}
                                                    </span>
                                                    <span>{formatDistanceToNow(log.timestamp)}</span>
                                                </div>
                                                {#if expandedLogId === log.id && log.messageText}
                                                    <div class="mt-1 p-2 bg-slate-900 rounded border border-slate-800">
                                                        <p
                                                            class="text-[10px] text-slate-400 whitespace-pre-wrap font-mono leading-relaxed"
                                                        >
                                                            {log.messageText}
                                                        </p>
                                                    </div>
                                                {/if}
                                            </div>
                                        {/each}
                                    </div>
                                {/if}
                            </div>
                        </div>
                        </div>
                        {/if}

                        <!-- Service Stats -->
                        <div class="p-3 border-t border-slate-800">
                            <div class="bg-slate-800/40 rounded-xl p-3 border border-slate-800 text-[11px] space-y-1.5">
                                <div class="flex justify-between">
                                    <span class="text-slate-500">Motor:</span>
                                    <span class="text-slate-300 font-bold">GymPro Sidecar v2</span>
                                </div>
                                <div class="flex justify-between">
                                    <span class="text-slate-500">Mensajes:</span>
                                    <span class="text-slate-300 font-medium">{app.whatsappHistory.length}</span>
                                </div>
                                <div class="flex justify-between">
                                    <span class="text-slate-500">Último:</span>
                                    <span class="text-slate-300 font-medium">
                                        {app.whatsappHistory.length > 0
                                            ? new Date(app.whatsappHistory[0].timestamp).toLocaleString('es-ES', {
                                                  hour: '2-digit',
                                                  minute: '2-digit',
                                                  day: '2-digit',
                                                  month: '2-digit',
                                              })
                                            : 'Ninguno'}
                                    </span>
                                </div>
                            </div>
                        </div>

                    </div>
                </div>
            {/if}
        </div>

        <!-- Google Drive Status and Backups Indicator -->
        {#if app.googleDriveEnabled}
        <div class="relative">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                role="button"
                tabindex="0"
                class="flex items-center p-2 rounded-xl bg-slate-900/50 border border-slate-800 group transition-all cursor-pointer hover:bg-slate-900"
                onclick={() => {
                    const nextState = !showGdMenu;
                    showGdMenu = nextState;
                    showWhatsappHistory = false;
                    showNotifications = false;
                    showAccentMenu = false;
                    showSyncHistory = false;
                    showLogoEffectMenu = false;
                    if (nextState) {
                        fetchGdBackupsLive();
                    }
                }}
                title={!connectivity.online
                    ? 'Google Drive: sin conexión a internet'
                    : gdSettings?.googleUserEmail
                      ? `Google Drive: Conectado (${gdSettings.googleUserEmail})`
                      : 'Google Drive: Desvinculado'}
            >
                <div class="relative">
                    <GoogleDriveIcon
                        size={20}
                        mono={!gdSettings?.googleUserEmail || isGdBackingUp}
                        class="transition-all duration-300 {isGdBackingUp
                            ? 'text-amber-400 animate-pulse'
                            : gdSettings?.googleUserEmail
                              ? 'text-blue-400'
                              : 'text-slate-500 hover:text-slate-400'}"
                    />
                    <!-- Status Dot -->
                    <span class="absolute -top-1 -right-1 flex h-2.5 w-2.5">
                        {#if gdSettings?.googleUserEmail}
                            <span
                                class="animate-ping absolute inline-flex h-full w-full rounded-full opacity-75 {gdSettings.backupEnabled
                                    ? 'bg-emerald-400'
                                    : 'bg-amber-400'}"></span>
                        {/if}
                        <span
                            class="relative inline-flex rounded-full h-2.5 w-2.5 {gdSettings?.googleUserEmail
                                ? gdSettings.backupEnabled
                                  ? 'bg-emerald-500'
                                  : 'bg-amber-500'
                                : 'bg-slate-600'}"></span>
                    </span>
                </div>
            </div>

            {#if showGdMenu}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-10" onclick={() => (showGdMenu = false)}></div>
                <div
                    class="absolute right-0 top-full mt-2 w-80 bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-200"
                >
                    <div class="p-4 border-b border-slate-800 bg-slate-800/50">
                        <h3 class="font-bold text-slate-100 flex items-center gap-2">
                            Nube Google Drive
                        </h3>
                    </div>

                    {#if !connectivity.online}
                        <div class="px-4 py-2.5 bg-amber-500/10 border-b border-amber-500/20 text-[11px] text-amber-300 flex items-center gap-2">
                            <WifiOff size={13} class="shrink-0" />
                            <span>Sin conexión a internet. Los respaldos se reanudarán al reconectar.</span>
                        </div>
                    {/if}

                    <!-- Account Details -->
                    <div class="p-4 bg-slate-900/40 border-b border-slate-800 flex items-center gap-3">
                        <div
                            class="w-10 h-10 rounded-full bg-slate-800 flex items-center justify-center text-blue-400 font-bold border border-slate-700 overflow-hidden shrink-0"
                        >
                            {#if gdSettings?.googleUserProfilePic}
                                <img src={gdSettings.googleUserProfilePic} alt="Google Pic" class="w-full h-full object-cover" />
                            {:else}
                                G
                            {/if}
                        </div>
                        <div class="flex-1 min-w-0">
                            <p class="text-xs text-slate-400 font-medium">Cuenta vinculada</p>
                            <p class="text-sm font-bold text-slate-100 truncate" title={gdSettings?.googleUserEmail || 'Desvinculado'}>
                                {gdSettings?.googleUserEmail || 'Sin Vincular'}
                            </p>
                        </div>
                    </div>

                    <div class="max-h-[300px] overflow-y-auto custom-scrollbar p-3 space-y-3">
                        <!-- Backup Info -->
                        <div class="bg-slate-800/40 rounded-xl p-3 border border-slate-800 text-xs space-y-2">
                            <div class="flex justify-between">
                                <span class="text-slate-500">Respaldos Auto:</span>
                                <span class="font-bold {gdSettings?.backupEnabled ? 'text-emerald-400' : 'text-slate-400'}">
                                    {gdSettings?.backupEnabled ? 'Activo' : 'Desactivado'}
                                </span>
                            </div>
                            <div class="flex justify-between">
                                <span class="text-slate-500">Dispositivo:</span>
                                <span class="text-slate-300 font-medium">{gdSettings?.deviceName || 'Caja Principal'}</span>
                            </div>
                            <div class="flex justify-between">
                                <span class="text-slate-500">Último Envío:</span>
                                <span class="text-slate-300 font-medium">
                                    {gdSettings?.lastBackupTime
                                        ? new Date(gdSettings.lastBackupTime).toLocaleString('es-ES', {
                                              hour: '2-digit',
                                              minute: '2-digit',
                                              day: '2-digit',
                                              month: '2-digit',
                                          })
                                        : 'Nunca'}
                                </span>
                            </div>
                        </div>

                        <!-- Disconnect Button -->
                        {#if gdSettings?.googleUserEmail}
                            <button
                                onclick={handleGdDisconnect}
                                class="w-full py-2 px-4 rounded-xl flex items-center justify-center gap-2 font-bold text-xs text-rose-400 hover:bg-rose-500/10 border border-rose-500/20 transition-all"
                            >
                                <LogOut size={14} />
                                Cerrar Sesión
                            </button>
                        {/if}

                        <!-- Manual Backup Quick Trigger -->
                        <button
                            onclick={triggerManualBackupFromTopbar}
                            disabled={isGdBackingUp || !gdSettings?.googleUserEmail}
                            class="w-full py-2.5 px-4 rounded-xl flex items-center justify-center gap-2 font-bold text-xs transition-all shadow-md {isGdBackingUp
                                ? 'bg-indigo-600/30 text-indigo-300 cursor-not-allowed border border-indigo-500/20'
                                : gdSettings?.googleUserEmail
                                  ? 'bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white hover:scale-[1.02] active:scale-[0.98]'
                                  : 'bg-slate-800 text-slate-500 cursor-not-allowed'}"
                        >
                            {#if isGdBackingUp}
                                <Loader2 class="w-3.5 h-3.5 animate-spin" />
                                <span>Subiendo ({gdProgressPct}%)</span>
                            {:else}
                                <GoogleDriveIcon class="w-3.5 h-3.5" />
                                <span>Respaldar Ahora</span>
                            {/if}
                        </button>

                        <!-- Backups List -->
                        <div class="space-y-2">
                            <p class="text-[10px] uppercase font-bold text-slate-500 tracking-wider">
                                Últimos Respaldos en Drive
                            </p>
                            {#if isGdFetching && gdBackups.length === 0}
                                <div class="flex items-center justify-center py-4 gap-2 text-xs text-slate-500">
                                    <Loader2 class="w-4 h-4 animate-spin text-blue-500" />
                                    <span>Buscando en Drive...</span>
                                </div>
                            {:else if gdBackups.length === 0}
                                <div
                                    class="text-center py-6 text-slate-500 text-xs bg-slate-900 border border-slate-800 rounded-xl"
                                >
                                    No hay respaldos guardados
                                </div>
                            {:else}
                                <div class="space-y-1.5 max-h-[160px] overflow-y-auto custom-scrollbar">
                                    {#each gdBackups.slice(0, 3) as file (file.id)}
                                        <div
                                            class="p-2 hover:bg-slate-800/40 rounded-lg border border-slate-800/50 flex justify-between items-center text-[11px] transition-all"
                                        >
                                            <div class="flex flex-col min-w-0">
                                                <span class="text-slate-300 font-semibold truncate" title={file.name}>
                                                    {new Date(file.createdTime).toLocaleString('es-ES', {
                                                        day: '2-digit',
                                                        month: '2-digit',
                                                        hour: '2-digit',
                                                        minute: '2-digit',
                                                    })}
                                                </span>
                                                <span class="text-[9px] text-slate-500 truncate">
                                                    {file.device} · {(file.size / (1024 * 1024)).toFixed(2)} MB
                                                </span>
                                            </div>
                                            <span
                                                class="text-[9px] bg-blue-500/10 text-blue-400 font-bold px-1.5 py-0.5 rounded uppercase shrink-0"
                                            >
                                                En Nube
                                            </span>
                                        </div>
                                    {/each}
                                </div>
                            {/if}
                        </div>
                    </div>
                </div>
            {/if}
        </div>
        {/if}

        <!-- Sincronización Cloud Indicator - Hidden on mobile -->
        <div class="relative hidden sm:block">
            <button
                class="flex items-center p-2 rounded-xl bg-slate-900/50 border border-slate-800 group transition-all {showSyncHistory
                    ? 'bg-slate-900 text-emerald-400'
                    : ''}"
                title={app.isSyncing
                    ? 'Sincronización con Cloudflare en curso...'
                    : !connectivity.online
                      ? 'Sin conexión a internet - Clic para ver historial'
                      : app.cloudStatus.configured
                        ? app.cloudStatus.realtimeConnected
                            ? 'WebSocket conectado - Clic para ver historial de sincronización'
                            : 'Nube configurada; WebSocket reconectando - Clic para ver historial'
                        : 'Cloudflare sin configurar - Clic para ver historial'}
                onclick={() => {
                    showSyncHistory = !showSyncHistory;
                    showNotifications = false;
                    showAccentMenu = false;
                    showWhatsappHistory = false;
                    showGdMenu = false;
                    showLogoEffectMenu = false;
                }}
            >
                <div class="relative">
                    <CloudflareIcon
                        size={20}
                        mono={app.isSyncing}
                        class="transition-all duration-500 {app.isSyncing
                            ? 'text-emerald-400 animate-pulse scale-110'
                            : showSyncHistory
                              ? 'text-orange-400'
                              : 'text-slate-400 group-hover:text-orange-400'}"
                    />
                    {#if app.isSyncing}
                        <span class="absolute -top-1 -right-1 flex h-2.5 w-2.5">
                            <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
                            <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-emerald-500"></span>
                        </span>
                    {/if}
                    {#if !app.isSyncing && syncLogs.length > 0}
                        <span class="absolute -top-1 -right-1 flex h-2 w-2">
                            <span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
                        </span>
                    {/if}
                </div>
            </button>

            {#if showSyncHistory}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-10" onclick={() => (showSyncHistory = false)}></div>
                <div
                    class="absolute right-0 top-full mt-2 w-80 bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-200"
                >
                    <div class="p-4 border-b border-slate-800 flex justify-between items-center bg-slate-800/50">
                        <h3 class="font-bold text-slate-100 flex items-center gap-2">
                            <CloudflareIcon size={16} class="text-orange-400" />
                            Sincronización Cloudflare
                        </h3>
                        <div class="flex items-center gap-2">
                            <button
                                type="button"
                                onclick={handleManualSync}
                                disabled={app.isSyncing || !app.cloudStatus.configured}
                                title={app.cloudStatus.configured
                                    ? 'Sincronizar ahora con Cloudflare D1'
                                    : 'Nube sin configurar'}
                                class="inline-flex items-center gap-1.5 text-[11px] text-orange-300 hover:text-white bg-orange-500/10 hover:bg-orange-500/20 border border-orange-500/30 rounded-lg px-2 py-1 font-bold uppercase tracking-wider transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
                            >
                                <RefreshCw size={13} class={isManualSync ? 'animate-spin' : ''} />
                                {app.isSyncing ? 'Sync...' : 'Sync'}
                            </button>
                            {#if syncLogs.length > 0}
                                <button
                                    onclick={() => (syncLogs = [])}
                                    class="text-[11px] text-slate-400 hover:text-rose-400 transition-colors uppercase font-bold tracking-wider"
                                >
                                    Limpiar
                                </button>
                            {/if}
                        </div>
                    </div>

                    <!-- Estado de Sincronización -->
                    <div class="p-4 bg-slate-900/40 border-b border-slate-800 space-y-3">
                        {#if !connectivity.online}
                            <div class="flex items-center gap-2 rounded-lg bg-amber-500/10 border border-amber-500/20 px-2.5 py-2 text-[11px] text-amber-300">
                                <WifiOff size={13} class="shrink-0" />
                                <span>Sin conexión a internet. Se reintentará automáticamente.</span>
                            </div>
                        {/if}
                        <div class="flex justify-between items-center text-xs">
                            <span class="text-slate-500 font-medium">Última sincronización:</span>
                            <span class="text-slate-200 font-bold">
                                {#if app.isSyncing}
                                    <span class="flex items-center gap-1.5 text-amber-400">
                                        <Loader2 class="w-3.5 h-3.5 animate-spin" />
                                        Sincronizando...
                                    </span>
                                {:else if lastSyncLocal}
                                    {lastSyncLocal}
                                {:else if lastSyncServerLabel}
                                    {lastSyncServerLabel}
                                {:else}
                                    <span class="text-slate-500">Nunca</span>
                                {/if}
                            </span>
                        </div>
                        {#if app.isSyncing}
                            <p class="text-[11px] text-slate-500">Sincronizando cambios con la nube...</p>
                        {:else if lastSyncBatch.length > 0}
                            <p class="text-[11px] {lastSyncFailed ? 'text-rose-300' : 'text-slate-400'}">
                                {#if lastSyncFailed}
                                    La última sincronización tuvo un problema.
                                {:else if lastSyncRecords > 0}
                                    Se sincronizaron
                                    <span class="font-bold text-slate-200">{lastSyncRecords}</span>
                                    {lastSyncRecords === 1 ? 'registro' : 'registros'} en el último cambio.
                                {:else}
                                    Sin cambios pendientes · todo al día.
                                {/if}
                            </p>
                        {:else}
                            <p class="text-[11px] text-slate-500">Sin actividad en esta sesión.</p>
                        {/if}
                    </div>

                    <div class="max-h-[350px] overflow-y-auto custom-scrollbar">
                        {#if syncLogs.length === 0}
                            <div class="p-8 text-center bg-slate-900">
                                <div class="w-12 h-12 bg-slate-800 rounded-full flex items-center justify-center mx-auto mb-3">
                                    <CloudflareIcon size={20} class="text-slate-600" />
                                </div>
                                <p class="text-slate-500 text-sm">Sin sincronizaciones recientes</p>
                                <p class="text-slate-600 text-xs mt-1">Se registrarán automáticamente</p>
                            </div>
                        {:else}
                            <div class="divide-y divide-slate-800">
                                {#each syncLogs as log}
                                    {@const logId = `${log.table}-${log.action}-${log.time}`}
                                    {@const isExpanded = expandedLogId === logId}
                                    <div class="p-3 hover:bg-slate-800/50 transition-colors">
                                        <!-- svelte-ignore a11y_click_events_have_key_events -->
                                        <!-- svelte-ignore a11y_no_static_element_interactions -->
                                        <div
                                            role="button"
                                            tabindex="0"
                                            class="flex items-start gap-3 cursor-pointer"
                                            onclick={() => (expandedLogId = isExpanded ? null : logId)}
                                        >
                                            <div
                                                class="mt-0.5 w-7 h-7 rounded-lg flex items-center justify-center shrink-0 {log.status ===
                                                'success'
                                                    ? 'bg-emerald-500/10 text-emerald-400'
                                                    : log.status === 'error'
                                                      ? 'bg-rose-500/10 text-rose-500'
                                                      : log.status === 'info'
                                                        ? 'bg-slate-500/10 text-slate-400'
                                                        : 'bg-amber-500/10 text-amber-400 animate-pulse'}"
                                            >
                                                {#if log.status === 'success'}
                                                    <Check size={14} />
                                                {:else if log.status === 'error'}
                                                    <AlertCircle size={14} />
                                                {:else if log.status === 'info'}
                                                    <Cloud size={14} />
                                                {:else}
                                                    <RefreshCw size={14} class="animate-spin" />
                                                {/if}
                                            </div>
                                            <div class="flex-1 min-w-0">
                                                <p class="text-xs text-slate-300 truncate font-medium">
                                                    {log.details}
                                                </p>
                                                <p class="text-[10px] text-slate-500 mt-1 font-mono">
                                                    {log.time} {log.records > 0 ? `· ${log.records} registros` : ''}
                                                </p>
                                                {#if isExpanded}
                                                    <div class="mt-2 p-2 bg-slate-800/50 rounded-lg border border-slate-700">
                                                        <div class="grid grid-cols-2 gap-1 text-[10px]">
                                                            <span class="text-slate-500">Tabla:</span>
                                                            <span class="text-slate-300 font-mono">{syncTableLabels[log.table] ?? log.table}</span>
                                                            <span class="text-slate-500">Acción:</span>
                                                            <span class="text-slate-300 font-mono capitalize">
                                                                {log.action === 'push'
                                                                    ? '↑ Subida'
                                                                    : log.action === 'pull'
                                                                      ? '↓ Bajada'
                                                                      : log.action === 'delete'
                                                                        ? '🗑️ Eliminada'
                                                                        : 'Sync'}
                                                            </span>
                                                            <span class="text-slate-500">Registros:</span>
                                                            <span class="text-slate-300 font-mono">{log.records}</span>
                                                            <span class="text-slate-500">Estado:</span>
                                                            <span
                                                                class="font-mono {log.status === 'success'
                                                                    ? 'text-emerald-400'
                                                                    : log.status === 'error'
                                                                      ? 'text-rose-400'
                                                                      : 'text-slate-400'}"
                                                            >
                                                                {log.status === 'success'
                                                                    ? '✓ Exitoso'
                                                                    : log.status === 'error'
                                                                      ? '✗ Error'
                                                                      : log.status === 'info'
                                                                        ? 'ℹ Info'
                                                                        : '⏳ Proceso'}
                                                            </span>
                                                        </div>
                                                    </div>
                                                {/if}
                                            </div>
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>

                    <div class="p-3 bg-slate-800/30 text-center border-t border-slate-800">
                        <p class="text-[10px] text-slate-500">
                            {app.isSyncing ? 'Sincronizando...' : `Última sync: ${syncLogs.length > 0 ? syncLogs[0].time : 'Nunca'}`}
                        </p>
                    </div>
                </div>
            {/if}
        </div>

        <!-- Notificaciones -->
        <div class="relative">
            <button
                class="relative p-2 rounded-xl transition-all duration-300 {showNotifications
                    ? 'bg-slate-900 text-indigo-400'
                    : 'text-slate-400 hover:text-indigo-400 hover:bg-slate-900'}"
                onclick={() => {
                    showNotifications = !showNotifications;
                    showWhatsappHistory = false;
                    showAccentMenu = false;
                    showGdMenu = false;
                    showLogoEffectMenu = false;
                }}
            >
                <Bell size={20} class={unreadCount > 0 ? 'animate-bell-ring' : ''} />
                {#if unreadCount > 0}
                    <span
                        class="absolute top-1.5 right-1.5 w-4 h-4 bg-rose-500 text-white text-[10px] font-bold rounded-full border-2 border-slate-900 flex items-center justify-center"
                    >
                        {unreadCount > 9 ? '9+' : unreadCount}
                    </span>
                {/if}
            </button>

            {#if showNotifications}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-10" onclick={() => (showNotifications = false)}></div>
                <div
                    class="absolute right-0 top-full mt-2 w-80 bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl z-20 overflow-hidden animate-in fade-in zoom-in-95 duration-200"
                >
                    <div class="p-4 border-b border-slate-800 flex justify-between items-center bg-slate-800/50">
                        <h3 class="font-bold text-slate-100 flex items-center gap-2">
                            Notificaciones
                            {#if unreadCount > 0}
                                <span class="text-[10px] bg-indigo-500/20 text-indigo-400 px-2 py-0.5 rounded-full">Nuevas</span>
                            {/if}
                        </h3>
                        <button
                            onclick={() => app.clearNotifications()}
                            class="text-[11px] text-slate-400 hover:text-rose-400 transition-colors uppercase font-bold tracking-wider"
                        >
                            Limpiar
                        </button>
                    </div>

                    <div class="max-h-[400px] overflow-y-auto custom-scrollbar">
                        {#if app.notifications.length === 0}
                            <div class="p-8 text-center bg-slate-900">
                                <div class="w-12 h-12 bg-slate-800 rounded-full flex items-center justify-center mx-auto mb-3">
                                    <Bell class="text-slate-600" size={20} />
                                </div>
                                <p class="text-slate-500 text-sm">No hay notificaciones</p>
                            </div>
                        {:else}
                            <div class="divide-y divide-slate-800">
                                {#each app.notifications as notif (notif.id)}
                                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                                    <div
                                        role="button"
                                        tabindex="0"
                                        class="p-4 transition-colors cursor-pointer group relative {notif.read
                                            ? 'bg-transparent opacity-60'
                                            : 'bg-indigo-500/5 hover:bg-indigo-500/10'}"
                                        onclick={() => app.markAsRead(notif.id)}
                                    >
                                        <div class="flex gap-3">
                                            <div
                                                class="mt-0.5 w-8 h-8 rounded-lg flex items-center justify-center shrink-0 {notif.type ===
                                                'error'
                                                    ? 'bg-rose-500/10 text-rose-500'
                                                    : notif.type === 'warning'
                                                      ? 'bg-amber-500/10 text-amber-500'
                                                      : 'bg-indigo-500/10 text-indigo-400'}"
                                            >
                                                <Bell size={16} />
                                            </div>
                                            <div class="flex-1">
                                                <p class="text-sm font-bold leading-tight mb-1 {notif.read ? 'text-slate-400' : 'text-slate-200'}">
                                                    {notif.title}
                                                </p>
                                                <p class="text-xs text-slate-400 line-clamp-2">
                                                    {notif.message}
                                                </p>
                                                <p class="text-[10px] text-slate-500 mt-2 font-medium">
                                                    {formatDistanceToNow(notif.timestamp)}
                                                </p>
                                            </div>
                                            {#if !notif.read}
                                                <div
                                                    class="absolute top-4 right-4 w-2 h-2 bg-indigo-500 rounded-full shadow-[0_0_8px_rgba(99,102,241,0.6)]"></div>
                                            {/if}
                                        </div>
                                    </div>
                                {/each}
                            </div>
                        {/if}
                    </div>

                    {#if app.notifications.length > 0}
                        <div class="p-3 bg-slate-800/30 text-center border-t border-slate-800">
                            <button
                                onclick={() => push('/admin')}
                                class="text-xs font-bold text-indigo-400 hover:text-indigo-300 transition-colors"
                            >
                                Ver todos los registros
                            </button>
                        </div>
                    {/if}
                </div>
            {/if}
        </div>
        <!-- Selector de Acento -->
        <div class="relative">
            <button
                onclick={() => {
                    showAccentMenu = !showAccentMenu;
                    showNotifications = false;
                    isPrinterModalOpen = false;
                    showGdMenu = false;
                    showLogoEffectMenu = false;
                }}
                class="p-2 rounded-xl transition-all duration-300 {showAccentMenu
                    ? 'bg-slate-900'
                    : 'text-slate-400 hover:text-indigo-400 hover:bg-slate-900'}"
                title="Cambiar color de énfasis"
            >
                <Palette size={20} style="color: {app.accentColor}" />
            </button>

            {#if showAccentMenu}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-[90]" onclick={() => (showAccentMenu = false)}></div>
                <div
                    class="absolute right-0 top-full mt-2 w-48 bg-slate-900 border border-slate-700 rounded-xl shadow-2xl z-[100] p-3 animate-in fade-in zoom-in-95 duration-200"
                >
                    <p class="text-xs text-slate-400 mb-2 font-medium px-1">Color de Énfasis</p>
                    <div class="grid grid-cols-4 gap-2">
                        {#each accentOptions as color (color)}
                            <button
                                onclick={() => app.setAccentColor(color)}
                                class="w-8 h-8 rounded-full border flex items-center justify-center transition-transform hover:scale-110 {app.accentColor ===
                                color
                                    ? 'border-white ring-2 ring-white/20'
                                    : 'border-transparent'}"
                                style="background-color: {color}"
                                title={color}
                            >
                                {#if app.accentColor === color}
                                    <Check size={12} class="text-white drop-shadow-md" />
                                {/if}
                            </button>
                        {/each}
                    </div>
                </div>
            {/if}
        </div>

        <!-- Printer Configuration Button - Hidden on mobile -->
        <div class="hidden lg:relative lg:block">
            <button
                onclick={() => {
                    isPrinterModalOpen = true;
                    showNotifications = false;
                    showAccentMenu = false;
                    showGdMenu = false;
                    loadPrinters();
                }}
                class="p-2 rounded-xl transition-all duration-300 {isPrinterModalOpen
                    ? 'bg-slate-900 text-indigo-400'
                    : 'text-slate-400 hover:text-indigo-400 hover:bg-slate-900'}"
                title="Configurar impresora térmica"
            >
                <Printer size={20} class={app.defaultPrinter ? 'text-indigo-400' : 'text-slate-400'} />
                {#if app.defaultPrinter}
                    <span class="absolute -top-1 -right-1 flex h-2 w-2">
                        <span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
                    </span>
                {/if}
            </button>
        </div>

        <div class="h-6 w-px bg-slate-900 mx-2"></div>

        <!-- User Menu -->
        <div class="relative">
            <button
                onclick={() => {
                    showUserMenu = !showUserMenu;
                    showNotifications = false;
                    showAccentMenu = false;
                    showWhatsappHistory = false;
                    showGdMenu = false;
                    showLogoEffectMenu = false;
                }}
                class="flex items-center space-x-3 p-1 pr-3 hover:bg-slate-900 rounded-xl transition-colors"
                title="Menú de usuario"
            >
                <div class="w-8 h-8 rounded-lg bg-slate-900 text-indigo-400 flex items-center justify-center overflow-hidden border border-slate-800">
                    {#if app.user?.photo_url}
                        <img
                            src={resolvedPhoto || ''}
                            alt={app.user.username}
                            class="w-full h-full object-cover"
                            onerror={(e) => {
                                (e.currentTarget as HTMLImageElement).src =
                                    'https://ui-avatars.com/api/?name=' +
                                    encodeURIComponent(app.user?.username || 'Admin') +
                                    '&background=random';
                            }}
                        />
                    {:else}
                        <User size={18} />
                    {/if}
                </div>
                <span class="text-sm font-semibold text-slate-300">{app.user?.username || 'Admin'}</span>
                <svg class="w-4 h-4 text-slate-400 ml-1" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                    <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7" /></svg
                >
            </button>

            {#if showUserMenu}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div class="fixed inset-0 z-[90]" onclick={() => (showUserMenu = false)}></div>
                <div
                    class="absolute right-0 top-full mt-2 w-56 bg-slate-900 border border-slate-700 rounded-xl shadow-2xl z-[100] overflow-hidden animate-in fade-in zoom-in-95 duration-200"
                >
                    <!-- User Info -->
                    <div class="p-4 border-b border-slate-800 bg-slate-800/50">
                        <p class="text-sm font-bold text-slate-100">{app.user?.full_name || app.user?.username || 'Admin'}</p>
                        <p class="text-xs text-slate-400 mt-1">
                            {app.user?.role === 'admin' ? 'Administrador' : app.user?.role || 'Usuario'}
                        </p>
                    </div>

                    <!-- Menu Options -->
                    <div class="p-2">
                        <!-- Quick User Switch -->
                        <div class="px-2 py-1.5 mb-1">
                            <p class="text-[10px] font-bold text-slate-500 uppercase tracking-wider mb-1">Cambiar usuario</p>
                            <div class="space-y-0.5 max-h-40 overflow-y-auto custom-scrollbar">
                                {#each availableUsers.filter((u) => u.id !== app.user?.id) as u (u.id)}
                                    <button
                                        onclick={() => handleSwitchUser(u)}
                                        class="w-full flex items-center gap-2 px-2 py-1.5 rounded-lg text-sm text-slate-300 hover:bg-slate-800 hover:text-slate-100 transition-colors"
                                    >
                                        <div
                                            class="w-6 h-6 rounded-full flex items-center justify-center text-[10px] font-bold {u.role ===
                                            'admin'
                                                ? 'bg-indigo-500/20 text-indigo-400'
                                                : 'bg-slate-700 text-slate-400'}"
                                        >
                                            {u.full_name.charAt(0).toUpperCase()}
                                        </div>
                                        <span class="truncate flex-1 text-left">{u.full_name}</span>
                                        {#if u.has_password}
                                            <Lock size={10} class="text-slate-500" />
                                        {/if}
                                    </button>
                                {/each}
                            </div>
                        </div>

                        {#if isAdmin}
                            <button
                                onclick={() => {
                                    showUserMenu = false;
                                    push('/admin');
                                }}
                                class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm text-slate-300 hover:bg-slate-800 hover:text-slate-100 transition-colors"
                            >
                                <Settings size={16} />
                                <span>Panel de Administración</span>
                            </button>
                        {/if}
                    </div>

                    <!-- Logout -->
                    <div class="p-2 border-t border-slate-800">
                        <button
                            onclick={() => {
                                showUserMenu = false;
                                showLogoutConfirm = true;
                            }}
                            class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm text-rose-400 hover:bg-rose-500/10 hover:text-rose-300 transition-colors"
                        >
                            <LogOut size={16} />
                            <span>Cerrar sesión</span>
                        </button>
                    </div>
                </div>
            {/if}
        </div>
    </div>
</header>

<!-- Printer Configuration Modal -->
{#if isPrinterModalOpen}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => (isPrinterModalOpen = false)}></div>
        <div
            class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-md relative z-10 animate-in zoom-in-95 duration-200"
        >
            <div class="flex justify-between items-center mb-6">
                <div class="flex items-center gap-3">
                    <div class="w-10 h-10 bg-indigo-500/10 rounded-xl flex items-center justify-center border border-indigo-500/20">
                        <Printer class="text-indigo-400" size={20} />
                    </div>
                    <div>
                        <h3 class="text-xl font-bold text-slate-100 leading-tight">Impresora por Defecto</h3>
                        <p class="text-slate-400 text-xs">Selecciona la impresora para recibos térmicos.</p>
                    </div>
                </div>
                <button
                    onclick={() => (isPrinterModalOpen = false)}
                    class="p-2 hover:bg-slate-800 rounded-lg text-slate-400 transition-colors"
                >
                    <X size={20} />
                </button>
            </div>

            <div class="space-y-3">
                <div class="max-h-[300px] overflow-y-auto pr-2 custom-scrollbar">
                    {#if isLoadingPrinters}
                        <div class="flex flex-col items-center py-8">
                            <Loader2 class="w-8 h-8 text-indigo-500 animate-spin mb-3" />
                            <p class="text-slate-400 text-sm">Cargando impresoras...</p>
                        </div>
                    {:else if availablePrinters.length === 0}
                        <div class="text-center py-8 bg-slate-800/50 rounded-xl border border-dashed border-slate-700">
                            <Settings class="mx-auto text-slate-600 mb-2" size={32} />
                            <p class="text-slate-500 text-sm">No se encontraron impresoras instaladas.</p>
                        </div>
                    {:else}
                        <div class="grid gap-2">
                            <button
                                onclick={() => app.setDefaultPrinter(null)}
                                class="flex items-center justify-between p-3 rounded-xl border transition-all {app
                                    .defaultPrinter === null
                                    ? 'bg-indigo-500/20 border-indigo-500 text-indigo-100'
                                    : 'bg-slate-800/50 border-slate-700 text-slate-300 hover:bg-slate-800 hover:border-slate-600'}"
                            >
                                <div class="flex items-center gap-3">
                                    <X size={18} class={app.defaultPrinter === null ? 'text-indigo-400' : 'text-slate-500'} />
                                    <span class="font-semibold text-sm">Ninguna (Mostrar diálogo)</span>
                                </div>
                                {#if app.defaultPrinter === null}
                                    <Check size={18} class="text-indigo-400" />
                                {/if}
                            </button>

                            {#each availablePrinters as printer (printer.name)}
                                <button
                                    onclick={() => app.setDefaultPrinter(printer.name)}
                                    class="flex items-center justify-between p-3 rounded-xl border transition-all {app
                                        .defaultPrinter === printer.name
                                        ? 'bg-indigo-500/20 border-indigo-500 text-indigo-100'
                                        : 'bg-slate-800/50 border-slate-700 text-slate-300 hover:bg-slate-800 hover:border-slate-600'}"
                                >
                                    <div class="flex items-center gap-3 overflow-hidden">
                                        <Printer
                                            size={18}
                                            class={app.defaultPrinter === printer.name ? 'text-indigo-400' : 'text-slate-500'}
                                        />
                                        <span class="font-semibold text-sm truncate">{printer.name}</span>
                                    </div>
                                    {#if app.defaultPrinter === printer.name}
                                        <Check size={18} class="text-indigo-400" />
                                    {/if}
                                </button>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>

            <div class="mt-8 flex gap-3">
                <button
                    onclick={loadPrinters}
                    class="flex-1 px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 font-bold rounded-xl transition-colors text-sm border border-slate-700"
                >
                    Refrescar Lista
                </button>
                <button
                    onclick={() => (isPrinterModalOpen = false)}
                    class="flex-1 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white font-bold rounded-xl transition-all shadow-lg active:scale-95 text-sm"
                >
                    Cerrar
                </button>
            </div>
        </div>
    </div>
{/if}

<!-- Logout Confirmation Modal -->
{#if showLogoutConfirm}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => (showLogoutConfirm = false)}></div>
        <div
            class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200"
        >
            <div class="flex flex-col items-center text-center">
                <div class="w-16 h-16 rounded-full bg-rose-500/10 flex items-center justify-center text-rose-500 mb-4">
                    <LogOut size={32} />
                </div>
                <h3 class="text-xl font-bold text-white mb-2">¿Cerrar Sesión?</h3>
                <p class="text-slate-400 mb-8 text-sm">Estás a punto de salir del sistema. ¿Deseas continuar?</p>
                <div class="flex w-full gap-3">
                    <button
                        onclick={() => (showLogoutConfirm = false)}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-slate-800 text-slate-300 font-semibold hover:bg-slate-700 transition-colors"
                    >
                        Cancelar
                    </button>
                    <button
                        onclick={handleLogout}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-gradient-to-r from-rose-500 to-pink-600 text-white font-semibold hover:opacity-90 transition-opacity shadow-lg shadow-rose-500/20"
                    >
                        Confirmar
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<!-- User Switch Password Modal -->
{#if showUserSwitcher && selectedSwitchUser}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => {
                showUserSwitcher = false;
                selectedSwitchUser = null;
            }}></div>
        <div
            class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200"
        >
            <div class="flex flex-col items-center text-center">
                <div class="w-16 h-16 rounded-full bg-indigo-500/10 flex items-center justify-center text-indigo-400 mb-4">
                    <Users size={32} />
                </div>
                <h3 class="text-xl font-bold text-white mb-1">Cambiar a</h3>
                <p class="text-lg font-semibold text-indigo-400 mb-4">{selectedSwitchUser.full_name}</p>

                <div class="w-full mb-4">
                    <label class="block text-sm font-medium text-slate-400 mb-1.5" for="switch-password">Contraseña</label>
                    <div class="relative">
                        <Lock size={16} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                        <!-- svelte-ignore a11y_autofocus -->
                        <input
                            id="switch-password"
                            type="password"
                            value={switchPassword}
                            oninput={(e) => {
                                switchPassword = e.currentTarget.value;
                                switchError = '';
                            }}
                            onkeydown={(e) => e.key === 'Enter' && confirmSwitchUser()}
                            class="w-full bg-slate-800 border border-slate-700 rounded-xl pl-9 pr-3 py-2.5 text-white focus:outline-none focus:border-indigo-500 transition-colors"
                            placeholder="Ingresa la contraseña"
                            autofocus
                        />
                    </div>
                    {#if switchError}
                        <p class="text-xs text-rose-400 mt-2 flex items-center gap-1">
                            <AlertCircle size={12} />
                            {switchError}
                        </p>
                    {/if}
                </div>

                <div class="flex w-full gap-3">
                    <button
                        onclick={() => {
                            showUserSwitcher = false;
                            selectedSwitchUser = null;
                            switchPassword = '';
                        }}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-slate-800 text-slate-300 font-semibold hover:bg-slate-700 transition-colors"
                    >
                        Cancelar
                    </button>
                    <button
                        onclick={confirmSwitchUser}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-gradient-to-r from-indigo-500 to-purple-600 text-white font-semibold hover:opacity-90 transition-opacity shadow-lg shadow-indigo-500/20 flex items-center justify-center gap-2"
                    >
                        <Users size={16} />
                        Cambiar
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
