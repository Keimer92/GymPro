<script lang="ts">
    import { format, isBefore, parseISO, isWithinInterval, startOfDay, endOfDay, subDays, addDays, isValid } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { FileText, Filter, DollarSign, UserX, AlertCircle, ChevronDown } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { MemberService, PaymentService, UserService } from '../../bindings/gympro';
    import type { MemberListItem, PaymentWithMember, User } from '../lib/types';
    import { app } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import { exportTablePdf, money } from '../lib/pdf-table';
    import Pagination from '../components/ui/Pagination.svelte';
    import PdfPrintActions from '../components/ui/PdfPrintActions.svelte';

    type ReportType = 'daily' | 'weekly' | 'biweekly' | 'monthly' | 'range';
    type ViewMode = 'income' | 'expirations';

    let payments = $state<PaymentWithMember[]>([]);
    let members = $state<MemberListItem[]>([]);
    let users = $state<User[]>([]);
    let loading = $state(true);

    // Filtros
    const currentYear = new Date().getFullYear();
    const currentMonth = new Date().getMonth();

    let selectedYear = $state(currentYear);
    let selectedMonth = $state(currentMonth); // 0-11
    let reportType = $state<ReportType>('daily');
    let viewMode = $state<ViewMode>('income');
    let selectedDate = $state(format(new Date(), 'yyyy-MM-dd'));
    let rangeStart = $state(format(new Date(), 'yyyy-MM-dd'));
    let rangeEnd = $state(format(new Date(), 'yyyy-MM-dd'));
    let selectedMember = $state<string>('all');
    let selectedUser = $state<string>('all');
    let memberSearchTerm = $state('');
    let isMemberDropdownOpen = $state(false);
    let isUserDropdownOpen = $state(false);
    let showFiltersPopover = $state(false);
    // Popover posicionado con `position: fixed` para no recortarse ni quedar
    // detrás de la tabla si algún contenedor ancestro recorta (`overflow`).
    let periodBtnEl = $state<HTMLButtonElement>();
    let popoverPos = $state<{ top: number; left: number } | null>(null);

    function updatePeriodPopoverPos() {
        if (!periodBtnEl) return;
        const r = periodBtnEl.getBoundingClientRect();
        const left = Math.min(r.left, window.innerWidth - 250);
        popoverPos = { top: r.bottom + 8, left: Math.max(8, left) };
    }

    function togglePeriodPopover() {
        showFiltersPopover = !showFiltersPopover;
        if (showFiltersPopover) queueMicrotask(updatePeriodPopoverPos);
    }

    $effect(() => {
        if (!showFiltersPopover) return;
        const handler = () => updatePeriodPopoverPos();
        window.addEventListener('scroll', handler, true);
        window.addEventListener('resize', handler);
        return () => {
            window.removeEventListener('scroll', handler, true);
            window.removeEventListener('resize', handler);
        };
    });

    const months = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];

    const periodOptions: { value: ReportType; label: string }[] = [
        { value: 'daily', label: 'Diario' },
        { value: 'weekly', label: 'Semanal' },
        { value: 'biweekly', label: 'Quincenal' },
        { value: 'monthly', label: 'Mensual' },
        { value: 'range', label: 'Rango de fechas' },
    ];

    // Etiqueta corta del periodo activo para el botón del popover.
    const periodLabel = $derived.by(() => {
        switch (reportType) {
            case 'daily': {
                const date = parseISO(selectedDate);
                return isValid(date) ? format(date, 'd MMM', { locale: es }) : 'Diario';
            }
            case 'weekly':
                return 'Semanal';
            case 'biweekly':
                return 'Quincenal';
            case 'range': {
                const s = rangeStart ? format(parseISO(rangeStart), 'd MMM', { locale: es }) : '…';
                const e = rangeEnd ? format(parseISO(rangeEnd), 'd MMM', { locale: es }) : '…';
                return `${s} - ${e}`;
            }
            default:
                return `${months[selectedMonth]} ${selectedYear}`;
        }
    });

    function selectPeriod(value: ReportType) {
        reportType = value;
        if (value === 'daily' && !selectedDate) selectedDate = format(new Date(), 'yyyy-MM-dd');
        // Deja el popover abierto cuando el periodo necesita elegir fechas.
        showFiltersPopover = value === 'daily' || value === 'monthly' || value === 'range';
    }

    // ¿La fecha cae dentro del rango [inicio, fin] (inclusive)?
    function inRange(date: Date, start: string, end: string): boolean {
        const t = date.getTime();
        const s = start ? startOfDay(parseISO(start)).getTime() : -Infinity;
        const e = end ? endOfDay(parseISO(end)).getTime() : Infinity;
        return t >= s && t <= e;
    }

    function formatDateNI(dateStr: string | Date) {
        try {
            const d = typeof dateStr === 'string' ? parseISO(dateStr) : dateStr;
            if (!isValid(d)) return typeof dateStr === 'string' ? dateStr : '---';
            const f = format(d, 'dd/MMMM/yyyy', { locale: es });
            const p = f.split('/');
            if (p.length === 3) p[1] = p[1].charAt(0).toUpperCase() + p[1].slice(1);
            return p.join('/');
        } catch (e) {
            return typeof dateStr === 'string' ? dateStr : '---';
        }
    }

    const years = $derived.by(() => {
        const yearsSet = new Set<number>();
        yearsSet.add(currentYear);

        // Use current page data instead of all payments
        payments.forEach((p) => {
            try {
                const date = parseISO(p.payment_date);
                if (isValid(date)) {
                    yearsSet.add(date.getFullYear());
                }
            } catch (e) {
                // ignore invalid dates
            }
        });

        return Array.from(yearsSet).sort((a, b) => b - a);
    });

    let hasLoadedOnce = false;

    async function fetchData() {
        try {
            if (!hasLoadedOnce) {
                loading = true;
            }

            // Fetch independientemente para que un fallo en get_users/get_members
            // no bloquee la carga de pagos (Promise.all corta al primer rechazo).
            const [paymentsResult, membersResult, usersResult] = await Promise.allSettled([
                PaymentService.GetPayments(),
                MemberService.GetMembers(),
                UserService.GetUsers(),
            ]);

            if (paymentsResult.status === 'fulfilled') {
                payments = paymentsResult.value as PaymentWithMember[];
            } else {
                console.error('Error fetching payments:', paymentsResult.reason);
                toast.error('Error al cargar los pagos del reporte');
            }

            if (membersResult.status === 'fulfilled') {
                members = membersResult.value as MemberListItem[];
            } else {
                console.error('Error fetching members:', membersResult.reason);
            }

            if (usersResult.status === 'fulfilled') {
                users = usersResult.value as User[];
            } else {
                console.error('Error fetching users:', usersResult.reason);
            }
        } catch (error) {
            console.error('Error fetching data:', error);
            toast.error('Error al cargar datos del reporte');
        } finally {
            loading = false;
            hasLoadedOnce = true;
        }
    }

    $effect(() => {
        // Red de reactividad: el trigger global de refresco reemplaza el
        // listener de eventos de Tauri.
        const trigger = app.refreshTrigger;
        void trigger;
        fetchData();
    });

    function getFilteredData(): PaymentWithMember[] {
        let filtered = payments;

        if (viewMode === 'income') {
            filtered = payments.filter((payment) => {
                // Member filter
                if (selectedMember !== 'all' && payment.member_id !== selectedMember) {
                    return false;
                }

                // User filter
                if (selectedUser !== 'all' && payment.user_id !== selectedUser) {
                    return false;
                }

                if (!payment.payment_date) return false;
                const date = parseISO(payment.payment_date);
                if (!isValid(date)) return false;

                const dateStr = format(date, 'yyyy-MM-dd');

                if (reportType === 'daily') {
                    if (!selectedDate) return true;
                    return dateStr === selectedDate;
                } else if (reportType === 'monthly') {
                    return date.getFullYear() === selectedYear && date.getMonth() === selectedMonth;
                } else if (reportType === 'weekly') {
                    const now = new Date();
                    const end = endOfDay(now);
                    const start = startOfDay(subDays(now, 6));
                    return isWithinInterval(date, { start, end });
                } else if (reportType === 'biweekly') {
                    const now = new Date();
                    const end = endOfDay(now);
                    const start = startOfDay(subDays(now, 14));
                    return isWithinInterval(date, { start, end });
                } else if (reportType === 'range') {
                    return inRange(date, rangeStart, rangeEnd);
                }
                return true;
            }).sort((a, b) => {
                const dateA = new Date(a.payment_date).getTime();
                const dateB = new Date(b.payment_date).getTime();
                return dateB - dateA;
            });

            return filtered;
        } else {
            // Expirations mode
            // First, get the latest payment for each member to determine their current status
            const latestPayments = new Map<string, PaymentWithMember>();

            payments.forEach((payment) => {
                const existing = latestPayments.get(payment.member_id);
                if (!existing || new Date(payment.expiry_date) > new Date(existing.expiry_date)) {
                    latestPayments.set(payment.member_id, payment);
                }
            });

            const expirationsInPeriod = Array.from(latestPayments.values())
                .filter((payment) => {
                    // Member filter
                    if (selectedMember !== 'all' && payment.member_id !== selectedMember) {
                        return false;
                    }

                    // User filter
                    if (selectedUser !== 'all' && payment.user_id !== selectedUser) {
                        return false;
                    }

                    if (!payment.expiry_date) return false;
                    const expiryDate = parseISO(payment.expiry_date);

                    if (reportType === 'daily') {
                        if (!selectedDate) return true;
                        return format(expiryDate, 'yyyy-MM-dd') === selectedDate;
                    } else if (reportType === 'monthly') {
                        return expiryDate.getFullYear() === selectedYear && expiryDate.getMonth() === selectedMonth;
                    } else if (reportType === 'weekly') {
                        const now = new Date();
                        const start = startOfDay(now);
                        const end = endOfDay(addDays(now, 6)); // próximos 7 días
                        return isWithinInterval(expiryDate, { start, end });
                    } else if (reportType === 'biweekly') {
                        const now = new Date();
                        const start = startOfDay(now);
                        const end = endOfDay(addDays(now, 14)); // próximos 15 días
                        return isWithinInterval(expiryDate, { start, end });
                    } else if (reportType === 'range') {
                        return inRange(expiryDate, rangeStart, rangeEnd);
                    }
                    return true;
                })
                .sort((a, b) => new Date(a.expiry_date).getTime() - new Date(b.expiry_date).getTime());

            return expirationsInPeriod;
        }
    }

    function getReportTitle() {
        let base = 'Reporte';
        if (viewMode === 'income') base = 'Reporte de Membresías';
        else if (viewMode === 'expirations') base = 'Reporte de Vencimientos';

        if (reportType === 'daily') {
            if (!selectedDate) return `${base} - Fecha no seleccionada`;
            const date = parseISO(selectedDate);
            if (!isValid(date)) return `${base} - Fecha inválida`;
            return `${base} - ${formatDateNI(date)}`;
        } else if (reportType === 'weekly') {
            const date = new Date();
            if (viewMode === 'expirations') {
                return `${base} - Próxima semana: ${formatDateNI(date)} al ${formatDateNI(addDays(date, 6))}`;
            }
            return `${base} - Semana de ${formatDateNI(subDays(date, 6))} al ${formatDateNI(date)}`;
        } else if (reportType === 'biweekly') {
            const date = new Date();
            if (viewMode === 'expirations') {
                return `${base} - Próxima quincena: ${formatDateNI(date)} al ${formatDateNI(addDays(date, 14))}`;
            }
            return `${base} - Quincena de ${formatDateNI(subDays(date, 14))} al ${formatDateNI(date)}`;
        } else if (reportType === 'range') {
            const s = rangeStart ? formatDateNI(rangeStart) : '…';
            const e = rangeEnd ? formatDateNI(rangeEnd) : '…';
            return `${base} - Del ${s} al ${e}`;
        } else {
            return `${base} - ${months[selectedMonth]} ${selectedYear}`;
        }
    }

    // Paginación
    const savedPageSize = localStorage.getItem('reports_page_size');
    let currentPage = $state(1);
    let pageSize = $state(savedPageSize ? parseInt(savedPageSize) : 25);

    const allFilteredData = $derived.by(getFilteredData);

    // Reset to page 1 when filters change
    let previousCount = -1;
    $effect(() => {
        const count = allFilteredData.length;
        if (count !== previousCount) {
            previousCount = count;
            currentPage = 1;
        }
    });

    const paginatedData = $derived.by(() => {
        const totalItems = allFilteredData.length;
        const totalPages = Math.ceil(totalItems / pageSize);
        const start = (currentPage - 1) * pageSize;
        const pageData = allFilteredData.slice(start, start + pageSize);
        return { data: pageData, totalItems, totalPages };
    });

    const filteredData = $derived(paginatedData.data);
    const totalIncome = $derived(viewMode === 'income' ? allFilteredData.reduce((sum, item) => sum + item.amount, 0) : 0);

    const filteredMembers = $derived(members.filter((m) => m.full_name.toLowerCase().includes(memberSearchTerm.toLowerCase())));

    function userNameFor(payment: PaymentWithMember) {
        return payment.user_name || users.find((u) => u.id === payment.user_id)?.full_name || '---';
    }

    function handlePageSizeChange(size: number) {
        pageSize = size;
        localStorage.setItem('reports_page_size', size.toString());
        currentPage = 1;
    }

    async function handleExportPDF() {
        const income = viewMode === 'income';
        const columns = income
            ? [
                  { header: 'Cliente', width: 26 },
                  { header: 'Plan', width: 16 },
                  { header: 'Fecha', width: 13 },
                  { header: 'Vencimiento', width: 14 },
                  { header: 'Monto', width: 13, align: 'right' as const },
                  { header: 'Método', width: 11 },
                  { header: 'Usuario', width: 12 },
              ]
            : [
                  { header: 'Cliente', width: 45 },
                  { header: 'Plan', width: 25 },
                  { header: 'Vencimiento', width: 18 },
                  { header: 'Estado', width: 12 },
              ];

        const rows = allFilteredData.map((item) =>
            income
                ? [
                      item.full_name,
                      item.plan_name || '-',
                      formatDateNI(item.payment_date),
                      formatDateNI(item.expiry_date),
                      money(item.amount),
                      item.payment_method,
                      userNameFor(item),
                  ]
                : [
                      item.full_name,
                      item.plan_name || '-',
                      formatDateNI(item.expiry_date),
                      isBefore(parseISO(item.expiry_date), new Date()) ? 'Vencido' : 'Activo',
                  ],
        );

        const typeLabel = income ? 'Ingresos' : 'Vencimientos';
        const fileName = `Reporte_${typeLabel}_GymPro_${format(new Date(), 'yyyy-MM-dd_HHmm')}.pdf`;

        try {
            const path = await exportTablePdf(
                {
                    gymName: app.appName || 'Gym',
                    title: getReportTitle(),
                    generatedAt: generatedAtLabel(),
                    logo: app.logo,
                    columns,
                    rows,
                    totalsLabel: income ? 'Total Ingresos' : 'Total Vencidos',
                    totalsValue: income
                        ? money(totalIncome)
                        : String(allFilteredData.length),
                },
                fileName,
            );

            toast.success('Reporte exportado correctamente', { description: path });
        } catch (error) {
            console.error('Error generating PDF:', error);
            toast.error('Error al exportar PDF: ' + errMessage(error));
        }
    }

    function generatedAtLabel() {
        const f = format(new Date(), 'dd/MMMM/yyyy hh:mm a', { locale: es });
        const p = f.split('/');
        if (p.length >= 2) p[1] = p[1].charAt(0).toUpperCase() + p[1].slice(1);
        return p.join('/');
    }
