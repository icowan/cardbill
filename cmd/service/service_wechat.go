package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount/menu/request"
	"github.com/go-kit/log/level"
	"github.com/spf13/cobra"

	"github.com/icowan/cardbill/internal/repository/types"
)

var (
	// 命令行参数
	wechatMenuConfigFile string
	wechatMenuDesc       string
	wechatMenuVersion    int
	wechatReplyType      string
	wechatReplyKeyword   string
	wechatReplyContent   string
	wechatReplyMatchType string
	wechatReplyEventType string
	wechatReplyMsgType   string
	wechatReplyPriority  int
	wechatReplyID        uint
	wechatReplyFile      string

	wechatCmd = &cobra.Command{
		Use:   "wechat <command> [flags]",
		Short: "微信公众号管理",
		Example: `## 微信公众号管理
cardbill wechat info                              # 查看公众号配置信息

# 菜单管理
cardbill wechat menu get                          # 获取当前微信菜单
cardbill wechat menu create --config=menu.json    # 从 JSON 创建菜单
cardbill wechat menu create --desc="默认菜单"      # 使用默认配置
cardbill wechat menu list                          # 查看版本历史
cardbill wechat menu rollback --version=2         # 回滚到版本 2
cardbill wechat menu delete                       # 删除菜单

# 自动回复管理
cardbill wechat reply list                        # 列出所有规则
cardbill wechat reply list --type=keyword         # 按类型筛选
cardbill wechat reply create --type=keyword --keyword="你好" --content="欢迎关注！"
cardbill wechat reply update --id=1 --content="新的回复内容"
cardbill wechat reply delete --id=1
cardbill wechat reply import --file=replies.json  # 批量导入
`,
	}

	wechatInfoCmd = &cobra.Command{
		Use:     "info",
		Short:   "显示公众号配置信息",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return showWechatInfo(cmd.Context())
		},
	}

	// ========== 菜单管理 ==========
	wechatMenuCmd = &cobra.Command{
		Use:   "menu <command>",
		Short: "菜单管理",
	}

	wechatMenuGetCmd = &cobra.Command{
		Use:     "get",
		Short:   "获取当前微信菜单",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return getWechatMenu(cmd.Context())
		},
	}

	wechatMenuCreateCmd = &cobra.Command{
		Use:     "create",
		Short:   "创建并发布菜单",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return createWechatMenu(cmd.Context())
		},
	}

	wechatMenuDeleteCmd = &cobra.Command{
		Use:     "delete",
		Short:   "删除微信菜单",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return deleteWechatMenu(cmd.Context())
		},
	}

	wechatMenuListCmd = &cobra.Command{
		Use:     "list",
		Short:   "列出本地菜单版本历史",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return listWechatMenuVersions(cmd.Context())
		},
	}

	wechatMenuRollbackCmd = &cobra.Command{
		Use:     "rollback",
		Short:   "回滚到指定版本",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return rollbackWechatMenu(cmd.Context())
		},
	}

	// ========== 自动回复管理 ==========
	wechatReplyCmd = &cobra.Command{
		Use:   "reply <command>",
		Short: "自动回复管理",
	}

	wechatReplyListCmd = &cobra.Command{
		Use:     "list",
		Short:   "列出回复规则",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return listWechatReplies(cmd.Context())
		},
	}

	wechatReplyCreateCmd = &cobra.Command{
		Use:     "create",
		Short:   "创建回复规则",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return createWechatReply(cmd.Context())
		},
	}

	wechatReplyUpdateCmd = &cobra.Command{
		Use:     "update",
		Short:   "更新回复规则",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return updateWechatReply(cmd.Context())
		},
	}

	wechatReplyDeleteCmd = &cobra.Command{
		Use:     "delete",
		Short:   "删除回复规则",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return deleteWechatReply(cmd.Context())
		},
	}

	wechatReplyImportCmd = &cobra.Command{
		Use:     "import",
		Short:   "从 JSON 文件导入回复规则",
		PreRunE: wechatPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return importWechatReplies(cmd.Context())
		},
	}
)

