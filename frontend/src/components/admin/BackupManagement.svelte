<script lang="ts">
    import { onMount } from 'svelte';
    import {
        Database,
        RefreshCw,
        Trash2,
        HardDrive,
        AlertTriangle,
        FileUp,
        CheckCircle,
        FolderUp,
        FolderDown,
        FolderOpen
    } from 'lucide-svelte';
    import { Dialogs } from '@wailsio/runtime';
    import { BackupService } from '../../../bindings/gympro';
    import type { BackupFile, CommandActor } from '../../../bindings/gympro/internal/models/models.js';
    import { usePermissions } from '../../lib/permissions';
    import { app } from '../../lib/app-store.svelte';

    let backups = $state<BackupFile[]>([]);
    let loading = $state(true);
    const { can } = usePermissions();
    let creating = $state(false);
    let restoring = $state(false);
    let exporting = $state(false);
    let importing = $state(false);
    let openingFolder = $state(false);
    let message = $state<{ type: 'success' | 'error'; text: string } | null>(null);
    let deleteConfirm = $state<{ isOpen: boolean; path: string | null }>({ isOpen: false, path: null });
    let restoreConfirm = $state<{ isOpen: boolean; path: string | null }>({ isOpen: false, path: null });

    function currentActor(): CommandActor | null {
        return app.user ? { id: app.user.id, username: app.user.username } : null;
    }

    async function loadBackups() {
        try {
            backups = (await BackupService.GetBackups()) ?? [];
        } catch (error) {
            console.error('Error loading backups:', error);
            message = { type: 'error', text: 'Error al cargar copias de seguridad' };
        } finally {
            loading = false;
        }
    }

    onMount(() => {
        loadBackups();
    });

    async function handleCreateBackup() {
        creating = true;
        message = null;
        try {
            await BackupService.CreateBackup(null, currentActor());
            message = { type: 'success', text: 'Copia de seguridad creada exitosamente' };
            loadBackups();
        } catch (error) {
            console.error('Error creating backup:', error);
            message = { type: 'error', text: 'Error al crear la copia de seguridad' };
        } finally {
            creating = false;
        }
    }

    function handleRestoreBackup(path: string) {
        restoreConfirm = { isOpen: true, path };
    }

    async function confirmRestoreBackup() {
        if (!restoreConfirm.path) return;

        restoring = true;
        message = null;
        try {
            await BackupService.RestoreBackup(restoreConfirm.path, currentActor());
            message = { type: 'success', text: 'Base de datos restaurada. Por favor reinicia la aplicación.' };
            alert('Restauración completada. La aplicación debe reiniciarse para aplicar los cambios.');
        } catch (error) {
            console.error('Error restoring backup:', error);
            message = { type: 'error', text: 'Error al restaurar la base de datos' };
        } finally {
            restoring = false;
            restoreConfirm = { isOpen: false, path: null };
        }
    }

    function handleDeleteBackup(path: string) {
        deleteConfirm = { isOpen: true, path };
    }

    async function confirmDeleteBackup() {
        if (!deleteConfirm.path) return;

        try {
            await BackupService.DeleteBackup(deleteConfirm.path, currentActor());
            message = { type: 'success', text: 'Copia de seguridad eliminada' };
            loadBackups();
        } catch (error) {
            console.error('Error deleting backup:', error);
            message = { type: 'error', text: 'Error al eliminar la copia de seguridad' };
        } finally {
            deleteConfirm = { isOpen: false, path: null };
        }
    }

    async function handleExportDatabase() {
        try {
            // Open folder selection dialog
            const selectedFolder = await Dialogs.OpenFile({
                CanChooseDirectories: true,
                CanChooseFiles: false,
                AllowsMultipleSelection: false,
                Title: 'Seleccionar carpeta para exportar la base de datos',
            });

            if (!selectedFolder) {
                return; // User cancelled
            }

            exporting = true;
            message = null;

            const exportPath = await BackupService.ExportDBToFolder(
                Array.isArray(selectedFolder) ? selectedFolder[0] : selectedFolder,
                currentActor(),
            );

            message = {
                type: 'success',
                text: `Base de datos exportada exitosamente a: ${exportPath}`,
            };
        } catch (error) {
            console.error('Error exporting database:', error);
            message = { type: 'error', text: 'Error al exportar la base de datos' };
        } finally {
            exporting = false;
        }
    }

    async function handleImportDatabase() {
        try {
            // Open file selection dialog for .db files
            const selectedFile = await Dialogs.OpenFile({
                CanChooseDirectories: false,
                CanChooseFiles: true,
                AllowsMultipleSelection: false,
                Filters: [{ DisplayName: 'Database Files', Pattern: '*.db' }],
                Title: 'Seleccionar archivo de base de datos para importar',
            });

            if (!selectedFile) {
                return; // User cancelled
            }

            // Confirm import with user
            const confirmed = window.confirm(
                '¿Estás seguro de importar esta base de datos? Se creará un respaldo automático de los datos actuales, pero se recomienda reiniciar la aplicación después de la importación.'
            );

            if (!confirmed) {
                return;
            }

            importing = true;
            message = null;

            const importPath = await BackupService.ImportDBFromFile(
                Array.isArray(selectedFile) ? selectedFile[0] : selectedFile,
                currentActor(),
            );

            message = {
                type: 'success',
                text: `Base de datos importada exitosamente desde: ${importPath}. Por favor reinicia la aplicación.`,
            };

            // Reload backups
            loadBackups();
        } catch (error) {
            console.error('Error importing database:', error);
            message = { type: 'error', text: 'Error al importar la base de datos' };
        } finally {
            importing = false;
        }
    }

    async function handleOpenBackupsFolder() {
        try {
            openingFolder = true;
            message = null;

            const folderPath = await BackupService.OpenBackupsFolder();

            message = {
                type: 'success',
                text: `Carpeta de respaldos abierta: ${folderPath}`,
            };
        } catch (error) {
            console.error('Error opening backups folder:', error);
            message = { type: 'error', text: 'Error al abrir la carpeta de respaldos' };
        } finally {
            openingFolder = false;
        }
    }

    function formatBytes(bytes: number, decimals = 2): string {
        if (!+bytes) return '0 Bytes';
        const k = 1024;
        const dm = decimals < 0 ? 0 : decimals;
        const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return `${parseFloat((bytes / Math.pow(k, i)).toFixed(dm))} ${sizes[i]}`;
    }
