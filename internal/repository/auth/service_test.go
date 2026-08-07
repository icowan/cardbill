package auth

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

func TestTenantQueries(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:auth_tenant_queries?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.Tenant{}, &types.TenantAccountAssociation{}))

	tenant := types.Tenant{
		PublicTenantID: "tenant-public-id",
		Name:           "测试租户",
		Icon:           "https://example.com/tenant.png",
		Status:         "active",
	}
	require.NoError(t, db.Create(&tenant).Error)
	require.NoError(t, db.Create(&types.TenantAccountAssociation{
		TenantID:  tenant.ID,
		AccountID: 42,
	}).Error)

	repo := New(db)
	ctx := context.Background()

	tenants, err := repo.GetAccountTenants(ctx, 42)
	require.NoError(t, err)
	require.Len(t, tenants, 1)
	require.Equal(t, tenant.PublicTenantID, tenants[0].PublicTenantID)

	found, err := repo.GetTenantByPublicID(ctx, tenant.PublicTenantID)
	require.NoError(t, err)
	require.Equal(t, tenant.ID, found.ID)

	isMember, err := repo.IsAccountInTenant(ctx, 42, tenant.ID)
	require.NoError(t, err)
	require.True(t, isMember)
}

func TestSMSCodeLifecycle(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:auth_sms_code_lifecycle?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.SysSmsCode{}))

	repo := New(db)
	ctx := context.Background()
	code := &types.SysSmsCode{
		Phone:     "13800000000",
		Code:      "123456",
		Purpose:   types.SmsCodePurposeLogin,
		ExpiresAt: time.Now().Add(time.Minute),
	}
	require.NoError(t, repo.SaveSMSCode(ctx, code))

	found, err := repo.GetValidSMSCode(ctx, code.Phone, code.Purpose)
	require.NoError(t, err)
	require.Equal(t, code.ID, found.ID)

	require.NoError(t, repo.MarkSMSCodeVerified(ctx, code.ID))
	_, err = repo.GetValidSMSCode(ctx, code.Phone, code.Purpose)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
