<script lang="ts">
    import {
        ShoppingCart,
        Search,
        Plus,
        Minus,
        Trash2,
        CreditCard,
        Package,
        Barcode,
        X,
        CheckCircle2,
        RotateCcw,
        Printer,
        History,
        AlertTriangle,
        DollarSign,
        LayoutGrid,
        Calendar,
        ChevronDown,
        Eye,
        User
    } from 'lucide-svelte';
    import { SaleService, ProductService, MemberService, PrinterService } from '../../bindings/gympro';
    import { app } from '../lib/app-store.svelte';
    import type { ReceiptSettings } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import { toast } from 'svelte-sonner';
    import { untrack } from 'svelte';
    import {
        format,
        startOfDay,
        endOfDay,
        startOfWeek,
        endOfWeek,
        startOfMonth,
        endOfMonth
    } from 'date-fns';
    import { es } from 'date-fns/locale';
    import type { Product, SaleDetails, MemberListItem } from '../lib/types';

    // Interfaces (compartidas en teoría con InventoryPage)
    interface CartItem extends Product {
        quantity: number;
    }

    interface ReceiptItem {
        quantity: number;
        description: string;
        unitPrice: number;
        total: number;
    }

    interface ReceiptData {
        id: string;
        date: string;
        amount: number;
        discount: number;
        items: ReceiptItem[];
    }

    type PaymentMethod = 'cash' | 'card' | 'transfer' | 'credit';
    type DateFilter = 'today' | 'week' | 'month' | 'custom';
    type ActiveTab = 'pos' | 'history';

    // State
    let products = $state<Product[]>([]);
    let cart = $state<CartItem[]>([]);
    let searchTerm = $state('');
    let discount = $state('');
    let paymentMethod = $state<PaymentMethod>('cash');
    let creditValue = $state(15);
    let creditUnit = $state<'days' | 'months'>('days');
    let isCreditPopoverOpen = $state(false);
    let members = $state<MemberListItem[]>([]);
    let selectedMemberId = $state('');
    let memberSearchTerm = $state('');
    let isMemberDropdownOpen = $state(false);
    let loading = $state(false);
    let saleComplete = $state(false);
    let lastSaleId = $state<string | null>(null);
    let lastSaleData = $state<ReceiptData | null>(null);
    let showPrintPreview = $state(false);

    // History State
    let activeTab = $state<ActiveTab>('pos');
    let dateFilter = $state<DateFilter>('today');
    let customDateRange = $state<{ start: string; end: string }>({
        start: new Date().toISOString().split('T')[0],
        end: new Date().toISOString().split('T')[0]
    });
    let isDateRangePopoverOpen = $state(false);
    let selectedSale = $state<SaleDetails | null>(null);
    let showSaleDetails = $state(false);

    // Existing History Modal State (to be refactored)
    let salesHistory = $state<SaleDetails[]>([]);
    let loadingHistory = $state(false);
    let deleteConfirm = $state<{ isOpen: boolean; saleId: string | null }>({
        isOpen: false,
        saleId: null
    });
    let clearCartConfirm = $state(false);

    let isSilentPrinting = $state(false);

    // Scanner Ref
    let searchInput: HTMLInputElement | undefined = $state();

    // Métodos de pago mostrados en el POS
    const paymentMethods: { id: 'cash' | 'credit'; icon: typeof DollarSign; label: string }[] = [
        { id: 'cash', icon: DollarSign, label: 'Contado' },
        { id: 'credit', icon: Calendar, label: 'Crédito' }
    ];

    const mesesES = [
        "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
        "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"
    ];
    const mES = ["Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"];

    // Local helpers (no había componentes/utilidades equivalentes en el destino)
    function parseSaleDate(value: string | null | undefined): Date | null {
        if (!value) return null;
        const d = new Date(value);
        return isNaN(d.getTime()) ? null : d;
    }

    // Encabezado del detalle de venta: DD/MesYYYY hh:MM AM/PM (nombre de mes completo)
    function formatSaleDateFull(value: string | null | undefined): string {
        const d = parseSaleDate(value);
        if (!d) return '-';
        const h = d.getHours();
        const m = d.getMinutes().toString().padStart(2, '0');
        const ampm = h >= 12 ? 'PM' : 'AM';
        const h12 = (h % 12 || 12).toString().padStart(2, '0');
        return `${d.getDate().toString().padStart(2, '0')}/${mesesES[d.getMonth()]}/${d.getFullYear()} ${h12}:${m} ${ampm}`;
    }

    // Fila del historial (escritorio): DD/Mmm HH:MM (mes abreviado, 24 h)
    function formatSaleDateShort(value: string | null | undefined): string {
        const d = parseSaleDate(value);
        if (!d) return '-';
        return `${d.getDate().toString().padStart(2, '0')}/${mES[d.getMonth()]} ${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`;
    }

    // Fecha del recibo (equivalente al bloque inline de Receipt.tsx)
    function formatReceiptDate(value: string): string {
        try {
            const d = new Date(value);
            const dia = d.getDate().toString().padStart(2, '0');
            const mes = mesesES[d.getMonth()];
            const anio = d.getFullYear();
            const horas = d.getHours();
            const minutos = d.getMinutes().toString().padStart(2, '0');
            const ampm = horas >= 12 ? 'PM' : 'AM';
            const horas12 = (horas % 12 || 12).toString().padStart(2, '0');
            return `${dia}/${mes}/${anio} ${horas12}:${minutos} ${ampm}`;
        } catch {
            return "FECHA DE EMISIÓN";
        }
    }

    // Acción de portal: mueve el nodo a document.body (equivale a createPortal de React)
    function toBody(node: HTMLElement) {
        document.body.appendChild(node);
        return {
            destroy() {
                node.parentNode?.removeChild(node);
            }
        };
    }

    // Acción de autofoco para inputs que se montan al abrir un desplegable
    function focusOnMount(node: HTMLInputElement) {
        node.focus();
    }

    // Initial Fetch (depende de refreshTrigger)
    $effect(() => {
        const trigger = app.refreshTrigger;
        void trigger;
        untrack(() => {
            fetchProducts();
            fetchMembers();
        });
    });

    // Keyboard Shortcuts & Focus
    $effect(() => {
        void cart.length;
        void loading;
        void searchInput;

        const handleGlobalKeyDown = (e: KeyboardEvent) => {
            if (e.key === 'F1') {
                e.preventDefault();
                searchInput?.focus();
            }
            if (e.ctrlKey && e.key === 'Enter' && cart.length > 0 && !loading) {
                e.preventDefault();
                handleProcessSale(false);
            }
        };

        window.addEventListener('keydown', handleGlobalKeyDown);

        // Auto-focus search on load for immediate scanning
        if (searchInput) {
            searchInput.focus();
        }

        return () => window.removeEventListener('keydown', handleGlobalKeyDown);
    });

    // Fetch history when tab or filter changes
    $effect(() => {
        void activeTab;
        void dateFilter;
        if (activeTab === 'history') {
            untrack(() => fetchSalesHistory());
        }
    });

    async function fetchMembers() {
        try {
            members = (await MemberService.GetMembers()) ?? [];
        } catch (error) {
            console.error("Error fetching members:", error);
        }
    }

    async function fetchSalesHistory() {
        loadingHistory = true;
        try {
            let start: Date;
            let end: Date;
            const now = new Date();

            switch (dateFilter) {
                case 'today':
                    start = startOfDay(now);
                    end = endOfDay(now);
                    break;
                case 'week':
                    start = startOfWeek(now, { weekStartsOn: 1 });
                    end = endOfWeek(now, { weekStartsOn: 1 });
                    break;
                case 'month':
                    start = startOfMonth(now);
                    end = endOfMonth(now);
                    break;
                case 'custom':
                    start = startOfDay(new Date(customDateRange.start));
                    end = endOfDay(new Date(customDateRange.end));
                    break;
                default:
                    start = startOfDay(now);
                    end = endOfDay(now);
            }

            salesHistory = (await SaleService.GetSales(start.toISOString(), end.toISOString())) ?? [];
        } catch (error) {
            console.error("Error fetching sales history:", error);
        } finally {
            loadingHistory = false;
        }
    }

    function handleDeleteSale(saleId: string) {
        deleteConfirm = {
            isOpen: true,
            saleId
        };
    }

    async function handleConfirmDeleteSale() {
        if (!deleteConfirm.saleId) return;

        try {
            await SaleService.DeleteSale(deleteConfirm.saleId);
            // Refresh history
            fetchSalesHistory();
            // Refresh products to ensure stock is updated
            fetchProducts();
            deleteConfirm = { isOpen: false, saleId: null };
        } catch (error) {
            console.error("Error deleting sale:", error);
            toast.error("Error al eliminar la venta. Inténtalo de nuevo.");
        }
    }

    function handleViewSale(saleDetails: SaleDetails) {
        selectedSale = saleDetails;
        showSaleDetails = true;
    }

    function handleReprint(saleDetails: SaleDetails) {
        const receiptData: ReceiptData = {
            id: saleDetails.sale.id,
            date: saleDetails.sale.date ?? '',
            amount: saleDetails.sale.total_amount,
            discount: saleDetails.sale.discount || 0,
            items: (saleDetails.items ?? []).map((item) => ({
                quantity: item.quantity,
                description: item.product_name,
                unitPrice: item.unit_price,
                total: item.subtotal
            }))
        };

        // Use silent print if default printer is set
        if (app.defaultPrinter) {
            handleSilentPrint(receiptData);
        } else {
            lastSaleData = receiptData;
            showPrintPreview = true;
        }
    }

    async function fetchProducts() {
        loading = true;
        try {
            products = (await ProductService.GetProducts()) ?? [];
        } catch (error) {
            console.warn('Backend not ready, using mock data', error);
            if (products.length === 0) {
                products = [];
            }
        } finally {
            loading = false;
        }
    }

    async function handleSilentPrint(receiptData: ReceiptData) {
        if (!app.defaultPrinter) {
            lastSaleData = receiptData;
            showPrintPreview = true;
            return;
        }

        isSilentPrinting = true;

        const toastId = toast.loading("Generando recibo...");

        try {
            const currentLogo = app.logo;
            const currentSettings = app.receiptSettings;

            // Convert logo to base64
            let logoData: string | null = null;
            if (currentLogo) {
                try {
                    if (currentLogo.startsWith('file://') || currentLogo.includes('\\') || currentLogo.includes('/')) {
                        logoData = await PrinterService.ReadFileAsBase64(currentLogo);
                    } else {
                        logoData = currentLogo;
                    }
                } catch (e) {
                    console.warn('Failed to convert logo to base64:', e);
                    logoData = currentLogo;
                }
            }

            // Generate ESC/POS receipt HTML
            const receiptHTML = generateSalesReceiptHTML({
                logo: logoData,
                settings: currentSettings,
                data: receiptData
            });

            // Send to native ESC/POS printing (impresión térmica: Fase 8)
            await PrinterService.PrintReceiptHTML(receiptHTML, app.defaultPrinter);

            toast.success("Recibo impreso correctamente", { id: toastId });

            setTimeout(() => {
                showPrintPreview = false;
                lastSaleData = null;
                isSilentPrinting = false;
            }, 300);

        } catch (error) {
            console.error('Silent print error:', error);
            toast.error("Error en la impresión: " + errMessage(error), { id: toastId });
            isSilentPrinting = false;
        }
    }

    // Helper function to generate sales receipt HTML (matches Receipt layout)
    function generateSalesReceiptHTML({ logo, settings, data }: {
        logo: string | null;
        settings: ReceiptSettings;
        data: ReceiptData;
    }): string {
        const gymName = settings.gymName || "MALPAISILLO GYM";
        const address = settings.address || "Ferreteria Narvaez 2C. al Oeste.";
        const phone = settings.phone || "Tel.: 8624 - 2306";
        const headerText = settings.headerText || "RECIBO";
        const footerText = settings.footerText || "¡GRACIAS POR TU PREFERENCIA!";
        const logoSrc = logo || "/logo.png";

        let dateStr = "FECHA DE EMISIÓN";
        try {
            const d = new Date(data.date);
            const dia = d.getDate().toString().padStart(2, '0');
            const mes = mesesES[d.getMonth()];
            const anio = d.getFullYear();
            const horas = d.getHours();
            const minutos = d.getMinutes().toString().padStart(2, '0');
            const ampm = horas >= 12 ? 'PM' : 'AM';
            const horas12 = (horas % 12 || 12).toString().padStart(2, '0');

            dateStr = `${dia}/${mes}/${anio} ${horas12}:${minutos} ${ampm}`;
        } catch { }

        // Items table
        const itemsRows = (data.items || []).map((item) => `
            <tr>
                <td style="padding: 0.5rem; vertical-align: top;">${item.quantity}</td>
                <td style="padding: 0.5rem; vertical-align: top;">${item.description}</td>
                <td style="padding: 0.5rem; text-align: right; vertical-align: top;">C$ ${item.total.toFixed(2)}</td>
            </tr>
        `).join('');

        const itemsHTML = `
          <table style="width: 100%; text-align: left; margin-bottom: 0.5rem; font-size: 26px; font-weight: 1000; border-collapse: collapse;">
            <thead>
              <tr style="border-bottom: 3px dashed black;">
                <th style="padding: 0.5rem;">Cant</th>
                <th style="padding: 0.5rem;">Desc</th>
                <th style="padding: 0.5rem; text-align: right;">Total</th>
              </tr>
            </thead>
            <tbody>${itemsRows}</tbody>
          </table>
        `;

        const discountHTML = data.discount > 0 ? `
        <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.25rem 0; color: #dc2626;">
          <span>Descuento:</span>
          <span>- C$ ${(data.discount || 0).toFixed(2)}</span>
        </div>
        ` : '';

        const footerLines = address.split(/[|\n]/).map((line) =>
            `<p style="font-size: 26px; font-weight: 1000; line-height: 1.25;">${line.trim()}</p>`
        ).join('\n');

        const footerTextLines = footerText.split(/[|\n]/).map((line) =>
            `<p style="font-size: 44px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em;">${line.trim()}</p>`
        ).join('\n');

        return `<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=550, initial-scale=1.0">
    <!--receipt_data:${JSON.stringify({ logo: logo || '', settings, data })}-->
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: 'Inter', 'system-ui', 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
            line-height: 1.2;
            background: white;
            color: black;
            width: 550px;
        }
        .receipt-container {
            width: 550px;
            margin: 0 auto;
            padding: 16px;
            background: white;
            color: black;
        }
        img { max-width: 100%; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 0.5rem; text-align: left; }
    </style>
</head>
<body>
    <div class="receipt-container" style="width: 550px; margin: 0 auto; padding: 16px; background: white; color: black; font-family: 'Inter', system-ui, sans-serif; line-height: 1.2;">
        <div style="display: flex; justify-content: center; margin-bottom: 1.5rem;">
            <img src="${logoSrc}" alt="Logo Gym" style="filter: grayscale(100%); object-fit: contain; max-height: 250px; width: auto;" />
        </div>

        <div style="text-align: center; margin-bottom: 0.5rem;">
            <h1 style="font-size: 84px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em; line-height: 0.8; margin-bottom: 2rem;">${gymName}</h1>
            <div style="border-top: 8px solid black; border-bottom: 8px solid black; display: flex; align-items: center; justify-content: center; padding-top: 0.25rem; padding-bottom: 1rem; margin-top: 1.5rem; margin-bottom: 1.5rem; overflow: visible;">
                <p style="font-size: 36px; font-weight: 1000; text-transform: uppercase; letter-spacing: -0.05em; line-height: 1.25; margin: 0; padding: 0; text-align: center;">${headerText} #${data.id.slice(0, 8).toUpperCase()}</p>
            </div>
            <div style="display: flex; justify-content: center; padding: 0.25rem 0;">
                <p style="font-size: 28px; font-weight: 1000; letter-spacing: -0.025em; margin-bottom: 1rem; text-align: center; line-height: 1; text-transform: uppercase;">${dateStr}</p>
            </div>
        </div>

        <div style="margin-bottom: 0.5rem; padding-left: 0.25rem; padding-right: 0.25rem;">
            ${itemsHTML}
        </div>

        <div style="border-top: 3.5px dotted black; margin-top: 0.5rem; margin-bottom: 0.5rem; margin-left: 0.25rem; margin-right: 0.25rem;"></div>

        <div style="padding-left: 0.25rem; padding-right: 0.25rem;">
            <div style="display: flex; justify-content: space-between; align-items: center; padding: 0.25rem 0; font-size: 26px; font-weight: 1000;">
                <span>Subtotal:</span>
                <span>C$ ${(data.amount + (data.discount || 0)).toFixed(2)}</span>
            </div>
            ${discountHTML}
            <div style="border-top: 5px double black; margin-top: 0.75rem;"></div>
            <div style="display: flex; justify-content: space-between; align-items: center; font-size: 52px; font-weight: 1000; padding: 0.75rem 0; letter-spacing: -0.05em; line-height: 1;">
                <span>TOTAL:</span>
                <span>C$ ${data.amount.toFixed(2)}</span>
            </div>
        </div>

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

    // Cart Logic
    function addToCart(product: Product) {
        if (product.stock <= 0) {
            toast.error('Producto sin stock disponible');
            return;
        }

        const existing = cart.find((item) => item.id === product.id);
        if (existing) {
            if (existing.quantity >= product.stock) {
                toast.error('No hay suficiente stock disponible');
                return;
            }
            cart = cart.map((item) =>
                item.id === product.id ? { ...item, quantity: item.quantity + 1 } : item
            );
        } else {
            cart = [...cart, { ...product, quantity: 1 }];
        }
        searchTerm = ''; // Clear search after adding
        if (searchInput) searchInput.focus(); // Keep focus for next scan
    }

    function removeFromCart(productId: string) {
        cart = cart.filter((item) => item.id !== productId);
    }

    function updateQuantity(productId: string, delta: number) {
        cart = cart.map((item) => {
            if (item.id === productId) {
                const newQuantity = Math.max(1, item.quantity + delta);
                if (newQuantity > item.stock) {
                    toast.error('No hay suficiente stock disponible');
                    return item;
                }
                return { ...item, quantity: newQuantity };
            }
            return item;
        });
    }

    function clearCart() {
        clearCartConfirm = true;
    }

    function handleConfirmClearCart() {
        cart = [];
        clearCartConfirm = false;
    }

    async function handleProcessSale(shouldPrint = false) {
        if (cart.length === 0 || loading) return;

        if (paymentMethod === 'credit' && !selectedMemberId) {
            toast.error('Debes seleccionar un cliente para ventas al crédito');
            return;
        }

        loading = true;
        // Calculate totals and prepare receipt data immediately
        const subtotalNow = cart.reduce((sum, item) => sum + (item.price * item.quantity), 0);
        const discountValue = parseInt(discount) || 0;
        const totalAmount = Math.max(0, subtotalNow - discountValue);

        let dueDate: string | null = null;
        if (paymentMethod === 'credit') {
            const date = new Date();
            if (creditUnit === 'days') {
                date.setDate(date.getDate() + (creditValue - 1));
            } else {
                date.setMonth(date.getMonth() + creditValue);
                date.setDate(date.getDate() - 1);
            }
            dueDate = date.toISOString();
        }

        try {
            // Prepare sale data for backend
            const saleItems = cart.map((item) => ({
                product_id: item.id,
                quantity: item.quantity,
                price_at_sale: item.price
            }));

            // Call backend with correct structure (transacción única; el stock se descuenta en Go)
            const result = await SaleService.ProcessSale({
                items: saleItems,
                discount: discountValue,
                payment_method: paymentMethod,
                user_id: null,
                member_id: selectedMemberId || null,
                due_date: dueDate
            });

            // Success handling
            saleComplete = true;
            toast.success('¡Venta realizada con éxito!');

            // Update receipt data with real ID and Date from backend
            const finalReceiptData: ReceiptData = {
                id: result.id,
                date: result.date || new Date().toISOString(),
                amount: result.total_amount,
                discount: result.discount || 0,
                items: cart.map((item) => ({
                    quantity: item.quantity,
                    description: item.name,
                    unitPrice: item.price,
                    total: item.price * item.quantity
                }))
            };

            lastSaleId = result.id;
            lastSaleData = finalReceiptData;

            if (shouldPrint) {
                // Use silent print if default printer is set
                if (app.defaultPrinter) {
                    handleSilentPrint(finalReceiptData);
                } else {
                    showPrintPreview = true;
                }
            }

            cart = [];
            selectedMemberId = '';
            memberSearchTerm = '';
            discount = '0';
            paymentMethod = 'cash';
            fetchProducts(); // Refresh stock
            app.triggerRefresh();

            // Reset success message after 3 seconds
            setTimeout(() => {
                saleComplete = false;
                lastSaleId = null;
                lastSaleData = null;
                showPrintPreview = false;
                searchInput?.focus();
            }, 3000);

        } catch (error) {
            console.error('Error processing sale:', error);
            toast.error(`Error al procesar la venta: ${typeof error === 'string' ? error : errMessage(error) || 'Error desconocido'}`);
        } finally {
            loading = false;
        }
    }

    // Scanner / Search Logic
    function handleSearch(value: string) {
        searchTerm = value;

        // Auto-add if exact barcode match
        if (value.length >= 3) {
            const exactMatch = products.find((p) => p.barcode === value);
            if (exactMatch) {
                addToCart(exactMatch);
                searchTerm = ''; // Instant clear for next scan
            }
        }
    }

    function handleKeyDown(e: KeyboardEvent) {
        if (e.key === 'Enter') {
            // Prevent form submission if any
            e.preventDefault();

            // If scanner sends Enter, we can check for match again
            const exactMatch = products.find((p) => p.barcode === searchTerm);
            if (exactMatch) {
                addToCart(exactMatch);
                searchTerm = ''; // Instant clear
            }
        }
    }

    // Filter Logic for display
    const filteredProducts = $derived(
        products.filter((product) => {
            const matchesSearch =
                product.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
                (product.barcode?.includes(searchTerm) ?? false);
            return matchesSearch;
        })
    );

    // Totals
    const subtotal = $derived(cart.reduce((sum, item) => sum + (item.price * item.quantity), 0));
    const discountValue = $derived(parseInt(discount) || 0);
    const total = $derived(Math.max(0, subtotal - discountValue));

    const filteredMembers = $derived(
        members.filter((m) => m.full_name.toLowerCase().includes(memberSearchTerm.toLowerCase()))
    );

    // Etiqueta legible del método de pago (detalle de venta)
    function paymentLabel(method: string | null): string {
        return method === 'card' ? 'Tarjeta' : method === 'transfer' ? 'Transferencia' : method === 'credit' ? 'Crédito' : 'Efectivo';
    }

    function statusLabel(status: string | null): string {
        return status === 'completed' ? 'Completada' : status === 'pending' ? 'Pendiente' : status === 'pending_payment' ? 'Pago Pendiente' : (status ?? '');
    }

    function statusClass(status: string | null): string {
        return status === 'completed'
            ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
            : 'bg-amber-500/10 text-amber-400 border-amber-500/20';
    }
</script>

<div class="h-full flex flex-col overflow-hidden animate-in fade-in duration-500 relative bg-slate-950">
    <!-- Print Preview Modal -->
    {#if showPrintPreview && lastSaleData}
        {@const data = lastSaleData}
        <div class="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50 p-4 no-print">
            <div class="bg-slate-900 p-0 rounded-2xl shadow-lg border border-slate-700 max-h-[90vh] overflow-y-auto flex flex-col">
                <div class="flex justify-center items-center p-5 pb-3 border-b border-slate-800 relative">
                    <h3 class="text-xl font-bold text-slate-100">Vista Previa del Recibo</h3>
                    <button
                        type="button"
                        onclick={() => {
                            showPrintPreview = false;
                            lastSaleData = null;
                        }}
                        class="text-slate-400 hover:text-slate-200 p-2 hover:bg-slate-800 rounded-full transition-colors absolute right-4"
                        title="Cerrar modal"
                    >
                        <X size={20} />
                    </button>
                </div>
                <div class="flex justify-end gap-2 p-5 pt-3 border-b border-slate-800">
                    <button
                        type="button"
                        onclick={() => {
                            showPrintPreview = false;
                            lastSaleData = null;
                        }}
                        class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg transition-colors font-medium text-sm"
                    >
                        Cerrar
                    </button>
                    <button
                        type="button"
                        onclick={() => window.print()}
                        class="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg transition-colors font-bold shadow-lg shadow-indigo-500/20 text-sm"
                    >
                        <Printer size={16} />
                        Imprimir
                    </button>
                </div>

                <div class="bg-slate-800 p-4 rounded-xl flex justify-start items-start mb-4 mt-4 mx-4 overflow-auto max-h-[75vh] custom-scrollbar">
                    <!-- Recibo a tamaño natural: el contenedor permite scroll para verlo completo -->
                    <div class="w-full" style="max-width: 550px; margin: 0 auto;">
                        {@render receiptView(data)}
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Sale Details Modal -->
    {#if showSaleDetails && selectedSale}
        {@const sale = selectedSale.sale}
        <div class="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-[60] p-4 backdrop-blur-sm animate-in fade-in duration-200">
            <div class="bg-slate-900 w-full max-w-2xl rounded-2xl shadow-2xl border border-slate-700 overflow-hidden flex flex-col max-h-[90vh]">
                <!-- Header -->
                <div class="p-6 border-b border-slate-800 bg-slate-950/50 flex justify-between items-start">
                    <div>
                        <h2 class="text-2xl font-black text-white tracking-tight flex items-center gap-3">
                            <Package class="text-emerald-500" size={24} />
                            Detalle de Venta
                        </h2>
                        <div class="flex gap-4 mt-2 text-sm text-slate-400 font-mono">
                            <span class="bg-slate-800 px-2 py-1 rounded border border-slate-700">
                                #{sale.id.substring(0, 8)}
                            </span>
                            <span class="flex items-center gap-1">
                                <Calendar size={14} />
                                {formatSaleDateFull(sale.date)}
                            </span>
                        </div>
                    </div>
                    <button
                        type="button"
                        onclick={() => (showSaleDetails = false)}
                        class="p-2 hover:bg-slate-800 rounded-lg text-slate-400 hover:text-white transition-colors"
                        title="Cerrar detalles"
                    >
                        <X size={20} />
                    </button>
                </div>

                <!-- Content -->
                <div class="flex-1 overflow-y-auto p-6">
                    <!-- Items Table -->
                    <div class="bg-slate-800/50 rounded-xl border border-slate-700 overflow-hidden mb-6">
                        <table class="w-full text-sm">
                            <thead>
                                <tr class="bg-slate-800 text-slate-400 border-b border-slate-700">
                                    <th class="px-4 py-3 text-left font-medium">Producto</th>
                                    <th class="px-4 py-3 text-center font-medium">Cant.</th>
                                    <th class="px-4 py-3 text-right font-medium">Precio Unit.</th>
                                    <th class="px-4 py-3 text-right font-medium">Subtotal</th>
                                </tr>
                            </thead>
                            <tbody class="divide-y divide-slate-700/50">
                                {#each selectedSale.items as item (item.id)}
                                    <tr class="text-slate-200 hover:bg-slate-800/50 transition-colors">
                                        <td class="px-4 py-3">
                                            <div class="flex items-center gap-3">
                                                <div class="h-10 w-10 bg-slate-700 rounded-lg flex items-center justify-center overflow-hidden shrink-0">
                                                    {#if item.image_url}
                                                        <img src={item.image_url} alt="" class="h-full w-full object-cover" />
                                                    {:else}
                                                        <Package size={16} class="text-slate-500" />
                                                    {/if}
                                                </div>
                                                <span class="font-medium">{item.product_name}</span>
                                            </div>
                                        </td>
                                        <td class="px-4 py-3 text-center font-mono">{item.quantity}</td>
                                        <td class="px-4 py-3 text-right font-mono text-slate-400">${item.unit_price.toFixed(2)}</td>
                                        <td class="px-4 py-3 text-right font-mono font-bold text-emerald-400">${item.subtotal.toFixed(2)}</td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>

                    <!-- Summary & Info -->
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                        <div class="space-y-4">
                            <div class="bg-slate-800/30 p-4 rounded-xl border border-slate-700/50">
                                <h4 class="text-xs font-bold text-slate-500 uppercase tracking-wider mb-3">Información Adicional</h4>
                                <div class="space-y-2 text-sm">
                                    <div class="flex justify-between">
                                        <span class="text-slate-400">Cliente:</span>
                                        <span class="text-white font-medium capitalize">
                                            {sale.member_id
                                                ? members.find((m) => m.id === sale.member_id)?.full_name || 'Miembro Registrado'
                                                : 'Venta General'}
                                        </span>
                                    </div>
                                    <div class="flex justify-between">
                                        <span class="text-slate-400">Método de Pago:</span>
                                        <span class="text-white font-medium capitalize flex items-center gap-2">
                                            {#if sale.payment_method === 'card'}
                                                <CreditCard size={14} class="text-indigo-400" />
                                            {:else if sale.payment_method === 'cash'}
                                                <DollarSign size={14} class="text-emerald-400" />
                                            {:else if sale.payment_method === 'transfer'}
                                                <RotateCcw size={14} class="text-blue-400" />
                                            {:else if sale.payment_method === 'credit'}
                                                <Calendar size={14} class="text-amber-400" />
                                            {/if}
                                            {paymentLabel(sale.payment_method)}
                                        </span>
                                    </div>
                                    {#if sale.due_date}
                                        <div class="flex justify-between border-t border-slate-700/30 pt-2 mt-2">
                                            <span class="text-slate-400">Vencimiento:</span>
                                            <span class="text-amber-400 font-bold flex items-center gap-2">
                                                <Calendar size={14} />
                                                {format(new Date(sale.due_date), "dd MMM yyyy", { locale: es })}
                                            </span>
                                        </div>
                                    {/if}
                                    <div class="flex justify-between">
                                        <span class="text-slate-400">Estado:</span>
                                        <span class="px-2 py-0.5 rounded-full text-xs font-bold uppercase border {statusClass(sale.status)}">
                                            {statusLabel(sale.status)}
                                        </span>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div class="space-y-3">
                            <div class="flex justify-between text-slate-400">
                                <span>Subtotal</span>
                                <span class="font-mono">${(sale.total_amount + (sale.discount || 0)).toFixed(2)}</span>
                            </div>
                            {#if (sale.discount || 0) > 0}
                                <div class="flex justify-between text-rose-400">
                                    <span>Descuento</span>
                                    <span class="font-mono">-${sale.discount?.toFixed(2)}</span>
                                </div>
                            {/if}
                            <div class="flex justify-between text-white text-xl font-black pt-3 border-t border-slate-700">
                                <span>Total Pagado</span>
                                <span class="font-mono text-emerald-400">${sale.total_amount.toFixed(2)}</span>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Footer Actions -->
                <div class="p-6 border-t border-slate-800 bg-slate-950/50 flex justify-end gap-3">
                    <button
                        type="button"
                        onclick={() => (showSaleDetails = false)}
                        class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl font-bold transition-colors"
                    >
                        Cerrar
                    </button>
                </div>
            </div>
        </div>
    {/if}

    <!-- Hidden Printable Receipt for window.print() -->
    {#if lastSaleData}
        {@const data = lastSaleData}
        <div class="print-only" use:toBody>
            {@render receiptView(data)}
        </div>
    {/if}

    <div class="flex-1 flex flex-col overflow-hidden min-w-0">
        <!-- Navigation Tabs -->
        <div class="h-[72px] px-6 bg-white dark:bg-slate-950 border-b border-slate-200 dark:border-slate-800 flex items-center gap-6 shrink-0">
            <div class="flex bg-slate-100 dark:bg-slate-900 p-1 rounded-xl border border-slate-200 dark:border-slate-800">
                <button
                    type="button"
                    onclick={() => (activeTab = 'pos')}
                    class="px-4 py-2 rounded-lg text-sm font-bold transition-all flex items-center gap-2 {activeTab === 'pos'
                        ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-500/20'
                        : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white hover:bg-slate-200 dark:hover:bg-slate-800'}"
                >
                    <LayoutGrid size={16} />
                    Punto de Venta
                </button>
                <button
                    type="button"
                    onclick={() => (activeTab = 'history')}
                    class="px-4 py-2 rounded-lg text-sm font-bold transition-all flex items-center gap-2 {activeTab === 'history'
                        ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-500/20'
                        : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white hover:bg-slate-200 dark:hover:bg-slate-800'}"
                >
                    <History size={16} />
                    Historial
                </button>
            </div>

            {#if activeTab === 'pos'}
                <div class="flex-1 flex items-center gap-4">
                    <div class="animate-in fade-in slide-in-from-left-4 duration-300">
                        <h1 class="text-xl font-black text-slate-900 dark:text-slate-100 tracking-tight">Punto de Venta</h1>
                        <p class="text-xs text-slate-500 font-medium">Gestión rápida</p>
                    </div>
                </div>
            {/if}
        </div>

        <!-- Main Content Area -->
        <div class="flex-1 overflow-hidden relative flex flex-col">
            {#if activeTab === 'pos'}
                <div class="flex-1 flex flex-col overflow-hidden animate-in slide-in-from-bottom-4 duration-500 relative">
                    <!-- Integrated Horizontal POS Header -->
                    <div class="shrink-0 sticky top-0 z-50 bg-slate-50/80 dark:bg-slate-900/80 backdrop-blur-2xl px-6 py-3 border-b border-slate-200 dark:border-white/10 shadow-2xl flex items-center gap-4 transition-all duration-500">
                        <!-- 1. Member Selection (Compact) -->
                        <div class="shrink-0 w-48 relative">
                            <button
                                type="button"
                                onclick={() => (isMemberDropdownOpen = !isMemberDropdownOpen)}
                                class="w-full flex items-center justify-between gap-2 bg-slate-100 dark:bg-slate-800/50 border border-slate-300/60 dark:border-slate-700/50 text-slate-900 dark:text-white text-[10px] font-black uppercase rounded-xl px-3 py-2 transition-all hover:bg-slate-200 dark:hover:bg-slate-700/50 {selectedMemberId
                                    ? 'border-indigo-500/50 bg-indigo-500/5'
                                    : ''}"
                            >
                                <div class="flex items-center gap-2 truncate">
                                    <User size={14} class={selectedMemberId ? 'text-indigo-400' : 'text-slate-500'} />
                                    <span class="truncate">
                                        {selectedMemberId ? members.find((m) => m.id === selectedMemberId)?.full_name : 'General'}
                                    </span>
                                </div>
                                <ChevronDown size={14} class="text-slate-500 transition-transform {isMemberDropdownOpen ? 'rotate-180' : ''}" />
                            </button>

                            {#if isMemberDropdownOpen}
                                <div class="absolute top-full left-0 w-64 mt-2 bg-slate-900/95 backdrop-blur-xl border border-white/10 rounded-2xl shadow-2xl z-[70] overflow-hidden animate-in slide-in-from-top-2 duration-300">
                                    <div class="p-2 border-b border-white/5">
                                        <div class="relative">
                                            <Search size={14} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                                            <input
                                                type="text"
                                                placeholder="Buscar cliente..."
                                                class="w-full bg-slate-950/50 border border-white/5 rounded-lg pl-9 pr-3 py-1.5 text-xs text-white focus:outline-none focus:border-indigo-500/50"
                                                value={memberSearchTerm}
                                                oninput={(e) => (memberSearchTerm = e.currentTarget.value)}
                                                use:focusOnMount
                                            />
                                        </div>
                                    </div>
                                    <div class="max-h-48 overflow-y-auto p-1 custom-scrollbar">
                                        <button
                                            type="button"
                                            onclick={() => {
                                                selectedMemberId = '';
                                                isMemberDropdownOpen = false;
                                            }}
                                            class="w-full text-left px-3 py-2 text-[10px] text-slate-400 hover:bg-white/5 rounded-lg cursor-pointer transition-colors flex justify-between font-black uppercase tracking-tighter"
                                        >
                                            VENTA GENERAL
                                            {#if !selectedMemberId}
                                                <CheckCircle2 size={12} class="text-indigo-500" />
                                            {/if}
                                        </button>
                                        {#each filteredMembers as member (member.id)}
                                            <button
                                                type="button"
                                                onclick={() => {
                                                    selectedMemberId = member.id;
                                                    isMemberDropdownOpen = false;
                                                }}
                                                class="w-full text-left px-3 py-2 rounded-lg cursor-pointer transition-all flex items-center justify-between {selectedMemberId === member.id
                                                    ? 'bg-indigo-600/20 text-indigo-400'
                                                    : 'text-slate-300 hover:bg-white/5'}"
                                            >
                                                <span class="font-bold text-xs truncate">{member.full_name}</span>
                                                {#if selectedMemberId === member.id}
                                                    <CheckCircle2 size={12} />
                                                {/if}
                                            </button>
                                        {/each}
                                    </div>
                                </div>
                            {/if}
                        </div>

                        <!-- 2. Product Search (Integrated) -->
                        <div class="flex-1 relative group z-40">
                            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                                <Barcode class="text-indigo-500" size={18} />
                            </div>
                            <input
                                bind:this={searchInput}
                                type="text"
                                placeholder="F1: Escanear o buscar producto..."
                                class="pl-10 pr-4 py-2 bg-slate-100 dark:bg-slate-800/50 border border-slate-300/60 dark:border-slate-700/50 rounded-xl text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 w-full transition-all font-medium"
                                value={searchTerm}
                                oninput={(e) => handleSearch(e.currentTarget.value)}
                                onkeydown={handleKeyDown}
                            />

                            <!-- Search Results Dropdown -->
                            {#if searchTerm.trim() !== ''}
                                <div class="absolute top-full left-0 right-0 mt-2 bg-slate-900/95 backdrop-blur-xl border border-slate-700 rounded-2xl shadow-2xl overflow-hidden animate-in slide-in-from-top-2 duration-200 z-50">
                                    <div class="max-h-[50vh] overflow-y-auto custom-scrollbar">
                                        {#if filteredProducts.length === 0}
                                            <div class="p-4 text-center text-slate-500">
                                                <p class="text-xs">No se encontraron productos</p>
                                            </div>
                                        {:else}
                                            <div class="divide-y divide-slate-800">
                                                {#each filteredProducts as product (product.id)}
                                                    {@const cartItem = cart.find((item) => item.id === product.id)}
                                                    {@const currentStock = product.stock - (cartItem?.quantity || 0)}
                                                    {@const isOutOfStock = currentStock <= 0}
                                                    <button
                                                        type="button"
                                                        onclick={() => {
                                                            addToCart(product);
                                                            searchTerm = '';
                                                        }}
                                                        disabled={isOutOfStock}
                                                        class="w-full flex items-center gap-3 p-3 text-left transition-colors {isOutOfStock
                                                            ? 'opacity-50 cursor-not-allowed bg-slate-950/50'
                                                            : 'hover:bg-indigo-600/10'}"
                                                    >
                                                        <div class="h-10 w-10 bg-slate-800 rounded-lg flex items-center justify-center shrink-0 border border-slate-700">
                                                            {#if product.image_url}
                                                                <img src={product.image_url} alt="" class="h-full w-full object-cover" />
                                                            {:else}
                                                                <Package size={16} class="text-slate-600" />
                                                            {/if}
                                                        </div>
                                                        <div class="flex-1 min-w-0">
                                                            <h4 class="font-bold text-white text-xs truncate">{product.name}</h4>
                                                            <div class="flex gap-2">
                                                                <span class="text-[9px] font-bold text-emerald-400">
                                                                    Stock: {currentStock}
                                                                </span>
                                                                <span class="text-[9px] font-bold text-indigo-400">
                                                                    C$ {product.price.toFixed(2)}
                                                                </span>
                                                            </div>
                                                        </div>
                                                    </button>
                                                {/each}
                                            </div>
                                        {/if}
                                    </div>
                                </div>
                            {/if}
                        </div>

                        <!-- 3. Payment & Totals -->
                        <div class="shrink-0 flex items-center gap-6">
                            <!-- Payment Methods -->
                            <div class="flex items-center gap-1 bg-slate-100 dark:bg-slate-950/40 p-1 rounded-xl border border-slate-200/60 dark:border-white/5 relative">
                                {#each paymentMethods as method (method.id)}
                                    {@const Icon = method.icon}
                                    <div class="relative">
                                        <button
                                            type="button"
                                            onclick={() => {
                                                paymentMethod = method.id;
                                                if (method.id === 'credit') isCreditPopoverOpen = !isCreditPopoverOpen;
                                                else isCreditPopoverOpen = false;
                                            }}
                                            class="p-1.5 rounded-lg transition-all {paymentMethod === method.id
                                                ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-600/20'
                                                : 'text-slate-500 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
                                            title={method.label}
                                        >
                                            <Icon size={14} />
                                        </button>

                                        <!-- Credit Term Popover -->
                                        {#if method.id === 'credit' && isCreditPopoverOpen && paymentMethod === 'credit'}
                                            <div class="absolute top-full right-0 mt-2 w-48 bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-4 z-[70] animate-in zoom-in-95 duration-200">
                                                <h4 class="text-[10px] font-black text-slate-500 uppercase tracking-widest mb-3">Plazo</h4>
                                                <div class="space-y-3">
                                                    <div class="flex items-center gap-2">
                                                        <input
                                                            type="number"
                                                            min="1"
                                                            value={creditValue}
                                                            oninput={(e) => (creditValue = Math.max(1, parseInt(e.currentTarget.value) || 1))}
                                                            class="w-full bg-slate-800 border border-slate-700 rounded-lg px-2 py-1 text-white font-bold text-xs outline-none"
                                                        />
                                                    </div>
                                                    <div class="flex gap-1">
                                                        <button
                                                            type="button"
                                                            onclick={() => {
                                                                creditUnit = 'days';
                                                                creditValue = 15;
                                                            }}
                                                            class="flex-1 py-1 text-[8px] font-black rounded border {creditUnit === 'days'
                                                                ? 'bg-amber-500 text-black border-amber-500'
                                                                : 'bg-slate-800 text-slate-400 border-slate-700'}"
                                                        >
                                                            DÍAS
                                                        </button>
                                                        <button
                                                            type="button"
                                                            onclick={() => {
                                                                creditUnit = 'months';
                                                                creditValue = 1;
                                                            }}
                                                            class="flex-1 py-1 text-[8px] font-black rounded border {creditUnit === 'months'
                                                                ? 'bg-amber-500 text-black border-amber-500'
                                                                : 'bg-slate-800 text-slate-400 border-slate-700'}"
                                                        >
                                                            MESES
                                                        </button>
                                                    </div>
                                                    <button
                                                        type="button"
                                                        onclick={() => (isCreditPopoverOpen = false)}
                                                        class="w-full py-1.5 bg-amber-600/20 text-amber-500 rounded-lg text-[10px] font-bold uppercase transition-colors"
                                                    >
                                                        OK
                                                    </button>
                                                </div>
                                            </div>
                                        {/if}
                                    </div>
                                {/each}
                            </div>

                            <!-- Totals -->
                            <div class="flex items-center gap-4">
                                <div class="text-right">
                                    <p class="text-[8px] font-black text-slate-500 dark:text-slate-400 uppercase tracking-tighter leading-none mb-1">Subtotal</p>
                                    <p class="text-xs font-bold text-slate-500 dark:text-slate-400 leading-none">C$ {subtotal.toFixed(2)}</p>
                                </div>
                                <div class="flex items-center gap-2 bg-slate-100 dark:bg-slate-950/40 px-2 py-1 rounded-lg border border-slate-200/60 dark:border-white/5 relative">
                                    <p class="text-[8px] font-black text-slate-500 uppercase">Desc.</p>
                                    <input
                                        type="number"
                                        value={discount}
                                        oninput={(e) => {
                                            const val = e.currentTarget.value;
                                            if (val === '' || (/^\d+$/.test(val) && parseInt(val) <= subtotal)) discount = val;
                                        }}
                                        class="w-10 bg-transparent text-xs font-black text-rose-400 focus:outline-none text-center"
                                        placeholder="0"
                                    />
                                </div>
                                <div class="h-6 w-px bg-slate-200 dark:bg-white/10 mx-1"></div>
                                <div class="text-right">
                                    <p class="text-[10px] font-black text-indigo-400 uppercase tracking-widest leading-none mb-1">Total</p>
                                    <p class="text-xl font-black text-slate-900 dark:text-white tracking-tighter leading-none">
                                        <span class="text-xs text-indigo-400 mr-0.5">C$</span>
                                        {total.toFixed(2)}
                                    </p>
                                </div>
                            </div>
                        </div>

                        <!-- 4. Action Button -->
                        <div class="shrink-0 min-w-[120px]">
                            {#if saleComplete}
                                <div class="w-full py-2 bg-emerald-500/20 border border-emerald-500/50 rounded-xl flex items-center justify-center gap-2 text-emerald-400 animate-in zoom-in">
                                    <CheckCircle2 size={14} class="animate-bounce" />
                                    <span class="font-black text-[10px] uppercase">¡Listo!</span>
                                </div>
                            {:else}
                                <button
                                    type="button"
                                    onclick={() => handleProcessSale(false)}
                                    disabled={cart.length === 0 || loading}
                                    class="w-full py-2 rounded-xl font-black text-[10px] uppercase tracking-widest flex items-center justify-center gap-2 transition-all active:scale-95 shadow-lg {cart.length === 0 || loading
                                        ? 'bg-slate-200 dark:bg-slate-800 text-slate-400 dark:text-slate-600 cursor-not-allowed border border-slate-300/60 dark:border-slate-700/50'
                                        : paymentMethod === 'credit'
                                            ? 'bg-amber-600 hover:bg-amber-500 text-white'
                                            : 'bg-indigo-600 hover:bg-indigo-500 text-white'}"
                                >
                                    {#if loading}
                                        <div class="animate-spin rounded-full h-3 w-3 border-b-2 border-white"></div>
                                    {:else}
                                        {#if paymentMethod === 'credit'}
                                            <Calendar size={14} />
                                            Crédito
                                        {:else}
                                            <DollarSign size={14} />
                                            Cobrar
                                        {/if}
                                    {/if}
                                </button>
                            {/if}
                        </div>
                    </div>

                    <!-- Cart Items (Scrollable Area) -->
                    <div class="flex-1 overflow-y-auto overflow-x-hidden p-6 custom-scrollbar flex flex-col gap-6">
                        <!-- Main Sale Display -->
                        <div class="flex-1 bg-slate-50 dark:bg-slate-900/50 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden flex flex-col shadow-inner backdrop-blur-sm min-h-[300px]">
                            <div class="flex items-center justify-between px-8 py-4 border-b border-slate-200 dark:border-slate-800 bg-slate-100/80 dark:bg-slate-900/80">
                                <h3 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-3">
                                    <ShoppingCart class="text-indigo-500" size={20} />
                                    Items en la Venta
                                    {#if cart.length > 0}
                                        <span class="bg-indigo-600 text-white text-[10px] px-2 py-0.5 rounded-full">
                                            {cart.reduce((s, i) => s + i.quantity, 0)} items
                                        </span>
                                    {/if}
                                </h3>
                                {#if cart.length > 0}
                                    <button
                                        type="button"
                                        onclick={clearCart}
                                        class="text-slate-500 hover:text-rose-500 transition-all flex items-center gap-2 px-3 py-1.5 hover:bg-rose-500/10 rounded-xl font-bold text-xs uppercase"
                                    >
                                        <Trash2 size={16} />
                                        Vaciar Venta
                                    </button>
                                {/if}
                            </div>

                            <div class="flex-1 overflow-y-auto custom-scrollbar p-6">
                                {#if cart.length === 0}
                                    <div class="h-full flex flex-col items-center justify-center text-slate-600 space-y-6">
                                        <div class="relative">
                                            <ShoppingCart size={120} class="opacity-5" />
                                            <Barcode size={48} class="absolute -bottom-2 -right-2 text-indigo-500/20 animate-bounce" />
                                        </div>
                                        <div class="text-center">
                                            <p class="text-2xl font-black text-slate-700 mb-2 uppercase tracking-widest">Esperando Productos</p>
                                            <p class="text-sm font-medium">Usa la barra superior para buscar o escanear productos.</p>
                                        </div>
                                    </div>
                                {:else}
                                    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 animate-in fade-in zoom-in-95 duration-300">
                                        {#each cart as item (item.id)}
                                            <div class="bg-slate-800/80 border border-slate-700/50 p-4 rounded-2xl flex flex-col gap-4 group hover:border-indigo-500/50 transition-all shadow-lg hover:shadow-indigo-500/5">
                                                <div class="flex gap-4">
                                                    <div class="h-16 w-16 bg-slate-900 rounded-xl flex items-center justify-center shrink-0 border border-slate-700">
                                                        {#if item.image_url}
                                                            <img src={item.image_url} alt="" class="h-full w-full object-cover rounded-xl" />
                                                        {:else}
                                                            <Package size={24} class="text-slate-600" />
                                                        {/if}
                                                    </div>
                                                    <div class="min-w-0 flex-1">
                                                        <div class="flex justify-between items-start">
                                                            <h4 class="font-bold text-white text-sm truncate pr-2" title={item.name}>{item.name}</h4>
                                                            <button
                                                                type="button"
                                                                onclick={() => removeFromCart(item.id)}
                                                                class="text-slate-600 hover:text-rose-500 transition-colors"
                                                            >
                                                                <X size={18} />
                                                            </button>
                                                        </div>
                                                        <div class="text-indigo-400 font-black text-lg mt-1">
                                                            C$ {item.price.toFixed(2)}
                                                        </div>
                                                    </div>
                                                </div>
                                                <div class="flex items-center justify-between pt-2 border-t border-slate-700/50">
                                                    <div class="flex items-center gap-3 bg-slate-900 p-1 rounded-xl border border-slate-700">
                                                        <button
                                                            type="button"
                                                            onclick={() => updateQuantity(item.id, -1)}
                                                            class="p-1.5 hover:bg-slate-700 rounded-lg text-slate-400 hover:text-white transition-all"
                                                        >
                                                            <Minus size={14} />
                                                        </button>
                                                        <span class="text-sm font-black text-white w-8 text-center">{item.quantity}</span>
                                                        <button
                                                            type="button"
                                                            onclick={() => updateQuantity(item.id, 1)}
                                                            class="p-1.5 hover:bg-slate-700 rounded-lg text-slate-400 hover:text-white transition-all"
                                                        >
                                                            <Plus size={14} />
                                                        </button>
                                                    </div>
                                                    <div class="text-right">
                                                        <p class="text-[10px] text-slate-500 uppercase font-black tracking-tighter">Subtotal</p>
                                                        <div class="text-white font-black">C$ {(item.price * item.quantity).toFixed(2)}</div>
                                                    </div>
                                                </div>
                                            </div>
                                        {/each}
                                    </div>
                                {/if}
                            </div>
                        </div>
                    </div>
                </div>
            {/if}

            {#if activeTab === 'history'}
                <div class="w-full h-full p-6 pt-2 flex flex-col animate-in slide-in-from-right-8 duration-500">
                    <header class="flex flex-col md:flex-row justify-between items-end mb-6 gap-4">
                        <div>
                            <h1 class="text-3xl font-black text-slate-100 tracking-tight flex items-center gap-3">
                                <History class="text-emerald-500" size={32} />
                                Historial de Ventas
                            </h1>
                            <p class="text-slate-500 mt-1">Consulta y gestiona las transacciones realizadas</p>
                        </div>

                        <!-- Date Filters Segmented Control -->
                        <div class="bg-slate-900 p-1 rounded-xl flex gap-1 shadow-lg border border-slate-800 relative">
                            {#each ['today', 'week', 'month', 'custom'] as filter (filter)}
                                <button
                                    type="button"
                                    onclick={() => {
                                        dateFilter = filter as DateFilter;
                                        if (filter === 'custom') isDateRangePopoverOpen = !isDateRangePopoverOpen;
                                        else isDateRangePopoverOpen = false;
                                    }}
                                    class="px-4 py-2 rounded-lg text-sm font-bold transition-all flex items-center gap-2 {dateFilter === filter
                                        ? 'bg-slate-800 text-white shadow-md border border-slate-700'
                                        : 'text-slate-400 hover:text-white hover:bg-slate-800/50'}"
                                >
                                    {#if filter === 'today'}
                                        Hoy
                                    {:else if filter === 'week'}
                                        Esta Semana
                                    {:else if filter === 'month'}
                                        Este Mes
                                    {:else if filter === 'custom'}
                                        <span>Rango</span>
                                        <ChevronDown size={14} class="transition-transform {isDateRangePopoverOpen ? 'rotate-180' : ''}" />
                                    {/if}
                                </button>
                            {/each}

                            <!-- Popover for Custom Range -->
                            {#if isDateRangePopoverOpen && dateFilter === 'custom'}
                                <div class="absolute top-full right-0 mt-2 p-4 bg-slate-900 border border-slate-700 rounded-xl shadow-2xl z-50 w-72 animate-in zoom-in-95 duration-200">
                                    <div class="space-y-4">
                                        <div class="space-y-1">
                                            <!-- svelte-ignore a11y_label_has_associated_control -->
                                            <label class="text-xs font-bold text-slate-400 uppercase flex items-center gap-2">
                                                <Calendar size={12} />
                                                Desde
                                            </label>
                                            <input
                                                type="date"
                                                title="Fecha de inicio"
                                                value={customDateRange.start}
                                                oninput={(e) => (customDateRange = { ...customDateRange, start: e.currentTarget.value })}
                                                class="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-emerald-500 outline-none transition-all text-sm"
                                            />
                                        </div>
                                        <div class="space-y-1">
                                            <!-- svelte-ignore a11y_label_has_associated_control -->
                                            <label class="text-xs font-bold text-slate-400 uppercase flex items-center gap-2">
                                                <Calendar size={12} />
                                                Hasta
                                            </label>
                                            <input
                                                type="date"
                                                title="Fecha de fin"
                                                value={customDateRange.end}
                                                oninput={(e) => (customDateRange = { ...customDateRange, end: e.currentTarget.value })}
                                                class="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-emerald-500 outline-none transition-all text-sm"
                                            />
                                        </div>
                                        <button
                                            type="button"
                                            onclick={() => {
                                                isDateRangePopoverOpen = false;
                                                fetchSalesHistory();
                                            }}
                                            class="w-full py-2 bg-emerald-600 hover:bg-emerald-500 text-white rounded-lg font-bold transition-colors shadow-lg shadow-emerald-500/20 text-sm"
                                        >
                                            Aplicar Filtro
                                        </button>
                                    </div>
                                </div>
                            {/if}
                        </div>
                    </header>

                    <!-- Sales List -->
                    <div class="flex-1 bg-slate-900 rounded-2xl border border-slate-800 shadow-xl overflow-hidden flex flex-col">
                        <!-- Table Header (Desktop Only) -->
                        <div class="grid grid-cols-12 gap-4 p-4 border-b border-slate-800 bg-slate-950/30 text-xs font-bold text-slate-400 uppercase tracking-wider">
                            <div class="col-span-2">ID Venta</div>
                            <div class="col-span-2">Fecha</div>
                            <div class="col-span-4">Items</div>
                            <div class="col-span-2 text-right">Total</div>
                            <div class="col-span-2 text-center">Acciones</div>
                        </div>

                        <div class="flex-1 overflow-auto p-2 space-y-3">
                            {#if loadingHistory}
                                <div class="flex flex-col justify-center items-center h-full text-slate-500 gap-4">
                                    <div class="animate-spin rounded-full h-10 w-10 border-b-2 border-emerald-500"></div>
                                    <p class="text-sm font-medium">Cargando historial...</p>
                                </div>
                            {:else if salesHistory.length === 0}
                                <div class="flex flex-col justify-center items-center h-full text-slate-500 gap-4">
                                    <div class="bg-slate-800 p-4 rounded-full">
                                        <History size={32} class="opacity-50" />
                                    </div>
                                    <div class="text-center">
                                        <p class="font-medium text-slate-300">No hay ventas registradas</p>
                                        <p class="text-sm mt-1">Intenta cambiar el filtro de fecha</p>
                                    </div>
                                </div>
                            {:else}
                                {#each salesHistory as saleDetails (saleDetails.sale.id)}
                                    <!-- Desktop Grid Item -->
                                    <div class="grid grid-cols-12 gap-4 p-4 rounded-xl bg-slate-800/50 hover:bg-slate-800 border border-transparent hover:border-slate-700 transition-all items-center group">
                                        <div class="col-span-2">
                                            <span class="font-mono text-xs text-emerald-400 bg-emerald-400/10 px-2 py-1 rounded-md">
                                                #{saleDetails.sale.id.substring(0, 8)}
                                            </span>
                                        </div>
                                        <div class="col-span-2 text-sm text-slate-300">
                                            {formatSaleDateShort(saleDetails.sale.date)}
                                        </div>
                                        <div class="col-span-4">
                                            <div class="flex flex-col gap-1">
                                                {#each (saleDetails.items ?? []).slice(0, 2) as item (item.id)}
                                                    <div class="text-sm text-slate-400 flex justify-between mr-4">
                                                        <span class="truncate max-w-[150px]">{item.product_name}</span>
                                                        <span class="text-slate-500">x{item.quantity}</span>
                                                    </div>
                                                {/each}
                                                {#if (saleDetails.items ?? []).length > 2}
                                                    <span class="text-xs text-slate-500 italic">+{(saleDetails.items ?? []).length - 2} más...</span>
                                                {/if}
                                            </div>
                                        </div>
                                        <div class="col-span-2 text-right">
                                            <span class="font-bold text-white">${saleDetails.sale.total_amount.toFixed(2)}</span>
                                        </div>
                                        <div class="col-span-2 flex justify-center gap-2">
                                            <button
                                                type="button"
                                                onclick={() => handleViewSale(saleDetails)}
                                                class="p-2 bg-indigo-600/10 hover:bg-indigo-600 text-indigo-400 hover:text-white rounded-lg transition-all border border-indigo-600/20"
                                                title="Ver Detalle de Venta"
                                            >
                                                <Eye size={16} />
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => handleReprint(saleDetails)}
                                                class="p-2 bg-emerald-600/10 hover:bg-emerald-600 text-emerald-400 hover:text-white rounded-lg transition-all border border-emerald-600/20"
                                                title="Re-imprimir Recibo"
                                            >
                                                <Printer size={16} />
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => handleDeleteSale(saleDetails.sale.id)}
                                                class="p-2 bg-rose-600/10 hover:bg-rose-600 text-rose-400 hover:text-white rounded-lg transition-all border border-rose-600/20"
                                                title="Eliminar Venta"
                                            >
                                                <Trash2 size={16} />
                                            </button>
                                        </div>
                                    </div>
                                {/each}
                            {/if}
                        </div>
                    </div>
                </div>
            {/if}
        </div>
    </div>

    <!-- Delete Sale Confirmation -->
    {#if deleteConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4 no-print">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => (deleteConfirm = { isOpen: false, saleId: null })}
            ></div>
            <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4 border border-red-500/20">
                        <AlertTriangle class="text-red-500" size={32} />
                    </div>
                    <h3 class="text-xl font-bold text-slate-100 mb-2">
                        ¿Eliminar Venta?
                    </h3>
                    <p class="text-slate-400 text-sm mb-6">
                        ¿Estás seguro de eliminar esta venta? <span class="text-white font-semibold">Esta acción revertirá el stock</span> y no se puede deshacer.
                    </p>
                    <div class="flex gap-3 w-full">
                        <button
                            type="button"
                            onclick={() => (deleteConfirm = { isOpen: false, saleId: null })}
                            class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                        >
                            Cancelar
                        </button>
                        <button
                            type="button"
                            onclick={handleConfirmDeleteSale}
                            class="flex-1 px-4 py-2.5 bg-red-600 hover:bg-red-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-red-600/20 active:scale-95"
                        >
                            Eliminar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}

    <!-- Clear Cart Confirmation -->
    {#if clearCartConfirm}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => (clearCartConfirm = false)}
            ></div>
            <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 bg-amber-500/10 rounded-full flex items-center justify-center mb-4 border border-amber-500/20">
                        <RotateCcw class="text-amber-500" size={32} />
                    </div>
                    <h3 class="text-xl font-bold text-slate-100 mb-2">
                        ¿Vaciar Carrito?
                    </h3>
                    <p class="text-slate-400 text-sm mb-6">
                        ¿Estás seguro de que deseas eliminar todos los productos del carrito actual?
                    </p>
                    <div class="flex gap-3 w-full">
                        <button
                            type="button"
                            onclick={() => (clearCartConfirm = false)}
                            class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                        >
                            Cancelar
                        </button>
                        <button
                            type="button"
                            onclick={handleConfirmClearCart}
                            class="flex-1 px-4 py-2.5 bg-amber-600 hover:bg-amber-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-amber-600/20 active:scale-95"
                        >
                            Vaciar
                        </button>
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div>

{#snippet receiptView(data: ReceiptData)}
    {@const gymName = app.receiptSettings?.gymName || "MALPAISILLO GYM"}
    {@const address = app.receiptSettings?.address || "Ferreteria Narvaez 2C. al Oeste."}
    {@const phone = app.receiptSettings?.phone || "Tel.: 8624 - 2306"}
    {@const headerText = app.receiptSettings?.headerText || "RECIBO"}
    {@const footerText = app.receiptSettings?.footerText || "¡GRACIAS POR TU PREFERENCIA!"}
    {@const logoSrc = app.logo || "/logo.png"}
    <div
        class="receipt-container bg-white text-black px-0 py-4 mx-auto"
        style="width:100%;max-width:550px;font-family:'Inter', 'system-ui', 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;line-height:1.2"
    >
        <!-- Logo Section -->
        <div class="flex justify-center mb-6">
            <img src={logoSrc} alt="Logo Gym" class="grayscale object-contain" style="max-height:250px;width:auto" />
        </div>

        <!-- Gym Name Section -->
        <div class="text-center mb-2">
            <h1 class="text-5xl font-[1000] uppercase tracking-tighter leading-[0.8] mb-8">
                {gymName}
            </h1>

            <!-- Receipt ID Box -->
            <div class="border-y-[8px] border-black flex items-center justify-center pt-1 pb-4 my-6 overflow-visible">
                <p class="text-4xl font-[1000] uppercase tracking-tighter leading-tight m-0 p-0 text-center">
                    {headerText} #{data.id.slice(0, 8).toUpperCase()}
                </p>
            </div>

            <!-- Date and Time -->
            <div class="flex justify-center py-1">
                <p class="text-[28px] font-[1000] tracking-tight mb-4 text-center leading-none uppercase">
                    {formatReceiptDate(data.date)}
                </p>
            </div>
        </div>

        <!-- Product Sale Layout -->
        <div class="space-y-1.5 text-[26px] font-[1000] mb-2 px-1">
            <table class="w-full text-left mb-2 text-[26px] font-[1000] border-collapse">
                <thead>
                    <tr class="border-b-[3px] border-black border-dashed">
                        <th class="py-2">Cant</th>
                        <th class="py-2">Desc</th>
                        <th class="py-2 text-right">Total</th>
                    </tr>
                </thead>
                <tbody>
                    {#each data.items as item, index (index)}
                        <tr>
                            <td class="py-2 align-top">{item.quantity}</td>
                            <td class="py-2 align-top">{item.description}</td>
                            <td class="py-2 text-right align-top">
                                C$ {item.total.toFixed(2)}
                            </td>
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>

        <!-- Dotted line before Subtotal -->
        <div class="border-t-[3.5px] border-dotted border-black my-2 mx-1"></div>

        <!-- Totals Section -->
        <div class="space-y-2 text-[26px] font-[1000] px-1">
            <div class="flex justify-between items-center py-1">
                <span>Subtotal:</span>
                <span>
                    C$ {(data.amount + (data.discount || 0)).toFixed(2)}
                </span>
            </div>

            {#if data.discount > 0}
                <div class="flex justify-between items-center py-1 text-red-600">
                    <span>Descuento:</span>
                    <span>- C$ {(data.discount || 0).toFixed(2)}</span>
                </div>
            {/if}

            <!-- Double line before TOTAL -->
            <div class="border-t-[5px] border-double border-black mt-3"></div>

            <div class="flex justify-between items-center text-[44px] font-[1000] py-2 tracking-tighter leading-none">
                <span>TOTAL:</span>
                <span>C$ {data.amount.toFixed(2)}</span>
            </div>

            <!-- Line after TOTAL -->
            <div class="h-[3px] bg-black w-full mt-3 mb-4"></div>
        </div>

        <!-- Footer Section -->
        <div class="mt-6 pt-3 text-center space-y-1 px-1">
            {#each address.split(/[|\n]/) as line, i (i)}
                <p class="text-[22px] font-[1000] leading-tight">
                    {line.trim()}
                </p>
            {/each}
            <p class="text-[22px] font-[1000] mt-2 tracking-tight">{phone}</p>

            <div class="mt-6 pt-2 flex flex-col items-center justify-center leading-[0.9]">
                {#each footerText.split(/[|\n]/) as line, i (i)}
                    <p class="text-[38px] font-[1000] uppercase tracking-tighter">
                        {line.trim()}
                    </p>
                {/each}
            </div>
        </div>
    </div>
{/snippet}
