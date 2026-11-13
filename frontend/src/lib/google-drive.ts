import { BackupService } from '../../bindings/gympro';
import { connectivity } from './connectivity.svelte';

export const GOOGLE_DRIVE_SETTINGS_KEY = 'gympro-google-drive-settings';

// Default Client ID and Secret for GymPro Desktop Apps
// (configured for loopback / static helper callbacks)
export const DEFAULT_CLIENT_ID =
    import.meta.env.VITE_GOOGLE_CLIENT_ID || '495262715252-op4e6248kcpdh1fejcvg8bc4i9ao0qpa.apps.googleusercontent.com';
export const DEFAULT_CLIENT_SECRET =
    import.meta.env.VITE_GOOGLE_CLIENT_SECRET || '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';
export const OAUTH_REDIRECT_URI = 'http://localhost:51733/callback';

export interface GoogleDriveSettings {
    clientId: string;
    backupEnabled: boolean;
    backupInterval: number; // in hours
    lastBackupTime: string | null;
    accessToken: string | null;
    refreshToken: string | null;
    tokenExpiry: number | null; // Timestamp
    deviceName: string;
    googleUserEmail: string | null;
    googleUserName: string | null;
    googleUserProfilePic: string | null;
}

export interface GoogleDriveFile {
    id: string;
    name: string;
    size: number;
    createdTime: string;
    device: string;
}

export function loadGoogleDriveSettings(): GoogleDriveSettings | null {
    const stored = localStorage.getItem(GOOGLE_DRIVE_SETTINGS_KEY);
    if (!stored) return null;
    try {
        return JSON.parse(stored) as GoogleDriveSettings;
    } catch {
        return null;
    }
}

export function saveGoogleDriveSettings(settings: GoogleDriveSettings) {
    localStorage.setItem(GOOGLE_DRIVE_SETTINGS_KEY, JSON.stringify(settings));
}

// Prune old backups in Google Drive keeping only the 3 most recent
export async function pruneOldGoogleDriveBackups(token: string, folderId: string) {
    try {
        console.log('GD_BACKUP: Checking for old backups to prune...');
        const listResponse = await fetch(
            `https://www.googleapis.com/drive/v3/files?q=%27${folderId}%27%20in%20parents%20and%20trashed%3Dfalse&fields=files(id,name,createdTime)&orderBy=createdTime%20desc`,
            { headers: { Authorization: `Bearer ${token}` } }
        );

        if (!listResponse.ok) {
            console.error('GD_BACKUP: Failed to list backups for pruning:', listResponse.statusText);
            return;
        }

        const data = await listResponse.json();
        const files = data.files || [];

        if (files.length > 3) {
            const filesToDelete = files.slice(3);
            console.log(`GD_BACKUP: Found ${filesToDelete.length} old backup(s) to prune.`);

            for (const file of filesToDelete) {
                console.log(`GD_BACKUP: Deleting old backup: ${file.name} (${file.id})...`);
                const deleteResponse = await fetch(`https://www.googleapis.com/drive/v3/files/${file.id}`, {
                    method: 'DELETE',
                    headers: { Authorization: `Bearer ${token}` },
                });
                if (deleteResponse.ok) {
                    console.log(`GD_BACKUP: Successfully pruned old backup: ${file.name}`);
                } else {
                    console.error(`GD_BACKUP: Failed to prune old backup ${file.name}:`, deleteResponse.statusText);
                }
            }
        } else {
            console.log('GD_BACKUP: Backup count is 3 or less. No pruning needed.');
        }
    } catch (e) {
        console.error('GD_BACKUP: Error during old backups pruning:', e);
    }
}

async function resolveBackupsFolderId(token: string): Promise<string> {
    const searchResponse = await fetch(
        `https://www.googleapis.com/drive/v3/files?q=name%3D%27GymPro%20Backups%27%20and%20mimeType%3D%27application%2Fvnd.google-apps.folder%27%20and%20trashed%3Dfalse`,
        { headers: { Authorization: `Bearer ${token}` } }
    );

    let folderId = '';
    if (searchResponse.ok) {
        const data = await searchResponse.json();
        if (data.files && data.files.length > 0) {
            folderId = data.files[0].id;
        }
    }

    if (!folderId) {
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
        if (createResponse.ok) {
            const folder = await createResponse.json();
            folderId = folder.id;
        }
    }

    return folderId;
}

