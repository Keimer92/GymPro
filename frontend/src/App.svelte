<script lang="ts">
    import Router, { type RouteDefinition } from 'svelte-spa-router';
    import { Toaster } from 'svelte-sonner';
    import ActivationPage from './pages/ActivationPage.svelte';
    import AppShell from './components/layout/AppShell.svelte';
    import LoginGate from './components/layout/LoginGate.svelte';
    import SessionValidator from './components/managers/SessionValidator.svelte';
    import BackgroundSync from './components/managers/BackgroundSync.svelte';
    import WhatsappManager from './components/managers/WhatsappManager.svelte';
    import GoogleDriveBackupManager from './components/managers/GoogleDriveBackupManager.svelte';
    import DevActivationShortcut from './components/activation/DevActivationShortcut.svelte';

    const routes: RouteDefinition = {
        '/activation': ActivationPage,
        '/login': LoginGate,
        '*': AppShell,
    };
</script>

<Toaster position="top-center" richColors />
<SessionValidator />
<BackgroundSync />
<WhatsappManager />
<GoogleDriveBackupManager />
<DevActivationShortcut />

<Router {routes} />
