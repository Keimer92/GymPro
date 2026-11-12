package models

type PrinterInfo struct {
	Name         string   `json:"name"`
	IsDefault    bool     `json:"is_default"`
	PaperWidthMM *float64 `json:"paper_width_mm"`
}

type WhatsappStatus struct {
	Status     string  `json:"status"`
	QR         *string `json:"qr"`
	Message    *string `json:"message"`
	ClientInfo *string `json:"client_info"`
}
