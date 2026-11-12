package services

import (
	"database/sql"
	"encoding/json"
	"strings"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type RoleService struct{ db *sql.DB }

func NewRoleService(database *sql.DB) *RoleService { return &RoleService{db: database} }

const roleColumns = "id, name, description, permissions, CAST(created_at AS TEXT) as created_at, is_system_role, sync_status"

func scanRole(row interface{ Scan(...any) error }) (models.Role, error) {
	var (
		r   models.Role
		des sql.NullString
	)
	err := row.Scan(&r.ID, &r.Name, &des, &r.Permissions, &r.CreatedAt, &r.IsSystemRole, &r.SyncStatus)
	r.Description = str(des)
	return r, err
}

func (s *RoleService) GetRoles() ([]models.Role, error) {
	rows, err := s.db.Query("SELECT " + roleColumns + " FROM roles ORDER BY created_at DESC")
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()

	out := []models.Role{}
	for rows.Next() {
		r, err := scanRole(rows)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, r)
	}
	return out, apperr.Database(rows.Err())
}

func (s *RoleService) CreateRole(payload models.CreateRoleDto) (models.Role, error) {
	permissionsJSON, err := json.Marshal(payload.Permissions)
	if err != nil {
		return models.Role{}, apperr.InternalText("Failed to serialize permissions: " + err.Error())
	}

	var exists bool
	if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM roles WHERE name = ?)", payload.Name).Scan(&exists); err != nil {
		exists = false
	}
	if exists {
		return models.Role{}, apperr.Validation("El nombre del rol ya existe")
	}

	var (
		r   models.Role
		des sql.NullString
	)
	err = s.db.QueryRow(`
        INSERT INTO roles (id, name, description, permissions, is_system_role)
        VALUES (?, ?, ?, ?, 0)
        RETURNING `+roleColumns,
		uuid.NewString(), payload.Name, nullStr(payload.Description), string(permissionsJSON),
	).Scan(&r.ID, &r.Name, &des, &r.Permissions, &r.CreatedAt, &r.IsSystemRole, &r.SyncStatus)
	if err != nil {
		return models.Role{}, apperr.Database(err)
	}
	r.Description = str(des)

	if payload.Actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     payload.Actor.ID,
			Username:   payload.Actor.Username,
			Action:     "CREATE_ROLE",
			Details:    ptr("Rol '" + r.Name + "' creado"),
			EntityType: ptr("ROLE"),
			EntityID:   ptr(r.ID),
		})
	}

	return r, nil
}

func (s *RoleService) UpdateRole(payload models.UpdateRoleDto) (models.Role, error) {
	current, err := scanRole(s.db.QueryRow("SELECT "+roleColumns+" FROM roles WHERE id = ?", payload.ID))
	if err == sql.ErrNoRows {
		return models.Role{}, apperr.Validation("Rol no encontrado")
	}
	if err != nil {
		return models.Role{}, apperr.Database(err)
	}

	if payload.Description == nil && payload.Permissions == nil {
		return current, nil
	}

	var set []string
	var args []any

	if payload.Description != nil {
		set = append(set, "description = ?")
		args = append(args, *payload.Description)
	}
	if payload.Permissions != nil {
		permissionsJSON, err := json.Marshal(*payload.Permissions)
		if err != nil {
			return models.Role{}, apperr.InternalText("Failed to serialize permissions: " + err.Error())
		}
		set = append(set, "permissions = ?")
		args = append(args, string(permissionsJSON))
	}

	set = append(set, "updated_at = CURRENT_TIMESTAMP")

	args = append(args, payload.ID)

	var (
		r   models.Role
		des sql.NullString
	)
	err = s.db.QueryRow(
		"UPDATE roles SET "+strings.Join(set, ", ")+" WHERE id = ? RETURNING "+roleColumns,
		args...,
	).Scan(&r.ID, &r.Name, &des, &r.Permissions, &r.CreatedAt, &r.IsSystemRole, &r.SyncStatus)
	if err != nil {
		return models.Role{}, apperr.Database(err)
	}
	r.Description = str(des)

	if payload.Actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     payload.Actor.ID,
			Username:   payload.Actor.Username,
			Action:     "UPDATE_ROLE",
			Details:    ptr("Rol '" + r.Name + "' actualizado"),
			EntityType: ptr("ROLE"),
			EntityID:   ptr(r.ID),
		})
	}

	return r, nil
}

func (s *RoleService) DeleteRole(id string, actor *models.CommandActor) error {
	var isSystem bool
	if err := s.db.QueryRow("SELECT is_system_role FROM roles WHERE id = ?", id).Scan(&isSystem); err == nil {
		if isSystem {
			return apperr.Validation("No se pueden eliminar roles del sistema")
		}
	}

	var roleName string
	if err := s.db.QueryRow("SELECT name FROM roles WHERE id = ?", id).Scan(&roleName); err != nil {
		return apperr.Database(err)
	}

	var userCount int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM users WHERE role = ?", roleName).Scan(&userCount); err != nil {
		userCount = 0
	}
	if userCount > 0 {
		return apperr.Validation("No se puede eliminar el rol porque hay usuarios asignados a él")
	}

	// El borrado duro necesita su tombstone en la MISMA transacción: si cayera
	// el DELETE sin él, la fila seguiría viva en la nube y volvería en el
	// próximo pull.
	tx, err := s.db.Begin()
	if err != nil {
		return apperr.Database(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		"INSERT INTO sync_pending_deletions (tabla, registro_id) VALUES ('roles', ?)", id,
	); err != nil {
		return apperr.Database(err)
	}
	if _, err := tx.Exec("DELETE FROM roles WHERE id = ?", id); err != nil {
		return apperr.Database(err)
	}
	if err := tx.Commit(); err != nil {
		return apperr.Database(err)
	}

	if actor != nil {
		_ = CreateAuditLog(s.db, models.CreateAuditLogDto{
			UserID:     actor.ID,
			Username:   actor.Username,
			Action:     "DELETE_ROLE",
			Details:    ptr("Rol '" + roleName + "' (ID: " + id + ") eliminado"),
			EntityType: ptr("ROLE"),
			EntityID:   ptr(id),
		})
	}

	return nil
}
