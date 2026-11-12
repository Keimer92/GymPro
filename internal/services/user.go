package services

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gympro/internal/appcfg"
	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

const fixedAdminID = "00000000-0000-0000-0000-000000000001"

type UserService struct{ db *sql.DB }

func NewUserService(database *sql.DB) *UserService { return &UserService{db: database} }

func scanUser(scan func(dest ...any) error) (models.User, error) {
	var (
		u    models.User
		ph   sql.NullString
		phot sql.NullString
	)
	err := scan(&u.ID, &u.Username, &ph, &u.FullName, &u.Role,
		&u.CreatedAt, &u.IsActive, &phot, &u.SyncStatus)
	u.PasswordHash, u.PhotoURL = str(ph), str(phot)
	return u, err
}

const userCols = "id, username, password_hash, full_name, role, CAST(created_at AS TEXT) as created_at, is_active, photo_url, sync_status"

func (s *UserService) getUserByUsername(username string) (*models.User, error) {
	row := s.db.QueryRow("SELECT "+userCols+" FROM users WHERE username = ?", username)
	if row == nil {
		return nil, nil
	}
	u, err := scanUser(row.Scan)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperr.Database(err)
	}
	return &u, nil
}

// normalizeStoredHash compatibiliza hashes del crate argon2 de Rust
// ("$argon2i$v=19" = argon2id canónico) con el parser de alexedwards/argon2id.
func normalizeStoredHash(hash string) string {
	return strings.Replace(hash, "$argon2i$", "$argon2id$", 1)
}

func verifyPassword(hash, password string) bool {
	ok, err := argon2id.ComparePasswordAndHash(password, normalizeStoredHash(hash))
	return err == nil && ok
}

func hashPassword(password string) (string, error) {
	h, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", apperr.Internal("Password hashing failed: %s", err)
	}
	return h, nil
}

func (s *UserService) Login(payload models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.getUserByUsername(payload.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperr.Validation("Usuario o contraseña incorrectos")
	}
	if !user.IsActive {
		return nil, apperr.Validation("Usuario inactivo")
	}

	passwordNeedsSetup := false
	if user.PasswordHash == nil || *user.PasswordHash == "" {
		passwordNeedsSetup = true
	} else {
		hash := *user.PasswordHash
		if payload.Password == "" {
			return nil, apperr.Validation("Se requiere contraseña para este usuario.")
		}
		if !verifyPassword(hash, payload.Password) {
			return nil, apperr.Validation("Usuario o contraseña incorrectos")
		}
	}

	_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
		UserID:     user.ID,
		Username:   user.Username,
		Action:     "LOGIN",
		Details:    strPtr("Inicio de sesión exitoso"),
		EntityType: strPtr("USER"),
		EntityID:   strPtr(user.ID),
	})

	var permissionsJSON string
	err = s.db.QueryRow("SELECT permissions FROM roles WHERE name = ?", user.Role).Scan(&permissionsJSON)
	if err == sql.ErrNoRows {
		permissionsJSON = "[]"
	} else if err != nil {
		return nil, apperr.Database(err)
	}
	permissions := parsePermissions(permissionsJSON)

	return &models.LoginResponse{
		User:               *user,
		Permissions:        permissions,
		Token:              uuid.NewString(),
		PasswordNeedsSetup: passwordNeedsSetup,
	}, nil
}

func (s *UserService) GetUsers() ([]models.User, error) {
	rows, err := s.db.Query("SELECT " + userCols + ` FROM users
        WHERE deleted_at IS NULL AND (sync_status != 'deleted' OR sync_status IS NULL)
        ORDER BY created_at DESC`)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows.Scan)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, u)
	}
	return out, apperr.Database(rows.Err())
}

type UserSwitchInfo struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	FullName    string `json:"full_name"`
	Role        string `json:"role"`
	HasPassword bool   `json:"has_password"`
}

func (s *UserService) GetUsersForSwitch() ([]UserSwitchInfo, error) {
	rows, err := s.db.Query(`SELECT id, username, full_name, role, password_hash FROM users
        WHERE deleted_at IS NULL AND (sync_status != 'deleted' OR sync_status IS NULL)
        ORDER BY username ASC`)
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()
	out := []UserSwitchInfo{}
	for rows.Next() {
		var (
			info UserSwitchInfo
			ph   sql.NullString
		)
		if err := rows.Scan(&info.ID, &info.Username, &info.FullName, &info.Role, &ph); err != nil {
			return nil, apperr.Database(err)
		}
		info.HasPassword = ph.Valid && ph.String != ""
		out = append(out, info)
	}
	return out, apperr.Database(rows.Err())
}

func (s *UserService) UserHasPassword(username string) (bool, error) {
	var count int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM users WHERE username = ? AND password_hash IS NOT NULL AND password_hash != ''",
		username).Scan(&count)
	if err != nil {
		return false, apperr.Database(err)
	}
	return count > 0, nil
}

func (s *UserService) ResetPassword(username string, newPassword string) error {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count); err != nil {
		return apperr.Database(err)
	}
	if count == 0 {
		return apperr.Validation("El usuario no existe.")
	}
	if newPassword == "" {
		return apperr.Validation("La contraseña no puede estar vacía.")
	}
	hash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE username = ?",
		hash, username)
	return apperr.Database(err)
}

