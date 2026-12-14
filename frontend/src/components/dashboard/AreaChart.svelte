<script lang="ts">
    import { compactMoney, shortDate } from '../../lib/format';

    interface Point {
        date: string;
        gym: number;
        sales: number;
    }

    let { data, height = 250 }: { data: Point[]; height?: number } = $props();

    let width = $state(0);
    let hover = $state<number | null>(null);
    const gradientId = `area-gym-${Math.random().toString(36).slice(2, 9)}`;

    const padL = 50;
    const padR = 14;
    const padT = 14;
    const padB = 28;

    // Redondea el techo del eje a 1/2/5 × 10^n para que las marcas sean legibles.
    function niceMax(v: number): number {
        if (v <= 0) return 1;
        const exp = Math.floor(Math.log10(v));
        const base = Math.pow(10, exp);
        const n = v / base;
        const step = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10;
        return step * base;
    }

    const max = $derived(niceMax(Math.max(1, ...data.flatMap((d) => [d.gym, d.sales]))));
    const innerW = $derived(Math.max(1, width - padL - padR));
    const innerH = $derived(Math.max(1, height - padT - padB));
    const stepX = $derived(data.length > 1 ? innerW / (data.length - 1) : 0);
    const baseY = $derived(padT + innerH);

    const xAt = (i: number) => padL + i * stepX;
    const yAt = (v: number) => padT + innerH * (1 - v / max);

    function smooth(pts: [number, number][]): string {
        if (pts.length === 0) return '';
        if (pts.length === 1) return `M ${pts[0][0]},${pts[0][1]}`;
        let d = `M ${pts[0][0]},${pts[0][1]}`;
        for (let i = 1; i < pts.length; i++) {
            const [x0, y0] = pts[i - 1];
            const [x1, y1] = pts[i];
            const mx = (x0 + x1) / 2;
            d += ` C ${mx},${y0} ${mx},${y1} ${x1},${y1}`;
        }
        return d;
    }

    const gymLine = $derived(smooth(data.map((d, i) => [xAt(i), yAt(d.gym)] as [number, number])));
    const salesLine = $derived(
        smooth(data.map((d, i) => [xAt(i), yAt(d.sales)] as [number, number]))
    );
    const gymArea = $derived(
        gymLine && data.length
            ? `${gymLine} L ${xAt(data.length - 1)},${baseY} L ${xAt(0)},${baseY} Z`
            : ''
    );

    const gridLines = $derived([0, 0.25, 0.5, 0.75, 1]);
    const xTicks = $derived(
        data.length > 1
            ? [...new Set([0, Math.round((data.length - 1) / 3), Math.round(((data.length - 1) * 2) / 3), data.length - 1])]
            : [0]
    );

    const totalGym = $derived(data.reduce((sum, d) => sum + d.gym, 0));
    const totalSales = $derived(data.reduce((sum, d) => sum + d.sales, 0));

    function onMove(event: MouseEvent) {
        if (data.length === 0) return;
        const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
        const index = Math.round((event.clientX - rect.left - padL) / (stepX || 1));
        hover = Math.max(0, Math.min(data.length - 1, index));
    }

    const tipX = $derived(
        hover === null
            ? 0
            : Math.min(Math.max(xAt(hover), 90), Math.max(90, width - 90))
    );
</script>

<div class="w-full">
    <div class="flex flex-wrap items-center gap-4 mb-2 text-[11px] text-slate-500 dark:text-slate-400">
        <span class="inline-flex items-center gap-1.5">
            <span class="h-2 w-2 rounded-full" style="background: var(--accent-500)"></span>
            Gimnasio <strong class="font-semibold text-slate-700 dark:text-slate-200">{compactMoney(totalGym)}</strong>
        </span>
        <span class="inline-flex items-center gap-1.5">
            <span class="h-2 w-2 rounded-full" style="background: var(--app-text-tertiary)"></span>
            Tienda <strong class="font-semibold text-slate-700 dark:text-slate-200">{compactMoney(totalSales)}</strong>
        </span>
    </div>

    <div
        class="relative w-full"
        bind:clientWidth={width}
        onmousemove={onMove}
        onmouseleave={() => (hover = null)}
        role="img"
        aria-label={`Ingresos de los últimos ${data.length} días: gimnasio ${compactMoney(totalGym)}, tienda ${compactMoney(totalSales)}`}
    >
        {#if width > 0 && data.length > 0}
            <svg {height} class="w-full overflow-visible">
                <defs>
                    <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                        <stop offset="0%" stop-color="var(--accent-500)" stop-opacity="0.22"></stop>
                        <stop offset="100%" stop-color="var(--accent-500)" stop-opacity="0"></stop>
                    </linearGradient>
                </defs>

                {#each gridLines as f (f)}
                    <line
                        x1={padL}
                        x2={width - padR}
                        y1={padT + innerH * (1 - f)}
                        y2={padT + innerH * (1 - f)}
                        stroke="var(--app-border-soft)"
                        stroke-width="1"
                        stroke-dasharray={f === 0 ? '0' : '3 5'}
                    ></line>
                    <text
                        x={padL - 8}
                        y={padT + innerH * (1 - f) + 3}
                        text-anchor="end"
                        class="fill-slate-400 dark:fill-slate-500"
                        style="font-size: 9px"
                    >{compactMoney(max * f)}</text>
                {/each}

                {#each xTicks as i (i)}
                    <text
                        x={xAt(i)}
                        y={height - 8}
                        text-anchor={i === 0 ? 'start' : i === data.length - 1 ? 'end' : 'middle'}
                        class="fill-slate-400 dark:fill-slate-500"
                        style="font-size: 9px"
                    >{shortDate(data[i].date)}</text>
                {/each}

                {#if gymArea}
                    <path d={gymArea} fill="url(#{gradientId})"></path>
                {/if}
                <path
                    d={salesLine}
                    fill="none"
                    stroke="var(--app-text-tertiary)"
                    stroke-width="1.5"
                    stroke-dasharray="4 4"
                    stroke-linecap="round"
                ></path>
                <path
                    d={gymLine}
                    fill="none"
                    stroke="var(--accent-500)"
                    stroke-width="2"
                    stroke-linecap="round"
                ></path>

                {#if hover !== null}
                    <line
                        x1={xAt(hover)}
                        x2={xAt(hover)}
                        y1={padT}
                        y2={baseY}
                        stroke="var(--app-border)"
                        stroke-width="1"
                    ></line>
                    <circle cx={xAt(hover)} cy={yAt(data[hover].sales)} r="3" fill="var(--app-text-tertiary)"></circle>
                    <circle cx={xAt(hover)} cy={yAt(data[hover].gym)} r="3.5" fill="var(--accent-500)"></circle>
                {/if}
            </svg>

            {#if hover !== null}
                <div
                    class="pointer-events-none absolute z-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 py-2 shadow-lg"
                    style="left: {tipX}px; top: 0; transform: translateX(-50%);"
                >
                    <p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
                        {shortDate(data[hover].date)}
                    </p>
                    <p class="mt-1 flex items-center gap-1.5 text-[11px] text-slate-700 dark:text-slate-200">
                        <span class="h-1.5 w-1.5 rounded-full" style="background: var(--accent-500)"></span>
                        {compactMoney(data[hover].gym)}
                    </p>
                    <p class="flex items-center gap-1.5 text-[11px] text-slate-700 dark:text-slate-200">
                        <span class="h-1.5 w-1.5 rounded-full" style="background: var(--app-text-tertiary)"></span>
                        {compactMoney(data[hover].sales)}
                    </p>
                </div>
            {/if}
        {/if}
    </div>
</div>
