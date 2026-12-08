package services

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAdminDefaultCollectionMembershipRejectsDuplicateEmail(t *testing.T) {
	ctx := context.Background()
	group, err := tRepos.Groups.GroupCreate(ctx, "users-"+uuid.NewString(), uuid.Nil)
	require.NoError(t, err)

	for i := 0; i < 4; i++ {
		email := uuid.NewString() + "@example.test"
		request := AdminUserCreate{Name: "Utilisateur", Email: email, Password: "sample-password"}
		_, err := tSvc.User.AdminCreateUser(ctx, group.ID, request)
		require.NoError(t, err)
		if i == 3 {
			request.Email = " " + strings.ToUpper(email) + " "
			_, err := tSvc.User.AdminCreateUser(ctx, group.ID, request)
			require.ErrorIs(t, err, ErrAdminUserEmailInUse)
		}
	}
}
