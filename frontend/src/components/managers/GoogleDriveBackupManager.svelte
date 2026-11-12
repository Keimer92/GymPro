<script lang="ts">
    import { onMount } from 'svelte';
    import { runAutomaticGoogleDriveBackupIfNeeded } from '../../lib/google-drive';

    onMount(() => {
        // Chequeo inicial (5 segundos) y luego cada 5 minutos
        const timeoutId = setTimeout(() => {
            console.log('⏰ GD_BACKUP: Checking for pending backups...');
            runAutomaticGoogleDriveBackupIfNeeded();
        }, 5000);

        const intervalId = setInterval(() => {
            console.log('⏰ GD_BACKUP: Running periodic backup check...');
            runAutomaticGoogleDriveBackupIfNeeded();
        }, 300000);

        return () => {
            clearTimeout(timeoutId);
            clearInterval(intervalId);
        };
    });
</script>
