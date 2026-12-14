<script lang="ts">
    interface Slice {
        label: string;
        count: number;
    }

    let { data }: { data: Slice[] } = $props();

    const COLORS = [
        'var(--accent-600)',
        'var(--accent-500)',
        'var(--accent-400)',
        'var(--app-text-tertiary)',
        'var(--app-border)',
    ];

    const total = $derived(data.reduce((sum, d) => sum + d.count, 0));
    const radius = 52;
    const circumference = 2 * Math.PI * radius;

    const slices = $derived.by(() => {
        let acc = 0;
        return data.map((d, i) => {
            const fraction = total > 0 ? d.count / total : 0;
            const slice = {
                ...d,
                fraction,
                dash: fraction * circumference,
                offset: acc * circumference,
                color: COLORS[i % COLORS.length],
            };
            acc += fraction;
            return slice;
        });
    });
</script>

<div class="flex flex-col items-center gap-4">
    <div class="relative w-[150px] h-[150px]" role="img" aria-label={`Clientes activos por plan, total ${total}`}>
        <svg viewBox="0 0 140 140" class="h-full w-full">
            <circle
                cx="70"
                cy="70"
                r={radius}
                fill="none"
                stroke="var(--app-border-soft)"
                stroke-width="16"
            ></circle>
            {#each slices as slice (slice.label)}
                {#if slice.dash > 0}
                    <circle
                        cx="70"
                        cy="70"
                        r={radius}
                        fill="none"
                        stroke={slice.color}
                        stroke-width="16"
                        stroke-dasharray="{slice.dash} {circumference - slice.dash}"
                        stroke-dashoffset={-slice.offset}
                        transform="rotate(-90 70 70)"
                    ></circle>
                {/if}
            {/each}
        </svg>
        <div class="absolute inset-0 flex flex-col items-center justify-center">
            <span class="text-[24px] leading-none font-semibold text-slate-900 dark:text-slate-100">{total}</span>
            <span class="mt-1 text-[10px] uppercase tracking-wide text-slate-500 dark:text-slate-400">activos</span>
        </div>
    </div>

    {#if data.length > 0}
        <ul class="w-full space-y-1.5">
            {#each slices as slice (slice.label)}
                <li class="flex items-center gap-2 text-[11px]">
                    <span class="h-2 w-2 shrink-0 rounded-full" style="background: {slice.color}"></span>
                    <span class="min-w-0 flex-1 truncate text-slate-600 dark:text-slate-300">{slice.label}</span>
                    <span class="shrink-0 tabular-nums font-medium text-slate-900 dark:text-slate-100">{slice.count}</span>
                    <span class="w-9 shrink-0 text-right tabular-nums text-slate-400 dark:text-slate-500"
                        >{(slice.fraction * 100).toFixed(0)}%</span
                    >
                </li>
            {/each}
        </ul>
    {:else}
        <p class="text-xs italic text-slate-500 dark:text-slate-400">Sin clientes activos.</p>
    {/if}
</div>
