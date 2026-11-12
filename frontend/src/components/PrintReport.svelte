<script lang="ts">
    import { toast } from 'svelte-sonner';
    import { printHtml } from '../lib/print';

    interface PrintReportProps {
        targetId: string;
    }

    let { targetId }: PrintReportProps = $props();

    const printCss = `
        @media print {
            @page { margin: 10mm; size: auto; }
            body { -webkit-print-color-adjust: exact; print-color-adjust: exact; margin: 0; }
        }
    `;

    function handlePrint() {
        const printDiv = document.getElementById(targetId);
        if (!printDiv) {
            toast.error('Contenedor de impresión no encontrado');
            return;
        }

        printHtml(printDiv.innerHTML, {
            title: 'Imprimir Reporte',
            printCss,
            bodyStyle: 'width: 190mm; margin: 0 auto',
        });
    }
</script>

<button
    onclick={handlePrint}
    class="group flex items-center gap-2 px-4 py-2 bg-indigo-500/10 hover:bg-indigo-500/20 text-indigo-400 rounded-xl border border-indigo-500/20 hover:border-indigo-500/30 transition-all duration-200 text-xs font-bold shadow-sm"
    title="Imprimir reporte"
>
    <svg
        xmlns="http://www.w3.org/2000/svg"
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        class="group-hover:scale-110 transition-transform"
    >
        <polyline points="6 9 6 2 18 2 18 9"></polyline>
        <path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"></path>
        <rect x="6" y="14" width="12" height="8"></rect>
    </svg>
    <span>Imprimir</span>
</button>
