package es

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
	"github.com/olivere/elastic/v7"
)

type Manager struct {
	table map[string]*elastic.Client
	lock  *sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{}
	m.table = make(map[string]*elastic.Client)
	m.lock = &sync.RWMutex{}
	return m
}

func init() {
	storagemanager.Register(NewManager())
}

func (m *Manager) Type() string {
	return reflect.TypeOf(Config{}).String()
}

func (m *Manager) Make(key string, option any) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	conf, ok := option.(Config)
	if !ok {
		return fmt.Errorf("es option type error")
	}

	transportClient := makeESClient()

	var esOpts []elastic.ClientOptionFunc
	esOpts = append(esOpts, elastic.SetURL(conf.Host))
	esOpts = append(esOpts, elastic.SetBasicAuth(conf.User, conf.Password))
	esOpts = append(esOpts, elastic.SetHttpClient(transportClient))
	esOpts = append(esOpts, elastic.SetGzip(true))
	esOpts = append(esOpts, elastic.SetSniff(false))
	if conf.HealthcheckInterval > 0 {
		esOpts = append(esOpts, elastic.SetHealthcheckInterval(conf.HealthcheckInterval))
	}

	client, err := elastic.NewClient(esOpts...)

	if err != nil {
		return err
	}

	m.table[key] = client

	return nil
}

func (m *Manager) Get(ctx context.Context, key string) (any, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	db, ok := m.table[key]
	if !ok {
		return nil, fmt.Errorf("es [%s] not found", key)
	}
	return db, nil
}

func (m *Manager) Close(key string) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	delete(m.table, key)

	return nil
}

func (m *Manager) CloseAll() error {
	for s, _ := range m.table {
		if err := m.Close(s); err != nil {
			return err
		}
	}
	return nil
}

func makeESClient() *http.Client {
	var DefaultTransport http.RoundTripper = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          0,
		MaxIdleConnsPerHost:   500,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	client := &http.Client{
		Transport: roundtriptrace.TraceTransportProxy(
			DefaultTransport,
			roundtriptrace.WithDefaultPropagator(),
			roundtriptrace.WithDBSystem("elasticsearch"),
		),
		Timeout: 60 * time.Second,
	}
	return client
}
