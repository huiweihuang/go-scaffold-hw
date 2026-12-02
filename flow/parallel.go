package flow

import (
	"fmt"

	"github.com/workanator/go-floc/v3"
	"github.com/workanator/go-floc/v3/run"
)

type flowStep struct {
	tasks []FlowTask
	errTask ErrorTask
}

type stepResult struct {
	results []interface{}
	err error
}

type parallelFlow struct {
	queue []flowStep
}

func (f *parallelFlow) Then(tasks ...FlowTask) IParallelFlow {
	if f.queue == nil {
		f.queue = make([]flowStep, 0, 4)
	}
	f.queue = append(f.queue, flowStep{
		tasks: tasks,
		errTask: nil,
	})
	return f
}

func (f *parallelFlow) Fail(e ErrorTask) IParallelFlow {
	if f.queue == nil {
		f.queue = make([]flowStep, 0, 4)
	}
	f.queue = append(f.queue, flowStep{
		tasks: nil,
		errTask: e,
	})
	return f
}

func (f *parallelFlow) Run(args ...interface{}) (interface{}, error) {
	executor := parallelExecutor{
		seq: &sequenceFlow{},
		inputs: args,
	}
	for _, step := range f.queue {
		if step.errTask != nil {
			executor.Fail(step.errTask)
		} else {
			executor.Then(step.tasks...)
		}
	}
	return executor.Run()
}


type parallelExecutor struct {
	seq *sequenceFlow
	inputs []interface{}
	results []interface{}
	err error
}

func (f *parallelExecutor) wrapSingleTask(t FlowTask, index int, inputLen int) floc.Job {
	return func(ctx floc.Context, ctrl floc.Control) error {
		result, err := t(f.inputs)
		if err != nil {
			f.err = err
			f.results[index] = nil
			ctrl.Cancel(err)
		} else {
			f.results[index] = result
		}
		fmt.Println("parallel single err ", err)
		return err
	}
}

func (f *parallelExecutor) wrapStepFunc(tasks ...FlowTask) SequenceTask {
	return func() error {
		jobs := make([]floc.Job, 0, len(tasks))
		inputLen := len(f.inputs)
		for i, t := range tasks {
			jobs = append(jobs, f.wrapSingleTask(t, i, inputLen))
		}
		mFlow := run.Parallel(jobs...)
		ctx := floc.NewContext()
		ctrl := floc.NewControl(ctx)
		_, _, err := floc.RunWith(ctx, ctrl, mFlow)
		if err == nil && f.err == nil {
			f.inputs = f.results
		}
		if f.err != nil {
			err = f.err
		}
		fmt.Println("parallel err ", err)
		return err
	}
}

func (f *parallelExecutor) Then(tasks ...FlowTask) *parallelExecutor {
	f.results = make([]interface{}, len(tasks))
	f.seq.Then(f.wrapStepFunc(tasks...))
	return f
}

func (f *parallelExecutor) Fail(e ErrorTask) *parallelExecutor {
	f.seq.Fail(e)
	f.err = f.seq.err
	return f
}

func (f *parallelExecutor) Run() (interface{}, error) {
	err := f.seq.Run()
	return f.results, err
}