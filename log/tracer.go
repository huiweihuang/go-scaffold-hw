package log

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/huiweihuang/go-scaffold-hw/server"
	trace_sdk "github.com/huiweihuang/go-trace-sdk-hw"
	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/trace"
)

type ITraceLogHook interface {
	logrus.Hook
	TraceID(context.Context) string
}

func InitTrace(srv server.Config, cfg Config) error {
	if cfg.Output != "stdout" && cfg.Output != "stderr" && !strings.HasSuffix(cfg.Output, ".trace") {
		cfg.Output += ""
	}
	return trace_sdk.StartGlobal(trace_sdk.Config{
		ServiceNamespace: srv.Namespace,
		ServiceName:      srv.Name,
		ServiceVersion:   srv.Version,
		Environment:      srv.Env,
		TraceOutput:      cfg.Output,
		Rotate:           cfg.Rotate,
		MaxAge:           cfg.MaxAge,
		RotationTime:     cfg.RotationTime,
	})
}

func ShutDownTrace(ctx context.Context) error {
	return trace_sdk.ShutdownGlobal(ctx)
}

func NewTraceHook() ITraceLogHook {
	return traceLogHook{}
}

type traceLogHook struct {
}

func (traceLogHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h traceLogHook) Fire(entry *logrus.Entry) error {
	if entry.Context != nil {
		entry.Data["traceID"] = h.TraceID(entry.Context)
		entry.Data["spanID"] = h.SpanID(entry.Context)
	}
	//处理打印上一层文件名和行号
	if _, _, _, ok := runtime.Caller(0); ok {
		entry.Caller = getCaller()
		fileVal := fmt.Sprintf("%s:%d", entry.Caller.File, entry.Caller.Line)
		entry.Data["caller"] = fileVal
	}

	return nil
}

func (traceLogHook) TraceID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().TraceID().IsValid() {
		return span.SpanContext().TraceID().String()
	}
	return ""
}

func (traceLogHook) SpanID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().SpanID().IsValid() {
		return span.SpanContext().SpanID().String()
	}
	return ""
}

func getCaller() *runtime.Frame {
	pcs := make([]uintptr, 25)
	depth := runtime.Callers(4, pcs)
	frames := runtime.CallersFrames(pcs[:depth])
	for f, again := frames.Next(); again; f, again = frames.Next() {
		pkg := getPackageName(f.Function)
		// If the caller isn't part of this package, we're done
		if !strings.Contains("logrus,logs", pkg) {
			return &f
		}
	}
	return nil
}

func getPackageName(f string) string {
	for {
		lastPeriod := strings.LastIndex(f, ".")
		lastSlash := strings.LastIndex(f, "/")
		if lastPeriod > lastSlash {
			f = f[:lastPeriod]
		} else {
			f = f[lastSlash+1:]
			break
		}
	}

	return f
}
