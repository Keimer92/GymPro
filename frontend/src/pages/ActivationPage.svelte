<script lang="ts">
    import { onMount } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import AutoActivation from '../components/activation/AutoActivation.svelte';

    // TEMPORAL (revisión de la Fase 3): en desarrollo esta página se salta para
    // poder recorrer la app sin licencia. `wails3 build` compila con DEV=false y
    // la activación queda intacta.
    const devSkipActivation = import.meta.env.DEV;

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
