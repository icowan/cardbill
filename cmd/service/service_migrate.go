package service

import (
	"fmt"
	"os"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/spf13/cobra"

	"github.com/icowan/cardbill/internal/repository/types"
)

var (
	migrateCmd = &cobra.Command{
		Use:   "migrate <command> [flags]",
		Short: "数据库迁移命令",
		Example: `## 数据库迁移
cardbill migrate all        # 迁移全部表
cardbill migrate cronjob    # 只迁移定时任务表
cardbill migrate base sys   # 迁移多个分组

可用的迁移分组：
  all        - 迁移所有表
  base       - 基础表 (Tenant, Account, TenantAccountAssociation)
  sys        - 系统管理表 (SysAccount, SysRole, SysAccountRole, SysSmsCode)
  chatmodule - Chat模块表 (ChatConversation, ChatMessage, ChatAttachment, etc.)
  auth       - 认证相关表 (WechatOAuthBinding, SmsLog)
  cronjob    - 定时任务表 (CronjobConfig, CronjobExecution, SyncState)
  wechat     - 微信配置表 (WechatMenuConfig, WechatReplyConfig)
  email      - 邮件相关表 (EmailSendTask)
  marketing  - 营销内容表 (MarketingContent, MarketingContentView)
  referral   - 推荐系统表 (ReferralCode, AccountReferral)
`,
	}

	migrateAllCmd = &cobra.Command{
		Use:   "all",
		Short: "迁移全部数据库表",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateAll()
		},
		PreRunE: migratePreRun,
	}

	migrateBaseCmd = &cobra.Command{
		Use:   "base",
		Short: "迁移基础表 (Tenant, Account, TenantAccountAssociation)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateBase()
		},
		PreRunE: migratePreRun,
	}

	migrateSysCmd = &cobra.Command{
		Use:   "sys",
		Short: "迁移系统管理表 (SysAccount, SysRole, SysAccountRole, SysSmsCode)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateSys()
		},
		PreRunE: migratePreRun,
	}

	migrateAuthCmd = &cobra.Command{
		Use:   "auth",
		Short: "迁移认证相关表 (WechatOAuthBinding, SmsLog)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateAuth()
		},
		PreRunE: migratePreRun,
	}

	migrateCronjobCmd = &cobra.Command{
		Use:   "cronjob",
		Short: "迁移定时任务表 (CronjobConfig, CronjobExecution, SyncState)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateCronjob()
		},
		PreRunE: migratePreRun,
	}

	migrateWechatCmd = &cobra.Command{
		Use:   "wechat",
		Short: "迁移微信配置表 (WechatMenuConfig, WechatReplyConfig)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateWechat()
		},
		PreRunE: migratePreRun,
	}

	migrateEmailCmd = &cobra.Command{
		Use:   "email",
		Short: "迁移邮件相关表 (EmailSendTask)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateEmail()
		},
		PreRunE: migratePreRun,
	}

	migrateMarketingCmd = &cobra.Command{
		Use:   "marketing",
		Short: "迁移营销内容表 (MarketingContent, MarketingContentView)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return nil
		},
		PreRunE: migratePreRun,
	}

	migrateReferralCmd = &cobra.Command{
		Use:   "referral",
		Short: "迁移推荐系统表 (ReferralCode, AccountReferral)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateReferral()
		},
		PreRunE: migratePreRun,
	}

	migrateManagerCmd = &cobra.Command{
		Use:   "manager",
		Short: "迁移管理端表 (SysPermission, SysRolePermission, SysRole UUID字段)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return migrateManager()
		},
		PreRunE: migratePreRun,
	}

	migrateNotificationCmd = &cobra.Command{
		Use:   "notification",
		Short: "迁移通知推送表 (NotificationContent, NotificationPush, UserNotification)",
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			//return migrateNotification()
			return nil
		},
		PreRunE: migratePreRun,
	}
)

