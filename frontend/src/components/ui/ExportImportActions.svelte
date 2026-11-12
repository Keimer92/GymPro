<script lang="ts">
    import { Download, FileSpreadsheet } from 'lucide-svelte';

    interface ExportImportActionsProps {
        onExport: () => void;
        onImport: () => void;
        isExporting?: boolean;
        class?: string;
    }

    let { onExport, onImport, isExporting = false, class: className = '' }: ExportImportActionsProps = $props();
</script>

<div class={`flex items-center gap-2 ${className}`}>
    <button
        onclick={() => onExport()}
        disabled={isExporting}
        class="group flex items-center gap-2 px-4 py-2 bg-amber-500/10 hover:bg-amber-500/20 text-amber-400 rounded-xl border border-amber-500/20 hover:border-amber-500/30 transition-all duration-200 text-xs font-bold shadow-sm disabled:opacity-50 disabled:cursor-not-allowed"
        title="Exportar a Excel"
    >
        <Download size={16} class="group-hover:scale-110 transition-transform" />
        <span>Exportar</span>
    </button>
    <button
        onclick={onImport}
        class="group flex items-center gap-2 px-4 py-2 bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-400 rounded-xl border border-emerald-500/20 hover:border-emerald-500/30 transition-all duration-200 text-xs font-bold shadow-sm"
        title="Importar desde Excel"
    >
        <FileSpreadsheet size={16} class="group-hover:scale-110 transition-transform" />
        <span>Importar</span>
    </button>
</div>
