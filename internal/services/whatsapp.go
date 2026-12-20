package services

import (
	"gympro/internal/models"
	"gympro/internal/whatsapp"
)

// WhatsappService controla el sidecar Node/Baileys; la lógica vive en
// internal/whatsapp para poder probarla sin la aplicación Wails.
type WhatsappService struct {
	sup *whatsapp.Supervisor
}

func NewWhatsappService(emit whatsapp.Emit) *WhatsappService {
	return &WhatsappService{sup: whatsapp.New(emit)}
}

func (s *WhatsappService) StartWhatsApp(force *bool) error {
	s.sup.Start(force)
	return nil
}

func (s *WhatsappService) ServiceShutdown() error {
	return s.sup.Shutdown()
}

func (s *WhatsappService) LogoutWhatsApp() error {
	if err := s.sup.Logout(); err != nil {
		return err
	}
	// Al cerrar sesión se arranca el motor de inmediato para que emita un QR
	// nuevo sin que el usuario tenga que pulsar "Generar Código QR".
	s.sup.Start(nil)
	return nil
}

func (s *WhatsappService) SendWhatsAppDirect(number string, message string) (string, error) {
	return s.sup.SendDirect(number, message)
}

// CheckWhatsAppNumber consulta al motor si un número tiene cuenta de WhatsApp.
func (s *WhatsappService) CheckWhatsAppNumber(number string) (bool, error) {
	return s.sup.CheckNumber(number)
}

func (s *WhatsappService) SendWhatsAppImage(number string, imagePath string, caption string) error {
	return s.sup.SendImage(number, imagePath, caption)
}

func (s *WhatsappService) GetWhatsAppStatus() (*models.WhatsappStatus, error) {
	return s.sup.Status(), nil
}

func (s *WhatsappService) IsWhatsAppLinked() (bool, error) {
	return s.sup.IsLinked(), nil
}

func (s *WhatsappService) ClearWhatsappSession() error {
	return s.sup.Logout()
}
