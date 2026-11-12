<script lang="ts">
    import { onMount } from 'svelte';
    import { app } from '../../lib/app-store.svelte';
    import { performCloudSyncAuto, refreshCloudStatus } from '../../lib/cloud-sync';

    onMount(() => {
        const tick = async () => {
            if (app.syncPaused || app.isSyncing) return;
            const status = await refreshCloudStatus();
            if (!status.configured) return;
            try {
                await performCloudSyncAuto();
            } catch (error) {
                console.error('❌ Error en sincronización automática:', error);
            }
        };

        tick();
        const intervalId = setInterval(tick, 30000);
        return () => clearInterval(intervalId);
    });
</script>
