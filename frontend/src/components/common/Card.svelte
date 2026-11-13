<script lang="ts">
    import type { Snippet } from 'svelte';

    interface CardProps {
        title: string;
        value: string | number;
        icon: Snippet;
        trend?: { value: number; isPositive: boolean };
        subtitle?: string;
        onClick?: () => void;
        class?: string;
        active?: boolean;
    }

    let { title, value, icon, trend, subtitle, onClick, class: className = '', active = false }: CardProps = $props();

    let isShaking = $state(false);
    let shakeTimeout: ReturnType<typeof setTimeout> | null = null;

    $effect(() => () => {
        if (shakeTimeout) clearTimeout(shakeTimeout);
    });

    function handleClick() {
        if (!onClick || isShaking) return;

        isShaking = true;
        onClick();

        // Coincide con la duración de la animación (0.5s)
        shakeTimeout = setTimeout(() => {
            isShaking = false;
            shakeTimeout = null;
        }, 500);
    }

    function handleKeydown(event: KeyboardEvent) {
        if (!onClick) return;
        if (event.key === 'Enter' || event.key === ' ') {
            event.preventDefault();
            handleClick();
        }
    }

    const rootClass = $derived(
        `bg-slate-900 p-6 rounded-2xl border border-slate-800 relative overflow-hidden ${
            onClick ? 'cursor-pointer hover:border-indigo-500/50' : ''
        } ${active ? 'border-indigo-500 ring-1 ring-indigo-500/50 bg-slate-800/50' : ''} ${
            isShaking ? 'animate-shake' : ''
        } ${className}`,
    );
</script>

{#snippet body()}
    {#if active}
        <div class="absolute top-0 right-0 w-16 h-16 bg-gradient-to-br from-indigo-500/20 to-transparent rounded-bl-full pointer-events-none"></div>
    {/if}
    <div class="flex justify-between items-start mb-4 relative z-10">
        <div class={`p-3 rounded-xl transition-colors ${active
            ? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-500/20 dark:text-indigo-300'
            : 'bg-slate-100 text-indigo-600 dark:bg-slate-800 dark:text-indigo-400'}`}>
            {@render icon()}
        </div>
        {#if trend}
            <span class={`text-xs font-bold px-2 py-1 rounded-full ${trend.isPositive
                ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/30 dark:text-emerald-400'
                : 'bg-rose-100 text-rose-800 dark:bg-rose-900/30 dark:text-rose-400'}`}>
                {trend.isPositive ? '+' : '-'}{Math.abs(trend.value)}%
            </span>
        {/if}
    </div>
    <div class="relative z-10">
        <h3 class={`text-sm font-medium mb-1 transition-colors ${active
            ? 'text-indigo-700 dark:text-indigo-300'
            : 'text-slate-600 dark:text-slate-400'}`}>{title}</h3>
        <p class="text-2xl font-bold text-slate-100">{value}</p>
        {#if subtitle}
            <p class="text-slate-500 text-xs mt-1">{subtitle}</p>
        {/if}
    </div>
{/snippet}

{#if onClick}
    <div role="button" tabindex="0" onclick={handleClick} onkeydown={handleKeydown} class={rootClass}>
        {@render body()}
    </div>
{:else}
    <div class={rootClass}>
        {@render body()}
    </div>
{/if}
