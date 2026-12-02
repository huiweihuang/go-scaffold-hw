package job

var jobTable = make(map[string][]Handle)

func Register(name string, handles ...Handle) {
	jobTable[name] = append(jobTable[name], handles...)
}

func Run(name string, ctx IJobContext) {
	if _, ok := jobTable[name]; !ok {
		panic("job not found")
	}

	for _, handle := range jobTable[name] {
		handle(ctx)
	}
}
