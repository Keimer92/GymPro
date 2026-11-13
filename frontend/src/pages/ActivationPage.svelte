<script lang="ts">
    import { replace } from 'svelte-spa-router';
    import AutoActivation from '../components/activation/AutoActivation.svelte';
    import ActivationBypassShortcut from '../components/activation/ActivationBypassShortcut.svelte';
    import { app } from '../lib/app-store.svelte';

    function handleActivationSuccess() {
        // La activación es el primer momento en que la app puede usarse: se pide
        // el sync ya para que los datos de la nube estén al iniciar sesión.
        app.requestSync();
        // Redirect to login page instead of home, so the user can sign in
        replace('/login');
    }
</script>

<AutoActivation onActivationSuccess={handleActivationSuccess} />
<ActivationBypassShortcut />
