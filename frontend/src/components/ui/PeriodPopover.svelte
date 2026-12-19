<script lang="ts">
    import { ChevronDown, Filter } from 'lucide-svelte';
    import DatePicker from './DatePicker.svelte';

    export type PeriodOption = { value: string; label: string };

    export type PeriodMonthlyConfig = {
        month: number;
        year: number;
        months: string[];
        years: number[];
        onChange: (month: number, year: number) => void;
    };

    export type PeriodDailyConfig = {
        date: string;
        onChange: (date: string) => void;
    };

    export type PeriodRangeConfig = {
        start: string;
        end: string;
        onChange: (range: { start: string; end: string }) => void;
    };

    type Props = {
        value: string;
        options: PeriodOption[];
        label: string;
        onChange: (value: string) => void;
        title?: string;
        monthlyValue?: string;
        dailyValue?: string;
        rangeValue?: string;
        monthly?: PeriodMonthlyConfig;
        daily?: PeriodDailyConfig;
        range?: PeriodRangeConfig;
    };

    let {
        value,
        options,
        label,
        onChange,
        title = 'Periodo del reporte',
        monthlyValue = 'monthly',
        dailyValue = 'daily',
        rangeValue = 'range',
        monthly,
        daily,
        range,
    }: Props = $props();

    let open = $state(false);
    let buttonEl = $state<HTMLButtonElement>();
    let popoverPos = $state<{ top: number; left: number } | null>(null);

    function updatePopoverPos() {
        if (!buttonEl) return;
        const rect = buttonEl.getBoundingClientRect();
        const width = 296;
        const left = Math.min(rect.left, window.innerWidth - width - 8);
        popoverPos = { top: rect.bottom + 8, left: Math.max(8, left) };
    }

    function toggle() {
        open = !open;
        if (open) updatePopoverPos();
    }

    $effect(() => {
        if (!open) return;
        const handler = () => updatePopoverPos();
        window.addEventListener('scroll', handler, true);
        window.addEventListener('resize', handler);
        return () => {
            window.removeEventListener('scroll', handler, true);
            window.removeEventListener('resize', handler);
        };
    });

    function selectOption(nextValue: string) {
        onChange(nextValue);
        const needsConfig =
            (nextValue === monthlyValue && !!monthly) ||
            (nextValue === dailyValue && !!daily) ||
            (nextValue === rangeValue && !!range);
        if (!needsConfig) open = false;
    }
</script>

<div class="relative shrink-0">
    <button
        type="button"
        bind:this={buttonEl}
        onclick={toggle}
        class="flex items-center gap-2 bg-slate-900 border border-slate-700 text-slate-200 text-xs font-medium rounded-lg px-2.5 py-2 hover:bg-slate-800 transition-colors"
        title={title}
    >
        <Filter size={15} class="text-slate-400" />
        <span class="whitespace-nowrap">{label}</span>
        <ChevronDown size={14} class="text-slate-400 transition-transform {open ? 'rotate-180' : ''}" />
    </button>

    {#if open}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="fixed inset-0 z-40" onclick={() => (open = false)}></div>
        <div
            style="position: fixed; top: {popoverPos?.top ?? 0}px; left: {popoverPos?.left ?? 0}px;"
            class="z-50 w-72 bg-slate-800 border border-slate-700 rounded-xl shadow-xl shadow-black/50 p-1.5 animate-in fade-in zoom-in-95 duration-150 origin-top-left"
        >
            {#each options as option (option.value)}
                <button
                    type="button"
                    onclick={() => selectOption(option.value)}
                    class="w-full flex items-center justify-between px-3 py-2 rounded-lg text-sm text-left transition-colors {value === option.value
                        ? 'bg-indigo-600 text-white'
                        : 'text-slate-300 hover:bg-slate-700 hover:text-slate-100'}"
                >
                    <span>{option.label}</span>
                    {#if value === option.value}<span class="text-[10px] font-bold uppercase tracking-wider opacity-80">Activo</span>{/if}
                </button>
            {/each}

            {#if value === monthlyValue && monthly}
                <div class="mt-1.5 pt-2 border-t border-slate-700 grid grid-cols-2 gap-1.5 px-1 pb-0.5">
                    <select
                        value={monthly.year}
                        onchange={(e) => monthly?.onChange(monthly.month, Number(e.currentTarget.value))}
                        class="bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                        aria-label="Año"
                    >
                        {#each monthly.years as year (year)}
                            <option value={year}>{year}</option>
                        {/each}
                    </select>
                    <select
                        value={monthly.month}
                        onchange={(e) => monthly?.onChange(Number(e.currentTarget.value), monthly.year)}
                        class="bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                        aria-label="Mes"
                    >
                        {#each monthly.months as month, index (index)}
                            <option value={index}>{month}</option>
                        {/each}
                    </select>
                </div>
            {/if}

            {#if value === dailyValue && daily}
                <div class="mt-1.5 pt-2 border-t border-slate-700 px-1 pb-0.5">
                    <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Día</span>
                    <DatePicker value={daily.date} onChange={(date) => daily?.onChange(date)} required class="w-full" />
                </div>
            {/if}

            {#if value === rangeValue && range}
                <div class="mt-1.5 pt-2 border-t border-slate-700 px-1 pb-0.5 space-y-2">
                    <div>
                        <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Desde</span>
                        <DatePicker
                            value={range.start}
                            onChange={(start) => range?.onChange({ ...range, start })}
                            required
                            class="w-full"
                        />
                    </div>
                    <div>
                        <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Hasta</span>
                        <DatePicker
                            value={range.end}
                            onChange={(end) => range?.onChange({ ...range, end })}
                            required
                            class="w-full"
                        />
                    </div>
                </div>
            {/if}
        </div>
    {/if}
</div>
