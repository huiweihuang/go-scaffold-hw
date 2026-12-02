package flow

type SequenceTask func() error
type ErrorTask func(error) error

type ISequenceFlow interface {
	Then(SequenceTask) ISequenceFlow
	// Fail 处理错误的task，如果该task返回error，则后面所有task都不再执行
	Fail(ErrorTask) ISequenceFlow
	Run() error
}

// Sequence 创建顺序执行流程
func Sequence(tasks ...SequenceTask) ISequenceFlow {
	f := &sequenceFlow{}
	for _, t := range tasks {
		f.Then(t)
	}
	return f
}

type FlowTask func(args []interface{}) (interface{}, error)

type IParallelFlow interface {
	Then(...FlowTask) IParallelFlow
	Fail(ErrorTask) IParallelFlow
	Run(args ...interface{}) (interface{}, error)
}

// Parallel 创建支持并行执行的流程
func Parallel() IParallelFlow {
	return &parallelFlow{}
}