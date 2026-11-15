<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Database,
        AlertTriangle,
        CheckCircle2,
        Trash2,
        MessageSquare,
        Lock,
        Users,
        FileText,
        ShoppingCart,
        CreditCard,
        Calendar,
        Shield,
        RefreshCw,
        FolderDown,
        Upload,
        Power
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { push } from 'svelte-spa-router';
    import { Dialogs } from '@wailsio/runtime';
    import { AutoStartService, BackupService, CloudService, WhatsappService } from '../../../bindings/gympro';
    import { errMessage } from '../../lib/errors';
    import { activationBypassStorageKey } from '../../lib/activation-bypass';
    import { app } from '../../lib/app-store.svelte';
    import { GoogleDriveIcon } from '../BrandIcons';

    // Tablas importables con su etiqueta visible
    const IMPORT_TABLES = [
        { key: 'attendance', label: 'Asistencia' },
        { key: 'categories', label: 'Categorías' },
        { key: 'fingerprint_templates', label: 'Plantillas de Huellas (Clientes)' },
        { key: 'members', label: 'Clientes' },
        { key: 'payments', label: 'Pagos' },
        { key: 'pricing_plans', label: 'Planes de Membresía' },
        { key: 'products', label: 'Productos' },
        { key: 'sale_items', label: 'Detalles de Ventas' },
        { key: 'sales', label: 'Ventas' },
    ];

    // Tablas marcadas por defecto
    const DEFAULT_CHECKED_TABLES = [
        'attendance', 'categories', 'fingerprint_templates', 'members',
        'payments', 'pricing_plans', 'products', 'sale_items', 'sales',
    ];

    function buildDefaultCheckedTables(): Record<string, boolean> {
        return Object.fromEntries(IMPORT_TABLES.map(t => [t.key, DEFAULT_CHECKED_TABLES.includes(t.key)]));
    }

    let showResetConfirm = $state(false);
    let isResetting = $state(false);
    let showImportModal = $state(false);
    let importingTables = $state(false);
    let selectedFilePath = $state<string | null>(null);
    let checkedTables = $state<Record<string, boolean>>(buildDefaultCheckedTables());

    // Arranque con Windows: sólo la versión instalada puede registrarlo (en
    // desarrollo el ejecutable vive en una carpeta temporal).
    let autoStart = $state({ supported: false, enabled: false, path: '' });
    let savingAutoStart = $state(false);

    onMount(async () => {
        try {
            const status = await AutoStartService.Status();
            if (status) autoStart = status;
        } catch (error) {
            console.error('Error reading auto-start status:', error);
        }
    });

    async function toggleAutoStart() {
        if (!autoStart.supported || savingAutoStart) return;
        savingAutoStart = true;
        try {
            const status = await AutoStartService.SetEnabled(!autoStart.enabled);
            if (status) autoStart = status;
            toast.success(autoStart.enabled ? 'GymPro se iniciará con Windows' : 'Arranque automático desactivado');
        } catch (error) {
            console.error('Error updating auto-start:', error);
            toast.error('No se pudo cambiar el arranque automático: ' + errMessage(error));
        } finally {
            savingAutoStart = false;
        }
    }

    async function handleResetWhatsApp() {
        try {
            await WhatsappService.ClearWhatsappSession();
            toast.success('✅ Sesión de WhatsApp eliminada. Ve a Configuración → WhatsApp para reiniciar.');
        } catch (error) {
            console.error('Error clearing WhatsApp session:', error);
            toast.error('Error al limpiar sesión de WhatsApp');
        }
    }

    // Limpia la licencia almacenada en localStorage (no vive en la BD SQLite).
    // Sin esto, tras resetear la BD la app entra directo sin pasar por /activation.
    function clearActivationStorage() {
        try {
            localStorage.removeItem('license_key');
            localStorage.removeItem('hwid_check');
            localStorage.removeItem(activationBypassStorageKey);
        } catch (e) {
            console.error('Error limpiando datos de activación:', e);
        }
    }

    function resetActivationData() {
        // Remove local activation data and prompt user to re-activate
        try {
            localStorage.removeItem('license_key');
            localStorage.removeItem('hwid_check');
            localStorage.removeItem(activationBypassStorageKey);
            toast.info('🔄 Activación reiniciada. Por favor ingrese una nueva clave en la pantalla de Activación.');
            push('/activation');
        } catch (e) {
            console.error('Error resetting activation data:', e);
            toast.error('Error al reiniciar activación');
        }
    }

    async function handleSelectImportFile() {
        try {
            const selected = await Dialogs.OpenFile({
                CanChooseDirectories: false,
                CanChooseFiles: true,
                AllowsMultipleSelection: false,
                Filters: [{ DisplayName: 'Database Files', Pattern: '*.db' }],
                Title: 'Seleccionar archivo de base de datos (.db) para importar',
            });

            if (!selected) return;

            selectedFilePath = Array.isArray(selected) ? selected[0] : selected;
            // Restablecer tablas por defecto cada vez que se abre el modal
            checkedTables = buildDefaultCheckedTables();
            showImportModal = true;
        } catch (error) {
            console.error('Error selecting import file:', error);
            toast.error('Error al seleccionar el archivo');
        }
    }

    function handleToggleTable(key: string) {
        checkedTables = { ...checkedTables, [key]: !checkedTables[key] };
    }

    function handleSelectAllTables() {
        checkedTables = Object.fromEntries(IMPORT_TABLES.map(t => [t.key, true]));
    }

    async function handleConfirmImport() {
        const selectedTables = IMPORT_TABLES.filter(t => checkedTables[t.key]).map(t => t.key);
        if (selectedTables.length === 0) {
            toast.error('Selecciona al menos una tabla para importar');
            return;
        }
        if (!selectedFilePath) return;

        importingTables = true;
        try {
            const result = await BackupService.ImportDBTables(selectedFilePath, selectedTables, null);
            toast.success(result);
            showImportModal = false;
            setTimeout(() => window.location.reload(), 1500);
        } catch (error) {
            console.error('Error importing tables:', error);
            toast.error('Error al importar: ' + errMessage(error));
        } finally {
            importingTables = false;
        }
    }

    async function confirmLocalReset() {
        isResetting = true;
        try {
            // Clear local database
            toast.info('🗑️ Limpiando base de datos local...');
            await CloudService.ResetLocalDatabase();
            clearActivationStorage();
            toast.success('✅ Base de datos local reseteada');
            showResetConfirm = false;
            setTimeout(() => window.location.reload(), 1500);
        } catch (error) {
            console.error('Error resetting database:', error);
            toast.error('Error al resetear: ' + errMessage(error));
            isResetting = false;
        }
    }
