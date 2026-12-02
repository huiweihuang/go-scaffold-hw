package provider

import (
	"context"
	"fmt"

	"github.com/huiweihuang/go-scaffold-hw/log"
)

func MakeService(ctx context.Context, serviceName string, logger log.ILogEntry) (s interface{}, err error) {
	d, has := serviceStores[serviceName]
	if !has {
		return nil, fmt.Errorf("service %s is not register", serviceName)
	}
	defer func() {
		if obj := recover(); obj != nil {
			err = fmt.Errorf("%v", obj)
		}
	}()
	s = d(ctx, logger)
	if s != nil {
		invoker, ok := s.(log.ILoggerUser)
		if ok {
			invoker.SetLogger(logger)
		}
	}
	return
}
