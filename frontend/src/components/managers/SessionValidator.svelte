<script lang="ts">
    import { untrack } from 'svelte';
    import { UserService } from '../../../bindings/gympro';
    import { app } from '../../lib/app-store.svelte';

    // Session Validator: comprueba que el usuario de la sesión sigue en la BD.
    // Evita sesiones huérfanas de usuarios borrados (deps = [hasHydrated] en React).
    let hydrated = $derived(app.hasHydrated);

    $effect(() => {
        if (!hydrated) return;

        const user = untrack(() => app.user);
        if (!user) return;

        (async () => {
            try {
                const users = (await UserService.GetUsers()) ?? [];
                if (!users.some((u) => u.id === user.id)) {
                    console.warn('[SessionValidator] Current user no longer exists in DB. Forcing logout.');
                    app.logout();
                }
            } catch (error) {
                console.warn('[SessionValidator] Error validating session:', error);
            }
        })();
    });
</script>
