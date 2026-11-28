package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestForkSelfUpdateDisabled(t *testing.T) {
	s := &UpdateService{currentVersion: "0.2.21+fusan"}
	require.ErrorIs(t, s.PerformUpdate(context.Background()), errForkSelfUpdateDisabled)
	require.ErrorIs(t, s.Rollback(), errForkSelfUpdateDisabled)
	require.ErrorIs(t, s.RollbackToVersion(context.Background(), "0.2.20"), errForkSelfUpdateDisabled)
}
