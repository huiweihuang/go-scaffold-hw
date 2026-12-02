package web

import (
	"fmt"
	"net/http"

	"github.com/huiweihuang/go-scaffold-hw/log"
	panic2 "github.com/huiweihuang/go-scaffold-hw/panic"
	"github.com/huiweihuang/go-scaffold-hw/server"
	"github.com/huiweihuang/go-scaffold-hw/service"
	"github.com/huiweihuang/go-trace-sdk-hw/gintrace"
	"github.com/huiweihuang/go-trace-sdk-hw/httpservertrace"
	"github.com/gin-gonic/gin"
)

func StartHTTPServer(conf server.Config, app IApplicationImpl) error {
	if conf.Env == "online" || conf.Env == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(log.LoggerMiddleware())
	engine.Use(
		gintrace.Middleware(
			httpservertrace.WithDefaultPropagator(),
			httpservertrace.WithJaegerLinksHeader("Automath-Trace-Id"),
			httpservertrace.WithEagleeyeHeader("Eagleeye-Traceid", "Rpcid"),
			httpservertrace.WithHeaderAttributes("Trace-Id", "X-Forwarded-Host", "X-Session-Id"),
			httpservertrace.WithExcludeUrls("/ping"),
		),
	)
	engine.Use(panic2.GetPanicMiddleware)

	//载入路由
	app.LoadRouter(engine)

	//HTTP服务监听
	api := &http.Server{
		Handler: engine,
		Addr:    fmt.Sprintf(":%d", conf.Port),
	}

	svc := service.New(
		func(o *service.Options) {
			o.Name = conf.Name
			o.Srv = NewServer(api, func(s *server.Options) {
				s.Name = o.Name
			})
			o.BeforeStart = append(o.BeforeStart, app.BeforeStart)
			o.AfterStart = append(o.AfterStart, app.AfterStart)
			o.BeforeStop = append(o.BeforeStop, app.BeforeStop)
			o.AfterStop = append(o.AfterStop, app.AfterStop)

		})

	if err := svc.Run(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
