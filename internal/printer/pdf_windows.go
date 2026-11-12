//go:build windows

package printer

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// imagePrintScript porta el script PowerShell de print_pdf con impresora:
// System.Drawing con márgenes cero y búsqueda del papel térmico de 80mm.
//
// __PATH__ y __PRINTER__ se sustituyen por literales PowerShell entre comillas
// simples (las comillas internas van duplicadas), así que ningún carácter del
// camino puede escapar de la cadena y ejecutar código.
const imagePrintScript = `try {
    Add-Type -AssemblyName System.Drawing;
    $img = [System.Drawing.Image]::FromFile('__PATH__');
    $pd = New-Object System.Drawing.Printing.PrintDocument;
    $pd.PrinterSettings.PrinterName = '__PRINTER__';
    $pd.PrinterSettings.Copies = 1;
    $pd.DefaultPageSettings.Margins = New-Object System.Drawing.Printing.Margins(0,0,0,0);
    $pd.DefaultPageSettings.Landscape = $false;
    $foundPaper = $false;
    foreach ($ps in $pd.PrinterSettings.PaperSizes) {
        if ($ps.PaperName -match '80|Roll|Thermal|Receipt') {
            $pd.DefaultPageSettings.PaperSize = $ps;
            $foundPaper = $true;
            break;
        }
    }
    if (-not $foundPaper) {
        $paperSize = New-Object System.Drawing.Printing.PaperSize('Thermal80', 315, 1200);
        $pd.DefaultPageSettings.PaperSize = $paperSize;
    }
    $pd.add_PrintPage({
        param($sender, $e);
        $e.Graphics.DrawImage($img, $e.MarginBounds);
        $e.HasMorePages = $false;
    });
    $pd.Print();
    $img.Dispose();
    $pd.Dispose();
} catch {
    Write-Error $_.Exception.Message;
    exit 1;
}`

// shellPrintScript es la ruta sin impresora específica: deja que el asociado de
// Windows (Adobe, Edge, etc.) imprima el documento.
const shellPrintScript = `try {
    Start-Process -FilePath '__PATH__' -Verb Print -WindowStyle Hidden -ErrorAction Stop;
} catch {
    Write-Error $_.Exception.Message;
    exit 1;
}`

// PrintPDF porta print_pdf: imagen → System.Drawing sobre la impresora dada;
// cualquier otro documento → Verbo Imprimir del shell.
func PrintPDF(path string, printerName *string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("no se puede leer el archivo %q", path)
	}

	script := shellPrintScript
	if printerName != nil && *printerName != "" {
		script = strings.ReplaceAll(imagePrintScript, "__PRINTER__", psQuote(*printerName))
	}
	script = strings.ReplaceAll(script, "__PATH__", psQuote(path))

	cmd := exec.Command("powershell",
		"-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	output, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			if exitErr, ok := err.(*exec.ExitError); ok {
				detail = strings.TrimSpace(string(exitErr.Stderr))
			}
		}
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("error de impresión: %s", detail)
	}
	return nil
}

// psQuote envuelve s como literal de PowerShell entre comillas simples.
func psQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
