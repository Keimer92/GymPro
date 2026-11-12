package services

import (
	"gympro/internal/apperr"
	"gympro/internal/models"
	"gympro/internal/printer"
)

// PrinterService es el puerto de commands/printer.rs: enumeración de
// impresoras, lectura de imágenes y, sobre todo, el recibo ESC/POS enviado RAW
// al spooler de Windows (sin diálogos y sin pasar por el navegador).
type PrinterService struct{}

func NewPrinterService() *PrinterService { return &PrinterService{} }

func (s *PrinterService) GetPrinters() ([]models.PrinterInfo, error) {
	list, err := printer.ListPrinters()
	if err != nil {
		return nil, apperr.Internal("GetPrinters: %v", err)
	}
	return list, nil
}

// ReadFileAsBase64 devuelve una data URL, no base64 desnudo: así lo consume
// tanto el logo del recibo como las <img> del frontend.
func (s *PrinterService) ReadFileAsBase64(filePath string) (string, error) {
	dataURL, err := printer.ReadFileAsBase64(filePath)
	if err != nil {
		return "", apperr.Internal("%v", err)
	}
	return dataURL, nil
}

func (s *PrinterService) PrintPDF(path string, printerName *string) error {
	if err := printer.PrintPDF(path, printerName); err != nil {
		return apperr.Internal("PrintPDF: %v", err)
	}
	return nil
}

// PrintReceiptHTML recibe el HTML que generan PaymentsPage/SalesPage; los datos
// reales viajan en el comentario <!--receipt_data:{...}--> y de ahí salen los
// bytes ESC/POS.
func (s *PrinterService) PrintReceiptHTML(htmlContent string, printerName string) error {
	if printerName == "" {
		return apperr.Validation("No hay impresora seleccionada")
	}

	data := printer.BuildReceiptBytes(htmlContent)
	if err := printer.SendRaw(printerName, data); err != nil {
		return apperr.Internal("PrintReceiptHTML: %v", err)
	}
	return nil
}
