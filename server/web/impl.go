package web

import "github.com/gin-gonic/gin"

type IApplicationImpl interface {
	BeforeStart() error
	BeforeStop() error
	AfterStart() error
	AfterStop() error
	LoadRouter(*gin.Engine)
}
