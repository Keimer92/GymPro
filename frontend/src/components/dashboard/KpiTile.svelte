<script lang="ts">
    import type { Snippet } from 'svelte';

    interface Props {
        label: string;
        value: string;
        icon?: Snippet;
        /** Variación porcentual contra el periodo anterior; null = sin dato. */
        delta?: number | null;
        hint?: string;
        /** Valores para el sparkline (se toman los últimos 14 por defecto). */
        series?: number[];
    }

    let { label, value, icon, delta = null, hint = '', series = [] }: Props = $props();

    const spark = $derived(series.slice(-14));
    const max = $derived(Math.max(1, ...spark));
    const points = $derived(
        spark.length > 1
            ? spark
                  .map((v, i) => {
                      const x = (i / (spark.length - 1)) * 100;
                      const y = 26 - (v / max) * 22;
                      return `${x.toFixed(2)},${y.toFixed(2)}`;
                  })
                  .join(' ')
            : ''
    );
    const area = $derived(points ? `0,28 ${points} 100,28` : '');
</script>

<div
    class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-5 flex flex-col gap-3"
>
    <div class="flex items-start justify-between gap-3">
        <span class="text-[11px] font-medium uppercase tracking-wide text-slate-500 dark:text-slate-400"
            >{label}</span
        >
        {#if icon}
            <span class="shrink-0 text-slate-400 dark:text-slate-500">
                {@render icon()}
            </span>
        {/if}
    </div>

    <div class="flex items-end justify-between gap-3">
        <span class="text-[26px] leading-none font-semibold tracking-tight text-slate-900 dark:text-slate-100"
            >{value}</span
        >
        {#if delta !== null}
            <span
                class="shrink-0 rounded-full px-2 py-0.5 text-[11px] font-semibold {delta >= 0
                    ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : 'bg-rose-500/10 text-rose-600 dark:text-rose-400'}"
            >
                {delta >= 0 ? '+' : ''}{delta.toFixed(1)}%
            </span>
        {:else if hint}
            <span class="shrink-0 text-[11px] text-slate-500 dark:text-slate-400">{hint}</span>
        {/if}
    </div>

    <div class="h-8 -mb-1">
        {#if points}
            <svg viewBox="0 0 100 28" preserveAspectRatio="none" class="h-full w-full" aria-hidden="true">
                <polygon points={area} fill="var(--accent-500)" opacity="0.10"></polygon>
                <polyline
                    points={points}
                    fill="none"
                    stroke="var(--accent-500)"
                    stroke-width="1.6"
                    stroke-linejoin="round"
                    stroke-linecap="round"
                    vector-effect="non-scaling-stroke"
                ></polyline>
            </svg>
        {:else}
            <div class="h-px w-full bg-slate-200 dark:bg-slate-800"></div>
        {/if}
    </div>
</div>
