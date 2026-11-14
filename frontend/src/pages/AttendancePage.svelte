<script lang="ts">
    import { format, startOfMonth, endOfMonth, subDays, startOfDay, endOfDay, isValid, parseISO } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { onDestroy, untrack } from 'svelte';
    import { Search, CheckCircle2, X, Fingerprint, RefreshCw, Trash2, History, Loader2, Filter, Users, AlertTriangle } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { AttendanceService } from '../../bindings/gympro';
    import { app } from '../lib/app-store.svelte';
    import { onEvent } from '../lib/events';
    import { errMessage } from '../lib/errors';
    import { playSound } from '../lib/audio';
    import type { AttendanceRecord } from '../lib/types';
    import DatePicker from '../components/ui/DatePicker.svelte';

    let searchTerm = $state('');
    let records = $state<AttendanceRecord[]>([]);
    let loading = $state(false);
    let showDeleted = $state(false);

    // Filters
    const currentYear = new Date().getFullYear();
    const currentMonth = new Date().getMonth();

    let reportType = $state<'daily' | 'weekly' | 'biweekly' | 'monthly'>('daily');
    let selectedDate = $state(format(new Date(), 'yyyy-MM-dd'));
    let selectedYear = $state(currentYear);
    let selectedMonth = $state(currentMonth); // 0-11
    let showFiltersPopover = $state(false);
    let deleteConfirm = $state<{ isOpen: boolean; recordId: string | null }>({
        isOpen: false,
        recordId: null,
    });

    let isSearchFocused = $state(false);
    let isProcessingFingerprint = $state(false);

    // Ciclo de vida del listener de identificación
    let alive = true;
    onDestroy(() => {
        alive = false;
    });

    // Fingerprint Identification for search filtering
    $effect(() => {
        const focused = isSearchFocused;
        void focused;
        let isActive = true;
        let off: (() => void) | undefined;

        if (isSearchFocused) {
            app.setSensorMode('identification');
            off = onEvent<string>('fingerprint-scanned', (template) => {
                if (!isActive) return;
                void identifyMember(template);
            });
        } else {
            app.setSensorMode('attendance');
        }

        return () => {
            isActive = false;
            off?.();
            app.setSensorMode('attendance');
        };
    });

    async function identifyMember(template: string) {
        let toastId: string | number | undefined;
        try {
            isProcessingFingerprint = true;
            toastId = toast.loading('Buscando cliente por huella...');
            const member = await AttendanceService.IdentifyMemberByFingerprint(template);
            if (!member) throw new Error('Huella no reconocida o no registrada');

            toast.dismiss(toastId);
            playSound('success');
            toast.success(`Cliente identificado: ${member.full_name}`);

            // Set the page search term to member's full name to filter attendance records
            searchTerm = member.full_name;

            setTimeout(() => {
                if (alive) isProcessingFingerprint = false;
            }, 1500);
        } catch (error) {
            if (toastId) toast.dismiss(toastId);
            console.error('Error identifying member:', errMessage(error));
            playSound('error');
            toast.error('Huella no reconocida o no registrada');
            setTimeout(() => {
                if (alive) isProcessingFingerprint = false;
            }, 1500);
        }
    }

    const months = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];

    const years = $derived.by(() => {
        const yearsSet = new Set<number>();
        yearsSet.add(currentYear);
        // Add past 5 years just in case
        for (let i = 1; i <= 5; i++) {
            yearsSet.add(currentYear - i);
        }
        return Array.from(yearsSet).sort((a, b) => b - a);
    });

    function getDateRange() {
        let from = selectedDate;
        let to = selectedDate;

        if (reportType === 'daily') {
            // Already set
        } else if (reportType === 'weekly') {
            const now = new Date();
            to = format(endOfDay(now), 'yyyy-MM-dd');
            from = format(startOfDay(subDays(now, 6)), 'yyyy-MM-dd');
        } else if (reportType === 'biweekly') {
            const now = new Date();
            to = format(endOfDay(now), 'yyyy-MM-dd');
            from = format(startOfDay(subDays(now, 14)), 'yyyy-MM-dd');
        } else if (reportType === 'monthly') {
            const date = new Date(selectedYear, selectedMonth, 1);
            from = format(startOfMonth(date), 'yyyy-MM-dd');
            to = format(endOfMonth(date), 'yyyy-MM-dd');
        }

        return { from, to };
    }

    function getReportTitle() {
        if (reportType === 'daily') {
            if (!selectedDate) return `Fecha no seleccionada`;
            const date = parseISO(selectedDate);
            if (!isValid(date)) return `Fecha inválida`;
            return `${format(date, "d 'de' MMMM, yyyy", { locale: es })}`;
        } else if (reportType === 'weekly') {
            const date = new Date();
            return `Semana del ${format(subDays(date, 6), 'd MMM', { locale: es })} al ${format(date, 'd MMM, yyyy', { locale: es })}`;
        } else if (reportType === 'biweekly') {
            const date = new Date();
            return `Quincena del ${format(subDays(date, 14), 'd MMM', { locale: es })} al ${format(date, 'd MMM, yyyy', { locale: es })}`;
        } else {
            return `${months[selectedMonth]} ${selectedYear}`;
        }
    }

    async function fetchAttendance() {
        if (records.length === 0) loading = true;
        try {
            const { from, to } = getDateRange();
            console.log(`Fetching attendance from ${from} to ${to} (Show deleted: ${showDeleted})`);

            const result = await AttendanceService.GetAttendanceHistory(from, to, showDeleted) ?? [];
            console.log('Attendance records received:', result.length);
            records = result;
        } catch (error) {
            console.error('Error fetching attendance:', errMessage(error));
        } finally {
            loading = false;
        }
    }

    $effect(() => {
        // reportType, selectedDate, selectedYear, selectedMonth, showDeleted, refreshTrigger
        const trigger = app.refreshTrigger;
        const type = reportType;
        const date = selectedDate;
        const year = selectedYear;
        const month = selectedMonth;
        const del = showDeleted;
        void trigger;
        void type;
        void date;
        void year;
        void month;
        void del;
        // fetchAttendance lee `records` antes del primer await; sin untrack el
        // efecto se re-ejecuta cada vez que escribe el resultado (bucle infinito).
        void untrack(() => fetchAttendance());
    });

    function handleDelete(id: string) {
        deleteConfirm = { isOpen: true, recordId: id };
    }

    async function handleConfirmDelete() {
        const recordId = deleteConfirm.recordId;
        if (!recordId) return;

        try {
            // Find the record name before deleting
            const record = records.find((r) => r.id === recordId);
            const memberName = record?.full_name || 'Desconocido';
            const date = record ? format(new Date(record.check_in), 'dd/MM/yyyy') : '';

            await AttendanceService.DeleteAttendance(recordId);
            void fetchAttendance();
            app.triggerRefresh();
            playSound('success');
            toast.success(`Asistencia de ${memberName} (${date}) eliminada`, {
                description: 'El registro fue eliminado permanentemente',
            });
        } catch (error) {
            console.error('Error deleting attendance:', errMessage(error));
            playSound('error');
            toast.error('Error al eliminar registro de asistencia');
        } finally {
            deleteConfirm = { isOpen: false, recordId: null };
        }
    }

    const filteredAttendance = $derived(records.filter((record) => record.full_name.toLowerCase().includes(searchTerm.toLowerCase())));

    // El indicador refleja el estado real del lector (lo publica el escaneo de
    // fondo en Go); nunca se muestra "activo" por defecto.
    const sensorView = $derived.by(() => {
        switch (app.sensorState) {
            case 'connected':
                return {
                    label: 'Sensor activo',
                    tone: 'bg-indigo-900/20 border-indigo-500/50 text-indigo-300',
                    icon: 'animate-pulse',
                    live: true,
                };
            case 'starting':
                return {
                    label: 'Sensor iniciando…',
                    tone: 'bg-amber-900/20 border-amber-500/40 text-amber-300',
                    icon: '',
                    live: false,
                };
            case 'disconnected':
                return {
                    label: 'Sensor desconectado',
                    tone: 'bg-rose-900/20 border-rose-500/40 text-rose-300',
                    icon: '',
                    live: false,
                };
            default:
                return {
                    label: 'Sensor no disponible',
                    tone: 'bg-slate-800/60 border-slate-600 text-slate-400',
                    icon: '',
                    live: false,
                };
        }
    });
