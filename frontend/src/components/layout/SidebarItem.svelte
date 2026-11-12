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
    title={collapsed ? `${label} ${shortcut ? `(${shortcut})` : ''}` : ''}
    class="group relative flex items-center w-full my-1.5 rounded-lg transition-all duration-200 overflow-hidden p-[1.5px] {isActive
        ? 'text-indigo-400'
        : 'text-slate-400 hover:text-indigo-300'} hover:translate-x-1 hover:scale-[1.02]"
>
    <!-- Animated Border Area -->
    <div
        class="absolute top-1/2 left-1/2 w-[300%] h-[300%] -translate-x-1/2 -translate-y-1/2 z-0 opacity-0 group-hover:opacity-100 transition-opacity duration-300 animate-[spin_2s_linear_infinite] bg-[conic-gradient(from_90deg_at_50%_50%,transparent_0%,#a855f7_50%,#0ea5e9_100%)]"
    ></div>

    <!-- Inner Content Area -->
    <div
        class="relative z-10 flex items-center w-full h-full rounded-[6.5px] transition-colors {isActive
            ? 'bg-[#0f172b] border-l-4 border-indigo-400 pl-3 py-4 pr-4'
            : 'bg-transparent group-hover:bg-[#0f172b] p-4'}"
    >
        {#if isActive}
            <div class="absolute inset-0 bg-indigo-500/10 rounded-[6.5px] pointer-events-none"></div>
        {/if}

        <div class={`relative z-10 ${collapsed ? 'mx-auto' : 'mr-3'} transition-all`}>
            {#if isLoading}
                <Loader2 size={20} class="animate-spin text-indigo-400" />
            {:else}
                {@render icon()}
            {/if}
            {#if collapsed}
                <span
                    class="absolute left-full ml-4 hidden group-hover:flex items-center bg-slate-900 text-white text-[11px] font-bold rounded-md py-1.5 px-3 whitespace-nowrap z-[100] shadow-2xl border border-white/10 animate-in fade-in slide-in-from-left-2 duration-200"
                >
                    {label}
                    {#if shortcut}
                        <span class="ml-2 px-1.5 bg-indigo-500/20 text-indigo-400 rounded text-[10px] border border-indigo-500/30">{shortcut}</span>
                    {/if}
                </span>
            {/if}
        </div>
        {#if !collapsed}
            <div class="flex-1 flex items-center justify-between overflow-hidden">
                <span class="font-medium whitespace-nowrap truncate">{label}</span>
                {#if shortcut}
                    <span
                        class="text-[10px] font-black bg-slate-800/50 text-slate-500 px-1.5 py-0.5 rounded border border-white/5 opacity-0 group-hover:opacity-100 transition-opacity"
                    >
                        {shortcut}
                    </span>
                {/if}
            </div>
        {/if}
    </div>
</a>
