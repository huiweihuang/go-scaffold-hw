package api

import (
	"context"
	"fmt"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	c *gin.Context
	IResponse
	Errors error
}

func (a *Controller) AddError(err error) {
	if a.Errors == nil {
		a.Errors = err
	} else if err != nil {
		a.Errors = fmt.Errorf("%v; %w", a.Errors, err)
	}
}

func (a *Controller) Init(c *gin.Context) *Controller {
	a.c = c
	if a.IResponse == nil {
		a.IResponse = MakeResponseBuilder(c, NewResponseTraceWrapper(a.GetContext()).Warp, "")
	} else {
		a.IResponse.setContext(c, "")
	}
	return a
}

// InitWithOctetStream 初始化controller，使用octet-stream返回数据
func (a *Controller) InitWithOctetStream(c *gin.Context, scrambleCode string) *Controller {
	a.c = c
	if a.IResponse == nil {
		a.IResponse = MakeResponseBuilder(c, NewResponseTraceWrapper(a.GetContext()).Warp, scrambleCode)
	} else {
		a.IResponse.setContext(c, scrambleCode)
	}
	return a
}

func (a *Controller) GetContext() context.Context {
	return log.ApplyLogFieldsContext(a.c.Request.Context(), a.c)
}

func (a *Controller) Logger() log.ILogEntry {
	return log.GetAccessLogger(a.c)
}
