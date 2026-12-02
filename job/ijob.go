package job

import "context"

// IJobContext is the context of a job.
type IJobContext interface {
	GetArgs(interface{}) error
	Get(string) (interface{}, bool)
	Set(string, interface{})
	GetContext() context.Context
}

// JobHandler is the handler of a job.
type JobHandler func(IJobContext)

type IJobRouter interface {
	Add(funcName string, handlers ...JobHandler)
}
