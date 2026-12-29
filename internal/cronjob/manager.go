package cronjob

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/robfig/cron/v3"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
)

// Manager 管理数据库驱动的定时任务。
type Manager interface {
	Init(ctx context.Context) error
	Start()
	Stop()
	Reload(ctx context.Context) error
	RunNow(ctx context.Context, name string) error
	GetStatus(name string) (*JobStatus, error)
	RegisterHandler(jobType string, handler interface{})
	RegisterHandlers(handlers map[string]interface{})
}

// JobStatus 描述任务当前状态和最近调度时间。
type JobStatus struct {
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	LastRunAt *time.Time `json:"lastRunAt,omitempty"`
	NextRunAt *time.Time `json:"nextRunAt,omitempty"`
	IsRunning bool       `json:"isRunning"`
	IsEnabled bool       `json:"isEnabled"`
	CronExpr  string     `json:"cronExpr"`
	JobType   string     `json:"jobType"`
}

type managerOptions struct {
	logger     log.Logger
	traceIDKey string
	repository repository.Repository
}

// ManagerOption 配置 Manager。
type ManagerOption func(*managerOptions)

// WithLogger 设置日志记录器。
func WithLogger(logger log.Logger) ManagerOption {
	return func(opts *managerOptions) {
		opts.logger = log.With(logger, "component", "cronjob.manager")
	}
}

// WithTraceId 设置 trace ID 的 context key。
func WithTraceId(traceIDKey string) ManagerOption {
	return func(opts *managerOptions) {
		opts.traceIDKey = traceIDKey
	}
}

// WithRepository 设置仓储。
func WithRepository(repo repository.Repository) ManagerOption {
	return func(opts *managerOptions) {
		opts.repository = repo
	}
}

type manager struct {
	mu        sync.RWMutex
	opts      managerOptions
	scheduler *cron.Cron
	ctx       context.Context
	started   bool
	entries   map[string]cron.EntryID
	configs   map[string]types.CronjobConfig
	handlers  map[string]JobHandler
	running   map[string]struct{}
}

// NewManager 创建数据库驱动的定时任务 Manager。
func NewManager(options ...ManagerOption) Manager {
	opts := managerOptions{
		logger:     log.NewNopLogger(),
		traceIDKey: "traceId",
	}
	for _, option := range options {
		option(&opts)
	}

	created := &manager{
		opts:      opts,
		scheduler: cron.New(cron.WithSeconds()),
		entries:   make(map[string]cron.EntryID),
		configs:   make(map[string]types.CronjobConfig),
		handlers:  make(map[string]JobHandler),
		running:   make(map[string]struct{}),
	}
	for _, handler := range DefaultRegistry.All() {
		created.handlers[handler.Type()] = handler
	}
	return created
}

func (m *manager) Init(ctx context.Context) error {
	if m.opts.repository == nil {
		return errors.New("cronjob manager repository is required")
	}
	m.mu.Lock()
	m.ctx = ctx
	m.mu.Unlock()
	return m.Reload(ctx)
}

func (m *manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		return
	}
	m.scheduler.Start()
	m.started = true
}

func (m *manager) Stop() {
	m.mu.Lock()
	if !m.started {
		m.mu.Unlock()
		return
	}
	stopCtx := m.scheduler.Stop()
	m.started = false
	m.mu.Unlock()
	<-stopCtx.Done()
}

func (m *manager) Reload(ctx context.Context) error {
	if m.opts.repository == nil {
		return errors.New("cronjob manager repository is required")
	}

	configs, err := m.opts.repository.Cronjob().ListEnabledConfigs(ctx)
	if err != nil {
		return fmt.Errorf("list enabled cronjob configs: %w", err)
	}

	nextScheduler := cron.New(cron.WithSeconds())
	nextEntries := make(map[string]cron.EntryID, len(configs))
	nextConfigs := make(map[string]types.CronjobConfig, len(configs))
	for _, config := range configs {
		config := config
		entryID, addErr := nextScheduler.AddFunc(config.CronExpr, func() {
			m.mu.RLock()
			runCtx := m.ctx
			m.mu.RUnlock()
			if runCtx == nil {
				runCtx = context.Background()
			}
			if runErr := m.runConfig(runCtx, &config); runErr != nil {
				_ = level.Error(m.opts.logger).Log("job", config.Name, "err", runErr)
			}
		})
		if addErr != nil {
			return fmt.Errorf("register cronjob %q: %w", config.Name, addErr)
		}
		nextEntries[config.Name] = entryID
		nextConfigs[config.Name] = config
	}

	m.mu.Lock()
	wasStarted := m.started
	previousScheduler := m.scheduler
	m.scheduler = nextScheduler
	m.entries = nextEntries
	m.configs = nextConfigs
	m.ctx = ctx
	if wasStarted {
		m.scheduler.Start()
	}
	m.mu.Unlock()

	if wasStarted {
		<-previousScheduler.Stop().Done()
	}
	return nil
}

