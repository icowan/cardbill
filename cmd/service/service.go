package service

import (
	"context"
	"crypto/tls"
	"database/sql"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/go-kit/kit/sd/consul"
	kittracing "github.com/go-kit/kit/tracing/opentracing"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	mysqldriver "github.com/go-sql-driver/mysql"
	stdconsul "github.com/hashicorp/consul/api"
	"github.com/olekukonko/tablewriter"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/cobra"
	"gorm.io/driver/mysql"
	gormopentracing "gorm.io/plugin/opentracing"
	gormprometheus "gorm.io/plugin/prometheus"
	//"gorm.io/driver/sqlite"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/logging"
	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/services"
	"github.com/icowan/cardbill/internal/services/email"
	"github.com/icowan/cardbill/internal/services/wechat"
)

const (
	DefaultHttpPort = ":8080"
	DefaultWebPath  = "web"

	// 以下是默认值的基大了配置
	DefaultRuntimePlatform      = "docker"
	DefaultRuntimeShmSize       = "16Gi"
	DefaultRuntimeK8sHost       = ""
	DefaultRuntimeK8sToken      = ""
	DefaultRuntimeK8sInsecure   = false
	DefaultRuntimeK8sConfigPath = ""
	DefaultRuntimeK8sNamespace  = "default"
	DefaultRuntimeK8sVolumeName = ""

	DefaultDbDrive    = "sqlite"
	DefaultDbHost     = "mysql:3306"
	DefaultDbUser     = "root"
	DefaultDbPassword = "admin"
	DefaultDbName     = "aigc"

	DefaultServerName     = "cardbill"
	DefaultServerKey      = "Aigcfj@202401"
	DefaultServerLogLevel = "all"
	DefaultServerLogDrive = "term"
	DefaultServerLogPath  = ""
	DefaultServerLogName  = "cardbill.log"
	DefaultServerDebug    = false
	DefaultEnableCORS     = false

	DefaultJaegerEnable           = false
	DefaultJaegerDrive            = "jaeger"
	DefaultJaegerHost             = "jaeger:6832"
	DefaultJaegerParam    float64 = 1
	DefaultJaegerType             = "const"
	DefaultJaegerLogSpans         = false
)

var (
	httpAddr, openApiAddr, configPath string
	webPath                           string
	logger                            log.Logger
	gormDB                            *gorm.DB
	db                                *sql.DB
	rdb                               redis.UniversalClient
	err                               error
	store                             repository.Repository
	namespace                         string
	webEmbed, enablePprof             bool
	pprofAddr                         string

	rootCmd = &cobra.Command{
		Use:               "cardbill",
		Short:             "",
		SilenceErrors:     true,
		DisableAutoGenTag: true,
		Long: `# Aigc 开放API服务
有关本系统的相关概述，请参阅 http://gitlab.creditease.corp/aigc/cardbill
`, Version: version,
	}
)