// Background scheduled task check to execute in App
export async function runAutomaticGoogleDriveBackupIfNeeded() {
    const settings = loadGoogleDriveSettings();
    if (!settings) return;

    try {
        if (!settings.backupEnabled || !settings.refreshToken || !settings.accessToken) return;

        const lastBackup = settings.lastBackupTime ? new Date(settings.lastBackupTime).getTime() : 0;
        const intervalMs = settings.backupInterval * 60 * 60 * 1000;

        // If it's not time to backup, skip!
        if (Date.now() - lastBackup < intervalMs) {
            return;
        }

        // Sin internet no se intenta: `lastBackupTime` no se actualiza, así que
        // el respaldo se hace en cuanto vuelva la conexión.
        if (!connectivity.online) {
            console.log('GD_BACKUP: Sin conexión a internet; se reintenta en el próximo ciclo.');
            return;
        }

        console.log('GD_BACKUP: Running scheduled periodic backup to Google Drive...');

        // Step 1: Refresh token to be safe
        const refreshResponse = await fetch('https://oauth2.googleapis.com/token', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: new URLSearchParams({
                client_id: settings.clientId || DEFAULT_CLIENT_ID,
                client_secret: DEFAULT_CLIENT_SECRET,
                refresh_token: settings.refreshToken,
                grant_type: 'refresh_token',
            }),
        });

        if (!refreshResponse.ok) {
            throw new Error(`Token refresh failed: ${refreshResponse.statusText}`);
        }

        const authData = await refreshResponse.json();
        const freshToken = authData.access_token;
        const freshExpiry = Date.now() + authData.expires_in * 1000;

        // Step 2: Create local SQLite backup file copy
        const localBackupPath = await BackupService.CreateBackup(null, null);

        // Step 3: Convert file copy to Base64
        const dbBase64 = await BackupService.ReadFileBase64(localBackupPath);

        // Step 4: Check or Create Google Drive backups folder
        const folderId = await resolveBackupsFolderId(freshToken);
        if (!folderId) {
            throw new Error('Failed to resolve Google Drive folder ID');
        }

        // Step 5: Multipart upload the base64 SQLite file
        const timestampStr = new Date().toISOString();
        const cleanDate = timestampStr.split('T')[0];
        const cleanTime = timestampStr.split('T')[1].slice(0, 8).replace(/:/g, '-');

        const metadata = {
            name: `GymPro_Backup_${settings.deviceName.replace(/\s+/g, '_')}_${cleanDate}_${cleanTime}_Auto.db`,
            parents: [folderId],
            description: JSON.stringify({
                device: settings.deviceName,
                timestamp: timestampStr,
                type: 'scheduled_auto_backup',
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

        const uploadResponse = await fetch('https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart', {
            method: 'POST',
            headers: {
                Authorization: `Bearer ${freshToken}`,
                'Content-Type': `multipart/related; boundary=${boundary}`,
            },
            body: multipartBody,
        });

        if (!uploadResponse.ok) {
            throw new Error(`Upload error: ${uploadResponse.statusText}`);
        }

        // Clean up temp local backup file
        try {
            await BackupService.DeleteBackup(localBackupPath, null);
        } catch (_) {}

        // Step 6: Prune old backups keeping only the 3 most recent
        await pruneOldGoogleDriveBackups(freshToken, folderId);

        // Save updated timestamps
        saveGoogleDriveSettings({
            ...settings,
            accessToken: freshToken,
            tokenExpiry: freshExpiry,
            lastBackupTime: timestampStr,
        });
        console.log('GD_BACKUP: Scheduled periodic backup to Google Drive completed successfully!');
    } catch (err) {
        console.error('GD_BACKUP: Scheduled periodic backup task failed:', err);
    }
}