</script>

<div class="space-y-6 animate-in fade-in duration-500">
    <!-- Inicio automático con Windows -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
        <header class="flex items-center gap-3 px-6 py-5 border-b border-slate-200 dark:border-slate-800">
            <Power size={18} class="text-slate-400 dark:text-slate-500 shrink-0" strokeWidth={1.75} />
            <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">Inicio automático</h2>
                <p class="text-xs text-slate-500 dark:text-slate-400">Abre GymPro al encender el equipo</p>
            </div>
        </header>
        <div class="px-6 py-5 flex items-center justify-between gap-6">
            <div class="min-w-0">
                <p class="text-sm font-medium text-slate-700 dark:text-slate-300">Iniciar con Windows</p>
                <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                    {#if !autoStart.supported}
                        Disponible sólo en la versión instalada de GymPro.
                    {:else if autoStart.enabled}
                        GymPro se abrirá automáticamente al iniciar sesión.
                    {:else}
                        GymPro no se abrirá automáticamente al iniciar sesión.
                    {/if}
                </p>
            </div>
            <button
                type="button"
                role="switch"
                aria-checked={autoStart.enabled}
                aria-label="Iniciar GymPro con Windows"
                onclick={toggleAutoStart}
                disabled={!autoStart.supported || savingAutoStart}
                class="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors disabled:opacity-40 disabled:cursor-not-allowed {autoStart.enabled
                    ? 'bg-emerald-500'
                    : 'bg-slate-300 dark:bg-slate-700'}"
            >
                <span
                    class="inline-block h-4 w-4 rounded-full bg-white shadow-sm transition-transform {autoStart.enabled
                        ? 'translate-x-6'
                        : 'translate-x-1'}"
                ></span>
            </button>
        </div>
    </div>

    <!-- Respaldo en Google Drive -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
        <header class="flex items-center gap-3 px-6 py-5 border-b border-slate-200 dark:border-slate-800">
            <GoogleDriveIcon size={18} class="shrink-0" mono />
            <div class="min-w-0">
                <h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">Respaldo en Google Drive</h2>
                <p class="text-xs text-slate-500 dark:text-slate-400">Copia de seguridad opcional en la nube de Google</p>
            </div>
        </header>
        <div class="px-6 py-5 flex items-center justify-between gap-6">
            <div class="min-w-0">
                <p class="text-sm font-medium text-slate-700 dark:text-slate-300">Backup con Google</p>
                <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                    {#if app.googleDriveEnabled}
                        La tarjeta de Drive aparece en la barra superior y los respaldos automáticos están activos.
                    {:else}
                        Desactivado. La sincronización de datos usa Cloudflare D1.
                    {/if}
                </p>
            </div>
            <button
                type="button"
                role="switch"
                aria-checked={app.googleDriveEnabled}
                aria-label="Activar respaldo en Google Drive"
                onclick={() => app.setGoogleDriveEnabled(!app.googleDriveEnabled)}
                class="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors {app.googleDriveEnabled
                    ? 'bg-emerald-500'
                    : 'bg-slate-300 dark:bg-slate-700'}"
            >
                <span
                    class="inline-block h-4 w-4 rounded-full bg-white shadow-sm transition-transform {app.googleDriveEnabled
                        ? 'translate-x-6'
                        : 'translate-x-1'}"
                ></span>
            </button>
        </div>
    </div>

    <!-- WhatsApp Session Management -->
    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
        <div class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-emerald-50 to-teal-50 dark:from-emerald-900/20 dark:to-teal-900/20 flex items-center gap-3">
            <div class="p-2 bg-emerald-100 dark:bg-emerald-500/10 rounded-lg text-emerald-600 dark:text-emerald-400">
                <MessageSquare size={24} />
            </div>
            <div>
                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">WhatsApp</h2>
                <p class="text-xs text-slate-500 dark:text-slate-500">Gestiona la sesión de WhatsApp</p>
            </div>
        </div>
        <div class="p-6">
            <button
                type="button"
                onclick={handleResetWhatsApp}
                class="inline-flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-emerald-500 to-teal-600 hover:from-emerald-600 hover:to-teal-700 text-white rounded-lg font-semibold text-sm transition-all shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/40"
            >
                <Trash2 size={16} />
                Limpiar Sesión de WhatsApp
            </button>
        </div>
    </div>

    <!-- Database Import Section -->
    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-indigo-200 dark:border-indigo-800 overflow-hidden shadow-sm">
        <div class="p-6 border-b border-indigo-200 dark:border-indigo-800 bg-gradient-to-r from-indigo-50 to-violet-50 dark:from-indigo-900/20 dark:to-violet-900/20 flex items-center gap-3">
            <div class="p-2 bg-indigo-100 dark:bg-indigo-500/10 rounded-lg text-indigo-600 dark:text-indigo-400">
                <Upload size={24} />
            </div>
            <div>
                <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100">Importar Base de Datos (Tablas)</h2>
                <p class="text-xs text-slate-500 dark:text-slate-500">Importa tablas seleccionadas desde un archivo .db de respaldo</p>
            </div>
        </div>
        <div class="p-6 space-y-4">
            <div class="bg-indigo-50 dark:bg-indigo-900/20 border border-indigo-200 dark:border-indigo-800/50 rounded-xl p-4">
                <div class="flex items-start gap-3">
                    <Upload size={20} class="text-indigo-600 dark:text-indigo-400 flex-shrink-0 mt-0.5" />
                    <div>
                        <p class="text-sm font-semibold text-indigo-700 dark:text-indigo-300 mb-1">Importación selectiva</p>
                        <p class="text-xs text-indigo-600/80 dark:text-indigo-400/80">
                            Se creará un respaldo automático de seguridad antes de importar. Podrás elegir qué tablas
                            reemplazar con los datos del archivo. Los registros importados se marcarán como pendientes
                            para sincronizarse con la nube.
                        </p>
                    </div>
                </div>
            </div>

            <button
                type="button"
                onclick={handleSelectImportFile}
                disabled={importingTables}
                class="inline-flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-indigo-500 to-violet-600 hover:from-indigo-600 hover:to-violet-700 text-white rounded-lg font-semibold text-sm transition-all shadow-lg shadow-indigo-500/20 hover:shadow-indigo-500/40 disabled:opacity-50 disabled:cursor-not-allowed"
            >
                {#if importingTables}
                    <RefreshCw size={16} class="animate-spin" />
                {:else}
                    <FolderDown size={16} />
                {/if}
                Importar Base de Datos
            </button>
        </div>
    </div>

    <!-- Database Management - Danger Zone -->
    <div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-rose-200 dark:border-rose-800 overflow-hidden shadow-sm">
        <div class="p-6 border-b border-rose-200 dark:border-rose-800 bg-gradient-to-r from-rose-50 to-pink-50 dark:from-rose-900/20 dark:to-pink-900/20 flex items-center gap-3">
            <div class="p-2 bg-rose-100 dark:bg-rose-500/10 rounded-lg text-rose-600 dark:text-rose-400">
                <AlertTriangle size={24} />
            </div>
            <div>
                <h2 class="text-xl font-bold text-rose-700 dark:text-rose-300">Zona de Peligro</h2>
                <p class="text-xs text-rose-600/80 dark:text-rose-400/80">Acciones críticas e irreversibles</p>
            </div>
        </div>
        <div class="p-6 space-y-6">
            <!-- Warning notice -->
            <div class="bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800/50 rounded-xl p-4">
                <div class="flex items-start gap-3">
                    <AlertTriangle size={20} class="text-amber-600 dark:text-amber-400 flex-shrink-0 mt-0.5" />
                    <div>
                        <p class="text-sm font-semibold text-amber-700 dark:text-amber-300 mb-1">Precaución</p>
                        <p class="text-xs text-amber-600/80 dark:text-amber-400/80">
                            Las siguientes acciones son irreversibles. Úsalas con extrema precaución.
                        </p>
                        <p class="text-xs text-amber-600 dark:text-amber-400 mt-2 bg-amber-100/50 dark:bg-amber-900/30 p-2 rounded-lg">
                            ⚠️ Esta sección sólo afecta a la base de datos local. Los datos en la nube se administran fuera de la app.
                        </p>
                    </div>
                </div>
            </div>

            <!-- Action buttons -->
            <div class="flex flex-wrap gap-3">
                <button
                    type="button"
                    onclick={() => (showResetConfirm = true)}
                    class="inline-flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-rose-500 to-pink-600 hover:from-rose-600 hover:to-pink-700 text-white rounded-lg font-semibold text-sm transition-all shadow-lg shadow-rose-500/20 hover:shadow-rose-500/40"
                >
                    <Database size={16} />
                    Resetear Base de Datos Local
                </button>
                <button
                    type="button"
                    onclick={resetActivationData}
                    class="inline-flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-yellow-500 to-amber-600 hover:from-yellow-600 hover:to-amber-700 text-black dark:text-white rounded-lg font-semibold text-sm transition-all shadow-lg shadow-yellow-500/20 hover:shadow-yellow-500/40"
                >
                    <Lock size={16} />
                    Reiniciar Activación
                </button>
            </div>

            <!-- Impact information -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-4 border-t border-slate-200 dark:border-slate-700">
                <div class="bg-emerald-50 dark:bg-emerald-900/20 p-4 rounded-xl border border-emerald-200 dark:border-emerald-800/50">
                    <h4 class="font-semibold text-emerald-700 dark:text-emerald-300 mb-3 flex items-center gap-2">
                        <CheckCircle2 size={18} class="text-emerald-500" />
                        ¿Qué se conserva?
                    </h4>
                    <ul class="text-sm text-emerald-700 dark:text-emerald-400 space-y-2">
                        <li class="flex items-center gap-2">
                            <Shield size={14} />
                            <span>Usuario administrador</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <Shield size={14} />
                            <span>Configuración general</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <Calendar size={14} />
                            <span>Planes de membresía</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <Shield size={14} />
                            <span>Roles y permisos</span>
                        </li>
                    </ul>
                </div>
                <div class="bg-rose-50 dark:bg-rose-900/20 p-4 rounded-xl border border-rose-200 dark:border-rose-800/50">
                    <h4 class="font-semibold text-rose-700 dark:text-rose-300 mb-3 flex items-center gap-2">
                        <Trash2 size={18} class="text-rose-500" />
                        ¿Qué se elimina?
                    </h4>
                    <ul class="text-sm text-rose-700 dark:text-rose-400 space-y-2">
                        <li class="flex items-center gap-2">
                            <Users size={14} />
                            <span>Todos los clientes</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <CreditCard size={14} />
                            <span>Pagos y facturación</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <Calendar size={14} />
                            <span>Registro de asistencia</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <ShoppingCart size={14} />
                            <span>Ventas y productos</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <Users size={14} />
                            <span>Usuarios adicionales</span>
                        </li>
                        <li class="flex items-center gap-2">
                            <FileText size={14} />
                            <span>Categorías personalizadas</span>
                        </li>
                    </ul>
                </div>
            </div>
        </div>
    </div>
</div>

<!-- Reset Confirmation Modal -->
{#if showResetConfirm}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => { if (!isResetting) showResetConfirm = false; }}
        ></div>
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="bg-slate-900 border border-rose-800 rounded-2xl shadow-2xl p-6 w-full max-w-md relative z-10 animate-in zoom-in-95 duration-200"
            onclick={(e) => e.stopPropagation()}
        >
            <div class="flex flex-col items-center text-center">
                <div class="w-16 h-16 rounded-full bg-rose-500/10 flex items-center justify-center text-rose-500 mb-4">
                    <AlertTriangle size={32} />
                </div>
                <h3 class="text-xl font-bold text-white mb-2">¿Resetear Base de Datos?</h3>
                <p class="text-slate-400 mb-2 text-sm">
                    Esta acción eliminará <span class="text-rose-400 font-semibold">TODOS</span> los datos locales del sistema.
                </p>
                <div class="bg-amber-500/10 border border-amber-500/20 rounded-lg p-3 mb-4 text-left w-full">
                    <p class="text-xs text-amber-300 mb-1 font-medium">⚠️ Nota sobre la nube:</p>
                    <p class="text-xs text-amber-400/80">
                        Los datos en la nube se mantienen intactos. Esta acción sólo borra la base local.
                    </p>
                </div>
                <div class="bg-rose-500/10 border border-rose-500/20 rounded-lg p-3 mb-4 text-left w-full">
                    <p class="text-xs text-rose-300 mb-1 font-medium">Se eliminarán:</p>
                    <ul class="text-xs text-rose-400/80 space-y-0.5 list-disc list-inside">
                        <li>Clientes y sus pagos</li>
                        <li>Registro de asistencia</li>
                        <li>Ventas y productos</li>
                        <li>Usuarios (excepto Admin)</li>
                        <li>Categorías personalizadas</li>
                    </ul>
                    <p class="text-xs text-emerald-400 mt-2 font-medium">Se conservarán:</p>
                    <ul class="text-xs text-emerald-400/80 space-y-0.5 list-disc list-inside">
                        <li>Usuario administrador</li>
                        <li>Configuración general</li>
                        <li>Roles y permisos</li>
                        <li>Planes de membresía</li>
                    </ul>
                </div>
                <p class="text-xs text-amber-400 mb-6">⚠️ Esta acción no se puede deshacer.</p>
                <div class="flex w-full gap-3">
                    <button
                        type="button"
                        onclick={() => (showResetConfirm = false)}
                        disabled={isResetting}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-slate-800 text-slate-300 font-semibold hover:bg-slate-700 transition-colors disabled:opacity-50"
                    >
                        Cancelar
                    </button>
                    <button
                        type="button"
                        onclick={confirmLocalReset}
                        disabled={isResetting}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-gradient-to-r from-rose-500 to-pink-600 text-white font-semibold hover:opacity-90 transition-opacity shadow-lg shadow-rose-500/20 disabled:opacity-50 flex items-center justify-center gap-2"
                    >
                        {#if isResetting}
                            <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                            Reseteando...
                        {:else}
                            <Database size={16} />
                            Resetear Todo
                        {/if}
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<!-- Import Tables Confirmation Modal -->
{#if showImportModal}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => { if (!importingTables) showImportModal = false; }}
        ></div>
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="bg-slate-900 border border-indigo-800 rounded-2xl shadow-2xl p-6 w-full max-w-lg relative z-10 animate-in zoom-in-95 duration-200"
            onclick={(e) => e.stopPropagation()}
        >
            <div class="flex flex-col text-center">
                <div class="w-16 h-16 rounded-full bg-indigo-500/10 flex items-center justify-center text-indigo-500 mb-4 mx-auto">
                    <Upload size={32} />
                </div>
                <h3 class="text-xl font-bold text-white mb-1">Importar Tablas</h3>
                <p class="text-slate-400 text-sm mb-4 break-all">
                    Archivo: <span class="text-indigo-300 font-medium">{selectedFilePath}</span>
                </p>
                <p class="text-slate-400 text-xs mb-4">
                    Selecciona las tablas que deseas importar. Las tablas seleccionadas <span class="text-rose-400 font-semibold">reemplazarán</span> los datos actuales.
                </p>

                <div class="bg-indigo-500/10 border border-indigo-500/20 rounded-lg p-3 mb-4 text-left w-full">
                    <p class="text-xs text-indigo-300 mb-1 font-medium">⚠️ Respaldo automático:</p>
                    <p class="text-xs text-indigo-400/80">
                        Antes de importar se crea una copia de seguridad de la base de datos actual en la carpeta de respaldos.
                    </p>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 mb-4 max-h-[40vh] overflow-y-auto custom-scrollbar">
                    {#each IMPORT_TABLES as table (table.key)}
                        <label
                            class="flex items-center gap-3 p-3 rounded-xl border cursor-pointer transition-colors {checkedTables[table.key]
                                ? 'bg-indigo-500/10 border-indigo-500/30'
                                : 'bg-slate-800/50 border-slate-700 hover:border-slate-600'}"
                        >
                            <input
                                type="checkbox"
                                checked={!!checkedTables[table.key]}
                                onchange={() => handleToggleTable(table.key)}
                                class="w-4 h-4 accent-indigo-500"
                            />
                            <span class="text-sm text-slate-200 font-medium">{table.label}</span>
                        </label>
                    {/each}
                </div>

                <button
                    type="button"
                    onclick={handleSelectAllTables}
                    class="text-xs text-indigo-400 hover:text-indigo-300 underline mb-4 self-center"
                >
                    Seleccionar todas las tablas
                </button>

                <div class="flex w-full gap-3">
                    <button
                        type="button"
                        onclick={() => (showImportModal = false)}
                        disabled={importingTables}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-slate-800 text-slate-300 font-semibold hover:bg-slate-700 transition-colors disabled:opacity-50"
                    >
                        Cancelar
                    </button>
                    <button
                        type="button"
                        onclick={handleConfirmImport}
                        disabled={importingTables}
                        class="flex-1 px-4 py-2.5 rounded-xl bg-gradient-to-r from-indigo-500 to-violet-600 text-white font-semibold hover:opacity-90 transition-opacity shadow-lg shadow-indigo-500/20 disabled:opacity-50 flex items-center justify-center gap-2"
                    >
                        {#if importingTables}
                            <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
                            Importando...
                        {:else}
                            <Upload size={16} />
                            Importar
                        {/if}
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
