<script lang="ts">
    import { untrack } from 'svelte';
    import { Search, User, UserPlus, Phone, Fingerprint, X, ChevronDown, Edit, Trash2, Filter, Users, AlertTriangle } from 'lucide-svelte';
    import { format, parseISO, isValid, differenceInMonths, isBefore, startOfToday } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { toast } from 'svelte-sonner';
    import { CoreService, MemberService, AttendanceService } from '../../bindings/gympro';
    import { playSound } from '../lib/audio';
    import { app } from '../lib/app-store.svelte';
    import { onEvent } from '../lib/events';
    import { errMessage } from '../lib/errors';
    import type { MemberListItem, PaginatedMembers } from '../lib/types';
    import DatePicker from '../components/ui/DatePicker.svelte';
    import Pagination from '../components/ui/Pagination.svelte';
    import ExportImportActions from '../components/ui/ExportImportActions.svelte';
    import FingerprintModal from '../components/FingerprintModal.svelte';
    import ImportMembersModal from '../components/members/ImportMembersModal.svelte';

    interface NewClientState {
        fullName: string;
        phone: string;
        sex: string;
        fingerprint: string;
        registrationDate: string;
    }

    interface DeleteConfirmState {
        isOpen: boolean;
        memberId: string | null;
        isBulk: boolean;
        bulkText?: string;
        hasActivePayment?: boolean;
        isInactiveCleanup?: boolean;
        confirmStep: number;
    }

    const emptyClient = (): NewClientState => ({
        fullName: '',
        phone: '',
        sex: '',
        fingerprint: '',
        registrationDate: format(new Date(), 'yyyy-MM-dd'),
    });

    let paginatedData = $state<PaginatedMembers | null>(null);
    let currentPage = $state(1);

    const savedPageSize = localStorage.getItem('members_page_size');
    let pageSize = $state(savedPageSize ? parseInt(savedPageSize) : 25);

    let isModalOpen = $state(false);
    let isImportModalOpen = $state(false);
    let editingId = $state<string | null>(null);
    let searchTerm = $state('');
    let filterStatus = $state<'active' | 'inactive' | 'all'>('all');
    let inactiveMonths = $state<number | null>(null);
    let newClient = $state<NewClientState>(emptyClient());
    let showFiltersPopover = $state(false);
    // La tarjeta de la tabla usa overflow:hidden (efecto glossy), así que el
    // popover de "Vencidos" se dibuja en una capa fija anclada al botón para que
    // no se recorte en pantallas bajas (WXGA 1366x768).
    let filterAnchorEl = $state<HTMLDivElement | undefined>(undefined);
    let filterPopoverPos = $state({ top: 0, right: 0, maxHeight: 320, flipped: false });
    let isSearchFocused = $state(false);

    let isSubmitting = $state(false);

    // Fingerprint Modal State
    let isFingerprintModalOpen = $state(false);
    let fingerprintTargetMember = $state<{ id: string; name: string } | null>(null);
    let isCapturingNewClient = $state(false);

    let isProcessingFingerprint = $state(false);

    // Derived data - must be defined before effects
    const members = $derived(paginatedData?.members || []);

    let deleteConfirm = $state<DeleteConfirmState>({
        isOpen: false,
        memberId: null,
        isBulk: false,
        confirmStep: 1,
    });

    // Popover de filtros "Vencidos": se abre en capa fija y se coloca respecto
    // al botón, volteando hacia arriba si no cabe debajo del viewport.
    function openFilterPopover() {
        showFiltersPopover = true;
        requestAnimationFrame(positionFilterPopover);
    }

    function positionFilterPopover() {
        if (!filterAnchorEl) return;
        const margin = 12;
        const width = 300;
        const estimatedHeight = 300;
        const rect = filterAnchorEl.getBoundingClientRect();
        const right = Math.max(margin, Math.min(window.innerWidth - rect.right, window.innerWidth - width - margin));
        let top = rect.bottom + margin;
        let flipped = false;
        if (top + estimatedHeight > window.innerHeight - margin) {
            top = Math.max(margin, rect.top - estimatedHeight - margin);
            flipped = true;
        }
        filterPopoverPos = {
            top,
            right,
            maxHeight: Math.max(180, window.innerHeight - top - margin),
            flipped,
        };
    }

    $effect(() => {
        if (!showFiltersPopover) return;
        const onResize = () => positionFilterPopover();
        window.addEventListener('resize', onResize);
        return () => window.removeEventListener('resize', onResize);
    });

    // Handle Fingerprint Search Mode
    $effect(() => {
        const fpModalOpen = isFingerprintModalOpen;
        const formModalOpen = isModalOpen;
        const searchFocused = isSearchFocused;

        let isActive = true;
        let unlistenFn: (() => void) | undefined;

        const setupScanning = () => {
            // Solo escucha si no hay modales abiertos que necesiten el lector, y el buscador tiene el foco
            if (!fpModalOpen && !formModalOpen && searchFocused) {
                app.setSensorMode('identification');
                try {
                    const unlisten = onEvent<string>('fingerprint-scanned', async (template) => {
                        if (!isActive) return;

                        isProcessingFingerprint = true;
                        let toastId: string | number | undefined;
                        try {
                            toastId = toast.loading('Buscando cliente por huella...');
                            const member = await AttendanceService.IdentifyMemberByFingerprint(template);

                            toast.dismiss(toastId);
                            playSound('success');
                            toast.success(`Cliente encontrado: ${member!.full_name}`);

                            // Rellena el buscador con el nombre encontrado
                            searchTerm = member!.full_name;
                        } catch (error) {
                            if (toastId) toast.dismiss(toastId);
                            console.error('Error identifying member:', error);
                            playSound('error');
                            toast.error('Huella no reconocida o no registrada');
                        } finally {
                            // Desactiva la retroalimentación visual después de un momento
                            setTimeout(() => (isProcessingFingerprint = false), 1500);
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
                // Si hay un modal abierto, asegúrate de que el modo no sea de identificación
                if (!fpModalOpen) {
                    app.setSensorMode('attendance');
                }
            }
        };

        setupScanning();

        return () => {
            isActive = false;
            if (unlistenFn) unlistenFn();

            // Reset to attendance when unmounting or changing state
            // But only if we are NOT transitioning to the Fingerprint Modal (enrollment)
            if (!isFingerprintModalOpen) {
                app.setSensorMode('attendance');
            }
        };
    });

    // Cache para almacenar datos paginados y evitar recargas innecesarias
    let membersCache: Record<string, PaginatedMembers> = {};

    async function fetchMembers(page = 1, search = '') {
        try {
            // Crear una clave única para el caché basada en los parámetros de búsqueda
            const cacheKey = `${page}_${pageSize}_${search || ''}`;

            // Verificar si los datos ya están en caché y evitar recarga
            if (membersCache[cacheKey]) {
                console.log('[MembersPage] Using cached data for:', { page, pageSize, search });
                paginatedData = membersCache[cacheKey];
                return;
            }

            const result = await MemberService.GetMembersPaginated(page, pageSize, search || null);

            // Almacenar en caché los datos recibidos
            if (result) {
                membersCache[cacheKey] = result;
                paginatedData = result;
            }
        } catch (error) {
            console.error('Error fetching members:', error);
            toast.error('Error al cargar clientes');
        }
    }

    $effect(() => {
        const trigger = app.refreshTrigger;
        const page = currentPage;
        const size = pageSize;
        void trigger;
        void size;
        membersCache = {};
        untrack(() => {
            void fetchMembers(page, searchTerm);
        });
    });

    // Debounced search (en el original el fetch se dispara en cada cambio de término)
    $effect(() => {
        const term = searchTerm;
        currentPage = 1;
        membersCache = {};
        untrack(() => {
            void fetchMembers(1, term);
        });
    });

    function handlePageChange(page: number) {
        // Verificar si la página ya tiene datos en caché antes de cambiar
        const cacheKey = `${page}_${pageSize}_${searchTerm || ''}`;
        if (membersCache[cacheKey]) {
            currentPage = page;
        } else {
            currentPage = page;
            void fetchMembers(page, searchTerm);
        }
    }

    function handlePageSizeChange(newSize: number) {
        // Limpiar caché al cambiar el tamaño de página para evitar inconsistencias
        membersCache = {};
        pageSize = newSize;
        localStorage.setItem('members_page_size', newSize.toString());
        currentPage = 1;
    }

    // Client-side filters for status (search is now server-side)
    const filteredMembers = $derived(
        members.filter((member) => {
            // For filtering purposes, we need to calculate the REAL active status based on dates
            let isActuallyActive = false;

            if (member.last_payment_expiry_date) {
                const expiryDate = parseISO(member.last_payment_expiry_date);
                if (isValid(expiryDate) && !isBefore(expiryDate, startOfToday())) {
                    isActuallyActive = true;
                }
            } else {
                isActuallyActive = false;
            }

            const isActive = isActuallyActive;

            if (filterStatus === 'active') return isActive === true;
            if (filterStatus === 'inactive') {
                if (!isActuallyActive) {
                    if (inactiveMonths !== null) {
                        const dateReference = member.last_payment_expiry_date || member.registration_date;
                        if (!dateReference) return false;

                        const referenceDate = parseISO(dateReference);
                        const monthsInactive = differenceInMonths(new Date(), referenceDate);

                        if (inactiveMonths === 6) {
                            return monthsInactive >= 6;
                        }

                        return monthsInactive === inactiveMonths;
                    }
                    return true;
                }
                return false;
            }

            return true;
        }),
    );

    const formatName = (value: string) => {
        const exceptions = ['de', 'del', 'la', 'las', 'los', 'y'];
        return value
            .split(' ')
            .map((word, index) => {
                if (word.length === 0) return '';
                const lowerWord = word.toLowerCase();
                if (index > 0 && exceptions.includes(lowerWord)) {
                    return lowerWord;
                }
                return lowerWord.charAt(0).toUpperCase() + lowerWord.slice(1);
            })
            .join(' ');
    };

    function formatRegistrationDate(value: string) {
        try {
            const d = parseISO(value);
            const f = format(d, 'dd/MMMM/yyyy', { locale: es });
            const p = f.split('/');
            if (p.length === 3) p[1] = p[1].charAt(0).toUpperCase() + p[1].slice(1);
            return p.join('/');
        } catch (e) {
            return value;
        }
    }

    async function handleEdit(member: MemberListItem) {
        editingId = member.id;
        // Fetch full member details including fingerprint_id
        const fullMember = await MemberService.GetMember(member.id);
        if (!fullMember) return;
        newClient = {
            fullName: fullMember.full_name,
            phone: fullMember.phone || '',
            sex: fullMember.sex || '',
            fingerprint: fullMember.fingerprint_id || '',
            registrationDate: fullMember.registration_date,
        };
        isModalOpen = true;
    }

    function handleDelete(id: string) {
        const member = members.find((m) => m.id === id);
        let hasActivePayment = false;
        if (member?.last_payment_expiry_date) {
            const expiry = parseISO(member.last_payment_expiry_date);
            if (isValid(expiry) && !isBefore(expiry, startOfToday())) {
                hasActivePayment = true;
            }
        }
        deleteConfirm = {
            isOpen: true,
            memberId: id,
            isBulk: false,
            hasActivePayment,
            confirmStep: 1,
        };
    }

    async function handleConfirmDelete() {
        if (!deleteConfirm.isOpen) return;

        try {
            if (deleteConfirm.isInactiveCleanup) {
                await handleDeleteInactive();
                return;
            }
            if (deleteConfirm.isBulk) {
                const ids = filteredMembers.map((m) => m.id);
                await MemberService.DeleteMembersBulk(ids);
            } else if (deleteConfirm.memberId) {
                await MemberService.DeleteMember(deleteConfirm.memberId);
            }

            membersCache = {};
            await fetchMembers();
            app.triggerRefresh();
            toast.success(deleteConfirm.isBulk ? 'Clientes eliminados correctamente' : 'Cliente eliminado correctamente');
            playSound('success');
        } catch (error) {
            console.error('Error deleting member(s):', error);
            toast.error('Error al eliminar: ' + errMessage(error));
            playSound('error');
        } finally {
            deleteConfirm = { isOpen: false, memberId: null, isBulk: false, hasActivePayment: false, confirmStep: 1 };
        }
    }

    async function handleDeleteInactive() {
        try {
            const deleted = await MemberService.DeleteInactiveMembers(4);
            membersCache = {};
            await fetchMembers();
            app.triggerRefresh();
            if (deleted > 0) {
                toast.success(`${deleted} clientes inactivos eliminados correctamente`);
            } else {
                toast.info('No hay clientes con más de 4 meses de inactividad');
            }
            playSound('success');
        } catch (error) {
            console.error('Error deleting inactive members:', error);
            toast.error('Error al eliminar clientes inactivos: ' + errMessage(error));
            playSound('error');
        } finally {
            deleteConfirm = { isOpen: false, memberId: null, isBulk: false, hasActivePayment: false, confirmStep: 1 };
        }
    }

    function handleDeleteFiltered() {
        if (filteredMembers.length === 0) return;

        let periodText = '';
        if (inactiveMonths === null) {
            periodText = 'todos los clientes inactivos';
        } else if (inactiveMonths === 0) {
            periodText = 'clientes con menos de 1 mes de inactividad';
        } else if (inactiveMonths === 6) {
            periodText = 'clientes con más de 6 meses de inactividad';
        } else {
            periodText = `clientes con ${inactiveMonths} meses de inactividad`;
        }

        deleteConfirm = {
            isOpen: true,
            memberId: null,
            isBulk: true,
            bulkText: `¿Estás seguro de que deseas eliminar ${filteredMembers.length} ${periodText}?`,
            hasActivePayment: false,
            confirmStep: 1,
        };
    }

    async function handleFingerprintSuccess(template: string) {
        if (isCapturingNewClient) {
            newClient = { ...newClient, fingerprint: template };
            // Modal closing is now handled by the modal itself after success animation
        } else if (fingerprintTargetMember) {
            // Update existing member
            try {
                const member = members.find((m) => m.id === fingerprintTargetMember?.id);
                if (!member) return;

                // We use update_member which requires all fields.
                await MemberService.UpdateMember({
                    id: member.id,
                    full_name: member.full_name,
                    email: member.email || null,
                    phone: member.phone || null,
                    sex: member.sex || null,
                    fingerprint_id: template,
                    registration_date: member.registration_date,
                });

                membersCache = {};
                await fetchMembers();
                app.triggerRefresh();
                // Modal closing is now handled by the modal itself after success animation
            } catch (error) {
                console.error('Error updating fingerprint:', error);
                alert('Error al actualizar huella: ' + errMessage(error));
            }
        }
    }

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();

        // Prevent duplicate submissions
        if (isSubmitting) return;

        try {
            isSubmitting = true;
            if (editingId) {
                await MemberService.UpdateMember({
                    id: editingId,
                    full_name: newClient.fullName,
                    email: null,
                    phone: newClient.phone || null,
                    sex: newClient.sex || null,
                    fingerprint_id: newClient.fingerprint || null,
                    registration_date: newClient.registrationDate,
                });
                toast.success('Cliente actualizado correctamente');
                playSound('success');
            } else {
                await MemberService.RegisterMember({
                    full_name: newClient.fullName,
                    email: null,
                    phone: newClient.phone || null,
                    sex: newClient.sex || null,
                    fingerprint_id: newClient.fingerprint || null,
                    registration_date: newClient.registrationDate,
                });
                toast.success('Cliente registrado correctamente');
                playSound('success');
            }

            // Refresh list and close modal
            membersCache = {};
            await fetchMembers(currentPage, searchTerm);
            app.triggerRefresh();
            isModalOpen = false;
            editingId = null;
            newClient = emptyClient();
        } catch (error) {
            console.error('Error saving member:', error);
            toast.error('Error al guardar cliente');
            playSound('error');
        } finally {
            isSubmitting = false;
        }
    }

    function handleCloseModal() {
        isModalOpen = false;
        editingId = null;
        newClient = emptyClient();
    }

    async function handleExport() {
        try {
            const toastId = toast.loading('Exportando clientes...');
            const path = await MemberService.ExportMembersToExcel();
            try {
                await CoreService.OpenPath(path);
            } catch (error) {
                console.warn('No se pudo abrir el archivo exportado:', errMessage(error));
            }
            toast.success('Exportación completada', { id: toastId, description: path });
        } catch (error) {
            console.error('Export error:', error);
            toast.error('Error al exportar: ' + errMessage(error));
        }
    }
</script>

<div class="h-full min-h-0 flex flex-col gap-6 animate-in fade-in duration-500">
    <!-- Desktop View: Regular Table -->
    <div class="bg-slate-900 glossy-card rounded-xl shadow-lg border border-slate-800 flex flex-col flex-1 min-h-0">
        <div class="p-6 border-b border-slate-800 flex flex-col flex-1 min-h-0">
            <div class="flex flex-col sm:flex-row sm:flex-wrap justify-between items-center gap-4 mb-4 shrink-0">
                <div class="flex items-center gap-4 shrink-0">
                    <div class="flex items-center gap-2 bg-emerald-500/10 px-3 py-1.5 rounded-lg border border-emerald-500/20">
                        <Users size={16} class="text-emerald-400" />
                        <span class="text-sm text-emerald-200 font-medium">Mostrando:</span>
                        <span class="text-sm font-bold text-emerald-400">
                            {members.length} de {paginatedData?.total || filteredMembers.length} Clientes
                        </span>
                    </div>
                </div>

                <!-- Search bar centered -->
                <div class="flex-1 max-w-md mx-4 group">
                    <div class="relative flex items-center">
                        <div class="absolute left-3 top-1/2 -translate-y-1/2 z-10">
                            <Search size={18} class="text-slate-400 group-focus-within:text-indigo-400 transition-colors" />
                        </div>
                        <input
                            type="text"
                            placeholder="Buscar por nombre, teléfono o escanea una huella..."
                            class="pl-10 pr-24 py-2 bg-slate-800 border border-slate-700 rounded-xl text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500/50 w-full transition-all group-focus-within:border-indigo-500/50"
                            value={searchTerm}
                            oninput={(e) => (searchTerm = e.currentTarget.value)}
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
                </div>

                <!-- Buttons -->
                <div class="flex items-center gap-3 shrink-0 flex-wrap">
                    <ExportImportActions onExport={handleExport} onImport={() => (isImportModalOpen = true)} />
                    <button
                        type="button"
                        onclick={() => (isModalOpen = true)}
                        class="group flex items-center gap-2 px-5 py-2 bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-500 hover:to-violet-500 text-white rounded-xl shadow-lg shadow-indigo-500/30 active:scale-95 transition-all duration-300 border border-white/10"
                    >
                        <UserPlus size={18} class="transition-transform group-hover:scale-110" />
                        <span class="font-bold text-sm">Nuevo Cliente</span>
                    </button>
                </div>

                <div class="relative shrink-0" bind:this={filterAnchorEl}>
                    <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700 items-center">
                        <button
                            type="button"
                            onclick={() => {
                                filterStatus = 'all';
                                inactiveMonths = null;
                                showFiltersPopover = false;
                            }}
                            class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {filterStatus === 'all'
                                ? 'bg-emerald-600 text-white shadow-sm'
                                : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                        >
                            Todos
                        </button>
                        <button
                            type="button"
                            onclick={() => {
                                filterStatus = 'active';
                                inactiveMonths = null;
                                showFiltersPopover = false;
                            }}
                            class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {filterStatus === 'active'
                                ? 'bg-indigo-600 text-white shadow-sm'
                                : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                        >
                            Vigentes
                        </button>
                        <button
                            type="button"
                            onclick={() => {
                                if (filterStatus === 'inactive') {
                                    if (showFiltersPopover) {
                                        showFiltersPopover = false;
                                    } else {
                                        openFilterPopover();
                                    }
                                } else {
                                    filterStatus = 'inactive';
                                    openFilterPopover();
                                }
                            }}
                            class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {filterStatus === 'inactive'
                                ? 'bg-rose-600 text-white shadow-sm'
                                : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
                        >
                            Vencidos
                        </button>
                    </div>

                    <!-- Popover de configuración de filtros para Inactivos -->
                    {#if showFiltersPopover && filterStatus === 'inactive'}
                        <div
                            class="fixed z-[120] animate-in fade-in zoom-in-95 duration-200 {filterPopoverPos.flipped
                                ? 'origin-bottom-right'
                                : 'origin-top-right'}"
                            style="top: {filterPopoverPos.top}px; right: {filterPopoverPos.right}px;"
                        >
                            <!-- Flecha decorativa (fuera del contenedor con scroll) -->
                            <div
                                class="absolute right-8 w-3 h-3 bg-slate-800 transform rotate-45 {filterPopoverPos.flipped
                                    ? '-bottom-1.5 border-b border-r border-slate-700'
                                    : '-top-1.5 border-t border-l border-slate-700'}"
                            ></div>
                            <div
                                class="bg-slate-800 border border-slate-700 p-3 rounded-xl shadow-xl shadow-black/50 flex flex-col gap-3 w-[300px] relative overflow-y-auto custom-scrollbar"
                                style="max-height: {filterPopoverPos.maxHeight}px;"
                            >

                                <div class="flex flex-col gap-2">
                                    <!-- svelte-ignore a11y_label_has_associated_control -->
                                    <label class="text-xs font-medium text-slate-400 uppercase tracking-wider">Filtrar por inactividad</label>
                                    <div class="flex items-center gap-2 bg-slate-900/50 p-1 rounded-lg border border-slate-700">
                                        <Filter size={16} class="text-slate-500 ml-2" />
                                        <select
                                            value={inactiveMonths === null ? '' : String(inactiveMonths)}
                                            onchange={(e) => (inactiveMonths = e.currentTarget.value === '' ? null : Number(e.currentTarget.value))}
                                            class="bg-transparent text-slate-200 text-sm rounded-md border-none py-1.5 pl-2 pr-8 focus:ring-0 w-full cursor-pointer [&>option]:bg-slate-800 [&>option]:text-slate-200"
                                            title="Filtrar por meses de inactividad"
                                            aria-label="Filtrar por meses de inactividad"
                                        >
                                            <option value="" class="bg-slate-800 text-slate-200">Todos los inactivos</option>
                                            <option value="0" class="bg-slate-800 text-slate-200">Menos de 1 mes</option>
                                            <option value="1" class="bg-slate-800 text-slate-200">1 Mes vencido</option>
                                            <option value="2" class="bg-slate-800 text-slate-200">2 Meses vencidos</option>
                                            <option value="3" class="bg-slate-800 text-slate-200">3 Meses vencidos</option>
                                            <option value="4" class="bg-slate-800 text-slate-200">4 Meses vencidos</option>
                                            <option value="5" class="bg-slate-800 text-slate-200">5 Meses vencidos</option>
                                            <option value="6" class="bg-slate-800 text-slate-200">+6 Meses vencidos</option>
                                        </select>
                                    </div>
                                </div>

                                {#if filteredMembers.length > 0}
                                    <div class="h-px bg-slate-700 w-full"></div>
                                    <div class="flex flex-col gap-2">
                                        <!-- svelte-ignore a11y_label_has_associated_control -->
                                        <label class="text-xs font-medium text-slate-400 uppercase tracking-wider">Acciones masivas</label>
                                        <button
                                            type="button"
                                            onclick={() => {
                                                handleDeleteFiltered();
                                                showFiltersPopover = false;
                                            }}
                                            class="w-full px-3 py-2 bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 hover:text-rose-300 text-sm font-medium rounded-lg border border-rose-500/20 transition-all flex items-center justify-center gap-2 group"
                                            title="Eliminar todos los clientes listados"
                                        >
                                            <Trash2 size={16} class="group-hover:scale-110 transition-transform" />
                                            <span>Eliminar {filteredMembers.length} clientes filtrados</span>
                                        </button>
                                        <button
                                            type="button"
                                            onclick={() => {
                                                deleteConfirm = {
                                                    isOpen: true,
                                                    memberId: null,
                                                    isBulk: true,
                                                    isInactiveCleanup: true,
                                                    bulkText: 'Se eliminarán permanentemente todos los clientes con más de 4 meses de inactividad, junto con su historial.',
                                                    hasActivePayment: false,
                                                    confirmStep: 1,
                                                };
                                                showFiltersPopover = false;
                                            }}
                                            class="w-full px-3 py-2 bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 hover:text-rose-300 text-sm font-medium rounded-lg border border-rose-500/20 transition-all flex items-center justify-center gap-2 group"
                                            title="Eliminar clientes con más de 4 meses de inactividad"
                                        >
                                            <Trash2 size={16} class="group-hover:scale-110 transition-transform" />
                                            <span>Eliminar clientes +4 meses inactivos</span>
                                        </button>
                                    </div>
                                {/if}

                                <button
                                    type="button"
                                    onclick={() => (showFiltersPopover = false)}
                                    class="absolute top-2 right-2 p-1.5 hover:bg-slate-700 rounded-full text-slate-500 hover:text-slate-200 transition-colors"
                                    title="Cerrar configuración"
                                >
                                    <X size={14} />
                                </button>
                            </div>
                        </div>
                    {/if}
                </div>
            </div>
            <div class="flex-1 min-h-0 overflow-auto">
                <table class="min-w-full divide-y divide-slate-800">
                    <thead class="bg-slate-900 sticky top-0 z-10">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Nombre Completo</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Teléfono</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Sexo</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-slate-400 uppercase tracking-wider">Fecha Registro</th>
                            <th class="px-4 py-3 text-right text-xs font-medium text-slate-400 uppercase tracking-wider align-middle">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="bg-slate-800 divide-y divide-slate-700">
                        {#if filteredMembers.length === 0}
                            <tr>
                                <td colspan={5} class="px-6 py-12 text-center text-slate-400">
                                    <div class="flex flex-col items-center justify-center gap-3">
                                        <User size={48} class="text-slate-600 mb-2" />
                                        <p class="text-lg font-medium text-slate-300">No se encontraron clientes</p>
                                        <p class="text-sm text-slate-500">
                                            {searchTerm ? 'Intenta buscar con otros términos' : 'Registra un nuevo cliente para comenzar'}
                                        </p>
                                    </div>
                                </td>
                            </tr>
                        {:else}
                            {#each filteredMembers as member (member.id)}
                                <tr>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm font-medium text-slate-200">{member.full_name}</td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">
                                        {#if member.phone}
                                            {member.phone}
                                        {:else}
                                            <span class="text-slate-600 italic">No Registrado</span>
                                        {/if}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">
                                        {#if member.sex}
                                            {member.sex}
                                        {:else}
                                            <span class="text-slate-600 italic">No Registrado</span>
                                        {/if}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-400">
                                        {formatRegistrationDate(member.registration_date)}
                                    </td>
                                    <td class="px-4 py-3 whitespace-nowrap text-sm text-slate-300 align-middle text-right">
                                        <div class="flex items-center justify-end gap-2">
                                            <button
                                                type="button"
                                                onclick={() => {
                                                    fingerprintTargetMember = { id: member.id, name: member.full_name };
                                                    isCapturingNewClient = false;
                                                    isFingerprintModalOpen = true;
                                                }}
                                                class="p-2 rounded-lg transition-all duration-200 group {member.has_fingerprint
                                                    ? 'text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 hover:text-emerald-300'
                                                    : 'text-slate-400 hover:text-emerald-500 hover:bg-emerald-500/10'}"
                                                title={member.has_fingerprint ? 'Huella registrada (Click para actualizar)' : 'Registrar Huella'}
                                            >
                                                <Fingerprint size={18} class="group-hover:scale-110 transition-transform" />
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => handleEdit(member)}
                                                class="p-2 text-indigo-400 hover:text-indigo-300 hover:bg-indigo-400/10 rounded-lg transition-all duration-200 group"
                                                title="Editar"
                                            >
                                                <Edit size={18} class="group-hover:scale-110 transition-transform" />
                                            </button>
                                            <button
                                                type="button"
                                                onclick={() => handleDelete(member.id)}
                                                class="p-2 text-rose-400 hover:text-rose-300 hover:bg-rose-400/10 rounded-lg transition-all duration-200 group"
                                                title="Eliminar"
                                            >
                                                <Trash2 size={18} class="group-hover:scale-110 transition-transform" />
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            {/each}
                        {/if}
                    </tbody>
                </table>
            </div>
            <!-- Pagination -->
            {#if paginatedData && paginatedData.total_pages > 1}
                <div class="shrink-0 sticky bottom-0 z-10 bg-slate-900/95 backdrop-blur-sm">
                    <Pagination
                        currentPage={currentPage}
                        totalPages={paginatedData.total_pages}
                        totalItems={paginatedData.total}
                        pageSize={pageSize}
                        onPageChange={(p) => handlePageChange(p)}
                        onPageSizeChange={(s) => handlePageSizeChange(s)}
                        pageSizeOptions={[25, 50, 100, 200]}
                    />
                </div>
            {/if}
        </div>
    </div>

    <!-- New/Edit Client Modal -->
    {#if isModalOpen}
        <div class="fixed inset-0 bg-black/75 backdrop-blur-sm flex items-center justify-center z-50 p-4">
            <div class="client-modal bg-slate-900 glossy-card rounded-2xl shadow-lg w-full max-w-lg max-h-[calc(100vh-2rem)] overflow-y-auto border border-slate-700">
                <div class="client-modal-header flex justify-between items-center">
                    <h3 class="text-2xl font-bold text-slate-100">{editingId ? 'Editar Cliente' : 'Registrar Nuevo Cliente'}</h3>
                    <button onclick={handleCloseModal} class="text-slate-400 hover:text-slate-200" title="Cerrar modal" aria-label="Cerrar modal" type="button">
                        <X size={24} />
                    </button>
                </div>
                <form onsubmit={handleSubmit} class="client-modal-form">
                    <div>
                        <label for="fullName" class="block text-sm font-medium text-slate-300 mb-1">Nombre Completo</label>
                        <div class="relative">
                            <User size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                            <input
                                type="text"
                                id="fullName"
                                name="fullName"
                                value={newClient.fullName}
                                oninput={(e) => (newClient = { ...newClient, fullName: formatName(e.currentTarget.value) })}
                                class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500"
                                placeholder="Ej: Juan Pérez"
                                required
                            />
                        </div>
                    </div>
                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <label for="phone" class="block text-sm font-medium text-slate-300 mb-1">Nº de Teléfono (Opcional)</label>
                            <div class="relative">
                                <Phone size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                                <input
                                    type="tel"
                                    id="phone"
                                    name="phone"
                                    value={newClient.phone}
                                    oninput={(e) => (newClient = { ...newClient, phone: e.currentTarget.value })}
                                    class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500"
                                    placeholder="Ej: 1122334455"
                                />
                            </div>
                        </div>
                        <div>
                            <label for="sex" class="block text-sm font-medium text-slate-300 mb-1">Sexo (Opcional)</label>
                            <div class="relative">
                                {#if newClient.sex === 'Masculino'}
                                    <User size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-blue-400" />
                                {:else if newClient.sex === 'Femenino'}
                                    <User size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-pink-400" />
                                {:else}
                                    <User size={18} class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
                                {/if}
                                <select
                                    id="sex"
                                    name="sex"
                                    value={newClient.sex}
                                    onchange={(e) => (newClient = { ...newClient, sex: e.currentTarget.value })}
                                    class="w-full pl-10 pr-3 py-2 bg-slate-800 border border-slate-700 rounded-lg text-slate-200 focus:outline-none focus:ring-1 focus:ring-indigo-500 appearance-none"
                                >
                                    <option value="">Seleccionar</option>
                                    <option value="Masculino">Masculino</option>
                                    <option value="Femenino">Femenino</option>
                                </select>
                                <ChevronDown size={18} class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-500 pointer-events-none" />
                            </div>
                        </div>
                    </div>
                    <div>
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="block text-sm font-medium text-slate-300 mb-1">Huella Dactilar</label>
                        <div class="client-fingerprint flex items-center gap-4 bg-slate-800 rounded-lg border border-slate-700">
                            <div class="p-2 rounded-full {newClient.fingerprint ? 'bg-emerald-500/10 text-emerald-400' : 'bg-slate-700 text-slate-400'}">
                                <Fingerprint size={24} />
                            </div>
                            <div class="flex-1">
                                <p class="text-sm font-medium {newClient.fingerprint ? 'text-emerald-400' : 'text-slate-400'}">
                                    {newClient.fingerprint ? 'Huella registrada' : 'No registrada'}
                                </p>
                                {#if newClient.fingerprint}
                                    <p class="text-xs text-slate-500 truncate max-w-[200px]">
                                        Hash: {newClient.fingerprint.substring(0, 15)}...
                                    </p>
                                {/if}
                            </div>
                            <button
                                type="button"
                                onclick={() => {
                                    isCapturingNewClient = true;
                                    fingerprintTargetMember = null;
                                    isFingerprintModalOpen = true;
                                }}
                                class="px-3 py-1.5 rounded-lg text-sm font-medium transition-colors {newClient.fingerprint
                                    ? 'bg-slate-700 text-slate-300 hover:bg-slate-600'
                                    : 'bg-indigo-600 text-white hover:bg-indigo-700'}"
                            >
                                {newClient.fingerprint ? 'Recapturar' : 'Capturar'}
                            </button>
                            {#if newClient.fingerprint}
                                <button
                                    type="button"
                                    onclick={() => (newClient = { ...newClient, fingerprint: '' })}
                                    class="p-1.5 text-rose-400 hover:bg-rose-400/10 rounded-lg transition-colors"
                                    title="Eliminar huella"
                                >
                                    <X size={16} />
                                </button>
                            {/if}
                        </div>
                    </div>
                    <div>
                        <label for="registrationDate" class="block text-sm font-medium text-slate-300 mb-1">Fecha de Registro</label>
                        <DatePicker
                            value={newClient.registrationDate}
                            onChange={(date) => (newClient = { ...newClient, registrationDate: date })}
                            placeholder="Seleccionar fecha"
                            direction="up"
                        />
                    </div>
                    <button
                        type="submit"
                        disabled={isSubmitting}
                        class="client-submit w-full px-4 py-2 bg-indigo-600 text-white rounded-lg shadow-md hover:bg-indigo-700 transition-colors font-semibold flex items-center justify-center gap-2 {isSubmitting
                            ? 'opacity-70 cursor-not-allowed'
                            : ''}"
                    >
                        {#if isSubmitting}
                            <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                        {/if}
                        {editingId ? 'Guardar Cambios' : 'Registrar Cliente'}
                    </button>
                </form>
            </div>
        </div>
    {/if}

    <FingerprintModal
        isOpen={isFingerprintModalOpen}
        onClose={() => (isFingerprintModalOpen = false)}
        userName={isCapturingNewClient ? newClient.fullName || 'Nuevo Cliente' : fingerprintTargetMember?.name || 'Miembro'}
        userId={isCapturingNewClient ? undefined : fingerprintTargetMember?.id}
        onCapture={handleFingerprintSuccess}
        steps={app.fingerprintSteps}
    />

    <ImportMembersModal
        isOpen={isImportModalOpen}
        onClose={() => (isImportModalOpen = false)}
        onSuccess={() => void fetchMembers()}
    />

    <!-- Delete Confirmation -->
    {#if deleteConfirm.isOpen}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => (deleteConfirm = { isOpen: false, memberId: null, isBulk: false, hasActivePayment: false, confirmStep: 1 })}
            ></div>
            <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
                <div class="flex flex-col items-center text-center">
                    <div class="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4 border border-red-500/20">
                        <AlertTriangle class="text-red-500" size={32} />
                    </div>
                    {#if deleteConfirm.confirmStep === 1 && deleteConfirm.hasActivePayment && !deleteConfirm.isBulk}
                        <h3 class="text-xl font-bold text-slate-100 mb-2">Pago Vigente Detectado</h3>
                        <p class="text-slate-400 text-sm mb-6">
                            Este cliente tiene un <span class="text-amber-400 font-semibold">pago vigente</span> que también se eliminará junto con su
                            historial. Esta acción no se puede deshacer.
                        </p>
                        <div class="flex gap-3 w-full">
                            <button
                                type="button"
                                onclick={() => (deleteConfirm = { isOpen: false, memberId: null, isBulk: false, hasActivePayment: false, confirmStep: 1 })}
                                class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                            >
                                Cancelar
                            </button>
                            <button
                                type="button"
                                onclick={() => (deleteConfirm = { ...deleteConfirm, confirmStep: 2 })}
                                class="flex-1 px-4 py-2.5 bg-amber-600 hover:bg-amber-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-amber-600/20 active:scale-95"
                            >
                                Continuar
                            </button>
                        </div>
                    {:else}
                        <h3 class="text-xl font-bold text-slate-100 mb-2">
                            {deleteConfirm.isBulk ? '¿Confirmar Limpieza?' : '¿Eliminar Cliente?'}
                        </h3>
                        <p class="text-slate-400 text-sm mb-6">
                            {#if deleteConfirm.isBulk}
                                {deleteConfirm.bulkText || 'Esta acción no se puede deshacer. Los registros filtrados serán eliminados permanentemente.'}
                            {:else if deleteConfirm.hasActivePayment}
                                El pago vigente y el historial de este cliente serán eliminados permanentemente. Esta acción no se puede deshacer.
                            {:else}
                                Esta acción no se puede deshacer. Los datos del miembro y su historial se perderán permanentemente.
                            {/if}
                        </p>
                        <div class="flex gap-3 w-full">
                            <button
                                type="button"
                                onclick={() => (deleteConfirm = { isOpen: false, memberId: null, isBulk: false, hasActivePayment: false, confirmStep: 1 })}
                                class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                            >
                                Cancelar
                            </button>
                            <button
                                type="button"
                                onclick={handleConfirmDelete}
                                class="flex-1 px-4 py-2.5 bg-red-600 hover:bg-red-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-red-600/20 active:scale-95"
                            >
                                {deleteConfirm.isBulk ? 'Eliminar Todo' : 'Eliminar'}
                            </button>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .client-modal {
        padding: 1.5rem;
    }

    .client-modal-header {
        margin-bottom: 1rem;
    }

    .client-modal-form {
        display: flex;
        flex-direction: column;
        gap: 0.875rem;
    }

    .client-fingerprint {
        padding: 0.75rem;
    }

    /* Pantallas bajas (1366x768 y similares): compactar para evitar scroll */
    @media (max-height: 820px) {
        .client-modal {
            padding: 1.125rem 1.25rem;
        }

        .client-modal-header {
            margin-bottom: 0.75rem;
        }

        .client-modal-header h3 {
            font-size: 1.125rem;
            line-height: 1.3;
        }

        .client-modal-form {
            gap: 0.5rem;
        }

        .client-modal-form label {
            font-size: 0.75rem;
            margin-bottom: 0.125rem;
        }

        .client-modal-form input,
        .client-modal-form select {
            padding-top: 0.375rem;
            padding-bottom: 0.375rem;
        }

        .client-fingerprint {
            padding: 0.5rem 0.75rem;
        }

        .client-submit {
            padding-top: 0.5rem;
            padding-bottom: 0.5rem;
        }
    }
</style>
