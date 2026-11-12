<script lang="ts">
    import type { Snippet } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import { app } from '../../lib/app-store.svelte';

    let { children }: { children?: Snippet } = $props();

    const isAdmin = $derived((app.user?.role ?? '').toLowerCase() === 'admin');

    $effect(() => {
        if (!app.user) {
            replace('/login');
        } else if (!isAdmin) {
            replace('/');
        }
    });
</script>

{#if app.user && isAdmin}
    {@render children?.()}
{/if}
