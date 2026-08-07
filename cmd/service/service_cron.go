package service

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/log/level"
	"github.com/oklog/run"
	"github.com/spf13/cobra"

	"github.com/icowan/cardbill/internal/cronjob"
)

var cronCmd = &cobra.Command{
	Use:   "cron",
	Short: "启动定时任务服务",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runCron(cmd.Context())
	},
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if err := prepare(cmd.Context()); err != nil {
			_ = level.Error(logger).Log("cmd", "cron.PreRunE", "err", err.Error())
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(cronCmd)
}

func runCron(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 初始化 externalauth 服务（用于调用外部 API）
	//externalAuthSvc := externalauth.New(
	//	externalauth.WithEnabled(externalAuthEnabled),
	//	externalauth.WithApiHost(externalAuthApiHost),
	//	externalauth.WithInternalKey(externalAuthInternalKey),
	//	externalauth.WithSecretKey(externalAuthSecretKey),
	//	externalauth.WithAppId(externalAuthAppId),
	//	externalauth.WithClientOptions(clientOpts...),
	//)

	// 初始化 Cronjob Manager
	cronManager := cronjob.NewManager(
		cronjob.WithLogger(logger),
		cronjob.WithTraceId(traceId),
		cronjob.WithRepository(store),
		//cronjob.WithExternalAuth(externalAuthSvc),
	)

	// 注册所有 Handlers
	//registerCronHandlers(cronManager, externalAuthSvc, apiSvc)

	// 从数据库加载任务配置
	if err := cronManager.Init(ctx); err != nil {
		_ = level.Error(logger).Log("msg", "failed to init cron manager", "err", err)
		os.Exit(1)
	}

	var g run.Group

	// 启动 Cron 调度器
	g.Add(func() error {
		_ = level.Info(logger).Log("msg", "starting cron scheduler")
		cronManager.Start()
		<-ctx.Done()
		return nil
	}, func(err error) {
		_ = level.Info(logger).Log("msg", "stopping cron scheduler")
		cronManager.Stop()
		cancel()
	})

	// 信号处理
	g.Add(func() error {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		select {
		case sig := <-c:
			_ = level.Info(logger).Log("msg", "received signal", "signal", sig)
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}, func(err error) {
		cancel()
	})

	_ = level.Info(logger).Log("msg", "cron service started")
	if err := g.Run(); err != nil {
		_ = level.Error(logger).Log("msg", "cron service exit", "err", err)
		return err
	}
	return nil
}

// registerCronHandlers 注册所有定时任务处理器
//func registerCronHandlers(m cronjob.Manager, externalAuthSvc externalauth.Service, svc services.Service) {
//	// 默认配置
//	analysisCfg := cronjob.ProjectAnalysisConfig{BatchSize: 100, LLMConcurrency: 5}
//	recommendCfg := cronjob.OrgRecommendationConfig{BatchSize: 100, MinScore: 60}
//	vectorCfg := cronjob.ProjectVectorizationConfig{BatchSize: 50, Concurrency: 5, EmbeddingModel: "text-embedding-3-small"}
//	hexagonCfg := cronjob.FounderHexagonConfig{BatchSize: 50, LLMConcurrency: 5, ForceReanalyze: false}
//
//	// 注册 Handlers
//	m.RegisterHandlers(map[string]interface{}{
//		types.JobTypeProjectAnalysis:      handlers.NewProjectAnalysisHandler(store, externalAuthSvc, svc, logger, analysisCfg.LLMConcurrency),
//		types.JobTypeOrgRecommendation:    handlers.NewOrgRecommendationHandler(store, externalAuthSvc, svc, logger),
//		types.JobTypeProjectSync:          handlers.NewProjectSyncHandler(store, externalAuthSvc, svc, logger, analysisCfg, recommendCfg, vectorCfg, hexagonCfg),
//		types.JobTypeProjectVectorization: handlers.NewProjectVectorizationHandler(store, externalAuthSvc, svc, logger),
//		types.JobTypeFounderHexagon:       handlers.NewFounderHexagonHandler(store, externalAuthSvc, svc, logger),
//	})
//}
