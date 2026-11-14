<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import {
        addDays,
        addMonths,
        differenceInDays,
        endOfDay,
        endOfMonth,
        format,
        isSameDay,
        isWithinInterval,
        parseISO,
        startOfDay,
        startOfMonth,
        subDays,
    } from 'date-fns';
    import { es } from 'date-fns/locale';
    import {
        CreditCard,
        Search,
        User,
        DollarSign,
        X,
        Edit,
        Trash2,
        Banknote,
        Printer,
        ChevronDown,
        AlertTriangle,
        Settings,
        Fingerprint,
        MessageSquare,
    } from 'lucide-svelte';
    import html2canvas from 'html2canvas';
    import { toast } from 'svelte-sonner';
    import {
        AttendanceService,
        CoreService,
        MemberService,
        PaymentService,
        PrinterService,
        SettingsService,
        WhatsappService,
    } from '../../bindings/gympro';
    import type {
        PaymentWithMember,
        PaginatedPayments,
        PricingPlan,
        MemberListItem,
    } from '../lib/types';
    import { app } from '../lib/app-store.svelte';
    import { connectivity } from '../lib/connectivity.svelte';
    import { onEvent } from '../lib/events';
    import { errMessage } from '../lib/errors';
    import { playSound } from '../lib/audio';
    import { printHtml } from '../lib/print';
    import { exportTablePdf, money } from '../lib/pdf-table';
    import DatePicker from '../components/ui/DatePicker.svelte';

    // Diagnóstico de release: va a app.log (%LOCALAPPDATA%\com.keimer.gympro\app.log).
    const dbg = (m: string) => {
        console.log('[RECEIPT]', m);
        CoreService.DebugLog(m).catch(() => {});
    };
    import Pagination from '../components/ui/Pagination.svelte';
    import PdfPrintActions from '../components/ui/PdfPrintActions.svelte';
    import Receipt from '../components/Receipt.svelte';

    interface Member {
        id: string;
        full_name: string;
        phone?: string | null;
    }

    interface WaOutboundEvent {
        status: string;
        type?: string;
        number?: string;
        message?: string;
    }

    const WA_SEND_TIMEOUT_MS = 130000; // 130s (motor: 2 intentos de 45s + margen)

    // Una etiqueta de estilo literal dentro del código del componente la interpreta
    // el preprocessor como su propio bloque de estilos, así que se arma por partes.
    const styleOpen = '<sty' + 'le>';
    // La hoja de Ctrl+P de la página se marca con data-app-print: lib/print.ts la
    // excluye al copiar los estilos del documento dentro del iframe, porque sus
    // reglas de ocultamiento están escritas contra el documento vivo.
    const appPrintStyleOpen = '<sty' + 'le data-app-print>';
    const styleClose = '</sty' + 'le>';

    type PeriodMode = 'all' | 'daily' | 'weekly' | 'biweekly' | 'monthly' | 'custom';

    // --- Estado de la página ---
    let paginatedData = $state<PaginatedPayments | null>(null);
    let currentPage = $state(1);
    const savedPageSize = localStorage.getItem('payments_page_size');
    let pageSize = $state(savedPageSize ? parseInt(savedPageSize) : 25);
    let members = $state<Member[]>([]);
    let plans = $state<PricingPlan[]>([]);
    let isModalOpen = $state(false);
    let searchTerm = $state('');
    let isRenewal = $state(false);
    let renewalMemberName = $state('');
    let editingPaymentId = $state<string | null>(null);
    let printPayment = $state<PaymentWithMember | null>(null);
    let filterPeriod = $state<PeriodMode>('all');
    let selectedPlanFilter = $state<string>(localStorage.getItem('payments_selected_plan_filter') || '');
    let dateRange = $state({
        start: format(startOfMonth(new Date()), 'yyyy-MM-dd'),
        end: format(endOfMonth(new Date()), 'yyyy-MM-dd'),
    });
    let selectedMonthYear = $state({
        month: new Date().getMonth(),
        year: new Date().getFullYear(),
    });
    let showFiltersPopover = $state(false);
    let isSubmitting = $state(false);
    let remindersRunning = false;
    let isWhatsappConfigOpen = $state(false);
    let isSilentPrinting = $state(false);
    let deleteConfirm = $state<{ isOpen: boolean; paymentId: string | null }>({
        isOpen: false,
        paymentId: null,
    });
    let isSearchFocused = $state(false);
    let isProcessingFingerprint = $state(false);

    // Derived data - must be defined before $effects
    const payments = $derived(paginatedData?.payments || []);

    // Hidden receipt container for WhatsApp image generation
    let hiddenReceiptEl = $state<HTMLDivElement | undefined>();
    let hiddenReceiptData = $state<{ logo: string | null; settings: any; data: any } | null>(null);

    // States for custom member dropdown
    let isMemberDropdownOpen = $state(false);
    let memberSearchTerm = $state('');
    let activePlanWarning = $state<string | null>(null);
    let memberDropdownEl = $state<HTMLDivElement | undefined>();

    let newPayment = $state<{
        memberId: string;
        planId: string;
        amount: string;
        discount: string;
        quantity: number | string;
        date: string;
        method: string;
        durationDays: number;
        weight: string;
    }>({
        memberId: '',
        planId: '',
        amount: '',
        discount: '0',
        quantity: 1,
        date: format(new Date(), 'yyyy-MM-dd'),
        method: 'Efectivo',
        durationDays: 0,
        weight: '',
    });
    const isSelectedPlanMonthly = $derived(plans.find((plan) => plan.id === newPayment.planId)?.name.toLowerCase().includes('mensual') ?? false);

    const resetNewPayment = () => {
        newPayment = {
            memberId: '',
            planId: '',
            amount: '',
            discount: '0',
            quantity: 1,
            date: format(new Date(), 'yyyy-MM-dd'),
            method: 'Efectivo',
            durationDays: 0,
            weight: '',
        };
    };

    // Memoized filtered members for better performance
    const filteredMembers = $derived.by(() => {
        if (!memberSearchTerm.trim()) return members;
        const searchLower = memberSearchTerm.toLowerCase();
        return members.filter((m) => m.full_name.toLowerCase().includes(searchLower));
    });

    // --- Fingerprint Identification (Modal Autofill & Main Page Search) ---
    $effect(() => {
        const modalOpen = isModalOpen;
        const searchFocused = isSearchFocused;
        let isActive = true;
        let unlistenFn: (() => void) | undefined;

        const setupScanning = async () => {
            if (modalOpen || searchFocused) {
                app.setSensorMode('identification');
                try {
                    const unlisten = onEvent<string>('fingerprint-scanned', async (payloadTemplate) => {
                        if (!isActive) return;

                        let toastId: string | number | undefined;
                        try {
                            isProcessingFingerprint = true;
                            toastId = toast.loading('Buscando cliente por huella...');
                            const member = await AttendanceService.IdentifyMemberByFingerprint(payloadTemplate);

                            toast.dismiss(toastId);
                            playSound('success');
                            toast.success(`Cliente identificado: ${member?.full_name}`);

                            if (isModalOpen) {
                                // Update form and UI state to show member correctly in Modal
                                newPayment = { ...newPayment, memberId: member!.id };

                                // Check if member has a previous payment to renew
                                const memberPayments = payments.filter((p) => p.member_id === member!.id);
                                memberPayments.sort((a, b) => new Date(b.payment_date).getTime() - new Date(a.payment_date).getTime());
                                const lastPayment = memberPayments[0];

                                if (lastPayment && lastPayment.plan_name) {
                                    // Member has a previous plan - auto-renew
                                    const memberFull = members.find((m) => m.id === member!.id);
                                    if (memberFull) {
                                        handleRenewal(member!.id, memberFull.full_name);
                                    } else {
                                        handleRenewal(member!.id, member?.full_name || 'Cliente Identificado');
                                    }
                                } else {
                                    // No previous plan - just set the member and let user select a plan
                                    renewalMemberName = member?.full_name || 'Cliente Identificado';
                                    isMemberDropdownOpen = false;
                                    isModalOpen = true;
                                    isRenewal = false;

                                    // Clear any active plan warning
                                    activePlanWarning = null;

                                    toast.info('Selecciona un plan para continuar');
                                }
                            } else {
                                // We are in search mode - search for payments of this member
                                searchTerm = member?.full_name || '';
                                currentPage = 1; // Go back to first page
                            }

                            setTimeout(() => {
                                if (isActive) isProcessingFingerprint = false;
                            }, 1500);
                        } catch (error) {
                            if (toastId !== undefined) toast.dismiss(toastId);
                            console.error('Error identifying member:', error);
                            playSound('error');
                            toast.error('Huella no reconocida o no registrada');
                            setTimeout(() => {
                                if (isActive) isProcessingFingerprint = false;
                            }, 1500);
                        }
                    });

                    if (isActive) {
                        unlistenFn = unlisten;
                    } else {
                        unlisten();
                    }
                } catch (err) {
                    console.error('Failed to setup listener:', err);
                }
            } else {
                app.setSensorMode('attendance');
            }
        };

        setupScanning();

        return () => {
            isActive = false;
            if (unlistenFn) unlistenFn();
            app.setSensorMode('attendance');
        };
    });

    // Close member dropdown on outside click
    function handleClickOutside(event: MouseEvent) {
        if (memberDropdownEl && !memberDropdownEl.contains(event.target as Node)) {
            isMemberDropdownOpen = false;
        }
    }

    onMount(() => {
        document.addEventListener('mousedown', handleClickOutside);
        fetchMetadata();
    });

    onDestroy(() => {
        document.removeEventListener('mousedown', handleClickOutside);
    });

    // Cache para almacenar datos paginados y evitar recargas innecesarias
    let paymentsCache: Record<string, PaginatedPayments> = {};

    const mapPaymentToReceipt = (payment: any) => {
        // Use created_at if available for timestamp, otherwise fallback to payment_date
        let dateStr: string = payment.created_at || payment.payment_date;

        // Ensure date is treated as local time if it's just a date string (fallback)
        if (dateStr.length === 10) {
            // yyyy-MM-dd
            dateStr += 'T00:00:00';
        }

        return {
            id: payment.id,
            memberId: payment.member_id,
            memberName: payment.full_name,
            planName: payment.plan_name || 'Personalizado',
            amount: payment.amount,
            discount: payment.discount || 0,
            date: dateStr,
            expiryDate: payment.expiry_date,
            weight: payment.weight || undefined,
        };
    };

    async function fetchData(page = 1, search = '', planFilter?: string) {
        try {
            const currentPlanFilter = planFilter !== undefined ? planFilter : selectedPlanFilter;
            const planNameFilter = currentPlanFilter ? `%${currentPlanFilter}%` : undefined;

            // Crear una clave única para el caché basada en los parámetros de búsqueda
            const cacheKey = `${page}_${pageSize}_${search || ''}_${planNameFilter || ''}`;

            // Verificar si los datos ya están en caché y evitar recarga
            if (paymentsCache[cacheKey]) {
                console.log('[PaymentsPage] Using cached data for:', { page, pageSize, search, planNameFilter });
                paginatedData = paymentsCache[cacheKey];
                return;
            }

            console.log('[PaymentsPage] Calling GetPaymentsPaginated:', { page, pageSize, search, planNameFilter });

            const paymentsData = await PaymentService.GetPaymentsPaginated(
                page,
                pageSize,
                search || null,
                null,
                planNameFilter ?? null,
            );

            console.log('[PaymentsPage] Received payments:', paymentsData?.payments?.length, 'total:', paymentsData?.total);

            if (paymentsData) {
                // Almacenar en caché los datos recibidos
                paymentsCache[cacheKey] = paymentsData;
            }
            paginatedData = paymentsData;
        } catch (error) {
            console.error('[PaymentsPage] Error fetching payments:', error);
            toast.error('Error al cargar pagos');
        }
    }

    async function fetchMetadata() {
        try {
            const [membersData, plansData] = await Promise.all([MemberService.GetMembers(), SettingsService.GetPlans()]);
            members = membersData as unknown as Member[];
            plans = plansData ?? [];
        } catch (error) {
            console.error('Error fetching metadata:', error);
        }
    }

    $effect(() => {
        const trigger = app.refreshTrigger;
        const p = currentPage;
        const ps = pageSize;
        const s = searchTerm;
        const pf = selectedPlanFilter;
        console.log('[PaymentsPage] fetchData triggered:', { currentPage: p, searchTerm: s, selectedPlanFilter: pf, refreshTrigger: trigger });
        // Limpiar caché al refrescar o cambiar filtros para evitar mostrar datos obsoletos o eliminados
        paymentsCache = {};
        fetchData(p, s, pf);
    });

    function handlePageChange(page: number) {
        setCurrentPage(page);
    }

    function setCurrentPage(page: number) {
        currentPage = page;
    }

    function handlePageSizeChange(newSize: number) {
        // Limpiar caché al cambiar el tamaño de página para evitar inconsistencias
        paymentsCache = {};
        pageSize = newSize;
        localStorage.setItem('payments_page_size', newSize.toString());
        currentPage = 1;
    }

    // Client-side period filter only (search is server-side)
    const filteredPayments = $derived.by(() => {
        return payments.filter((payment) => {
            if (filterPeriod === 'all') return true;

            const paymentDate = parseISO(payment.payment_date);
            const now = new Date();

            if (filterPeriod === 'daily') {
                return isSameDay(paymentDate, now);
            }

            if (filterPeriod === 'weekly') {
                const start = startOfDay(subDays(now, 6));
                const end = endOfDay(now);
                return isWithinInterval(paymentDate, { start, end });
            }

            if (filterPeriod === 'biweekly') {
                const start = startOfDay(subDays(now, 14));
                const end = endOfDay(now);
                return isWithinInterval(paymentDate, { start, end });
            }

            if (filterPeriod === 'monthly') {
                const start = startOfMonth(new Date(selectedMonthYear.year, selectedMonthYear.month));
                const end = endOfDay(endOfMonth(start));
                return isWithinInterval(paymentDate, { start, end });
            }

            if (filterPeriod === 'custom') {
                const start = startOfDay(parseISO(dateRange.start));
                const end = endOfDay(parseISO(dateRange.end));
                return isWithinInterval(paymentDate, { start, end });
            }

            return true;
        });
    });

    function handlePlanFilterChange(value: string) {
        console.log('[PaymentsPage] handlePlanFilterChange:', { value });
        selectedPlanFilter = value;
        localStorage.setItem('payments_selected_plan_filter', value);
        currentPage = 1;
    }

    const totalAmount = $derived(filteredPayments.reduce((sum, payment) => sum + payment.amount, 0));

    // Years available in the month filter (current year + years present in payments, desc)
    const availableYears = $derived.by(() => {
        const y = new Date().getFullYear();
        return Array.from(new Set([y, ...payments.map((p) => parseISO(p.payment_date).getFullYear())])).sort((a, b) => b - a);
    });

    function handleInputChange(name: string, value: string) {
        if (name === 'planId') {
            const selectedPlan = plans.find((p) => p.id === value);
            if (selectedPlan) {
                const quantity = value === newPayment.planId && typeof newPayment.quantity === 'number' ? newPayment.quantity : 1;
                const discount = parseFloat(newPayment.discount) || 0;
                const subtotal = selectedPlan.price * quantity;
                const amount = Math.max(0, subtotal - discount);

                newPayment = {
                    ...newPayment,
                    planId: value,
                    quantity,
                    amount: amount.toString(),
                    durationDays: selectedPlan.duration_days * quantity,
                };
            } else {
                newPayment = { ...newPayment, planId: value, quantity: 1, amount: '', durationDays: 0 };
            }
        } else if (name === 'memberId') {
            // Check if member has active plan
            const memberPayments = payments.filter((p) => p.member_id === value);
            // Sort by date desc
            memberPayments.sort((a, b) => new Date(b.payment_date).getTime() - new Date(a.payment_date).getTime());

            const lastPayment = memberPayments[0];
            const member = members.find((m) => m.id === value);

            if (lastPayment && lastPayment.expiry_date) {
                const expiryDate = parseISO(lastPayment.expiry_date);
                const now = new Date();
                // Reset hours for comparison to just compare dates
                now.setHours(0, 0, 0, 0);
                expiryDate.setHours(0, 0, 0, 0);

                if (expiryDate >= now) {
                    // Member has active plan - auto-renew like fingerprint flow
                    if (member) {
                        handleRenewal(value, member.full_name);
                    }
                } else {
                    // Plan expired - just set memberId
                    activePlanWarning = null;
                    newPayment = { ...newPayment, memberId: value };
                }
            } else {
                // No previous payment - just set memberId
                console.log('No previous payment - manual selection mode');
                activePlanWarning = null;
                newPayment = { ...newPayment, memberId: value };
            }
        } else if (name === 'quantity') {
            if (value === '') {
                newPayment = { ...newPayment, quantity: '', amount: '', durationDays: 0 };
                return;
            }

            const qty = Number(value);
            if (Number.isInteger(qty) && qty >= 1) {
                const selectedPlan = plans.find((p) => p.id === newPayment.planId);
                if (selectedPlan) {
                    const discount = parseFloat(newPayment.discount) || 0;
                    const subtotal = selectedPlan.price * qty;
                    const amount = Math.max(0, subtotal - discount);

                    newPayment = {
                        ...newPayment,
                        quantity: qty,
                        amount: amount.toString(),
                        durationDays: selectedPlan.duration_days * qty,
                    };
                } else {
                    newPayment = { ...newPayment, quantity: qty };
                }
            } else {
                newPayment = { ...newPayment, quantity: value, amount: '', durationDays: 0 };
            }
        } else if (name === 'discount') {
            const discount = parseFloat(value) || 0;
            const selectedPlan = plans.find((p) => p.id === newPayment.planId);
            let amount = newPayment.amount;

            if (selectedPlan) {
                const quantity = typeof newPayment.quantity === 'number' ? newPayment.quantity : 1;
                const subtotal = selectedPlan.price * quantity;
                amount = Math.max(0, subtotal - discount).toString();
            }

            newPayment = { ...newPayment, discount: value, amount };
        } else {
            newPayment = { ...newPayment, [name]: value };
        }
    }

    function handleRenewal(memberId: string, memberName: string) {
        // Find last payment for this member
        const memberPayments = payments.filter((p) => p.member_id === memberId);
        // Sort by date desc (though API returns sorted, let's be safe)
        memberPayments.sort((a, b) => new Date(b.payment_date).getTime() - new Date(a.payment_date).getTime());

        const lastPayment = memberPayments[0];

        // Set basic state
        renewalMemberName = memberName;
        // Clean search state
        memberSearchTerm = '';
        isMemberDropdownOpen = false;
        // Ensure modal is open if this was called from redirect
        isModalOpen = true;

        if (lastPayment && lastPayment.plan_name) {
            // Try to find plan by name directly since names are now standardized
            const selectedPlan = plans.find((p) => p.name === lastPayment.plan_name);

            if (selectedPlan) {
                // Plan found - auto-fill all fields from last payment
                const planId = selectedPlan.id;

                // Calculate quantity based on subtotal (amount + discount)
                let quantity = 1;
                if (selectedPlan.price > 0) {
                    const subtotal = lastPayment.amount + (lastPayment.discount || 0);
                    quantity = Math.round(subtotal / selectedPlan.price);
                    if (quantity < 1) quantity = 1;
                }

                const durationDays = selectedPlan.duration_days * quantity;

                newPayment = {
                    ...newPayment,
                    memberId: memberId,
                    planId: planId,
                    amount: lastPayment.amount.toString(),
                    discount: (lastPayment.discount || 0).toString(),
                    quantity: quantity,
                    date: format(new Date(), 'yyyy-MM-dd'), // Use today's date - user can change it
                    method: 'Efectivo',
                    durationDays: durationDays,
                    weight: lastPayment.weight?.toString() || '',
                };

                // Set editingPaymentId so it UPDATES the existing payment instead of creating a new one
                editingPaymentId = lastPayment.id;

                isRenewal = true;
            } else {
                // Plan name not found - keep member but let user select a plan
                newPayment = {
                    ...newPayment,
                    memberId: memberId,
                    planId: '',
                    amount: '',
                    quantity: 1,
                    discount: '0',
                    date: format(new Date(), 'yyyy-MM-dd'), // Use today's date
                    method: 'Efectivo',
                    durationDays: 0,
                    weight: lastPayment.weight?.toString() || '',
                };

                // Still set editingPaymentId so it updates the last payment
                editingPaymentId = lastPayment.id;

                isRenewal = true;
                toast.info(`El plan anterior "${lastPayment.plan_name}" ya no existe. Selecciona un nuevo plan.`);
            }
        } else {
            // Fallback if no previous payment found or no plan name
            newPayment = {
                ...newPayment,
                memberId: memberId,
                planId: '',
                amount: '',
                quantity: 1,
                discount: '0',
                date: format(new Date(), 'yyyy-MM-dd'),
                method: 'Efectivo',
                durationDays: 0,
                weight: '',
            };

            isRenewal = false;
        }
    }

    function handleCloseModal() {
        isModalOpen = false;
        isRenewal = false;
        renewalMemberName = '';
        activePlanWarning = null;
        resetNewPayment();
        editingPaymentId = null;
    }

    // Helper logic to calculate expiration date consistently
    function calculateExpiryDate(date: string, durationDays: number, planId: string, quantity: number | string): Date | null {
        if (!date || durationDays <= 0) return null;

        const startDate = parseISO(date);
        const selectedPlan = plans.find((p) => p.id === planId);
        let expiryDate: Date;

        const qty = typeof quantity === 'number' ? quantity : parseInt(quantity as string) || 1;

        if (selectedPlan) {
            const name = selectedPlan.name.toLowerCase();

            if (name.includes('mensual')) {
                // Logic for monthly: same day of next month * quantity minus one day
                expiryDate = subDays(addMonths(startDate, qty), 1);
            } else if (name.includes('diario') || name.includes('semanal') || name.includes('quincenal')) {
                // For other plans, duration minus 1 to include start day as active
                expiryDate = addDays(startDate, Math.max(0, selectedPlan.duration_days * qty - 1));
            } else {
                expiryDate = addDays(startDate, Math.max(0, durationDays - 1));
            }
        } else {
            expiryDate = addDays(startDate, Math.max(0, durationDays - 1));
        }
        return expiryDate;
    }

    function getExpiryDatePreview(): string | null {
        const expiryDate = calculateExpiryDate(newPayment.date, newPayment.durationDays, newPayment.planId, newPayment.quantity);
        if (!expiryDate) return null;

        const monthsES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
        const day = expiryDate.getDate().toString().padStart(2, '0');
        const month = monthsES[expiryDate.getMonth()];
        const year = expiryDate.getFullYear();

        return `${day}/${month}/${year}`;
    }

    function handleEdit(payment: PaymentWithMember) {
        // Determine plan ID and quantity
        let planId = '';
        let quantity: number | string = 1;
        let durationDays = 0;

        if (payment.plan_name) {
            const selectedPlan = plans.find((p) => p.name === payment.plan_name);
            planId = selectedPlan?.id || '';

            if (selectedPlan && selectedPlan.price > 0) {
                const subtotal = payment.amount + (payment.discount || 0);
                quantity = Math.round(subtotal / selectedPlan.price);
                if (quantity < 1) quantity = 1;
                durationDays = selectedPlan.duration_days * quantity;
            }
        }

        newPayment = {
            memberId: payment.member_id,
            planId: planId,
            amount: payment.amount.toString(),
            discount: (payment.discount || 0).toString(),
            quantity: quantity,
            date: payment.payment_date,
            method: payment.payment_method,
            durationDays: durationDays,
            weight: payment.weight?.toString() || '',
        };

        renewalMemberName = payment.full_name;
        editingPaymentId = payment.id;
        isRenewal = true; // Reusing renewal mode for UI layout (static member name)
        isModalOpen = true;
    }

    function handleDelete(id: string) {
        deleteConfirm = { isOpen: true, paymentId: id };
    }

    async function handleConfirmDelete() {
        if (!deleteConfirm.paymentId) return;

        try {
            await PaymentService.DeletePayment(deleteConfirm.paymentId);
            paymentsCache = {};
            fetchData();
            app.triggerRefresh();
            toast.success('Pago eliminado correctamente');
            playSound('success');
        } catch (error) {
            console.error('Error deleting payment:', error);
            toast.error('Error al eliminar el pago');
            playSound('error');
        } finally {
            deleteConfirm = { isOpen: false, paymentId: null };
        }
    }

    async function handleSubmit(e: Event) {
        e.preventDefault();
        console.log('Submit starting for memberId:', newPayment.memberId);
        console.log('Current newPayment state:', JSON.stringify(newPayment, null, 2));

        // Validation: Check if a plan is selected
        if (!newPayment.planId) {
            toast.error('Por favor selecciona un plan de pago antes de continuar.');
            playSound('error');
            return;
        }

        if (isSelectedPlanMonthly && (!Number.isInteger(Number(newPayment.quantity)) || Number(newPayment.quantity) < 1)) {
            toast.error('Indica una cantidad válida de meses para el plan mensual.');
            playSound('error');
            return;
        }

        isSubmitting = true;

        // Calcular duración ajustada para el backend para que coincida con la fecha de vencimiento calculada
        let finalDuration = newPayment.durationDays;
        const startDate = startOfDay(parseISO(newPayment.date));
        const expiryDate = calculateExpiryDate(newPayment.date, newPayment.durationDays, newPayment.planId, newPayment.quantity);

        if (expiryDate) {
            // duration_days should be at least 1 for valid plans to ensure they don't expire same day
            // unless it's explicitly a sub-day plan (which we don't have)
            const diff = differenceInDays(expiryDate, startDate);
            finalDuration = Math.max(1, diff + 1); // +1 because difference(Apr4, Apr4) = 0, but it should be 1 day duration
        }

        try {
            let savedPayment: any = null;

            if (editingPaymentId) {
                // Update existing payment
                console.log('Updating payment', editingPaymentId);
                console.log(
                    '[PAYMENT_DEBUG] user al actualizar:',
                    'userId=' + (app.user?.id || 'UNDEFINED') + '|userName=' + (app.user?.full_name || 'UNDEFINED') + '|userRole=' + (app.user?.role || 'UNDEFINED'),
                );
                savedPayment = await PaymentService.UpdatePayment({
                    id: editingPaymentId,
                    amount: parseFloat(newPayment.amount),
                    discount: parseFloat(newPayment.discount) || 0,
                    plan_name: newPayment.planId ? plans.find((p) => p.id === newPayment.planId)?.name ?? null : null,
                    payment_date: newPayment.date,
                    duration_days: finalDuration,
                    weight: newPayment.weight ? parseFloat(newPayment.weight) : null,
                    user_id: app.user?.id ?? null,
                } as any);
                const memberUpd = members.find((m) => m.id === newPayment.memberId);
                const sendReceiptUpd = app.whatsappEnabled && app.sendPaymentConfirmation && !!memberUpd?.phone;
                // Si se enviará el recibo, él muestra el toast de confirmación
                // combinado (pago + recibo) para no duplicar el aviso.
                if (!sendReceiptUpd) {
                    toast.success('Pago actualizado correctamente');
                    playSound('success');
                }

                // Send WhatsApp if enabled
                if (sendReceiptUpd && memberUpd) {
                    sendWhatsAppReceiptWithImage(memberUpd, savedPayment, true);
                }
            } else {
                // Create new payment
                console.log('Creating new payment');
                console.log('[PAYMENT_DEBUG] user al crear:', { userId: app.user?.id, userName: app.user?.full_name, userRole: app.user?.role });
                savedPayment = await PaymentService.CreatePayment({
                    member_id: newPayment.memberId,
                    user_id: app.user?.id ?? null,
                    amount: parseFloat(newPayment.amount),
                    discount: parseFloat(newPayment.discount) || 0,
                    plan_name: newPayment.planId ? plans.find((p) => p.id === newPayment.planId)?.name ?? null : null,
                    payment_method: 'Efectivo',
                    payment_date: newPayment.date,
                    duration_days: finalDuration,
                    weight: newPayment.weight ? parseFloat(newPayment.weight) : null,
                } as any);
                const memberNew = members.find((m) => m.id === newPayment.memberId);
                const sendReceiptNew = app.whatsappEnabled && app.sendPaymentConfirmation && !!memberNew?.phone;
                if (!sendReceiptNew) {
                    toast.success('Pago registrado correctamente');
                    playSound('success');
                }

                // Send WhatsApp if enabled
                if (sendReceiptNew && memberNew) {
                    sendWhatsAppReceiptWithImage(memberNew, savedPayment, true);
                }
            }

            console.log('Payment saved successfully');

            isModalOpen = false;
            editingPaymentId = null;

            isRenewal = false;
            renewalMemberName = '';
            resetNewPayment();

            // Invalidate cache and refresh data
            paymentsCache = {};
            fetchData(currentPage, searchTerm, selectedPlanFilter);
            app.triggerRefresh();
        } catch (error) {
            console.error('Error saving payment:', error);
            toast.error('Error al guardar el pago: ' + errMessage(error));
            playSound('error');
        } finally {
            isSubmitting = false;
        }
    }

    // Espera la confirmación real del motor para un envío de imagen al número dado.
    // Resuelve { ok: true } con IMAGE_SENT_CONFIRM, { ok: false, error } con error o timeout.
    function waitForImageSend(number: string, timeoutMs = WA_SEND_TIMEOUT_MS): Promise<{ ok: boolean; error?: string }> {
        return new Promise((resolve) => {
            let off: (() => void) | null = null;
            let settled = false;

            const finish = (result: { ok: boolean; error?: string }) => {
                if (settled) return;
                settled = true;
                if (off) off();
                resolve(result);
            };

            const timer = setTimeout(() => finish({ ok: false, error: 'Sin confirmación del motor (timeout)' }), timeoutMs);

            off = onEvent<WaOutboundEvent>('whatsapp-outbound-message', (payload) => {
                if (!payload) return;
                if (payload.status === 'sent') {
                    if (payload.type !== 'image') return;
                    if (payload.number && payload.number !== number) return;
                    clearTimeout(timer);
                    finish({ ok: true });
                } else if (payload.status === 'pending_ack') {
                    // ACK pendiente: el mensaje fue enviado pero WhatsApp aún no confirma.
                    // No resolver aún, esperar a que llegue el ACK real o el timeout final.
                } else if (payload.status === 'error') {
                    // El motor procesa cola serial; un error tras el envío corresponde al envío actual.
                    clearTimeout(timer);
                    finish({ ok: false, error: payload.message || 'Error al enviar la imagen' });
                }
            });
        });
    }

    async function sendWhatsAppReceiptWithImage(member: Member, payment: any, confirmWithToast = false) {
        if (!member.phone) {
            dbg(`recibo omitido: ${member.full_name} no tiene teléfono`);
            return;
        }
        if (!connectivity.online) {
            dbg(`recibo omitido: sin conexión a internet (${member.full_name})`);
            toast.error('Sin conexión a internet. El recibo no se pudo enviar por WhatsApp.');
            return;
        }

        let cleanPhone = '';

        try {
            // Clean phone number
            cleanPhone = member.phone.replace(/\D/g, '');
            if (cleanPhone.length === 8) {
                cleanPhone = '505' + cleanPhone;
            }

            // --- TRY TO SEND RECEIPT IMAGE FIRST ---
            const currentWaStatus = app.whatsappStatus;
            dbg(`inicio envío recibo | wa=${currentWaStatus} member=${member.full_name} phone=${cleanPhone} payment=${payment?.id}`);
            if (currentWaStatus === 'connected') {
                const toastId = `wa-receipt-${payment.id}`;
                toast.loading('Generando recibo para enviar...', { id: toastId });
                try {
                    // Prepare receipt data using REAL payment data from backend
                    if (!payment.full_name) payment.full_name = member.full_name;
                    const receiptData = mapPaymentToReceipt(payment);

                    // Set hidden receipt data and wait for render
                    hiddenReceiptData = {
                        logo: app.logo,
                        settings: app.receiptSettings,
                        data: receiptData,
                    };

                    // Wait for Svelte to render
                    await new Promise((resolve) => setTimeout(resolve, 600));
                    await document.fonts.ready;

                    // Check if the hidden container has content
                    if (!hiddenReceiptEl || !hiddenReceiptEl.firstChild) {
                        dbg('ERROR: hidden receipt container vacío (no renderizó)');
                        throw new Error('Hidden receipt container not rendered');
                    }
                    dbg('recibo renderizado OK, capturando con html2canvas');

                    // Capture the hidden receipt
                    const canvas = await html2canvas(hiddenReceiptEl, {
                        scale: 1.5, // suficiente para leer el recibo sin inflar la subida
                        logging: false,
                        useCORS: true,
                        backgroundColor: '#ffffff',
                    });

                    // Clear hidden receipt
                    hiddenReceiptData = null;

                    // JPEG en vez de PNG: el recibo pasa de ~500 KB a ~110 KB y
                    // la subida a WhatsApp deja de agotar el timeout en conexiones
                    // lentas. Baileys declara siempre image/jpeg, así que el PNG
                    // anterior viajaba con un tipo MIME que no correspondía.
                    const imgData = canvas.toDataURL('image/jpeg', 0.8);
                    const base64Data = imgData.split(',')[1];
                    dbg(`JPEG generado, bytes base64=${base64Data.length}`);

                    // Nombre único por intento: dos envíos del mismo pago no deben
                    // pisarse el archivo (el segundo se quedaba sin imagen).
                    const uniqueName = `whatsapp_receipt_${payment.id.slice(0, 8)}_${Date.now()}.jpg`;
                    const imagePath = await CoreService.SaveTempFileBase64(uniqueName, base64Data);
                    dbg(`archivo temporal guardado: ${imagePath}`);

                    // Send image via WhatsApp
                    toast.loading('Enviando recibo por WhatsApp...', { id: toastId });
                    await WhatsappService.SendWhatsAppImage(cleanPhone, imagePath, `Recibo de ${app.receiptSettings.gymName}`);
                    dbg('SendWhatsAppImage llamado, esperando confirmación del motor');

                    // Esperar confirmación REAL del motor antes de marcar éxito.
                    const sendResult = await waitForImageSend(cleanPhone);
                    try {
                        await CoreService.DeleteTempFile(imagePath);
                    } catch (e) {}
                    dbg(`resultado envío: ok=${sendResult.ok} error=${sendResult.error || ''}`);

                    if (sendResult.ok) {
                        // Un solo toast verde de confirmación (no duplicar con el
                        // del pago cuando confirmWithToast va activo).
                        toast.success(
                            confirmWithToast ? 'Pago registrado · Recibo enviado por WhatsApp' : 'Recibo enviado por WhatsApp',
                            { id: toastId },
                        );
                        app.addWhatsappLog({
                            type: 'payment',
                            recipientName: member.full_name,
                            phoneNumber: cleanPhone,
                            status: 'success',
                            messageText: 'Recibo enviado como imagen',
                        });
                    } else {
                        // El pago SÍ se guardó; solo falló el recibo. Si veníamos
                        // confirmando el pago, lo aclaramos para no perder esa
                        // información en el aviso.
                        const msg = confirmWithToast
                            ? 'Pago registrado, pero el recibo no se envió'
                            : (sendResult.error || 'No se pudo enviar el recibo');
                        toast.error(msg, { id: toastId });
                        app.addWhatsappLog({
                            type: 'payment',
                            recipientName: member.full_name,
                            phoneNumber: cleanPhone,
                            status: 'error',
                            errorMessage: sendResult.error,
                            messageText: 'El motor no confirmó el envío de la imagen',
                        });
                    }

                    return; // Exit early if successful
                } catch (err) {
                    console.error('Fallo envío de imagen WA:', err);
                    dbg(`EXCEPCIÓN envío imagen: ${errMessage(err)}`);
                    const msg = confirmWithToast
                        ? 'Pago registrado, pero falló el envío del recibo'
                        : 'Fallo al enviar el recibo por WhatsApp';
                    toast.error(msg, { id: toastId });
                    app.addWhatsappLog({
                        type: 'payment',
                        recipientName: member.full_name,
                        phoneNumber: cleanPhone,
                        status: 'error',
                        errorMessage: errMessage(err),
                        messageText: 'Fallo al generar/enviar imagen del recibo',
                    });
                    hiddenReceiptData = null;
                }
            } else {
                dbg(`recibo omitido: WhatsApp no conectado (wa=${currentWaStatus}) para ${member.full_name}`);
                // Antes se omitía en silencio: el usuario no sabía por qué el
                // recibo no llegaba. Ahora se avisa y queda en el historial.
                toast.warning('El recibo no se envió: WhatsApp no está conectado', {
                    id: `wa-receipt-${payment.id}`,
                });
                app.addWhatsappLog({
                    type: 'payment',
                    recipientName: member.full_name,
                    phoneNumber: cleanPhone,
                    status: 'error',
                    errorMessage: `WhatsApp no está conectado (estado: ${currentWaStatus})`,
                    messageText: 'Recibo no enviado: WhatsApp sin conexión',
                });
            }
        } catch (error) {
            console.error('Error sending WhatsApp:', error);
            dbg(`EXCEPCIÓN general envío recibo: ${errMessage(error)}`);
            toast.error('No se pudo enviar el recibo por WhatsApp');
            app.addWhatsappLog({
                type: 'payment',
                recipientName: member.full_name,
                phoneNumber: (member.phone || 'N/A').replace(/\D/g, ''),
                status: 'error',
                errorMessage: errMessage(error),
                messageText: 'Error general al enviar recibo',
            });
        }
    }

    async function sendExpirationMessage(member: Member, payment: PaymentWithMember, daysLeft?: number) {
        let message = '';
        let cleanPhone = '';

        try {
            const formattedDate = (() => {
                try {
                    const d = parseISO(payment.expiry_date);
                    const f = format(d, 'dd/MMMM/yyyy', { locale: es });
                    const p = f.split('/');
                    if (p.length === 3) p[1] = p[1].charAt(0).toUpperCase() + p[1].slice(1);
                    return p.join('/');
                } catch (e) {
                    return payment.expiry_date;
                }
            })();

            const daysText =
                daysLeft !== undefined
                    ? daysLeft === 0
                        ? 'hoy mismo'
                        : daysLeft === 1
                          ? 'el día de mañana'
                          : `en ${daysLeft} días`
                    : 'el día de mañana';

            message =
                `*${app.receiptSettings.gymName}* - Recordatorio\n\n` +
                app.reminderMessage
                    .replace(/{memberName}/g, member.full_name.split(' ')[0])
                    .replace(/{planName}/g, payment.plan_name || 'Plan')
                    .replace(/{expiryDate}/g, formattedDate)
                    .replace(/{daysText}/g, daysText);

            if (!member.phone) throw new Error(`El miembro ${member.full_name} no tiene número de teléfono registrado.`);
            cleanPhone = member.phone.replace(/\D/g, '');
            if (cleanPhone.length === 8) {
                cleanPhone = '505' + cleanPhone;
            }

            const currentWaStatus = app.whatsappStatus;
            if (currentWaStatus === 'connected') {
                await WhatsappService.SendWhatsAppDirect(cleanPhone, message);
                app.addWhatsappLog({
                    type: 'reminder',
                    recipientName: member.full_name,
                    phoneNumber: cleanPhone,
                    status: 'success',
                    messageText: message,
                });
                // Small delay to prevent rate-limiting by whatsapp wrapper if multiple messages are sent in a loop
                await new Promise((r) => setTimeout(r, 5000));
            } else {
                throw new Error('WhatsApp no está conectado.');
            }
        } catch (err) {
            console.error('Fallo enviando recordatorio a', member.full_name, err);
            app.addWhatsappLog({
                type: 'reminder',
                recipientName: member.full_name,
                phoneNumber: cleanPhone || (member.phone || 'N/A').replace(/\D/g, ''),
                status: 'error',
                errorMessage: errMessage(err),
                messageText: message,
            });
            throw err;
        }
    }

    $effect(() => {
        const waEnabled = app.whatsappEnabled;
        const sendReminder = app.sendExpirationReminder;
        const pays = payments;
        const mems = members;
        const lastDate = app.lastReminderCheckDate;

        if (!waEnabled || !sendReminder || pays.length === 0 || mems.length === 0) return;
        // Sin internet el motor no puede entregar nada: no se intenta ni se
        // marca el día como revisado, así el lote corre cuando vuelva la red.
        if (!connectivity.checked || !connectivity.online) return;

        const currentWaStatus = app.whatsappStatus;
        if (currentWaStatus !== 'connected') return; // Solo revisar si está activo y vinculado el celular silenciosamente

        const todayStr = format(new Date(), 'yyyy-MM-dd');
        if (lastDate === todayStr) return; // Ya se revisó hoy

        const processReminders = async () => {
            // Evita envíos (y toasts) duplicados si el efecto se reevalúa
            // mientras el lote anterior sigue en curso.
            if (remindersRunning) return;
            remindersRunning = true;
            app.setLastReminderCheckDate(todayStr);

            let sentCount = 0;

            try {
            // Agrupar para obtener solo el último pago por cliente
            const latestPaymentsByMember = new Map<string, PaymentWithMember>();
            pays.forEach((p) => {
                const current = latestPaymentsByMember.get(p.member_id);
                if (!current || new Date(p.payment_date) > new Date(current.payment_date)) {
                    latestPaymentsByMember.set(p.member_id, p);
                }
            });

            for (const [memberId, payment] of latestPaymentsByMember.entries()) {
                if (!payment.expiry_date) continue;

                // Strictly limit reminders to Weekly, Biweekly, and Monthly plans
                const planName = payment.plan_name?.toLowerCase() || '';
                const isAllowedPlan = ['semanal', 'quincenal', 'mensual'].some((p) => planName.includes(p));

                if (!isAllowedPlan) continue;

                const expiry = startOfDay(parseISO(payment.expiry_date));
                const diff = differenceInDays(expiry, startOfDay(new Date()));

                if (diff === 1) {
                    const member = mems.find((m) => m.id === memberId);
                    if (member && member.phone) {
                        await sendExpirationMessage(member, payment);
                        sentCount++;
                    }
                }
            }

            if (sentCount > 0) {
                toast.success(`Se han enviado ${sentCount} recordatorios de vencimiento automático.`);
            }
            } finally {
                remindersRunning = false;
            }
        };

        void processReminders().catch((err) => console.error('Fallo en recordatorios automáticos:', err));
    });

    function getReportTitle() {
        let base = 'Reporte de Membresías';
        const mesesES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
        if (filterPeriod === 'daily') {
            const date = new Date();
            return `${base} - ${date.getDate()}/${mesesES[date.getMonth()]}/${date.getFullYear()}`;
        } else if (filterPeriod === 'weekly') {
            return `${base} - Última Semana`;
        } else if (filterPeriod === 'biweekly') {
            return `${base} - Última Quincena`;
        } else if (filterPeriod === 'monthly') {
            return `${base} - ${mesesES[selectedMonthYear.month]} ${selectedMonthYear.year}`;
        } else {
            return `${base}`;
        }
    }

    function generatedAtLabel() {
        const d = new Date();
        const mES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
        const h = d.getHours();
        const m = d.getMinutes().toString().padStart(2, '0');
        const ampm = h >= 12 ? 'PM' : 'AM';
        const h12 = ((h % 12) || 12).toString().padStart(2, '0');
        return `${d.getDate().toString().padStart(2, '0')}/${mES[d.getMonth()]}/${d.getFullYear()} ${h12}:${m} ${ampm}`;
    }

    async function handleExportPDF() {
        const toastId = toast.loading('Generando PDF...');
        try {
            const rows = filteredPayments.map((item) => {
                const expiryDate = item.expiry_date ? parseISO(item.expiry_date) : null;
                return [
                    item.full_name,
                    item.plan_name || '-',
                    format(parseISO(item.payment_date), 'dd/MM/yyyy'),
                    expiryDate ? format(expiryDate, 'dd/MM/yyyy') : '-',
                    expiryDate ? format(addDays(expiryDate, 1), 'dd/MM/yyyy') : '-',
                    money(item.amount),
                ];
            });

            const fileName = `Reporte_Pagos_${format(new Date(), 'yyyy-MM-dd_HHmm')}.pdf`;
            const savedPath = await exportTablePdf(
                {
                    gymName: app.appName || 'Gym',
                    title: getReportTitle(),
                    generatedAt: generatedAtLabel(),
                    logo: app.logo,
                    columns: [
                        { header: 'Cliente', width: 24 },
                        { header: 'Plan', width: 17 },
                        { header: 'Fecha', width: 14 },
                        { header: 'Vencimiento', width: 15 },
                        { header: 'Renovación', width: 15 },
                        { header: 'Monto', width: 15, align: 'right' as const },
                    ],
                    rows,
                    totalsLabel: 'Total Recaudado',
                    totalsValue: money(totalAmount),
                },
                fileName,
            );
            toast.success('Reporte exportado correctamente', { id: toastId, description: savedPath });
        } catch (error) {
            console.error('Error generating PDF:', error);
            toast.error('Error al exportar PDF: ' + errMessage(error), { id: toastId });
        }
    }

    async function handleSilentPrint(paymentData: PaymentWithMember) {
        const printer = app.defaultPrinter;
        if (!printer) {
            printPayment = paymentData;
            return;
        }

        isSilentPrinting = true;

        const toastId = toast.loading('Generando recibo...');

        try {
            const currentLogo = app.logo;
            const currentSettings = app.receiptSettings;
            const receiptData = mapPaymentToReceipt(paymentData);

            // Convert logo to base64
            let logoData: string | null = null;
            if (currentLogo) {
                try {
                    if (currentLogo.startsWith('data:image')) {
                        logoData = currentLogo;
                    } else if (currentLogo.startsWith('file://') || currentLogo.includes('\\') || currentLogo.includes('/')) {
                        logoData = await PrinterService.ReadFileAsBase64(currentLogo);
                    } else {
                        logoData = currentLogo;
                    }
                } catch (e) {
                    console.warn('Failed to convert logo to base64:', e);
                }
            }

            // If still no logo, try to capture the default /logo.png from the app assets
            if (!logoData) {
                try {
                    const response = await fetch('/logo.png');
                    if (response.ok) {
                        const blob = await response.blob();
                        logoData = await new Promise<string>((resolve) => {
                            const reader = new FileReader();
                            reader.onloadend = () => resolve(reader.result as string);
                            reader.readAsDataURL(blob);
                        });
                    }
                } catch (e) {
                    console.warn('Could not fetch default logo for printing:', e);
                }
            }

            // Generate receipt HTML
            const receiptHTML = generateReceiptHTML({
                logo: logoData,
                settings: currentSettings,
                data: receiptData,
            });

            // Send directly to Go for fast native printing
            await PrinterService.PrintReceiptHTML(receiptHTML, printer);

            toast.success('Recibo impreso correctamente', { id: toastId });

            // Small delay to ensure print job is queued
            setTimeout(() => {
                isSilentPrinting = false;
            }, 300);
        } catch (error) {
            console.error('Silent print error:', error);
            toast.error('Error en la impresión: ' + errMessage(error), { id: toastId });
            isSilentPrinting = false;
        }
    }

    // Helper function to generate receipt HTML directly (bypasses Svelte)
    // This template is EXACTLY identical to Receipt.tsx layout
    function generateReceiptHTML({ logo, settings, data }: { logo: string | null; settings: any; data: any }): string {
        const gymName = settings.gymName || 'MALPAISILLO GYM';
        const address = settings.address || 'Ferreteria Narvaez 2C. al Oeste.';
        const phone = settings.phone || 'Tel.: 8624 - 2306';
        const headerText = settings.headerText || 'RECIBO';
        const footerText = settings.footerText || '¡GRACIAS POR TU PREFERENCIA!';

        const logoSrc = logo || '/logo.png';

        // Format date exactly like Receipt.tsx
        let dateStr = 'FECHA DE EMISIÓN';
        try {
            const d = new Date(data.date);
            const mesesES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
            const dia = d.getDate().toString().padStart(2, '0');
            const mes = mesesES[d.getMonth()];
            const anio = d.getFullYear();
            const horas = d.getHours();
            const minutos = d.getMinutes().toString().padStart(2, '0');
            const ampm = horas >= 12 ? 'PM' : 'AM';
            const horas12 = (horas % 12 || 12).toString().padStart(2, '0');

            dateStr = `${dia}/${mes}/${anio} ${horas12}:${minutos} ${ampm}`;
        } catch (e) {}

        // Calculate expiry date exactly like Receipt.tsx (addDays + 1)
        let expiryHTML = '';
        if (data.expiryDate) {
            try {
                const nextDay = addDays(parseISO(data.expiryDate), 1);
                const daysES = ['DOMINGO', 'LUNES', 'MARTES', 'MIÉRCOLES', 'JUEVES', 'VIERNES', 'SÁBADO'];
                const monthsES = ['ENERO', 'FEBRERO', 'MARZO', 'ABRIL', 'MAYO', 'JUNIO', 'JULIO', 'AGOSTO', 'SEPTIEMBRE', 'OCTUBRE', 'NOVIEMBRE', 'DICIEMBRE'];

                const dayName = daysES[nextDay.getDay()];
                const day = nextDay.getDate().toString().padStart(2, '0');
                const month = monthsES[nextDay.getMonth()];
                const year = nextDay.getFullYear();

                const fullDate = `${day} DE ${month} DE ${year}`;

                expiryHTML = `
            <div style="text-align: center; margin-bottom: 2rem;">
                <p style="font-size: 32px; font-weight: 1000; text-transform: uppercase; margin-bottom: 1rem; letter-spacing: -0.05em; line-height: 1;">
                    PRÓXIMO DÍA DE PAGO:
                </p>
                <div style="display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 0.5rem; padding-bottom: 1.5rem;">
                    <p style="font-size: 96px; font-weight: 1000; text-transform: uppercase; line-height: 1; letter-spacing: -0.05em;">
                        ${dayName}
                    </p>
                    <p style="font-size: 72px; font-weight: 1000; text-transform: uppercase; line-height: 1; letter-spacing: -0.05em;">
                        ${fullDate}
                    </p>
                </div>
                <!-- Line Below the Date Section -->
                <div style="height: 3px; background-color: black; width: 100%; margin-bottom: 1rem;"></div>
            </div>
                `;
            } catch (e) {}
        }

        // Build member details or items table exactly like Receipt.tsx
        let detailsHTML = '';
        if (data.items) {
            // Product Sale Layout
            const itemsRows = data.items
                .map(
                    (item: any) => `
                <tr>
                    <td style="padding: 0.5rem; vertical-align: top;">${item.quantity}</td>
                    <td style="padding: 0.5rem; vertical-align: top;">${item.description}</td>
                    <td style="padding: 0.5rem; text-align: right; vertical-align: top;">
                        C$ ${item.total.toFixed(2)}
                    </td>
                </tr>
            `,
                )
                .join('');

            detailsHTML = `
          <table style="width: 100%; text-align: left; margin-bottom: 0.5rem; font-size: 26px; font-weight: 1000; border-collapse: collapse;">
            <thead>
              <tr style="border-bottom: 3px dashed black;">
                <th style="padding: 0.5rem;">Cant</th>
                <th style="padding: 0.5rem;">Desc</th>
                <th style="padding: 0.5rem; text-align: right;">Total</th>
              </tr>
            </thead>
            <tbody>
                ${itemsRows}
            </tbody>
          </table>
            `;
        } else {
            // Membership Layout
            detailsHTML = `
          <div style="display: flex; flex-direction: column; gap: 0.375rem; margin-top: 0.75rem;">
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.125rem 0;">
              <span style="text-transform: uppercase; white-space: nowrap;">CODIGO CLIENTE:</span>
              <span style="text-align: right; margin-left: 0.5rem; text-transform: uppercase;">
                ${data.memberId?.slice(0, 8).toUpperCase() || '---'}
              </span>
            </div>
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.125rem 0;">
              <span style="text-transform: uppercase; white-space: nowrap;">PLAN:</span>
              <span style="text-align: right; margin-left: 0.5rem;">
                ${data.planName || 'Personalizado'}
              </span>
            </div>
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.125rem 0;">
              <span style="text-transform: uppercase; white-space: nowrap;">CLIENTE:</span>
              <span style="text-align: right; margin-left: 0.5rem;">
                ${data.memberName || '---'}
              </span>
            </div>
            ${
                data.weight
                    ? `
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.125rem 0;">
              <span style="text-transform: uppercase; white-space: nowrap;">PESO:</span>
              <span style="text-align: right; margin-left: 0.5rem;">
                ${data.weight} lb
              </span>
            </div>
            `
                    : ''
            }
          </div>
            `;
        }

        // Discount row exactly like Receipt.tsx
        const discountHTML =
            data.discount > 0
                ? `
        <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.25rem 0; color: #dc2626;">
          <span>Descuento:</span>
          <span>- C$ ${(data.discount || 0).toFixed(2)}</span>
        </div>
        `
                : '';

        const footerLines = address
            .split(/[|\n]/)
            .map((line: string) => `<p style="font-size: 26px; font-weight: 1000; line-height: 1.25;">${line.trim()}</p>`)
            .join('\n');

        const footerTextLines = footerText
            .split(/[|\n]/)
            .map((line: string) => `<p style="font-size: 44px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em;">${line.trim()}</p>`)
            .join('\n');

        // Complete HTML template (EXACTLY matches Receipt.tsx structure and styles)
        return `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=80mm, initial-scale=1.0">
    <!--receipt_data:${JSON.stringify({ logo: logo || '', settings, data })}-->
    ${styleOpen}
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Inter', 'system-ui', 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
            line-height: 1.2;
            background: white;
            color: black;
        }
        .receipt-container {
            width: 100%;
            max-width: 550px;
            margin: 0 auto;
            padding: 1rem 0;
            background: white;
            color: black;
        }
        img {
            max-width: 100%;
        }
        table {
            width: 100%;
            border-collapse: collapse;
        }
        th, td {
            padding: 0.5rem;
            text-align: left;
        }
        @media print {
            @page {
                margin: 0;
                size: 80mm auto;
            }
            body {
                margin: 0;
                padding: 0;
                background: white;
            }
            .receipt-container {
                width: 80mm !important;
                max-width: 80mm !important;
                margin: 0 !important;
                padding: 2mm !important;
                padding-bottom: 20mm !important;
                background: white !important;
                color: black !important;
                box-shadow: none !important;
                transform: none !important;
                page-break-inside: avoid !important;
            }
            img {
                max-width: 100% !important;
                filter: grayscale(100%);
            }
        }
    ${styleClose}
</head>
<body>
    <div class="receipt-container" style="width: 100%; max-width: 550px; margin: 0 auto; padding: 1rem 0; background: white; color: black; font-family: 'Inter', 'system-ui', 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.2;">
        <!-- Logo Section -->
        <div style="display: flex; justify-content: center; margin-bottom: 1.5rem;">
            <img
                src="${logoSrc}"
                alt="Logo Gym"
                style="filter: grayscale(100%); object-fit: contain; max-height: 250px; width: auto;"
            />
        </div>

        <!-- Gym Name Section -->
        <div style="text-align: center; margin-bottom: 0.5rem;">
            <h1 style="font-size: 84px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em; line-height: 0.8; margin-bottom: 2rem;">
                ${gymName}
            </h1>

            <!-- Receipt ID Box -->
            <div style="border-top: 8px solid black; border-bottom: 8px solid black; display: flex; align-items: center; justify-content: center; padding-top: 0.25rem; padding-bottom: 1rem; margin-top: 1.5rem; margin-bottom: 1.5rem; overflow: visible;">
                <p style="font-size: 36px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em; line-height: 1.25; margin: 0; padding: 0; text-align: center;">
                    ${headerText} #${data.id.slice(0, 8).toUpperCase()}
                </p>
            </div>

            <!-- Date and Time -->
            <div style="display: flex; justify-content: center; padding: 0.25rem 0;">
                <p style="font-size: 28px; font-weight: 1000; letter-spacing: -0.025em; margin-bottom: 1rem; text-align: center; line-height: 1; text-transform: uppercase;">
                    ${dateStr}
                </p>
            </div>
        </div>

        <!-- Member and Plan Details -->
        <div style="margin-bottom: 0.5rem; padding-left: 0.25rem; padding-right: 0.25rem;">
            <div style="display: flex; flex-direction: column; gap: 0.375rem;">
                ${detailsHTML}
            </div>
        </div>

        <!-- Dotted line before Subtotal -->
        <div style="border-top: 3.5px dotted black; margin-top: 0.5rem; margin-bottom: 0.5rem; margin-left: 0.25rem; margin-right: 0.25rem;"></div>

        <!-- Totals Section -->
        <div style="padding-left: 0.25rem; padding-right: 0.25rem;">
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.25rem 0; font-size: 26px; font-weight: 1000;">
                <span>Subtotal:</span>
                <span>C$ ${(data.amount + (data.discount || 0)).toFixed(2)}</span>
            </div>

            ${discountHTML}

            <!-- Double line before TOTAL -->
            <div style="border-top: 5px double black; margin-top: 0.75rem;"></div>

            <div style="display: flex; justify-content: space-between; align-items: center; font-size: 52px; font-weight: 1000; padding: 0.75rem 0; letter-spacing: -0.05em; line-height: 1;">
                <span>TOTAL:</span>
                <span>C$ ${data.amount.toFixed(2)}</span>
            </div>

            <!-- Line after TOTAL -->
            <div style="height: 3px; background-color: black; width: 100%; margin-top: 1rem; margin-bottom: 1.25rem;"></div>

            <!-- Next Payment Day Section -->
            ${expiryHTML}
        </div>

        <!-- Footer Section -->
        <div style="margin-top: 2rem; padding-top: 1rem; text-align: center; padding-left: 0.25rem; padding-right: 0.25rem;">
            ${footerLines}
            <p style="font-size: 26px; font-weight: 1000; margin-top: 0.75rem; letter-spacing: -0.025em;">${phone}</p>

            <div style="margin-top: 2rem; padding-top: 0.5rem; display: flex; flex-direction: column; align-items: center; justify-content: center; line-height: 0.9;">
                ${footerTextLines}
            </div>
        </div>
    </div>
</body>
</html>`;
    }

    // Imprime el recibo mostrado en la vista previa mediante iframe local
    function printReceiptPreview() {
        const receiptElement = document.getElementById('receipt-preview-container');
        if (!receiptElement) {
            toast.error('Error al preparar impresión');
            return;
        }

        printHtml(receiptElement.innerHTML, {
            title: 'Imprimir Recibo',
            printCss: '@media print { @page { margin: 0; size: auto; } body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }',
        });
    }

    function formatPaymentDate(dateStr: string) {
        try {
            const d = parseISO(dateStr);
            const mES = ['Enero', 'Febrero', 'Marzo', 'Abril', 'Mayo', 'Junio', 'Julio', 'Agosto', 'Septiembre', 'Octubre', 'Noviembre', 'Diciembre'];
            return `${d.getDate().toString().padStart(2, '0')}/${mES[d.getMonth()]}/${d.getFullYear()}`;
        } catch (e) {
            return dateStr;
        }
    }

    function formatRenewalDate(expiry: string) {
        try {
            const d = addDays(parseISO(expiry), 1);
            const f = format(d, 'dd/MMMM/yyyy', { locale: es });
            const p = f.split('/');
            if (p.length === 3) p[1] = p[1].charAt(0).toUpperCase() + p[1].slice(1);
            return p.join('/');
        } catch (e) {
            return '-';
        }
    }

    const monthNames = $derived(
        Array.from({ length: 12 }, (_, i) => {
            const n = format(new Date(2024, i, 1), 'MMMM', { locale: es });
            return n.charAt(0).toUpperCase() + n.slice(1);
        }),
    );

    // Ctrl+P del documento. React imprimía a través de un portal #print-root al que
    // subía el PrintView; aquí el contenedor vive dentro del layout, así que se
    // neutraliza la regla .print-only de app.css (pensada para portales a nivel de
    // body) y se deja visible únicamente #pdf-report-container. La hoja se marca con
    // data-app-print para que lib/print.ts no la copie al iframe de impresión.
    const printStyles = `
        @media print {
            @page { margin: 0 !important; size: auto !important; }
            body > *:not(.print-only) { display: block !important; }
            body * { visibility: hidden !important; }

            #pdf-report-container,
            #pdf-report-container * { visibility: visible !important; }

            #pdf-report-container {
                display: block !important;
                background: white !important;
                position: absolute !important;
                top: 0 !important;
                left: 0 !important;
                width: 100% !important;
                margin: 0 !important;
                padding: 10mm !important;
            }
        }
    `;

    async function sendManualReminder(payment: PaymentWithMember) {
        const member = members.find((m) => m.id === payment.member_id);
        if (!member) {
            toast.error('Cliente no encontrado');
            return;
        }
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. El recordatorio no se pudo enviar.');
            return;
        }

        const expiry = startOfDay(parseISO(payment.expiry_date));
        const diff = differenceInDays(expiry, startOfDay(new Date()));
        const toastId = `wa-reminder-${payment.id}`;
        toast.loading('Enviando recordatorio...', { id: toastId });
        try {
            await sendExpirationMessage(member, payment, diff);
            toast.success('¡Recordatorio enviado con éxito!', { id: toastId });
        } catch {
            toast.error('Error al enviar recordatorio', { id: toastId });
        }
    }
