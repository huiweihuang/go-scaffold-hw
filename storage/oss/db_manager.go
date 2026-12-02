package oss

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
)

type Manager struct {
	table map[string]*StorageOSS
	lock  *sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{}
	m.table = make(map[string]*StorageOSS)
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
		return fmt.Errorf("redis option type error")
	}

	client, err := NewStorageOSS(conf)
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
		return nil, fmt.Errorf("redis [%s] not found", key)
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
