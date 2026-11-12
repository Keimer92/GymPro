//go:build !windows

package printer

import "gympro/internal/models"

// ListPrinters devuelve vacío fuera de Windows, igual que el command de Rust.
func ListPrinters() ([]models.PrinterInfo, error) {
	return []models.PrinterInfo{}, nil
}
