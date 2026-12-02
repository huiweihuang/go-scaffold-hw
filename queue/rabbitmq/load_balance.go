package pool

import "sync"

type LoadBalance interface {
	Next(int) int
}

type roundRobin struct {
	counter int
	mux     sync.Mutex
}

func NewRoundRobin() LoadBalance {
	return &roundRobin{
		counter: 0,
		mux:     sync.Mutex{},
	}
}

func (r *roundRobin) Next(num int) int {
	r.mux.Lock()
	r.counter++
	r.mux.Unlock()
	if r.counter > 99999999 {
		r.counter = 0
	}
	return r.counter % num
}