func (m *manager) RunNow(ctx context.Context, name string) error {
	if m.opts.repository == nil {
		return errors.New("cronjob manager repository is required")
	}
	config, err := m.opts.repository.Cronjob().GetConfigByName(ctx, name)
	if err != nil {
		return fmt.Errorf("get cronjob config %q: %w", name, err)
	}
	return m.runConfig(ctx, config)
}

func (m *manager) GetStatus(name string) (*JobStatus, error) {
	if m.opts.repository == nil {
		return nil, errors.New("cronjob manager repository is required")
	}

	m.mu.RLock()
	ctx := m.ctx
	m.mu.RUnlock()
	if ctx == nil {
		ctx = context.Background()
	}
	config, err := m.opts.repository.Cronjob().GetConfigByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("get cronjob config %q: %w", name, err)
	}

	status := &JobStatus{
		Name:      config.Name,
		Status:    config.Status,
		LastRunAt: config.LastRunAt,
		NextRunAt: config.NextRunAt,
		IsEnabled: config.Enabled,
		CronExpr:  config.CronExpr,
		JobType:   config.JobType,
	}
	m.mu.RLock()
	_, status.IsRunning = m.running[name]
	if entryID, ok := m.entries[name]; ok {
		next := m.scheduler.Entry(entryID).Next
		if !next.IsZero() {
			status.NextRunAt = &next
		}
	}
	m.mu.RUnlock()
	return status, nil
}

func (m *manager) RegisterHandler(jobType string, handler interface{}) {
	typedHandler, ok := handler.(JobHandler)
	if !ok || typedHandler == nil {
		_ = level.Error(m.opts.logger).Log("job_type", jobType, "err", "handler does not implement JobHandler")
		return
	}
	m.mu.Lock()
	m.handlers[jobType] = typedHandler
	m.mu.Unlock()
}

func (m *manager) RegisterHandlers(handlers map[string]interface{}) {
	for jobType, handler := range handlers {
		m.RegisterHandler(jobType, handler)
	}
}

func (m *manager) runConfig(ctx context.Context, config *types.CronjobConfig) error {
	m.mu.Lock()
	if _, ok := m.running[config.Name]; ok {
		m.mu.Unlock()
		return fmt.Errorf("cronjob %q is already running", config.Name)
	}
	m.running[config.Name] = struct{}{}
	handler := m.handlers[config.JobType]
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.running, config.Name)
		m.mu.Unlock()
	}()

	startedAt := time.Now()
	execution := &types.CronjobExecution{
		ConfigID:  config.ID,
		JobName:   config.Name,
		JobType:   config.JobType,
		StartedAt: startedAt,
		Status:    types.ExecutionStatusRunning,
	}
	if err := m.opts.repository.Cronjob().CreateExecution(ctx, execution); err != nil {
		return fmt.Errorf("create cronjob execution: %w", err)
	}
	if err := m.opts.repository.Cronjob().UpdateConfigStatus(ctx, config.Name, types.JobStatusRunning); err != nil {
		return m.finishExecution(ctx, config, execution, nil, fmt.Errorf("mark cronjob running: %w", err))
	}

	if handler == nil {
		return m.finishExecution(ctx, config, execution, nil, fmt.Errorf("no handler registered for job type %q", config.JobType))
	}
	result, runErr := handler.Run(ctx, config)
	return m.finishExecution(ctx, config, execution, result, runErr)
}

func (m *manager) finishExecution(ctx context.Context, config *types.CronjobConfig, execution *types.CronjobExecution, result *ExecutionResult, runErr error) error {
	finishedAt := time.Now()
	execution.FinishedAt = &finishedAt
	configStatus := types.JobStatusIdle
	if runErr != nil {
		execution.Status = types.ExecutionStatusFailed
		execution.ErrorMsg = runErr.Error()
		configStatus = types.JobStatusFailed
	} else {
		execution.Status = types.ExecutionStatusSuccess
	}
	if result != nil {
		execution.ProcessedCnt = result.ProcessedCnt
		execution.CreatedCnt = result.CreatedCnt
		execution.UpdatedCnt = result.UpdatedCnt
		execution.ErrorCnt = result.ErrorCnt
		execution.Extra = result.Extra
	}

	saveErr := m.opts.repository.Cronjob().SaveExecution(ctx, execution)
	statusErr := m.opts.repository.Cronjob().UpdateConfigLastRunAt(ctx, config.ID, execution.StartedAt, configStatus)
	if saveErr != nil {
		saveErr = fmt.Errorf("save cronjob execution: %w", saveErr)
	}
	if statusErr != nil {
		statusErr = fmt.Errorf("update cronjob config: %w", statusErr)
	}
	return errors.Join(runErr, saveErr, statusErr)
}

var _ Manager = (*manager)(nil)
