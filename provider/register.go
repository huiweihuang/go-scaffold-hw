package provider

import (
	"context"

	"github.com/huiweihuang/go-scaffold-hw/log"
)

type ServiceMakeFunc func(ctx context.Context, logger log.ILogEntry) interface{}

var serviceStores = make(map[string]ServiceMakeFunc)

// RegisterByFactory 通过服务创建工程方法注册服务
func RegisterByFactory(localServiceName string, f ServiceMakeFunc) {
	serviceStores[localServiceName] = f
}
