<script lang="ts">
    import { Filter, Trash2, X } from 'lucide-svelte';

    interface Props {
        filterStatus: 'active' | 'inactive' | 'all';
        inactiveMonths: number | null;
        filteredCount: number;
        onFilterStatusChange: (status: 'active' | 'inactive' | 'all') => void;
        onInactiveMonthsChange: (months: number | null) => void;
        onDeleteFiltered: () => void;
    }

    let {
        filterStatus,
        inactiveMonths,
        filteredCount,
        onFilterStatusChange,
        onInactiveMonthsChange,
        onDeleteFiltered,
    }: Props = $props();

    let showPopover = $state(false);

    function handleInactiveClick() {
        if (filterStatus === 'inactive') {
            showPopover = !showPopover;
        } else {
            onFilterStatusChange('inactive');
            showPopover = true;
        }
    }
</script>

<div class="relative">
    <div class="flex bg-slate-800 p-1 rounded-lg border border-slate-700 items-center">
        <button
            type="button"
            onclick={() => {
                onFilterStatusChange('all');
                onInactiveMonthsChange(null);
                showPopover = false;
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
                onFilterStatusChange('active');
                onInactiveMonthsChange(null);
                showPopover = false;
            }}
            class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {filterStatus === 'active'
                ? 'bg-indigo-600 text-white shadow-sm'
                : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
        >
            Vigentes
        </button>
        <button
            type="button"
            onclick={handleInactiveClick}
            class="px-3 py-1.5 rounded-md text-sm font-medium transition-all {filterStatus === 'inactive'
                ? 'bg-rose-600 text-white shadow-sm'
                : 'text-slate-400 hover:text-slate-200 hover:bg-slate-700'}"
        >
            Vencidos
        </button>
    </div>

    {#if showPopover && filterStatus === 'inactive'}
        <div class="absolute top-full right-0 mt-3 z-50 animate-in fade-in zoom-in-95 duration-200 origin-top-right">
            <div class="bg-slate-800 border border-slate-700 p-3 rounded-xl shadow-xl shadow-black/50 flex flex-col gap-3 min-w-[280px] relative">
                <!-- Flecha decorativa -->
                <div class="absolute -top-1.5 right-8 w-3 h-3 bg-slate-800 border-t border-l border-slate-700 transform rotate-45"></div>

                <div class="flex flex-col gap-2">
                    <!-- svelte-ignore a11y_label_has_associated_control -->
                    <label class="text-xs font-medium text-slate-400 uppercase tracking-wider">Filtrar por inactividad</label>
                    <div class="flex items-center gap-2 bg-slate-900/50 p-1 rounded-lg border border-slate-700">
                        <Filter size={16} class="text-slate-500 ml-2" />
                        <select
                            value={inactiveMonths === null ? '' : String(inactiveMonths)}
                            onchange={(e) => onInactiveMonthsChange(e.currentTarget.value === '' ? null : Number(e.currentTarget.value))}
                            class="bg-transparent text-slate-200 text-sm rounded-md border-none py-1.5 pl-2 pr-8 focus:ring-0 w-full cursor-pointer [&>option]:bg-slate-800 [&>option]:text-slate-200"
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

                {#if filteredCount > 0}
                    <div class="h-px bg-slate-700 w-full"></div>
                    <div class="flex flex-col gap-2">
                        <!-- svelte-ignore a11y_label_has_associated_control -->
                        <label class="text-xs font-medium text-slate-400 uppercase tracking-wider">Acciones masivas</label>
                        <button
                            type="button"
                            onclick={() => {
                                onDeleteFiltered();
                                showPopover = false;
                            }}
                            class="w-full px-3 py-2 bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 hover:text-rose-300 text-sm font-medium rounded-lg border border-rose-500/20 transition-all flex items-center justify-center gap-2 group"
                        >
                            <Trash2 size={16} class="group-hover:scale-110 transition-transform" />
                            <span>Eliminar {filteredCount} clientes filtrados</span>
                        </button>
                    </div>
                {/if}

                <button
                    type="button"
                    onclick={() => (showPopover = false)}
                    class="absolute top-2 right-2 p-1.5 hover:bg-slate-700 rounded-full text-slate-500 hover:text-slate-200 transition-colors"
                >
                    <X size={14} />
                </button>
            </div>
        </div>
    {/if}
</div>