func migratePreRun(cmd *cobra.Command, args []string) error {
	logger = log.NewLogfmtLogger(os.Stdout)
	return prepare(cmd.Context())
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(migrateAllCmd)
	migrateCmd.AddCommand(migrateBaseCmd)
	migrateCmd.AddCommand(migrateSysCmd)
	migrateCmd.AddCommand(migrateAuthCmd)
	migrateCmd.AddCommand(migrateCronjobCmd)
	migrateCmd.AddCommand(migrateWechatCmd)
	migrateCmd.AddCommand(migrateEmailCmd)
	migrateCmd.AddCommand(migrateMarketingCmd)
	migrateCmd.AddCommand(migrateReferralCmd)
	migrateCmd.AddCommand(migrateManagerCmd)
	migrateCmd.AddCommand(migrateNotificationCmd)
}

// ========== 迁移函数 ==========

func migrateAll() error {
	if err := migrateBase(); err != nil {
		return err
	}
	if err := migrateSys(); err != nil {
		return err
	}
	//if err := migrateInvest(); err != nil {
	//	return err
	//}
	//if err := migrateChat(); err != nil {
	//	return err
	//}
	if err := migrateAuth(); err != nil {
		return err
	}
	if err := migrateCronjob(); err != nil {
		return err
	}
	//if err := migrateChatModule(); err != nil {
	//	return err
	//}
	if err := migrateWechat(); err != nil {
		return err
	}
	if err := migrateEmail(); err != nil {
		return err
	}
	//if err := migrateMarketing(); err != nil {
	//	return err
	//}
	if err := migrateReferral(); err != nil {
		return err
	}
	if err := migrateManager(); err != nil {
		return err
	}
	//if err := migrateNotification(); err != nil {
	//	return err
	//}
	_ = level.Info(logger).Log("msg", "all migrations completed")
	return nil
}

func migrateBase() error {
	_ = logger.Log("migrate", "group", "name", "base")
	if err := gormDB.AutoMigrate(types.Tenant{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "Tenant", "err", err)
		return fmt.Errorf("migrate Tenant: %w", err)
	}
	if err := gormDB.AutoMigrate(types.Account{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "Account", "err", err)
		return fmt.Errorf("migrate Account: %w", err)
	}
	if err := gormDB.AutoMigrate(types.TenantAccountAssociation{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "TenantAccountAssociation", "err", err)
		return fmt.Errorf("migrate TenantAccountAssociation: %w", err)
	}
	return nil
}

