import { jsPDF } from 'jspdf';
import { saveReportPdf } from './report-pdf';

export interface PdfColumn {
    header: string;
    /** Peso relativo; se normaliza al ancho útil de la hoja. */
    width: number;
    align?: 'left' | 'right' | 'center';
}

export interface PdfTableOptions {
    gymName: string;
    title: string;
    generatedAt: string;
    /** Data URL del logo de configuración; vacío usa /logo.png del frontal. */
    logo?: string | null;
    columns: PdfColumn[];
    rows: string[][];
    totalsLabel?: string;
    totalsValue?: string;
}

type PdfLogo = { data: string; width: number; height: number };

const PAGE_W = 210;
const PAGE_H = 297;
const MARGIN = 10;
const BOTTOM_LIMIT = PAGE_H - 16;
const CONTENT_W = PAGE_W - MARGIN * 2;
const FONT_PT = 8.5;
const LINE_MM = (FONT_PT * 1.35) / 2.8346;
const CELL_PAD = 1.1;

/**
 * El port original (Tauri/React) fotografiaba el contenedor de impresión con
 * html2canvas. Con el dataset real ese contenedor mide ~65 000 px de alto, así
 * que el canvas supera el límite de Chromium (65 535 px) y la exportación cuelga
 * sin avisar. Aquí se compone la tabla como texto: sin límite de filas y con texto
 * seleccionable.
 */
export function buildTablePdf(o: PdfTableOptions, logo: PdfLogo | null): jsPDF {
    const pdf = new jsPDF({ orientation: 'portrait', unit: 'mm', format: 'a4' });
    const sum = o.columns.reduce((acc, c) => acc + c.width, 0) || 1;
    const widths = o.columns.map((c) => (c.width / sum) * CONTENT_W);
    let y = drawHeader(pdf, o, logo);

    const drawTableHead = () => {
        pdf.setFillColor(255, 255, 255);
        pdf.setDrawColor(0, 0, 0);
        pdf.setLineWidth(0.5);
        pdf.line(MARGIN, y, PAGE_W - MARGIN, y);
        pdf.setFont('helvetica', 'bold');
        pdf.setFontSize(FONT_PT);
        pdf.setTextColor(0, 0, 0);
        let x = MARGIN;
        o.columns.forEach((col, i) => {
            const lines = pdf.splitTextToSize(col.header.toUpperCase(), widths[i] - CELL_PAD);
            pdf.text(lines, x + CELL_PAD / 2, y + CELL_PAD + 1);
            x += widths[i];
        });
        y += LINE_MM + 3;
        pdf.setLineWidth(0.3);
        pdf.line(MARGIN, y - 2, PAGE_W - MARGIN, y - 2);
    };

    drawTableHead();

    o.rows.forEach((row, rowIndex) => {
        const cells = row.map((text, i) =>
            pdf.splitTextToSize(text ?? '', widths[i] - CELL_PAD),
        );
        const lines = Math.max(1, ...cells.map((c: string[]) => c.length));
        const rowH = lines * LINE_MM + CELL_PAD;

        if (y + rowH > BOTTOM_LIMIT) {
            pdf.addPage();
            y = MARGIN;
            drawTableHead();
        }

        if (rowIndex % 2 === 0) {
            pdf.setFillColor(241, 241, 241);
            pdf.rect(MARGIN, y - 0.5, CONTENT_W, rowH, 'F');
        }

        let x = MARGIN;
        cells.forEach((cellLines, i) => {
            pdf.setFont('helvetica', i === 0 ? 'bold' : 'normal');
            pdf.setTextColor(0, 0, 0);
            const align = o.columns[i].align || 'left';
            const tx =
                align === 'right'
                    ? x + widths[i] - CELL_PAD / 2
                    : align === 'center'
                      ? x + widths[i] / 2
                      : x + CELL_PAD / 2;
            pdf.text(cellLines, tx, y + CELL_PAD + 1, { align });
            x += widths[i];
        });

        pdf.setDrawColor(170, 170, 170);
        pdf.setLineWidth(0.1);
        pdf.line(MARGIN, y + rowH - 0.6, PAGE_W - MARGIN, y + rowH - 0.6);
        y += rowH;
    });

    if (o.totalsLabel && o.totalsValue) {
        if (y + 24 > BOTTOM_LIMIT) {
            pdf.addPage();
            y = MARGIN;
        }
        const boxW = 70;
        const boxX = PAGE_W - MARGIN - boxW;
        pdf.setDrawColor(0, 0, 0);
        pdf.setLineWidth(0.5);
        pdf.line(boxX, y + 4, PAGE_W - MARGIN, y + 4);
        pdf.setFont('helvetica', 'bold');
        pdf.setFontSize(7.5);
        pdf.text(o.totalsLabel.toUpperCase(), PAGE_W - MARGIN - 2, y + 10, { align: 'right' });
        pdf.setFontSize(16);
        pdf.text(o.totalsValue, PAGE_W - MARGIN - 2, y + 18, { align: 'right' });
        y += 24;
    }

    pdf.setFont('helvetica', 'normal');
    pdf.setFontSize(7);
    pdf.setTextColor(120, 120, 120);
    pdf.text('*** Fin del Reporte ***', PAGE_W / 2, Math.min(y + 8, BOTTOM_LIMIT), { align: 'center' });

    const pages = pdf.getNumberOfPages();
    for (let p = 1; p <= pages; p += 1) {
        pdf.setPage(p);
        pdf.setFontSize(7);
        pdf.setTextColor(120, 120, 120);
        pdf.text(`Página ${p} de ${pages}`, PAGE_W / 2, PAGE_H - 6, { align: 'center' });
    }
    return pdf;
}

