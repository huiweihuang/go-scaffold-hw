package storagemanager

import (
	"context"
	"fmt"
	"sync"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/storage"
)

var stores = make(map[string]storage.IStorage)
var lock = &sync.RWMutex{}

func Register(impl storage.IStorage) {
	lock.Lock()
	defer lock.Unlock()

	if _, ok := stores[impl.Type()]; ok {
		panic(fmt.Sprintf("storage [%s] already registered", impl.Type()))
	}

	stores[impl.Type()] = impl
}

func Make(impl storage.IStorage, key string, option any) error {
	lock.Lock()
	defer lock.Unlock()

	store, ok := stores[impl.Type()]
	if !ok {
		return fmt.Errorf("storage [%s] not found", impl.Type())
	}

	if err := store.Make(key, option); err != nil {
		return err
	}

	log.Infof("storage name:%s [%s] make success", key, impl.Type())

	return nil
}

func Get(ctx context.Context, impl storage.IStorage, key string) (any, error) {
	lock.RLock()
	defer lock.RUnlock()

	store, ok := stores[impl.Type()]
	if !ok {
		return nil, fmt.Errorf("storage [%s] not found", impl.Type())
	}
	return store.Get(ctx, key)
}

func Close(impl storage.IStorage, key string) error {
	lock.Lock()
	defer lock.Unlock()

	store, ok := stores[impl.Type()]
	if !ok {
		return fmt.Errorf("storage [%s] not found", impl.Type())
	}
	if err := store.Close(key); err != nil {
		return err
	}
	delete(stores, impl.Type())

	log.Infof("storage [%s] closed", impl.Type())

	return nil
}

func CloseAll() error {
	for _, store := range stores {
		if err := store.CloseAll(); err != nil {
			return err
		}
		log.Infof("storage [%s] closed", store.Type())
	}

	stores = make(map[string]storage.IStorage)

	return nil
}
