<script lang="ts">
    import { CalendarCheck, CreditCard, TrendingUp, Users, AlertTriangle, Clock, X } from 'lucide-svelte';
    import { DashboardService } from '../../bindings/gympro';
    import { app } from '../lib/app-store.svelte';
    import type { DashboardSeries, DashboardStats } from '../lib/types';
    import { compactNumber, longDate, money } from '../lib/format';
    import KpiTile from '../components/dashboard/KpiTile.svelte';
    import AreaChart from '../components/dashboard/AreaChart.svelte';
    import BarChart from '../components/dashboard/BarChart.svelte';
    import DonutChart from '../components/dashboard/DonutChart.svelte';

    type Period = 'today' | 'week' | 'fortnight' | 'month';

    const PERIODS: { value: Period; label: string }[] = [
        { value: 'today', label: 'Hoy' },
        { value: 'week', label: '7 días' },
        { value: 'fortnight', label: '15 días' },
        { value: 'month', label: 'Mes' },
    ];

    let stats = $state<DashboardStats | null>(null);
    let series = $state<DashboardSeries | null>(null);
    let loading = $state(true);
    let loadError = $state(false);
    let period = $state<Period>('today');
    let expiryFilter = $state<'upcoming' | 'expired'>('upcoming');
    let lastUpdated = $state<Date | null>(null);

    $effect(() => {
        const trigger = app.refreshTrigger;
        void trigger;
        loadStats();

        // Refresco cada 30 segundos para mantener el dashboard vivo.
        const interval = setInterval(loadStats, 30000);
        return () => clearInterval(interval);
    });

    async function loadStats() {
        try {
            const [nextStats, nextSeries] = await Promise.all([
                DashboardService.GetDashboardStats(),
                DashboardService.GetDashboardSeries(),
            ]);
            stats = nextStats;
            series = nextSeries;
            loadError = false;
            lastUpdated = new Date();
        } catch (error) {
            console.error('Error loading dashboard stats:', error);
            loadError = true;
        } finally {
            loading = false;
        }
    }

    function retryStats() {
        if (!stats) loading = true;
        loadError = false;
        void loadStats();
    }

    function delta(current: number, previous: number): number | null {
        if (!Number.isFinite(previous) || previous <= 0) return null;
        return ((current - previous) / previous) * 100;
    }

    function sumRange(values: number[], fromEnd: number, count: number): number {
        const end = values.length - fromEnd;
        const start = Math.max(0, end - count);
        return values.slice(start, end).reduce((sum, v) => sum + v, 0);
    }

    // Los modelos generados tipan los slices como nullable; se normalizan una
    // vez para que las gráficas siempre reciban arrays.
    const dailyIncome = $derived(series?.daily_income ?? []);
    const dailyAttendance = $derived(series?.daily_attendance ?? []);
    const planBreakdown = $derived(series?.plan_breakdown ?? []);

    const gymSeries = $derived(dailyIncome.map((d) => d.gym));
    const salesSeries = $derived(dailyIncome.map((d) => d.sales));
    const attendanceSeries = $derived(dailyAttendance.map((d) => d.count));

    const gymDelta = $derived.by(() => {
        if (dailyIncome.length < 2) return null;
        const values = gymSeries;
        if (period === 'today') return delta(values[values.length - 1], values[values.length - 2]);
        if (period === 'week') return delta(sumRange(values, 0, 7), sumRange(values, 7, 7));
        return null;
    });
    const salesDelta = $derived.by(() => {
        if (dailyIncome.length < 2) return null;
        const values = salesSeries;
        if (period === 'today') return delta(values[values.length - 1], values[values.length - 2]);
        if (period === 'week') return delta(sumRange(values, 0, 7), sumRange(values, 7, 7));
        return null;
    });
    const attendanceDelta = $derived.by(() => {
        if (dailyAttendance.length < 2) return null;
        const values = attendanceSeries;
        if (period === 'today') return delta(values[values.length - 1], values[values.length - 2]);
        if (period === 'week') return delta(sumRange(values, 0, 7), sumRange(values, 7, 7));
        return null;
    });

    const updatedLabel = $derived(
        lastUpdated
            ? `actualizado ${lastUpdated.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}`
            : ''
    );
</script>

