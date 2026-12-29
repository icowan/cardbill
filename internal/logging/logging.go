package logging

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm/utils"

	"github.com/go-kit/kit/transport"
	kitlog "github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/go-kit/log/term"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	gormlogger "gorm.io/gorm/logger"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/services"
)

const (
	TraceId = "traceId"
)

// LogErrorHandler is a transport error handler implementation which logs an error.
type LogErrorHandler struct {
	logger kitlog.Logger
	apiSvc services.Service
}

func (l *LogErrorHandler) Handle(ctx context.Context, err error) {
	var errDefined bool
	for k := range encode.ResponseMessage {
		if strings.Contains(err.Error(), k.Error().Error()) {
			errDefined = true
			break
		}
	}

	defer func() {
		_ = l.logger.Log("traceId", ctx.Value(TraceId), "logErrorHandler", "Handle", "errDefined", errDefined, "err", err.Error())
	}()

	if !errDefined {
		content := err.Error()
		content += "\nTraceId: "
		_traceId, _ := ctx.Value(TraceId).(string)
		content += _traceId
		log.Println(fmt.Sprintf("err: %s", content))
	}
}

func NewLogErrorHandler(logger kitlog.Logger, apiSvc services.Service) transport.ErrorHandler {
	return &LogErrorHandler{
		logger: logger,
		apiSvc: apiSvc,
	}
}

func SetLogging(logger kitlog.Logger, logPath, logFileName, legLevel, serviceName, logDrive string) kitlog.Logger {
	if !strings.EqualFold(logDrive, "") && strings.EqualFold("syslog", strings.ToLower(logDrive)) {
		// TODO: windows 不支持syslog 暂时先去掉
		return kitlog.With(syslogLogger(legLevel, serviceName), "caller", kitlog.DefaultCaller)
		//return term.NewLogger(os.Stdout, kitlog.NewLogfmtLogger, colorFunc())
	}

	if !strings.EqualFold(logPath, "") {
		// default log
		logger = kitlog.WithPrefix(defaultLogger(fmt.Sprintf("%s/%s", logPath, logFileName)), "ts", kitlog.TimestampFormat(func() time.Time {
			return time.Now()
		}, time.RFC3339))
	} else {
		//logger = kitlog.NewLogfmtLogger(kitlog.StdlibWriter{})
		logger = term.NewLogger(os.Stdout, kitlog.NewLogfmtLogger, colorFunc())
		logger = kitlog.WithPrefix(logger, "ts", kitlog.TimestampFormat(func() time.Time {
			return time.Now()
		}, time.RFC3339))
	}
	return kitlog.With(level.NewFilter(logger, logLevel(legLevel)), "caller", kitlog.DefaultCaller)
}

func logLevel(logLevel string) (opt level.Option) {
	switch logLevel {
	case "warn":
		opt = level.AllowWarn()
	case "error":
		opt = level.AllowError()
	case "debug":
		opt = level.AllowDebug()
	case "info":
		opt = level.AllowInfo()
	case "all":
		opt = level.AllowAll()
	default:
		opt = level.AllowNone()
	}

	return
}

func defaultLogger(filePath string) kitlog.Logger {
	linkFile, err := filepath.Abs(filePath)
	if err != nil {
		log.Fatal(err)
		return nil
	}

	writer, err := rotatelogs.New(
		linkFile+"-%Y-%m-%d",
		rotatelogs.WithLinkName(linkFile),         // 生成软链，指向最新日志文件
		rotatelogs.WithMaxAge(time.Hour*24*365),   // 文件最大保存时间
		rotatelogs.WithRotationTime(time.Hour*24), // 日志切割时间间隔
	)

	if err != nil {
		log.Fatal(err)
		return nil
	}

	return kitlog.NewLogfmtLogger(writer)
}

func colorFunc() func(keyvals ...interface{}) term.FgBgColor {
	return func(keyvals ...interface{}) term.FgBgColor {
		for i := 0; i < len(keyvals)-1; i += 2 {
			if keyvals[i] != "level" {
				continue
			}
			val := fmt.Sprintf("%v", keyvals[i+1])
			switch val {
			case "debug":
				return term.FgBgColor{Fg: term.DarkGray}
			case "info":
				return term.FgBgColor{Fg: term.Blue}
			case "warn":
				return term.FgBgColor{Fg: term.Yellow}
			case "error":
				return term.FgBgColor{Fg: term.Red}
			case "crit":
				return term.FgBgColor{Fg: term.Gray, Bg: term.DarkRed}
			default:
				return term.FgBgColor{}
			}
		}
		return term.FgBgColor{}
	}
}