var (
	apiSvc services.Service
	//hashId   hashids.HashIds
	dbDrive, dbHost, dbUser, dbPassword, dbName                                                            string
	serverName, serverKey, serverLogLevel, serverLogDrive, serverLogPath, serverLogName, serverStoragePath string
	defaultStoragePath, serverDomain                                                                       string
	serverDebug, enableCORS, tracerEnable, tracerJaegerLogSpans, mysqlOrmMetrics                           bool
	tracerDrive, tracerJaegerHost, tracerJaegerType, tracerUI                                              string
	tracerJaegerParam                                                                                      float64
	rdbAddr, rdbPwd                                                                                        string
	rdbDb                                                                                                  int

	// [gpt]
	serviceAigcApiHost, serviceAigcApiToken string

	// local
	storageType string

	// [s3]
	serviceS3AccessKey, serviceS3SecretKey, serviceS3Endpoint, serviceS3BucketName, serviceS3Region string

	// [webot]
	serviceWeComBotToken string

	// [ldap]
	ldapHost, ldapBaseDN, ldapBindUser, ldapBindPass, ldapUserAttr string

	// [msg] 短信服务
	serviceMsgApiHost, serviceMsgOrgNo, serviceMsgSysId, serviceMsgBusinessId, serviceMsgVersion, serviceMsgTypeNo string

	// [wechat] 微信公众号
	wechatOfficialAppID, wechatOfficialAppSecret string
	// [wechat] 微信公众号回调 Token 和 AESKey
	wechatCallbackToken, wechatCallbackAESKey string
	// [wechat-llm] 微信公众号 LLM 智能回复
	wechatLLMEnabled                  bool
	wechatLLMBaseURL, wechatLLMAPIKey string
	wechatLLMModelName                string
	wechatLLMTimeoutMS                int

	// [referral] 推荐分享
	referralShareBaseURL string

	// [email] 邮件服务
	serviceEmailHost, serviceEmailUsername, serviceEmailPassword, serviceEmailFromName string
	serviceEmailPort                                                                   int
	serviceEmailSSL                                                                    bool

	corsHeaders   = make(map[string]string, 3)
	rateBucketNum = 5000000
	traceId       = logging.TraceId

	// [cronjob]
	cronJobAuto bool

	goOS                                     = runtime.GOOS
	goArch                                   = runtime.GOARCH
	goVersion                                = runtime.Version()
	compiler                                 = runtime.Compiler
	version, buildDate, gitCommit, gitBranch string

	clientOpts []kithttp.ClientOption

	httpClient *http.Client
)

