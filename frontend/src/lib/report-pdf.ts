import type { jsPDF } from 'jspdf';
import { CoreService } from '../../bindings/gympro';
import { errMessage } from './errors';

// El port de Tauri guardaba el PDF con el plugin de filesystem en
// Documents/Reportes GymPro y revelaba el archivo en el Explorador. En Wails no
// existe ese plugin, así que el PDF viaja en base64 al servicio Go, que escribe
// en esa carpeta y abre la selección.
export async function saveReportPdf(pdf: jsPDF, fileName: string): Promise<string> {
    // jsPDF 4 no implementa output('base64'): devuelve undefined y el servicio Go
    // rechazaría un payload vacío. 'dataurlstring' sí trae el base64 con prefijo.
    const dataUri = pdf.output('dataurlstring');
    if (!dataUri) throw new Error('jsPDF no generó contenido');

    const path = await CoreService.SaveReportPDF(fileName, dataUri);
    try {
        await CoreService.RevealInExplorer(path);
    } catch (error) {
        console.warn('No se pudo abrir el Explorador:', errMessage(error));
    }
    return path;
}
