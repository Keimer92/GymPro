<script lang="ts">
    import {
        Info,
        Cpu,
        Layers,
        DollarSign,
        Save,
        Palette,
        Upload,
        FileText,
        Printer,
        Trash2,
        MessageSquare,
        User,
        Database,
        Lock,
        ZoomIn,
        MousePointer2,
        X,
        Calendar,
        Clock,
        CircleCheck as CheckCircle2,
        FingerprintPattern as Fingerprint,
        Monitor,
        Sun,
        Moon,
    } from 'lucide-svelte';
    import { format, addDays } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { toast } from 'svelte-sonner';
    import { push, router } from 'svelte-spa-router';
    import { SettingsService, UserService, WhatsappService } from '../../bindings/gympro';
    import type { PricingPlan } from '../lib/types';
    import { app, type ReceiptSettings } from '../lib/app-store.svelte';
    import { errMessage } from '../lib/errors';
    import Receipt from '../components/Receipt.svelte';
    import DataManagement from '../components/admin/DataManagement.svelte';

    type Tab = 'appearance' | 'memberships' | 'info' | 'branding' | 'receipt' | 'data' | 'biometrics';
    const SETTINGS_TABS: Tab[] = ['appearance', 'memberships', 'info', 'branding', 'receipt', 'data', 'biometrics'];

    function getSettingsTab(query: string | undefined): Tab | null {
        const requestedTab = new URLSearchParams(query ?? '').get('tab');
        return SETTINGS_TABS.find((tab) => tab === requestedTab) ?? null;
    }

    /**
     * Mismo shape que `get_plans`, pero `price` admite '' mientras el input numérico
     * está vacío (en React se hacía con `price: '' as any`).
     */
    type PlanRow = Omit<PricingPlan, 'price'> & { price: number | '' };

    type FieldEvent = Event & { currentTarget: HTMLInputElement | HTMLTextAreaElement };
    type LogoEvent = Event & { currentTarget: HTMLInputElement };

    const currentUser = $derived(app.user);
    // Case-insensitive admin check
    const isAdmin = $derived(currentUser?.role?.toLowerCase() === 'admin');

    let activeTab = $state<Tab>(
        getSettingsTab(router.querystring) ?? (app.user?.role?.toLowerCase() === 'admin' ? 'memberships' : 'appearance'),
    );

    $effect(() => {
        const requestedTab = getSettingsTab(router.querystring);
        if (requestedTab) activeTab = requestedTab;
    });
    let showPasswordSetup = $state(false);
    let showPasswordForm = $state(false);

    // --- PasswordSetupForm (sub-componente del original, vive en esta página) ---
    let newPassword = $state('');
    let confirmPassword = $state('');
    let savingPassword = $state(false);
    let passwordError = $state('');

    // --- Plans (tabla Membresías) ---
    let plans = $state<PlanRow[]>([]);
    let loading = $state(false);

    // --- Formulario local de recibos ---
    let receiptForm = $state<ReceiptSettings>({
        gymName: '',
        address: '',
        phone: '',
        headerText: '',
        footerText: '',
    });

    // --- Vista previa del recibo (clic para ampliar en portal) ---
    let cardEl = $state<HTMLDivElement | undefined>(undefined);
    let receiptEl = $state<HTMLDivElement | undefined>(undefined);
    let showReceiptModal = $state(false);
    let modalScale = $state(1);
    let fitScale = $state(0.5); // escala de ajuste para mostrar el recibo completo en la vista previa
    let receiptW = $state(550); // ancho natural del recibo
    let receiptH = $state(0); // alto natural del recibo

    const MAX_PREVIEW_W = 480; // ancho máximo de la vista previa
    const MAX_PREVIEW_H = 600; // alto máximo de la vista previa

    // --- Editor del mensaje de recordatorio (textarea simple) ---
    let reminderTextarea = $state<HTMLTextAreaElement | undefined>(undefined);

    // Variables disponibles para el constructor de mensajes
    const MESSAGE_VARIABLES: { id: string; label: string; icon: typeof User }[] = [
        { id: '{memberName}', label: 'Nombre Cliente', icon: User },
        { id: '{planName}', label: 'Plan', icon: Layers },
        { id: '{expiryDate}', label: 'Vencimiento', icon: Calendar },
        { id: '{daysText}', label: 'Días restantes', icon: Clock },
    ];

    const COMMON_EMOJIS = ['👋', '💪', '🏋️', '📅', '📆', '🔥', '✅', '⚠️', '💎', '🚀', '✨', '🥊', '🏃', '💰', '🎟️', '🔔'];

    // Plantillas listas para usar: el usuario elige una y se rellena el mensaje.
    const reminderTemplates: { id: string; name: string; emoji: string; body: string }[] = [
        {
            id: 'amigable',
            name: 'Amigable',
            emoji: '😊',
            body:
                "¡Hola {memberName}! 👋\n\nTu membresía *{planName}* está por vencer {daysText} 📅\n\n📆 Fecha: *{expiryDate}*\n\n💪 ¡No pares tu rutina! Renueva pronto.\n\n¡Te esperamos en el gimnasio! 🏋️",
        },
        {
            id: 'corto',
            name: 'Corto y directo',
            emoji: '⚡',
            body:
                "¡Hola {memberName}! Tu plan *{planName}* vence {daysText} ({expiryDate}). ⚠️\n\n💪 ¡Renueva y sigue entrenando! 🏋️",
        },
        {
            id: 'motivador',
            name: 'Motivador',
            emoji: '🔥',
            body:
                "¡Hola {memberName}! 👋\n\nTe recordamos que tu plan *{planName}* vence {daysText} 📆 (*{expiryDate}*).\n\n💥 Cada día cuenta: ¡renueva y no pierdas tu progreso! 🔥\n\n🚀 ¡Vamos por más! 🏋️",
        },
        {
            id: 'formal',
            name: 'Formal',
            emoji: '📋',
            body:
                "Estimado/a {memberName}:\n\nLe informamos que su membresía *{planName}* vence {daysText} ({expiryDate}).\n\nLe invitamos a renovar para continuar disfrutando del gimnasio. ✅",
        },
    ];

    const techStack = [
        { name: 'Go', version: '1.27', role: 'Backend Core' },
        { name: 'Wails v3', version: '3.0.0', role: 'Desktop Bridge' },
        { name: 'Svelte', version: '5.46 (runes)', role: 'Frontend Framework' },
        { name: 'TypeScript', version: '5.2', role: 'Type Safety' },
        { name: 'TailwindCSS', version: '3.4', role: 'Styling & UI' },
        { name: 'SQLite', version: '3 (modernc)', role: 'Local Database' },
        { name: 'Cloudflare', version: 'Worker + D1', role: 'Cloud Sync' },
        { name: 'Store', version: 'Svelte runes', role: 'Global State' },
        { name: 'jsPDF', version: '4.2', role: 'PDF Reports' },
    ];

    const implementations = [
        'Arquitectura Offline-First con SQLite',
        'Sincronización Híbrida (SQLite + Cloudflare D1)',
        'Sincronización de Huellas Biométricas en la Nube (D1)',
        'Control de Acceso basado en Roles (RBAC)',
        'Sistema de Auditoría y Logs de Acciones',
        'Registro Biométrico (DigitalPersona 4500)',
        'Impresión de Recibos Térmicos Personalizables',
        'Gestión de Copias de Seguridad (Backups)',
        'Notificaciones en Tiempo Real (Toasts & Audio)',
        'Keygen Tool con Licenciamiento ed25519',
        'Sistema de Validación de Hardware ID',
        'Layout Empresarial 100% Responsive',
        'Búsqueda Avanzada por Huella Dactilar',
    ];

    // Vista previa estilo WhatsApp: variables sustituidas con datos ficticios
    const reminderPreview = $derived(
        app.reminderMessage
            .replace(/{memberName}/g, 'Juan')
            .replace(/{planName}/g, 'Mensual Pro')
            .replace(/{expiryDate}/g, '15/Junio/2024')
            .replace(/{daysText}/g, 'en 2 días'),
    );

    // Tarjeta dimensionada al recibo ya escalado (ajuste) para que el marco coincida con la imagen.
    const cardStyle = $derived(`width: ${receiptW * fitScale}px; height: ${receiptH * fitScale}px;`);

    // Recibo escalado (ajuste) dentro de la tarjeta.
    const receiptStyle = $derived(
        `width: 550px; transform: scale(${fitScale}); transform-origin: top left;`,
    );

    // Recibo dentro del portal (escala mayor).
    const modalReceiptStyle = $derived(
        `width: 550px; transform: scale(${modalScale}); transform-origin: top left;`,
    );
    const modalCardStyle = $derived(`width: ${receiptW * modalScale}px; height: ${receiptH * modalScale}px;`);

    // Check if we need to warn about password setup (useSearchParams en React)
    $effect(() => {
        const query = router.querystring;
        void query;
        const setupPassword = new URLSearchParams(query ?? '').get('setupPassword');
        if (setupPassword === 'warn') {
            showPasswordSetup = true;
        }
    });

    // Initialize form when receiptSettings loads
    $effect(() => {
        const settings = app.receiptSettings;
        if (settings) {
            receiptForm = { ...settings };
        }
    });

    // Calcula la escala de ajuste para mostrar el recibo COMPLETO en la vista previa.
    function computeFit() {
        if (!receiptEl || activeTab !== 'receipt') return;
        const rw = receiptEl.offsetWidth || 550;
        const rh = receiptEl.offsetHeight;
        if (rw <= 0 || rh <= 0) return;
        receiptW = rw;
        receiptH = rh;
        // Ajustar al tamaño máximo de la vista previa (sin agrandar más allá del tamaño natural).
        fitScale = Math.min(MAX_PREVIEW_W / rw, MAX_PREVIEW_H / rh, 1);
    }

    // Abre el portal con el recibo mucho más grande.
    function openReceiptModal() {
        const availW = window.innerWidth * 0.92;
        const availH = window.innerHeight * 0.86;
        modalScale = Math.min(availW / Math.max(receiptW, 1), availH / Math.max(receiptH, 1), 1.6);
        showReceiptModal = true;
    }

    function closeReceiptModal() {
        showReceiptModal = false;
    }

    // Recalcula cuando cambian los ajustes del recibo o el tamaño del contenedor.
    $effect(() => {
        const settings = app.receiptSettings;
        const tab = activeTab;
        void settings;
        void tab;
        if (tab === 'receipt') {
            requestAnimationFrame(computeFit);
        }
    });

    // Observa cambios de tamaño del recibo (carga del logo, contenido) y de la ventana.
    $effect(() => {
        if (!receiptEl) return;
        const ro = new ResizeObserver(() => computeFit());
        ro.observe(receiptEl);
        const onResize = () => computeFit();
        window.addEventListener('resize', onResize);
        return () => {
            ro.disconnect();
            window.removeEventListener('resize', onResize);
        };
    });

    // Cerrar el portal del recibo con Escape.
    $effect(() => {
        if (!showReceiptModal) return;
        const onKey = (e: KeyboardEvent) => {
            if (e.key === 'Escape') closeReceiptModal();
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    });

    $effect(() => {
        loadPlans();
    });

    /** Equivalente a window.history.replaceState({}, '', '/') del original, pero en hash routing. */
    function clearPasswordQueryParam() {
        window.history.replaceState({}, '', `${window.location.pathname}#/`);
    }

    function closePasswordForm() {
        showPasswordForm = false;
        // React desmontaba el form: los campos volvían a quedar vacíos
        newPassword = '';
        confirmPassword = '';
        passwordError = '';
    }

    async function handlePasswordSetup(event: SubmitEvent) {
        event.preventDefault();
        passwordError = '';

        if (newPassword.length < 4) {
            passwordError = 'La contraseña debe tener al menos 4 caracteres.';
            return;
        }
        if (newPassword !== confirmPassword) {
            passwordError = 'Las contraseñas no coinciden.';
            return;
        }

        savingPassword = true;
        try {
            await UserService.UpdateUser({
                id: currentUser!.id,
                username: null,
                full_name: null,
                role: null,
                password: newPassword,
                is_active: null,
                photo_url: null,
                actor: { id: currentUser!.id, username: currentUser!.username },
            });

            toast.success('Contraseña configurada exitosamente');
            closePasswordForm();
            clearPasswordQueryParam();
            push('/');
        } catch (err) {
            passwordError = 'Error al guardar: ' + errMessage(err);
        } finally {
            savingPassword = false;
        }
    }

    async function loadPlans() {
        try {
            const data = (await SettingsService.GetPlans()) ?? [];
            plans = data.map((p) => ({
                id: p.id,
                name: p.name,
                price: p.price,
                duration_days: p.duration_days,
                sync_status: p.sync_status,
            }));
        } catch (error) {
            console.error('Error loading plans:', error);
        }
    }

    function handlePriceChange(id: string, newPrice: string) {
        // Allow empty string to clear the input
        if (newPrice === '') {
            plans = plans.map((p) => (p.id === id ? { ...p, price: '' } : p));
            return;
        }

        // Only allow valid numbers
        const parsed = parseFloat(newPrice);
        if (!isNaN(parsed)) {
            plans = plans.map((p) => (p.id === id ? { ...p, price: parsed } : p));
        }
    }

    async function savePrice(plan: PlanRow) {
        try {
            loading = true;
            await SettingsService.UpdatePlanPrice({ id: plan.id, price: plan.price as number });
            // Optional: Show success toast
        } catch (error) {
            console.error('Error updating price:', error);
            toast.error('Error al actualizar precio');
        } finally {
            loading = false;
        }
    }

    function handleReceiptChange(event: FieldEvent) {
        const { name, value } = event.currentTarget;
        receiptForm = { ...receiptForm, [name]: value };
    }

    function saveReceiptSettings() {
        app.setReceiptSettings(receiptForm);
        // Optional: Show success feedback
        const btn = document.getElementById('save-receipt-btn');
        if (btn) {
            const originalText = btn.innerText;
            btn.innerText = '¡Guardado!';
            btn.classList.add('bg-emerald-600');
            setTimeout(() => {
                btn.innerText = originalText;
                btn.classList.remove('bg-emerald-600');
            }, 2000);
        }
    }

    async function handleTestReminder() {
        if (app.whatsappStatus !== 'connected') {
            toast.error('WhatsApp no está conectado');
            return;
        }

        const phone = prompt('Ingresa un número de WhatsApp para la prueba (con código de área, ej: 50588888888):');
        if (!phone) return;

        const toastId = toast.loading('Enviando mensaje de prueba...');
        try {
            const testMessage =
                `*${receiptForm.gymName}* - PRUEBA\n\n` +
                app.reminderMessage
                    .replace(/{memberName}/g, 'Cliente de Prueba')
                    .replace(/{planName}/g, 'Plan Premium')
                    .replace(/{expiryDate}/g, format(addDays(new Date(), 30), 'dd/MMMM/yyyy', { locale: es }))
                    .replace(/{daysText}/g, 'en 30 días');

            await WhatsappService.SendWhatsAppDirect(phone.replace(/\D/g, ''), testMessage);

            toast.success('Mensaje de prueba enviado correctamente', { id: toastId });
        } catch (error) {
            console.error('Error sending test message:', error);
            toast.error('Error al enviar mensaje de prueba', { id: toastId });
        }
    }

    /** Inserta texto en la posición del cursor del textarea y sincroniza el store. */
    function insertIntoTextarea(content: string) {
        const ta = reminderTextarea;
        const current = app.reminderMessage ?? '';
        if (!ta) {
            app.setReminderMessage(current + content);
            return;
        }
        const start = ta.selectionStart ?? current.length;
        const end = ta.selectionEnd ?? current.length;
        const next = current.slice(0, start) + content + current.slice(end);
        app.setReminderMessage(next);
        // Restaura el cursor justo después del texto insertado.
        queueMicrotask(() => {
            ta.focus();
            const pos = start + content.length;
            ta.setSelectionRange(pos, pos);
        });
    }

    function selectTemplate(body: string) {
        app.setReminderMessage(body);
        queueMicrotask(() => reminderTextarea?.focus());
    }

    /**
     * Equivalente a `autoFocus` de React: el atributo HTML solo se aplica al cargar
     * la página, y este input se monta al abrir el modal.
     */
    function focusOnMount(node: HTMLInputElement) {
        node.focus();
    }

    function handleLogoUpload(event: LogoEvent) {
        const file = event.currentTarget.files?.[0];
        if (file) {
            const reader = new FileReader();
            reader.onloadend = () => {
                if (typeof reader.result === 'string') {
                    app.setLogo(reader.result);
                }
            };
            reader.readAsDataURL(file);
        }
    }
</script>

<div class="space-y-8 animate-in fade-in duration-500">
    <header>
        <h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100">Configuración</h1>
        <p class="text-slate-500 dark:text-slate-400">Administra los parámetros globales del sistema.</p>
    </header>

    <div class="flex flex-col lg:flex-row gap-8 items-start">
        <!-- Horizontal scrollable tabs for mobile/tablet - Vertical for desktop -->
        <nav class="lg:w-72 flex-shrink-0">
            <div
                class="flex lg:flex-col gap-1.5 overflow-x-auto lg:overflow-visible pb-2 lg:pb-0 scrollbar-thin scrollbar-thumb-slate-300 dark:scrollbar-thumb-slate-600"
            >
                <div class="text-[10px] uppercase font-black text-slate-400 dark:text-slate-500 px-4 mb-1 tracking-widest whitespace-nowrap lg:block hidden">
                    General
                </div>

                <button
                    type="button"
                    onclick={() => (activeTab = 'appearance')}
                    aria-pressed={activeTab === 'appearance'}
                    class={`flex items-center gap-3 px-4 py-3 rounded-xl font-medium transition-colors group border shrink-0 ${
                        activeTab === 'appearance'
                            ? 'bg-indigo-600/10 border-indigo-600/20 text-indigo-700 dark:text-indigo-300'
                            : 'bg-transparent border-transparent text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                    }`}
                >
                    <Monitor size={18} />
                    <span class="whitespace-nowrap">Apariencia</span>
                </button>

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'memberships')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'memberships'
                                ? 'bg-indigo-600/10 border-indigo-600/20 text-indigo-600 dark:text-indigo-400 shadow-sm shadow-indigo-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                        }`}
                    >
                        <DollarSign
                            size={20}
                            class={activeTab === 'memberships' ? 'text-indigo-600 dark:text-indigo-400' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Membresías</span>
                        {#if activeTab === 'memberships'}
                            <div class="ml-auto w-1.5 h-5 bg-indigo-600 dark:bg-indigo-400 rounded-full"></div>
                        {/if}
                    </button>
                {/if}

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'branding')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'branding'
                                ? 'bg-indigo-600/10 border-indigo-600/20 text-indigo-600 dark:text-indigo-400 shadow-sm shadow-indigo-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                        }`}
                    >
                        <Palette
                            size={20}
                            class={activeTab === 'branding' ? 'text-indigo-600 dark:text-indigo-400' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Personalización</span>
                        {#if activeTab === 'branding'}
                            <div class="ml-auto w-1.5 h-5 bg-indigo-600 dark:bg-indigo-400 rounded-full"></div>
                        {/if}
                    </button>
                {/if}

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'receipt')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'receipt'
                                ? 'bg-indigo-600/10 border-indigo-600/20 text-indigo-600 dark:text-indigo-400 shadow-sm shadow-indigo-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                        }`}
                    >
                        <Printer
                            size={20}
                            class={activeTab === 'receipt' ? 'text-indigo-600 dark:text-indigo-400' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Recibos</span>
                        {#if activeTab === 'receipt'}
                            <div class="ml-auto w-1.5 h-5 bg-indigo-600 dark:bg-indigo-400 rounded-full"></div>
                        {/if}
                    </button>
                {/if}

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'biometrics')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'biometrics'
                                ? 'bg-indigo-600/10 border-indigo-600/20 text-indigo-600 dark:text-indigo-400 shadow-sm shadow-indigo-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                        }`}
                    >
                        <Fingerprint
                            size={20}
                            class={activeTab === 'biometrics' ? 'text-indigo-600 dark:text-indigo-400' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Biometría</span>
                        {#if activeTab === 'biometrics'}
                            <div class="ml-auto w-1.5 h-5 bg-indigo-600 dark:bg-indigo-400 rounded-full"></div>
                        {/if}
                    </button>
                {/if}

                <div
                    class="text-[10px] uppercase font-black text-slate-400 dark:text-slate-500 px-4 mt-6 mb-1 tracking-widest whitespace-nowrap lg:block hidden"
                >
                    Avanzado
                </div>

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'data')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'data'
                                ? 'bg-rose-600/10 border-rose-600/20 text-rose-600 dark:text-rose-400 shadow-sm shadow-rose-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-rose-50 dark:hover:bg-rose-900/10 hover:text-rose-600 dark:hover:text-rose-400'
                        }`}
                    >
                        <Database
                            size={20}
                            class={activeTab === 'data' ? 'text-rose-600 dark:text-rose-400' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Datos</span>
                        {#if activeTab === 'data'}
                            <div class="ml-auto w-1.5 h-5 bg-rose-600 dark:bg-rose-400 rounded-full"></div>
                        {/if}
                    </button>
                {/if}

                {#if isAdmin}
                    <button
                        type="button"
                        onclick={() => (activeTab = 'info')}
                        class={`flex items-center gap-3 px-4 py-3 rounded-2xl font-bold transition-all group border shrink-0 ${
                            activeTab === 'info'
                                ? 'bg-slate-600/10 border-slate-600/20 text-slate-900 dark:text-slate-100 shadow-sm shadow-slate-500/10'
                                : 'bg-transparent border-transparent text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800/50 hover:text-slate-900 dark:hover:text-slate-200'
                        }`}
                    >
                        <Info
                            size={20}
                            class={activeTab === 'info' ? 'text-slate-900 dark:text-slate-100' : 'group-hover:scale-110 transition-transform'}
                        />
                        <span class="whitespace-nowrap">Info del Sistema</span>
                        {#if activeTab === 'info'}
                            <div class="ml-auto w-1.5 h-5 bg-slate-900 dark:bg-slate-100 rounded-full"></div>
                        {/if}
                    </button>
                {/if}
            </div>
        </nav>

        <!-- Main Content Area -->
        <div class="flex-1 w-full min-h-[500px]">
            {#if activeTab === 'appearance'}
                <div class="max-w-3xl space-y-5 animate-in fade-in duration-200">
                    <header>
                        <h2 class="text-xl font-semibold text-slate-900 dark:text-slate-100">Apariencia</h2>
                        <p class="mt-1 text-sm text-slate-600 dark:text-slate-400">
                            Elige cómo se muestra GymPro. La opción Sistema sigue el tema de Windows.
                        </p>
                    </header>

                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2" role="group" aria-label="Tema de la aplicación">
                        <button
                            type="button"
                            aria-pressed={app.theme === 'system'}
                            onclick={() => app.setTheme('system')}
                            class={`flex items-center gap-3 p-4 rounded-xl border text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                                app.theme === 'system'
                                    ? 'border-indigo-500 bg-indigo-50 text-indigo-800 dark:bg-indigo-500/10 dark:text-indigo-200'
                                    : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800'
                            }`}
                        >
                            <Monitor size={18} />
                            <span class="text-sm font-medium">Sistema</span>
                        </button>
                        <button
                            type="button"
                            aria-pressed={app.theme === 'light'}
                            onclick={() => app.setTheme('light')}
                            class={`flex items-center gap-3 p-4 rounded-xl border text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                                app.theme === 'light'
                                    ? 'border-indigo-500 bg-indigo-50 text-indigo-800 dark:bg-indigo-500/10 dark:text-indigo-200'
                                    : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800'
                            }`}
                        >
                            <Sun size={18} />
                            <span class="text-sm font-medium">Claro</span>
                        </button>
                        <button
                            type="button"
                            aria-pressed={app.theme === 'dark'}
                            onclick={() => app.setTheme('dark')}
                            class={`flex items-center gap-3 p-4 rounded-xl border text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                                app.theme === 'dark'
                                    ? 'border-indigo-500 bg-indigo-50 text-indigo-800 dark:bg-indigo-500/10 dark:text-indigo-200'
                                    : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800'
                            }`}
                        >
                            <Moon size={18} />
                            <span class="text-sm font-medium">Oscuro</span>
                        </button>
                    </div>
                </div>
            {/if}

            {#if isAdmin && activeTab === 'memberships'}
                <div class="space-y-6 animate-in fade-in duration-500">
                    <!-- Pricing Plans Section -->
                    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-emerald-50 to-teal-50 dark:from-emerald-900/20 dark:to-teal-900/20 flex items-center gap-3"
                        >
                            <div class="p-2 bg-emerald-100 dark:bg-emerald-500/10 rounded-lg text-emerald-600 dark:text-emerald-400">
                                <DollarSign size={24} />
                            </div>
                            <div>
                                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Precios de Membresía</h2>
                                <p class="text-xs text-slate-500 dark:text-slate-500">Gestiona los costos de los planes disponibles</p>
                            </div>
                        </div>

                        <div class="p-6">
                            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                                {#each plans as plan (plan.id)}
                                    <div
                                        class="bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-800/50 dark:to-slate-900/50 p-5 rounded-xl border border-slate-200 dark:border-slate-700/50 shadow-sm hover:shadow-md transition-shadow"
                                    >
                                        <div class="flex justify-between items-start mb-3">
                                            <span class="text-slate-800 dark:text-slate-200 font-bold text-base">{plan.name}</span>
                                            <span
                                                class="text-xs text-slate-500 dark:text-slate-400 bg-white dark:bg-slate-800 px-2 py-1 rounded-full border border-slate-200 dark:border-slate-700 font-medium"
                                            >
                                                {plan.duration_days} días
                                            </span>
                                        </div>
                                        <div class="flex items-center gap-2">
                                            <span class="text-slate-400 dark:text-slate-500 text-xl font-light">C$</span>
                                            <input
                                                type="number"
                                                value={plan.price}
                                                oninput={(e) => handlePriceChange(plan.id, e.currentTarget.value)}
                                                class="bg-transparent text-2xl font-bold text-emerald-600 dark:text-emerald-400 w-full focus:outline-none focus:border-b-2 border-emerald-300 dark:border-emerald-700"
                                            />
                                        </div>
                                        <button
                                            type="button"
                                            onclick={() => savePrice(plan)}
                                            disabled={loading}
                                            class="mt-3 w-full py-2 bg-indigo-600 hover:bg-indigo-700 disabled:bg-slate-300 dark:disabled:bg-slate-700 text-white rounded-lg font-medium text-sm transition-colors flex items-center justify-center gap-2"
                                        >
                                            <Save size={16} />
                                            {loading ? 'Guardando...' : 'Guardar'}
                                        </button>
                                    </div>
                                {/each}
                            </div>
                        </div>
                    </div>
                </div>
            {/if}

            {#if isAdmin && activeTab === 'info'}
                <div class="space-y-6 animate-in fade-in duration-500">
                    <!-- Tech Stack Section -->
                    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-indigo-50 to-purple-50 dark:from-indigo-900/20 dark:to-purple-900/20 flex items-center gap-3"
                        >
                            <div class="p-2 bg-indigo-100 dark:bg-indigo-500/10 rounded-lg text-indigo-600 dark:text-indigo-400">
                                <Cpu size={24} />
                            </div>
                            <div>
                                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Stack Tecnológico</h2>
                                <p class="text-xs text-slate-500 dark:text-slate-500">Tecnologías y versiones utilizadas en el sistema</p>
                            </div>
                        </div>

                        <div class="p-6">
                            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                                {#each techStack as tech (tech.name)}
                                    <div
                                        class="bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-800/50 dark:to-slate-900/50 p-4 rounded-xl border border-slate-200 dark:border-slate-700/50 shadow-sm hover:shadow-md transition-shadow"
                                    >
                                        <p class="text-indigo-600 dark:text-indigo-400 font-bold text-base mb-1">{tech.name}</p>
                                        <p class="text-slate-600 dark:text-slate-300 text-sm mb-2">{tech.role}</p>
                                        <p
                                            class="text-slate-400 dark:text-slate-500 text-xs font-mono bg-white dark:bg-slate-800 inline-block px-2 py-1 rounded"
                                        >
                                            {tech.version}
                                        </p>
                                    </div>
                                {/each}
                            </div>
                        </div>
                    </div>

                    <!-- Implemented Features Section -->
                    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-emerald-50 to-teal-50 dark:from-emerald-900/20 dark:to-teal-900/20 flex items-center gap-3"
                        >
                            <div class="p-2 bg-emerald-100 dark:bg-emerald-500/10 rounded-lg text-emerald-600 dark:text-emerald-400">
                                <Layers size={24} />
                            </div>
                            <div>
                                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Funcionalidades Implementadas</h2>
                                <p class="text-xs text-slate-500 dark:text-slate-500">Características completas del sistema</p>
                            </div>
                        </div>

                        <div class="p-6">
                            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                {#each implementations as item, index (index)}
                                    <div
                                        class="flex items-center gap-3 bg-slate-50 dark:bg-slate-800/50 p-4 rounded-xl border border-slate-200 dark:border-slate-700/50"
                                    >
                                        <CheckCircle2 size={20} class="text-emerald-500 flex-shrink-0" />
                                        <span class="text-sm text-slate-700 dark:text-slate-300 font-medium">{item}</span>
                                    </div>
                                {/each}
                            </div>
                        </div>
                    </div>

                    <!-- Service Status & Info Section -->
                    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
                        <!-- Service Status -->
                        <div class="lg:col-span-1">
                            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                                <div
                                    class="p-6 border-b border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 flex items-center gap-3"
                                >
                                    <div class="p-2 bg-emerald-100 dark:bg-emerald-500/10 rounded-lg text-emerald-600 dark:text-emerald-400">
                                        <CheckCircle2 size={20} />
                                    </div>
                                    <h3 class="font-bold text-slate-900 dark:text-slate-100">Estado de Servicios</h3>
                                </div>
                                <div class="p-6 space-y-4">
                                    <div class="flex justify-between items-center">
                                        <span class="text-sm text-slate-600 dark:text-slate-400">Base de Datos (SQLite)</span>
                                        <span
                                            class="px-3 py-1 bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 text-xs font-bold rounded-full"
                                        >
                                            Online
                                        </span>
                                    </div>
                                    <div class="flex justify-between items-center">
                                        <span class="text-sm text-slate-600 dark:text-slate-400">Puente Tauri (IPC)</span>
                                        <span
                                            class="px-3 py-1 bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 text-xs font-bold rounded-full"
                                        >
                                            Conectado
                                        </span>
                                    </div>
                                    <div class="flex justify-between items-center">
                                        <span class="text-sm text-slate-600 dark:text-slate-400">Servicio Biométrico</span>
                                        <span
                                            class="px-3 py-1 bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 text-xs font-bold rounded-full"
                                        >
                                            Activo
                                        </span>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Developer Info -->
                        <div class="lg:col-span-2">
                            <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                                <div
                                    class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-slate-50 to-gray-50 dark:from-slate-800/50 dark:to-slate-900/50"
                                >
                                    <h3 class="font-bold text-slate-900 dark:text-slate-100">Información del Sistema</h3>
                                    <p class="text-xs text-slate-500 dark:text-slate-500 mt-1">Detalles de la aplicación</p>
                                </div>
                                <div class="p-6">
                                    <div
                                        class="bg-gradient-to-br from-indigo-50 to-purple-50 dark:from-indigo-900/20 dark:to-purple-900/20 p-6 rounded-xl border border-indigo-200 dark:border-indigo-800/50"
                                    >
                                        <div class="flex items-center gap-3 mb-3">
                                            <Info size={24} class="text-indigo-600 dark:text-indigo-400" />
                                            <h4 class="font-bold text-lg text-indigo-700 dark:text-indigo-300">GymPro</h4>
                                        </div>
                                        <p class="text-sm text-slate-600 dark:text-slate-400 mb-2">
                                            Versión: <span class="font-semibold">v1.1.0</span>
                                        </p>
                                        <p class="text-sm text-slate-600 dark:text-slate-400 mb-4">
                                            Sistema de gestión de gimnasios con arquitectura moderna y funcionalidades completas.
                                        </p>
                                        <div class="pt-4 border-t border-indigo-200 dark:border-indigo-800">
                                            <p class="text-xs text-slate-500 dark:text-slate-400">Desarrollado por:</p>
                                            <p class="text-sm font-semibold text-indigo-600 dark:text-indigo-400">Pedro Luis Barrera Arostegui</p>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            {/if}

            {#if isAdmin && activeTab === 'branding'}
                <div class="space-y-6 animate-in fade-in duration-500">
                    <!-- App Name Section -->
                    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-indigo-50 to-purple-50 dark:from-indigo-900/20 dark:to-purple-900/20 flex items-center gap-3"
                        >
                            <div class="p-2 bg-indigo-100 dark:bg-indigo-500/10 rounded-lg text-indigo-600 dark:text-indigo-400">
                                <Palette size={24} />
                            </div>
                            <div>
                                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Identidad Visual</h2>
                                <p class="text-xs text-slate-500 dark:text-slate-500">Personaliza el logo y la apariencia del sistema</p>
                            </div>
                        </div>

                        <div class="p-6 space-y-8">
                            <!-- App Name -->
                            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                                <div>
                                    <label for="app-name-input" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                                        Nombre de la Aplicación
                                    </label>
                                    <input
                                        id="app-name-input"
                                        type="text"
                                        value={app.appName}
                                        oninput={(e) => app.setAppName(e.currentTarget.value)}
                                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 text-slate-900 dark:text-slate-100 transition-colors"
                                        placeholder="Ej: Malpaisillo Gym"
                                    />
                                    <p class="mt-2 text-xs text-slate-500 dark:text-slate-400">
                                        Este nombre aparecerá en la barra superior de la aplicación.
                                    </p>
                                </div>

                                <div>
                                    <label for="receipt-gym-name-input" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                                        Nombre del Gimnasio (Recibos)
                                    </label>
                                    <input
                                        id="receipt-gym-name-input"
                                        type="text"
                                        value={receiptForm.gymName}
                                        oninput={(e) => (receiptForm = { ...receiptForm, gymName: e.currentTarget.value })}
                                        onblur={() => app.setReceiptSettings(receiptForm)}
                                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-indigo-500 text-slate-900 dark:text-slate-100 transition-colors"
                                        placeholder="Ej: MALPAISILLO GYM"
                                    />
                                    <p class="mt-2 text-xs text-slate-500 dark:text-slate-400">
                                        Este nombre aparecerá en la cabecera de los recibos impresos.
                                    </p>
                                </div>
                            </div>

                            <!-- Logo Upload -->
                            <div>
                                <span class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-3">Logo del Gimnasio</span>
                                <div class="bg-slate-50 dark:bg-slate-800/50 p-6 rounded-xl border border-slate-200 dark:border-slate-700">
                                    <div class="flex flex-col md:flex-row items-start gap-6">
                                        <div
                                            class="w-40 h-40 rounded-xl border-2 border-dashed border-slate-300 dark:border-slate-600 flex items-center justify-center bg-white relative overflow-hidden flex-shrink-0 shadow-sm"
                                        >
                                            <img
                                                src={app.logo || '/logo.png'}
                                                alt="Logo Preview"
                                                class="max-w-full max-h-full object-contain p-3 relative z-10"
                                            />
                                        </div>

                                        <div class="flex-1 space-y-4">
                                            <p class="text-sm text-slate-600 dark:text-slate-400">
                                                Este logo se mostrará en la barra superior, reportes PDF y recibos impresos. Se recomienda usar una
                                                imagen PNG con fondo transparente.
                                            </p>

                                            <div class="flex flex-col gap-3">
                                                <label
                                                    for="logo-upload-input"
                                                    class="cursor-pointer inline-flex items-center justify-center gap-2 px-5 py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg transition-colors font-medium text-sm"
                                                >
                                                    <Upload size={16} />
                                                    Subir nueva imagen
                                                    <input
                                                        id="logo-upload-input"
                                                        type="file"
                                                        accept="image/*"
                                                        class="hidden"
                                                        onchange={handleLogoUpload}
                                                    />
                                                </label>

                                                {#if app.logo}
                                                    <button
                                                        type="button"
                                                        onclick={() => app.setLogo(null)}
                                                        class="inline-flex items-center gap-2 text-sm text-rose-500 hover:text-rose-600 hover:underline"
                                                        title="Eliminar logo personalizado"
                                                    >
                                                        <Trash2 size={16} />
                                                        Restaurar logo predeterminado
                                                    </button>
                                                {/if}
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            {/if}

            {#if isAdmin && activeTab === 'receipt'}
                <div class="space-y-6 animate-in fade-in duration-500">
                    <!-- Receipt Settings Header -->
                    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-blue-50 to-cyan-50 dark:from-blue-900/20 dark:to-cyan-900/20 flex items-center gap-3"
                        >
                            <div class="p-2 bg-blue-100 dark:bg-blue-500/10 rounded-lg text-blue-600 dark:text-blue-400">
                                <Printer size={24} />
                            </div>
                            <div>
                                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Configuración de Recibos</h2>
                                <p class="text-xs text-slate-500 dark:text-slate-500">Personaliza la información que aparece en los tickets</p>
                            </div>
                        </div>

                        <div class="p-6 grid grid-cols-1 lg:grid-cols-2 gap-8">
                            <!-- Form Section -->
                            <div class="space-y-4">
                                <div>
                                    <label for="gymName" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                                        Nombre del Gimnasio
                                    </label>
                                    <input
                                        type="text"
                                        id="gymName"
                                        name="gymName"
                                        value={receiptForm.gymName}
                                        oninput={handleReceiptChange}
                                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
                                        placeholder="Ej: MALPAISILLO GYM"
                                    />
                                </div>

                                <div>
                                    <label for="address" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Dirección</label>
                                    <input
                                        type="text"
                                        id="address"
                                        name="address"
                                        value={receiptForm.address}
                                        oninput={handleReceiptChange}
                                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
                                        placeholder="Ej: Dirección del local..."
                                    />
                                    <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Usa '|' para separar en múltiples líneas</p>
                                </div>

                                <div>
                                    <label for="phone" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Teléfono</label>
                                    <input
                                        type="text"
                                        id="phone"
                                        name="phone"
                                        value={receiptForm.phone}
                                        oninput={handleReceiptChange}
                                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
                                        placeholder="Ej: 8888-8888"
                                    />
                                </div>

                                <div class="grid grid-cols-2 gap-4">
                                    <div>
                                        <label for="headerText" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                                            Texto Encabezado
                                        </label>
                                        <input
                                            type="text"
                                            id="headerText"
                                            name="headerText"
                                            value={receiptForm.headerText}
                                            oninput={handleReceiptChange}
                                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
                                            placeholder="Ej: RECIBO"
                                        />
                                    </div>
                                    <div>
                                        <label for="footerText" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">
                                            Texto Pie de Página
                                        </label>
                                        <input
                                            type="text"
                                            id="footerText"
                                            name="footerText"
                                            value={receiptForm.footerText}
                                            oninput={handleReceiptChange}
                                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400"
                                            placeholder="Ej: ¡Gracias!"
                                        />
                                    </div>
                                </div>

                                <div class="pt-4 border-t border-slate-200 dark:border-slate-700">
                                    <div class="flex items-center justify-between mb-2">
                                        <span class="block text-sm font-semibold text-slate-700 dark:text-slate-300">
                                            Mensaje de Recordatorio de Vencimiento
                                        </span>
                                        <div class="flex items-center gap-1.5">
                                            <div
                                                class={`w-2 h-2 rounded-full ${app.whatsappStatus === 'connected' ? 'bg-emerald-500 animate-pulse' : 'bg-slate-300'}`}
                                            ></div>
                                            <span class="text-[10px] font-bold uppercase tracking-wider text-slate-400">
                                                WhatsApp {app.whatsappStatus === 'connected' ? 'Activo' : 'Inactivo'}
                                            </span>
                                        </div>
                                    </div>

                                    <!-- Plantillas listas para usar -->
                                    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 mb-3">
                                        {#each reminderTemplates as t (t.id)}
                                            <button
                                                type="button"
                                                onclick={() => selectTemplate(t.body)}
                                                class="flex flex-col items-center justify-center gap-1 p-3 rounded-xl border text-center transition-all hover:scale-[1.02] bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 hover:border-indigo-400 dark:hover:border-indigo-500 hover:shadow-md"
                                            >
                                                <span class="text-xl leading-none">{t.emoji}</span>
                                                <span class="text-[11px] font-bold text-slate-600 dark:text-slate-300">{t.name}</span>
                                            </button>
                                        {/each}
                                    </div>

                                    <div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl overflow-hidden shadow-sm">
                                        <!-- Toolbar -->
                                        <div
                                            class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-800 p-2 flex flex-wrap gap-2 items-center"
                                        >
                                            <div class="flex items-center gap-1 pr-2 border-r border-slate-200 dark:border-slate-700">
                                                {#each COMMON_EMOJIS.slice(0, 8) as emoji (emoji)}
                                                    <button
                                                        type="button"
                                                        onclick={() => insertIntoTextarea(emoji)}
                                                        class="w-8 h-8 flex items-center justify-center hover:bg-white dark:hover:bg-slate-700 rounded-lg transition-colors text-lg"
                                                        title="Insertar emoji"
                                                    >
                                                        {emoji}
                                                    </button>
                                                {/each}
                                            </div>

                                            <div class="flex flex-wrap gap-1.5 pl-1">
                                                {#each MESSAGE_VARIABLES as v (v.id)}
                                                    <button
                                                        type="button"
                                                        onclick={() => insertIntoTextarea(v.id)}
                                                        class="inline-flex items-center gap-1.5 px-2 py-1 bg-indigo-50 dark:bg-indigo-900/20 text-indigo-600 dark:text-indigo-400 rounded-md text-[11px] font-bold border border-indigo-100 dark:border-indigo-800/50 hover:bg-indigo-100 dark:hover:bg-indigo-900/40 transition-colors"
                                                    >
                                                        <!-- svelte-ignore svelte_component_deprecated -->
                                                        <svelte:component this={v.icon} size={14} />
                                                        {v.label}
                                                    </button>
                                                {/each}
                                            </div>
                                        </div>

                                        <!-- Editor: textarea simple (sin chips) -->
                                        <div class="relative font-sans bg-white dark:bg-slate-900 p-4">
                                            <textarea
                                                bind:this={reminderTextarea}
                                                bind:value={app.reminderMessage}
                                                rows="6"
                                                placeholder="Escribe el mensaje de recordatorio... Elige una plantilla o usa los botones de arriba para insertar datos del cliente."
                                                class="w-full outline-none text-sm dark:text-slate-200 whitespace-pre-wrap break-words custom-scrollbar resize-y bg-transparent"
                                            ></textarea>
                                        </div>

                                        <!-- WhatsApp Style Preview -->
                                        <div class="bg-slate-100/50 dark:bg-slate-950/50 p-4 border-t border-slate-200 dark:border-slate-800">
                                            <p
                                                class="text-[10px] font-black uppercase tracking-widest text-slate-400 mb-3 flex items-center gap-2"
                                            >
                                                <MessageSquare size={12} />
                                                Vista Previa WhatsApp
                                            </p>
                                            <div
                                                class="max-w-[85%] bg-white dark:bg-[#1f2c33] rounded-xl rounded-tl-none p-3 shadow-sm border border-slate-200/50 dark:border-slate-700/30 relative"
                                            >
                                                <!-- WhatsApp Bubble Tail -->
                                                <div
                                                    class="absolute top-0 -left-2 w-0 h-0 border-[8px] border-transparent border-t-white dark:border-t-[#1f2c33]"
                                                ></div>

                                                <div class="text-sm dark:text-slate-200 whitespace-pre-wrap break-words">
                                                    <span class="font-bold block mb-1">*{receiptForm.gymName || 'Gimnasio'}* - Recordatorio</span>
                                                    {#each reminderPreview.split(/(\*[^*]+\*)/) as part, i (i)}
                                                        {@const isBold = part.startsWith('*') && part.endsWith('*')}
                                                        {#if isBold}
                                                            <span class="font-bold">{part.slice(1, -1)}</span>
                                                        {:else}
                                                            {part}
                                                        {/if}
                                                    {/each}
                                                </div>
                                                <div class="flex justify-end mt-1">
                                                    <span class="text-[10px] text-slate-400 flex items-center gap-1">
                                                        10:45 AM
                                                        <svg
                                                            width="16"
                                                            height="11"
                                                            viewBox="0 0 16 11"
                                                            fill="none"
                                                            xmlns="http://www.w3.org/2000/svg"
                                                            class="text-sky-500"
                                                        >
                                                            <path
                                                                d="M11.0001 1.5L5.50006 7L2.50006 4"
                                                                stroke="currentColor"
                                                                stroke-width="1.5"
                                                                stroke-linecap="round"
                                                                stroke-linejoin="round"
                                                            />
                                                            <path
                                                                d="M14.0001 1.5L8.50006 7"
                                                                stroke="currentColor"
                                                                stroke-width="1.5"
                                                                stroke-linecap="round"
                                                                stroke-linejoin="round"
                                                            />
                                                        </svg>
                                                    </span>
                                                </div>
                                            </div>
                                        </div>
                                    </div>

                                    <div class="mt-3 flex flex-wrap gap-2 items-center justify-between">
                                        <div
                                            class="flex items-start gap-2 p-3 bg-amber-50 dark:bg-amber-900/10 rounded-lg border border-amber-200 dark:border-amber-800/30 flex-1"
                                        >
                                            <Info size={16} class="text-amber-600 dark:text-amber-500 mt-0.5 flex-shrink-0" />
                                            <p class="text-[11px] text-amber-700 dark:text-amber-400 leading-relaxed">
                                                <strong>Nota:</strong>
                                                Las etiquetas de color en el mensaje serán reemplazadas automáticamente por la información real del
                                                cliente al momento del envío. El texto entre asteriscos (ej: *negrita*) se mostrará en negrita en
                                                WhatsApp.
                                            </p>
                                        </div>

                                        <button
                                            type="button"
                                            onclick={handleTestReminder}
                                            disabled={app.whatsappStatus !== 'connected'}
                                            class="flex items-center gap-2 px-4 py-2.5 bg-emerald-600 hover:bg-emerald-700 disabled:bg-slate-300 dark:disabled:bg-slate-800 text-white rounded-xl text-xs font-bold transition-all shadow-lg shadow-emerald-600/10"
                                        >
                                            <MessageSquare size={14} />
                                            Enviar Prueba
                                        </button>
                                    </div>
                                </div>

                                <div class="pt-4">
                                    <button
                                        type="button"
                                        id="save-receipt-btn"
                                        onclick={saveReceiptSettings}
                                        class="w-full py-2.5 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors flex items-center justify-center gap-2"
                                    >
                                        <Save size={18} />
                                        Guardar Cambios
                                    </button>
                                </div>
                            </div>

                            <!-- Preview Section -->
                            <div class="flex flex-col gap-3">
                                <div class="flex items-center justify-between">
                                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                                        <FileText size={20} />
                                        Vista Previa
                                    </h3>
                                    <span class="text-xs text-slate-500 dark:text-slate-400">
                                        Haz clic para ampliar
                                    </span>
                                </div>

                                <p class="text-xs text-slate-500 dark:text-slate-400">
                                    Vista previa ajustada al tamaño del recibo. Haz clic en ella para verla mucho más grande.
                                </p>

                                <!-- Marco ajustado a la imagen del recibo (clic para abrir el portal) -->
                                <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
                                <div
                                    role="button"
                                    tabindex={0}
                                    onclick={openReceiptModal}
                                    onkeydown={(e: KeyboardEvent) => {
                                        if (e.key === 'Enter' || e.key === ' ') {
                                            e.preventDefault();
                                            openReceiptModal();
                                        }
                                    }}
                                    class="relative w-fit mx-auto cursor-zoom-in rounded-2xl border border-slate-300 dark:border-slate-700 bg-gradient-to-br from-slate-100 to-slate-200 dark:from-slate-800 dark:to-slate-900 p-4 shadow-inner transition-transform hover:scale-[1.01]"
                                >
                                    <!-- Fondo con patrón -->
                                    <div
                                        class="absolute inset-0 opacity-5 pointer-events-none rounded-2xl"
                                        style="background-image: radial-gradient(circle at 2px 2px, currentColor 1px, transparent 0); background-size: 20px 20px;"
                                    ></div>

                                    <!-- Tarjeta dimensionada al recibo ya escalado -->
                                    <div
                                        bind:this={cardEl}
                                        class="relative bg-white rounded-sm shadow-2xl overflow-hidden"
                                        style={cardStyle}
                                    >
                                        <div
                                            bind:this={receiptEl}
                                            class="absolute left-0 top-0"
                                            style={receiptStyle}
                                        >
                                            <Receipt logo={app.logo} settings={receiptForm} />
                                        </div>
                                    </div>

                                    <!-- Indicador de ampliar -->
                                    <div
                                        class="absolute bottom-2 right-2 bg-indigo-600/90 text-white px-2.5 py-1 rounded-full text-xs font-bold flex items-center gap-1.5 shadow-lg backdrop-blur-sm pointer-events-none"
                                    >
                                        <ZoomIn size={14} />
                                        Ampliar
                                    </div>
                                </div>
                            </div>

                            <!-- Portal: recibo mucho más grande -->
                            {#if showReceiptModal}
                                <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
                                <div
                                    class="fixed inset-0 z-[70] bg-black/80 backdrop-blur-sm flex items-center justify-center p-4"
                                    role="presentation"
                                    onclick={closeReceiptModal}
                                >
                                    <button
                                        type="button"
                                        class="fixed top-4 right-4 z-[71] p-2 rounded-full bg-white/10 text-white hover:bg-white/20 transition-colors"
                                        title="Cerrar"
                                        onclick={closeReceiptModal}
                                    >
                                        <X size={22} />
                                    </button>

                                    <div
                                        class="bg-white rounded-xl shadow-2xl overflow-auto custom-scrollbar"
                                        style="max-width: 92vw; max-height: 86vh;"
                                        role="dialog"
                                        aria-modal="true"
                                        aria-label="Vista ampliada del recibo"
                                        tabindex={0}
                                        onclick={(e) => e.stopPropagation()}
                                    >
                                        <!-- Sizer dimensionado al recibo escalado -->
                                        <div
                                            class="relative"
                                            style={`width: ${receiptW * modalScale}px; height: ${receiptH * modalScale}px;`}
                                        >
                                            <div
                                                class="absolute left-0 top-0"
                                                style={modalReceiptStyle}
                                            >
                                                <Receipt logo={app.logo} settings={receiptForm} />
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            {/if}
                        </div>
                    </div>
                </div>
            {/if}

            <!-- Biometrics Tab - Admin only -->
            {#if isAdmin && activeTab === 'biometrics'}
                <div class="space-y-6 animate-in fade-in duration-500 w-full">
                    <div
                        class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800/80 overflow-hidden shadow-xl shadow-slate-100 dark:shadow-none transition-all"
                    >
                        <!-- Header -->
                        <div
                            class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-indigo-50/50 to-purple-50/50 dark:from-indigo-950/20 dark:to-purple-950/20 flex flex-wrap gap-4 items-center justify-between"
                        >
                            <div class="flex items-center gap-4">
                                <div
                                    class="w-12 h-12 rounded-2xl flex items-center justify-center bg-indigo-500/10 border border-indigo-500/20 text-indigo-500 shadow-md shadow-indigo-500/10"
                                >
                                    <Fingerprint size={24} />
                                </div>
                                <div>
                                    <h2 class="text-xl font-black text-slate-900 dark:text-slate-100">Configuración Biométrica</h2>
                                    <p class="text-xs text-slate-500 dark:text-slate-400">
                                        Personaliza el comportamiento del lector de huellas DigitalPersona U.are.U 4500
                                    </p>
                                </div>
                            </div>
                        </div>

                        <!-- Content -->
                        <div class="p-8 space-y-8">
                            <div class="max-w-3xl mx-auto space-y-8">
                                <!-- Mode Selection -->
                                <div class="space-y-4">
                                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400">
                                        Modo de Registro de Huellas (Opción A)
                                    </h3>
                                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                        <!-- High Quality option (4 steps) -->
                                        <button
                                            type="button"
                                            onclick={() => {
                                                app.setFingerprintSteps(4);
                                                toast.success('Modo de registro de alta calidad (4 capturas) seleccionado');
                                            }}
                                            class={`flex flex-col text-left p-5 rounded-2xl border-2 transition-all shadow-sm ${
                                                app.fingerprintSteps === 4
                                                    ? 'bg-indigo-500/5 border-indigo-500 shadow-indigo-500/5'
                                                    : 'bg-slate-50/50 dark:bg-slate-800/20 border-slate-200 dark:border-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800'
                                            }`}
                                        >
                                            <div class="flex items-center justify-between w-full mb-3">
                                                <span class="font-bold text-slate-900 dark:text-slate-100 text-base">Modo Recomendado (Fusión)</span>
                                                <span
                                                    class={`px-2.5 py-0.5 rounded-full text-[10px] font-black uppercase ${
                                                        app.fingerprintSteps === 4
                                                            ? 'bg-indigo-500 text-white'
                                                            : 'bg-slate-200 dark:bg-slate-700 text-slate-500 dark:text-slate-400'
                                                    }`}
                                                >
                                                    4 Capturas
                                                </span>
                                            </div>
                                            <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
                                                Captura 4 veces la huella. El sistema realiza una consolidación biométrica para eliminar ruido y
                                                garantizar un reconocimiento impecable del 99.9% a diario en la puerta de acceso.
                                            </p>
                                        </button>

                                        <!-- Fast option (1 step) -->
                                        <button
                                            type="button"
                                            onclick={() => {
                                                app.setFingerprintSteps(1);
                                                toast.success('Modo de registro rápido (1 captura) seleccionado');
                                            }}
                                            class={`flex flex-col text-left p-5 rounded-2xl border-2 transition-all shadow-sm ${
                                                app.fingerprintSteps === 1
                                                    ? 'bg-indigo-500/5 border-indigo-500 shadow-indigo-500/5'
                                                    : 'bg-slate-50/50 dark:bg-slate-800/20 border-slate-200 dark:border-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800'
                                            }`}
                                        >
                                            <div class="flex items-center justify-between w-full mb-3">
                                                <span class="font-bold text-slate-900 dark:text-slate-100 text-base">Modo Rápido / Exprés</span>
                                                <span
                                                    class={`px-2.5 py-0.5 rounded-full text-[10px] font-black uppercase ${
                                                        app.fingerprintSteps === 1
                                                            ? 'bg-indigo-500 text-white'
                                                            : 'bg-slate-200 dark:bg-slate-700 text-slate-500 dark:text-slate-400'
                                                    }`}
                                                >
                                                    1 Captura
                                                </span>
                                            </div>
                                            <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
                                                Toma la primera imagen y guarda el registro inmediatamente (en 1 segundo). Es ideal para un registro
                                                super ágil, pero es susceptible a fallas de lectura en accesos si el dedo se coloca inclinado.
                                            </p>
                                        </button>
                                    </div>
                                </div>

                                <!-- Intelligent UX Features (Option B highlights) -->
                                <div class="space-y-4 pt-4 border-t border-slate-200 dark:border-slate-800">
                                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400">
                                        Mejoras de Experiencia Implementadas (Opción B)
                                    </h3>
                                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                        <div
                                            class="p-5 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 flex gap-4"
                                        >
                                            <div
                                                class="w-10 h-10 rounded-xl bg-indigo-500/10 text-indigo-500 flex items-center justify-center shrink-0"
                                            >
                                                <MousePointer2 size={20} />
                                            </div>
                                            <div>
                                                <h4 class="text-sm font-bold text-slate-900 dark:text-slate-200 mb-1">
                                                    Flujo Manos Libres (Auto-avance)
                                                </h4>
                                                <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
                                                    El modal detecta automáticamente cuando el sensor se libera (levantas el dedo) para pasar al
                                                    siguiente paso sin tener que hacer clics manuales.
                                                </p>
                                            </div>
                                        </div>

                                        <div
                                            class="p-5 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 flex gap-4"
                                        >
                                            <div
                                                class="w-10 h-10 rounded-xl bg-indigo-500/10 text-indigo-500 flex items-center justify-center shrink-0"
                                            >
                                                <Info size={20} />
                                            </div>
                                            <div>
                                                <h4 class="text-sm font-bold text-slate-900 dark:text-slate-200 mb-1">
                                                    Confirmación Acústica (Sonidos)
                                                </h4>
                                                <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
                                                    Se emiten sonidos interactivos (bips) en momentos clave de la lectura para guiar al usuario sin
                                                    obligarlo a mirar la pantalla.
                                                </p>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Footer Info -->
                        <div
                            class="p-5 bg-slate-50 dark:bg-slate-950/40 border-t border-slate-200 dark:border-slate-800 flex flex-wrap items-center gap-4 justify-between"
                        >
                            <div
                                class="flex flex-wrap items-center gap-2 text-xs text-slate-500 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 w-fit px-4 py-2 rounded-full shadow-sm"
                            >
                                <Cpu size={12} class="text-indigo-500" />
                                <span class="font-semibold text-slate-600 dark:text-slate-400">Driver:</span>
                                <span>DigitalPersona SDK (dpfj.dll)</span>
                                <span class="w-1 h-1 rounded-full bg-slate-300 dark:bg-slate-700"></span>
                                <span class="font-semibold text-slate-600 dark:text-slate-400">Hardware:</span>
                                <span>U.are.U 4500 o compatible</span>
                            </div>
                        </div>
                    </div>
                </div>
            {/if}

            <!-- Data Management Tab - Admin only -->
            {#if isAdmin && activeTab === 'data'}
                <DataManagement />
            {/if}
        </div>
    </div>
</div>

<!-- Password Setup Warning Modal - optional for default admin -->
{#if showPasswordSetup && currentUser}
    <div class="fixed inset-0 z-[70] flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm animate-in fade-in duration-300">
        <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-md shadow-2xl border border-amber-200 dark:border-amber-800 animate-in zoom-in-95 duration-200">
            <div class="p-6 text-center">
                <div class="mx-auto w-16 h-16 rounded-full bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center mb-4 animate-pulse">
                    <Lock size={32} class="text-amber-600 dark:text-amber-400" />
                </div>
                <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100 mb-2">⚠️ Sin contraseña configurada</h3>
                <p class="text-sm text-slate-600 dark:text-slate-400 mb-1">
                    Estás usando la cuenta <strong>{currentUser.full_name}</strong> sin contraseña.
                </p>
                <p class="text-xs text-amber-600 dark:text-amber-400 mb-6 font-medium">
                    Por seguridad, te recomendamos configurar una contraseña.
                </p>

                <div class="flex flex-col gap-3">
                    <button
                        type="button"
                        onclick={() => {
                            showPasswordSetup = false;
                            showPasswordForm = true;
                        }}
                        class="w-full px-4 py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium transition-colors flex items-center justify-center gap-2"
                    >
                        <Lock size={16} />
                        Configurar contraseña
                    </button>
                    <button
                        type="button"
                        onclick={() => {
                            showPasswordSetup = false;
                            clearPasswordQueryParam();
                        }}
                        class="w-full px-4 py-2.5 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-lg font-medium transition-colors"
                    >
                        Continuar sin contraseña
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<!-- Password Setup Form Modal - shown when user chooses to set password -->
{#if showPasswordForm && currentUser}
    <div class="fixed inset-0 z-[70] flex items-center justify-center p-4 bg-black/70 backdrop-blur-sm animate-in fade-in duration-300">
        <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl w-full max-w-md shadow-2xl border border-slate-200 dark:border-slate-800 animate-in zoom-in-95 duration-200">
            <div class="p-6">
                <div class="flex items-center justify-between mb-4">
                    <h3 class="text-lg font-bold text-slate-900 dark:text-slate-100">Configurar contraseña</h3>
                    <button
                        type="button"
                        onclick={closePasswordForm}
                        class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                    >
                        ✕
                    </button>
                </div>

                <form onsubmit={handlePasswordSetup} class="space-y-4">
                    {#if passwordError}
                        <div class="bg-rose-50 dark:bg-rose-900/20 text-rose-600 dark:text-rose-400 p-2 rounded-lg text-xs">
                            {passwordError}
                        </div>
                    {/if}
                    <div>
                        <label for="new-password" class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">Nueva contraseña</label>
                        <input
                            type="password"
                            id="new-password"
                            bind:value={newPassword}
                            class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                            placeholder="Mínimo 4 caracteres"
                            required
                            use:focusOnMount
                        />
                    </div>
                    <div>
                        <label for="confirm-password" class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1">
                            Confirmar contraseña
                        </label>
                        <input
                            type="password"
                            id="confirm-password"
                            bind:value={confirmPassword}
                            class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg px-3 py-2 outline-none focus:ring-2 focus:ring-indigo-500"
                            placeholder="Repite la contraseña"
                            required
                        />
                    </div>
                    <button
                        type="submit"
                        disabled={savingPassword}
                        class="w-full px-4 py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50"
                    >
                        {savingPassword ? 'Guardando...' : 'Configurar contraseña'}
                    </button>
                </form>
            </div>
        </div>
    </div>
{/if}
