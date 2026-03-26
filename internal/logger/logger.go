package logger

import (
	"context"
	"os"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type ctxKey string

const TraceIDKey ctxKey = "traceId"

var L *zap.Logger

func Init() {
	var syncers []zapcore.WriteSyncer
	// 日志文件滚动
	lumberJackLogger := &lumberjack.Logger{
		Filename:   "log/app.log", // 日志文件路径
		MaxSize:    128,           // MB
		MaxBackups: 5,             // 保留旧文件数量
		MaxAge:     30,            // 天
		Compress:   true,          // 压缩旧文件
	}

	if viper.GetString("log.filename") != "" {
		syncers = append(syncers, zapcore.AddSync(lumberJackLogger))
	}

	if viper.GetBool("log.console") {
		syncers = append(syncers, zapcore.AddSync(zapcore.Lock(os.Stdout)))
	}

	// zapcore 写入器
	writeSyncer := zapcore.NewMultiWriteSyncer(syncers...)

	// Encoder 配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder, // 彩色输出控制台
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig), // 非 JSON
		writeSyncer,
		zapcore.Level(viper.GetInt("log.level")), // 日志级别
	)

	L = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
}

func Ctx(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return L
	}

	if traceID, ok := ctx.Value(TraceIDKey).(string); ok && traceID != "" {
		return L.With(zap.String("traceId", traceID))
	}

	return L
}

func Enabled(logLevel zapcore.Level) bool {
	return L.Core().Enabled(logLevel)
}

func WithTrace(traceID string) *zap.Logger {
	if traceID == "" {
		return L
	}
	return L.With(zap.String("traceId", traceID))
}

// Debug
func Debugf(msg string, fields ...interface{}) {
	L.Sugar().Debugf(msg, fields...)
}

// Info 输出信息日志
func Infof(msg string, fields ...interface{}) {
	L.Sugar().Infof(msg, fields...)
}

// Warn 输出警告日志
func Warnf(msg string, fields ...interface{}) {
	L.Sugar().Warnf(msg, fields...)
}

// Error 输出错误日志
func Errorf(msg string, fields ...interface{}) {
	L.Sugar().Errorf(msg, fields...)
}

// Error 输出错误日志
func Fatalf(msg string, fields ...interface{}) {
	L.Sugar().Fatalf(msg, fields...)
}

func DebugfCtx(ctx context.Context, msg string, fields ...interface{}) {
	Ctx(ctx).Sugar().Debugf(msg, fields...)
}

func InfofCtx(ctx context.Context, msg string, fields ...interface{}) {
	Ctx(ctx).Sugar().Infof(msg, fields...)
}

func WarnfCtx(ctx context.Context, msg string, fields ...interface{}) {
	Ctx(ctx).Sugar().Warnf(msg, fields...)
}

func ErrorfCtx(ctx context.Context, msg string, fields ...interface{}) {
	Ctx(ctx).Sugar().Errorf(msg, fields...)
}

func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}
