<script lang="ts">
    import { onMount } from 'svelte';
    import { Download, X } from 'lucide-svelte';
    import { update } from '../../lib/update-store.svelte';
    import { onEvent } from '../../lib/events';

    const AUTO_CHECK_DELAY = 2500;

    onMount(() => {
        void update.loadInfo();

        const off = onEvent<{ percent: number }>('update-progress', (payload) => {
            if (typeof payload?.percent === 'number') update.setProgress(payload.percent);
        });

        const timer = setTimeout(() => void update.check(), AUTO_CHECK_DELAY);

        return () => {
            clearTimeout(timer);
            off();
        };
    });
</script>

{#if update.info?.available && !update.dismissed}
    <div class="fixed inset-0 z-[90] flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
        <div
            class="w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden animate-in zoom-in-95 duration-200"
            role="dialog"
            aria-modal="true"
            aria-labelledby="update-title"
        >
            <header class="flex items-start justify-between gap-3 px-6 py-5 border-b border-slate-200 dark:border-slate-800">
                <div class="flex items-center gap-3 min-w-0 flex-1">
                    <div class="w-9 h-9 shrink-0 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400 flex items-center justify-center">
                        <Download size={18} />
                    </div>
                    <div class="min-w-0">
                        <h2 id="update-title" class="text-sm font-semibold text-slate-900 dark:text-slate-100">
                            Nueva versión disponible
                        </h2>
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 break-all">
                            {update.current ? `v${update.current}` : ''} → v{update.info.version}
                        </p>
                    </div>
                </div>
                {#if !update.info.mandatory && !update.downloading && !update.installing}
                    <button
                        type="button"
                        onclick={() => update.dismiss()}
                        class="p-1.5 -mr-1.5 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                        title="Más tarde"
                        aria-label="Cerrar"
                    >
                        <X size={16} />
                    </button>
                {/if}
            </header>

            <div class="px-6 py-5 space-y-4">
                {#if update.info.notes}
                    <p class="text-sm text-slate-600 dark:text-slate-400 whitespace-pre-line leading-relaxed max-h-40 overflow-y-auto custom-scrollbar">
                        {update.info.notes}
                    </p>
                {/if}

                {#if update.background}
                    <p class="text-xs text-slate-600 dark:text-slate-400 bg-indigo-50 dark:bg-indigo-900/20 rounded-lg px-3 py-2 leading-relaxed">
                        La actualización se está descargando en segundo plano. Puedes cerrar la app: al terminar se abrirá el instalador automáticamente.
                    </p>
                {/if}

                {#if (update.downloading || update.installing) && !update.background}
                    <div class="space-y-2">
                        <div class="h-1.5 w-full rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
                            <div
                                class="h-full bg-indigo-500 transition-all duration-300"
                                style="width: {update.installing ? 100 : update.progress}%"
                            ></div>
                        </div>
                        <p class="text-xs text-slate-500 dark:text-slate-400">
                            {update.installing
                                ? 'Iniciando el instalador y cerrando la aplicación…'
                                : `Descargando… ${update.progress}%`}
                        </p>
                    </div>
                {/if}

                {#if update.error}
                    <p class="text-xs text-rose-600 dark:text-rose-400 bg-rose-50 dark:bg-rose-900/20 rounded-lg px-3 py-2">
                        {update.error}
                    </p>
                {/if}
            </div>

            <footer class="px-6 py-4 border-t border-slate-200 dark:border-slate-800 flex items-center justify-end gap-2">
                {#if update.background}
                    <button
                        type="button"
                        onclick={() => update.dismiss()}
                        class="px-3 py-2 rounded-lg text-xs font-medium text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                    >
                        Cerrar
                    </button>
                {:else}
                    {#if !update.info.mandatory}
                        <button
                            type="button"
                            onclick={() => update.dismiss()}
                            disabled={update.downloading || update.installing}
                            class="px-3 py-2 rounded-lg text-xs font-medium text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 disabled:opacity-50 transition-colors"
                        >
                            Más tarde
                        </button>
                    {/if}
                    <button
                        type="button"
                        onclick={() => update.install()}
                        disabled={update.downloading || update.installing}
                        class="px-4 py-2 rounded-lg text-xs font-semibold bg-indigo-600 hover:bg-indigo-700 disabled:bg-slate-300 dark:disabled:bg-slate-700 text-white transition-colors"
                    >
                        {update.downloading ? 'Descargando…' : update.installing ? 'Reiniciando…' : 'Actualizar ahora'}
                    </button>
                {/if}
            </footer>
        </div>
    </div>
{/if}
