package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/pkg/financebook"
	"github.com/icowan/cardbill/internal/pkg/financecapability"
	"github.com/icowan/cardbill/internal/pkg/financeexport"
	"github.com/icowan/cardbill/internal/pkg/financefamily"
	financeimportapi "github.com/icowan/cardbill/internal/pkg/financeimport"
	"github.com/icowan/cardbill/internal/pkg/financeledger"
	"github.com/icowan/cardbill/internal/pkg/financeliability"
	"github.com/icowan/cardbill/internal/pkg/financenotification"
	"github.com/icowan/cardbill/internal/pkg/financeonboarding"
	"github.com/icowan/cardbill/internal/pkg/financeplanning"
	"github.com/icowan/cardbill/internal/pkg/financeprivacy"
	"github.com/icowan/cardbill/internal/pkg/financerecognition"
	"github.com/icowan/cardbill/internal/pkg/financerecurring"
	"github.com/icowan/cardbill/internal/pkg/financereporting"
	"github.com/icowan/cardbill/internal/pkg/financesession"
	"github.com/icowan/cardbill/internal/pkg/financetimeline"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/platform/observability"
	"github.com/icowan/cardbill/internal/repository/financecore"
	financeexportrepository "github.com/icowan/cardbill/internal/repository/financeexport"
	financeimportrepository "github.com/icowan/cardbill/internal/repository/financeimport"
	"github.com/icowan/cardbill/internal/repository/financeimportstate"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	financeprivacyrepository "github.com/icowan/cardbill/internal/repository/financeprivacy"
	financerecurringrepository "github.com/icowan/cardbill/internal/repository/financerecurring"
	financetimelinerepository "github.com/icowan/cardbill/internal/repository/financetimeline"
	"github.com/icowan/cardbill/internal/services/financeexportmaintenance"
	"github.com/icowan/cardbill/internal/services/financeexportstorage"
	"github.com/icowan/cardbill/internal/services/financeexportworker"
	financeimportservice "github.com/icowan/cardbill/internal/services/financeimport"
	"github.com/icowan/cardbill/internal/services/financeimportworker"
	"github.com/icowan/cardbill/internal/services/financeingestioncleanup"
	"github.com/icowan/cardbill/internal/services/financenotificationworker"
	financerecognitionservice "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financerecognitionworker"
	"github.com/icowan/cardbill/internal/services/financerecurringworker"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"github.com/icowan/cardbill/internal/services/financewechat"
	"github.com/opentracing/opentracing-go"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

type Application struct {
	Config             config.Mingzhang
	Database           *database.DB
	Handler            http.Handler
	Logger             log.Logger
	traceShutdown      func(context.Context) error
	notificationCancel context.CancelFunc
	notificationWG     sync.WaitGroup
	recurringCancel    context.CancelFunc
	recurringWG        sync.WaitGroup
	ingestionCancel    context.CancelFunc
	ingestionWG        sync.WaitGroup
	exportCancel       context.CancelFunc
	exportWG           sync.WaitGroup
	exportRunner       *financeexportworker.Runner
}

type recognitionReferenceResolver struct {
	finance   financecore.Repository
	recurring financerecurringrepository.Repository
}

func (r recognitionReferenceResolver) ResolveReferences(ctx context.Context, accountID uint, bookPublicID string) (financerecognitionworker.ReferenceCatalog, error) {
	accounts, err := r.finance.ListAccounts(ctx, accountID, bookPublicID)
	if err != nil {
		return financerecognitionworker.ReferenceCatalog{}, err
	}
	categories, err := r.finance.ListCategories(ctx, accountID, bookPublicID)
	if err != nil {
		return financerecognitionworker.ReferenceCatalog{}, err
	}
	catalog := financerecognitionworker.ReferenceCatalog{
		Accounts:   make([]financerecognitionworker.ReferenceAccount, 0, len(accounts)),
		Categories: make([]financerecognitionworker.ReferenceCategory, 0, len(categories)),
	}
	for _, account := range accounts {
		catalog.Accounts = append(catalog.Accounts, financerecognitionworker.ReferenceAccount{
			PublicID: account.ID, Name: account.Name, Institution: account.Institution, Type: account.Type, LastFour: account.LastFour, Aliases: append([]string(nil), account.RecognitionAliases...),
		})
	}
	for _, category := range categories {
		catalog.Categories = append(catalog.Categories, financerecognitionworker.ReferenceCategory{PublicID: category.PublicID, Name: category.Name, Kind: category.Kind})
	}
	return catalog, nil
}

