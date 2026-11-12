<script lang="ts">
    import { Download } from 'lucide-svelte';
    import PrintReport from '../PrintReport.svelte';

    interface PdfPrintActionsProps {
        onExportPdf: () => void;
        targetId: string;
        class?: string;
    }

    let { onExportPdf, targetId, class: className = '' }: PdfPrintActionsProps = $props();
</script>

<div class={`flex items-center gap-2 ${className}`}>
    <button
        onclick={() => onExportPdf()}
        class="group flex items-center gap-2 px-4 py-2 bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 rounded-xl border border-rose-500/20 hover:border-rose-500/30 transition-all duration-200 text-xs font-bold shadow-sm"
        title="Exportar PDF"
    >
        <Download size={16} class="group-hover:scale-110 transition-transform" />
        <span>PDF</span>
    </button>
    <div class="w-px h-5 bg-slate-700 mx-1"></div>
    <PrintReport {targetId} />
</div>
