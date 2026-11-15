<script lang="ts">
    import { onMount } from 'svelte';
    import { runAutomaticGoogleDriveBackupIfNeeded } from '../../lib/google-drive';
    import { app } from '../../lib/app-store.svelte';

    function maybeBackup() {
        // El respaldo con Google está desactivado por defecto; no debe correr
        // en segundo plano mientras la función esté apagada.
        if (!app.googleDriveEnabled) return;
        runAutomaticGoogleDriveBackupIfNeeded();
    }

    onMount(() => {
        // Chequeo inicial (5 segundos) y luego cada 5 minutos
        const timeoutId = setTimeout(() => {
            console.log('⏰ GD_BACKUP: Checking for pending backups...');
            maybeBackup();
        }, 5000);

        const intervalId = setInterval(() => {
            console.log('⏰ GD_BACKUP: Running periodic backup check...');
            maybeBackup();
        }, 300000);

        return () => {
            clearTimeout(timeoutId);
            clearInterval(intervalId);
        };
    });
</script>
