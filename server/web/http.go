package web

import (
	"context"
	"net/http"

	"github.com/huiweihuang/go-scaffold-hw/log"
	iserver "github.com/huiweihuang/go-scaffold-hw/server"
)

type Server struct {
	srv  *http.Server
	Opts iserver.Options
}

func NewServer(srv *http.Server, opt iserver.Option) *Server {
	o := iserver.Options{}
	s := &Server{srv: srv, Opts: o}
	s.Init(opt)
	return s
}

func (s *Server) Init(option ...iserver.Option) error {
	for _, opt := range option {
		opt(&s.Opts)
	}
	return nil
}

func (s *Server) Options() iserver.Options {
	return s.Opts
}

func (s *Server) Start() error {
	go func() {
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("http server start error: %v", err)
			return
		}
	}()
	return nil
}

func (s *Server) Stop() error {
	ctx := context.Background()
	if err := s.srv.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) String() string {
	return "http_server"
}
