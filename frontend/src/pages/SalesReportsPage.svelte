<script lang="ts">
    import { format, parseISO, isWithinInterval, subDays, isValid, startOfDay, endOfDay } from 'date-fns';
    import { es } from 'date-fns/locale';
    import {
        Filter,
        Download,
        AlertCircle,
        ChevronDown,
        X,
        ShoppingCart,
        DollarSign,
        Package,
        AlertTriangle,
        Calendar as CalendarIcon,
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { SaleService, ProductService, UserService, MemberService } from '../../bindings/gympro';
    import type { SaleDetails, Product, User, MemberListItem } from '../lib/types';
    import { app } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import { exportTablePdf, money } from '../lib/pdf-table';
    import DatePicker from '../components/ui/DatePicker.svelte';
    import PrintReport from '../components/PrintReport.svelte';

    // Fila de venta ya mapeada a la forma que usa esta vista.
    type ReportSale = {
        id: string;
        total: number;
        payment_method: string;
        created_at: string;
        user_id: string | null;
        member_id: string | null;
        member_name: string;
        status: string | null;
        due_date: string | null;
        items: (NonNullable<SaleDetails['items']>[number] & { sale_date: string; user_id: string | null })[];
    };

    let salesDetails = $state<SaleDetails[]>([]);
    let currentPage = $state(1);
    let savedPageSize = localStorage.getItem('sales_reports_page_size');
    let pageSize = $state(savedPageSize ? parseInt(savedPageSize) : 25);
    let users = $state<User[]>([]);
    let products = $state<Product[]>([]);
    let members = $state<MemberListItem[]>([]);
    let loading = $state(true);

    // Filtros
    const currentYear = new Date().getFullYear();
    const currentMonth = new Date().getMonth();

    let selectedYear = $state(currentYear);
    let selectedMonth = $state(currentMonth); // 0-11
    let reportType = $state<'daily' | 'weekly' | 'biweekly' | 'monthly'>('daily');
    let viewMode = $state<'sales' | 'inventory'>('sales');
    let selectedDate = $state(format(new Date(), 'yyyy-MM-dd'));
    let selectedUser = $state<string>('all');
    let statusFilter = $state<'all' | 'completed' | 'pending_payment'>('all');
    let isUserDropdownOpen = $state(false);
    let showFiltersPopover = $state(false);

    // Datos derivados
    const sales = $derived<ReportSale[]>(
        salesDetails.map((sd) => ({
            id: sd.sale.id,
            total: sd.sale.total_amount,
            payment_method: sd.sale.payment_method || 'Efectivo',
            created_at: sd.sale.date || '',
            user_id: sd.sale.user_id,
            member_id: sd.sale.member_id,
            member_name: '',
            status: sd.sale.status,
            due_date: sd.sale.due_date,
            items: (sd.items ?? []).map((item) => ({
                ...item,
                sale_date: sd.sale.date || '',
                user_id: sd.sale.user_id,
            })),
        })),
    );

    const years = $derived.by(() => {
        const yearsSet = new Set<number>();
        yearsSet.add(currentYear);
        sales.forEach((s) => {
            try {
                const date = parseISO(s.created_at);
                if (isValid(date)) {
                    yearsSet.add(date.getFullYear());
                }
            } catch (e) {
                // ignore
            }
        });
        return Array.from(yearsSet).sort((a, b) => b - a);
    });

    const months = [
        'Enero',
        'Febrero',
        'Marzo',
        'Abril',
        'Mayo',
        'Junio',
        'Julio',
        'Agosto',
        'Septiembre',
        'Octubre',
        'Noviembre',
        'Diciembre',
    ];

    // Cache para almacenar datos de ventas y evitar recargas innecesarias
    let salesCache: Record<string, SaleDetails[]> = {};

    $effect(() => {
        const trigger = app.refreshTrigger;
        void trigger;
        const page = currentPage;
        const size = pageSize;
        salesCache = {};
        fetchData(page);
        void size;
    });

    async function fetchData(page = 1) {
        try {
            // Crear una clave única para el caché basada en los parámetros de búsqueda
            const cacheKey = `${page}_${pageSize}`;

            // Verificar si los datos ya están en caché y evitar recarga
            if (salesCache[cacheKey]) {
                console.log('[SalesReportsPage] Using cached data for:', { page, pageSize });
                salesDetails = salesCache[cacheKey];
                return;
            }

            loading = true;
            const [salesDetailsData, usersData, productsData, membersData] = await Promise.all([
                SaleService.GetSales(null, null),
                UserService.GetUsers(),
                ProductService.GetProducts(),
                MemberService.GetMembers(),
            ]);

            const details = salesDetailsData ?? [];
            // Almacenar en caché los datos recibidos
            salesCache[cacheKey] = details;
            users = usersData ?? [];
            products = productsData ?? [];
            members = membersData ?? [];
            salesDetails = details;
        } catch (error) {
            console.error('Error fetching data:', error);
            toast.error('Error al cargar datos de ventas');
        } finally {
            loading = false;
        }
    }

    function handlePageChange(page: number) {
        // Verificar si la página ya tiene datos en caché antes de cambiar
        const cacheKey = `${page}_${pageSize}`;
        if (salesCache[cacheKey]) {
            currentPage = page;
        } else {
            currentPage = page;
            fetchData(page);
        }
    }

    function handlePageSizeChange(newSize: number) {
        // Limpiar caché al cambiar el tamaño de página para evitar inconsistencias
        salesCache = {};
        pageSize = newSize;
        localStorage.setItem('sales_reports_page_size', newSize.toString());
        currentPage = 1;
    }

    const filteredData = $derived.by<(ReportSale | Product)[]>(() => {
        if (viewMode === 'sales') {
            return sales
                .filter((sale) => {
                    // User filter
                    if (selectedUser !== 'all' && sale.user_id !== selectedUser) {
                        return false;
                    }

                    // Status filter
                    if (statusFilter !== 'all' && sale.status !== statusFilter) {
                        return false;
                    }

                    let date;
                    try {
                        date = parseISO(sale.created_at);
                        if (!isValid(date)) return false;
                    } catch (e) {
                        return false;
                    }

                    if (reportType === 'daily') {
                        if (!selectedDate) return true;
                        return format(date, 'yyyy-MM-dd') === selectedDate;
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
                    }
                    return true;
                })
                .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
        } else {
            // Inventory View - Filter logic could be extended here if needed
            return [...products].sort((a, b) => {
                // Sort by stock status (low stock first) then by name
                const aLow = a.stock <= (a.min_stock ?? 0);
                const bLow = b.stock <= (b.min_stock ?? 0);
                if (aLow && !bLow) return -1;
                if (!aLow && bLow) return 1;
                return a.name.localeCompare(b.name);
            });
        }
    });

    const filteredSales = $derived(filteredData as ReportSale[]);
    const filteredProducts = $derived(filteredData as Product[]);
    const totalIncome = $derived(
        viewMode === 'sales' ? filteredSales.reduce((sum, item) => sum + item.total, 0) : 0,
    );
    const lowStockCount = $derived(
        viewMode === 'inventory'
            ? filteredProducts.filter((p) => p.stock <= (p.min_stock ?? 0)).length
            : 0,
    );

    function getReportTitle() {
        if (viewMode === 'inventory') {
            return 'Reporte de Inventario';
        }

        const base = 'Reporte de Ventas (POS)';

        if (reportType === 'daily') {
            if (!selectedDate) return `${base} - Fecha no seleccionada`;
            const date = parseISO(selectedDate);
            if (!isValid(date)) return `${base} - Fecha inválida`;
            return `${base} - ${format(date, "d 'de' MMMM, yyyy", { locale: es })}`;
        } else if (reportType === 'weekly') {
            const date = new Date();
            return `${base} - Semana del ${format(subDays(date, 6), 'd MMM', { locale: es })} al ${format(date, 'd MMM, yyyy', { locale: es })}`;
        } else if (reportType === 'biweekly') {
            const date = new Date();
            return `${base} - Quincena del ${format(subDays(date, 14), 'd MMM', { locale: es })} al ${format(date, 'd MMM, yyyy', { locale: es })}`;
        } else {
            return `${base} - ${months[selectedMonth]} ${selectedYear}`;
        }
    }

    async function handleExportPDF() {
        const sales = viewMode === 'sales';
        const columns = sales
            ? [
                  { header: 'ID/Cliente', width: 34 },
                  { header: 'Fecha', width: 26 },
                  { header: 'Estado', width: 18 },
                  { header: 'Total', width: 22, align: 'right' as const },
              ]
            : [
                  { header: 'Producto', width: 36 },
                  { header: 'Categoría', width: 22 },
                  { header: 'Stock', width: 12, align: 'center' as const },
                  { header: 'Mínimo', width: 14, align: 'center' as const },
                  { header: 'Precio', width: 16, align: 'right' as const },
              ];

        const rows = sales
            ? filteredSales.map((item) => [
                  item.member_name || `#${item.id.substring(0, 8)}`,
                  format(parseISO(item.created_at), 'dd/MM/yyyy HH:mm'),
                  item.status === 'pending_payment' ? 'Pte. Pago' : 'Pagado',
                  money(item.total),
              ])
            : filteredProducts.map((item) => [
                  item.name,
                  item.category || '-',
                  String(item.stock),
                  String(item.min_stock),
                  money(item.price),
              ]);

        const typeLabel = sales ? 'Ventas' : 'Inventario';
        const fileName = `Reporte_${typeLabel}_GymPro_${format(new Date(), 'yyyy-MM-dd_HHmm')}.pdf`;

        try {
            const path = await exportTablePdf(
                {
                    gymName: app.appName || 'Malpaisillo Gym',
                    title: getReportTitle(),
                    generatedAt: format(new Date(), "d 'de' MMMM, yyyy HH:mm", { locale: es }),
                    logo: app.logo,
                    columns,
                    rows,
                    totalsLabel: sales ? 'Total Ventas' : undefined,
                    totalsValue: sales ? money(totalIncome) : undefined,
                },
                fileName,
            );

            toast.success('Reporte exportado correctamente', { description: path });
        } catch (error) {
            console.error('Error generating PDF:', error);
            toast.error('Error al exportar PDF: ' + errMessage(error));
        }
    }
</script>

<div class="space-y-6 relative">
    <!-- Contenedor de impresión / PDF (oculto en pantalla) -->
    <div
        id="pdf-report-container"
        class="hidden bg-white text-black w-full absolute top-0 left-0 z-50"
        style="padding: 10mm 4mm"
    >
        <div class="flex items-center mb-4 border-b-2 border-black pb-2">
            <div class="w-1/4 flex justify-start">
                <img src={app.logo || '/logo.png'} alt="Logo" class="h-24 w-auto object-contain grayscale" />
            </div>
            <div class="w-1/2 text-center">
                <h1 class="text-3xl font-bold uppercase tracking-wider text-black">{app.appName || 'Malpaisillo Gym'}</h1>
                <h2 class="text-xl font-bold text-black mt-2">{getReportTitle()}</h2>
                <p class="text-sm text-black font-medium mt-1">
                    Generado el: {format(new Date(), "d 'de' MMMM, yyyy HH:mm", { locale: es })}
                </p>
            </div>
            <div class="w-1/4"></div>
        </div>

        <table class="w-full text-left border-collapse">
            <thead>
                <tr class="border-b-2 border-black">
                    {#if viewMode === 'sales'}
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">ID/Cliente</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Fecha</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Estado</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase text-right">Total</th>
                    {:else}
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Producto</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase">Categoría</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase text-center">Stock</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase text-center">Mínimo</th>
                        <th class="py-2 px-2 text-sm font-black text-black uppercase text-right">Precio</th>
                    {/if}
                </tr>
            </thead>
            <tbody>
                {#if viewMode === 'sales'}
                    {#each filteredSales as item, index (item.id)}
                        <tr class="border-b border-gray-300 {index % 2 === 0 ? 'bg-gray-100' : ''}">
                            <td class="py-2 px-2 text-sm font-bold text-black">
                                {item.member_name ? item.member_name : `#${item.id.substring(0, 8)}`}
                            </td>
                            <td class="py-2 px-2 text-sm font-medium text-black">
                                {format(parseISO(item.created_at), 'dd/MM/yyyy HH:mm')}
                            </td>
                            <td class="py-2 px-2 text-sm font-medium text-black">
                                {item.status === 'pending_payment' ? 'Pte. Pago' : 'Pagado'}
                            </td>
                            <td class="py-2 px-2 text-sm font-black text-black text-right">C$ {item.total.toFixed(2)}</td>
                        </tr>
                    {/each}
                {:else}
                    {#each filteredProducts as item, index (item.id)}
                        <tr class="border-b border-gray-300 {index % 2 === 0 ? 'bg-gray-100' : ''}">
                            <td class="py-2 px-2 text-sm font-bold text-black">{item.name}</td>
                            <td class="py-2 px-2 text-sm font-medium text-black">{item.category || '-'}</td>
                            <td class="py-2 px-2 text-sm font-bold text-center {item.stock <= (item.min_stock ?? 0)
                                    ? 'text-red-600'
                                    : 'text-black'}">{item.stock}</td>
                            <td class="py-2 px-2 text-sm font-medium text-black text-center">{item.min_stock}</td>
                            <td class="py-2 px-2 text-sm font-medium text-black text-right">C$ {item.price.toFixed(2)}</td>
                        </tr>
                    {/each}
                {/if}
            </tbody>
        </table>

        {#if viewMode === 'sales'}
            <div class="mt-12 mb-4 flex justify-end" style="clear: both; page-break-inside: avoid">
                <div class="text-right border-t-4 border-black pt-4 pr-4 pb-2" style="min-width: 250px">
                    <p class="text-sm font-black text-black uppercase tracking-wider">Total Ventas</p>
                    <p class="text-3xl font-black text-black mt-1" style="line-height: 1.2">C$ {totalIncome.toFixed(2)}</p>
                </div>
            </div>
        {/if}
    </div>

    <header class="print:hidden">
        <div class="flex items-center justify-between gap-4">
            <div class="flex items-center gap-3 min-w-0">
                <ShoppingCart class="text-indigo-500 flex-shrink-0" size={32} />
                <div class="min-w-0">
                    <h1 class="font-bold text-slate-100 text-3xl">Reportes de Ventas</h1>
                    <p class="text-slate-400 text-xs mt-0.5 truncate">Historial de ventas e inventario</p>
                </div>
            </div>
            <div class="flex items-center gap-2 flex-wrap">
                {#if viewMode === 'sales'}
                    <div class="flex items-center gap-2 bg-emerald-500/10 px-4 py-2 rounded-lg border border-emerald-500/20">
                        <DollarSign class="text-emerald-400" size={18} />
                        <span class="text-sm text-emerald-200 font-medium">Total:</span>
                        <span class="text-lg font-bold text-emerald-400">C$ {totalIncome.toFixed(2)}</span>
                    </div>
                {/if}
                {#if viewMode === 'inventory'}
                    <div class="flex items-center gap-2 bg-amber-500/10 px-4 py-2 rounded-lg border border-amber-500/20">
                        <AlertTriangle class="text-amber-400" size={18} />
                        <span class="text-sm text-amber-200 font-medium">Inventario Bajo:</span>
                        <span class="text-lg font-bold text-amber-400">{lowStockCount}</span>
                    </div>
                {/if}
                <button
                    onclick={handleExportPDF}
                    class="group flex items-center gap-2 px-4 py-2 bg-slate-700 hover:bg-slate-600 text-slate-200 rounded-lg border border-slate-600 hover:border-slate-500 transition-all shadow-sm hover:shadow-md"
                >
                    <Download size={18} class="text-red-400 group-hover:text-red-300" />
                    <span class="font-medium text-sm">PDF</span>
                </button>
                <PrintReport targetId="pdf-report-container" />
                <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700">
                    <button
                        onclick={() => (viewMode = 'sales')}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {viewMode === 'sales'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}">Ventas</button>
                    <button
                        onclick={() => (viewMode = 'inventory')}
                        class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {viewMode === 'inventory'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}">Inventario</button>
                </div>
            </div>
        </div>
    </header>

    <!-- Filters -->
    {#if viewMode === 'sales'}
        <div class="bg-slate-800/50 p-4 rounded-xl border border-slate-700 flex flex-row flex-wrap gap-4 items-center justify-between print:hidden">
            <div class="flex flex-wrap items-center gap-4">
                <div class="flex items-center gap-2 text-slate-300">
                    <Filter size={18} />
                    <span class="font-medium text-sm">Periodo:</span>
                </div>
                <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700">
                    <button
                        onclick={() => {
                            reportType = 'daily';
                            selectedDate = format(new Date(), 'yyyy-MM-dd');
                            showFiltersPopover = true;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {reportType ===
                        'daily'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Diario</button>
                    <button
                        onclick={() => {
                            reportType = 'weekly';
                            showFiltersPopover = false;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {reportType ===
                        'weekly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Semanal</button>
                    <button
                        onclick={() => {
                            reportType = 'biweekly';
                            showFiltersPopover = false;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {reportType ===
                        'biweekly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Quincenal</button>
                    <button
                        onclick={() => {
                            reportType = 'monthly';
                            showFiltersPopover = true;
                        }}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {reportType ===
                        'monthly'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Mensual</button>
                </div>
                {#if showFiltersPopover}
                    <div class="bg-slate-800 border border-slate-700 p-3 rounded-xl flex items-center gap-3 shadow-xl z-50">
                        {#if reportType === 'monthly'}
                            <select
                                value={selectedYear}
                                onchange={(e) => (selectedYear = Number(e.currentTarget.value))}
                                class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-lg p-1.5 outline-none">
                                {#each years as y (y)}
                                    <option value={y}>{y}</option>
                                {/each}
                            </select>
                            <select
                                value={selectedMonth}
                                onchange={(e) => (selectedMonth = Number(e.currentTarget.value))}
                                class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-lg p-1.5 outline-none">
                                {#each months as m, i (i)}
                                    <option value={i}>{m}</option>
                                {/each}
                            </select>
                        {/if}
                        {#if reportType === 'daily'}
                            <div class="w-64">
                                <DatePicker value={selectedDate} onChange={(v) => (selectedDate = v)} />
                            </div>
                        {/if}
                        <button
                            onclick={() => (showFiltersPopover = false)}
                            class="p-1.5 hover:bg-slate-700 rounded-full text-slate-400"><X size={14} /></button>
                    </div>
                {/if}
            </div>
            <div class="flex flex-wrap items-center gap-4">
                <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700">
                    <button
                        onclick={() => (statusFilter = 'all')}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {statusFilter ===
                        'all'
                            ? 'bg-indigo-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Todo</button>
                    <button
                        onclick={() => (statusFilter = 'completed')}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all {statusFilter ===
                        'completed'
                            ? 'bg-emerald-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">Pagado</button>
                    <button
                        onclick={() => (statusFilter = 'pending_payment')}
                        class="px-3 py-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-all flex items-center gap-1 {statusFilter ===
                        'pending_payment'
                            ? 'bg-amber-600 text-white shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'}">
                        <CalendarIcon size={14} />
                        Crédito</button>
                </div>
                <div class="relative">
                    <button
                        onclick={() => (isUserDropdownOpen = !isUserDropdownOpen)}
                        class="flex items-center justify-between gap-2 bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-lg p-2.5 min-w-[160px]">
                        <span class="truncate max-w-[140px]">
                            {selectedUser === 'all'
                                ? 'Todos los usuarios'
                                : users.find((u) => u.id === selectedUser)?.full_name || 'Usuario'}
                        </span>
                        <ChevronDown size={16} class={isUserDropdownOpen ? 'rotate-180' : ''} />
                    </button>
                    {#if isUserDropdownOpen}
                        <!-- svelte-ignore a11y_click_events_have_key_events -->
                                        <!-- svelte-ignore a11y_no_static_element_interactions -->
                        <div class="fixed inset-0 z-40" onclick={() => (isUserDropdownOpen = false)}></div>
                        <div
                            class="absolute z-50 mt-1 w-full min-w-[220px] bg-slate-800 border border-slate-700 rounded-lg shadow-xl max-h-[260px] flex flex-col"
                        >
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
                                        : 'text-slate-300 hover:bg-slate-700'}">Todos los usuarios</div>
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
                                            : 'text-slate-300 hover:bg-slate-700'}">{u.full_name}</div>
                                {/each}
                            </div>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    {:else}
        <div class="flex items-center gap-2 text-slate-300 print:hidden">
            <Package size={18} />
            <span class="font-medium text-sm">Estado del Inventario</span>
        </div>
    {/if}

    <!-- Data Table -->
    <div class="print:hidden">
        <div class="bg-slate-900 glossy-card rounded-xl shadow-lg border border-slate-800">
            <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-slate-800">
                    <thead class="bg-slate-900/50">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Producto</th>
                            {#if viewMode === 'sales'}
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Cant.</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Precio</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Subtotal</th>
                            {:else}
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Categoría</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Stock</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Mínimo</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Precio</th>
                            {/if}
                        </tr>
                    </thead>
                    <tbody class="bg-slate-800 divide-y divide-slate-700">
                        {#if loading}
                            <tr>
                                <td colspan="5" class="px-6 py-12 text-center text-slate-400">
                                    <div class="flex flex-col items-center justify-center gap-3">
                                        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-500"></div>
                                        <p>Cargando datos...</p>
                                    </div>
                                </td>
                            </tr>
                        {:else if filteredData.length === 0}
                            <tr>
                                <td colspan="5" class="px-6 py-20 text-center text-slate-500">
                                    <AlertCircle size={48} class="text-slate-600 mx-auto mb-2 opacity-50" />
                                    <p class="text-lg font-medium text-slate-300">No se encontraron registros</p>
                                    <p class="text-sm text-slate-500">Intenta cambiar los filtros</p>
                                </td>
                            </tr>
                        {:else if viewMode === 'sales'}
                            {#each filteredSales as item (item.id)}
                                <tr>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200">
                                        <div class="flex flex-col">
                                            <span>{item.member_name || 'Venta General'}</span>
                                            <span class="text-[10px] text-slate-500 font-mono">#{item.id.substring(0, 8)}</span>
                                        </div>
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">
                                        {format(parseISO(item.created_at), "d 'de' MMMM, yyyy", { locale: es })}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm">
                                        <span class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-bold uppercase border {item.status ===
                                                'pending_payment'
                                            ? 'bg-amber-500/10 text-amber-400 border-amber-500/20'
                                            : 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'}">
                                            {item.status === 'pending_payment' ? 'Pendiente' : 'Pagado'}</span>
                                        {#if item.due_date && item.status === 'pending_payment'}
                                            <div class="text-[9px] text-slate-500 mt-0.5">
                                                Vence: {format(parseISO(item.due_date), 'dd/MM/yyyy')}
                                            </div>
                                        {/if}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">
                                        {item.payment_method === 'credit' ? 'Crédito' : 'Contado'}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm font-bold text-emerald-400">
                                        C$ {item.total.toFixed(2)}
                                    </td>
                                </tr>
                            {/each}
                        {:else}
                            {#each filteredProducts as item (item.id)}
                                <tr>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200">{item.name}</td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{item.category || '-'}</td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm">
                                        <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium {item.stock <=
                                                (item.min_stock ?? 0)
                                            ? 'bg-red-500/10 text-red-400 border border-red-500/20'
                                            : 'text-slate-300'}">{item.stock}</span>
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">{item.min_stock}</td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm font-bold text-emerald-400">
                                        C$ {item.price.toFixed(2)}
                                    </td>
                                </tr>
                            {/each}
                        {/if}
                    </tbody>
                </table>
            </div>
        </div>
    </div>
</div>
