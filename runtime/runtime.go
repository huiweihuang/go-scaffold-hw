package runtime

import (
	"context"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/storage/es"
	"github.com/huiweihuang/go-scaffold-hw/storage/mongo"
	"github.com/huiweihuang/go-scaffold-hw/storage/oss"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb/withlogger"
	"github.com/huiweihuang/go-scaffold-hw/storage/redis"
	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	redisV8 "github.com/go-redis/redis/v8"
	"github.com/olivere/elastic/v7"
	mongodb "go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

func GetRDB(ctx context.Context, key string, logEntry log.ILogEntry) *gorm.DB {
	db, err := storagemanager.Get(ctx, &rdb.Manager{}, key)
	if err != nil {
		panic(err)
	}
	if logEntry == nil {
		return db.(*gorm.DB)
	} else {
		rdb := db.(*gorm.DB)
		rdbLog := withlogger.NewRdbLog(key, logEntry)
		rdbLog.WithLogger(rdb)
		return rdb
	}
}

func GetRedis(ctx context.Context, key string) *redisV8.Client {
	db, err := storagemanager.Get(ctx, &redis.Manager{}, key)
	if err != nil {
		panic(err)
	}
	return db.(*redisV8.Client)
}

func GetOSSTool(ctx context.Context, key string) *oss.StorageOSS {
	db, err := storagemanager.Get(ctx, &oss.Manager{}, key)
	if err != nil {
		panic(err)
	}
	return db.(*oss.StorageOSS)
}

func GetES(ctx context.Context, key string) *elastic.Client {
	db, err := storagemanager.Get(ctx, &es.Manager{}, key)
	if err != nil {
		panic(err)
	}
	return db.(*elastic.Client)
}

func GetMongodb(ctx context.Context, key string) *mongodb.Client {
	db, err := storagemanager.Get(ctx, &mongo.Manager{}, key)
	if err != nil {
		panic(err)
	}
	return db.(*mongodb.Client)
}
