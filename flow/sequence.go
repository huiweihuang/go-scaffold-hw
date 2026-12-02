package flow

type sequenceFlow struct {
	err error
	isTerminal bool
}

func (f *sequenceFlow) Then(t SequenceTask) ISequenceFlow {
	if f.err == nil {
		f.err = t()
	}
	return f
}

// Fail
func (f *sequenceFlow) Fail(t ErrorTask) ISequenceFlow {
	if f.err != nil && !f.isTerminal {
		f.err = t(f.err)
		if f.err != nil {
			f.isTerminal = true
		}
	}
	return f
}

func (f *sequenceFlow) Run() error {
	return f.err
}