function drawHeader(pdf: jsPDF, o: PdfTableOptions, logo: PdfLogo | null): number {
    let y = MARGIN;
    if (logo) {
        const h = 22;
        const w = Math.min(CONTENT_W / 3, (h * logo.width) / logo.height);
        pdf.addImage(logo.data, 'PNG', MARGIN, y, w, h);
    }
    const centerX = PAGE_W / 2;
    pdf.setTextColor(0, 0, 0);
    pdf.setFont('helvetica', 'bold');
    pdf.setFontSize(17);
    pdf.text(o.gymName.toUpperCase(), centerX, y + 7, { align: 'center' });
    pdf.setFontSize(12);
    pdf.text(o.title, centerX, y + 15, { align: 'center' });
    pdf.setFontSize(8);
    pdf.text(`Generado el: ${o.generatedAt}`, centerX, y + 21, { align: 'center' });
    y += 26;
    pdf.setDrawColor(0, 0, 0);
    pdf.setLineWidth(0.6);
    pdf.line(MARGIN, y, PAGE_W - MARGIN, y);
    return y + 3;
}

const money = (n: number) =>
    'C$ ' + n.toLocaleString('es-NI', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export { money };

/** El logo de configuración viaja como data URL; si no hay, se usa /logo.png del frontal. */
async function resolveLogo(source?: string | null): Promise<PdfLogo | null> {
    const img = new Image();
    try {
        await new Promise<void>((res, rej) => {
            img.onload = () => res();
            img.onerror = () => rej(new Error('logo ilegible'));
            img.src = source || '/logo.png';
        });
        const scale = Math.min(1, 320 / Math.max(1, img.naturalWidth));
        const canvas = document.createElement('canvas');
        canvas.width = Math.round(img.naturalWidth * scale);
        canvas.height = Math.max(1, Math.round(img.naturalHeight * scale));
        const ctx = canvas.getContext('2d');
        if (!ctx) return null;
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
        return { data: canvas.toDataURL('image/png'), width: canvas.width, height: canvas.height };
    } catch {
        return null;
    }
}

export async function exportTablePdf(o: PdfTableOptions, fileName: string): Promise<string> {
    const logo = await resolveLogo(o.logo);
    return saveReportPdf(buildTablePdf(o, logo), fileName);
}