func init() {
	rootCmd.SetVersionTemplate(`{{with .Name}}{{printf "%s " .}}{{end}}{{printf "version %s" .Version}}
GitCommit: ` + gitCommit + `
GitBranch: ` + gitBranch + `
BuildDate: ` + buildDate + `
Compiler: ` + compiler + `
GoVersion: ` + goVersion + `
Platform: ` + goOS + "/" + goArch + `
`)

	pwd, _ := os.Getwd()

	defaultStoragePath = path.Join(pwd, "storage")

	// [tracer]
	rootCmd.PersistentFlags().BoolVar(&tracerEnable, "tracer.enable", envBool("TRACER_ENABLE", DefaultJaegerEnable), "是否启用Tracer")
	rootCmd.PersistentFlags().StringVar(&tracerDrive, "tracer.drive", envString("TRACER_DRIVE", DefaultJaegerDrive), "Tracer驱动")
	rootCmd.PersistentFlags().StringVar(&tracerJaegerHost, "tracer.jaeger.host", envString("TRACER_JAEGER_HOST", DefaultJaegerHost), "Tracer Jaeger Host")
	rootCmd.PersistentFlags().Float64Var(&tracerJaegerParam, "tracer.jaeger.param", DefaultJaegerParam, "Tracer Jaeger Param")
	rootCmd.PersistentFlags().StringVar(&tracerJaegerType, "tracer.jaeger.type", envString("TRACER_JAEGER_TYPE", DefaultJaegerType), "采样器的类型 const: 固定采样, probabilistic: 随机取样, ratelimiting: 速度限制取样, remote: 基于Jaeger代理的取样")
	rootCmd.PersistentFlags().BoolVar(&tracerJaegerLogSpans, "tracer.jaeger.log.spans", DefaultJaegerLogSpans, "Tracer Jaeger Log Spans")
	rootCmd.PersistentFlags().StringVar(&tracerUI, "tracer.jaeger.ui", envString("TRACER_JAEGER_UI", "http://jaeger.dawn.paas.corp/trace"), "Tracer Jaeger UI地址, 如果不设置则使用默认的Jaeger UI地址")

	// [database]
	rootCmd.PersistentFlags().StringVar(&dbDrive, "db.drive", envString("DB_DRIVER", DefaultDbDrive), "数据库驱动")
	rootCmd.PersistentFlags().StringVar(&dbHost, "db.host", envString("DB_HOST", DefaultDbHost), "数据库主机:端口")
	rootCmd.PersistentFlags().StringVar(&dbUser, "db.user", envString("DB_USER", DefaultDbUser), "数据库用户名")
	rootCmd.PersistentFlags().StringVar(&dbPassword, "db.password", envString("DB_PASSWORD", DefaultDbPassword), "数据库密码")
	rootCmd.PersistentFlags().StringVar(&dbName, "db.name", envString("DB_NAME", DefaultDbName), "数据库名称")
	rootCmd.PersistentFlags().BoolVar(&mysqlOrmMetrics, "db.mysql.metrics", false, "是否启GORM的Metrics")
	rootCmd.PersistentFlags().StringVar(&rdbAddr, "db.rdb.addr", envString("DB_REDIS_ADDR", "redis:6379"), "Redis地址")
	rootCmd.PersistentFlags().StringVar(&rdbPwd, "db.rdb.password", envString("DB_REDIS_PWD", ""), "Redis密码")
	rootCmd.PersistentFlags().IntVar(&rdbDb, "db.rdb.dbname", envInt("DB_REDIS_DB", 0), "Redis数据库")

	// [server]
	rootCmd.PersistentFlags().StringVarP(&namespace, "server.namespace", "n", envString("MY_POD_NAMESPACE", envString("NAMESPACE", namespace)), "本系统命名空间")
	rootCmd.PersistentFlags().StringVarP(&serverName, "server.name", "a", envString("", DefaultServerName), "本系统服务名称")
	rootCmd.PersistentFlags().StringVar(&serverKey, "server.key", envString("SERVER_KEY", DefaultServerKey), "本系统服务密钥")
	rootCmd.PersistentFlags().StringVar(&serverLogLevel, "server.log.level", envString("SERVER_LOG_LEVEL", DefaultServerLogLevel), "本系统日志级别")
	rootCmd.PersistentFlags().StringVar(&serverLogDrive, "server.log.drive", envString("SERVER_LOG_DRIVE", DefaultServerLogDrive), "本系统日志驱动, 支持syslog,term")
	rootCmd.PersistentFlags().StringVar(&serverLogPath, "server.log.path", envString("SERVER_LOG_PATH", DefaultServerLogPath), "本系统日志路径")
	rootCmd.PersistentFlags().StringVar(&serverLogName, "server.log.name", envString("SERVER_LOG_NAME", DefaultServerLogName), "本系统日志名称")
	rootCmd.PersistentFlags().BoolVar(&serverDebug, "server.debug", DefaultServerDebug, "是否开启Debug模式")
	rootCmd.PersistentFlags().StringVar(&serverStoragePath, "server.storage.path", envString("SERVER_STORAGE_PATH", defaultStoragePath), "文件存储绝对路径")
	rootCmd.PersistentFlags().StringVarP(&configPath, "config.path", "c", "", "配置文件路径，如果没有传入配置文件路径则默认使用环境变量")

	// [services]
	rootCmd.PersistentFlags().StringVar(&serviceAigcApiHost, "service.aigc-api.host", envString("SERVICE_AIGC_API_HOST", "http://aigc-api.aigc.paas.idc/v1"), "aigc-api Host")
	rootCmd.PersistentFlags().StringVar(&serviceAigcApiToken, "service.aigc-api.token", envString("SERVICE_AIGC_API_TOKEN", ""), "aigc-api ApiKey")

	// [wechat] 微信公众号
	rootCmd.PersistentFlags().StringVar(&wechatOfficialAppID, "wechat.official.appid", envString("WECHAT_OFFICIAL_APP_ID", ""), "微信公众号AppID")
	rootCmd.PersistentFlags().StringVar(&wechatOfficialAppSecret, "wechat.official.secret", envString("WECHAT_OFFICIAL_APP_SECRET", ""), "微信公众号AppSecret")
	rootCmd.PersistentFlags().StringVar(&wechatCallbackToken, "wechat.callback.token", envString("WECHAT_CALLBACK_TOKEN", ""), "微信公众号回调Token（服务器验证）")
	rootCmd.PersistentFlags().StringVar(&wechatCallbackAESKey, "wechat.callback.aeskey", envString("WECHAT_CALLBACK_AES_KEY", ""), "微信公众号回调AESKey（消息加解密，安全模式必填）")
	// [wechat-llm] 微信公众号 LLM 智能回复
	rootCmd.PersistentFlags().BoolVar(&wechatLLMEnabled, "wechat.llm.enabled", envBool("WECHAT_LLM_ENABLED", false), "是否启用微信公众号LLM智能回复")
	rootCmd.PersistentFlags().StringVar(&wechatLLMBaseURL, "wechat.llm.base-url", envString("WECHAT_LLM_BASE_URL", ""), "微信公众号LLM OpenAI兼容服务地址")
	rootCmd.PersistentFlags().StringVar(&wechatLLMAPIKey, "wechat.llm.api-key", envString("WECHAT_LLM_API_KEY", ""), "微信公众号LLM API Key")
	rootCmd.PersistentFlags().StringVar(&wechatLLMModelName, "wechat.llm.model", envString("WECHAT_LLM_MODEL", ""), "微信公众号LLM回复使用的模型名称")
	rootCmd.PersistentFlags().IntVar(&wechatLLMTimeoutMS, "wechat.llm.timeout-ms", envInt("WECHAT_LLM_TIMEOUT_MS", 3500), "微信公众号LLM请求超时（毫秒，范围1-4000）")

	// [referral] 推荐分享
	rootCmd.PersistentFlags().StringVar(&referralShareBaseURL, "referral.share-base-url", envString("REFERRAL_SHARE_BASE_URL", ""), "推荐分享链接前缀")

	// [email] 邮件服务
	rootCmd.PersistentFlags().StringVar(&serviceEmailHost, "service.email.host", envString("SERVICE_EMAIL_HOST", ""), "邮件服务SMTP地址")
	rootCmd.PersistentFlags().IntVar(&serviceEmailPort, "service.email.port", envInt("SERVICE_EMAIL_PORT", 465), "邮件服务SMTP端口")
	rootCmd.PersistentFlags().StringVar(&serviceEmailUsername, "service.email.username", envString("SERVICE_EMAIL_USERNAME", ""), "邮件服务发件邮箱")
	rootCmd.PersistentFlags().StringVar(&serviceEmailPassword, "service.email.password", envString("SERVICE_EMAIL_PASSWORD", "Pwd26#E0204"), "邮件服务密码/授权码")
	rootCmd.PersistentFlags().BoolVar(&serviceEmailSSL, "service.email.ssl", envBool("SERVICE_EMAIL_SSL", true), "邮件服务是否启用SSL")
	rootCmd.PersistentFlags().StringVar(&serviceEmailFromName, "service.email.from.name", envString("SERVICE_EMAIL_FROM_NAME", "智融平台"), "邮件服务发件人名称")

	// [local]
	startCmd.PersistentFlags().StringVar(&storageType, "storage.type", envString("SERVER_STORAGE_TYPE", "local"), "storage type")

	addFlags(rootCmd)
	rootCmd.AddCommand(startCmd, jobCmd)
}

