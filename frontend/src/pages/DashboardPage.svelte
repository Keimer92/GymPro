<script lang="ts">
    import { CalendarCheck, CreditCard, TrendingUp, Users, AlertTriangle, Clock, X } from 'lucide-svelte';
    import { DashboardService } from '../../bindings/gympro';
    import Card from '../components/common/Card.svelte';
    import { app } from '../lib/app-store.svelte';
    import type { DashboardStats } from '../lib/types';

    type PeriodMode = 'today' | 'week' | 'fortnight' | 'month';

    let stats = $state<DashboardStats | null>(null);
    let loading = $state(true);
    let loadError = $state(false);
    let expiryFilter = $state<'upcoming' | 'expired'>('upcoming');

    // Tarjetas interactivas: el click rota el periodo mostrado
    let incomeMode = $state<PeriodMode>('month');
    let salesIncomeMode = $state<PeriodMode>('month');
    let attendanceMode = $state<PeriodMode>('today');

    $effect(() => {
        const trigger = app.refreshTrigger;
        void trigger;
        loadStats();

        // Refresco cada 30 segundos para mantener el dashboard vivo
        const interval = setInterval(loadStats, 30000);
        return () => clearInterval(interval);
    });

    async function loadStats() {
        try {
            stats = await DashboardService.GetDashboardStats();
            loadError = false;
            console.log('Dashboard Stats Loaded:', $state.snapshot(stats));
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

    function getModeLabel(mode: string) {
        switch (mode) {
            case 'today':
                return 'Hoy';
            case 'week':
                return 'Últimos 7 días';
            case 'fortnight':
                return 'Últimos 15 días';
            case 'month':
                return 'Mes Actual';
            default:
                return '';
        }
    }

    function nextMode(prev: PeriodMode): PeriodMode {
        if (prev === 'today') return 'week';
        if (prev === 'week') return 'fortnight';
        if (prev === 'fortnight') return 'month';
        return 'today';
    }

    const money = (value: number | undefined) =>
        `C$ ${(value || 0).toLocaleString(undefined, { minimumFractionDigits: 2 })}`;
</script>

{#if loading}
    <div class="space-y-8 animate-pulse" role="status" aria-live="polite">
        <span class="sr-only">Cargando resumen...</span>
        <header>
            <div class="h-8 w-48 bg-slate-200 dark:bg-slate-800 rounded mb-2"></div>
            <div class="h-4 w-64 bg-slate-200 dark:bg-slate-800 rounded"></div>
        </header>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            {#each [1, 2, 3, 4] as i (i)}
                <div class="h-32 bg-slate-200 dark:bg-slate-800 rounded-2xl"></div>
            {/each}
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
    <div class="space-y-8 animate-in fade-in duration-500">
        <header>
            <h1 class="text-3xl font-semibold text-slate-900 dark:text-slate-100 tracking-tight">Resumen</h1>
            <p class="text-slate-500 dark:text-slate-400 text-sm">Bienvenido al panel de control de GymPro.</p>
        </header>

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

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            <div class="hover-animate-float">
                <Card
                    title={`Asistencias (${getModeLabel(attendanceMode)})`}
                    value={(stats?.attendance?.[attendanceMode] || 0).toString()}
                    subtitle="Click para cambiar periodo"
                    onClick={() => (attendanceMode = nextMode(attendanceMode))}
                    class="cursor-pointer border-amber-500/20"
                >
                    {#snippet icon()}
                        <CalendarCheck size={24} />
                    {/snippet}
                </Card>
            </div>
            <div class="hover-animate-float">
                <Card
                    title="Clientes Activos"
                    value={(stats?.active_members || 0).toLocaleString()}
                    subtitle="Total registrados con plan vigente"
                    class="border-blue-500/20"
                >
                    {#snippet icon()}
                        <Users size={24} />
                    {/snippet}
                </Card>
            </div>
            <div class="hover-animate-float">
                <Card
                    title={`Ingresos Gym (${getModeLabel(incomeMode)})`}
                    value={money(stats?.income?.[incomeMode])}
                    subtitle="Click para cambiar periodo"
                    onClick={() => (incomeMode = nextMode(incomeMode))}
                    class="cursor-pointer border-indigo-500/20"
                >
                    {#snippet icon()}
                        <CreditCard size={24} />
                    {/snippet}
                </Card>
            </div>
            <div class="hover-animate-float">
                <Card
                    title={`Ingresos Ventas (${getModeLabel(salesIncomeMode)})`}
                    value={money(stats?.sales_income?.[salesIncomeMode])}
                    subtitle="Ventas de productos en el periodo"
                    onClick={() => (salesIncomeMode = nextMode(salesIncomeMode))}
                    class="cursor-pointer border-emerald-500/20"
                >
                    {#snippet icon()}
                        <TrendingUp size={24} />
                    {/snippet}
                </Card>
            </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <!-- Recent Attendance -->
            <div class="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 min-h-[200px]">
                <h2 class="text-lg font-bold mb-4 text-slate-900 dark:text-slate-100 flex items-center gap-2">
                    <Clock size={20} class="text-indigo-500" />
                    Asistencias Recientes
                </h2>

                <div class="space-y-3">
                    {#if stats?.recent_attendance && stats.recent_attendance.length > 0}
                        {#each stats.recent_attendance as record (record.id)}
                            <div class="flex items-center justify-between p-3 bg-slate-50 dark:bg-slate-800/50 rounded-2xl transition-all active:scale-[0.98]">
                                <div class="flex items-center gap-3">
                                    <div class="w-10 h-10 rounded-xl bg-indigo-500/10 flex items-center justify-center text-indigo-500 font-bold text-sm">
                                        {record.member_name?.charAt(0)}
                                    </div>
                                    <div>
                                        <p class="font-bold text-slate-900 dark:text-slate-100 text-sm">{record.member_name}</p>
                                        <p class="text-xs text-slate-500">{record.plan_name || 'Sin plan'}</p>
                                    </div>
                                </div>
                                <div class="text-right flex items-center gap-2">
                                    <div class="flex flex-col items-end">
                                        <p class="text-xs font-bold text-slate-600 dark:text-slate-300">
                                            {new Date(record.check_in).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                                        </p>
                                        <p class="text-[10px] text-slate-400">{new Date(record.check_in).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            </div>
                        {/each}
                    {:else}
                        <p class="text-slate-500 text-sm text-center py-8 italic">No hay asistencias recientes.</p>
                    {/if}
                </div>
            </div>

            <!-- Expiring Memberships -->
            <div class="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 min-h-[200px]">
                <div class="flex items-center justify-between mb-4">
                    <h2 class="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                        <AlertTriangle size={20} class={expiryFilter === 'upcoming' ? 'text-amber-500' : 'text-rose-500'} />
                        {expiryFilter === 'upcoming' ? 'Próximos vencimientos' : 'Membresías vencidas'}
                    </h2>
                    <div class="flex bg-slate-100 dark:bg-slate-800 p-1 rounded-xl border border-slate-200 dark:border-slate-700">
                        <button
                            onclick={() => (expiryFilter = 'upcoming')}
                            class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all {expiryFilter === 'upcoming'
                                ? 'bg-amber-100 text-amber-900 dark:bg-amber-500/15 dark:text-amber-300'
                                : 'text-slate-500 dark:text-slate-400'}"
                        >
                            Por vencer
                        </button>
                        <button
                            onclick={() => (expiryFilter = 'expired')}
                            class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all {expiryFilter === 'expired'
                                ? 'bg-rose-100 text-rose-900 dark:bg-rose-500/15 dark:text-rose-300'
                                : 'text-slate-500 dark:text-slate-400'}"
                        >
                            Vencidos
                        </button>
                    </div>
                </div>

                <div class="space-y-3">
                    {#if expiryFilter === 'upcoming'}
                        {#if stats?.expiring_memberships && stats.expiring_memberships.length > 0}
                            {#each stats.expiring_memberships as member (member.id)}
                                <div class="flex items-center justify-between p-3 bg-amber-50 dark:bg-amber-900/10 border border-amber-100 dark:border-amber-900/20 rounded-2xl transition-all active:scale-[0.98]">
                                    <div class="flex items-center gap-3">
                                        <div class="w-10 h-10 rounded-xl bg-amber-500/20 flex items-center justify-center text-amber-600">
                                            <AlertTriangle size={20} />
                                        </div>
                                        <div>
                                            <p class="font-bold text-slate-900 dark:text-slate-100 text-sm">{member.full_name}</p>
                                            <p class="text-xs text-slate-500">{member.plan_name || 'Membresía'}</p>
                                        </div>
                                    </div>
                                    <div class="text-right">
                                        <p class="text-xs font-semibold {member.days_remaining <= 2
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
                            <div class="flex flex-col items-center justify-center py-8 text-slate-500">
                                <p class="text-sm italic">No hay membresías próximas a vencer.</p>
                            </div>
                        {/if}
                    {:else}
                        {#if stats?.expired_memberships && stats.expired_memberships.length > 0}
                            {#each stats.expired_memberships as member (member.id)}
                                <div class="flex items-center justify-between p-3 bg-rose-50 dark:bg-rose-900/10 border border-rose-100 dark:border-rose-900/20 rounded-2xl transition-all active:scale-[0.98]">
                                    <div class="flex items-center gap-3">
                                        <div class="w-10 h-10 rounded-xl bg-rose-500/20 flex items-center justify-center text-rose-600">
                                            <X size={20} />
                                        </div>
                                        <div>
                                            <p class="font-bold text-slate-900 dark:text-slate-100 text-sm">{member.full_name}</p>
                                            <p class="text-xs text-slate-500">{member.plan_name || 'Membresía'}</p>
                                        </div>
                                    </div>
                                    <div class="text-right">
                                        <p class="text-xs font-semibold text-rose-800 dark:text-rose-300">
                                            Venció hace {Math.abs(member.days_remaining)} {Math.abs(member.days_remaining) === 1 ? 'día' : 'días'}
                                        </p>
                                        <p class="text-[10px] text-slate-400">{new Date(member.expiry_date).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <div class="flex flex-col items-center justify-center py-8 text-slate-500">
                                <p class="text-sm italic">No hay membresías vencidas.</p>
                            </div>
                        {/if}
                    {/if}
                </div>
            </div>
        </div>
    </div>
{/if}
