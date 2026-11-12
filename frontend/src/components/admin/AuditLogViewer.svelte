<script lang="ts">
    import { Search, RefreshCw } from 'lucide-svelte';
    import { format, parseISO } from 'date-fns';
    import { es } from 'date-fns/locale';
    import { AuditService } from '../../../bindings/gympro';
    import type { AuditLog } from '../../lib/types';

    let logs = $state<AuditLog[]>([]);
    let loading = $state(true);
    let filter = $state('');

    async function loadLogs() {
        loading = true;
        try {
            logs = (await AuditService.GetAuditLogs(100, 0)) ?? [];
        } catch (error) {
            console.error('Error loading audit logs:', error);
        } finally {
            loading = false;
        }
    }

    loadLogs();

    const filteredLogs = $derived(
        logs.filter((log) =>
            log.username.toLowerCase().includes(filter.toLowerCase()) ||
            log.action.toLowerCase().includes(filter.toLowerCase()) ||
            (!!log.details && log.details.toLowerCase().includes(filter.toLowerCase()))
        )
    );

    function getActionColor(action: string): string {
        switch (action) {
            case 'LOGIN': return 'text-emerald-600 bg-emerald-100 dark:bg-emerald-900/30 dark:text-emerald-400';
            case 'DELETE': return 'text-red-600 bg-red-100 dark:bg-red-900/30 dark:text-red-400';
            case 'CREATE': return 'text-blue-600 bg-blue-100 dark:bg-blue-900/30 dark:text-blue-400';
            case 'UPDATE': return 'text-amber-600 bg-amber-100 dark:bg-amber-900/30 dark:text-amber-400';
            default: return 'text-slate-600 bg-slate-100 dark:bg-slate-800 dark:text-slate-400';
        }
    }

    // Convert UTC date to local timezone and format
    function formatLocalDate(utcDateString: string): string {
        try {
            // Ensure the date is treated as UTC by appending 'Z' if not present
            const utcDateStr = utcDateString.endsWith('Z') ? utcDateString : `${utcDateString}Z`;

            // Parse the UTC date
            const utcDate = parseISO(utcDateStr);

            // format() will display in local timezone since the Date object is in UTC
            return format(utcDate, 'dd MMM yyyy HH:mm:ss', { locale: es });
        } catch (error) {
            console.error('Error formatting date:', error, utcDateString);
            return utcDateString;
        }
    }
</script>

<div class="space-y-6">
    <div class="flex flex-col sm:flex-row gap-4 justify-between items-center">
        <div class="relative w-full sm:w-96">
            <Search class="absolute left-3 top-1/2 transform -translate-y-1/2 text-slate-400" size={20} />
            <input
                type="text"
                placeholder="Buscar en registros..."
                bind:value={filter}
                aria-label="Buscar en registros"
                class="w-full pl-10 pr-4 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg focus:ring-2 focus:ring-indigo-500 outline-none transition-all"
            />
        </div>
        <button
            onclick={loadLogs}
            class="flex items-center gap-2 px-4 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors text-slate-600 dark:text-slate-300"
        >
            <RefreshCw size={18} class={loading ? 'animate-spin' : ''} />
            <span>Actualizar</span>
        </button>
    </div>

    <div class="bg-white dark:bg-slate-900 glossy-card rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden shadow-sm">
        <div class="overflow-x-auto">
            <table class="w-full text-left border-collapse">
                <thead>
                    <tr class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-800">
                        <th class="p-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">Fecha y Hora</th>
                        <th class="p-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">Usuario</th>
                        <th class="p-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">Acción</th>
                        <th class="p-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">Detalles</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
                    {#if loading}
                        <tr>
                            <td colspan="4" class="p-8 text-center text-slate-500">
                                Cargando registros...
                            </td>
                        </tr>
                    {:else if filteredLogs.length === 0}
                        <tr>
                            <td colspan="4" class="p-8 text-center text-slate-500">
                                No se encontraron registros.
                            </td>
                        </tr>
                    {:else}
                        {#each filteredLogs as log (log.id)}
                            <tr class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
                                <td class="p-4 text-sm text-slate-600 dark:text-slate-300 whitespace-nowrap">
                                    {formatLocalDate(String(log.created_at))}
                                </td>
                                <td class="p-4 text-sm font-medium text-slate-900 dark:text-white">
                                    {log.username}
                                </td>
                                <td class="p-4">
                                    <span class="px-2 py-1 rounded-full text-xs font-bold {getActionColor(log.action)}">
                                        {log.action}
                                    </span>
                                </td>
                                <td class="p-4 text-sm text-slate-600 dark:text-slate-300">
                                    {log.details || '-'}
                                    {#if log.entity_type && log.entity_id}
                                        <span class="block text-xs text-slate-400 mt-1">
                                            ID: {log.entity_type} #{log.entity_id.substring(0, 8)}
                                        </span>
                                    {/if}
                                </td>
                            </tr>
                        {/each}
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