func prepare(ctx context.Context) error {
	logger = log.NewLogfmtLogger(os.Stdout)
	//initConfigFile(configPath)

	logger = logging.SetLogging(logger, serverLogPath, serverLogName, serverLogLevel, serverName, serverLogDrive)
	if err := validateWechatStartupConfig(); err != nil {
		return err
	}

	// 如果 serverStoragePath 不是绝对路径，将 serverStoragePath 设置成绝对路径
	if !path.IsAbs(serverStoragePath) {
		// 获取当前路径
		pwd, _ := os.Getwd()
		serverStoragePath = path.Join(pwd, serverStoragePath)
	}

	// 连接数据库
	var dbErr error
	if strings.EqualFold(dbDrive, "mysql") {
		// 使用 go-sql-driver/mysql 的 Config 构建 DSN，自动处理特殊字符
		mysqlCfg := mysqldriver.NewConfig()
		mysqlCfg.User = dbUser
		mysqlCfg.Passwd = dbPassword
		mysqlCfg.Net = "tcp"
		mysqlCfg.Addr = dbHost
		mysqlCfg.DBName = dbName
		mysqlCfg.ParseTime = true
		mysqlCfg.Loc = time.Local
		mysqlCfg.Collation = "utf8mb4_unicode_ci"

		dbDsn := mysqlCfg.FormatDSN()

		// 调试：打印连接信息（不含密码）
		_ = level.Debug(logger).Log("mysql", "connecting",
			"user", dbUser,
			"host", dbHost,
			"database", dbName,
			"password_len", len(dbPassword))

		sqlDB, dbErr := sql.Open("mysql", dbDsn)
		if dbErr != nil {
			_ = level.Error(logger).Log("sql", "Open", "err", dbErr.Error())
			return dbErr
		}
		gormDB, dbErr = gorm.Open(mysql.New(mysql.Config{
			Conn:              sqlDB,
			DefaultStringSize: 255,
		}), &gorm.Config{
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if dbErr != nil {
			_ = level.Error(logger).Log("db", "connect", "err", dbErr.Error())
			dbErr = encode.ErrServerStartDbConnect.Wrap(dbErr)
			return dbErr
		}
		_ = level.Debug(logger).Log("mysql", "connect", "host", dbHost, "user", dbUser, "database", dbName, "success", true)
		//gormDB.Statement.Clauses["soft_delete_enabled"] = clause.Clause{}
	} else if strings.EqualFold(dbDrive, "sqlite") {
		_ = os.MkdirAll(fmt.Sprintf("%s/database", serverStoragePath), 0755)
		gormDB, err = gorm.Open(sqlite.Open(fmt.Sprintf("%s/database/aigc.db", serverStoragePath)), &gorm.Config{
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err != nil {
			_ = level.Error(logger).Log("sqlite", "connect", "err", err.Error())
			return err
		}
		_ = level.Debug(logger).Log("sqlite", "connect", "success", true)
	} else {
		err = fmt.Errorf("db drive not support: %s", dbDrive)
		_ = level.Error(logger).Log("db", "drive", "err", err.Error())
		return err
	}
	db, dbErr = gormDB.DB()
	if dbErr != nil {
		_ = level.Error(logger).Log("gormDB", "DB", "err", dbErr.Error())
		dbErr = encode.ErrServerStartDbConnect.Wrap(dbErr)
		return dbErr
	}
	gormDB.Logger = logging.NewGromLogger(logger, serverLogLevel)

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	db.SetMaxIdleConns(20)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	db.SetMaxOpenConns(100)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	db.SetConnMaxLifetime(time.Hour)

	if pingErr := db.Ping(); pingErr != nil {
		_ = level.Error(logger).Log("db", "ping", "err", pingErr.Error())
	}

	// 链路追踪
	if tracerEnable {
		tracer, _, err = newJaegerTracer()
		if err != nil {
			_ = level.Warn(logger).Log("jaegerTracer", "connect", "err", err.Error())
		}
		if tracer != nil {
			gormTracingErr := gormDB.Use(gormopentracing.New(gormopentracing.WithTracer(tracer)))
			if gormTracingErr != nil {
				_ = level.Warn(logger).Log("gormDB", "Use", "err", gormTracingErr)
			}
		}
	}

	rdb, err = NewRedisClient(rdbAddr, rdbPwd, "aigc", rdbDb, tracer)
	if err != nil {
		_ = level.Error(logger).Log("redis", "connect", "err", err.Error())
		return err
	}

	_ = level.Debug(logger).Log("redis", "connect", "success", true, "rdbErr", rdb.Ping(ctx).Err())

	if mysqlOrmMetrics {
		if err = gormDB.Use(gormprometheus.New(gormprometheus.Config{
			DBName:          "paaschat",
			RefreshInterval: 15,
			//PushAddr:        prometheusHost,  // 如果配置了 `PushAddr`，则推送指标
			StartServer: false, // 启用一个 http 服务来暴露指标
			//HTTPServerPort: uint32(ormPort), // 配置 http 服务监听端口，默认端口为 8080 （如果您配置了多个，只有第一个 `HTTPServerPort` 会被使用）
			MetricsCollector: []gormprometheus.MetricsCollector{
				&gormprometheus.MySQL{
					VariableNames: []string{"Threads_running"},
				},
			}, // 用户自定义指标
		})); err != nil {
			_ = level.Error(logger).Log("gormDB", "Use", "plugin", "prometheus", "err", err.Error())
		}
		_ = level.Debug(logger).Log("gormDB", "Use", "plugin", "prometheus", "success", true)
	}

	dialer := &net.Dialer{
		Timeout:   time.Hour,
		KeepAlive: time.Hour,
	}
	var (
		before []kithttp.RequestFunc
		after  []kithttp.ClientResponseFunc
	)
	before = []kithttp.RequestFunc{kittracing.ContextToHTTP(tracer, logger)}

	httpClient = &http.Client{
		Timeout: time.Hour,
		Transport: &http.Transport{
			Proxy:       http.ProxyFromEnvironment,
			DialContext: dialer.DialContext,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: false,
			},
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			ResponseHeaderTimeout: 0, // 不限制响应头读取时间，SSE 流需要长时间连接
			// 禁用 HTTP/2 以避免连接过早关闭的问题
			// HTTP/2 的默认设置可能导致长时间 SSE 流中断
			ForceAttemptHTTP2: false,
		},
	}
	clientOpts = []kithttp.ClientOption{
		kithttp.SetClient(httpClient),
		kithttp.ClientBefore(kittracing.ContextToHTTP(tracer, logger)),
		kithttp.ClientBefore(func(ctx context.Context, request *http.Request) context.Context {
			request.Header.Set("User-Agent", fmt.Sprintf("cardbill/%s", version))
			if traceId, ok := ctx.Value(logging.TraceId).(string); ok {
				request.Header.Set("X-Trace-Id", traceId)
			}
			return ctx
		}),
	}

	httpClient.Transport = &ServerTransport{
		Proxy:     http.ProxyFromEnvironment,
		Transport: http.DefaultTransport,
		before:    before,
		after:     after,
	}

	if serverDebug {
		before = append(before, func(ctx context.Context, request *http.Request) context.Context {
			debugRequest := request.Clone(ctx)
			debugRequest.Header = request.Header.Clone()
			debugRequest.Header.Del("Authorization")
			debugRequest.Header.Del("X-API-Key")
			debugRequest.Header.Del("X-Goog-API-Key")
			dump, _ := httputil.DumpRequest(debugRequest, false)
			fmt.Println("******************** HTTP Request ********************")
			fmt.Println(string(dump))
			fmt.Println("******************************************************")
			fmt.Println()
			return ctx
		})
		after = append(after, func(ctx context.Context, response *http.Response) context.Context {
			dump, _ := httputil.DumpResponse(response, false)
			fmt.Println("******************** HTTP Response *******************")
			fmt.Println(string(dump))
			fmt.Println("******************************************************")
			fmt.Println()
			return ctx
		})
		clientOpts = append(clientOpts, kithttp.ClientBefore(before...), kithttp.ClientAfter(after...))

		opts = append(opts, kithttp.ServerBefore(before...))
	}

	// 实例化仓库
	store = repository.New(
		repository.WithTraceIdKey(traceId),
		repository.WithLogger(logger),
		repository.WithGormDB(gormDB),
		repository.WithRedisClient(rdb),
	)

	stdClient, err := stdconsul.NewClient(stdconsul.DefaultConfig())
	_ = level.Debug(logger).Log("stdconsul", "NewClient", "consulAddr", os.Getenv(stdconsul.HTTPAddrEnvName), "consulToken", os.Getenv(stdconsul.HTTPTokenEnvName))
	if err != nil {
		_ = level.Error(logger).Log("stdconsul", "NewClient", "err", err.Error())
		return errors.Wrap(err, "failed to create consul client")
	}
	if stdClient != nil {
		consulLeader, consulErr := stdClient.Status().Leader()
		if consulErr == nil {
			consulClient = consul.NewClient(stdClient)
		}
		_ = level.Info(logger).Log("stdconsul", "Leader", "consulLeader", consulLeader, "consulErr", consulErr)
	}

	apiSvc, err = services.NewApi(ctx, logger, traceId, serverDebug, tracer, &services.Config{
		Namespace: namespace, ServiceName: serverName,
		WechatClientOptions: func() []wechat.CreationOption {
			if wechatOfficialAppID == "" || wechatOfficialAppSecret == "" {
				return nil
			}
			return []wechat.CreationOption{
				wechat.WithAppID(wechatOfficialAppID),
				wechat.WithAppSecret(wechatOfficialAppSecret),
				wechat.WithToken(wechatCallbackToken),   // 用于服务器验证和消息签名
				wechat.WithAESKey(wechatCallbackAESKey), // 用于消息加解密（安全模式）
				wechat.WithLogger(logger),
				wechat.WithTraceId(traceId),
			}
		}(),
		// Email service configuration
		EmailClientOptions: func() []email.CreationOption {
			if serviceEmailHost == "" || serviceEmailUsername == "" {
				_ = level.Warn(logger).Log("msg", "Email service not configured, skipping initialization")
				return nil
			}
			_ = level.Info(logger).Log("msg", "Email service configured", "host", serviceEmailHost, "port", serviceEmailPort)
			return []email.CreationOption{
				email.WithHost(serviceEmailHost),
				email.WithPort(serviceEmailPort),
				email.WithUsername(serviceEmailUsername),
				email.WithPassword(serviceEmailPassword),
				email.WithSSL(serviceEmailSSL),
				email.WithFromName(serviceEmailFromName),
			}
		}(),
	}, rdb, clientOpts)
	if err != nil {
		return errors.Wrap(err, "initialize external services")
	}

	return nil
}

func validateWechatStartupConfig() error {
	for name, value := range map[string]string{
		"WECHAT_OFFICIAL_APP_ID":     wechatOfficialAppID,
		"WECHAT_OFFICIAL_APP_SECRET": wechatOfficialAppSecret,
		"WECHAT_CALLBACK_TOKEN":      wechatCallbackToken,
		"WECHAT_CALLBACK_AES_KEY":    wechatCallbackAESKey,
	} {
		if value != strings.TrimSpace(value) {
			return errors.Errorf("%s 不能包含首尾空白字符", name)
		}
	}
	appIDConfigured := strings.TrimSpace(wechatOfficialAppID) != ""
	secretConfigured := strings.TrimSpace(wechatOfficialAppSecret) != ""
	if appIDConfigured != secretConfigured {
		return errors.New("微信公众号 AppID 和 AppSecret 必须同时配置")
	}
	if !wechatLLMEnabled {
		return nil
	}
	for name, value := range map[string]string{
		"WECHAT_LLM_BASE_URL": wechatLLMBaseURL,
		"WECHAT_LLM_API_KEY":  wechatLLMAPIKey,
		"WECHAT_LLM_MODEL":    wechatLLMModelName,
	} {
		if value != strings.TrimSpace(value) {
			return errors.Errorf("%s 不能包含首尾空白字符", name)
		}
	}
	if !appIDConfigured {
		return errors.New("启用微信公众号 LLM 时必须配置 AppID 和 AppSecret")
	}
	if strings.TrimSpace(wechatCallbackToken) == "" {
		return errors.New("启用微信公众号 LLM 时必须配置回调 Token")
	}
	if strings.TrimSpace(wechatLLMBaseURL) == "" || strings.TrimSpace(wechatLLMAPIKey) == "" || strings.TrimSpace(wechatLLMModelName) == "" {
		return errors.New("启用微信公众号 LLM 时必须完整配置 Base URL、API Key 和模型")
	}
	if wechatLLMTimeoutMS < 1 || wechatLLMTimeoutMS > 4000 {
		return errors.New("WECHAT_LLM_TIMEOUT_MS 必须在 1 到 4000 之间")
	}
	return nil
}

func Run() {
	webPath = envString("WEB_PATH", DefaultWebPath)

	if err = rootCmd.Execute(); err != nil {
		fmt.Println("rootCmd.Execute", err.Error())
		os.Exit(-1)
	}
}

func envString(env, fallback string) string {
	e, _ := os.LookupEnv(env)
	if e == "" {
		return fallback
	}
	return e
}

// envBool [TEMPORARY] parses boolean environment variable
func envBool(env string, fallback bool) bool {
	e, ok := os.LookupEnv(env)
	if !ok || e == "" {
		return fallback
	}
	return strings.EqualFold(e, "true") || e == "1"
}

// envInt parses integer environment variable
func envInt(env string, fallback int) int {
	e, ok := os.LookupEnv(env)
	if !ok || e == "" {
		return fallback
	}
	var val int
	if _, err := fmt.Sscanf(e, "%d", &val); err != nil {
		return fallback
	}
	return val
}

func getStringDefault(value, defaultValue string) string {
	if strings.EqualFold(value, "") {
		return defaultValue
	}
	return value
}

func addFlags(rootCmd *cobra.Command) {
	flag.CommandLine.VisitAll(func(gf *flag.Flag) {
		rootCmd.PersistentFlags().AddGoFlag(gf)
	})
}

// 如果传入了配置文件说明走配置文件否则使用环境变量
func initConfigFile(configPath string) {
	if strings.EqualFold(configPath, "") {
		_ = level.Debug(logger).Log("config", "usage", "Environment", "环境变量")
		return
	}
	_ = level.Debug(logger).Log("config", "usage", "configPath", configPath)
	//cfg, err = config.NewConfig(configPath)
	//if err != nil {
	//	_ = level.Error(logger).Log("config", "NewConfig", "err", err.Error())
	//	panic(err)
	//}
	//
	//// [database]
	//dbDrive = getStringDefault(cfg.GetString("database", "drive"), dbDrive)
}

func closeConnection(ctx context.Context) {
	if db != nil {
		_ = level.Info(logger).Log("db", "close", "err", db.Close())
	}
	if rdb != nil {
		_ = level.Info(logger).Log("rdb", "close", "err", rdb.Close())
	}
}

func renderTable(header []string, data [][]string) {
	// 创建一个新的表格
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(header) // 设置表头

	// 设置表格属性
	table.SetBorder(true) // 设置表格没有边框
	table.SetCenterSeparator("|")
	table.SetAlignment(tablewriter.ALIGN_LEFT) // 设置对齐方式

	// 向表格中添加数据
	for _, v := range data {
		table.Append(v)
	}

	// 渲染表格
	table.Render()
}

// parseDSN 解析并处理包含特殊字符的DSN字符串
func parseDSN(dsn string) (string, error) {
	// 找到第一个 '@' 符号的位置
	atIndex := strings.LastIndex(dsn, "@")
	if atIndex == -1 {
		return "", fmt.Errorf("invalid DSN: missing '@'")
	}

	// 分离出用户信息和数据库信息
	userInfo := dsn[:atIndex]
	dbInfo := dsn[atIndex+1:]

	// 找到第一个 ':' 符号的位置
	colonIndex := strings.Index(userInfo, ":")
	if colonIndex == -1 {
		return "", fmt.Errorf("invalid DSN: missing ':' in user info")
	}

	// 分离出用户名和密码
	username := userInfo[:colonIndex]
	password := userInfo[colonIndex+1:]

	// 对密码进行URL编码
	encodedPassword := url.QueryEscape(password)

	// 重新构建DSN字符串
	parsedDSN := fmt.Sprintf("%s:%s@%s", username, encodedPassword, dbInfo)
	return parsedDSN, nil
}
