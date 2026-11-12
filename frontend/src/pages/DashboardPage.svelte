<script lang="ts">
    import { CalendarCheck, CreditCard, TrendingUp, Users, AlertTriangle, Clock, X } from 'lucide-svelte';
    import { DashboardService } from '../../bindings/gympro';
    import Card from '../components/common/Card.svelte';
    import { app } from '../lib/app-store.svelte';
    import type { DashboardStats } from '../lib/types';

    type PeriodMode = 'today' | 'week' | 'fortnight' | 'month';

    let stats = $state<DashboardStats | null>(null);
    let loading = $state(true);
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
            console.log('Dashboard Stats Loaded:', $state.snapshot(stats));
        } catch (error) {
            console.error('Error loading dashboard stats:', error);
        } finally {
            loading = false;
        }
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
    <div class="space-y-8 animate-pulse">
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
{:else}
    <div class="space-y-8 animate-in fade-in duration-500">
        <header>
            <h1 class="text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight">Dashboard</h1>
            <p class="text-slate-500 dark:text-slate-400 text-sm">Bienvenido al panel de control de GymPro.</p>
        </header>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
            <div class="hover-animate-float">
                <Card
                    title={`Asistencias (${getModeLabel(attendanceMode)})`}
                    value={(stats?.attendance?.[attendanceMode] || 0).toString()}
                    trend={{ value: 0, isPositive: true }}
                    subtitle="Click para cambiar periodo"
                    onClick={() => (attendanceMode = nextMode(attendanceMode))}
                    active={true}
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
                    trend={{ value: 0, isPositive: true }}
                    subtitle="Total registrados con plan vigente"
                    active={true}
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
                    trend={{ value: 0, isPositive: true }}
                    subtitle="Click para cambiar periodo"
                    onClick={() => (incomeMode = nextMode(incomeMode))}
                    active={true}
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
                    trend={{ value: 0, isPositive: true }}
                    subtitle="Ventas de productos en el periodo"
                    onClick={() => (salesIncomeMode = nextMode(salesIncomeMode))}
                    active={true}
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
            <div class="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-sm min-h-[300px]">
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
            <div class="bg-white dark:bg-slate-900 p-6 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-sm min-h-[300px]">
                <div class="flex items-center justify-between mb-4">
                    <h2 class="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                        <AlertTriangle size={20} class={expiryFilter === 'upcoming' ? 'text-amber-500' : 'text-rose-500'} />
                        {expiryFilter === 'upcoming' ? 'Pagos a Vencerse' : 'Vencidos (15 días)'}
                    </h2>
                    <div class="flex bg-slate-100 dark:bg-slate-800 p-1 rounded-xl border border-slate-200 dark:border-slate-700">
                        <button
                            onclick={() => (expiryFilter = 'upcoming')}
                            class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all {expiryFilter === 'upcoming'
                                ? 'bg-amber-500 text-white shadow-md'
                                : 'text-slate-500 dark:text-slate-400'}"
                        >
                            Próximos
                        </button>
                        <button
                            onclick={() => (expiryFilter = 'expired')}
                            class="px-3 py-1.5 rounded-lg text-xs font-bold transition-all {expiryFilter === 'expired'
                                ? 'bg-rose-500 text-white shadow-md'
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
                                        <p class="text-xs font-black {member.days_remaining <= 2 ? 'text-rose-500' : 'text-amber-600'}">
                                            {member.days_remaining <= 0 ? 'VENCE HOY' : `VENCE EN ${member.days_remaining} DÍAS`}
                                        </p>
                                        <p class="text-[10px] text-slate-400">{new Date(member.expiry_date).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <div class="flex flex-col items-center justify-center py-8 text-slate-500">
                                <p class="text-sm italic">No hay pagos próximos a vencer.</p>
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
                                        <p class="text-xs font-black text-rose-600">VENCIDO {Math.abs(member.days_remaining)} DÍAS</p>
                                        <p class="text-[10px] text-slate-400">{new Date(member.expiry_date).toLocaleDateString()}</p>
                                    </div>
                                </div>
                            {/each}
                        {:else}
                            <div class="flex flex-col items-center justify-center py-8 text-slate-500">
                                <p class="text-sm italic">No hay pagos vencidos recientemente.</p>
                            </div>
                        {/if}
                    {/if}
                </div>
            </div>
        </div>
    </div>
{/if}
