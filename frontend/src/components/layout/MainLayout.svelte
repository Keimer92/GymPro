<script lang="ts">
    import type { Snippet } from 'svelte';
    import { onMount } from 'svelte';
    import { router, push } from 'svelte-spa-router';
    import { Check, X, Clock, WifiOff } from 'lucide-svelte';
    import { BiometricService, AttendanceService } from '../../../bindings/gympro';
    import { app } from '../../lib/app-store.svelte';
    import { connectivity } from '../../lib/connectivity.svelte';
    import { onEvent } from '../../lib/events';
    import { errMessage } from '../../lib/errors';
    import { playSound } from '../../lib/audio';
    import type { AttendanceRecord } from '../../lib/types';
    import Sidebar from './Sidebar.svelte';
    import Topbar from './Topbar.svelte';
    import NavigationTabs from './NavigationTabs.svelte';

    let { children }: { children?: Snippet } = $props();

    const F_KEYS = ['F1', 'F2', 'F3', 'F4', 'F5', 'F6', 'F7', 'F8', 'F9', 'F10'];

    // Mapa F1..F10 → ruta (mismo orden que la navegación)
    const routes: Record<string, string> = {
        F1: '/', // Dashboard
        F2: '/members', // Clientes
        F3: '/payments', // Pagos
        F4: '/attendance', // Asistencia
        F5: '/reports', // Reporte Gimnasio
        F6: '/sales', // Punto de Venta
        F7: '/inventory', // Inventario
        F8: '/sales-reports', // Reporte Ventas
        F9: '/admin', // Administración
        F10: '/settings', // Configuración
    };

    interface AttendanceModalState {
        show: boolean;
        record: AttendanceRecord | null;
        isError: boolean;
        errorMessage: string;
    }

    let attendanceModal = $state<AttendanceModalState>({
        show: false,
        record: null,
        isError: false,
        errorMessage: '',
    });

    let modalTimeout: ReturnType<typeof setTimeout> | null = null;
    let isProcessing = false;

    // Acceso a la última versión de processAttendance desde el listener de eventos
    let processAttendanceRef: ((template: string) => Promise<void>) | undefined = undefined;
    $effect(() => {
        processAttendanceRef = processAttendance;
    });

    function handleGlobalKeyDown(e: KeyboardEvent) {
        // 🚫 Desactivar F5 y Ctrl+R/Cmd+R (recarga de página) en producción
        if (e.key === 'F5' || (e.key === 'r' && (e.ctrlKey || e.metaKey))) {
            e.preventDefault();
            e.stopPropagation();
            return;
        }

        if (!F_KEYS.includes(e.key)) return;

        e.preventDefault();
        e.stopPropagation();

        // Ignorar navegación si el usuario está escribiendo o hay modificadores
        if (e.ctrlKey || e.altKey || e.metaKey) return;

        const target = routes[e.key];
        if (target && router.location !== target) {
            push(target);
        }
    }

    onMount(() => {
        window.addEventListener('keydown', handleGlobalKeyDown, true);

        let disposed = false;
        let off: (() => void) | undefined;
        let offStatus: (() => void) | undefined;

        const setupScanning = async () => {
            try {
                // Escucha antes de arrancar para no perder el primer estado.
                offStatus = onEvent<{ state: string; message: string; readers: number }>(
                    'fingerprint-sensor-status',
                    (status) => {
                        if (disposed || !status) return;
                        app.setSensorStatus(status.state, status.message, status.readers);
                    },
                );

                // Solo inicia si no está activo (estado en Go)
                await BiometricService.StartBackgroundScan();
                console.log('Servicio de escaneo en segundo plano iniciado');

                if (disposed) return;

                // Estado inicial: el evento pudo emitirse antes de este montaje.
                const current = await BiometricService.GetSensorStatus();
                if (!disposed && current) {
                    app.setSensorStatus(current.state, current.message, current.readers);
                }

                off = onEvent<string>('fingerprint-scanned', (template) => {
                    if (disposed) return;
                    console.log('Huella detectada en segundo plano');
                    processAttendanceRef?.(template);
                });
            } catch (error) {
                console.error('Error al iniciar el servicio de escaneo:', error);
                if (!disposed) app.setSensorStatus('unavailable', errMessage(error));
            }
        };

        setupScanning();

        return () => {
            disposed = true;
            window.removeEventListener('keydown', handleGlobalKeyDown, true);
            // NO se detiene el escaneo: debe sobrevivir a los cambios de ruta
            off?.();
            offStatus?.();
            if (modalTimeout) {
                clearTimeout(modalTimeout);
                modalTimeout = null;
            }
        };
    });

    async function processAttendance(template: string) {
        console.log('MAIN_LAYOUT: Processing attendance template. Mode:', app.sensorMode);

        // Solo procesar en modo asistencia
        if (app.sensorMode !== 'attendance') {
            console.log('MAIN_LAYOUT: Ignoring event because mode is', app.sensorMode);
            return;
        }

        if (isProcessing) return;
        isProcessing = true;

        if (modalTimeout) {
            clearTimeout(modalTimeout);
            modalTimeout = null;
        }

        try {
            const record = await AttendanceService.ProcessFingerprintAttendance(template);
            console.log('MAIN_LAYOUT: Attendance processed successfully for', record?.full_name);

            playSound('success');

            attendanceModal = { show: true, record, isError: false, errorMessage: '' };

            modalTimeout = setTimeout(() => {
                attendanceModal = { ...attendanceModal, show: false };
                modalTimeout = null;
            }, 2000);

            app.triggerRefresh();
        } catch (error) {
            console.error('MAIN_LAYOUT ERROR:', error);

            const errorMsg = errMessage(error) || 'Huella no reconocida';

            app.addNotification({
                title: 'Acceso Denegado',
                message: `Intento de acceso: ${errorMsg}`,
                type: errorMsg.includes('ya registraste') ? 'warning' : 'error',
            });

            if (errorMsg.includes('ya registraste tu asistencia')) {
                playSound('warning');
            } else {
                playSound('error');
            }

            attendanceModal = { show: true, record: null, isError: true, errorMessage: errorMsg };

            modalTimeout = setTimeout(() => {
                attendanceModal = { ...attendanceModal, show: false };
                modalTimeout = null;
            }, 2000);
        } finally {
            // Debounce para evitar doble lectura inmediata
            setTimeout(() => {
                isProcessing = false;
            }, 2000);
        }
    }

    const membershipActive = $derived(attendanceModal.record?.membership_status === 'active');
    const routeTitles: Record<string, string> = {
        '/': 'Resumen',
        '/members': 'Clientes',
        '/payments': 'Pagos',
        '/attendance': 'Asistencia',
        '/reports': 'Reportes',
        '/sales': 'Punto de venta',
        '/inventory': 'Inventario',
        '/sales-reports': 'Reporte de ventas',
        '/admin': 'Administración',
        '/settings': 'Configuración',
    };

    $effect(() => {
        app.setTitle(routeTitles[router.location.split('?')[0]] ?? 'Resumen');
    });
