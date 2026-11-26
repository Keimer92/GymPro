import { CloudService } from '../../bindings/gympro';
import type { Result } from '../../bindings/github.com/Keimer92/Compass-Go/kit-d1/go/syncengine/models';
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

/**
 * `lastSync` llega del servidor como UTC sin zona ("2026-11-13 17:45:00").
 * `new Date(...)` lo interpretaría como hora local y mostraría un desfase de
 * horas; aquí se normaliza a UTC antes de formatearlo.
 */
export function parseServerTime(value?: string | null): Date | null {
    if (!value) return null;
    const raw = value.trim();
    if (!raw) return null;
    const iso = raw.includes('T') ? raw : raw.replace(' ', 'T');
    const hasZone = /(?:Z|[+-]\d{2}:?\d{2})$/i.test(iso);
    const date = new Date(hasZone ? iso : `${iso}Z`);
    return Number.isNaN(date.getTime()) ? null : date;
}
