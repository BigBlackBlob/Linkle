package account

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/security"
	"github.com/google/uuid"
)

var (
	ErrUserNotFound              = errors.New("user or guest ID not found")
	ErrCannotRevokeSelf          = errors.New("cannot revoke your own administrator role")
	ErrCannotRevokePlatformAdmin = errors.New("cannot revoke bootstrap platform administrator")
	ErrLastAdmin                 = errors.New("at least one enabled administrator must remain")
)

// AdminUserSummary describes an account that currently holds administrator access.
type AdminUserSummary struct {
	PublicID    string `json:"publicId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
	Protected   bool   `json:"protected"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// ListAdmins returns all enabled accounts with ADMIN or PLATFORM_ADMIN role.
func (s *Service) ListAdmins(ctx context.Context) ([]AdminUserSummary, error) {
	rows, err := s.store.Reader().QueryContext(ctx, `
		select a.public_id, a.username, p.display_name, a.role, a.updated_at
		from user_account a
		join user_profile p on p.public_id = a.public_id
		where a.enabled = 1 and a.role in ('PLATFORM_ADMIN', 'ADMIN')
		order by case when a.role = 'PLATFORM_ADMIN' then 0 else 1 end, a.updated_at desc, a.public_id asc
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []AdminUserSummary{}
	for rows.Next() {
		var item AdminUserSummary
		if err := rows.Scan(&item.PublicID, &item.Username, &item.DisplayName, &item.Role, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.Protected = item.Role == "PLATFORM_ADMIN"
		out = append(out, item)
	}
	return out, rows.Err()
}

// GrantAdmin promotes an existing guest or member publicId to ADMIN so their
// active browser session gains administrator privileges without re-logging in.
func (s *Service) GrantAdmin(ctx context.Context, targetPublicID string) (AdminUserSummary, error) {
	publicID := strings.TrimSpace(targetPublicID)
	if publicID == "" {
		return AdminUserSummary{}, ErrUserNotFound
	}
	now := s.now().UnixMilli()

	passwordBytes := make([]byte, 32)
	if _, err := rand.Read(passwordBytes); err != nil {
		return AdminUserSummary{}, err
	}
	passwordHash, err := security.HashPassword(base64.RawURLEncoding.EncodeToString(passwordBytes))
	if err != nil {
		return AdminUserSummary{}, err
	}

	var result AdminUserSummary
	err = s.store.Write(ctx, func(ctx context.Context, tx *sql.Tx) error {
		var displayName string
		if err := tx.QueryRowContext(ctx, "select display_name from user_profile where public_id=?", publicID).Scan(&displayName); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return err
		}

		var username, role string
		err := tx.QueryRowContext(ctx, "select username, role from user_account where public_id=?", publicID).Scan(&username, &role)
		if err == nil {
			nextRole := role
			if nextRole != "PLATFORM_ADMIN" {
				nextRole = "ADMIN"
			}
			if _, err := tx.ExecContext(ctx, "update user_account set role=?, enabled=1, updated_at=? where public_id=?", nextRole, now, publicID); err != nil {
				return err
			}
			role = nextRole
		} else if errors.Is(err, sql.ErrNoRows) {
			username = "guest_" + strings.TrimPrefix(publicID, "u_")
			var collision int
			if err := tx.QueryRowContext(ctx, "select count(1) from user_account where username=?", username).Scan(&collision); err != nil {
				return err
			}
			if collision > 0 {
				username = username + "_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:6]
			}
			role = "ADMIN"
			if _, err := tx.ExecContext(
				ctx,
				"insert into user_account(username,public_id,password_hash,role,enabled,created_at,updated_at,last_login_at) values(?,?,?,'ADMIN',1,?,?,?)",
				username, publicID, passwordHash, now, now, now,
			); err != nil {
				return err
			}
		} else {
			return err
		}

		if _, err := tx.ExecContext(ctx, "update user_profile set is_guest=0, last_seen_at=? where public_id=?", now, publicID); err != nil {
			return err
		}
		// Refresh active sessions for this user so long-lived guest sessions do not
		// immediately expire under the shorter AdminSessionLifetime window.
		if _, err := tx.ExecContext(ctx, "update user_session set created_at=?, last_seen_at=? where public_id=?", now, now, publicID); err != nil {
			return err
		}

		result = AdminUserSummary{
			PublicID:    publicID,
			Username:    username,
			DisplayName: displayName,
			Role:        role,
			Protected:   role == "PLATFORM_ADMIN",
			UpdatedAt:   now,
		}
		return nil
	})
	return result, err
}

// RevokeAdmin downgrades a delegated ADMIN account back to MEMBER while
// protecting the caller's own session and bootstrap PLATFORM_ADMIN accounts.
func (s *Service) RevokeAdmin(ctx context.Context, actorPublicID, targetPublicID string) error {
	publicID := strings.TrimSpace(targetPublicID)
	if publicID == "" {
		return ErrUserNotFound
	}
	if publicID == strings.TrimSpace(actorPublicID) {
		return ErrCannotRevokeSelf
	}
	now := s.now().UnixMilli()
	return s.store.Write(ctx, func(ctx context.Context, tx *sql.Tx) error {
		var role string
		var enabled bool
		if err := tx.QueryRowContext(ctx, "select role, enabled from user_account where public_id=?", publicID).Scan(&role, &enabled); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return err
		}
		if role == "PLATFORM_ADMIN" {
			return ErrCannotRevokePlatformAdmin
		}
		if role != "ADMIN" || !enabled {
			return nil
		}
		var adminCount int
		if err := tx.QueryRowContext(ctx, "select count(1) from user_account where enabled=1 and role in ('PLATFORM_ADMIN','ADMIN')").Scan(&adminCount); err != nil {
			return err
		}
		if adminCount <= 1 {
			return ErrLastAdmin
		}
		_, err := tx.ExecContext(ctx, "update user_account set role='MEMBER', updated_at=? where public_id=?", now, publicID)
		return err
	})
}