</script>

<div class="space-y-8 animate-in fade-in duration-500">
    <!-- Filters Ribbon -->
    <div class="bg-slate-800/50 p-3 rounded-3xl border border-slate-700 flex flex-col lg:flex-row gap-3 lg:items-center justify-between">
        <div class="flex flex-wrap items-center gap-3">
            <!-- Total Count Component -->
            <div class="flex items-center gap-2 bg-blue-500/10 px-3 py-1.5 rounded-xl border border-blue-500/20 shrink-0">
                <Users size={16} class="text-blue-400" />
                <span class="text-[10px] text-blue-200 font-bold uppercase tracking-wider">Hoy</span>
                <span class="text-sm font-black text-blue-400 leading-none">{filteredAttendance.length}</span>
            </div>

            <!-- Status Indicator -->
            <div
                class="flex items-center gap-2 px-3 py-1.5 rounded-xl border transition-all duration-500 shrink-0 {sensorView.tone}"
                title={app.sensorMessage || sensorView.label}
            >
                <div class="relative">
                    <Fingerprint size={16} class={sensorView.icon} />
                    {#if sensorView.live}
                        <span class="absolute -top-1 -right-1 flex h-1.5 w-1.5">
                            <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-indigo-400 opacity-75"></span>
                            <span class="relative inline-flex rounded-full h-1.5 w-1.5 bg-indigo-500"></span>
                        </span>
                    {/if}
                </div>
                <span class="font-bold text-xs whitespace-nowrap">{sensorView.label}</span>
            </div>

            <div class="h-6 w-px bg-slate-700 hidden lg:block"></div>

            <div class="flex items-center gap-2 text-slate-300">
                <Filter size={18} />
                <span class="font-medium text-sm">Periodo:</span>
            </div>

            <!-- Report Type Ribbon -->
            <div class="relative">
                <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700 overflow-x-auto max-w-full scrollbar-hide">
                    <button
                        type="button"
                        onclick={() => {
                            if (reportType === 'daily') {
                                showFiltersPopover = !showFiltersPopover;
                            } else {
                                reportType = 'daily';
                                selectedDate = format(new Date(), 'yyyy-MM-dd');
                                showFiltersPopover = true;
                            }
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all whitespace-nowrap {reportType === 'daily'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                    >
                        Diario
                    </button>
                    <button
                        type="button"
                        onclick={() => {
                            reportType = 'weekly';
                            showFiltersPopover = false;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all whitespace-nowrap {reportType === 'weekly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                    >
                        Semanal
                    </button>
                    <button
                        type="button"
                        onclick={() => {
                            reportType = 'biweekly';
                            showFiltersPopover = false;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all whitespace-nowrap {reportType === 'biweekly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                    >
                        Quincenal
                    </button>
                    <button
                        type="button"
                        onclick={() => {
                            if (reportType === 'monthly') {
                                showFiltersPopover = !showFiltersPopover;
                            } else {
                                reportType = 'monthly';
                                showFiltersPopover = true;
                            }
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all whitespace-nowrap {reportType === 'monthly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                    >
                        Mensual
                    </button>
                </div>

                <!-- Popover de configuración de filtros -->
                {#if showFiltersPopover}
                    <div class="absolute top-full left-0 mt-3 z-50 animate-in fade-in zoom-in-95 duration-200 origin-top-left">
                        <div class="bg-slate-800 border border-slate-700 p-3 rounded-xl shadow-xl shadow-black/50 flex items-center gap-3 min-w-max relative">
                            <!-- Flecha decorativa -->
                            <div class="absolute -top-1.5 left-8 w-3 h-3 bg-slate-800 border-t border-l border-slate-700 transform rotate-45"></div>

                            {#if reportType === 'monthly'}
                                <div class="flex items-center gap-2">
                                    <select
                                        value={selectedYear}
                                        onchange={(e) => (selectedYear = Number(e.currentTarget.value))}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md focus:ring-indigo-500 focus:border-indigo-500 block p-1.5 outline-none [&>option]:bg-slate-800 [&>option]:text-slate-200"
                                        title="Seleccionar Año"
                                        aria-label="Seleccionar Año"
                                    >
                                        {#each years as year (year)}
                                            <option value={year}>{year}</option>
                                        {/each}
                                    </select>
                                    <select
                                        value={selectedMonth}
                                        onchange={(e) => (selectedMonth = Number(e.currentTarget.value))}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md focus:ring-indigo-500 focus:border-indigo-500 block p-1.5 outline-none [&>option]:bg-slate-800 [&>option]:text-slate-200"
                                        title="Seleccionar Mes"
                                        aria-label="Seleccionar Mes"
                                    >
                                        {#each months as month, index (month)}
                                            <option value={index}>{month}</option>
                                        {/each}
                                    </select>
                                </div>
                            {/if}

                            {#if reportType === 'daily'}
                                <div class="w-64">
                                    <DatePicker
                                        value={selectedDate}
                                        onChange={(v) => (selectedDate = v)}
                                        placeholder="Seleccionar día"
                                    />
                                </div>
                            {/if}

                            <div class="h-6 w-px bg-slate-700 mx-1"></div>

                            <button
                                type="button"
                                onclick={() => (showFiltersPopover = false)}
                                class="p-1.5 hover:bg-slate-700 rounded-full text-slate-400 hover:text-slate-200 transition-colors"
                                title="Cerrar configuración"
                            >
                                <X size={14} />
                            </button>
                        </div>
                    </div>
                {/if}
            </div>
        </div>

        <div class="flex flex-wrap items-center gap-3 w-full lg:w-auto">
            <div class="h-8 w-px bg-slate-700 hidden lg:block"></div>

            <div class="relative flex-1 lg:flex-none">
                <Search size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                <input
                    type="text"
                    placeholder="Buscar cliente..."
                    class="pl-10 pr-24 py-2 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 w-full lg:w-56 transition-all"
                    value={searchTerm}
                    oninput={(e) => (searchTerm = e.currentTarget.value)}
                    onfocus={() => (isSearchFocused = true)}
                    onblur={() => setTimeout(() => (isSearchFocused = false), 300)}
                    title="Buscar por nombre"
                    aria-label="Buscar por nombre"
                />
                <div class="absolute right-3 top-1/2 -translate-y-1/2 flex items-center gap-1.5 pointer-events-none">
                    <span
                        class="text-[9px] font-bold px-1.5 py-0.5 rounded transition-all duration-300 {isProcessingFingerprint
                            ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30'
                            : isSearchFocused && app.sensorState === 'connected'
                                ? 'bg-indigo-500/20 text-indigo-400 border border-indigo-500/30 animate-pulse'
                                : 'opacity-0'}"
                    >
                        {isProcessingFingerprint ? 'PROCESANDO' : 'HUELLA LISTA'}
                    </span>
                    <Fingerprint
                        size={18}
                        class="transition-all duration-300 {isProcessingFingerprint
                            ? 'text-emerald-400 animate-pulse scale-110'
                            : isSearchFocused && app.sensorState === 'connected'
                                ? 'text-indigo-400 animate-pulse scale-105'
                                : 'text-slate-500 opacity-60'}"
                    />
                </div>
            </div>

            <button
                type="button"
                onclick={() => (showDeleted = !showDeleted)}
                class="flex items-center justify-center gap-2 px-4 py-3 rounded-xl transition-all border {showDeleted
                    ? 'bg-rose-900/30 border-rose-800 text-rose-400 hover:bg-rose-900/50'
                    : 'bg-slate-800 border-slate-700 text-slate-400 hover:bg-slate-700 hover:text-slate-200'}"
            >
                <History size={18} />
                <span class="hidden sm:inline">
                    {showDeleted ? 'Ocultar Eliminados' : 'Ver Eliminados'}
                </span>
            </button>
        </div>
    </div>

    <!-- Attendance List -->
    <div class="bg-slate-900 p-6 rounded-2xl border border-slate-800 shadow-sm">
        <div class="flex justify-between items-center mb-4">
            <h2 class="text-lg font-bold text-slate-100">
                {showDeleted ? 'Historial de Eliminados' : 'Registros'} - {getReportTitle()}
            </h2>
            <button type="button" onclick={() => void fetchAttendance()} class="text-slate-400 hover:text-white transition-colors" title="Refrescar asistencias" aria-label="Refrescar asistencias">
                <RefreshCw size={18} />
            </button>
        </div>

        {#if loading}
            <div class="flex flex-col items-center justify-center py-20 text-slate-500 gap-3">
                <Loader2 size={32} class="animate-spin text-indigo-500" />
                <p class="font-bold uppercase text-xs tracking-widest">Cargando registros...</p>
            </div>
        {:else if filteredAttendance.length > 0}
            <!-- Desktop Table View -->
            <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-slate-700">
                    <thead>
                        <tr>
                            <th class="px-4 py-2 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Cliente</th>
                            <th class="px-4 py-2 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha</th>
                            <th class="px-4 py-2 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Hora</th>
                            <th class="px-4 py-2 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Estado</th>
                            {#if !showDeleted}
                                <th class="px-4 py-2 text-right text-xs font-medium text-slate-400 uppercase tracking-wider">Acciones</th>
                            {/if}
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-800">
                        {#each filteredAttendance as record (record.id)}
                            {@const dateObj = new Date(record.check_in)}
                            <tr class="hover:bg-slate-800/50 transition-colors">
                                <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200">{record.full_name}</td>
                                <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{format(dateObj, 'dd/MM/yyyy')}</td>
                                <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{format(dateObj, 'hh:mm a')}</td>
                                <td class="px-4 py-3 whitespace-nowrap text-sm">
                                    <span
                                        class="px-2 py-1 rounded-full text-xs font-semibold flex items-center w-fit gap-1 {showDeleted
                                            ? 'bg-rose-500/20 text-rose-400'
                                            : 'bg-emerald-500/20 text-emerald-400'}"
                                    >
                                        {#if showDeleted}
                                            <X size={12} />
                                        {:else}
                                            <CheckCircle2 size={12} />
                                        {/if}
                                        {record.status}
                                    </span>
                                </td>
                                {#if !showDeleted}
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-right">
                                        <button
                                            type="button"
                                            onclick={() => handleDelete(record.id)}
                                            class="text-rose-500 hover:text-rose-400 transition-colors p-1 hover:bg-rose-500/15 rounded-lg"
                                            title="Eliminar registro"
                                        >
                                            <Trash2 size={18} />
                                        </button>
                                    </td>
                                {/if}
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
        {:else}
            <p class="text-slate-500 text-center py-20 font-medium italic">
                {showDeleted ? 'No hay registros eliminados para este periodo.' : 'No se encontraron registros de asistencia para este periodo.'}
            </p>
        {/if}
    </div>

    <!-- Real Fingerprint Modal - REMOVED for Continuous Scan (escaneo global en MainLayout) -->

    <!-- Delete Confirmation -->
    {#if deleteConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <button
                type="button"
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                aria-label="Cancelar eliminación"
                onclick={() => (deleteConfirm = { isOpen: false, recordId: null })}
            ></button>
            <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4 border border-red-500/20">
                        <AlertTriangle size={32} class="text-red-500" />
                    </div>
                    <h3 class="text-xl font-bold text-slate-100 mb-2">¿Confirmar Eliminación?</h3>
                    <p class="text-slate-400 text-sm mb-6">
                        Esta acción no se puede deshacer. El registro de asistencia será eliminado permanentemente.
                    </p>
                    <div class="flex gap-3 w-full">
                        <button
                            type="button"
                            onclick={() => (deleteConfirm = { isOpen: false, recordId: null })}
                            class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                        >
                            Cancelar
                        </button>
                        <button
                            type="button"
                            onclick={() => void handleConfirmDelete()}
                            class="flex-1 px-4 py-2.5 bg-red-600 hover:bg-red-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-red-600/20 active:scale-95"
                        >
                            Eliminar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>
