package models

type BackupFile struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      uint64 `json:"size"`
	CreatedAt string `json:"created_at"`
}
