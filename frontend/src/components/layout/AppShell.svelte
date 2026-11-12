<script lang="ts">
    import { replace, router } from 'svelte-spa-router';
    import RequireActivation from './RequireActivation.svelte';
    import ProtectedRoute from './ProtectedRoute.svelte';
    import AdminRoute from './AdminRoute.svelte';
    import MainLayout from './MainLayout.svelte';
    import { adminRoutePaths, appRoutes, resolveRoute, shellOutsidePaths } from '../../lib/routes';

    // MainLayout se monta una sola vez: cambiar de página no desmonta el
    // escáner de huella ni el modal de asistencia (como los Routes anidados de React).
    const path = $derived(resolveRoute(router.location));
    const page = $derived(path === null ? undefined : appRoutes[path]);
    const needsAdmin = $derived(path !== null && adminRoutePaths.has(path));

    $effect(() => {
        if (path === null && !shellOutsidePaths.has(router.location.split('?')[0])) replace('/');
    });
</script>

<RequireActivation>
    <ProtectedRoute>
        <MainLayout>
            {#if page}
                {#if needsAdmin}
                    <AdminRoute>
                        <!-- svelte-ignore svelte_component_deprecated -->
                        <svelte:component this={page} />
                    </AdminRoute>
                {:else}
                    <!-- svelte-ignore svelte_component_deprecated -->
                    <svelte:component this={page} />
                {/if}
            {/if}
        </MainLayout>
    </ProtectedRoute>
</RequireActivation>