func (r recognitionReferenceResolver) MatchMerchantCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (string, error) {
	match, err := r.recurring.MatchMerchantCategory(ctx, accountID, bookPublicID, merchant)
	if err != nil || match == nil {
		return "", err
	}
	return match.CategoryID, nil
}

func New(ctx context.Context, cfg config.Mingzhang, migrate bool) (*Application, error) {
	logger := makeLogger(cfg)
	traceShutdown, err := observability.SetupTracing(ctx, cfg.Tracing)
	if err != nil {
		return nil, fmt.Errorf("setup tracing: %w", err)
	}
	db, err := database.Open(ctx, cfg.Database)
	if err != nil {
		_ = traceShutdown(ctx)
		return nil, err
	}
	if migrate {
		if cfg.Environment == "production" {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("automatic migration is disabled in production")
		}
		if err := db.Migrate(ctx, "up"); err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, err
		}
		if cfg.Vector.Enabled {
			if err := db.MigrateVector(ctx, "up"); err != nil {
				_ = db.SQLCloser()
				_ = traceShutdown(ctx)
				return nil, err
			}
		}
	}
	repository := financecore.New(db.Gorm)
	repository = financecore.NewLogging(logger)(repository)
	repository = financecore.NewTracing(otel.Tracer("mingzhang.repository"))(repository)
	tokens := financeauth.NewManager(cfg.JWT.SigningKey, cfg.JWT.Issuer, cfg.JWT.AccessTokenTTL)
	var wechat financewechat.Service
	if !cfg.JWT.DevLoginEnabled {
		wechat, err = financewechat.New(cfg.Wechat.APIBaseURL, cfg.Wechat.AppID, cfg.Wechat.AppSecret, 5*time.Second)
		if err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, err
		}
	}
	sessionSvc := financesession.NewService(repository, wechat, tokens, cfg.JWT.RefreshTokenTTL, cfg.JWT.DevLoginEnabled, financesession.WithPrivacyConfig(cfg.PrivacyPolicyVersion, cfg.Wechat.OpenIDEncryptionKey, cfg.Wechat.OpenIDKeyVersion))
	sessionSvc = financesession.NewLogging(logger)(sessionSvc)
	sessionSvc = financesession.NewTracing(otel.Tracer("mingzhang.session"))(sessionSvc)
	onboardingSvc := financeonboarding.NewTracing(otel.Tracer("mingzhang.onboarding"))(financeonboarding.NewLogging(logger)(financeonboarding.NewService(repository, cfg.PrivacyPolicyVersion, map[string]string{
		"weekly_report": cfg.Wechat.WeeklyReportTemplateMode,
		"card_due":      cfg.Wechat.CardDueTemplateMode,
	})))
	familySvc := financefamily.NewTracing(otel.Tracer("mingzhang.family"))(financefamily.NewLogging(logger)(financefamily.NewService(repository)))
	notificationSvc := financenotification.NewTracing(otel.Tracer("mingzhang.notification"))(financenotification.NewLogging(logger)(financenotification.NewService(repository, wechat, cfg.Wechat.OpenIDEncryptionKey, cfg.Wechat.OpenIDKeyVersion, map[string]financenotification.TemplateConfig{
		"weekly_report": {ID: cfg.Wechat.WeeklyReportTemplateID, Mode: cfg.Wechat.WeeklyReportTemplateMode},
		"card_due":      {ID: cfg.Wechat.CardDueTemplateID, Mode: cfg.Wechat.CardDueTemplateMode},
	})))
	bookSvc := financebook.NewTracing(otel.Tracer("mingzhang.book"))(financebook.NewLogging(logger)(financebook.NewService(repository)))
	recurringRepository := financerecurringrepository.NewTracing(otel.Tracer("mingzhang.repository"))(financerecurringrepository.NewLogging(logger)(financerecurringrepository.New(db.Gorm)))
	ledgerSvc := financeledger.NewTracing(otel.Tracer("mingzhang.ledger"))(financeledger.NewLogging(logger)(financeledger.NewService(repository, recurringCategoryMatcher{repository: recurringRepository})))
	recurringSvc := financerecurring.NewTracing(otel.Tracer("mingzhang.recurring"))(financerecurring.NewLogging(logger)(financerecurring.NewService(recurringRepository, recurringLedgerWriter{ledger: ledgerSvc})))
	planningSvc := financeplanning.NewTracing(otel.Tracer("mingzhang.planning"))(financeplanning.NewLogging(logger)(financeplanning.NewService(repository)))
	liabilitySvc := financeliability.NewTracing(otel.Tracer("mingzhang.liability"))(financeliability.NewLogging(logger)(financeliability.NewService(repository)))
	reportingSvc := financereporting.NewTracing(otel.Tracer("mingzhang.reporting"))(financereporting.NewLogging(logger)(financereporting.NewService(repository)))
	timelineRepository := financetimelinerepository.New(db.Gorm)
	timelineSvc := financetimeline.NewTracing(otel.Tracer("mingzhang.timeline"))(financetimeline.NewLogging(logger)(financetimeline.NewService(timelineRepository)))
	privacyRepository := financeprivacyrepository.NewTracing(otel.Tracer("mingzhang.repository"))(financeprivacyrepository.NewLogging(logger)(financeprivacyrepository.New(db.Gorm)))
	privacySvc := financeprivacy.NewTracing(otel.Tracer("mingzhang.privacy"))(financeprivacy.NewLogging(logger)(financeprivacy.NewService(privacyRepository)))
	asyncEnabled := cfg.Worker.Enabled
	recognitionEnabled := asyncEnabled && cfg.Recognition.Enabled
	if cfg.Storage.Driver != "local" {
		_ = db.SQLCloser()
		_ = traceShutdown(ctx)
		return nil, fmt.Errorf("STORAGE_DRIVER=%s is not supported by Mingzhang", cfg.Storage.Driver)
	}
	exportStorage, err := financeexportstorage.NewLocal(cfg.Storage.LocalPath)
	if err != nil {
		_ = db.SQLCloser()
		_ = traceShutdown(ctx)
		return nil, fmt.Errorf("initialize export storage: %w", err)
	}
	var (
		ingestionRepository financeingestion.Repository
		ingestionStorage    financestorage.Service
		recognitionSvc      financerecognition.Service
		importSvc           financeimportservice.Service
		importWorker        *financeimportworker.Worker
		recognitionWorker   *financerecognitionworker.Worker
		recognitionProvider financerecognitionservice.Provider
		ingestionCleaner    *financeingestioncleanup.Cleaner
	)
	if asyncEnabled {
		ingestionStorage, err = financestorage.NewLocal(cfg.Storage.LocalPath)
		if err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("initialize ingestion storage: %w", err)
		}
		ingestionRepository = financeingestion.New(db.Gorm)
		ingestionRepository = financeingestion.NewLogging(logger, "")(ingestionRepository)
		ingestionRepository = financeingestion.NewTracing(opentracing.GlobalTracer())(ingestionRepository)
		ingestionCleaner, err = financeingestioncleanup.New(ingestionRepository, ingestionStorage, financeingestioncleanup.WithLogger(logger))
		if err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("initialize ingestion cleanup: %w", err)
		}
	}
	if recognitionEnabled {
		provider, providerErr := financerecognitionservice.NewOpenAIProvider(financerecognitionservice.Config{
			Enabled: true,
			BaseURL: cfg.Recognition.BaseURL,
			APIKey:  cfg.Recognition.APIKey,
			Model:   cfg.Recognition.Model,
			Timeout: cfg.Recognition.Timeout,
		})
		if providerErr != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("initialize recognition provider: %w", providerErr)
		}
		recognitionProvider = provider
		bookResolver := recognitionBookResolver{repository: repository}
		retentionResolver := recognitionRetentionResolver{repository: privacyRepository}
		recognitionSvc = financerecognition.NewTracing(otel.Tracer("mingzhang.recognition"))(financerecognition.NewLogging(logger)(financerecognition.NewService(
			ingestionRepository,
			ingestionStorage,
			bookResolver,
			provider,
			recognitionLedgerWriter{ledger: ledgerSvc, repository: repository},
			financerecognition.WithEnabled(true),
			financerecognition.WithRetentionResolver(retentionResolver),
		)))
		recognitionWorker, err = financerecognitionworker.New(
			ingestionRepository,
			ingestionStorage,
			provider,
			bookResolver,
			financerecognitionworker.WithWorkerID("recognition-"+uuid.NewString()),
			financerecognitionworker.WithConcurrency(cfg.Worker.Concurrency),
			financerecognitionworker.WithPollInterval(cfg.Worker.PollInterval),
			financerecognitionworker.WithLeaseDuration(cfg.Worker.LeaseDuration),
			financerecognitionworker.WithMaxAttempts(cfg.Worker.MaxAttempts),
			financerecognitionworker.WithLogger(logger),
			financerecognitionworker.WithRetentionResolver(retentionResolver),
			financerecognitionworker.WithReferenceResolver(recognitionReferenceResolver{finance: repository, recurring: recurringRepository}),
			financerecognitionworker.WithTracer(otel.Tracer("mingzhang.recognition.worker")),
		)
		if err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("initialize recognition worker: %w", err)
		}
	}
	if asyncEnabled {
		stateRepository := financeimportstate.NewTracing(otel.Tracer("mingzhang.repository"))(financeimportstate.NewLogging(logger)(financeimportstate.New(db.Gorm)))
		duplicateRepository := financeimportrepository.NewTracing(otel.Tracer("mingzhang.repository"))(financeimportrepository.NewLogging(logger)(financeimportrepository.New(db.Gorm)))
		bookResolver := financeimportservice.NewFinanceCoreBookResolver(repository)
		var pdfParser financeimportservice.RecognitionParser
		if recognitionProvider != nil {
			pdfParser = importRecognitionParser{provider: recognitionProvider}
		}
		importSvc, err = financeimportservice.NewServiceWithError(
			ingestionRepository,
			ingestionStorage,
			bookResolver,
			financeimportservice.NewFinanceLedgerWriter(ledgerSvc),
			pdfParser,
			financeimportservice.WithStateStore(financeimportservice.NewRepositoryStateStore(stateRepository)),
			financeimportservice.WithDuplicateChecker(financeimportservice.NewRepositoryDuplicateChecker(duplicateRepository)),
			financeimportservice.WithRecognitionEnabled(recognitionProvider != nil),
		)
		if err != nil {
			_ = db.SQLCloser()
			_ = traceShutdown(ctx)
			return nil, fmt.Errorf("initialize import service: %w", err)
		}
		importSvc = financeimportservice.NewTracing(otel.Tracer("mingzhang.import"))(financeimportservice.NewLogging(logger)(importSvc))
		importWorker = financeimportworker.New(
			ingestionRepository,
			importSvc,
			bookResolver,
			logger,
			"import-"+uuid.NewString(),
			financeimportworker.WithPollInterval(cfg.Worker.PollInterval),
			financeimportworker.WithLeaseDuration(cfg.Worker.LeaseDuration),
			financeimportworker.WithBatchSize(cfg.Worker.Concurrency),
			financeimportworker.WithMaxAttempts(cfg.Worker.MaxAttempts),
		)
	}
	exportRepository := financeexportrepository.NewTracing(otel.Tracer("mingzhang.repository"))(financeexportrepository.NewLogging(logger)(financeexportrepository.New(db.Gorm)))
	exportWorker := financeexportworker.New(exportRepository, exportStorage)
	exportPollInterval := cfg.Worker.PollInterval
	if exportPollInterval <= 0 {
		exportPollInterval = time.Minute
	}
	exportCleaner, err := financeexportmaintenance.New(
		exportRepository,
		exportStorage,
		financeexportmaintenance.WithPollInterval(exportPollInterval),
		financeexportmaintenance.WithLogger(logger),
	)
	if err != nil {
		_ = db.SQLCloser()
		_ = traceShutdown(ctx)
		return nil, fmt.Errorf("initialize export maintenance: %w", err)
	}
	exportCtx, exportCancel := context.WithCancel(ctx)
	exportRunner, err := financeexportworker.NewRunner(exportCtx, exportWorker, 100)
	if err != nil {
		exportCancel()
		_ = db.SQLCloser()
		_ = traceShutdown(ctx)
		return nil, fmt.Errorf("initialize export runner: %w", err)
	}
	if _, err := exportRunner.Recover(exportCtx, exportRepository, time.Now().UTC(), 100); err != nil {
		exportCancel()
		_ = exportRunner.Close(ctx)
		_ = db.SQLCloser()
		_ = traceShutdown(ctx)
		return nil, fmt.Errorf("recover export tasks: %w", err)
	}
	exportSvc := financeexport.NewTracing(otel.Tracer("mingzhang.export"))(financeexport.NewLogging(logger)(financeexport.NewService(exportRepository, financeexport.WithEnqueuer(exportRunner), financeexport.WithArchiveStorage(exportStorage))))
	capabilitySvc := financecapability.NewTracing(otel.Tracer("mingzhang.capability"))(financecapability.NewLogging(logger)(financecapability.NewService(financecapability.Availability{
		Recognition: recognitionEnabled,
		ImportCSV:   asyncEnabled,
		ImportXLSX:  asyncEnabled,
		ImportPDF:   recognitionEnabled,
		Rules:       true,
		Recurring:   asyncEnabled,
		Timeline:    true,
		Privacy:     true,
		DataExport:  true,
	})))
	r := mux.NewRouter()
	api := r.PathPrefix("/api/v1").Subrouter()
	authMiddleware := func(next http.Handler) http.Handler { return financeauth.Middleware(tokens, next) }
	financecapability.RegisterRoutes(api, financecapability.MakeEndpoints(capabilitySvc))
	financesession.RegisterRoutes(api, financesession.MakeEndpoints(sessionSvc), authMiddleware)
	financeonboarding.RegisterRoutes(api, financeonboarding.MakeEndpoints(onboardingSvc), authMiddleware)
	financefamily.RegisterRoutes(api, financefamily.MakeEndpoints(familySvc), authMiddleware)
	financenotification.RegisterRoutes(api, financenotification.MakeEndpoints(notificationSvc), authMiddleware)
	financebook.RegisterRoutes(api, financebook.MakeEndpoints(bookSvc), authMiddleware)
	financeledger.RegisterRoutes(api, financeledger.MakeEndpoints(ledgerSvc), authMiddleware)
	financeplanning.RegisterRoutes(api, financeplanning.MakeEndpoints(planningSvc), authMiddleware)
	financeliability.RegisterRoutes(api, financeliability.MakeEndpoints(liabilitySvc), authMiddleware)
	financereporting.RegisterRoutes(api, financereporting.MakeEndpoints(reportingSvc), authMiddleware)
	financetimeline.RegisterRoutes(api, financetimeline.MakeEndpoints(timelineSvc), authMiddleware)
	financeprivacy.RegisterRoutes(api, financeprivacy.MakeEndpoints(privacySvc), authMiddleware)
	financerecurring.RegisterRoutes(api, financerecurring.MakeEndpoints(recurringSvc), authMiddleware)
	financeexport.RegisterRoutes(api, financeexport.MakeEndpoints(exportSvc), authMiddleware)
	if recognitionEnabled {
		financerecognition.RegisterRoutes(api, financerecognition.MakeEndpoints(recognitionSvc), authMiddleware)
	}
	if asyncEnabled {
		financeimportapi.RegisterRoutes(api, financeimportapi.MakeEndpoints(importSvc), authMiddleware)
	}
	r.HandleFunc("/health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)
	if cfg.MetricsEnabled {
		r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)
	}
	r.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ready(r.Context()); err != nil {
			http.Error(w, "database not ready", http.StatusServiceUnavailable)
			return
		}
		if cfg.Vector.Enabled {
			if err := db.VectorReady(r.Context()); err != nil {
				http.Error(w, "vector schema not ready", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}).Methods(http.MethodGet)
	var handler http.Handler = r
	if cfg.MetricsEnabled {
		handler = metricsMiddleware(handler)
	}
	handler = otelhttp.NewHandler(handler, "mingzhang.http")
	handler = requestContext(logger)(handler)
	application := &Application{Config: cfg, Database: db, Handler: handler, Logger: logger, traceShutdown: traceShutdown, exportCancel: exportCancel, exportRunner: exportRunner}
	startExportWorker := func(name string, run func(context.Context) error) {
		application.exportWG.Add(1)
		go func() {
			defer application.exportWG.Done()
			if err := run(exportCtx); err != nil && !errors.Is(err, context.Canceled) {
				_ = level.Error(logger).Log("service", name, "err", err)
			}
		}()
	}
	startExportWorker("financeexportmaintenance", exportCleaner.Run)
	startExportWorker("financeexportrecovery", func(ctx context.Context) error {
		return runExportRecovery(ctx, exportRunner, exportRepository, exportPollInterval, logger)
	})
	if cfg.NotificationEnabled && cfg.Worker.Enabled {
		weeklyFields, err := parseNotificationFields(cfg.Wechat.WeeklyReportTemplateFields)
		if err != nil {
			_ = application.Close(ctx)
			return nil, fmt.Errorf("parse weekly notification fields: %w", err)
		}
		cardFields, err := parseNotificationFields(cfg.Wechat.CardDueTemplateFields)
		if err != nil {
			_ = application.Close(ctx)
			return nil, fmt.Errorf("parse card notification fields: %w", err)
		}
		worker := financenotificationworker.New(repository, wechat, cfg.Wechat.OpenIDEncryptionKey, cfg.Wechat.OpenIDKeyVersion, cfg.Wechat.MiniProgramState, map[string]financenotificationworker.TemplateConfig{
			"weekly_report": {ID: cfg.Wechat.WeeklyReportTemplateID, Mode: cfg.Wechat.WeeklyReportTemplateMode, Fields: weeklyFields},
			"card_due":      {ID: cfg.Wechat.CardDueTemplateID, Mode: cfg.Wechat.CardDueTemplateMode, Fields: cardFields},
		}, logger, cfg.Worker.Concurrency, cfg.Worker.PollInterval, cfg.Worker.LeaseDuration, cfg.Worker.MaxAttempts)
		workerCtx, cancel := context.WithCancel(ctx)
		application.notificationCancel = cancel
		application.notificationWG.Add(1)
		go func() {
			defer application.notificationWG.Done()
			if err := worker.Run(workerCtx); err != nil {
				_ = level.Error(logger).Log("service", "financenotificationworker", "err", err)
			}
		}()
	}
	if cfg.Worker.Enabled {
		worker := financerecurringworker.New(recurringRepository, "", logger, cfg.Worker.PollInterval, cfg.Worker.LeaseDuration, 50)
		workerCtx, cancel := context.WithCancel(ctx)
		application.recurringCancel = cancel
		application.recurringWG.Add(1)
		go func() {
			defer application.recurringWG.Done()
			if err := worker.Run(workerCtx); err != nil && !errors.Is(err, context.Canceled) {
				_ = level.Error(logger).Log("service", "financerecurringworker", "err", err)
			}
		}()
	}
	if asyncEnabled {
		workerCtx, cancel := context.WithCancel(ctx)
		application.ingestionCancel = cancel
		startIngestionWorker := func(name string, run func(context.Context) error) {
			application.ingestionWG.Add(1)
			go func() {
				defer application.ingestionWG.Done()
				if err := run(workerCtx); err != nil && !errors.Is(err, context.Canceled) {
					_ = level.Error(logger).Log("service", name, "err", err)
				}
			}()
		}
		startIngestionWorker("financeingestioncleanup", ingestionCleaner.Run)
		startIngestionWorker("financeimportworker", importWorker.Run)
		if recognitionEnabled {
			startIngestionWorker("financerecognitionworker", recognitionWorker.Run)
		}
	}
	return application, nil
}

