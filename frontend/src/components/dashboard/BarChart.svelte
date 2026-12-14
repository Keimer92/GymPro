<script lang="ts">
    import { shortDate } from '../../lib/format';

    interface Point {
        date: string;
        count: number;
    }

    let { data, height = 190 }: { data: Point[]; height?: number } = $props();

    let width = $state(0);
    let hover = $state<number | null>(null);

    const padL = 28;
    const padR = 10;
    const padT = 12;
    const padB = 26;

    function niceMax(v: number): number {
        if (v <= 0) return 1;
        const exp = Math.floor(Math.log10(v));
        const base = Math.pow(10, exp);
        const n = v / base;
        const step = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10;
        return step * base;
    }

    const max = $derived(niceMax(Math.max(1, ...data.map((d) => d.count))));
    const innerW = $derived(Math.max(1, width - padL - padR));
    const innerH = $derived(Math.max(1, height - padT - padB));
    const slot = $derived(data.length ? innerW / data.length : 0);
    const barW = $derived(Math.max(4, Math.min(22, slot * 0.55)));
    const baseY = $derived(padT + innerH);
    const avg = $derived(data.length ? data.reduce((s, d) => s + d.count, 0) / data.length : 0);

    const barX = (i: number) => padL + slot * i + (slot - barW) / 2;
    const barY = (v: number) => padT + innerH * (1 - v / max);
    const avgY = $derived(barY(avg));

    const labelStep = $derived(Math.max(1, Math.ceil(data.length / 6)));

    function onMove(event: MouseEvent) {
        if (!data.length) return;
        const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
        const index = Math.floor((event.clientX - rect.left - padL) / (slot || 1));
        hover = Math.max(0, Math.min(data.length - 1, index));
    }

    const tipX = $derived(
        hover === null
            ? 0
            : Math.min(Math.max(barX(hover) + barW / 2, 50), Math.max(50, width - 50))
    );
</script>

<div
    class="relative w-full"
    bind:clientWidth={width}
    onmousemove={onMove}
    onmouseleave={() => (hover = null)}
    role="img"
    aria-label={`Asistencias por día, promedio ${avg.toFixed(1)}`}
>
    {#if width > 0 && data.length > 0}
        <svg {height} class="w-full">
            {#each [0, 0.5, 1] as f (f)}
                <line
                    x1={padL}
                    x2={width - padR}
                    y1={padT + innerH * (1 - f)}
                    y2={padT + innerH * (1 - f)}
                    stroke="var(--app-border-soft)"
                    stroke-width="1"
                ></line>
                <text
                    x={padL - 6}
                    y={padT + innerH * (1 - f) + 3}
                    text-anchor="end"
                    class="fill-slate-400 dark:fill-slate-500"
                    style="font-size: 9px">{Math.round(max * f)}</text
                >
            {/each}

            {#each data as point, i (point.date)}
                <rect
                    x={barX(i)}
                    y={barY(point.count)}
                    width={barW}
                    height={Math.max(1, baseY - barY(point.count))}
                    rx="3"
                    fill="var(--accent-500)"
                    opacity={hover === null || hover === i ? 0.9 : 0.45}
                ></rect>
                {#if i % labelStep === 0}
                    <text
                        x={barX(i) + barW / 2}
                        y={height - 8}
                        text-anchor="middle"
                        class="fill-slate-400 dark:fill-slate-500"
                        style="font-size: 9px">{shortDate(point.date)}</text
                    >
                {/if}
            {/each}

            {#if avg > 0}
                <line
                    x1={padL}
                    x2={width - padR}
                    y1={avgY}
                    y2={avgY}
                    stroke="var(--app-text-tertiary)"
                    stroke-width="1"
                    stroke-dasharray="4 4"
                ></line>
            {/if}
        </svg>

        {#if hover !== null}
            <div
                class="pointer-events-none absolute z-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 py-1.5 shadow-lg"
                style="left: {tipX}px; top: 0; transform: translateX(-50%);"
            >
                <p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
                    {shortDate(data[hover].date)}
                </p>
                <p class="text-[11px] text-slate-700 dark:text-slate-200">
                    {data[hover].count} {data[hover].count === 1 ? 'asistencia' : 'asistencias'}
                </p>
            </div>
        {/if}
    {/if}
</div>
