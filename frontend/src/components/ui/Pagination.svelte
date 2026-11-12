<script lang="ts">
    import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from 'lucide-svelte';

    interface PaginationProps {
        currentPage: number;
        totalPages: number;
        totalItems: number;
        pageSize: number;
        onPageChange: (page: number) => void;
        onPageSizeChange?: (pageSize: number) => void;
        pageSizeOptions?: number[];
    }

    let {
        currentPage,
        totalPages,
        totalItems,
        pageSize,
        onPageChange,
        onPageSizeChange,
        pageSizeOptions = [25, 50, 100, 200],
    }: PaginationProps = $props();

    const startItem = $derived((currentPage - 1) * pageSize + 1);
    const endItem = $derived(Math.min(currentPage * pageSize, totalItems));

    // Números de página visibles
    const pages = $derived.by((): (number | string)[] => {
        const result: (number | string)[] = [];
        const maxVisible = 7;

        if (totalPages <= maxVisible) {
            for (let i = 1; i <= totalPages; i++) result.push(i);
        } else {
            result.push(1);
            if (currentPage > 3) result.push('...');

            const start = Math.max(2, currentPage - 1);
            const end = Math.min(totalPages - 1, currentPage + 1);

            for (let i = start; i <= end; i++) result.push(i);

            if (currentPage < totalPages - 2) result.push('...');
            result.push(totalPages);
        }

        return result;
    });

    const navButton =
        'p-2 rounded-lg text-slate-400 hover:bg-slate-700 hover:text-slate-200 disabled:opacity-30 disabled:cursor-not-allowed disabled:hover:bg-transparent disabled:hover:text-slate-400 transition-all duration-200';
</script>

{#if totalPages > 1}
    <div class="flex flex-col sm:flex-row items-center justify-between gap-4 px-4 py-3 bg-slate-800/50 border-t border-slate-700">
        <div class="flex items-center gap-3 text-sm text-slate-400">
            <span class="font-medium">
                {startItem}-{endItem} de <span class="text-slate-200">{totalItems}</span>
            </span>
            {#if onPageSizeChange}
                <select
                    value={pageSize}
                    onchange={(e) => onPageSizeChange(Number(e.currentTarget.value))}
                    class="px-2 py-1.5 bg-slate-900 border border-slate-700 rounded-lg text-sm text-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500/50 cursor-pointer hover:border-slate-600 transition-colors"
                >
                    {#each pageSizeOptions as size}
                        <option value={size} class="bg-slate-800 text-slate-200">{size} por página</option>
                    {/each}
                </select>
            {/if}
        </div>

        <div class="flex items-center gap-1">
            <button onclick={() => onPageChange(1)} disabled={currentPage === 1} class={navButton} title="Primera página">
                <ChevronsLeft class="w-4 h-4" />
            </button>
            <button onclick={() => onPageChange(currentPage - 1)} disabled={currentPage === 1} class={navButton} title="Página anterior">
                <ChevronLeft class="w-4 h-4" />
            </button>

            {#each pages as page, index}
                {#if typeof page === 'string'}
                    <span class="px-2 py-2 text-slate-500 font-medium">...</span>
                {:else}
                    <button
                        onclick={() => onPageChange(page)}
                        class="min-w-[36px] h-9 px-3 rounded-lg text-sm font-bold transition-all duration-200 {currentPage === page
                            ? 'bg-gradient-to-r from-indigo-600 to-violet-600 text-white shadow-lg shadow-indigo-500/20 hover:from-indigo-500 hover:to-violet-500'
                            : 'text-slate-400 hover:bg-slate-700 hover:text-slate-200'}"
                    >
                        {page}
                    </button>
                {/if}
            {/each}

            <button onclick={() => onPageChange(currentPage + 1)} disabled={currentPage === totalPages} class={navButton} title="Página siguiente">
                <ChevronRight class="w-4 h-4" />
            </button>
            <button onclick={() => onPageChange(totalPages)} disabled={currentPage === totalPages} class={navButton} title="Última página">
                <ChevronsRight class="w-4 h-4" />
            </button>
        </div>
    </div>
{/if}
