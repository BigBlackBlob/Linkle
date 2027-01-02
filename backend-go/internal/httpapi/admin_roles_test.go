package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/BigBlackBlob/MusicParty/backend-go/internal/domain/account"
	"github.com/BigBlackBlob/MusicParty/backend-go/internal/observability"
	"github.com/stretchr/testify/require"
)

func TestAdminRoleGrantAndRevokeForGuestID(t *testing.T) {
	ctx := context.Background()
	store := httpStore(t)
	accounts := account.New(store)
	insertStage5User(t, store, "admin-token", "root-admin", "PLATFORM_ADMIN")

	guest, err := accounts.CreateGuestSession(ctx, "Live Guest")
	require.NoError(t, err)
	require.True(t, guest.Guest)
	require.False(t, guest.Admin())

	// Simulate a 3-day-old guest session so we verify GrantAdmin refreshes session created_at.
	staleAt := time.Now().Add(-72 * time.Hour).UnixMilli()
	require.NoError(t, store.Write(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, execErr := tx.ExecContext(ctx, "update user_session set created_at=? where public_id=?", staleAt, guest.PublicID)
		return execErr
	}))

	cfg := testConfig(t)
	adminAPI := NewAdminAPI(store, accounts, nil, NewPlatformAPI(cfg))
	handler := NewHandler(cfg, slog.Default(), observability.NewHealth(), observability.NewMetrics(), adminAPI)

	// 1. Guest cannot access admin role endpoints before promotion.
	denied := batch2Request(handler, http.MethodGet, "/api/admin/roles", "", guest.SessionToken, "")
	require.Equal(t, http.StatusForbidden, denied.Code)

	// 2. Granting unknown publicId returns 404.
	missing := batch2Request(handler, http.MethodPost, "/api/admin/roles/grant", `{"publicId":"u_doesnotexist"}`, "admin-token", "")
	require.Equal(t, http.StatusNotFound, missing.Code)

	// 3. Platform admin promotes guest by publicId.
	grantResp := batch2Request(handler, http.MethodPost, "/api/admin/roles/grant", `{"publicId":"`+guest.PublicID+`"}`, "admin-token", "")
	require.Equal(t, http.StatusOK, grantResp.Code, grantResp.Body.String())

	var promoted account.AdminUserSummary
	require.NoError(t, json.Unmarshal(grantResp.Body.Bytes(), &promoted))
	require.Equal(t, guest.PublicID, promoted.PublicID)
	require.Equal(t, "Live Guest", promoted.DisplayName)
	require.Equal(t, "ADMIN", promoted.Role)
	require.False(t, promoted.Protected)

	// 4. Guest's existing session immediately resolves as ADMIN and can list admin roles.
	resolved, err := accounts.Resolve(ctx, guest.SessionToken)
	require.NoError(t, err)
	require.True(t, resolved.Admin())
	require.Equal(t, "ADMIN", resolved.Role)

	listResp := batch2Request(handler, http.MethodGet, "/api/admin/roles", "", guest.SessionToken, "")
	require.Equal(t, http.StatusOK, listResp.Code, listResp.Body.String())
	var admins []account.AdminUserSummary
	require.NoError(t, json.Unmarshal(listResp.Body.Bytes(), &admins))
	require.Len(t, admins, 2)

	// 5. Self-revoke and PLATFORM_ADMIN revoke are blocked.
	selfRevoke := batch2Request(handler, http.MethodPost, "/api/admin/roles/revoke", `{"publicId":"`+guest.PublicID+`"}`, guest.SessionToken, "")
	require.Equal(t, http.StatusBadRequest, selfRevoke.Code)

	rootRevoke := batch2Request(handler, http.MethodPost, "/api/admin/roles/revoke", `{"publicId":"`+admins[0].PublicID+`"}`, guest.SessionToken, "")
	require.Equal(t, http.StatusBadRequest, rootRevoke.Code)

	// 6. Platform admin revokes promoted guest's admin role; access immediately drops.
	revokeResp := batch2Request(handler, http.MethodPost, "/api/admin/roles/revoke", `{"publicId":"`+guest.PublicID+`"}`, "admin-token", "")
	require.Equal(t, http.StatusOK, revokeResp.Code, revokeResp.Body.String())

	afterRevoke := batch2Request(handler, http.MethodGet, "/api/admin/roles", "", guest.SessionToken, "")
	require.Equal(t, http.StatusForbidden, afterRevoke.Code)
}