{#if loading}
    <div class="space-y-6 animate-pulse" role="status" aria-live="polite">
        <span class="sr-only">Cargando resumen...</span>
        <header>
            <div class="h-8 w-48 bg-slate-200 dark:bg-slate-800 rounded mb-2"></div>
            <div class="h-4 w-64 bg-slate-200 dark:bg-slate-800 rounded"></div>
        </header>
        <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
            {#each [1, 2, 3, 4] as i (i)}
                <div class="h-36 bg-slate-200 dark:bg-slate-800 rounded-2xl"></div>
            {/each}
        </div>
        <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <div class="lg:col-span-2 h-80 bg-slate-200 dark:bg-slate-800 rounded-2xl"></div>
            <div class="h-80 bg-slate-200 dark:bg-slate-800 rounded-2xl"></div>
        </div>
    </div>
{:else if !stats}
    <div class="mx-auto flex min-h-[260px] w-full max-w-3xl flex-col items-center justify-center rounded-2xl border border-slate-200 bg-white p-8 text-center dark:border-slate-800 dark:bg-slate-900" role="alert">
        <AlertTriangle class="mb-4 h-8 w-8 text-rose-600 dark:text-rose-400" />
        <h1 class="text-xl font-semibold text-slate-900 dark:text-slate-100">No se pudo cargar el resumen</h1>
        <p class="mt-2 max-w-md text-sm text-slate-600 dark:text-slate-400">
            No se pudieron recuperar los datos. Inténtalo de nuevo.
        </p>
        <button
            type="button"
            onclick={retryStats}
            class="mt-5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
        >
            Reintentar
        </button>
    </div>
{:else}
    <div class="space-y-6">
        {#if loadError}
            <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200" role="status" aria-live="polite">
                <p>No se pudieron actualizar los datos. Se muestran los últimos datos disponibles.</p>
                <button
                    type="button"
                    onclick={retryStats}
                    class="shrink-0 rounded-md px-2 py-1 font-medium underline underline-offset-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-amber-700 dark:focus-visible:ring-amber-300"
                >
                    Reintentar
                </button>
            </div>
        {/if}

        <header class="flex flex-wrap items-end justify-between gap-4">
            <div>
                <h1 class="text-[30px] font-semibold tracking-tight text-slate-900 dark:text-slate-100">Resumen</h1>
                <p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
                    {longDate()}{updatedLabel ? ` · ${updatedLabel}` : ''}
                </p>
            </div>
            <div class="flex bg-slate-100 dark:bg-slate-800 p-1 rounded-xl border border-slate-200 dark:border-slate-700" role="group" aria-label="Periodo de los indicadores">
                {#each PERIODS as option (option.value)}
                    <button
                        type="button"
                        onclick={() => (period = option.value)}
                        aria-pressed={period === option.value}
                        class="px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors {period === option.value
                            ? 'bg-white dark:bg-slate-900 text-indigo-600 dark:text-indigo-400 shadow-sm'
                            : 'text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-100'}"
                    >
                        {option.label}
                    </button>
                {/each}
            </div>
        </header>

        <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
            <KpiTile
                label="Ingresos gimnasio"
                value={money(stats.income[period])}
                delta={gymDelta}
                hint="—"
                series={gymSeries}
            >
                {#snippet icon()}
                    <CreditCard size={16} />
                {/snippet}
            </KpiTile>
            <KpiTile
                label="Ingresos tienda"
                value={money(stats.sales_income[period])}
                delta={salesDelta}
                hint="—"
                series={salesSeries}
            >
                {#snippet icon()}
                    <TrendingUp size={16} />
                {/snippet}
            </KpiTile>
            <KpiTile
                label="Clientes activos"
                value={compactNumber(stats.active_members)}
                hint="con plan vigente"
            >
                {#snippet icon()}
                    <Users size={16} />
                {/snippet}
            </KpiTile>
            <KpiTile
                label="Asistencias"
                value={compactNumber(stats.attendance[period])}
                delta={attendanceDelta}
                hint="—"
                series={attendanceSeries}
            >
                {#snippet icon()}
                    <CalendarCheck size={16} />
                {/snippet}
            </KpiTile>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <section class="lg:col-span-2 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-5">
                <div class="flex items-baseline justify-between gap-3 mb-3">
                    <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">Ingresos</h2>
                    <span class="text-[11px] text-slate-500 dark:text-slate-400">Últimos 30 días</span>
                </div>
                {#if dailyIncome.length}
                    <AreaChart data={dailyIncome} />
                {/if}
            </section>

            <section class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-5">
                <div class="flex items-baseline justify-between gap-3 mb-3">
                    <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">Clientes por plan</h2>
                    <span class="text-[11px] text-slate-500 dark:text-slate-400">Activos</span>
                </div>
                {#if planBreakdown.length}
                    <DonutChart
                        data={planBreakdown.map((p) => ({ label: p.plan_name, count: p.count }))}
                    />
                {:else}
                    <p class="text-xs italic text-slate-500 dark:text-slate-400 py-8 text-center">
                        Sin clientes activos.
                    </p>
                {/if}
            </section>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
            <section class="lg:col-span-2 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-5">
                <div class="flex items-baseline justify-between gap-3 mb-3">
                    <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100">Asistencias</h2>
                    <span class="text-[11px] text-slate-500 dark:text-slate-400">Últimos 14 días</span>
                </div>
                {#if dailyAttendance.length}
                    <BarChart data={dailyAttendance} />
                {/if}
            </section>

            <section class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-5">
                <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100 mb-3">Hoy</h2>
                <dl class="space-y-3">
                    <div class="flex items-center justify-between gap-3">
                        <dt class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
                            <CreditCard size={14} /> Gimnasio
                        </dt>
                        <dd class="text-sm font-semibold tabular-nums text-slate-900 dark:text-slate-100">
                            {money(stats.income.today)}
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-3">
                        <dt class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
                            <TrendingUp size={14} /> Tienda
                        </dt>
                        <dd class="text-sm font-semibold tabular-nums text-slate-900 dark:text-slate-100">
                            {money(stats.sales_income.today)}
                        </dd>
                    </div>
                    <div class="flex items-center justify-between gap-3 border-t border-slate-200 dark:border-slate-800 pt-3">
                        <dt class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
                            <CalendarCheck size={14} /> Asistencias
                        </dt>
                        <dd class="text-sm font-semibold tabular-nums text-slate-900 dark:text-slate-100">
                            {compactNumber(stats.attendance.today)}
                        </dd>
                    </div>
                </dl>
            </section>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <!-- Asistencias recientes -->
            <section class="bg-white dark:bg-slate-900 p-5 rounded-2xl border border-slate-200 dark:border-slate-800">
                <h2 class="text-sm font-semibold mb-3 text-slate-900 dark:text-slate-100 flex items-center gap-2">
                    <Clock size={16} class="text-indigo-500" />
                    Asistencias recientes
                </h2>

                <div class="space-y-2">
                    {#if stats.recent_attendance && stats.recent_attendance.length > 0}
                        {#each stats.recent_attendance as record (record.id)}
                            <div class="flex items-center justify-between gap-3 p-2.5 bg-slate-50 dark:bg-slate-800/50 rounded-xl">
                                <div class="flex items-center gap-3 min-w-0">
                                    <div class="w-8 h-8 shrink-0 rounded-lg bg-indigo-500/10 flex items-center justify-center text-indigo-500 font-semibold text-xs">
                                        {record.member_name?.charAt(0)}
                                    </div>
                                    <div class="min-w-0">
                                        <p class="font-medium text-slate-900 dark:text-slate-100 text-[13px] truncate">{record.member_name}</p>
                                        <p class="text-[11px] text-slate-500 truncate">{record.plan_name || 'Sin plan'}</p>
                                    </div>
                                </div>
                                <div class="text-right shrink-0">
                                    <p class="text-[11px] font-semibold tabular-nums text-slate-600 dark:text-slate-300">
                                        {new Date(record.check_in).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                                    </p>
                                    <p class="text-[10px] text-slate-400">{new Date(record.check_in).toLocaleDateString()}</p>
                                </div>
                            </div>
                        {/each}
                    {:else}
                        <p class="text-slate-500 text-sm text-center py-6 italic">No hay asistencias recientes.</p>
                    {/if}
                </div>
            </section>

            <!-- Vencimientos -->
            <section class="bg-white dark:bg-slate-900 p-5 rounded-2xl border border-slate-200 dark:border-slate-800">
                <div class="flex items-center justify-between gap-3 mb-3">
                    <h2 class="text-sm font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                        <AlertTriangle size={16} class={expiryFilter === 'upcoming' ? 'text-amber-500' : 'text-rose-500'} />
                        {expiryFilter === 'upcoming' ? 'Próximos vencimientos' : 'Membresías vencidas'}
                    </h2>
                    <div class="flex bg-slate-100 dark:bg-slate-800 p-1 rounded-lg border border-slate-200 dark:border-slate-700">
                        <button
                            type="button"
                            onclick={() => (expiryFilter = 'upcoming')}
                            class="px-2.5 py-1 rounded-md text-[11px] font-semibold transition-colors {expiryFilter === 'upcoming'
                                ? 'bg-amber-100 text-amber-900 dark:bg-amber-500/15 dark:text-amber-300'
                                : 'text-slate-500 dark:text-slate-400'}"
                        >
                            Por vencer
                        </button>
                        <button
                            type="button"
                            onclick={() => (expiryFilter = 'expired')}
                            class="px-2.5 py-1 rounded-md text-[11px] font-semibold transition-colors {expiryFilter === 'expired'
                                ? 'bg-rose-100 text-rose-900 dark:bg-rose-500/15 dark:text-rose-300'
                                : 'text-slate-500 dark:text-slate-400'}"
                        >
                            Vencidos
                        </button>
                    </div>
                </div>

                <div class="space-y-2">
                    {#if expiryFilter === 'upcoming'}
                        {#if stats.expiring_memberships && stats.expiring_memberships.length > 0}
                            {#each stats.expiring_memberships as member (member.id)}
                                <div class="flex items-center justify-between gap-3 p-2.5 bg-amber-50 dark:bg-amber-900/10 border border-amber-100 dark:border-amber-900/20 rounded-xl">
                                    <div class="flex items-center gap-3 min-w-0">
                                        <div class="w-8 h-8 shrink-0 rounded-lg bg-amber-500/20 flex items-center justify-center text-amber-600">
                                            <AlertTriangle size={16} />
                                        </div>
                                        <div class="min-w-0">
                                            <p class="font-medium text-slate-900 dark:text-slate-100 text-[13px] truncate">{member.full_name}</p>
                                            <p class="text-[11px] text-slate-500 truncate">{member.plan_name || 'Membresía'}</p>
                                        </div>
                                    </div>
                                    <div class="text-right shrink-0">
                                        <p class="text-[11px] font-semibold {member.days_remaining <= 2
                                            ? 'text-rose-800 dark:text-rose-300'
                                            : 'text-amber-900 dark:text-amber-300'}">
                                            {member.days_remaining <= 0
                                                ? 'Vence hoy'
                                                : `Vence en ${member.days_remaining} ${member.days_remaining === 1 ? 'día' : 'días'}`}
                                        </p>
                                        <p class="text-[10px] text-slate-400">{new Date(member.expiry_date).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <p class="text-slate-500 text-sm text-center py-6 italic">No hay membresías próximas a vencer.</p>
                        {/if}
                    {:else}
                        {#if stats.expired_memberships && stats.expired_memberships.length > 0}
                            {#each stats.expired_memberships as member (member.id)}
                                <div class="flex items-center justify-between gap-3 p-2.5 bg-rose-50 dark:bg-rose-900/10 border border-rose-100 dark:border-rose-900/20 rounded-xl">
                                    <div class="flex items-center gap-3 min-w-0">
                                        <div class="w-8 h-8 shrink-0 rounded-lg bg-rose-500/20 flex items-center justify-center text-rose-600">
                                            <X size={16} />
                                        </div>
                                        <div class="min-w-0">
                                            <p class="font-medium text-slate-900 dark:text-slate-100 text-[13px] truncate">{member.full_name}</p>
                                            <p class="text-[11px] text-slate-500 truncate">{member.plan_name || 'Membresía'}</p>
                                        </div>
                                    </div>
                                    <div class="text-right shrink-0">
                                        <p class="text-[11px] font-semibold text-rose-800 dark:text-rose-300">
                                            Venció hace {Math.abs(member.days_remaining)} {Math.abs(member.days_remaining) === 1 ? 'día' : 'días'}
                                        </p>
                                        <p class="text-[10px] text-slate-400">{new Date(member.expiry_date).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <p class="text-slate-500 text-sm text-center py-6 italic">No hay membresías vencidas.</p>
                        {/if}
                    {/if}
                </div>
            </section>
        </div>
    </div>
{/if}
