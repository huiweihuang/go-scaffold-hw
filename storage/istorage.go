package storage

import "context"

type IStorage interface {
	Type() string
	Make(key string, option any) error
	Get(ctx context.Context, key string) (any, error)
	Close(key string) error
	CloseAll() error
}