</script>

<div
    class="flex h-screen glossy-app overflow-hidden font-sans text-slate-900 dark:text-slate-100 transition-colors duration-300 print:h-auto print:overflow-visible"
    style="--sidebar-offset: {app.navigationMode === 'sidebar' ? (app.isSidebarOpen ? '244px' : '64px') : '0px'}"
>
    {#if app.navigationMode === 'sidebar'}
        {#if app.isSidebarOpen}
            <button
                type="button"
                class="sidebar-mobile-backdrop"
                onclick={() => app.toggleSidebar()}
                aria-label="Cerrar navegación"
            ></button>
        {/if}
        <div
            class="app-sidebar-shell shrink-0 h-screen"
            class:sidebar-expanded={app.isSidebarOpen}
            style="width: {app.isSidebarOpen ? '244px' : '64px'}"
        >
            <Sidebar />
        </div>
    {/if}

    <div class="flex-1 flex flex-col min-w-0 print:h-auto print:overflow-visible relative">
        <div class="print:hidden shrink-0">
            <Topbar />
            {#if app.navigationMode === 'tabs'}
                <NavigationTabs />
            {/if}
            {#if connectivity.checked && !connectivity.online}
                <div
                    class="flex items-center justify-center gap-2 px-4 py-1.5 bg-amber-500/10 border-b border-amber-500/20 text-amber-700 dark:text-amber-300 text-xs font-medium"
                    role="status"
                >
                    <WifiOff size={14} class="shrink-0" />
                    <span>Sin conexión a internet. WhatsApp, Google Drive y la sincronización con la nube no están disponibles.</span>
                </div>
            {/if}
        </div>

        <main class="flex-1 flex flex-col min-h-0 relative print:p-0 print:overflow-visible print:h-auto">
            <div class="flex-1 w-full max-w-[1920px] mx-auto flex flex-col min-h-0 print:h-auto print:max-w-none">
                <div class="flex-1 overflow-y-auto overflow-x-auto p-4 md:p-7 custom-scrollbar print:p-0 print:overflow-visible print:h-auto">
                    {@render children?.()}
                </div>
            </div>
        </main>
    </div>

    <!-- Attendance Modal -->
    {#if attendanceModal.show}
        <div class="fixed inset-0 z-[100] flex items-center justify-center bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
            <div
                class="relative w-full max-w-md mx-4 rounded-3xl shadow-2xl border-4 animate-in zoom-in-95 duration-300 {attendanceModal.isError
                    ? 'bg-red-50 border-red-300 dark:bg-red-950/50 dark:border-red-700'
                    : 'bg-green-50 border-green-300 dark:bg-green-950/50 dark:border-green-700'}"
            >
                <div class="flex flex-col items-center justify-center p-12 text-center">
                    <!-- Icon -->
                    <div
                        class="mb-6 w-32 h-32 rounded-full flex items-center justify-center shadow-lg {attendanceModal.isError
                            ? 'bg-red-100 dark:bg-red-900/50'
                            : 'bg-green-100 dark:bg-green-900/50'}"
                    >
                        {#if attendanceModal.isError}
                            <X class="w-20 h-20 text-red-500 dark:text-red-400" strokeWidth={3} />
                        {:else}
                            <Check class="w-20 h-20 text-green-500 dark:text-green-400" strokeWidth={3} />
                        {/if}
                    </div>

                    <!-- Content -->
                    {#if attendanceModal.isError}
                        <div class="space-y-3">
                            <h2 class="text-2xl font-bold text-red-700 dark:text-red-300">Acceso Denegado</h2>
                            <p class="text-lg text-red-600 dark:text-red-400 max-w-sm">{attendanceModal.errorMessage}</p>
                        </div>
                    {:else if attendanceModal.record}
                        <div class="space-y-4">
                            <h2 class="text-3xl font-bold text-green-700 dark:text-green-300">¡Bienvenido/a!</h2>
                            <p class="text-2xl font-semibold text-green-800 dark:text-green-200">{attendanceModal.record.full_name}</p>

                            <!-- Membership Status Badge -->
                            <div
                                class="inline-flex items-center gap-2 px-6 py-3 rounded-full text-lg font-bold shadow-md {membershipActive
                                    ? 'bg-green-200 text-green-800 dark:bg-green-800 dark:text-green-100 border-2 border-green-400'
                                    : 'bg-red-200 text-red-800 dark:bg-red-800 dark:text-red-100 border-2 border-red-400'}"
                            >
                                <Clock class="w-5 h-5" />
                                {membershipActive ? 'MEMBRESÍA VIGENTE' : 'MEMBRESÍA VENCIDA'}
                            </div>

                            <!-- Time -->
                            <p class="text-sm text-green-600 dark:text-green-400 mt-2">
                                {new Date(attendanceModal.record.check_in).toLocaleString('es-ES', {
                                    weekday: 'long',
                                    year: 'numeric',
                                    month: 'long',
                                    day: 'numeric',
                                    hour: '2-digit',
                                    minute: '2-digit',
                                })}
                            </p>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    {/if}
</div>
