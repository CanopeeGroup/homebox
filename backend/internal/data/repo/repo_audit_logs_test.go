package repo

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
)

func TestClearCollectionAuditLog(t *testing.T) {
	ctx := context.Background()
	db, err := ent.Open("sqlite3", filepath.Join(t.TempDir(), "audit.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Sql().ExecContext(ctx, "CREATE TABLE audit_logs (group_id TEXT NOT NULL)")
	require.NoError(t, err)
	target, other := uuid.New(), uuid.New()
	_, err = db.Sql().ExecContext(ctx, "INSERT INTO audit_logs (group_id) VALUES (?), (?), (?)", target, target, other)
	require.NoError(t, err)

	audit := NewAuditLogRepository(db, "sqlite3")
	_, err = audit.Clear(ctx, uuid.Nil)
	require.Error(t, err)
	count, err := audit.Clear(ctx, target)
	require.NoError(t, err)
	require.EqualValues(t, 2, count)
	remaining, err := audit.Count(ctx, target)
	require.NoError(t, err)
	require.Zero(t, remaining)
	remaining, err = audit.Count(ctx, other)
	require.NoError(t, err)
	require.Equal(t, 1, remaining)
}
