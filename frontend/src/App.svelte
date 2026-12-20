<script lang="ts">
    import { onMount } from 'svelte';
    import Router, { type RouteDefinition } from 'svelte-spa-router';
    import { Toaster } from 'svelte-sonner';
    import ActivationPage from './pages/ActivationPage.svelte';
    import AppShell from './components/layout/AppShell.svelte';
    import LoginGate from './components/layout/LoginGate.svelte';
    import SessionValidator from './components/managers/SessionValidator.svelte';
    import BackgroundSync from './components/managers/BackgroundSync.svelte';
    import WhatsappManager from './components/managers/WhatsappManager.svelte';
    import GoogleDriveBackupManager from './components/managers/GoogleDriveBackupManager.svelte';
    import UpdateManager from './components/managers/UpdateManager.svelte';
    import { connectivity } from './lib/connectivity.svelte';

    const routes: RouteDefinition = {
        '/activation': ActivationPage,
        '/login': LoginGate,
        '*': AppShell,
    };

    onMount(() => {
        connectivity.start();
    });
</script>

<Toaster position="top-center" richColors />
<SessionValidator />
<BackgroundSync />
<WhatsappManager />
<GoogleDriveBackupManager />
<UpdateManager />

<Router {routes} />
