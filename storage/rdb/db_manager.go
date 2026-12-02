package rdb

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"github.com/huiweihuang/go-scaffold-hw/storage/rdb/connector"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb/withlogger"
	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"gorm.io/gorm"
)

var rdbPlugins []gorm.Plugin = make([]gorm.Plugin, 0)

func RegisterPlugin(p gorm.Plugin) {
	rdbPlugins = append(rdbPlugins, p)
}

type Manager struct {
	table map[string]*gorm.DB
	lock  *sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{}
	m.table = make(map[string]*gorm.DB)
	m.lock = &sync.RWMutex{}
	return m
}

func init() {
	storagemanager.Register(NewManager())
}

func (m *Manager) Type() string {
	return reflect.TypeOf(connector.DatabaseConfig{}).String()
}

func (m *Manager) Make(key string, option any) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	conf, ok := option.(connector.DatabaseConfig)
	if !ok {
		return fmt.Errorf("db option type error")
	}
	withlogger.DatabaseConfigMap[key] = &conf
	conn, err := connector.CreateDBConnector(conf.Type)
	if err != nil {
		return err
	}
	db, err := conn.Open(conf)
	if err != nil {
		return err
	}
	for _, p := range rdbPlugins {
		err = db.Use(p)
		if err != nil {
			return err
		}
	}
	m.table[key] = db
	return nil
}

func (m *Manager) Get(ctx context.Context, key string) (any, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	db, ok := m.table[key]
	if !ok {
		return nil, fmt.Errorf("db [%s] not found", key)
	}
	return db.WithContext(ctx), nil
}

func (m *Manager) Close(key string) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	db, ok := m.table[key]
	if !ok {
		return fmt.Errorf("db [%s] not found", key)
	}

	delete(m.table, key)
	sqlDB, err := db.DB()
	if err == nil && sqlDB != nil {
		sqlDB.Close()
	}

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
