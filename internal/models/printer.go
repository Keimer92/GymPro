package models

import "gympro/internal/whatsapp"

type PrinterInfo struct {
	Name         string   `json:"name"`
	IsDefault    bool     `json:"is_default"`
	PaperWidthMM *float64 `json:"paper_width_mm"`
}

// WhatsappStatus es el estado del motor. Se mantiene como alias para que el
// modelo expuesto al frontend sea exactamente el del supervisor compartido.
type WhatsappStatus = whatsapp.Status