func wechatPreRun(cmd *cobra.Command, args []string) error {
	if err := prepare(cmd.Context()); err != nil {
		_ = level.Error(logger).Log("cmd", "wechat.PreRunE", "err", err.Error())
		return err
	}
	return nil
}

func init() {
	// 菜单命令参数
	wechatMenuCreateCmd.Flags().StringVar(&wechatMenuConfigFile, "config", "", "菜单配置文件路径(JSON格式)")
	wechatMenuCreateCmd.Flags().StringVar(&wechatMenuDesc, "desc", "", "版本描述")
	wechatMenuRollbackCmd.Flags().IntVar(&wechatMenuVersion, "version", 0, "回滚到的版本号")
	_ = wechatMenuRollbackCmd.MarkFlagRequired("version")

	// 回复命令参数
	wechatReplyListCmd.Flags().StringVar(&wechatReplyType, "type", "", "规则类型过滤: keyword/subscribe/default/event/msg_type")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyType, "type", "keyword", "规则类型: keyword/subscribe/default/event/msg_type")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyKeyword, "keyword", "", "触发关键词")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyContent, "content", "", "回复内容")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyMatchType, "match", "contains", "匹配类型: exact/contains/regex")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyEventType, "event", "", "事件类型")
	wechatReplyCreateCmd.Flags().StringVar(&wechatReplyMsgType, "msg", "", "消息类型")
	wechatReplyCreateCmd.Flags().IntVar(&wechatReplyPriority, "priority", 0, "优先级(数值越大优先级越高)")
	_ = wechatReplyCreateCmd.MarkFlagRequired("content")
	wechatReplyUpdateCmd.Flags().UintVar(&wechatReplyID, "id", 0, "规则ID")
	wechatReplyUpdateCmd.Flags().StringVar(&wechatReplyContent, "content", "", "回复内容")
	wechatReplyUpdateCmd.Flags().IntVar(&wechatReplyPriority, "priority", -1, "优先级")
	_ = wechatReplyUpdateCmd.MarkFlagRequired("id")
	wechatReplyDeleteCmd.Flags().UintVar(&wechatReplyID, "id", 0, "规则ID")
	_ = wechatReplyDeleteCmd.MarkFlagRequired("id")
	wechatReplyImportCmd.Flags().StringVar(&wechatReplyFile, "file", "", "JSON文件路径")
	_ = wechatReplyImportCmd.MarkFlagRequired("file")

	// 组装命令
	wechatMenuCmd.AddCommand(wechatMenuGetCmd, wechatMenuCreateCmd, wechatMenuDeleteCmd, wechatMenuListCmd, wechatMenuRollbackCmd)
	wechatReplyCmd.AddCommand(wechatReplyListCmd, wechatReplyCreateCmd, wechatReplyUpdateCmd, wechatReplyDeleteCmd, wechatReplyImportCmd)
	wechatCmd.AddCommand(wechatInfoCmd, wechatMenuCmd, wechatReplyCmd)
	rootCmd.AddCommand(wechatCmd)
}

// ========== 信息查看 ==========

func showWechatInfo(ctx context.Context) error {
	fmt.Println("微信公众号配置信息:")
	fmt.Printf("  AppID: %s\n", wechatOfficialAppID)
	if wechatOfficialAppSecret != "" {
		fmt.Printf("  AppSecret: %s***\n", wechatOfficialAppSecret[:4])
	}
	return nil
}

// ========== 菜单管理 ==========

