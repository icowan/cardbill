package service

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-kit/kit/endpoint"
	"github.com/go-kit/kit/sd/consul"
	"github.com/go-kit/kit/tracing/opentracing"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/oklog/oklog/pkg/group"
	stdopentracing "github.com/opentracing/opentracing-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/cobra"
	"golang.org/x/time/rate"

	"github.com/icowan/cardbill/internal/cronjob"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/logging"
	"github.com/icowan/cardbill/internal/middleware"
	"github.com/icowan/cardbill/internal/pkg/auth"
	"github.com/icowan/cardbill/internal/pkg/wechatcallback"
	"github.com/icowan/cardbill/internal/services/email"
	"github.com/icowan/cardbill/internal/services/wechatllm"
)

var (
	server *http.Server

	tracer stdopentracing.Tracer

	opts []kithttp.ServerOption

	WebFs embed.FS

	startCmd = &cobra.Command{
		Use:   "start-api",
		Short: "启动http服务",
		Example: `## 启动命令
cardbill start-api -p :8080
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			logger = log.With(logger, "api", "http")
			return startHttpServer(cmd.Context())
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := prepare(cmd.Context()); err != nil {
				_ = level.Error(logger).Log("cmd", "start.PreRunE", "err", err.Error())
				return err
			}
			localAddr = getLocalAddr()
			return nil
		},
	}

	consulClient consul.Client

	// Email Worker 配置
	enableEmailWorker     bool
	emailWorkerIntervalMs int
)

func init() {
	startCmd.PersistentFlags().StringVarP(&httpAddr, "http.port", "p", envString("HTTP_PORT", DefaultHttpPort), "服务启动的http端口")
	startCmd.PersistentFlags().BoolVar(&webEmbed, "web.embed", true, "是否使用embed.FS")
	startCmd.PersistentFlags().StringVar(&serverDomain, "server.domain", envString("SERVER_DOMAIN", fmt.Sprintf("http://localhost%s", httpAddr)), "启动服务的域名")
	// [cors]
	startCmd.PersistentFlags().BoolVar(&enableCORS, "cors.enable", DefaultEnableCORS, "是否开启跨域访问")

	// [pprof]
	_pprofEnable, _ := strconv.ParseBool(envString("PPROF_ENABLE", "false"))
	startCmd.PersistentFlags().StringVar(&pprofAddr, "pprof.addr", envString("PPROF_ADDR", ":6060"), "pprof服务地址")
	startCmd.PersistentFlags().BoolVar(&enablePprof, "pprof.enable", _pprofEnable, "是否启用pprof服务")

	// [email-worker] 邮件发送 Worker
	_emailWorkerEnable, _ := strconv.ParseBool(envString("EMAIL_WORKER_ENABLE", "false"))
	startCmd.PersistentFlags().BoolVar(&enableEmailWorker, "email-worker", _emailWorkerEnable, "是否启用邮件发送 Worker")
	startCmd.PersistentFlags().IntVar(&emailWorkerIntervalMs, "email-worker-interval", envInt("EMAIL_WORKER_INTERVAL_MS", 180000), "邮件发送间隔（毫秒，默认 180000 即 3 分钟）")
}

func startHttpServer(ctx context.Context) error {
	if logger != nil {
	}

	if tracer != nil {
	}

	apiGroup := &group.Group{}

	if err := initHttpHandler(ctx, apiGroup); err != nil {
		return err
	}
	initHandlerWatch(ctx, apiGroup)
	initPprofHandler(ctx, apiGroup)
	initEmailWorker(ctx, apiGroup)
	initCancelInterrupt(ctx, apiGroup)

	if cronJobAuto {
		autoCronjobHandler(ctx, apiGroup)
	}

	_ = level.Error(logger).Log("server exit", apiGroup.Run())
	return nil
}

func accessControl(h http.Handler, logger log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		beginTime := fmt.Sprintf("%d", time.Now().UnixNano()/1e6)
		for key, val := range corsHeaders {
			w.Header().Set(key, val)
		}
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Connection", "keep-alive")
		// header 接收到请求开始时间 用于计算请求耗时
		w.Header().Set("X-Request-Start", beginTime)

		ctx := kithttp.PopulateRequestContext(r.Context(), r)
		var traceID string
		if tracer != nil && r.URL.Path != "/metrics" && r.URL.Path != "/health" && r.URL.Path != "/" {
			ctx = opentracing.HTTPToContext(tracer, "HTTPToContext", logger)(ctx, r)
			ctx = middleware.TracingServerBefore(tracer)(ctx, r)
			traceID, _ = ctx.Value("traceId").(string)
			ctx = context.WithValue(ctx, "X-Request-Start", beginTime)
		}
		// tracer 未配置时，生成 UUID 作为 traceId，确保日志可追踪
		if traceID == "" {
			traceID = uuid.New().String()
			ctx = context.WithValue(ctx, "traceId", traceID)
		}
		r = r.WithContext(ctx)

		if r.Method == "OPTIONS" {
			return
		}
		_ = level.Info(logger).Log("remote-addr", r.RemoteAddr, "X-Forwarded-For", r.Header.Get("X-Forwarded-For"), "uri", r.RequestURI, "method", r.Method, "length", r.ContentLength, "traceId", traceID)

		h.ServeHTTP(w, r)
	})
}

func initHttpHandler(ctx context.Context, g *group.Group) error {
	httpLogger := log.With(logger, "component", "http")

	requestFunc := []kithttp.RequestFunc{
		kithttp.PopulateRequestContext,
		func(ctx context.Context, request *http.Request) context.Context {
			authToken := request.Header.Get("Authorization")
			xToken := request.Header.Get("X-Token")
			tenantID := request.Header.Get("X-Tenant-Id")

			// 如果 Authorization 和 X-Token 都为空，尝试从 URL 查询参数获取 X-Token
			if authToken == "" && xToken == "" {
				xToken = request.URL.Query().Get("X-Token")
			}

			// 优先使用 Authorization，如果为空，则使用 X-Token
			token := authToken
			if authToken == "" {
				token = xToken
			}

			// 如果 X-Tenant-Id 为空，尝试从 URL 查询参数获取
			if tenantID == "" {
				tenantID = request.URL.Query().Get("X-Tenant-Id")
			}

			// 处理 Bearer 前缀
			if strings.HasPrefix(token, "Bearer ") {
				token = strings.TrimPrefix(token, "Bearer ")
			}

			// 尝试从其他 header 获取 token
			if token == "" {
				token = request.Header.Get("x-api-key")
			}
			if token == "" {
				token = request.Header.Get("x-goog-api-key")
			}

			// 更新请求头和上下文
			request.Header.Set("Authorization", token)
			ctx = context.WithValue(ctx, kithttp.ContextKeyRequestAuthorization, token)
			ctx = context.WithValue(ctx, middleware.ContextKeyPublicTenantId, tenantID)
			return ctx
		},
	}

	serverResponseFunc := []kithttp.ServerResponseFunc{
		func(ctx context.Context, writer http.ResponseWriter) context.Context {
			_traceId, _ := ctx.Value("traceId").(string)
			writer.Header().Set("X-Response-End", fmt.Sprintf("%d", time.Now().UnixNano()/1e6))
			if beginTime, ok := ctx.Value("X-Request-Start").(string); ok {
				_time, _ := strconv.Atoi(beginTime)
				writer.Header().Set("X-Response-Time", time.Since(time.UnixMilli(int64(_time))).String())
			}
			return kithttp.SetResponseHeader(logging.TraceId, _traceId)(ctx, writer)
		},
	}

	opts = []kithttp.ServerOption{
		kithttp.ServerErrorEncoder(encode.JsonError),
		kithttp.ServerErrorHandler(logging.NewLogErrorHandler(level.Error(logger), apiSvc)),
		kithttp.ServerBefore(requestFunc...),
		kithttp.ServerAfter(serverResponseFunc...),
	}
	callbackOpts := []kithttp.ServerOption{
		kithttp.ServerErrorEncoder(encode.JsonError),
		kithttp.ServerErrorHandler(logging.NewLogErrorHandler(level.Error(logger), apiSvc)),
		kithttp.ServerAfter(serverResponseFunc...),
	}

	if serverDebug {
		opts = append(opts, kithttp.ServerBefore(func(ctx context.Context, request *http.Request) context.Context {
			debugRequest := request.Clone(ctx)
			debugRequest.Header = request.Header.Clone()
			debugRequest.Header.Del("Authorization")
			debugRequest.Header.Del("X-API-Key")
			debugRequest.Header.Del("X-Goog-API-Key")
			dump, _ := httputil.DumpRequest(debugRequest, false)
			fmt.Println(string(dump))
			return ctx
		}))
	}

	ems := []endpoint.Middleware{
		middleware.TracingMiddleware(tracer),                                                      // 2
		middleware.TokenBucketLimitter(rate.NewLimiter(rate.Every(time.Second*1), rateBucketNum)), // 1
	}

	authEms := []endpoint.Middleware{
		//middleware.AuditMiddleware(logger, store),
		middleware.CheckTenantMiddlewareWithRedis(logger, store, tracer, rdb),
		middleware.CheckAuthMiddleware(logger, tracer),
	}
	authEms = append(authEms, ems...)

	r := mux.NewRouter()

	// 对外metrics
	prometheus.MustRegister()
	r.Handle("/metrics", promhttp.Handler())

	// 心跳检测
	r.HandleFunc("/health", func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte("ok"))
	})

	// 文件存储
	r.PathPrefix("/storage/").Handler(http.StripPrefix("/storage/", http.FileServer(http.Dir(serverStoragePath))))

	// ========== Auth Service ==========
	// 创建 LDAP 配置
	var ldapConfig *auth.LDAPConfig
	if ldapHost != "" {
		ldapConfig = &auth.LDAPConfig{
			Host:         ldapHost,
			Port:         389, // 默认端口
			BaseDN:       ldapBaseDN,
			BindUser:     ldapBindUser,
			BindPassword: ldapBindPass,
			Attributes:   auth.ParseAttributes(ldapUserAttr),
			UseSSL:       false,
		}
		_ = level.Info(logger).Log("msg", "LDAP配置已加载", "host", ldapHost, "baseDN", ldapBaseDN)
	}

	// 创建 Auth Service
	authSvc := auth.NewService(
		auth.WithLogger(logger),
		auth.WithTraceIdKey(traceId),
		auth.WithAuthRepo(store.Auth()),
		auth.WithRedisClient(rdb),
		auth.WithLDAPConfig(ldapConfig),
	)
	// 添加装饰器
	if tracer != nil {
		authSvc = auth.NewTracing(tracer)(authSvc)
	}
	authSvc = auth.NewLogging(logger, traceId)(authSvc)

	// 注册 Auth 路由
	r.PathPrefix("/api/v1/auth").Handler(
		http.StripPrefix("/api/v1/auth", auth.MakeHTTPHandler(authSvc, ems, opts)),
	)

	// 推广短链接重定向：/r/{code} → {shareBaseURL}?ref={code}
	// 微信聊天中 query string 可能被截断，用路径式 URL 规避
	if referralShareBaseURL != "" {
		r.HandleFunc("/r/{code}", func(w http.ResponseWriter, req *http.Request) {
			code := mux.Vars(req)["code"]
			target := fmt.Sprintf("%s?ref=%s", referralShareBaseURL, code)
			http.Redirect(w, req, target, http.StatusFound)
		}).Methods("GET")
	}

	callbackSvc, err := newWechatCallbackService()
	if err != nil {
		return err
	}
	if callbackSvc != nil {
		callbackHandler := wechatcallback.MakeHTTPHandler(
			callbackSvc,
			wechatcallback.MakeEndpoints(callbackSvc, nil),
			callbackOpts,
		)
		r.Handle(
			"/api/wechat/callback",
			http.StripPrefix("/api/wechat", callbackHandler),
		)
	}

	// web页面
	if webEmbed {
		fe, fsErr := fs.Sub(WebFs, DefaultWebPath)
		if fsErr != nil {
			_ = level.Error(logger).Log("FailedToSubPath", "web", "err", fsErr.Error())
		}
		r.PathPrefix("/").Handler(http.FileServer(http.FS(fe)))
	} else {
		r.PathPrefix("/").Handler(http.FileServer(http.Dir(webPath)))
	}

	if enableCORS {

	}

	http.Handle("/", accessControl(r, httpLogger))

	g.Add(func() error {
		server = &http.Server{
			Addr:    httpAddr,
			Handler: http.DefaultServeMux,
		}
		_ = level.Info(httpLogger).Log("transport", "HTTP", "addr", httpAddr)
		return server.ListenAndServe()
	}, func(e error) {
		// 优雅关闭 HTTP 服务器
		shutdownCtx, shutdownCancel := context.WithTimeout(ctx, time.Minute*2)
		defer shutdownCancel()
		_ = level.Warn(logger).Log("msg", "Shutting down http server")
		if server != nil {
			if err := server.Shutdown(shutdownCtx); err != nil {
				_ = level.Warn(logger).Log("msg", "Error during server shutdown", "err", err)
			}
		}
		closeConnection(ctx)
		_ = level.Warn(logger).Log("msg", "http server shutdown")
		_ = level.Error(httpLogger).Log("transport", "HTTP", "httpListener.Close", "http", "err", e)
		os.Exit(1)
	})
	return nil
}

func newWechatCallbackService() (wechatcallback.Service, error) {
	if strings.TrimSpace(wechatCallbackToken) == "" {
		return nil, nil
	}
	if strings.TrimSpace(wechatOfficialAppID) == "" && strings.TrimSpace(wechatOfficialAppSecret) == "" {
		return nil, nil
	}
	if apiSvc == nil || apiSvc.Wechat() == nil {
		return nil, fmt.Errorf("wechat callback requires an initialized wechat service")
	}

	var llmHandler wechatcallback.LLMHandler
	if wechatLLMEnabled {
		var err error
		llmHandler, err = wechatllm.New(
			wechatllm.WithLogger(logger),
			wechatllm.WithTraceIdKey(traceId),
			wechatllm.WithRepository(store),
			wechatllm.WithBaseURL(wechatLLMBaseURL),
			wechatllm.WithAPIKey(wechatLLMAPIKey),
			wechatllm.WithModelName(wechatLLMModelName),
			wechatllm.WithTimeout(time.Duration(wechatLLMTimeoutMS)*time.Millisecond),
			wechatllm.WithClientOptions(clientOpts...),
		)
		if err != nil {
			return nil, err
		}
		if tracer != nil {
			llmHandler = wechatllm.NewTracing(tracer)(llmHandler)
		}
		llmHandler = wechatllm.NewLogging(logger, traceId)(llmHandler)
	}

	callbackSvc, err := wechatcallback.New(
		wechatcallback.WithLogger(logger),
		wechatcallback.WithTraceId(traceId),
		wechatcallback.WithRepository(store),
		wechatcallback.WithRedisClient(rdb),
		wechatcallback.WithWechatService(apiSvc.Wechat()),
		wechatcallback.WithAppID(wechatOfficialAppID),
		wechatcallback.WithCallbackToken(wechatCallbackToken),
		wechatcallback.WithAESKey(wechatCallbackAESKey),
		wechatcallback.WithShareBaseURL(referralShareBaseURL),
		wechatcallback.WithLLMHandler(llmHandler),
	)
	if err != nil {
		return nil, err
	}
	if tracer != nil {
		callbackSvc = wechatcallback.NewTracing(tracer)(callbackSvc)
	}
	callbackSvc = wechatcallback.NewLogging(logger, traceId)(callbackSvc)
	return callbackSvc, nil
}

func initHandlerWatch(ctx context.Context, g *group.Group) {
	//g.Add(func() error {
	//	return audioSvc.WatchAudioTranscription(ctx)
	//}, func(e error) {
	//	_ = level.Warn(logger).Log("msg", "chat worker watch error", "err", e)
	//})
}

func initCancelInterrupt(ctx context.Context, g *group.Group) {
	cancelInterrupt := make(chan struct{})
	g.Add(func() error {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		select {
		case sig := <-c:
			if err != nil {
				_ = level.Error(logger).Log("signal", sig, "err", err.Error())
				return err
			}
			return fmt.Errorf("received signal %s", sig)
		case <-cancelInterrupt:
			return nil
		}
	}, func(err error) {
		close(cancelInterrupt)
	})
}

func autoCronjobHandler(ctx context.Context, g *group.Group) {
	manager := cronjob.NewManager(
		cronjob.WithLogger(logger),
		cronjob.WithTraceId(traceId),
		cronjob.WithRepository(store),
	)
	g.Add(func() error {
		if err := manager.Init(ctx); err != nil {
			return err
		}
		manager.Start()
		<-ctx.Done()
		return ctx.Err()
	}, func(err2 error) {
		manager.Stop()
		if err2 != nil {
			_ = level.Warn(logger).Log("msg", "cron manager stopped", "err", err2)
		}
	})
}

func initEmailWorker(ctx context.Context, g *group.Group) {
	// 检查是否启用
	if !enableEmailWorker {
		return
	}

	// 检查必要依赖
	if rdb == nil {
		_ = level.Warn(logger).Log("msg", "Redis 未配置，Email Worker 不启动")
		return
	}

	if serviceEmailHost == "" || serviceEmailUsername == "" {
		_ = level.Warn(logger).Log("msg", "邮件服务未配置，Email Worker 不启动")
		return
	}

	// 创建邮件发送服务
	emailSvc := email.New(
		email.WithHost(serviceEmailHost),
		email.WithPort(serviceEmailPort),
		email.WithUsername(serviceEmailUsername),
		email.WithPassword(serviceEmailPassword),
		email.WithSSL(serviceEmailSSL),
		email.WithFromName(serviceEmailFromName),
	)

	// 计算发送间隔
	interval := time.Duration(emailWorkerIntervalMs) * time.Millisecond

	// 创建 Email Worker
	emailWorker := email.NewWorker(
		email.WithWorkerLogger(logger),
		email.WithWorkerTraceIdKey(traceId),
		email.WithWorkerRedis(rdb),
		email.WithWorkerRepository(store),
		email.WithWorkerEmail(emailSvc),
		email.WithWorkerInterval(interval),
	)

	_ = level.Info(logger).Log("msg", "Email Worker 启动", "interval", interval)

	g.Add(func() error {
		return emailWorker.Start(ctx)
	}, func(err error) {
		if err != nil {
			_ = level.Warn(logger).Log("msg", "Email Worker error", "err", err)
		}
		_ = emailWorker.Stop()
	})
}

var localAddr string

func getLocalAddr() string {
	if localAddr != "" {
		return localAddr
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for _, address := range addrs {
		// 检查ip地址判断是否回环地址
		if ipNet, ok := address.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				localAddr = ipNet.IP.String()
				return localAddr
			}
		}
	}

	return ""
}

// ServerTransport 是一个自定义的 http.RoundTripper，用于输出调试信息
type ServerTransport struct {
	Transport http.RoundTripper
	before    []kithttp.RequestFunc
	after     []kithttp.ClientResponseFunc
	debug     bool
	Proxy     func(*http.Request) (*url.URL, error)
}

// RoundTrip 实现 http.RoundTripper 接口
func (t *ServerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	for _, option := range t.before {
		ctx = option(ctx, req)
	}
	req = req.WithContext(ctx)

	// 使用嵌套的 Transport 执行请求
	resp, err := t.Transport.RoundTrip(req)
	if err != nil {
		_ = level.Error(logger).Log("msg", "transport error", "err", err.Error())
		return nil, err
	}

	for _, f := range t.after {
		ctx = f(ctx, resp)
	}

	return resp, nil
}
