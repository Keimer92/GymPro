<script lang="ts">
    import type { Snippet } from 'svelte';
    import { replace } from 'svelte-spa-router';
    import { app } from '../../lib/app-store.svelte';

    let { children }: { children?: Snippet } = $props();

    $effect(() => {
        if (app.hasHydrated && !app.user) replace('/login');
    });
</script>

{#if app.hasHydrated && app.user}
    {@render children?.()}
{/if}
