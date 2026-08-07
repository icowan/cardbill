package service

import (
	"context"
	"fmt"

	"github.com/go-kit/log/level"
	"github.com/spf13/cobra"

	"github.com/icowan/cardbill/internal/cronjob"
)

var (
	jobCmd = &cobra.Command{
		Use:               "job <command> [flags]",
		Short:             "任务命令",
		SilenceErrors:     false,
		DisableAutoGenTag: false,
		Example: `
可用的任务命令：
  cardbill job run <job_name>    # 手动执行指定的定时任务
  cardbill job list              # 列出所有定时任务

示例：
  cardbill job run project_sync_hourly   # 执行 project_sync_hourly 任务
  cardbill job list                       # 列出所有任务
`,
	}

	jobListCmd = &cobra.Command{
		Use:     "list",
		Short:   "列出所有定时任务",
		PreRunE: jobPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return listJobs(cmd.Context())
		},
	}

	jobRunCmd = &cobra.Command{
		Use:     "run <job_name>",
		Short:   "手动执行指定的定时任务（用于调试）",
		Args:    cobra.ExactArgs(1),
		PreRunE: jobPreRun,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer func() { _ = db.Close() }()
			return runJobManually(cmd.Context(), args[0])
		},
	}
)

func jobPreRun(cmd *cobra.Command, args []string) error {
	if err := prepare(cmd.Context()); err != nil {
		_ = level.Error(logger).Log("cmd", "job.PreRunE", "err", err.Error())
		return err
	}
	return nil
}

func init() {
	jobCmd.AddCommand(jobRunCmd, jobListCmd)
}

func runJobManually(ctx context.Context, jobName string) error {
	manager := cronjob.NewManager(
		cronjob.WithLogger(logger),
		cronjob.WithTraceId(traceId),
		cronjob.WithRepository(store),
	)
	if err := manager.RunNow(ctx, jobName); err != nil {
		return fmt.Errorf("run cronjob %q: %w", jobName, err)
	}
	return nil
}

// listJobs 列出所有定时任务
func listJobs(ctx context.Context) error {
	configs, err := store.Cronjob().ListAllConfigs(ctx)
	if err != nil {
		_ = level.Error(logger).Log("msg", "failed to list jobs", "err", err)
		return err
	}

	if len(configs) == 0 {
		fmt.Println("No cronjob configs found.")
		return nil
	}

	header := []string{"Name", "Job Type", "Cron Expr", "Enabled", "Status", "Last Run"}
	var data [][]string
	for _, c := range configs {
		lastRun := "-"
		if c.LastRunAt != nil {
			lastRun = c.LastRunAt.Format("2006-01-02 15:04:05")
		}
		data = append(data, []string{
			c.Name,
			c.JobType,
			c.CronExpr,
			fmt.Sprintf("%v", c.Enabled),
			c.Status,
			lastRun,
		})
	}

	renderTable(header, data)
	return nil
}
