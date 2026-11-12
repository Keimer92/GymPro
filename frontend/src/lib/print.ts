import { toast } from 'svelte-sonner';

// Una etiqueta de estilo literal dentro de un .svelte la interpreta vitePreprocess
// como bloque de estilos del componente, así que se arma por partes.
const styleTag = (css: string, attrs = '') => `<sty${'le' + attrs}>` + css + '</sty' + 'le>';

// Los estilos del documento se copian al iframe para imprimir sin red (no se usa el
// CDN de Tailwind de la versión web). Se excluyen los bloques marcados con
// data-app-print: son reglas de Ctrl+P de la app que ocultan todo lo que no sea el
// reporte, y dentro del iframe solo hay contenido suelto.
function documentStyles(): string {
    return Array.from(document.querySelectorAll('style:not([data-app-print]), link[rel="stylesheet"]'))
        .map((node) => {
            if (node instanceof HTMLStyleElement) return styleTag(node.innerHTML);
            if (node instanceof HTMLLinkElement) return `<link rel="stylesheet" href="${node.href}">`;
            return '';
        })
        .join('\n');
}

export interface PrintHtmlOptions {
    title: string;
    printCss?: string;
    bodyStyle?: string;
}

// Imprime `html` en un iframe desechable. El contenido se envuelve en .print-only
// porque app.css esconde en la impresión todo hijo directo de body que no sea ese
// contenedor; sin el envoltorio la hoja sale en blanco.
export function printHtml(html: string, options: PrintHtmlOptions): void {
    const iframe = document.createElement('iframe');
    iframe.style.position = 'fixed';
    iframe.style.right = '-9999px';
    iframe.style.top = '-9999px';
    iframe.style.width = '0';
    iframe.style.height = '0';
    iframe.style.border = 'none';
    document.body.appendChild(iframe);

    const doc = iframe.contentWindow?.document;
    if (!doc) {
        document.body.removeChild(iframe);
        toast.error('Error al preparar impresión');
        return;
    }

    doc.open();
    doc.write(`
        <!DOCTYPE html>
        <html>
        <head>
            <meta charset="utf-8">
            <title>${options.title}</title>
            ${documentStyles()}
            ${options.printCss ? styleTag(options.printCss) : ''}
        </head>
        <body style="background: white;${options.bodyStyle ? options.bodyStyle + ';' : ''}">
            <div class="print-only">${html}</div>
        </body>
        </html>
    `);
    doc.close();

    iframe.onload = () => {
        setTimeout(() => {
            try {
                iframe.contentWindow?.print();
            } catch (e) {
                toast.error('Error al imprimir');
            }
            setTimeout(() => {
                if (iframe.parentNode) document.body.removeChild(iframe);
            }, 2000);
        }, 500);
    };
}
