package mongo

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Manager struct {
	table map[string]*mongo.Client
	lock  sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{table: make(map[string]*mongo.Client)}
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
	if cfg, is := option.(Config); is {
		if _, exist := m.table[key]; exist {
			return fmt.Errorf("mongodb client [%s] already exists", key)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		maxPoolSize := cfg.Max
		if maxPoolSize == 0 {
			maxPoolSize = 1
		}
		lifetime := cfg.Lifetime
		if lifetime < 1 {
			lifetime = 60
		}
		opts := options.Client().
			SetAppName(cfg.AppName).
			ApplyURI(cfg.DSN).
			SetMaxPoolSize(maxPoolSize).
			SetMinPoolSize(cfg.Idle).
			SetMaxConnIdleTime(time.Duration(lifetime) * time.Second)
		client, err := mongo.Connect(ctx, opts)
		if err == nil {
			m.table[key] = client
		}
		return err
	} else {
		return errors.New("mongodb option type error")
	}
}

func (m *Manager) Get(_ context.Context, key string) (value any, err error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if client, exist := m.table[key]; exist {
		value = client
	} else {
		err = fmt.Errorf("mongodb client [%s] not found", key)
	}
	return
}

func (m *Manager) Close(key string) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if client, exist := m.table[key]; exist {
		delete(m.table, key)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return client.Disconnect(ctx)
	} else {
		return fmt.Errorf("mongodb client [%s] not found", key)
	}
}

func (m *Manager) CloseAll() error {
	for s := range m.table {
		if err := m.Close(s); err != nil {
			return err
		}
	}
	return nil
}
