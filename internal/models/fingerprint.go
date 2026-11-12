package models

type UserFingerprint struct {
	ID           string   `json:"id"`
	UserID       string   `json:"user_id"`
	TemplateData []byte   `json:"template_data"`
	CreatedAt    DateTime `json:"created_at"`
	SyncStatus   string   `json:"sync_status"`
}

type CreateFingerprintDto struct {
	UserID       string `json:"user_id"`
	TemplateData string `json:"template_data"`
}

// CaptureResult es la respuesta de start_fingerprint_capture: plantilla ISO
// 19794-4 en base64 y una previsualización BMP también en base64.
type CaptureResult struct {
	FID   string `json:"fid"`
	Image string `json:"image"`
}
