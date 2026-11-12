package services

import (
	"gympro/internal/apperr"
	"gympro/internal/models"
)

// BackupService cubre respaldos locales, import/export y el flujo OAuth de
// Google Drive. La Fase 8 implementa los cuerpo reales.
type BackupService struct{}

func NewBackupService() *BackupService { return &BackupService{} }

func backupPending() error {
	return apperr.InternalText("Los respaldos se implementan en Fase 8")
}

func (s *BackupService) CreateBackup(targetPath *string, actor *models.CommandActor) (string, error) {
	return "", backupPending()
}

func (s *BackupService) GetBackups() ([]models.BackupFile, error) {
	return nil, backupPending()
}

func (s *BackupService) RestoreBackup(sourcePath string, actor *models.CommandActor) error {
	return backupPending()
}

func (s *BackupService) DeleteBackup(path string, actor *models.CommandActor) error {
	return backupPending()
}

func (s *BackupService) ExportDBToFolder(folderPath string, actor *models.CommandActor) (string, error) {
	return "", backupPending()
}

func (s *BackupService) ImportDBFromFile(sourcePath string, actor *models.CommandActor) (string, error) {
	return "", backupPending()
}

func (s *BackupService) ImportDBTables(sourcePath string, tables []string, actor *models.CommandActor) (string, error) {
	return "", backupPending()
}

func (s *BackupService) OpenBackupsFolder() (string, error) {
	return "", backupPending()
}

func (s *BackupService) ReadFileBase64(path string) (string, error) {
	return "", backupPending()
}

func (s *BackupService) WriteFileBase64(path string, contentBase64 string) error {
	return backupPending()
}

func (s *BackupService) OpenURLBrowser(url string) error {
	return backupPending()
}

func (s *BackupService) StartOAuthServer(port uint16) (string, error) {
	return "", backupPending()
}
