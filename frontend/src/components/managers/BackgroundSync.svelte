<script lang="ts">
    import { onMount } from 'svelte';
    import { app } from '../../lib/app-store.svelte';
    import { onEvent } from '../../lib/events';
    import { performCloudSyncAuto, refreshCloudStatus } from '../../lib/cloud-sync';
    import { connectivity } from '../../lib/connectivity.svelte';

    let disposed = false;
    let syncTimer: ReturnType<typeof setTimeout> | null = null;
    let pendingSync = false;
    let wasSyncing = app.isSyncing;
    let wasSyncPaused = app.syncPaused;

    // Reintento con espera creciente tras un fallo de red. La app ahora arranca
    // con Windows, así que es normal que el primer sync ocurra antes de que el
    // equipo tenga red/DNS: sin este reintento, el sync no volvía a intentarse
    // hasta que el usuario hiciera un cambio local.
    // Los primeros reintentos son cortos: al abrir por primera vez el equipo
    // puede tardar unos segundos en tener red, y no queremos que el usuario
    // espere minutos a que aparezcan sus datos.
    const RETRY_INICIAL_MS = 5_000;
    const RETRY_MAX_MS = 300_000;
    // Sincronización periódica: aunque el canal WebSocket en tiempo real falle
    // (o no esté desplegado), las máquinas siguen intercambiando cambios cada
    // cierto tiempo. Sin esto, un equipo solo recibía los datos del otro cuando
    // hacía un cambio local propio.
    const PERIODIC_MS = 90_000;
    let retryDelay = RETRY_INICIAL_MS;

    function scheduleSync(delayMs = 250) {
        if (disposed) return;
        if (syncTimer) clearTimeout(syncTimer);
        syncTimer = setTimeout(() => {
            syncTimer = null;
            void syncNow();
        }, delayMs);
    }

    async function syncNow() {
        if (disposed || app.syncPaused) return;
        if (app.isSyncing) {
            pendingSync = true;
            return;
        }

        const status = await refreshCloudStatus();
        if (disposed || app.syncPaused || !status.configured) return;
        if (app.isSyncing) {
            pendingSync = true;
            return;
        }

        pendingSync = false;
        try {
            await performCloudSyncAuto();
        } catch (error) {
            console.error('Error en sincronización automática:', error);
        } finally {
            if (pendingSync && !app.syncPaused) {
                pendingSync = false;
                scheduleSync(150);
            }
        }
    }

    $effect(() => {
        if (app.localDbChangeTrigger > 0) scheduleSync(350);
    });

    // Activación, inicio de sesión o cualquier acción que pida datos frescos:
    // sincroniza de inmediato en lugar de esperar al ciclo periódico.
    $effect(() => {
        if (app.syncRequestTrigger > 0) {
            retryDelay = RETRY_INICIAL_MS;
            scheduleSync(0);
        }
    });

    // Si el arranque coincidió con una caída de red, al volver la conexión se
    // sincroniza sin esperar el reintento programado.
    let wasOnline = connectivity.online;
    $effect(() => {
        const online = connectivity.online;
        if (!wasOnline && online) {
            retryDelay = RETRY_INICIAL_MS;
            scheduleSync(0);
        }
        wasOnline = online;
    });

    $effect(() => {
        const syncing = app.isSyncing;
        if (wasSyncing && !syncing && pendingSync && !app.syncPaused) {
            pendingSync = false;
            scheduleSync(100);
        }
        wasSyncing = syncing;
    });

    $effect(() => {
        const paused = app.syncPaused;
        if (wasSyncPaused && !paused) scheduleSync(0);
        wasSyncPaused = paused;
    });

    onMount(() => {
        const offRemoteChange = onEvent('d1-remote-change', () => {
            if (!app.syncPaused) scheduleSync(150);
        });
        const offRealtimeStatus = onEvent<{ connected?: boolean }>('d1-realtime-status', (payload) => {
            app.setCloudStatus({
                ...app.cloudStatus,
                realtimeConnected: Boolean(payload?.connected),
            });
        });
        const offSyncError = onEvent('d1-sync-error', () => {
            if (disposed || app.syncPaused) return;
            scheduleSync(retryDelay);
            retryDelay = Math.min(retryDelay * 2, RETRY_MAX_MS);
        });
        const offSyncComplete = onEvent('d1-sync-complete', () => {
            retryDelay = RETRY_INICIAL_MS;
        });

        scheduleSync(0);
        const periodic = setInterval(() => {
            if (!disposed && !app.syncPaused) scheduleSync(0);
        }, PERIODIC_MS);
        return () => {
            disposed = true;
            if (syncTimer) clearTimeout(syncTimer);
            clearInterval(periodic);
            offRemoteChange();
            offRealtimeStatus();
            offSyncError();
            offSyncComplete();
        };
    });
</script>