</script>

<div class="h-full min-h-0 flex flex-col gap-6 relative print:block print:h-auto">
    <!-- Vista de impresión / PDF -->
    <div id="pdf-report-container" class="hidden bg-white text-black w-full absolute top-0 left-0 z-50" style="padding: 10mm 4mm;">
        <div class="flex items-center mb-4 border-b-2 border-black pb-2">
            <div class="w-1/4 flex justify-start">
                <img src={app.logo || '/logo.png'} alt="Logo" class="h-24 w-auto object-contain grayscale" />
            </div>
            <div class="w-1/2 text-center">
                <h1 class="text-3xl font-bold uppercase tracking-wider text-black">{app.appName || 'Gym'}</h1>
                <h2 class="text-xl font-bold text-black mt-2">{getReportTitle()}</h2>
                <p class="text-sm text-black font-medium mt-1">Generado el: {generatedAtLabel()}</p>
            </div>
            <div class="w-1/4"></div>
        </div>

        <table class="w-full text-left border-collapse">
            <thead>
                <tr class="border-b-2 border-black">
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Cliente</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Plan</th>

                    {#if viewMode === 'income'}
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Fecha</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Vencimiento</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase text-right">Monto</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Método</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Usuario</th>
                    {/if}
                    {#if viewMode === 'expirations'}
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Vencimiento</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Estado</th>
                    {/if}
                </tr>
            </thead>
            <tbody>
                {#each allFilteredData as item, index (item.id)}
                    <tr class="border-b border-gray-300 {index % 2 === 0 ? 'bg-gray-100' : ''}">
                        <td class="py-2 px-2 text-sm font-bold text-black">{item.full_name}</td>
                        <td class="py-2 px-2 text-sm font-medium text-black">{item.plan_name || '-'}</td>
                        {#if viewMode === 'income'}
                            <td class="py-2 px-2 text-sm font-medium text-black">{formatDateNI(item.payment_date)}</td>
                            <td class="py-2 px-2 text-sm font-medium text-red-600">{formatDateNI(item.expiry_date)}</td>
                            <td class="py-2 px-2 text-sm font-black text-black text-right">C$ {item.amount.toFixed(2)}</td>
                            <td class="py-2 px-2 text-sm font-medium text-black">{item.payment_method}</td>
                            <td class="py-2 px-2 text-sm font-medium text-black">{userNameFor(item)}</td>
                        {:else}
                            <td class="py-2 px-2 text-sm font-medium text-red-600">{formatDateNI(item.expiry_date)}</td>
                            <td class="py-2 px-2 text-sm font-bold text-black">
                                {isBefore(parseISO(item.expiry_date), new Date()) ? 'Vencido' : 'Activo'}
                            </td>
                        {/if}
                    </tr>
                {/each}
            </tbody>
        </table>

        {#if viewMode === 'income'}
            <div class="mt-8 flex justify-end">
                <div class="text-right border-t-2 border-black pt-4 pb-4 pr-6 min-w-[220px]">
                    <p class="text-xs font-black text-black uppercase tracking-widest opacity-75">Total Ingresos</p>
                    <p class="text-4xl font-black text-black mt-2 leading-none">
                        C$ {totalIncome.toLocaleString('es-NI', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </p>
                </div>
            </div>
        {/if}

        {#if viewMode === 'expirations'}
            <div class="mt-8 flex justify-end">
                <div class="text-right border-t-2 border-black pt-4 pb-4 pr-6 min-w-[220px]">
                    <p class="text-xs font-black text-black uppercase tracking-widest opacity-75">Total Vencidos</p>
                    <p class="text-4xl font-black text-black mt-2 leading-none">{allFilteredData.length}</p>
                </div>
            </div>
        {/if}
        <div class="mt-12 text-center text-[10px] text-gray-400 uppercase tracking-tighter">*** Fin del Reporte ***</div>
        <div class="pb-10"></div>
    </div>

    <!-- Filtros + resumen en una sola fila (WXGA) -->
    <div class="bg-slate-800/50 p-3 rounded-2xl border border-slate-700 flex flex-wrap items-center gap-2 print:hidden shrink-0">
        <div class="flex flex-wrap items-center gap-2">
            {#if viewMode === 'income'}
                <div class="flex items-center gap-2 bg-emerald-500/10 px-3 py-1.5 rounded-lg border border-emerald-500/20 shrink-0">
                    <DollarSign class="text-emerald-400" size={16} />
                    <span class="text-[10px] text-emerald-200 font-bold uppercase tracking-wider">Total</span>
                    <span class="text-sm font-bold text-emerald-400 leading-none">C$ {totalIncome.toFixed(2)}</span>
                </div>
            {:else}
                <div class="flex items-center gap-2 bg-rose-500/10 px-3 py-1.5 rounded-lg border border-rose-500/20 shrink-0">
                    <UserX class="text-rose-400" size={16} />
                    <span class="text-[10px] text-rose-200 font-bold uppercase tracking-wider">Vencidos</span>
                    <span class="text-sm font-bold text-rose-400 leading-none">{allFilteredData.length}</span>
                </div>
            {/if}

            <!-- Modo del reporte -->
            <div class="flex bg-slate-800 p-0.5 rounded-lg border border-slate-700 shrink-0">
                <button
                    type="button"
                    onclick={() => (viewMode = 'income')}
                    class="px-2.5 py-1.5 rounded-md text-xs font-semibold whitespace-nowrap transition-all {viewMode === 'income'
                        ? 'bg-indigo-600 text-white shadow-sm'
                        : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}">Ingresos</button
                >
                <button
                    type="button"
                    onclick={() => (viewMode = 'expirations')}
                    class="px-2.5 py-1.5 rounded-md text-xs font-semibold whitespace-nowrap transition-all {viewMode === 'expirations'
                        ? 'bg-rose-600 text-white shadow-sm'
                        : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}">Vencimientos</button
                >
            </div>

            <!-- Periodo como popover -->
            <div class="relative shrink-0">
                <button
                    type="button"
                    bind:this={periodBtnEl}
                    onclick={togglePeriodPopover}
                    class="flex items-center gap-2 bg-slate-900 border border-slate-700 text-slate-200 text-xs font-medium rounded-lg px-2.5 py-2 hover:bg-slate-800 transition-colors"
                    title="Periodo del reporte"
                >
                    <Filter size={15} class="text-slate-400" />
                    <span class="whitespace-nowrap">{periodLabel}</span>
                    <ChevronDown size={14} class="text-slate-400 transition-transform {showFiltersPopover ? 'rotate-180' : ''}" />
                </button>

                {#if showFiltersPopover}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="fixed inset-0 z-40" onclick={() => (showFiltersPopover = false)}></div>
                    <div style="position: fixed; top: {popoverPos?.top ?? 0}px; left: {popoverPos?.left ?? 0}px;" class="z-50 w-60 bg-slate-800 border border-slate-700 rounded-xl shadow-xl shadow-black/50 p-1.5 animate-in fade-in zoom-in-95 duration-150 origin-top-left">
                        {#each periodOptions as option (option.value)}
                            <button
                                type="button"
                                onclick={() => selectPeriod(option.value)}
                                class="w-full flex items-center justify-between px-3 py-2 rounded-lg text-sm text-left transition-colors {reportType === option.value
                                    ? 'bg-indigo-600 text-white'
                                    : 'text-slate-300 hover:bg-slate-700 hover:text-slate-100'}"
                            >
                                <span>{option.label}</span>
                                {#if reportType === option.value}
                                    <span class="text-[10px] font-bold uppercase tracking-wider opacity-80">Activo</span>
                                {/if}
                            </button>
                        {/each}

                        {#if reportType === 'monthly'}
                            <div class="mt-1.5 pt-2 border-t border-slate-700 grid grid-cols-2 gap-1.5 px-1 pb-0.5">
                                <select
                                    value={selectedYear}
                                    onchange={(e) => (selectedYear = Number(e.currentTarget.value))}
                                    class="bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                                    title="Año"
                                    aria-label="Año"
                                >
                                    {#each years as y (y)}
                                        <option value={y}>{y}</option>
                                    {/each}
                                </select>
                                <select
                                    value={selectedMonth}
                                    onchange={(e) => (selectedMonth = Number(e.currentTarget.value))}
                                    class="bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                                    title="Mes"
                                    aria-label="Mes"
                                >
                                    {#each months as m, i (i)}
                                        <option value={i}>{m}</option>
                                    {/each}
                                </select>
                            </div>
                        {/if}

                        {#if reportType === 'daily'}
                            <div class="mt-1.5 pt-2 border-t border-slate-700 px-1 pb-0.5">
                                <label class="block">
                                    <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Día</span>
                                    <input
                                        type="date"
                                        value={selectedDate}
                                        onchange={(e) => (selectedDate = e.currentTarget.value)}
                                        class="w-full bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                                    />
                                </label>
                            </div>
                        {/if}

                        {#if reportType === 'range'}
                            <div class="mt-1.5 pt-2 border-t border-slate-700 px-1 pb-0.5 grid grid-cols-2 gap-1.5">
                                <label class="block">
                                    <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Desde</span>
                                    <input
                                        type="date"
                                        value={rangeStart}
                                        onchange={(e) => (rangeStart = e.currentTarget.value)}
                                        class="w-full bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                                    />
                                </label>
                                <label class="block">
                                    <span class="block text-[10px] uppercase tracking-wider text-slate-400 mb-1">Hasta</span>
                                    <input
                                        type="date"
                                        value={rangeEnd}
                                        onchange={(e) => (rangeEnd = e.currentTarget.value)}
                                        class="w-full bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-md p-1.5 outline-none focus:border-indigo-500"
                                    />
                                </label>
                            </div>
                        {/if}
                    </div>
                {/if}
            </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 lg:ml-auto">
            <div class="relative">
                <button
                    type="button"
                    onclick={() => (isMemberDropdownOpen = !isMemberDropdownOpen)}
                    class="flex items-center justify-between gap-2 bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-lg px-2.5 py-2 min-w-[140px]"
                >
                    <span class="truncate max-w-[112px]">
                        {selectedMember === 'all'
                            ? 'Todos los clientes'
                            : members.find((m) => m.id === selectedMember)?.full_name || 'Cliente'}
                    </span>
                    <ChevronDown size={14} class={isMemberDropdownOpen ? 'rotate-180' : ''} />
                </button>
                {#if isMemberDropdownOpen}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="fixed inset-0 z-40" onclick={() => (isMemberDropdownOpen = false)}></div>
                    <div class="absolute z-50 mt-1 w-full min-w-[220px] bg-slate-800 border border-slate-700 rounded-lg shadow-xl max-h-[260px] flex flex-col">
                        <div class="p-2 border-b border-slate-700 bg-slate-800 rounded-t-lg">
                            <!-- svelte-ignore a11y_autofocus -->
                            <input
                                type="text"
                                placeholder="Buscar..."
                                bind:value={memberSearchTerm}
                                class="w-full bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md px-3 py-2 outline-none"
                                autofocus
                                onclick={(e) => e.stopPropagation()}
                            />
                        </div>
                        <div class="overflow-y-auto flex-1 p-1">
                            <!-- svelte-ignore a11y_click_events_have_key_events -->
                            <!-- svelte-ignore a11y_no_static_element_interactions -->
                            <div
                                onclick={() => {
                                    selectedMember = 'all';
                                    isMemberDropdownOpen = false;
                                    memberSearchTerm = '';
                                }}
                                class="px-3 py-2 text-sm rounded-md cursor-pointer {selectedMember === 'all'
                                    ? 'bg-indigo-600 text-white'
                                    : 'text-slate-300 hover:bg-slate-700'}"
                            >
                                <span>Todos los clientes</span>
                            </div>
                            {#each filteredMembers as m (m.id)}
                                <!-- svelte-ignore a11y_click_events_have_key_events -->
                                <!-- svelte-ignore a11y_no_static_element_interactions -->
                                <div
                                    onclick={() => {
                                        selectedMember = m.id;
                                        isMemberDropdownOpen = false;
                                        memberSearchTerm = '';
                                    }}
                                    class="px-3 py-2 text-sm rounded-md cursor-pointer {selectedMember === m.id
                                        ? 'bg-indigo-600 text-white'
                                        : 'text-slate-300 hover:bg-slate-700'}"
                                >
                                    {m.full_name}
                                </div>
                            {/each}
                            {#if filteredMembers.length === 0}
                                <div class="px-3 py-4 text-center text-sm text-slate-500">No se encontraron clientes</div>
                            {/if}
                        </div>
                    </div>
                {/if}
            </div>
            <div class="relative">
                <button
                    type="button"
                    onclick={() => (isUserDropdownOpen = !isUserDropdownOpen)}
                    class="flex items-center justify-between gap-2 bg-slate-900 border border-slate-700 text-slate-200 text-xs rounded-lg px-2.5 py-2 min-w-[140px]"
                >
                    <span class="truncate max-w-[112px]">
                        {selectedUser === 'all' ? 'Todos los usuarios' : users.find((u) => u.id === selectedUser)?.full_name || 'Usuario'}
                    </span>
                    <ChevronDown size={14} class={isUserDropdownOpen ? 'rotate-180' : ''} />
                </button>
                {#if isUserDropdownOpen}
                    <!-- svelte-ignore a11y_click_events_have_key_events -->
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <div class="fixed inset-0 z-40" onclick={() => (isUserDropdownOpen = false)}></div>
                    <div class="absolute z-50 mt-1 w-full min-w-[220px] bg-slate-800 border border-slate-700 rounded-lg shadow-xl max-h-[260px] flex flex-col">
                        <div class="overflow-y-auto flex-1 p-1">
                            <!-- svelte-ignore a11y_click_events_have_key_events -->
                            <!-- svelte-ignore a11y_no_static_element_interactions -->
                            <div
                                onclick={() => {
                                    selectedUser = 'all';
                                    isUserDropdownOpen = false;
                                }}
                                class="px-3 py-2 text-sm rounded-md cursor-pointer {selectedUser === 'all'
                                    ? 'bg-indigo-600 text-white'
                                    : 'text-slate-300 hover:bg-slate-700'}"
                            >
                                Todos los usuarios
                            </div>
                            {#each users as u (u.id)}
                                <!-- svelte-ignore a11y_click_events_have_key_events -->
                                <!-- svelte-ignore a11y_no_static_element_interactions -->
                                <div
                                    onclick={() => {
                                        selectedUser = u.id;
                                        isUserDropdownOpen = false;
                                    }}
                                    class="px-3 py-2 text-sm rounded-md cursor-pointer {selectedUser === u.id
                                        ? 'bg-indigo-600 text-white'
                                        : 'text-slate-300 hover:bg-slate-700'}"
                                >
                                    {u.full_name}
                                </div>
                            {/each}
                        </div>
                    </div>
                {/if}
            </div>

            <PdfPrintActions onExportPdf={handleExportPDF} targetId="pdf-report-container" class="shrink-0" />
        </div>
    </div>

    <!-- Tabla de datos -->
    <div class="print:hidden flex-1 min-h-0 flex flex-col">
        <div class="bg-slate-900 glossy-card rounded-xl shadow-lg border border-slate-800 flex flex-col flex-1 min-h-0">
            <div class="p-6 border-b border-slate-800 flex flex-col flex-1 min-h-0">
                <div class="flex-1 min-h-0 overflow-auto">
                    <table class="min-w-full divide-y divide-slate-800">
                        <thead class="bg-slate-900 sticky top-0 z-10">
                            <tr>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Cliente</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Plan</th>
                                {#if viewMode === 'income'}
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha Pago</th>
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Vencimiento</th>
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Monto</th>
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Método</th>
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Usuario</th>
                                {:else}
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha Vencimiento</th>
                                    <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Estado</th>
                                {/if}
                            </tr>
                        </thead>
                        <tbody class="bg-slate-800 divide-y divide-slate-700">
                            {#if loading}
                                <tr>
                                    <td colspan={viewMode === 'income' ? 7 : 4} class="px-6 py-12 text-center text-slate-400">
                                        <div class="flex flex-col items-center justify-center gap-3">
                                            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-500"></div>
                                            <p>Cargando datos...</p>
                                        </div>
                                    </td>
                                </tr>
                            {:else if allFilteredData.length === 0}
                                <tr>
                                    <td colspan={viewMode === 'income' ? 7 : 4} class="px-6 py-20 text-center text-slate-500">
                                        <AlertCircle size={48} class="text-slate-600 mx-auto mb-2 opacity-50" />
                                        <p class="text-lg font-medium text-slate-300">No se encontraron registros</p>
                                        <p class="text-sm text-slate-500">Intenta cambiar los filtros</p>
                                    </td>
                                </tr>
                            {:else}
                                {#each filteredData as item (item.id)}
                                    <tr>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200">{item.full_name}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-300">{item.plan_name || '-'}</td>
                                        {#if viewMode === 'income'}
                                            <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{formatDateNI(item.payment_date)}</td>
                                            <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-red-500">{formatDateNI(item.expiry_date)}</td>
                                            <td class="px-4 py-3 whitespace-nowrap text-sm font-bold text-emerald-400">C$ {item.amount.toFixed(2)}</td>
                                            <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{item.payment_method}</td>
                                            <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{userNameFor(item)}</td>
                                        {:else}
                                            <td class="px-4 py-3 whitespace-nowrap text-sm font-bold text-red-500">{formatDateNI(item.expiry_date)}</td>
                                            <td class="px-4 py-3 whitespace-nowrap">
                                                {#if item.expiry_date && isBefore(parseISO(item.expiry_date), new Date())}
                                                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border bg-rose-500/10 text-rose-400 border-rose-500/20">
                                                        Vencido
                                                    </span>
                                                {:else}
                                                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border bg-amber-500/10 text-amber-400 border-amber-500/20">
                                                        Por vencer
                                                    </span>
                                                {/if}
                                            </td>
                                        {/if}
                                    </tr>
                                {/each}
                            {/if}
                        </tbody>
                    </table>
                </div>
                {#if paginatedData.totalPages > 1}
                    <div class="shrink-0 sticky bottom-0 z-10 bg-slate-900/95 backdrop-blur-sm">
                        <Pagination
                            currentPage={currentPage}
                            totalPages={paginatedData.totalPages}
                            totalItems={paginatedData.totalItems}
                            pageSize={pageSize}
                            onPageChange={(page) => (currentPage = page)}
                            onPageSizeChange={handlePageSizeChange}
                        />
                    </div>
                {/if}
            </div>
        </div>
    </div>
</div>