type gormLogger struct {
	logger                              gormlogger.Interface
	_logger                             kitlog.Logger
	infoStr, warnStr, errStr            string
	traceStr, traceErrStr, traceWarnStr string
	logLevel                            string
}

func (l *gormLogger) LogMode(l2 gormlogger.LogLevel) gormlogger.Interface {
	newlogger := *l
	return &newlogger
}

// Info print info
func (l *gormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	_ = level.Info(l._logger).Log(TraceId, ctx.Value(TraceId), "trace", fmt.Sprintf(l.traceStr, data...))

}

// Warn print warn messages
func (l *gormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	_ = level.Warn(l._logger).Log(TraceId, ctx.Value(TraceId), "trace", fmt.Sprintf(l.traceStr, data...))
}

// Error print error messages
func (l *gormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	_ = level.Error(l._logger).Log(TraceId, ctx.Value(TraceId), "trace", fmt.Sprintf(l.traceStr, data...))
}

// Trace print sql message
//
//nolint:cyclop
func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	logger := level.Debug(l._logger)
	switch l.logLevel {
	case "debug":
		logger = level.Debug(l._logger)
	case "warn":
		logger = level.Warn(l._logger)
	case "error":
		logger = level.Error(l._logger)
	case "info":
		logger = level.Info(l._logger)
	}
	_ = logger.Log(TraceId, ctx.Value(TraceId), "trace", fmt.Sprintf(l.traceStr, utils.FileWithLineNum(), float64(elapsed.Nanoseconds())/1e6, rows, sql))
}

func NewGromLogger(logger kitlog.Logger, lv string) gormlogger.Interface {
	var (
		infoStr      = "%s [info] "
		warnStr      = "%s [warn] "
		errStr       = "%s [error] "
		traceStr     = "%s [%.3fms] [rows:%v] %s"
		traceWarnStr = "%s %s [%.3fms] [rows:%v] %s"
		traceErrStr  = "%s %s [%.3fms] [rows:%v] %s"
	)

	return &gormLogger{
		_logger:      logger,
		infoStr:      infoStr,
		warnStr:      warnStr,
		errStr:       errStr,
		traceStr:     traceStr,
		traceWarnStr: traceWarnStr,
		traceErrStr:  traceErrStr,
		logLevel:     lv,
	}
}

type gormWriter struct {
	logger kitlog.Logger
	level  string
}

func (g *gormWriter) Printf(s string, i ...interface{}) {
	logger := level.Debug(g.logger)
	if strings.Contains(s, "[error]") {
		logger = level.Error(g.logger)
	} else if strings.Contains(s, "[warn]") {
		logger = level.Warn(g.logger)
	} else if strings.Contains(s, "[info]") {
		logger = level.Warn(g.logger)
	}
	if len(i)%2 == 0 {
		_ = logger.Log("took", i[1], "rows", i[2], "sql", i[3])
	} else {
		_ = logger.Log("slow", i[2], "took", i[2], "rows", i[3], "sql", i[4])
	}
}

func NewGormWriter(logger kitlog.Logger) gormlogger.Writer {
	logger = kitlog.With(logger, "gorm", "log")
	return &gormWriter{logger: logger}
}

func NewGormLogging(logger kitlog.Logger, logLevel string) gormlogger.Interface {
	gormLogLevel := gormlogger.Info
	switch logLevel {
	case "info":
		gormLogLevel = gormlogger.Info
	case "warn":
		gormLogLevel = gormlogger.Warn
	case "error":
		gormLogLevel = gormlogger.Error
	}
	return gormlogger.New(NewGormWriter(kitlog.With(logger, "gorm", "logging")), gormlogger.Config{
		SlowThreshold:             500 * time.Millisecond,
		Colorful:                  false,
		IgnoreRecordNotFoundError: false,
		LogLevel:                  gormLogLevel,
	})
}