</script>

<div class="bg-white dark:bg-slate-900 glossy-card rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
    <div class="p-6 border-b border-slate-200 dark:border-slate-800 flex justify-between items-center">
        <div>
            <h2 class="text-xl font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                <Database class="text-indigo-500" />
                Copias de Seguridad
            </h2>
            <p class="text-slate-500 dark:text-slate-400 text-sm mt-1">
                Gestiona los respaldos de la base de datos del sistema.
            </p>
        </div>
        <div class="flex gap-3">
            {#if can('backups:write')}
                <button
                    type="button"
                    onclick={handleOpenBackupsFolder}
                    disabled={openingFolder}
                    class="flex items-center gap-2 px-4 py-2 bg-slate-600 hover:bg-slate-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                    {#if openingFolder}
                        <RefreshCw class="animate-spin" size={18} />
                    {:else}
                        <FolderOpen size={18} />
                    {/if}
                    Abrir Carpeta
                </button>
            {/if}
            {#if can('backups:write')}
                <button
                    type="button"
                    onclick={handleExportDatabase}
                    disabled={exporting || creating || restoring || importing}
                    class="flex items-center gap-2 px-4 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                    {#if exporting}
                        <RefreshCw class="animate-spin" size={18} />
                    {:else}
                        <FolderUp size={18} />
                    {/if}
                    Exportar BD
                </button>
            {/if}
            {#if can('backups:write')}
                <button
                    type="button"
                    onclick={handleImportDatabase}
                    disabled={importing || creating || restoring || exporting}
                    class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                    {#if importing}
                        <RefreshCw class="animate-spin" size={18} />
                    {:else}
                        <FolderDown size={18} />
                    {/if}
                    Importar BD
                </button>
            {/if}
            {#if can('backups:write')}
                <button
                    type="button"
                    onclick={handleCreateBackup}
                    disabled={creating || restoring || exporting || importing}
                    class="flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                >
                    {#if creating}
                        <RefreshCw class="animate-spin" size={18} />
                    {:else}
                        <FileUp size={18} />
                    {/if}
                    Crear Nuevo Respaldo
                </button>
            {/if}
        </div>
    </div>

    {#if message}
        <div class="p-4 {message.type === 'success' ? 'bg-emerald-50 dark:bg-emerald-900/20 text-emerald-600 dark:text-emerald-400' : 'bg-rose-50 dark:bg-rose-900/20 text-rose-600 dark:text-rose-400'} flex items-center gap-2 text-sm font-medium">
            {#if message.type === 'success'}
                <CheckCircle size={18} />
            {:else}
                <AlertTriangle size={18} />
            {/if}
            {message.text}
        </div>
    {/if}

    <div class="p-6">
        <div class="overflow-x-auto">
            <table class="w-full text-left border-collapse">
                <thead>
                    <tr class="border-b border-slate-200 dark:border-slate-800">
                        <th class="py-3 px-4 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Nombre del Archivo</th>
                        <th class="py-3 px-4 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Fecha de Creación</th>
                        <th class="py-3 px-4 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Tamaño</th>
                        <th class="py-3 px-4 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider text-right">Acciones</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
                    {#if loading}
                        <tr>
                            <td colspan={4} class="py-8 text-center text-slate-500">
                                <RefreshCw class="animate-spin mx-auto mb-2" size={24} />
                                Cargando respaldos...
                            </td>
                        </tr>
                    {:else if backups.length === 0}
                        <tr>
                            <td colspan={4} class="py-8 text-center text-slate-500">
                                <HardDrive class="mx-auto mb-2 opacity-50" size={32} />
                                No hay copias de seguridad disponibles.
                            </td>
                        </tr>
                    {:else}
                        {#each backups as backup (backup.path)}
                            <tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
                                <td class="py-3 px-4 text-sm font-medium text-slate-900 dark:text-slate-200">
                                    {backup.name}
                                </td>
                                <td class="py-3 px-4 text-sm text-slate-500 dark:text-slate-400">
                                    {backup.created_at}
                                </td>
                                <td class="py-3 px-4 text-sm text-slate-500 dark:text-slate-400">
                                    {formatBytes(backup.size)}
                                </td>
                                <td class="py-3 px-4 text-right space-x-2">
                                    {#if can('backups:restore')}
                                        <button
                                            type="button"
                                            onclick={() => handleRestoreBackup(backup.path)}
                                            disabled={restoring}
                                            class="p-1.5 text-indigo-600 hover:bg-indigo-50 dark:text-indigo-400 dark:hover:bg-indigo-900/30 rounded-lg transition-colors"
                                            title="Restaurar esta copia"
                                        >
                                            <RefreshCw size={18} />
                                        </button>
                                    {/if}
                                    {#if can('backups:delete')}
                                        <button
                                            type="button"
                                            onclick={() => handleDeleteBackup(backup.path)}
                                            class="p-1.5 text-rose-600 hover:bg-rose-50 dark:text-rose-400 dark:hover:bg-rose-900/30 rounded-lg transition-colors"
                                            title="Eliminar copia"
                                        >
                                            <Trash2 size={18} />
                                        </button>
                                    {/if}
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>

        <div class="mt-6 p-4 bg-amber-50 dark:bg-amber-900/10 border border-amber-200 dark:border-amber-900/30 rounded-lg flex gap-3">
            <AlertTriangle class="text-amber-600 dark:text-amber-500 shrink-0" />
            <div>
                <h4 class="font-semibold text-amber-800 dark:text-amber-400 text-sm">Información Importante</h4>
                <p class="text-amber-700 dark:text-amber-500/80 text-xs mt-1">
                    Al restaurar una copia de seguridad, todos los datos actuales serán reemplazados por los de la copia seleccionada.
                    Se recomienda crear un respaldo nuevo antes de restaurar uno antiguo.
                </p>
            </div>
        </div>
    </div>
</div>

<!-- Delete Confirmation Modal -->
{#if deleteConfirm.isOpen}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => (deleteConfirm = { isOpen: false, path: null })}
        ></div>
        <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
            <div class="flex flex-col items-center text-center">
                <div class="w-16 h-16 bg-red-500/10 rounded-full flex items-center justify-center mb-4 border border-red-500/20">
                    <Trash2 class="text-red-500" size={32} />
                </div>
                <h3 class="text-xl font-bold text-slate-100 mb-2">¿Eliminar Respaldo?</h3>
                <p class="text-slate-400 text-sm mb-6">
                    ¿Estás seguro de eliminar esta copia de seguridad? Esta acción no se puede deshacer.
                </p>
                <div class="flex gap-3 w-full">
                    <button
                        type="button"
                        onclick={() => (deleteConfirm = { isOpen: false, path: null })}
                        class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                    >
                        Cancelar
                    </button>
                    <button
                        type="button"
                        onclick={confirmDeleteBackup}
                        class="flex-1 px-4 py-2.5 bg-red-600 hover:bg-red-700 text-white font-semibold rounded-xl transition-all shadow-lg shadow-red-600/20 active:scale-95"
                    >
                        Eliminar
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<!-- Restore Confirmation Modal -->
{#if restoreConfirm.isOpen}
    <div class="fixed inset-0 z-[100] flex items-center justify-center p-4">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
            class="absolute inset-0 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-300"
            onclick={() => (restoreConfirm = { isOpen: false, path: null })}
        ></div>
        <div class="bg-slate-900 border border-slate-700 rounded-2xl shadow-2xl p-6 w-full max-w-sm relative z-10 animate-in zoom-in-95 duration-200">
            <div class="flex flex-col items-center text-center">
                <div class="w-16 h-16 bg-indigo-500/10 rounded-full flex items-center justify-center mb-4 border border-indigo-500/20">
                    <RefreshCw class="text-indigo-500" size={32} />
                </div>
                <h3 class="text-xl font-bold text-slate-100 mb-2">¿Restaurar Respaldo?</h3>
                <p class="text-slate-400 text-sm mb-6">
                    ¿Estás seguro de que quieres restaurar esta copia? Se perderán todos los datos actuales y la aplicación deberá reiniciarse.
                </p>
                <div class="flex gap-3 w-full">
                    <button
                        type="button"
                        onclick={() => (restoreConfirm = { isOpen: false, path: null })}
                        class="flex-1 px-4 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-xl transition-colors border border-slate-700"
                    >
                        Cancelar
                    </button>
                    <button
                        type="button"
                        onclick={confirmRestoreBackup}
                        class="flex-1 px-4 py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-xl transition-all shadow-lg active:scale-95"
                    >
                        Restaurar
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}
