<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Cloud,
        Database,
        RefreshCw,
        CheckCircle2,
        Settings,
        Shield,
        Wifi,
        WifiOff,
        Fingerprint,
        Users,
        UserCircle,
        Save,
        Pause,
        Play,
        Unplug,
        Trash2,
        Download
    } from 'lucide-svelte';
    import { toast } from 'svelte-sonner';
    import { CloudService } from '../../../bindings/gympro';
    import { app, emptyCloudStatus } from '../../lib/app-store.svelte';
    import { connectivity } from '../../lib/connectivity.svelte';
    import { errMessage } from '../../lib/errors';
    import { performCloudSync, refreshCloudStatus, parseServerTime } from '../../lib/cloud-sync';

    interface SyncGroup {
        title: string;
        tables: string[];
    }

    // Los grupos son sólo presentación; lo que realmente viaja lo decide el
    // manifiesto Go (internal/syncschema), y la UI filtra las etiquetas por
    // status.tables. La biometría se muestra aparte porque está excluida a
    // propósito: el contrato del kit es JSON y un BLOB se serializaría a null.
    const SYNC_GROUPS: SyncGroup[] = [
        {
            title: 'Operación',
            tables: ['members', 'payments', 'attendance', 'sales', 'sale_items', 'products', 'categories'],
        },
        {
            title: 'Sistema',
            tables: ['users', 'roles', 'pricing_plans', 'audit_logs'],
        },
    ];

    const TABLE_LABELS: Record<string, string> = {
        members: 'Clientes',
        payments: 'Pagos',
        attendance: 'Asistencias',
        sales: 'Ventas',
        sale_items: 'Detalle ventas',
        products: 'Productos',
        categories: 'Categorías',
        fingerprint_templates: 'Huellas de clientes',
        user_fingerprints: 'Huellas de staff',
        users: 'Usuarios',
        roles: 'Roles',
        pricing_plans: 'Planes',
        audit_logs: 'Auditoría',
    };

    // Espejo de `excluidas` en internal/syncschema: si se añade un códec base64
    // para los BLOB, la tabla entra en el manifiesto y sale de aquí.
    const LOCAL_ONLY = [
        { label: 'Huellas de clientes', detail: 'fingerprint_templates' },
        { label: 'Huellas de staff', detail: 'user_fingerprints' },
        { label: 'Configuración local', detail: 'settings' },
        { label: 'Sesión WhatsApp', detail: 'solo en este equipo' },
    ];

    let workerUrl = $state('');
    let key = $state('');
    let isTesting = $state(false);
    let isSyncing = $state(false);
    let showKey = $state(false);
    let showRestoreConfirm = $state(false);
    let isRestoring = $state(false);

    const status = $derived(app.cloudStatus);
    const syncPaused = $derived(app.syncPaused);
    const online = $derived(status.configured && status.realtimeConnected && !syncPaused);

    onMount(async () => {
        const current = await refreshCloudStatus();
        workerUrl = current.workerUrl;
    });

    // El motor puede devolver el mapa a nil (Go) y las bindings lo tipan como
    // null | undefined; ambos casos significan "cero filas".
    function sum(map: { [_ in string]?: number } | null | undefined): number {
        return Object.values(map ?? {}).reduce<number>((a, b) => a + Number(b ?? 0), 0);
    }

    // El servidor entrega UTC sin zona; parseServerTime lo normaliza antes de
    // mostrarlo en la hora local del equipo.
    function formatLastSync(value?: string | null): string {
        const date = parseServerTime(value);
        return date
            ? date.toLocaleString('es-ES', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
            : 'Pendiente';
    }

    function summarise(result: Awaited<ReturnType<typeof performCloudSync>>): string {
        if (!result) return 'Nada que sincronizar';
        const pushed = sum(result.pushed);
        const pulled = sum(result.pulled);
        const partes = [];
        if (pushed) partes.push(`${pushed} fila(s) subidas`);
        if (pulled) partes.push(`${pulled} fila(s) bajadas`);
        if (result.deletedApplied) partes.push(`${result.deletedApplied} borrado(s)`);
        if (result.pushOmitido) partes.push('subida omitida (freno de reintentos)');
        return partes.length ? partes.join(' · ') : 'Todo al día';
    }

    async function handleTest() {
        if (!workerUrl || !key) {
            toast.error('URL del worker y clave de conexión son requeridos');
            return;
        }
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede probar el worker.');
            return;
        }
        isTesting = true;
        try {
            await CloudService.TestConnection(workerUrl, key);
            toast.success('El worker respondió correctamente');
        } catch (error: unknown) {
            toast.error(`No se pudo conectar: ${errMessage(error)}`);
        } finally {
            isTesting = false;
        }
    }

    /** SaveConnection valida contra /hello y persiste en la BD antes de sincronizar. */
    async function handleSave() {
        if (!workerUrl || !key) {
            toast.error('URL del worker y clave de conexión son requeridos');
            return;
        }
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. Conéctate para validar la configuración.');
            return;
        }
        isSyncing = true;
        try {
            await CloudService.SaveConnection(workerUrl, key);
            await refreshCloudStatus();
            toast.success('Conexión guardada en este equipo');
            const result = await performCloudSync(true);
            toast.success(summarise(result));
        } catch (error: unknown) {
            toast.error(errMessage(error));
        } finally {
            isSyncing = false;
        }
    }

    async function handleSync(full = false) {
        if (!status.configured) {
            toast.error('Configura la conexión a la nube primero');
            return;
        }
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede sincronizar.');
            return;
        }
        try {
            const result = await performCloudSync(full);
            toast.success(summarise(result));
        } catch (error: unknown) {
            toast.error(`Error en sincronización: ${errMessage(error)}`);
        }
    }

    /**
     * RestoreFromCloud es autoritativo: vacía las tablas sincronizables locales y
     * las rellena con lo que hay en la nube. Por eso pide confirmación explícita y
     * por eso el resultado se resume por tabla, no en un número global.
     */
    async function handleRestore() {
        showRestoreConfirm = false;
        if (!connectivity.online) {
            toast.error('Sin conexión a internet. No se puede restaurar desde la nube.');
            return;
        }
        isRestoring = true;
        try {
            const res = await CloudService.RestoreFromCloud();
            const pulled = (res?.pulled ?? {}) as Record<string, number>;
            const total = Object.values(pulled).reduce<number>((a, b) => a + (b ?? 0), 0);
            const detalle = Object.entries(pulled)
                .filter(([, n]) => n > 0)
                .map(([t, n]) => `${TABLE_LABELS[t] ?? t}: ${n}`)
                .join(', ');
            await refreshCloudStatus();
            app.triggerRefresh(false);
            toast.success(total ? `Nube restaurada (${total} filas) — ${detalle}` : 'La nube estaba vacía: no hay nada que restaurar');
        } catch (error: unknown) {
            toast.error(`No se pudo restaurar: ${errMessage(error)}`);
        } finally {
            isRestoring = false;
        }
    }

    async function handleClear() {
        try {
            await CloudService.ClearConnection();
            key = '';
            app.setCloudStatus(emptyCloudStatus());
            toast.info('Conexión eliminada de este equipo. Los datos locales no se tocaron.');
        } catch (error: unknown) {
            toast.error(errMessage(error));
        }
    }

    function toggleSyncPaused() {
        app.setSyncPaused(!app.syncPaused);
        toast.info(app.syncPaused ? '🔄 Sincronización automática reanudada' : '⏸ Sincronización automática pausada');
    }

    const extraTables = $derived(
        status.tables.filter((table) => !SYNC_GROUPS.some((group) => group.tables.includes(table)))
    );
