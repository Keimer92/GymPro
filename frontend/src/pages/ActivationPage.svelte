<script lang="ts">
    import { onMount } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import AutoActivation from '../components/activation/AutoActivation.svelte';
    import { devActivationTestEnabled } from '../lib/dev-activation';

    // TEMPORAL (revisión de la Fase 3): en desarrollo esta página se salta para
    // poder recorrer la app sin licencia, excepto al probar el acceso de activación.
    const devSkipActivation = import.meta.env.MODE === 'development' && !devActivationTestEnabled;

    onMount(() => {
        if (devSkipActivation) replace('/login');
    });

    function handleActivationSuccess() {
        // Redirect to login page instead of home, so the user can sign in
        replace('/login');
    }
</script>

{#if !devSkipActivation}
    <AutoActivation onActivationSuccess={handleActivationSuccess} />
{/if}
