package services

import "gympro/internal/license"

// LicenseService expone get_hwid, verify_license y sync_activation como
// comandos puros. sync_activation registra/consulta el equipo en el Worker de
// activaciones y devuelve el token cuando Compass Go ya lo aprobó.
type LicenseService struct{}

func NewLicenseService() *LicenseService { return &LicenseService{} }

func (s *LicenseService) GetHWID() string {
	return license.HWID()
}

func (s *LicenseService) VerifyLicense(hwid string, licenseKey string) bool {
	return license.VerifyLicense(hwid, licenseKey)
}

func (s *LicenseService) SyncActivation() (license.ActivationResult, error) {
	return license.SyncActivation()
}
