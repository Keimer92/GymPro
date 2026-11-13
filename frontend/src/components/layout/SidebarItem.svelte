<script lang="ts">
    import type { Snippet } from 'svelte';
    import { onDestroy } from 'svelte';
    import { link, router } from 'svelte-spa-router';
    import { Loader2 } from 'lucide-svelte';
    import { isActivePath } from '../../lib/routes';

    interface Props {
        icon: Snippet;
        label: string;
        to: string;
        collapsed?: boolean;
        shortcut?: string;
    }

    let { icon, label, to, collapsed = false, shortcut }: Props = $props();

    let isLoading = $state(false);
    let spinnerTimeout: ReturnType<typeof setTimeout> | null = null;

    const isActive = $derived(isActivePath(router.location, to));

    onDestroy(() => {
        if (spinnerTimeout) clearTimeout(spinnerTimeout);
    });

    function handleClick() {
        // Mostrar spinner solo si realmente se navega a otra pestaña
        if (router.location !== to) {
            isLoading = true;
            spinnerTimeout = setTimeout(() => {
                isLoading = false;
                spinnerTimeout = null;
            }, 500);
        }
    }
</script>

<a
    href={'#' + to}
    use:link
    onclick={handleClick}
    aria-label={label}
    title={`${label} ${shortcut ? `(${shortcut})` : ''}`}
    class="sidebar-item group relative flex items-center w-full min-h-9 rounded-lg px-3 py-2 transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 {isActive
        ? 'sidebar-item-active'
        : 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 hover:text-slate-900 dark:hover:text-slate-100'}"
>
    <div class={`sidebar-item-icon ${collapsed ? 'mx-auto' : 'mr-3'} shrink-0 transition-colors`}>
        {#if isLoading}
            <Loader2 size={18} class="animate-spin" />
        {:else}
            {@render icon()}
        {/if}
    </div>
    {#if !collapsed}
        <div class="sidebar-item-label flex-1 flex items-center justify-between overflow-hidden">
            <span class="font-medium text-[13px] whitespace-nowrap truncate">{label}</span>
            {#if shortcut}
                <span class="ml-2 text-[10px] font-medium text-slate-400 dark:text-slate-500 opacity-0 group-hover:opacity-100 transition-opacity">
                    {shortcut}
                </span>
            {/if}
        </div>
    {/if}
</a>