</script>

{@html appPrintStyleOpen + printStyles + styleClose}

<div class="h-full min-h-0 flex flex-col gap-6 animate-in fade-in duration-500 print:block print:h-auto">
    <!-- PrintView (objetivo de exportación PDF / impresión) -->
    <div id="pdf-report-container" class="hidden print:block bg-white text-black w-full absolute top-0 left-0 z-50" style="padding:10mm">
        <div class="flex items-center mb-4 border-b-2 border-black pb-2">
            <div class="w-1/4 flex justify-start">
                <img src={app.logo || '/logo.png'} alt="Logo" class="h-24 w-auto object-contain grayscale" />
            </div>
            <div class="w-1/2 text-center">
                <h1 class="text-3xl font-bold uppercase tracking-wider text-black">{app.appName || 'Gym'}</h1>
                <h2 class="text-xl font-bold text-black mt-2">{getReportTitle()}</h2>
                <p class="text-sm text-black font-medium mt-1">
                    Generado el: {generatedAtLabel()}
                </p>
            </div>
            <div class="w-1/4"></div>
        </div>

        <table class="w-full text-left border-collapse">
            <thead>
                <tr class="border-b-2 border-black">
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Cliente</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Plan</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Fecha</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Vencimiento</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase">Renovación</th>
                    <th class="py-2 px-2 text-sm font-black text-black uppercase text-right">Monto</th>
                </tr>
            </thead>
            <tbody>
                {#each filteredPayments as item, index (item.id)}
                    {@const expiryDate = item.expiry_date ? parseISO(item.expiry_date) : null}
                    {@const nextPayment = expiryDate ? addDays(expiryDate, 1) : null}
                    <tr class="border-b border-gray-300 {index % 2 === 0 ? 'bg-gray-100' : ''}">
                        <td class="py-2 px-2 text-sm font-bold text-black">{item.full_name}</td>
                        <td class="py-2 px-2 text-sm font-medium text-black">{item.plan_name || '-'}</td>
                        <td class="py-2 px-2 text-sm font-medium text-black">{format(parseISO(item.payment_date), 'dd/MM/yyyy')}</td>
                        <td class="py-2 px-2 text-sm font-medium text-red-600">{expiryDate ? format(expiryDate, 'dd/MM/yyyy') : '-'}</td>
                        <td class="py-2 px-2 text-sm font-medium text-black">{nextPayment ? format(nextPayment, 'dd/MM/yyyy') : '-'}</td>
                        <td class="py-2 px-2 text-sm font-black text-black text-right">C$ {item.amount.toFixed(2)}</td>
                    </tr>
                {/each}
            </tbody>
        </table>

        <div class="mt-8 flex justify-end">
            <div class="text-right border-t-2 border-black pt-4 pb-4 pr-6 min-w-[220px]">
                <p class="text-xs font-black text-black uppercase tracking-widest opacity-75">Total Recaudado</p>
                <p class="text-4xl font-black text-black mt-2 leading-none">
                    C$ {totalAmount.toLocaleString('es-NI', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                </p>
            </div>
        </div>
        <div class="mt-12 text-center text-[10px] text-gray-400 uppercase tracking-tighter">*** Fin del Reporte ***</div>
    </div>

    <header class="flex flex-col xl:flex-row gap-3 xl:justify-between items-start xl:items-center shrink-0">
        <div class="flex flex-wrap items-center gap-2 w-full xl:w-auto">
            <!-- Filtro por Plan -->
            <div class="flex bg-slate-800 p-1 rounded-xl border border-slate-700">
                <select
                    value={selectedPlanFilter}
                    onchange={(e) => handlePlanFilterChange((e.currentTarget as HTMLSelectElement).value)}
                    class="bg-transparent text-slate-200 text-xs font-bold px-3 py-2 outline-none cursor-pointer min-w-[150px]"
                >
                    <option value="" class="bg-slate-800 text-slate-400 italic">Todos los planes</option>
                    <option value="Diario" class="bg-slate-800">Diario</option>
                    <option value="Semanal" class="bg-slate-800">Semanal</option>
                    <option value="Quincenal" class="bg-slate-800">Quincenal</option>
                    <option value="Mensual" class="bg-slate-800">Mensual</option>
                </select>
            </div>

            <div class="relative w-full xl:w-auto">
                <div class="flex bg-slate-800 p-1 rounded-xl border border-slate-700 overflow-x-auto max-w-full scrollbar-hide">
                    <button
                        onclick={() => {
                            filterPeriod = 'all';
                            showFiltersPopover = false;
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'all'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">TODOS</button
                    >
                    <button
                        onclick={() => {
                            filterPeriod = 'daily';
                            showFiltersPopover = false;
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'daily'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">HOY</button
                    >
                    <button
                        onclick={() => {
                            filterPeriod = 'weekly';
                            showFiltersPopover = false;
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'weekly'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">SEMANAL</button
                    >
                    <button
                        onclick={() => {
                            filterPeriod = 'biweekly';
                            showFiltersPopover = false;
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'biweekly'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">QUINCENAL</button
                    >
                    <button
                        onclick={() => {
                            if (filterPeriod === 'monthly') {
                                showFiltersPopover = !showFiltersPopover;
                            } else {
                                filterPeriod = 'monthly';
                                showFiltersPopover = true;
                            }
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'monthly'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">MENSUAL</button
                    >
                    <button
                        onclick={() => {
                            if (filterPeriod === 'custom') {
                                showFiltersPopover = !showFiltersPopover;
                            } else {
                                filterPeriod = 'custom';
                                showFiltersPopover = true;
                            }
                        }}
                        class="px-4 py-2 rounded-lg text-xs font-bold transition-all whitespace-nowrap {filterPeriod === 'custom'
                            ? 'bg-indigo-600 text-white shadow-lg'
                            : 'text-slate-400 hover:text-slate-200'}">RANGO</button
                    >
                </div>

                {#if showFiltersPopover && (filterPeriod === 'monthly' || filterPeriod === 'custom')}
                    <div class="absolute top-full right-0 mt-3 z-50 animate-in fade-in zoom-in-95 duration-200 origin-top-right">
                        <div class="bg-slate-800 border border-slate-700 p-3 rounded-xl shadow-xl shadow-black/50 flex items-center gap-3 min-w-max relative">
                            <div class="absolute -top-1.5 right-8 w-3 h-3 bg-slate-800 border-t border-l border-slate-700 transform rotate-45"></div>
                            {#if filterPeriod === 'monthly'}
                                <div class="flex items-center gap-2">
                                    <select
                                        value={selectedMonthYear.year}
                                        onchange={(e) => (selectedMonthYear = { ...selectedMonthYear, year: parseInt((e.currentTarget as HTMLSelectElement).value) })}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md block p-1.5 outline-none"
                                    >
                                        {#each availableYears as year (year)}
                                            <option value={year}>{year}</option>
                                        {/each}
                                    </select>
                                    <select
                                        value={selectedMonthYear.month}
                                        onchange={(e) => (selectedMonthYear = { ...selectedMonthYear, month: parseInt((e.currentTarget as HTMLSelectElement).value) })}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md block p-1.5 outline-none"
                                    >
                                        {#each monthNames as name, i (i)}
                                            <option value={i}>{name}</option>
                                        {/each}
                                    </select>
                                </div>
                            {/if}
                            {#if filterPeriod === 'custom'}
                                <div class="flex items-center gap-2">
                                    <input
                                        type="date"
                                        value={dateRange.start}
                                        oninput={(e) => (dateRange = { ...dateRange, start: (e.currentTarget as HTMLInputElement).value })}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md block p-1.5 outline-none"
                                    />
                                    <span class="text-slate-400">-</span>
                                    <input
                                        type="date"
                                        value={dateRange.end}
                                        oninput={(e) => (dateRange = { ...dateRange, end: (e.currentTarget as HTMLInputElement).value })}
                                        class="bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-md block p-1.5 outline-none"
                                    />
                                </div>
                            {/if}
                            <div class="h-6 w-px bg-slate-700 mx-1"></div>
                            <button
                                onclick={() => (showFiltersPopover = false)}
                                class="p-1.5 hover:bg-slate-700 rounded-full text-slate-400 hover:text-slate-200 transition-colors"
                                aria-label="Cerrar filtros"
                            >
                                <X size={14} />
                            </button>
                        </div>
                    </div>
                {/if}
            </div>

            <button
                onclick={() => app.setWhatsappEnabled(!app.whatsappEnabled)}
                oncontextmenu={(e) => {
                    e.preventDefault();
                    isWhatsappConfigOpen = true;
                }}
                class="p-2.5 rounded-xl border transition-all shadow-lg active:scale-95 flex items-center gap-2 {app.whatsappEnabled
                    ? 'bg-emerald-500/10 border-emerald-500/50 text-emerald-400'
                    : 'bg-slate-800 border-slate-700 text-slate-500'}"
                title={app.whatsappEnabled ? 'WhatsApp Activado (Click derecho para configurar)' : 'WhatsApp Desactivado'}
            >
                <div class="relative">
                    <MessageSquare size={20} />
                    {#if app.whatsappEnabled}
                        <span class="absolute -top-1 -right-1 flex h-3 w-3"
                            ><span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span
                            ><span class="relative inline-flex rounded-full h-3 w-3 bg-emerald-500"></span
                        ></span>
                    {/if}
                </div>
                <div class="flex flex-col items-start leading-none">
                    <span class="text-[10px] uppercase font-black opacity-60">WhatsApp</span>
                    <span class="text-xs font-bold">{app.whatsappEnabled ? 'AUTO ON' : 'OFF'}</span>
                </div>
                <span
                    onclick={(e) => {
                        e.stopPropagation();
                        isWhatsappConfigOpen = true;
                    }}
                    role="button"
                    tabindex={0}
                    class="ml-1 p-1 hover:bg-white/10 rounded-md transition-colors"
                    onkeydown={(e) => {
                        if (e.key === 'Enter') {
                            isWhatsappConfigOpen = true;
                        }
                    }}
                >
                    <Settings size={14} class={app.whatsappEnabled ? 'text-emerald-400/60' : 'text-slate-600'} />
                </span>
            </button>

            <button
                onclick={() => {
                    editingPaymentId = null;
                    isModalOpen = true;
                }}
                class="group relative flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-500 hover:to-violet-500 text-white rounded-xl shadow-lg shadow-indigo-500/30 hover:shadow-indigo-500/50 transition-all duration-300 hover:-translate-y-0.5 active:scale-95 active:translate-y-0 whitespace-nowrap"
            >
                <div class="absolute inset-0 rounded-xl bg-white/20 opacity-0 group-hover:opacity-100 transition-opacity duration-300"></div>
                <Banknote size={20} class="transition-transform duration-700 ease-in-out group-hover:rotate-[360deg]" />
                <span class="font-semibold relative z-10">Registrar Pago</span>
            </button>
        </div>
    </header>

    <!-- Payments Table Section -->
    <div class="bg-slate-900 glossy-card rounded-xl shadow-lg border border-slate-800 flex flex-col flex-1 min-h-0">
        <div class="p-6 border-b border-slate-800 pb-20 sm:pb-6 flex flex-col flex-1 min-h-0">
            <div class="flex flex-col sm:flex-row justify-between items-center gap-4 mb-4 shrink-0">
                <div class="flex items-center gap-3 w-full sm:w-auto overflow-x-auto scrollbar-hide">
                    <h2 class="text-xl font-bold text-white whitespace-nowrap">Historial</h2>
                    <PdfPrintActions onExportPdf={handleExportPDF} targetId="pdf-report-container" />
                    <span
                        class="px-2.5 py-1 rounded-lg text-xs font-bold border {!paginatedData
                            ? 'bg-slate-500/10 text-slate-400 border-slate-500/20'
                            : paginatedData.total <= 10
                              ? 'bg-green-500/10 text-green-400 border-green-500/20'
                              : paginatedData.total <= 30
                                ? 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'
                                : 'bg-red-500/10 text-red-400 border-red-500/20'}"
                    >
                        {paginatedData?.total || 0} {paginatedData?.total === 1 ? 'pago' : 'pagos'}
                    </span>
                </div>

                <div class="relative flex-1 w-full max-w-md">
                    <Search class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" size={18} />
                    <input
                        type="text"
                        placeholder="Buscar pagos por cliente..."
                        class="pl-10 pr-24 py-2 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 w-full transition-all"
                        value={searchTerm}
                        oninput={(e) => (searchTerm = (e.currentTarget as HTMLInputElement).value)}
                        onfocus={() => (isSearchFocused = true)}
                        onblur={() => setTimeout(() => (isSearchFocused = false), 300)}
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

                <div class="flex items-center gap-2 bg-emerald-500/10 px-3 py-1 rounded-lg border border-emerald-500/20 ml-auto sm:ml-0">
                    <DollarSign size={16} class="text-emerald-400" />
                    <span class="text-xs text-emerald-200 font-medium">Total:</span>
                    <span class="text-sm font-bold text-emerald-400">C$ {totalAmount.toFixed(2)}</span>
                </div>
            </div>

            <div class="flex-1 min-h-0 overflow-auto">
                <table class="min-w-full border-separate border-spacing-0">
                        <thead class="bg-slate-900">
                            <tr>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Cliente</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Plan</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Monto</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Fecha Pago</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Peso (lb)</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Vencimiento</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider border-b border-slate-800 sticky top-0 z-10 bg-slate-900">Renovación</th>
                                <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider sticky top-0 right-0 z-30 bg-slate-900 border-b border-l border-slate-800">Acciones</th>
                            </tr>
                        </thead>
                        <tbody class="bg-slate-800">
                            {#if filteredPayments.length === 0}
                                <tr>
                                    <td colspan={8} class="px-6 py-12 text-center text-slate-400">No se encontraron pagos</td>
                                </tr>
                            {:else}
                                {#each filteredPayments as payment (payment.id)}
                                    <tr class="group hover:bg-slate-700/30 transition-colors">
                                        <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200 border-b border-slate-700">{payment.full_name}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400 border-b border-slate-700">{payment.plan_name || '-'}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm font-bold text-emerald-400 border-b border-slate-700">C$ {payment.amount.toFixed(2)}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400 border-b border-slate-700">{formatPaymentDate(payment.payment_date)}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400 border-b border-slate-700">{payment.weight ? `${payment.weight} lb` : '-'}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-indigo-400 font-bold border-b border-slate-700">{formatPaymentDate(payment.expiry_date)}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-rose-400 font-bold border-b border-slate-700">{formatRenewalDate(payment.expiry_date)}</td>
                                        <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-300 sticky right-0 z-10 bg-slate-800 group-hover:bg-slate-700 border-b border-l border-slate-700">
                                            <div class="flex items-center justify-end gap-2">
                                                <button
                                                    onclick={() => handleEdit(payment)}
                                                    class="p-1.5 hover:bg-slate-600 rounded-full text-blue-400 transition-colors"
                                                    title="Actualizar Pago"
                                                >
                                                    <Edit size={16} />
                                                </button>
                                                <button
                                                    onclick={() => handleSilentPrint(payment)}
                                                    class="p-1.5 hover:bg-slate-600 rounded-full text-emerald-400 transition-colors {isSilentPrinting
                                                        ? 'opacity-50 cursor-not-allowed'
                                                        : ''}"
                                                    title="Imprimir Recibo"
                                                    disabled={isSilentPrinting}
                                                >
                                                    <Printer size={16} />
                                                </button>
                                                <button
                                                    onclick={() => sendManualReminder(payment)}
                                                    class="p-1.5 hover:bg-slate-600 rounded-full text-indigo-400 transition-colors {!app.whatsappEnabled
                                                        ? 'opacity-50 cursor-not-allowed'
                                                        : ''}"
                                                    title="Envío Manual de Recordatorio"
                                                    disabled={!app.whatsappEnabled}
                                                >
                                                    <MessageSquare size={16} />
                                                </button>
                                                <button
                                                    onclick={() => handleDelete(payment.id)}
                                                    class="p-1.5 hover:bg-slate-600 rounded-full text-red-400 transition-colors"
                                                    title="Eliminar Pago"
                                                >
                                                    <Trash2 size={16} />
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                {/each}
                            {/if}
                        </tbody>
                    </table>
            </div>
            {#if paginatedData && paginatedData.total_pages > 1}
                <div class="shrink-0 sticky bottom-0 z-10 bg-slate-900/95 backdrop-blur-sm">
                    <Pagination
                        currentPage={currentPage}
                        totalPages={paginatedData.total_pages}
                        totalItems={paginatedData.total}
                        pageSize={pageSize}
                        onPageChange={handlePageChange}
                        onPageSizeChange={handlePageSizeChange}
                        pageSizeOptions={[25, 50, 100, 200]}
                    />
                </div>
            {/if}
        </div>
    </div>

    <!-- Modal for Payments -->
    {#if isModalOpen}
        <div class="fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center z-50 p-4 animate-in fade-in duration-300">
            <div class="payment-modal bg-slate-900 rounded-3xl shadow-2xl w-full max-w-xl max-h-[calc(100vh-2rem)] overflow-y-auto border border-slate-700 animate-in zoom-in-95 duration-200">
                <div class="payment-modal-header flex justify-between items-center border-b border-slate-800">
                    <h3 class="text-xl font-bold text-slate-100">
                        {editingPaymentId ? 'Actualizar Pago' : isRenewal ? 'Renovar Pago' : 'Registrar Pago'}
                    </h3>
                    <button onclick={handleCloseModal} class="text-slate-400 hover:text-slate-200 p-2 hover:bg-slate-800 rounded-full transition-colors">
                        <X size={20} />
                    </button>
                </div>

                <form onsubmit={handleSubmit} class="payment-modal-form">
                    <div>
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1 shadow-sm">Cliente</label>
                        {#if isRenewal || renewalMemberName}
                            <div class="flex items-center gap-3 p-3 bg-indigo-500/10 border border-indigo-500/20 rounded-2xl text-slate-200">
                                <div class="w-10 h-10 bg-indigo-500/20 rounded-xl flex items-center justify-center">
                                    <User size={20} class="text-indigo-400" />
                                </div>
                                <span class="font-bold text-base">
                                    {renewalMemberName || members.find((m) => m.id === newPayment.memberId)?.full_name || 'Seleccionar Cliente'}
                                </span>
                            </div>
                        {:else}
                            <div class="relative" bind:this={memberDropdownEl}>
                                <button
                                    type="button"
                                    onclick={() => {
                                        isMemberDropdownOpen = !isMemberDropdownOpen;
                                        setTimeout(() => document.getElementById('memberSearchInput')?.focus(), 100);
                                    }}
                                    class="w-full flex items-center justify-between p-3 bg-slate-800 border border-slate-700 rounded-2xl text-slate-200 outline-none focus:ring-2 focus:ring-indigo-500/50 transition-all"
                                >
                                    <div class="flex items-center gap-2">
                                        <User size={18} class="text-slate-500" />
                                        <span class={newPayment.memberId ? 'text-slate-100 font-medium' : 'text-slate-500'}>
                                            {newPayment.memberId ? members.find((m) => m.id === newPayment.memberId)?.full_name : 'Seleccionar Cliente'}
                                        </span>
                                    </div>
                                    <ChevronDown
                                        size={18}
                                        class={`text-slate-500 transition-transform duration-300 ${isMemberDropdownOpen ? 'rotate-180' : ''}`}
                                    />
                                </button>

                                {#if isMemberDropdownOpen}
                                    <div class="absolute z-50 mt-2 w-full bg-slate-800 border border-slate-700 rounded-2xl shadow-2xl overflow-hidden animate-in fade-in slide-in-from-top-2 duration-200">
                                        <div class="p-2 bg-slate-900/50">
                                            <div class="relative">
                                                <Search size={16} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                                                <input
                                                    id="memberSearchInput"
                                                    type="text"
                                                    placeholder="Buscar por nombre..."
                                                    value={memberSearchTerm}
                                                    oninput={(e) => (memberSearchTerm = (e.currentTarget as HTMLInputElement).value)}
                                                    class="w-full bg-slate-900 border border-slate-700 text-slate-200 text-sm rounded-xl pl-10 pr-4 py-2.5 outline-none focus:border-indigo-500 transition-colors"
                                                />
                                            </div>
                                        </div>
                                        <div class="pm-member-list max-h-60 overflow-y-auto p-1">
                                            {#if filteredMembers.length > 0}
                                                {#each filteredMembers as member (member.id)}
                                                    <button
                                                        type="button"
                                                        onclick={() => {
                                                            handleInputChange('memberId', member.id);
                                                            isMemberDropdownOpen = false;
                                                            memberSearchTerm = '';
                                                        }}
                                                        class="w-full text-left px-4 py-3 text-sm rounded-xl cursor-pointer transition-colors {newPayment.memberId ===
                                                        member.id
                                                            ? 'bg-indigo-600 text-white'
                                                            : 'hover:bg-slate-700 text-slate-300'}"
                                                    >
                                                        {member.full_name}
                                                    </button>
                                                {/each}
                                            {:else}
                                                <div class="p-4 text-center text-slate-500 text-sm">No hay resultados</div>
                                            {/if}
                                        </div>
                                    </div>
                                {/if}
                            </div>
                        {/if}
                    </div>

                    <div>
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-2">Plan de Entrenamiento</label>
                        <div class="grid grid-cols-2 gap-2">
                            {#each plans as plan (plan.id)}
                                <button
                                    type="button"
                                    onclick={() => handleInputChange('planId', plan.id)}
                                    class="p-3 rounded-2xl text-sm font-bold border transition-all {newPayment.planId === plan.id
                                        ? 'bg-indigo-600 border-indigo-500 text-white shadow-lg shadow-indigo-600/20'
                                        : 'bg-slate-800 border-slate-700 text-slate-400 hover:border-slate-600'}"
                                >
                                    {plan.name}
                                </button>
                            {/each}
                        </div>
                    </div>

                    <div class="grid gap-4" class:grid-cols-3={isSelectedPlanMonthly} class:grid-cols-2={!isSelectedPlanMonthly}>
                        {#if isSelectedPlanMonthly}
                            <div>
                                <label for="paymentMonths" class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Meses</label>
                                <input
                                    id="paymentMonths"
                                    type="number"
                                    name="quantity"
                                    min="1"
                                    step="1"
                                    required
                                    value={newPayment.quantity}
                                    oninput={(e) => handleInputChange('quantity', (e.currentTarget as HTMLInputElement).value)}
                                    class="w-full px-4 py-3 bg-slate-800 border border-slate-700 rounded-2xl text-slate-100 font-bold outline-none focus:ring-2 focus:ring-indigo-500/50 transition-all"
                                />
                            </div>
                        {/if}
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Precio Unitario</label>
                            <div class="relative">
                                <div class="absolute left-4 top-1/2 -translate-y-1/2 text-slate-500">C$</div>
                                <input
                                    type="text"
                                    value={newPayment.planId ? plans.find((p) => p.id === newPayment.planId)?.price.toLocaleString() : '0'}
                                    disabled
                                    class="w-full pl-10 pr-4 py-3 bg-slate-800/50 border border-slate-700 rounded-2xl text-slate-400 font-bold outline-none cursor-not-allowed"
                                />
                            </div>
                        </div>
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Descuento</label>
                            <div class="relative">
                                <div class="absolute left-4 top-1/2 -translate-y-1/2 text-slate-500">C$</div>
                                <input
                                    type="number"
                                    name="discount"
                                    value={newPayment.discount}
                                    oninput={(e) => handleInputChange('discount', (e.currentTarget as HTMLInputElement).value)}
                                    class="w-full pl-10 pr-4 py-3 bg-slate-800 border border-slate-700 rounded-2xl text-rose-400 font-bold outline-none focus:ring-2 focus:ring-rose-500/50 transition-all"
                                />
                            </div>
                        </div>
                    </div>

                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Fecha Pago</label>
                            <DatePicker value={newPayment.date} onChange={(date) => (newPayment = { ...newPayment, date })} required direction="up" />
                        </div>
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Peso (Opcional)</label>
                            <div class="relative">
                                <div class="absolute left-4 top-1/2 -translate-y-1/2 text-slate-500">lb</div>
                                <input
                                    type="number"
                                    name="weight"
                                    placeholder="0.0"
                                    value={newPayment.weight}
                                    oninput={(e) => handleInputChange('weight', (e.currentTarget as HTMLInputElement).value)}
                                    class="w-full pl-10 pr-4 py-3 bg-slate-800 border border-slate-700 rounded-2xl text-slate-100 outline-none focus:ring-2 focus:ring-indigo-500/50 transition-all font-medium"
                                />
                            </div>
                        </div>
                    </div>

                    <div class="grid grid-cols-3 gap-4">
                        <div class="pm-total col-span-2 bg-emerald-500/10 border border-emerald-500/20 rounded-3xl">
                            <div class="flex justify-between items-center">
                                <span class="text-xs font-bold text-emerald-500 uppercase tracking-widest">Total a Pagar</span>
                                <span class="pm-total-amount text-2xl font-black text-emerald-400">C$ {parseFloat(newPayment.amount || '0').toLocaleString()}</span>
                            </div>
                        </div>
                        <div>
                            <!-- svelte-ignore a11y_label_has_associated_control -->
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-1">Vencimiento</label>
                            <div class="pm-expiry bg-slate-800 border border-slate-700 rounded-2xl text-indigo-400 font-bold text-sm h-[46px] flex items-center justify-center text-center leading-tight break-words">
                                {getExpiryDatePreview() || '---'}
                            </div>
                        </div>
                    </div>

                    <button
                        type="submit"
                        disabled={isSubmitting}
                        class="pm-submit w-full py-4 bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-500 hover:to-violet-500 text-white font-black rounded-2xl shadow-xl shadow-indigo-600/30 transition-all active:scale-95 flex items-center justify-center gap-3 {isSubmitting
                            ? 'opacity-50 cursor-not-allowed'
                            : ''}"
                    >
                        {#if isSubmitting}
                            <div class="w-6 h-6 border-4 border-white/30 border-t-white rounded-full animate-spin"></div>
                        {:else}
                            <CreditCard size={20} />
                            <span>{editingPaymentId ? 'GUARDAR CAMBIOS' : 'CONFIRMAR PAGO'}</span>
                        {/if}
                    </button>
                </form>
            </div>
        </div>
    {/if}

    <!-- WhatsApp Config Modal -->
    {#if isWhatsappConfigOpen}
        <div class="fixed inset-0 z-[110] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="absolute inset-0 bg-slate-950/90 backdrop-blur-md" onclick={() => (isWhatsappConfigOpen = false)}></div>
            <div class="bg-slate-900 border border-slate-700 rounded-3xl shadow-2xl p-6 w-full max-w-md relative z-10">
                <div class="flex justify-between items-center mb-6">
                    <h3 class="text-xl font-bold text-white">Configuración WhatsApp</h3>
                    <button onclick={() => (isWhatsappConfigOpen = false)} class="text-slate-400 hover:text-white">
                        <X size={24} />
                    </button>
                </div>
                <div class="space-y-4">
                    <div class="p-4 bg-emerald-500/10 border border-emerald-500/20 rounded-2xl">
                        <div class="flex items-center gap-3 mb-2">
                            <MessageSquare class="text-emerald-400" size={20} />
                            <span class="font-bold text-emerald-400">Estado: {app.whatsappEnabled ? 'Activado' : 'Desactivado'}</span>
                        </div>
                        <p class="text-xs text-emerald-200/70">Configura el envío automático de notificaciones y recibos.</p>
                    </div>

                    <div class="space-y-4">
                        <label class="flex items-center justify-between p-4 bg-slate-800 border border-slate-700 rounded-2xl cursor-pointer">
                            <span class="text-sm font-bold text-white">Confirmación de Pago</span>
                            <input
                                type="checkbox"
                                class="w-5 h-5 accent-emerald-500"
                                checked={app.sendPaymentConfirmation}
                                onchange={(e) => app.setSendPaymentConfirmation((e.currentTarget as HTMLInputElement).checked)}
                            />
                        </label>
                        <label class="flex items-center justify-between p-4 bg-slate-800 border border-slate-700 rounded-2xl cursor-pointer">
                            <span class="text-sm font-bold text-white">Recordatorio de Vencimiento</span>
                            <input
                                type="checkbox"
                                class="w-5 h-5 accent-emerald-500"
                                checked={app.sendExpirationReminder}
                                onchange={(e) => app.setSendExpirationReminder((e.currentTarget as HTMLInputElement).checked)}
                            />
                        </label>
                    </div>

                    <button onclick={() => (isWhatsappConfigOpen = false)} class="w-full py-4 bg-emerald-600 text-white font-black rounded-2xl shadow-lg mt-4">
                        GUARDAR CONFIGURACIÓN
                    </button>
                </div>
            </div>
        </div>
    {/if}

    <!-- Delete Confirmation -->
    {#if deleteConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="absolute inset-0 bg-black/80 backdrop-blur-sm" onclick={() => (deleteConfirm = { isOpen: false, paymentId: null })}></div>
            <div class="bg-slate-900 border border-slate-700 rounded-3xl p-8 max-w-sm w-full relative z-10 text-center animate-in zoom-in-95">
                <div class="w-20 h-20 bg-rose-500/10 rounded-full flex items-center justify-center mx-auto mb-6 border border-rose-500/20">
                    <AlertTriangle class="text-rose-500" size={40} />
                </div>
                <h3 class="text-2xl font-black text-white mb-2 uppercase tracking-tight">¿Eliminar Pago?</h3>
                <p class="text-slate-400 mb-8">Esta acción es permanente y afectará los reportes financieros.</p>
                <div class="flex gap-3">
                    <button
                        onclick={() => (deleteConfirm = { isOpen: false, paymentId: null })}
                        class="flex-1 py-3 bg-slate-800 text-slate-300 font-bold rounded-2xl"
                    >
                        No, Cancelar
                    </button>
                    <button onclick={handleConfirmDelete} class="flex-1 py-3 bg-rose-600 text-white font-bold rounded-2xl shadow-lg shadow-rose-600/30">
                        Sí, Eliminar
                    </button>
                </div>
            </div>
        </div>
    {/if}

    <!-- Hidden Receipt for Image Generation -->
    {#if hiddenReceiptData}
        <div id="hidden-receipt-container" class="fixed left-[-9999px] top-[-9999px]">
            <div bind:this={hiddenReceiptEl} id="receipt-to-capture" class="bg-white shadow-2xl rounded-sm">
                <Receipt logo={hiddenReceiptData.logo} settings={hiddenReceiptData.settings} data={hiddenReceiptData.data} />
            </div>
        </div>
    {/if}

    <!-- Vista Previa del Recibo -->
    {#if printPayment}
        <div class="fixed inset-0 z-[100] bg-slate-950/90 backdrop-blur-md flex items-center justify-center p-4 animate-in fade-in duration-300 print:hidden">
            <div
                class="bg-slate-900 border border-slate-700/50 rounded-[2.5rem] shadow-[0_0_50px_rgba(0,0,0,0.5)] w-full max-w-lg overflow-hidden flex flex-col max-h-[90vh] animate-in zoom-in-95 duration-200"
            >
                <!-- Header elegante -->
                <div class="p-6 border-b border-slate-800 flex justify-between items-center bg-slate-900/50 backdrop-blur-sm">
                    <div class="flex items-center gap-3">
                        <div class="p-2 bg-indigo-500/20 text-indigo-400 rounded-xl">
                            <CreditCard size={20} />
                        </div>
                        <h3 class="text-xl font-black text-white tracking-tight uppercase">Vista Previa</h3>
                    </div>
                    <button
                        onclick={() => (printPayment = null)}
                        class="p-2 text-slate-500 hover:text-white hover:bg-slate-800 rounded-full transition-all"
                        title="Volver"
                    >
                        <X size={24} />
                    </button>
                </div>

                <!-- Content Area with Receipt (Para visualización) -->
                <div class="flex-1 overflow-y-auto p-8 bg-slate-950/30 flex justify-center items-start scrollbar-hide">
                    <div class="transform origin-top transition-all duration-300">
                        <div>
                            <!-- Contenedor visible para vista previa -->
                            <div id="receipt-preview-container" class="bg-white shadow-2xl rounded-sm">
                                <Receipt logo={app.logo} settings={app.receiptSettings} data={mapPaymentToReceipt(printPayment)} />
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Bottom Actions -->
                <div class="p-8 bg-slate-900/80 border-t border-slate-800/50 backdrop-blur-md flex gap-4">
                    <button
                        onclick={() => (printPayment = null)}
                        class="flex-1 py-4 bg-slate-800 hover:bg-slate-700 text-slate-200 font-black rounded-2xl transition-all flex items-center justify-center gap-2 border border-slate-700 active:scale-95"
                    >
                        <ChevronDown class="rotate-90" size={18} />
                        VOLVER
                    </button>

                    <button
                        onclick={printReceiptPreview}
                        class="flex-1 py-4 bg-indigo-600 hover:bg-indigo-700 text-white font-black rounded-2xl flex items-center justify-center gap-2 transition-all shadow-lg shadow-indigo-600/30 active:scale-95 group"
                    >
                        <Printer size={18} class="group-hover:scale-110 transition-transform" />
                        IMPRIMIR
                    </button>
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .payment-modal {
        padding: 1.5rem;
    }

    .payment-modal-header {
        margin-bottom: 1.5rem;
        padding-bottom: 0.5rem;
    }

    .payment-modal-form {
        display: flex;
        flex-direction: column;
        gap: 0.875rem;
    }

    .pm-total {
        padding: 0.875rem 1rem;
    }

    /* Pantallas bajas (1366x768 y similares): compactar para evitar scroll */
    @media (max-height: 820px) {
        .payment-modal {
            padding: 1rem 1.25rem;
        }

        .payment-modal-header {
            margin-bottom: 0.75rem;
            padding-bottom: 0.375rem;
        }

        .payment-modal-header h3 {
            font-size: 1.0625rem;
            line-height: 1.3;
        }

        .payment-modal-form {
            gap: 0.5rem;
        }

        .payment-modal-form label {
            font-size: 0.625rem;
            letter-spacing: 0.08em;
            margin-bottom: 0.125rem;
        }

        .payment-modal-form input[type='text'],
        .payment-modal-form input[type='number'] {
            padding-top: 0.5rem;
            padding-bottom: 0.5rem;
            border-radius: 0.875rem;
            font-size: 0.875rem;
        }

        .payment-modal-form button[type='button'] {
            padding-top: 0.5rem;
            padding-bottom: 0.5rem;
        }

        .pm-total {
            padding: 0.5rem 0.875rem;
            border-radius: 1.25rem;
        }

        .pm-total-amount {
            font-size: 1.25rem;
        }

        .pm-expiry {
            height: 38px;
            border-radius: 0.875rem;
            font-size: 0.75rem;
        }

        .pm-submit {
            padding-top: 0.625rem;
            padding-bottom: 0.625rem;
        }

        .pm-member-list {
            max-height: 10rem;
        }
    }
</style>
