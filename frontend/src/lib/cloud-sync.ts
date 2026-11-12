import { CloudService } from '../../bindings/gympro';
import type { Result } from '../../bindings/synckit/syncengine/models';
import { app, emptyCloudStatus, type CloudStatus } from './app-store.svelte';

/** Lee el estado de la nube (config + pendientes) desde el motor de sync local. */
export async function refreshCloudStatus(): Promise<CloudStatus> {
    try {
        const status = await CloudService.GetStatus();
        if (status) {
            const next = { ...emptyCloudStatus(), ...status } as CloudStatus;
            app.setCloudStatus(next);
            return next;
        }
    } catch (error) {
        console.warn('No se pudo leer el estado de la nube:', error);
    }
    return app.cloudStatus;
}

async function run(call: () => Promise<Result | null>): Promise<Result | null> {
    app.setIsSyncing(true);
    try {
        const result = await call();
        await refreshCloudStatus();
        app.triggerRefresh(false);
        return result;
    } finally {
        app.setIsSyncing(false);
    }
}

/** Tick de fondo: el motor respeta el freno de reintentos y el cursor local. */
export function performCloudSyncAuto(): Promise<Result | null> {
    return run(() => CloudService.SyncAuto());
}

/**
 * Sincronización pedida por el usuario contra el Worker + D1 de GymPro.
 * `full` empuja todo el estado local aunque el cursor diga que ya subió.
 */
export function performCloudSync(full = false): Promise<Result | null> {
    return run(() => CloudService.SyncNow(full ? true : null));
}