</script>

<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800/80 overflow-hidden max-w-4xl shadow-xl shadow-slate-100 dark:shadow-none animate-in fade-in slide-in-from-bottom-4 duration-500">
    <!-- Header -->
    <div class="p-6 border-b border-slate-200 dark:border-slate-800 bg-gradient-to-r from-emerald-50/50 to-teal-50/50 dark:from-emerald-950/20 dark:to-teal-950/20 flex flex-wrap gap-4 items-center justify-between">
        <div class="flex items-center gap-4">
            <div class="w-12 h-12 rounded-2xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-500 flex items-center justify-center shadow-md shadow-emerald-500/5">
                <Database size={24} />
            </div>
            <div>
                <h2 class="text-xl font-black text-slate-900 dark:text-slate-100">Nube · Cloudflare D1</h2>
                <p class="text-xs text-slate-500 dark:text-slate-400">
                    Clientes, pagos, asistencias, ventas y sistema en la nube
                </p>
            </div>
        </div>

        <div class="flex items-center gap-2 px-4 py-1.5 rounded-full border text-xs font-black uppercase tracking-wider shadow-sm {syncPaused
            ? 'bg-amber-500/10 border-amber-500/30 text-amber-500'
            : online
            ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-500'
            : status.configured
            ? 'bg-amber-500/10 border-amber-500/30 text-amber-500'
            : 'bg-rose-500/10 border-rose-500/30 text-rose-500'}">
            {#if syncPaused}
                <Pause size={14} class="text-amber-500 shrink-0" />
                <span>Pausado</span>
            {:else if online}
                <Wifi size={14} class="shrink-0" />
                <span>Tiempo real</span>
            {:else if status.configured}
                <WifiOff size={14} class="shrink-0" />
                <span>Reconectando</span>
            {:else}
                <WifiOff size={14} class="text-rose-500 shrink-0" />
                <span>Sin configurar</span>
            {/if}
        </div>
    </div>

    <div class="p-8 space-y-8">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
            <!-- Left Card: Configuration -->
            <div class="space-y-6">
                <div class="p-6 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-6">
                    <h3 class="text-xs font-bold text-slate-400 uppercase tracking-widest flex items-center gap-2">
                        <Settings size={14} class="text-emerald-500" />
                        Conexión
                    </h3>

                    <div class="space-y-4">
                        <div class="space-y-2">
                            <label class="block text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider" for="worker-url">
                                URL del Worker
                            </label>
                            <input
                                id="worker-url"
                                type="text"
                                bind:value={workerUrl}
                                class="w-full px-4 py-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl focus:ring-2 focus:ring-emerald-500 outline-none text-sm text-slate-900 dark:text-slate-100 transition-all shadow-sm font-mono"
                                placeholder="https://mi-worker.usuarios.workers.dev"
                            />
                        </div>

                        <div class="space-y-2">
                            <label class="block text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider" for="sync-key">
                                Clave de conexión
                            </label>
                            <div class="relative">
                                <input
                                    id="sync-key"
                                    type={showKey ? 'text' : 'password'}
                                    bind:value={key}
                                    class="w-full px-4 py-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl focus:ring-2 focus:ring-emerald-500 outline-none text-sm text-slate-900 dark:text-slate-100 transition-all shadow-sm font-mono"
                                    placeholder="Clave del namespace (X-Sync-Key)"
                                />
                                <button
                                    type="button"
                                    onclick={() => (showKey = !showKey)}
                                    class="absolute inset-y-0 right-0 pr-3.5 flex items-center text-slate-400 hover:text-slate-600"
                                    aria-label="Mostrar u ocultar clave"
                                >
                                    <Shield size={16} />
                                </button>
                            </div>
                            <p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">
                                {#if status.configured}
                                    La clave guardada no se muestra: se valida y se reemplaza escribiendo una nueva.
                                {:else}
                                    Dos equipos con la misma clave comparten datos; con clave distinta, no se ven nunca.
                                {/if}
                            </p>
                        </div>

                        <button
                            type="button"
                            onclick={handleSave}
                            disabled={isSyncing}
                            class="w-full py-3 bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-700 hover:to-teal-700 text-white rounded-2xl font-black text-sm transition-all flex items-center justify-center gap-2.5 shadow-lg shadow-emerald-600/20 active:scale-[0.98] disabled:opacity-60"
                        >
                            {#if isSyncing}
                                <RefreshCw size={16} class="animate-spin" />
                            {:else}
                                <Save size={16} />
                            {/if}
                            Guardar y sincronizar
                        </button>

                        {#if status.configured}
                            <button
                                type="button"
                                onclick={handleClear}
                                class="w-full py-2.5 border border-rose-300 dark:border-rose-900 hover:bg-rose-50 dark:hover:bg-rose-950/40 text-rose-600 dark:text-rose-400 rounded-2xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2"
                            >
                                <Unplug size={14} />
                                Desconectar este equipo
                            </button>
                        {/if}
                    </div>
                </div>
            </div>

            <!-- Right Card: Status + Actions -->
            <div class="p-6 bg-slate-50 dark:bg-slate-800/30 rounded-2xl border border-slate-200 dark:border-slate-800 flex flex-col justify-between">
                <div>
                    <h3 class="text-xs font-bold text-slate-400 uppercase tracking-widest flex items-center justify-between mb-6">
                        <div class="flex items-center gap-2">
                            <RefreshCw size={14} class={isSyncing ? 'animate-spin text-emerald-500' : 'text-slate-400'} />
                            Estado
                        </div>
                        {#if isSyncing}
                            <div class="flex items-center gap-1.5 px-3 py-0.5 bg-emerald-500/10 rounded-full">
                                <span class="relative flex h-2 w-2">
                                    <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
                                    <span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
                                </span>
                                <span class="text-[9px] font-black text-emerald-600 dark:text-emerald-400 uppercase tracking-tighter">Sincronizando...</span>
                            </div>
                        {/if}
                    </h3>
                    <div class="space-y-4">
                        <div class="flex justify-between items-center text-xs p-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
                            <span class="text-slate-500 font-medium">Última sincronización:</span>
                            <span class="text-slate-900 dark:text-slate-100 font-bold tracking-tight">
                                {status.lastSync ? formatLastSync(status.lastSync) : 'Pendiente'}
                            </span>
                        </div>
                        <div class="flex justify-between items-center text-xs p-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
                            <span class="text-slate-500 font-medium">Pendiente de subir:</span>
                            <span class="font-bold tracking-tight {status.pendingRows + status.pendingDeletes
                                ? 'text-amber-600 dark:text-amber-400'
                                : 'text-emerald-600 dark:text-emerald-400'}">
                                {status.pendingRows} fila(s) · {status.pendingDeletes} borrado(s)
                            </span>
                        </div>
                        <div class="flex justify-between items-center text-xs p-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm">
                            <span class="text-slate-500 font-medium">Sincronización automática:</span>
                            <span class="font-bold tracking-tight {syncPaused || (status.configured && !status.realtimeConnected)
                                ? 'text-amber-600 dark:text-amber-400'
                                : status.realtimeConnected
                                  ? 'text-emerald-600 dark:text-emerald-400'
                                  : 'text-slate-500 dark:text-slate-400'}">
                                {syncPaused
                                    ? 'Pausada'
                                    : online
                                      ? 'Activa · WebSocket'
                                      : status.configured
                                        ? 'Reconectando WebSocket'
                                        : 'Sin configurar'}
                            </span>
                        </div>
                        <div class="flex justify-between items-center text-xs p-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-sm gap-2">
                            <span class="text-slate-500 font-medium shrink-0">Este dispositivo:</span>
                            <span class="text-slate-700 dark:text-slate-300 font-mono text-[10px] truncate text-right">
                                {status.deviceId || '—'}
                            </span>
                        </div>

                        {#if syncPaused}
                            <div class="p-3 bg-amber-500/10 border border-amber-500/30 rounded-xl">
                                <p class="text-[11px] text-amber-700 dark:text-amber-300 leading-relaxed">
                                    El sync automático está <span class="font-bold">pausado</span>. Los datos
                                    no se suben ni se descargan de la nube. Úsalo para resetear/limpiar la base sin
                                    que la app la restaure. Reanuda cuando termines.
                                </p>
                            </div>
                        {/if}
                        {#if status.brake}
                            <div class="p-3 bg-rose-500/10 border border-rose-500/30 rounded-xl flex items-start gap-2">
                                <Trash2 size={14} class="text-rose-500 shrink-0 mt-0.5" />
                                <p class="text-[11px] text-rose-700 dark:text-rose-300 leading-relaxed break-all">
                                    Freno de seguridad por reintentos fallidos: <span class="font-bold">{status.brake}</span>.
                                    «Sincronizar ahora» lo ignora y reintenta igual.
                                </p>
                            </div>
                        {/if}
                    </div>
                </div>

                <div class="mt-8 space-y-3">
                    <button
                        type="button"
                        onclick={handleTest}
                        disabled={isTesting || !workerUrl || !key}
                        class="w-full py-3 px-4 bg-gradient-to-r from-emerald-600 to-emerald-700 hover:from-emerald-700 hover:to-emerald-800 text-white rounded-2xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 disabled:from-slate-300 disabled:to-slate-400 shadow-lg shadow-emerald-600/10 hover:scale-[1.01] active:scale-[0.99]"
                    >
                        {#if isTesting}
                            <RefreshCw class="animate-spin" size={14} />
                        {:else}
                            <Wifi size={14} />
                        {/if}
                        Probar conexión
                    </button>

                    <button
                        type="button"
                        onclick={() => handleSync(false)}
                        disabled={isSyncing || !status.configured || syncPaused}
                        class="w-full py-3 px-4 bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-700 hover:to-teal-700 text-white rounded-2xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 disabled:from-slate-300 disabled:to-slate-400 shadow-lg shadow-emerald-600/10 hover:scale-[1.01] active:scale-[0.99]"
                    >
                        <RefreshCw class={isSyncing ? 'animate-spin' : ''} size={14} />
                        Sincronizar ahora
                    </button>

                    <button
                        type="button"
                        onclick={() => handleSync(true)}
                        disabled={isSyncing || !status.configured || syncPaused}
                        class="w-full py-2.5 px-4 border border-emerald-500/30 text-emerald-600 dark:text-emerald-400 hover:bg-emerald-500/10 rounded-2xl text-[11px] font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 disabled:opacity-40"
                    >
                        Subir todo (empuje completo)
                    </button>

                    <button
                        type="button"
                        onclick={() => (showRestoreConfirm = true)}
                        disabled={isRestoring || !status.configured}
                        class="w-full py-2.5 px-4 border border-sky-500/30 text-sky-600 dark:text-sky-400 hover:bg-sky-500/10 rounded-2xl text-[11px] font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 disabled:opacity-40"
                    >
                        <Download class={isRestoring ? 'animate-spin' : ''} size={13} />
                        Restaurar desde la nube
                    </button>

                    <button
                        type="button"
                        onclick={toggleSyncPaused}
                        disabled={!status.configured}
                        class="w-full py-3 px-4 rounded-2xl text-xs font-black uppercase tracking-wider transition-all flex items-center justify-center gap-2 shadow-lg hover:scale-[1.01] active:scale-[0.99] disabled:from-slate-300 disabled:to-slate-400 {syncPaused
                            ? 'bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-700 hover:to-teal-700 text-white shadow-emerald-600/10'
                            : 'bg-gradient-to-r from-amber-500 to-orange-500 hover:from-amber-600 hover:to-orange-600 text-white shadow-amber-600/10'}"
                    >
                        {#if syncPaused}
                            <Play size={14} />
                            Reanudar sincronización
                        {:else}
                            <Pause size={14} />
                            Pausar sincronización
                        {/if}
                    </button>
                </div>
            </div>
        </div>

        <!-- Synced data overview -->
        <div class="space-y-4">
            <h3 class="text-xs font-bold text-slate-400 uppercase tracking-widest flex items-center gap-2">
                <Cloud size={14} class="text-emerald-500" />
                Datos que se sincronizan
            </h3>

            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                {#each SYNC_GROUPS as group (group.title)}
                    <div class="p-4 rounded-2xl border space-y-3 bg-slate-50 dark:bg-slate-800/30 border-slate-200 dark:border-slate-800">
                        <div class="flex items-center gap-2">
                            {#if group.title === 'Sistema'}
                                <UserCircle size={14} class="text-slate-400" />
                            {:else}
                                <Users size={14} class="text-slate-400" />
                            {/if}
                            <span class="text-xs font-black text-slate-700 dark:text-slate-200 uppercase tracking-wider">
                                {group.title}
                            </span>
                        </div>
                        <div class="flex flex-wrap gap-1.5">
                            {#each group.tables.filter((t) => status.tables.includes(t)) as table (table)}
                                <span class="px-2 py-1 rounded-lg text-[10px] font-bold bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700">
                                    {TABLE_LABELS[table] ?? table}
                                </span>
                            {/each}
                        </div>
                    </div>
                {/each}

                <div class="p-4 rounded-2xl border space-y-3 bg-amber-500/5 border-amber-500/25">
                    <div class="flex items-center gap-2">
                        <Fingerprint size={14} class="text-amber-600 dark:text-amber-400" />
                        <span class="text-xs font-black text-amber-700 dark:text-amber-300 uppercase tracking-wider">
                            No viaja
                        </span>
                    </div>
                    <div class="flex flex-wrap gap-1.5">
                        {#each LOCAL_ONLY as item (item.label)}
                            <span class="px-2 py-1 rounded-lg text-[10px] font-bold bg-white dark:bg-slate-900 text-amber-700/80 dark:text-amber-300/80 border border-amber-500/20">
                                {item.label}
                            </span>
                        {/each}
                    </div>
                    <p class="text-[11px] text-amber-700/80 dark:text-amber-300/80 leading-relaxed">
                        Las huellas se quedan en el lector de este equipo: el contrato del kit es JSON y una
                        plantilla biométrica es BLOB, además de materia sensible. Al restaurar desde la nube
                        hay que volver a capturarlas aquí.
                    </p>
                </div>
            </div>

            {#if extraTables.length}
                <div class="flex flex-wrap gap-1.5">
                    {#each extraTables as table (table)}
                        <span class="px-2 py-1 rounded-lg text-[10px] font-bold bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700">
                            {TABLE_LABELS[table] ?? table}
                        </span>
                    {/each}
                </div>
            {/if}
        </div>

        <!-- Bottom Info Banner -->
        <div class="p-5 bg-gradient-to-r from-emerald-500/5 to-teal-500/5 dark:from-emerald-950/20 dark:to-teal-950/10 border border-emerald-500/20 rounded-2xl flex gap-4 shadow-sm">
            <div class="w-10 h-10 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-500 flex items-center justify-center shrink-0">
                <CheckCircle2 size={20} />
            </div>
            <div>
                <h4 class="text-sm font-bold text-slate-900 dark:text-slate-200 mb-1">Cómo conectar un equipo nuevo</h4>
                <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
                    Pega la URL del worker y la clave de conexión, pulsa <span class="font-semibold text-slate-600 dark:text-slate-300">Guardar y sincronizar</span>{' '}
                    y la app sube lo local y baja lo que falte. La configuración vive en la base de
                    datos de este equipo, así que sobrevive a los reinicios; solo se pierde si usas
                    «Desconectar este equipo».
                </p>
            </div>
        </div>
    </div>

    <!-- Confirmación de restaurar: reemplaza los datos locales por los de la nube -->
    {#if showRestoreConfirm}
        <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
                onclick={() => { if (!isRestoring) showRestoreConfirm = false; }}
            ></div>
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div
                class="bg-white dark:bg-slate-900 border border-sky-500/30 rounded-2xl shadow-2xl p-6 w-full max-w-md relative z-10 animate-in zoom-in-95 duration-200 space-y-4"
                onclick={(e) => e.stopPropagation()}
                role="dialog"
                aria-modal="true"
                tabindex="-1"
                onkeydown={(e) => e.key === 'Escape' && !isRestoring && (showRestoreConfirm = false)}
            >
                <div class="flex items-center gap-3">
                    <div class="p-2 bg-sky-500/10 rounded-xl text-sky-600 dark:text-sky-400">
                        <Download size={20} />
                    </div>
                    <h3 class="text-lg font-black text-slate-900 dark:text-slate-100">Restaurar desde la nube</h3>
                </div>
                <p class="text-sm text-slate-600 dark:text-slate-400 leading-relaxed">
                    Las tablas sincronizables de <span class="font-bold">este equipo</span> se vacían y se rellenan con
                    lo que haya en la nube. Lo que esté en la nube no se toca. La biometría y la configuración local
                    no viajan, así que se quedan como están.
                </p>
                <div class="flex flex-wrap gap-2 justify-end">
                    <button
                        type="button"
                        onclick={() => (showRestoreConfirm = false)}
                        class="px-4 py-2 rounded-xl text-xs font-black uppercase tracking-wider text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800"
                    >
                        Cancelar
                    </button>
                    <button
                        type="button"
                        onclick={handleRestore}
                        disabled={isRestoring}
                        class="px-4 py-2 rounded-xl text-xs font-black uppercase tracking-wider text-white bg-gradient-to-r from-sky-600 to-cyan-600 hover:from-sky-700 hover:to-cyan-700 shadow-lg shadow-sky-600/20 disabled:opacity-50"
                    >
                        {isRestoring ? 'Restaurando…' : 'Restaurar'}
                    </button>
                </div>
            </div>
        </div>
    {/if}

    <!-- Footer -->
    <div class="p-5 bg-slate-50 dark:bg-slate-950/40 border-t border-slate-200 dark:border-slate-800 flex flex-wrap gap-4 items-center justify-between">
        <p class="text-[10px] text-slate-400 dark:text-slate-500 font-bold uppercase tracking-wider">
            Motor: Worker de Cloudflare + D1 (protocolo hello/push/pull del kit de sincronización)
        </p>
    </div>
</div>
