package services

import "gympro/internal/license"

// LicenseService expone get_hwid y verify_license como comandos puros, sin
// error: Rust devolvía String y bool directamente.
type LicenseService struct{}

func NewLicenseService() *LicenseService { return &LicenseService{} }

func (s *LicenseService) GetHWID() string {
	return license.HWID()
}

func (s *LicenseService) VerifyLicense(hwid string, licenseKey string) bool {
	return license.VerifyLicense(hwid, licenseKey)
}