func migrateSys() error {
	_ = logger.Log("migrate", "group", "name", "sys")
	if err := gormDB.AutoMigrate(types.SysAccount{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysAccount", "err", err)
		return fmt.Errorf("migrate SysAccount: %w", err)
	}
	if err := gormDB.AutoMigrate(types.SysRole{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysRole", "err", err)
		return fmt.Errorf("migrate SysRole: %w", err)
	}
	if err := gormDB.AutoMigrate(types.SysAccountRole{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysAccountRole", "err", err)
		return fmt.Errorf("migrate SysAccountRole: %w", err)
	}
	if err := gormDB.AutoMigrate(types.SysSmsCode{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysSmsCode", "err", err)
		return fmt.Errorf("migrate SysSmsCode: %w", err)
	}
	return nil
}

func migrateAuth() error {
	_ = logger.Log("migrate", "group", "name", "auth")
	if err := gormDB.AutoMigrate(types.WechatOAuthBinding{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatOAuthBinding", "err", err)
	}
	if err := gormDB.AutoMigrate(types.SmsLog{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SmsLog", "err", err)
	}
	if err := gormDB.AutoMigrate(types.WechatMessage{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatMessage", "err", err)
	}
	return nil
}

func migrateCronjob() error {
	_ = logger.Log("migrate", "group", "name", "cronjob")
	if err := gormDB.AutoMigrate(types.CronjobConfig{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "CronjobConfig", "err", err)
	}
	if err := gormDB.AutoMigrate(types.CronjobExecution{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "CronjobExecution", "err", err)
	}
	if err := gormDB.AutoMigrate(types.SyncState{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SyncState", "err", err)
	}
	return nil
}

func migrateWechat() error {
	_ = logger.Log("migrate", "group", "name", "wechat")
	if err := gormDB.AutoMigrate(types.WechatMenuConfig{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatMenuConfig", "err", err)
	}
	if err := gormDB.AutoMigrate(types.WechatReplyConfig{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatReplyConfig", "err", err)
	}
	if err := gormDB.AutoMigrate(types.WechatTemplateConfig{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatTemplateConfig", "err", err)
	}
	if err := gormDB.AutoMigrate(types.WechatNotifyTask{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatNotifyTask", "err", err)
	}
	if err := gormDB.AutoMigrate(types.WechatMessage{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "WechatMessage", "err", err)
	}
	return nil
}

func migrateEmail() error {
	_ = logger.Log("migrate", "group", "name", "email")
	if err := gormDB.AutoMigrate(types.EmailSendTask{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "EmailSendTask", "err", err)
	}
	return nil
}

func migrateReferral() error {
	_ = logger.Log("migrate", "group", "name", "referral")
	if err := gormDB.AutoMigrate(types.ReferralCode{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "ReferralCode", "err", err)
	}
	if err := gormDB.AutoMigrate(types.AccountReferral{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "AccountReferral", "err", err)
	}
	return nil
}

//
//func migrateMarketing() error {
//	_ = logger.Log("migrate", "group", "name", "marketing")
//	if err := gormDB.AutoMigrate(types.MarketingContent{}); err != nil {
//		_ = level.Error(logger).Log("msg", "migration failed", "table", "MarketingContent", "err", err)
//	}
//	if err := gormDB.AutoMigrate(types.MarketingContentView{}); err != nil {
//		_ = level.Error(logger).Log("msg", "migration failed", "table", "MarketingContentView", "err", err)
//	}
//	return nil
//}

func migrateManager() error {
	_ = logger.Log("migrate", "group", "name", "manager")
	// SysRole 新增 UUID 字段
	if err := gormDB.AutoMigrate(types.SysRole{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysRole", "err", err)
	}
	if err := gormDB.AutoMigrate(types.SysPermission{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysPermission", "err", err)
	}
	if err := gormDB.AutoMigrate(types.SysRolePermission{}); err != nil {
		_ = level.Error(logger).Log("msg", "migration failed", "table", "SysRolePermission", "err", err)
	}

	// 关系表优化：移除 gorm.Model 列，改用复合主键（幂等，检查列是否存在再执行）
	junctionTableMigrations := []struct {
		table string
		sqls  []string
	}{
		{
			table: "tenant_account_associations",
			sqls: []string{
				"DELETE FROM tenant_account_associations WHERE deleted_at IS NOT NULL",
				"ALTER TABLE tenant_account_associations DROP INDEX idx_tenant_account_associations_deleted_at",
				"ALTER TABLE tenant_account_associations DROP PRIMARY KEY, DROP COLUMN id, DROP COLUMN created_at, DROP COLUMN updated_at, DROP COLUMN deleted_at, ADD PRIMARY KEY (tenant_id, account_id)",
			},
		},
		{
			table: "organization_categories",
			sqls: []string{
				"DELETE FROM organization_categories WHERE deleted_at IS NOT NULL",
				"ALTER TABLE organization_categories DROP INDEX idx_organization_categories_deleted_at",
				"ALTER TABLE organization_categories DROP INDEX idx_organization_categories_organization_id",
				"ALTER TABLE organization_categories DROP INDEX idx_organization_categories_category_id",
				"ALTER TABLE organization_categories DROP PRIMARY KEY, DROP COLUMN id, DROP COLUMN created_at, DROP COLUMN updated_at, DROP COLUMN deleted_at, ADD PRIMARY KEY (organization_id, category_id)",
			},
		},
	}

	for _, m := range junctionTableMigrations {
		// 检查是否还有 id 列（说明尚未迁移）
		var count int64
		gormDB.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'id'", m.table).Scan(&count)
		if count == 0 {
			_ = level.Info(logger).Log("msg", "junction table already migrated, skipping", "table", m.table)
			continue
		}
		_ = level.Info(logger).Log("msg", "migrating junction table", "table", m.table)
		for _, sql := range m.sqls {
			if err := gormDB.Exec(sql).Error; err != nil {
				_ = level.Error(logger).Log("msg", "junction table migration failed", "table", m.table, "sql", sql, "err", err)
				return err
			}
		}
		_ = level.Info(logger).Log("msg", "junction table migrated", "table", m.table)
	}

	return nil
}