func (a *Application) Close(ctx context.Context) error {
	if ctx == nil {
		return errors.New("application close context is required")
	}
	if a.notificationCancel != nil {
		a.notificationCancel()
	}
	if a.recurringCancel != nil {
		a.recurringCancel()
	}
	if a.ingestionCancel != nil {
		a.ingestionCancel()
	}
	if a.exportCancel != nil {
		a.exportCancel()
	}
	workerErr := waitForWorkers(ctx, &a.notificationWG, &a.recurringWG, &a.ingestionWG, &a.exportWG)
	var exportErr error
	if a.exportRunner != nil {
		exportErr = a.exportRunner.Close(ctx)
	}
	traceErr := a.traceShutdown(ctx)
	dbErr := a.Database.SQLCloser()
	return errors.Join(workerErr, exportErr, traceErr, dbErr)
}

func runExportRecovery(ctx context.Context, runner *financeexportworker.Runner, repository financeexportworker.RecoveryRepository, interval time.Duration, logger log.Logger) error {
	if ctx == nil || runner == nil || repository == nil || interval <= 0 {
		return errors.New("export recovery dependencies are invalid")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if _, err := runner.Recover(ctx, repository, time.Now().UTC(), 100); err != nil {
				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}
				_ = level.Error(logger).Log("service", "financeexportrecovery", "action", "recover", "err", err)
			}
		}
	}
}

