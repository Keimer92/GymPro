package main

import (
	"context"
	"database/sql"

	"github.com/wailsapp/wails/v3/pkg/application"

	"gympro/internal/biometric"
	"gympro/internal/services"
	"gympro/internal/whatsapp"
)

// invalidator conecta los avisos del CRUD de miembros (una plantilla nueva o
// borrada) con el Manager, que revalida la caché completa al identificar.
type invalidator struct{ m *biometric.Manager }

func (i invalidator) UpdateCache(string, *string) { i.m.InvalidateCache() }

// emitEvent publica un evento backend → frontend. La aplicación se resuelve en
// tiempo de emisión porque los servicios se construyen antes que el dispatcher.
func emitEvent(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

// Capa fina que expone los servicios bajo bindings/gympro/* (paquete main)
// en lugar de bindings/gympro/internal/services/*, imitando el namespace plano
// de los comandos Tauri.

type MemberService struct{ *services.MemberService }

type PaymentService struct{ *services.PaymentService }

type AttendanceService struct{ *services.AttendanceService }

type CategoryService struct{ *services.CategoryService }

type SettingsService struct{ *services.SettingsService }

type UserService struct{ *services.UserService }

type RoleService struct{ *services.RoleService }

type AuditService struct{ *services.AuditService }

type ProductService struct{ *services.ProductService }

type SaleService struct{ *services.SaleService }

type DashboardService struct{ *services.DashboardService }

type BiometricService struct{ *services.BiometricService }

type WhatsappService struct{ *services.WhatsappService }

type CloudService struct{ *services.CloudService }

type LicenseService struct{ *services.LicenseService }

type PrinterService struct{ *services.PrinterService }

type BackupService struct{ *services.BackupService }

type UpdateService struct{ *services.UpdateService }

type AutoStartService struct{ *services.AutoStartService }

type ConnectivityService struct{ *services.ConnectivityService }

func apiServices(database *sql.DB, emit whatsapp.Emit, version string, quit func()) []application.Service {
	// El Manager biométrico es único: lo usan a la vez los comandos de biometría,
	// el matcher de asistencia y los avisos de cambios de plantilla del CRUD de
	// miembros.
	bio := biometric.Shared(database)
	bio.SetEmitter(emit)
	services.SetBiometricMatcher(bio)
	services.SetFingerprintCache(invalidator{bio})
	cloud := services.NewCloudService(database, emit)
	cloud.StartRealtimeWatcher(context.Background())

	return []application.Service{
		application.NewService(&MemberService{services.NewMemberService(database)}),
		application.NewService(&PaymentService{services.NewPaymentService(database)}),
		application.NewService(&AttendanceService{services.NewAttendanceService(database)}),
		application.NewService(&CategoryService{services.NewCategoryService(database)}),
		application.NewService(&SettingsService{services.NewSettingsService(database)}),
		application.NewService(&UserService{services.NewUserService(database)}),
		application.NewService(&RoleService{services.NewRoleService(database)}),
		application.NewService(&AuditService{services.NewAuditService(database)}),
		application.NewService(&ProductService{services.NewProductService(database)}),
		application.NewService(&SaleService{services.NewSaleService(database)}),
		application.NewService(&DashboardService{services.NewDashboardService(database)}),
		application.NewService(&BiometricService{services.NewBiometricService(database)}),
		application.NewService(&WhatsappService{services.NewWhatsappService(emit)}),
		application.NewService(&CloudService{cloud}),
		application.NewService(&LicenseService{services.NewLicenseService()}),
		application.NewService(&PrinterService{services.NewPrinterService()}),
                application.NewService(&BackupService{services.NewBackupService()}),
                application.NewService(&UpdateService{services.NewUpdateService(version, emitEvent, quit)}),
                application.NewService(&AutoStartService{services.NewAutoStartService()}),
                application.NewService(&ConnectivityService{services.NewConnectivityService()}),
        }
}
