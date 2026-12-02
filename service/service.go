package service

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/server"
	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
)

type Service struct {
	opts Options
}

func New(opts ...Option) *Service {
	return &Service{opts: newOptions(opts...)}
}

func (s *Service) Name() string {
	return s.opts.Name
}

func (s *Service) Init(opts ...Option) {
	for _, o := range opts {
		o(&s.opts)
	}
}

func (s *Service) Options() Options {
	return s.opts
}

func (s *Service) Server() server.Server {
	return s.opts.Srv
}

func (s *Service) String() string {
	return "scaffold"
}

func (s *Service) Start() error {
	for _, fn := range s.opts.BeforeStart {
		if err := fn(); err != nil {
			return err
		}
	}

	if err := s.Server().Start(); err != nil {
		return err
	}

	for _, fn := range s.opts.AfterStart {
		if err := fn(); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) Stop() error {
	var gerr error

	for _, fn := range s.opts.BeforeStop {
		if err := fn(); err != nil {
			gerr = err
		}
	}

	if err := s.Server().Stop(); err != nil {
		return err
	}

	for _, fn := range s.opts.AfterStop {
		if err := fn(); err != nil {
			gerr = err
		}
	}

	if gerr != nil {
		log.Errorf("service %s stop with error: %v", s.Name(), gerr)
	} else {
		log.Infof("service %s stop", s.Name())
	}

	if err := storagemanager.CloseAll(); err != nil {
		log.Errorf("storage manager close all error: %v", err)
		return nil
	}

	if err := log.ShutDownTrace(context.Background()); err != nil {
		log.Errorf("log shutdown trace error: %v", err)
		return nil
	}

	return gerr
}

func (s *Service) Run() error {
	if len(s.Name()) == 0 {
		return fmt.Errorf("service must have a name")
	}

	log.Infof("Starting service %s", s.Name())

	if err := s.Start(); err != nil {
		return err
	}

	ch := make(chan os.Signal, 1)
	if s.opts.Signal {
		signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGKILL)
	}

	<-ch
	return s.Stop()
}
