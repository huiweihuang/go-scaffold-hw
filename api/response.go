package api

import "github.com/gin-gonic/gin"

type IResponse interface {
	setContext(*gin.Context, string)
	Bad(err error) error
	Error(err error) error
	Ok(data interface{})
	OkPure(data interface{})
	Custom(code int, data interface{}, isPure bool, msg ...string)
	CustomByOctetStream(code int, data interface{}, msg ...string)
	OkByOctetStream(code int, data interface{})
	ErrorByOctetStream(err error) error
}