func (s *UserService) CreateUser(payload models.CreateUserDto) (*models.User, error) {
	id := uuid.NewString()
	hash, err := hashPassword(payload.Password)
	if err != nil {
		return nil, err
	}

	var exists int
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)", payload.Username).Scan(&exists); err != nil {
		return nil, apperr.Database(err)
	}
	if exists == 1 {
		return nil, apperr.Validation("El nombre de usuario ya existe")
	}

	row := s.db.QueryRow(`
        INSERT INTO users (id, username, password_hash, full_name, role, photo_url)
        VALUES (?, ?, ?, ?, ?, ?)
        RETURNING `+userCols,
		id, payload.Username, hash, payload.FullName, payload.Role, nullStr(payload.PhotoURL))
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if payload.Actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     payload.Actor.ID,
			Username:   payload.Actor.Username,
			Action:     "CREATE_USER",
			Details:    strPtr(fmt.Sprintf("Usuario '%s' creado", u.Username)),
			EntityType: strPtr("USER"),
			EntityID:   strPtr(u.ID),
		})
	}
	return &u, nil
}

func (s *UserService) UpdateUser(payload models.UpdateUserDto) (*models.User, error) {
	var setParts []string
	var args []any

	if payload.FullName != nil {
		setParts = append(setParts, "full_name = ?")
		args = append(args, *payload.FullName)
	}
	if payload.Role != nil {
		setParts = append(setParts, "role = ?")
		args = append(args, *payload.Role)
	}
	if payload.IsActive != nil {
		setParts = append(setParts, "is_active = ?")
		args = append(args, *payload.IsActive)
	}
	if payload.Username != nil {
		setParts = append(setParts, "username = ?")
		args = append(args, *payload.Username)
	}
	if payload.PhotoURL != nil {
		setParts = append(setParts, "photo_url = ?")
		args = append(args, *payload.PhotoURL)
	}

	var passwordHash *string
	if payload.Password != nil && *payload.Password != "" {
		h, err := hashPassword(*payload.Password)
		if err != nil {
			return nil, err
		}
		passwordHash = &h
	}

	// SAFEGUARD: el admin del sistema nunca se desactiva
	if payload.ID == fixedAdminID && payload.IsActive != nil && !*payload.IsActive {
		return nil, apperr.Validation("El administrador predeterminado del sistema no puede ser desactivado.")
	}

	if len(setParts) == 0 {
		return nil, apperr.Validation("No hay campos para actualizar")
	}

	// username único entre otros usuarios
	if payload.Username != nil {
		existing, err := s.getUserByUsername(*payload.Username)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != payload.ID {
			return nil, apperr.Validation("El nombre de usuario '%s' ya está en uso por otro usuario", *payload.Username)
		}
	}

	if passwordHash != nil {
		setParts = append(setParts, "password_hash = ?")
		args = append(args, *passwordHash)
	}
	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP", "sync_status = 'pending'")

	query := fmt.Sprintf("UPDATE users SET %s WHERE id = ? RETURNING %s",
		strings.Join(setParts, ", "), userCols)
	args = append(args, payload.ID)

	row := s.db.QueryRow(query, args...)
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, apperr.Database(err)
	}

	if payload.Actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     payload.Actor.ID,
			Username:   payload.Actor.Username,
			Action:     "UPDATE_USER",
			Details:    strPtr(fmt.Sprintf("Usuario '%s' actualizado", u.Username)),
			EntityType: strPtr("USER"),
			EntityID:   strPtr(u.ID),
		})
	}
	return &u, nil
}

func (s *UserService) DeleteUser(id string, actor *models.CommandActor) error {
	var username, role string
	err := s.db.QueryRow("SELECT username, role FROM users WHERE id = ?", id).Scan(&username, &role)
	if err == sql.ErrNoRows {
		return apperr.Validation("Usuario no encontrado")
	}
	if err != nil {
		return apperr.Database(err)
	}

	var adminCount int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&adminCount); err != nil {
		return apperr.Database(err)
	}
	if role == "admin" && adminCount <= 1 {
		return apperr.Validation("No se puede eliminar el último administrador. Debe haber al menos un admin activo.")
	}
	if actor != nil && actor.ID == id {
		return apperr.Validation("No puedes eliminar tu propio usuario. Otro administrador debe hacerlo.")
	}
	if id == fixedAdminID {
		return apperr.Validation("El administrador predeterminado del sistema no puede ser eliminado.")
	}

	if _, err := s.db.Exec(
		"UPDATE users SET is_active = 0, deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?", id,
	); err != nil {
		return apperr.Database(err)
	}

	if actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     actor.ID,
			Username:   actor.Username,
			Action:     "DELETE_USER",
			Details:    strPtr(fmt.Sprintf("Usuario '%s' (ID: %s) eliminado", username, id)),
			EntityType: strPtr("USER"),
			EntityID:   strPtr(id),
		})
	}
	return nil
}

func (s *UserService) UploadUserPhoto(id string, base64Image string) (string, error) {
	photosDir := filepath.Join(appcfg.AppDataDir(), "user_photos")
	if err := os.MkdirAll(photosDir, 0o755); err != nil {
		return "", apperr.Internal("%s", err)
	}
	data, err := decodeBase64Flexible(base64Image)
	if err != nil {
		return "", apperr.Validation("Invalid base64: %s", err)
	}
	path := filepath.Join(photosDir, uuid.NewString()+".jpg")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", apperr.Internal("%s", err)
	}
	return path, nil
}

func strPtr(s string) *string { return &s }
