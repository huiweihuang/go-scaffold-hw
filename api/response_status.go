package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/huiweihuang/go-scaffold-hw/bizerrors"
	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
)

type ResponseResultBuilder func(code int, data interface{}, msg ...string) (int, interface{})

// ResponseUseHttpStatusAsCode 以http状态码作为错误码标志
var ResponseUseHttpStatusAsCode ResponseResultBuilder = func(code int, data interface{}, msg ...string) (int, interface{}) {
	strMsg := strings.Join(msg, "")
	if data != nil {
		return code, data
	} else if strMsg != "" {
		return code, strMsg
	} else {
		return code, nil
	}
}

// ResponseWrapCode 额外包一层code作为错误码
var ResponseWrapCode ResponseResultBuilder = func(code int, data interface{}, msg ...string) (int, interface{}) {
	return http.StatusOK, gin.H{"code": code, "data": data, "msg": strings.Join(msg, "")}
}

type ResponseTraceWrapper struct {
	ctx context.Context
}

func NewResponseTraceWrapper(ctx context.Context) *ResponseTraceWrapper {
	return &ResponseTraceWrapper{ctx: ctx}
}

func (p *ResponseTraceWrapper) Warp(code int, data interface{}, msg ...string) (int, interface{}) {
	var traceID string
	span := trace.SpanFromContext(p.ctx)
	if span.SpanContext().TraceID().IsValid() {
		traceID = span.SpanContext().TraceID().String()
	}
	return http.StatusOK, gin.H{"code": code, "traceID": traceID, "data": data, "msg": strings.Join(msg, "")}
}

// ResponseBasic 以http状态码作为错误码标志
type ResponseBasic struct {
	c            *gin.Context
	Builder      ResponseResultBuilder
	scrambleCode string
}

func (r *ResponseBasic) setContext(c *gin.Context, scrambleCode string) {
	r.c = c
	r.scrambleCode = scrambleCode
}

func (r *ResponseBasic) Bad(err error) error {
	r.Custom(http.StatusBadRequest, nil, false, err.Error())
	return err
}

func (r *ResponseBasic) Error(err error) error {
	bizErr, ok := err.(bizerrors.IBizError)
	if ok {
		r.Custom(bizErr.Code(), nil, false, err.Error())
	} else {
		r.Custom(http.StatusInternalServerError, nil, false, err.Error())
	}
	return err
}

func (r *ResponseBasic) ErrorByOctetStream(err error) error {
	bizErr, ok := err.(bizerrors.IBizError)
	if ok {
		r.CustomByOctetStream(bizErr.Code(), nil, err.Error())
	} else {
		r.CustomByOctetStream(http.StatusInternalServerError, nil, err.Error())
	}
	return err
}

func (r *ResponseBasic) Ok(data interface{}) {
	r.Custom(http.StatusOK, data, false)
}

func (r *ResponseBasic) OkPure(data interface{}) {
	r.Custom(http.StatusOK, data, true)
}

// OkByOctetStream 以application/octet-stream返回数据
func (r *ResponseBasic) OkByOctetStream(code int, data interface{}) {
	r.CustomByOctetStream(code, data)
}

func (r *ResponseBasic) Custom(code int, data interface{}, isPure bool, msg ...string) {
	fields := log.Fields{
		"x_bcode": code,
	}
	if code != 200 && len(msg) > 0 {
		str := []rune(msg[0])
		if len(str) > 32 {
			fields["x_error"] = string(str[:32])
		} else {
			fields["x_error"] = string(str)
		}
	}
	log.AddFields(r.c, fields)
	status, obj := r.Builder(code, data, msg...)
	if code != 200 && code != 0 && code != 201 && code != 204 {
		log.WithGin(r.c).UseJsonArg(true).Errorf("response code:%v,data:%+v", status, obj)
	} else {
		log.WithGin(r.c).UseJsonArg(true).Infof("response code:%v,data:%+v", status, obj)
	}
	if isPure {
		r.c.PureJSON(status, obj)
	} else {
		r.c.JSON(status, obj)
	}
}

func (r *ResponseBasic) CustomByOctetStream(code int, data interface{}, msg ...string) {
	fields := log.Fields{
		"x_bcode": code,
	}
	if code != 200 && len(msg) > 0 {
		str := []rune(msg[0])
		if len(str) > 32 {
			fields["x_error"] = string(str[:32])
		} else {
			fields["x_error"] = string(str)
		}
	}
	log.AddFields(r.c, fields)
	status, obj := r.Builder(code, data, msg...)
	if code != 200 && code != 0 && code != 201 && code != 204 {
		log.WithGin(r.c).UseJsonArg(true).Errorf("response code:%v,data:%+v", status, obj)
	} else {
		log.WithGin(r.c).UseJsonArg(true).Infof("response code:%v,data:%+v", status, obj)
	}
	dataNew := scrambleData(obj, r.scrambleCode)
	r.c.Data(status, "application/octet-stream", dataNew)
}

// scrambleData 对数据进行混淆
func scrambleData(data interface{}, scrambleCode string) []byte {
	// 将结果转换为 JSON 字节切片
	buff := &bytes.Buffer{}
	encoder := json.NewEncoder(buff)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(data)
	if err != nil {
		return nil
	}
	dataNew := buff.Bytes()
	scrambledData := make([]byte, len(dataNew))
	scramblingCode := []byte(scrambleCode)
	for i := range dataNew {
		scrambledData[i] = dataNew[i] ^ scramblingCode[i%len(scramblingCode)]
	}
	return scrambledData
}

func MakeResponseBuilder(c *gin.Context, buildFunc ResponseResultBuilder, scrambleCode string) IResponse {
	return &ResponseBasic{c: c, Builder: buildFunc, scrambleCode: scrambleCode}
}