func getWechatApp() (*officialAccount.OfficialAccount, error) {
	if wechatOfficialAppID == "" || wechatOfficialAppSecret == "" {
		return nil, fmt.Errorf("请设置微信公众号 AppID 和 AppSecret (环境变量 WECHAT_APPID/WECHAT_APPSECRET)")
	}

	app, err := officialAccount.NewOfficialAccount(&officialAccount.UserConfig{
		AppID:     wechatOfficialAppID,
		Secret:    wechatOfficialAppSecret,
		HttpDebug: serverDebug,
		Debug:     serverDebug,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化微信公众号应用失败: %v", err)
	}
	return app, nil
}

func getWechatMenu(ctx context.Context) error {
	app, err := getWechatApp()
	if err != nil {
		return err
	}

	resp, err := app.Menu.Get(ctx)
	if err != nil {
		return fmt.Errorf("获取菜单失败: %v", err)
	}

	data, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Println("当前微信菜单配置:")
	fmt.Println(string(data))
	return nil
}

func createWechatMenu(ctx context.Context) error {
	app, err := getWechatApp()
	if err != nil {
		return err
	}

	var configJSON string
	var buttons []*request.Button

	if wechatMenuConfigFile != "" {
		// 从配置文件读取
		data, err := os.ReadFile(wechatMenuConfigFile)
		if err != nil {
			return fmt.Errorf("读取配置文件失败: %v", err)
		}
		configJSON = string(data)

		var menuConfig struct {
			Button []json.RawMessage `json:"button"`
		}
		if err := json.Unmarshal(data, &menuConfig); err != nil {
			return fmt.Errorf("解析配置文件失败: %v", err)
		}

		for _, btnData := range menuConfig.Button {
			var btn request.Button
			if err := json.Unmarshal(btnData, &btn); err != nil {
				return fmt.Errorf("解析菜单按钮失败: %v", err)
			}
			buttons = append(buttons, &btn)
		}
	} else {
		// 使用默认菜单配置
		buttons = getDefaultMenuButtons()
		data, _ := json.Marshal(map[string]interface{}{"button": buttons})
		configJSON = string(data)
	}

	// 获取下一个版本号
	nextVersion, err := store.WechatConfig().GetNextMenuVersion(ctx, wechatOfficialAppID)
	if err != nil {
		_ = level.Warn(logger).Log("msg", "获取版本号失败，使用默认值 1", "err", err)
		nextVersion = 1
	}

	// 保存到数据库（草稿状态）
	menuConfig := &types.WechatMenuConfig{
		Version:     nextVersion,
		AppID:       wechatOfficialAppID,
		ConfigJSON:  configJSON,
		Status:      types.WechatMenuStatusDraft,
		Description: wechatMenuDesc,
	}
	if err := store.WechatConfig().CreateMenuConfig(ctx, menuConfig); err != nil {
		return fmt.Errorf("保存菜单配置失败: %v", err)
	}

	// 调用微信 API 创建菜单
	resp, err := app.Menu.Create(ctx, buttons)
	if err != nil {
		return fmt.Errorf("创建菜单失败: %v", err)
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("创建菜单失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}

	// 更新状态为 active，归档其他版本
	if err := store.WechatConfig().ArchiveAllMenuConfigs(ctx, wechatOfficialAppID); err != nil {
		_ = level.Warn(logger).Log("msg", "归档旧版本失败", "err", err)
	}
	if err := store.WechatConfig().UpdateMenuConfigStatus(ctx, menuConfig.ID, types.WechatMenuStatusActive, "cli"); err != nil {
		_ = level.Warn(logger).Log("msg", "更新菜单状态失败", "err", err)
	}

	fmt.Printf("菜单创建成功! 版本: %d\n", nextVersion)
	return nil
}

func deleteWechatMenu(ctx context.Context) error {
	app, err := getWechatApp()
	if err != nil {
		return err
	}

	resp, err := app.Menu.Delete(ctx)
	if err != nil {
		return fmt.Errorf("删除菜单失败: %v", err)
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("删除菜单失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}

	// 归档当前 active 版本
	if err := store.WechatConfig().ArchiveAllMenuConfigs(ctx, wechatOfficialAppID); err != nil {
		_ = level.Warn(logger).Log("msg", "归档菜单配置失败", "err", err)
	}

	fmt.Println("菜单删除成功!")
	return nil
}

func listWechatMenuVersions(ctx context.Context) error {
	configs, total, err := store.WechatConfig().ListMenuConfigs(ctx, wechatOfficialAppID, 1, 20)
	if err != nil {
		return fmt.Errorf("获取菜单版本列表失败: %v", err)
	}

	if total == 0 {
		fmt.Println("暂无菜单版本记录")
		return nil
	}

	header := []string{"Version", "Status", "Description", "Published At", "Published By"}
	var data [][]string
	for _, c := range configs {
		publishedAt := "-"
		if c.PublishedAt != nil {
			publishedAt = c.PublishedAt.Format("2006-01-02 15:04:05")
		}
		data = append(data, []string{
			fmt.Sprintf("%d", c.Version),
			string(c.Status),
			c.Description,
			publishedAt,
			c.PublishedBy,
		})
	}

	fmt.Printf("菜单版本历史 (共 %d 条):\n", total)
	renderTable(header, data)
	return nil
}

func rollbackWechatMenu(ctx context.Context) error {
	if wechatMenuVersion <= 0 {
		return fmt.Errorf("请指定有效的版本号 --version=N")
	}

	// 获取指定版本的配置
	config, err := store.WechatConfig().GetMenuConfigByVersion(ctx, wechatOfficialAppID, wechatMenuVersion)
	if err != nil {
		return fmt.Errorf("获取版本 %d 配置失败: %v", wechatMenuVersion, err)
	}

	// 解析菜单配置
	var menuConfig struct {
		Button []json.RawMessage `json:"button"`
	}
	if err := json.Unmarshal([]byte(config.ConfigJSON), &menuConfig); err != nil {
		return fmt.Errorf("解析菜单配置失败: %v", err)
	}

	var buttons []*request.Button
	for _, btnData := range menuConfig.Button {
		var btn request.Button
		if err := json.Unmarshal(btnData, &btn); err != nil {
			return fmt.Errorf("解析菜单按钮失败: %v", err)
		}
		buttons = append(buttons, &btn)
	}

	app, err := getWechatApp()
	if err != nil {
		return err
	}

	// 调用微信 API 创建菜单
	resp, err := app.Menu.Create(ctx, buttons)
	if err != nil {
		return fmt.Errorf("回滚菜单失败: %v", err)
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("回滚菜单失败: [%d] %s", resp.ErrCode, resp.ErrMsg)
	}

	// 更新状态
	if err := store.WechatConfig().ArchiveAllMenuConfigs(ctx, wechatOfficialAppID); err != nil {
		_ = level.Warn(logger).Log("msg", "归档旧版本失败", "err", err)
	}
	if err := store.WechatConfig().UpdateMenuConfigStatus(ctx, config.ID, types.WechatMenuStatusActive, "cli"); err != nil {
		_ = level.Warn(logger).Log("msg", "更新菜单状态失败", "err", err)
	}

	fmt.Printf("菜单回滚成功! 当前版本: %d\n", wechatMenuVersion)
	return nil
}

func getDefaultMenuButtons() []*request.Button {
	return []*request.Button{
		{
			Type: "view",
			Name: "智融服务",
			URL:  "https://your-domain.com/",
		},
		{
			Name: "我的",
			SubButtons: []request.SubButton{
				{
					Type: "view",
					Name: "个人中心",
					URL:  "https://your-domain.com/user",
				},
				{
					Type: "view",
					Name: "我的订阅",
					URL:  "https://your-domain.com/subscription",
				},
			},
		},
		{
			Name: "更多",
			SubButtons: []request.SubButton{
				{
					Type: "view",
					Name: "关于我们",
					URL:  "https://your-domain.com/about",
				},
				{
					Type: "view",
					Name: "联系客服",
					URL:  "https://your-domain.com/contact",
				},
			},
		},
	}
}

// ========== 自动回复管理 ==========

func listWechatReplies(ctx context.Context) error {
	configs, total, err := store.WechatConfig().ListReplyConfigs(ctx, wechatOfficialAppID, wechatReplyType, 1, 50)
	if err != nil {
		return fmt.Errorf("获取回复规则列表失败: %v", err)
	}

	if total == 0 {
		fmt.Println("暂无回复规则")
		return nil
	}

	header := []string{"ID", "Type", "Keyword", "Match", "Content", "Priority", "Enabled"}
	var data [][]string
	for _, c := range configs {
		content := c.ReplyContent
		if len(content) > 30 {
			content = content[:30] + "..."
		}
		data = append(data, []string{
			fmt.Sprintf("%d", c.ID),
			string(c.RuleType),
			c.Keyword,
			string(c.MatchType),
			content,
			fmt.Sprintf("%d", c.Priority),
			fmt.Sprintf("%v", c.Enabled),
		})
	}

	fmt.Printf("回复规则列表 (共 %d 条):\n", total)
	renderTable(header, data)
	return nil
}

func createWechatReply(ctx context.Context) error {
	if wechatReplyContent == "" {
		return fmt.Errorf("请指定回复内容 --content")
	}

	config := &types.WechatReplyConfig{
		AppID:        wechatOfficialAppID,
		RuleType:     types.WechatReplyRuleType(wechatReplyType),
		Keyword:      wechatReplyKeyword,
		MatchType:    types.WechatReplyMatchType(wechatReplyMatchType),
		EventType:    wechatReplyEventType,
		MsgType:      wechatReplyMsgType,
		ReplyType:    types.WechatReplyTypeText,
		ReplyContent: wechatReplyContent,
		Priority:     wechatReplyPriority,
		Enabled:      true,
	}

	if err := store.WechatConfig().CreateReplyConfig(ctx, config); err != nil {
		return fmt.Errorf("创建回复规则失败: %v", err)
	}

	fmt.Printf("回复规则创建成功! ID: %d\n", config.ID)
	return nil
}

func updateWechatReply(ctx context.Context) error {
	if wechatReplyID == 0 {
		return fmt.Errorf("请指定规则ID --id")
	}

	config, err := store.WechatConfig().GetReplyConfigByID(ctx, wechatReplyID)
	if err != nil {
		return fmt.Errorf("获取规则失败: %v", err)
	}

	if wechatReplyContent != "" {
		config.ReplyContent = wechatReplyContent
	}
	if wechatReplyPriority >= 0 {
		config.Priority = wechatReplyPriority
	}

	if err := store.WechatConfig().UpdateReplyConfig(ctx, config); err != nil {
		return fmt.Errorf("更新回复规则失败: %v", err)
	}

	fmt.Printf("回复规则更新成功! ID: %d\n", config.ID)
	return nil
}

func deleteWechatReply(ctx context.Context) error {
	if wechatReplyID == 0 {
		return fmt.Errorf("请指定规则ID --id")
	}

	if err := store.WechatConfig().DeleteReplyConfig(ctx, wechatReplyID); err != nil {
		return fmt.Errorf("删除回复规则失败: %v", err)
	}

	fmt.Printf("回复规则删除成功! ID: %d\n", wechatReplyID)
	return nil
}

// ReplyImportItem 导入的回复规则项
type ReplyImportItem struct {
	RuleType     string `json:"rule_type"`
	Keyword      string `json:"keyword,omitempty"`
	MatchType    string `json:"match_type,omitempty"`
	EventType    string `json:"event_type,omitempty"`
	MsgType      string `json:"msg_type,omitempty"`
	ReplyContent string `json:"reply_content"`
	Priority     int    `json:"priority,omitempty"`
	Description  string `json:"description,omitempty"`
}

func importWechatReplies(ctx context.Context) error {
	if wechatReplyFile == "" {
		return fmt.Errorf("请指定JSON文件路径 --file")
	}

	data, err := os.ReadFile(wechatReplyFile)
	if err != nil {
		return fmt.Errorf("读取文件失败: %v", err)
	}

	var items []ReplyImportItem
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("解析JSON失败: %v", err)
	}

	var configs []*types.WechatReplyConfig
	for _, item := range items {
		config := &types.WechatReplyConfig{
			AppID:        wechatOfficialAppID,
			RuleType:     types.WechatReplyRuleType(item.RuleType),
			Keyword:      item.Keyword,
			MatchType:    types.WechatReplyMatchType(item.MatchType),
			EventType:    item.EventType,
			MsgType:      item.MsgType,
			ReplyType:    types.WechatReplyTypeText,
			ReplyContent: item.ReplyContent,
			Priority:     item.Priority,
			Description:  item.Description,
			Enabled:      true,
		}
		configs = append(configs, config)
	}

	if err := store.WechatConfig().BatchCreateReplyConfigs(ctx, configs); err != nil {
		return fmt.Errorf("批量导入失败: %v", err)
	}

	fmt.Printf("成功导入 %d 条回复规则!\n", len(configs))
	return nil
}