func waitForWorkers(ctx context.Context, groups ...*sync.WaitGroup) error {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for _, group := range groups {
			group.Wait()
		}
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func parseNotificationFields(raw string) (map[string]string, error) {
	var fields map[string]string
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("field mapping is empty")
	}
	return fields, nil
}

func makeLogger(cfg config.Mingzhang) log.Logger {
	var logger log.Logger
	if cfg.LogFormat == "json" {
		logger = log.NewJSONLogger(log.NewSyncWriter(os.Stdout))
	} else {
		logger = log.NewLogfmtLogger(log.NewSyncWriter(os.Stdout))
	}
	logger = log.With(logger, "ts", log.DefaultTimestampUTC, "caller", log.DefaultCaller)
	switch cfg.LogLevel {
	case "debug":
		return level.NewFilter(logger, level.AllowDebug())
	case "warn":
		return level.NewFilter(logger, level.AllowWarn())
	case "error":
		return level.NewFilter(logger, level.AllowError())
	default:
		return level.NewFilter(logger, level.AllowInfo())
	}
}
func requestContext(logger log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			traceID := r.Header.Get("X-Request-Id")
			if traceID == "" {
				traceID = uuid.NewString()
			}
			ctx := context.WithValue(r.Context(), encode.FinanceTraceIDKey, traceID)
			begin := time.Now()
			defer func() {
				if recovered := recover(); recovered != nil {
					encode.FinanceErrorEncoder(ctx, fmt.Errorf("panic: %v", recovered), w)
				}
			}()
			next.ServeHTTP(w, r.WithContext(ctx))
			_ = logger.Log("method", r.Method, "route", r.URL.Path, "traceId", traceID, "duration", time.Since(begin))
		})
	}
}
