<script lang="ts">
    import { replace } from 'svelte-spa-router';
    import AutoActivation from '../components/activation/AutoActivation.svelte';
    import ActivationBypassShortcut from '../components/activation/ActivationBypassShortcut.svelte';

    function handleActivationSuccess() {
        // Redirect to login page instead of home, so the user can sign in
        replace('/login');
    }
</script>

<AutoActivation onActivationSuccess={handleActivationSuccess} />
<ActivationBypassShortcut />
