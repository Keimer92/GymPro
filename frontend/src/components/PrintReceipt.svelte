<script lang="ts">
    import { toast } from 'svelte-sonner';
    import { printHtml } from '../lib/print';

    interface PrintReceiptProps {
        htmlContent: string;
    }

    let { htmlContent }: PrintReceiptProps = $props();

    function handlePrint() {
        if (!htmlContent) {
            toast.error('Error al preparar impresión');
            return;
        }
        printHtml(htmlContent, {
            title: 'Imprimir Recibo',
            printCss: '@media print { @page { margin: 0; size: auto; } body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }',
        });
    }
</script>

<button
    onclick={handlePrint}
    class="text-xs flex items-center gap-1 hover:text-white hover:bg-slate-600 px-2 py-1 rounded transition-all cursor-pointer"
    title="Imprimir recibo"
>
    <svg
        xmlns="http://www.w3.org/2000/svg"
        width="14"
        height="14"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        class="text-indigo-400"
    >
        <polyline points="6 9 6 2 18 2 18 9"></polyline>
        <path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"></path>
        <rect x="6" y="14" width="12" height="8"></rect>
    </svg>
    <span>Imprimir</span>
</button>
