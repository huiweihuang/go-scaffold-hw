package connector

import (
	"fmt"
	stdLog "log"
	"os"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-trace-sdk-hw/gormtrace"
	"go.opentelemetry.io/otel/attribute"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type baseConnector struct {
	IDBDialectic
}

func (d *baseConnector) Open(conf DatabaseConfig) (*gorm.DB, error) {
	var newLogger logger.Interface
	if conf.LogDebugMode {
		newLogger = logger.New(
			stdLog.New(os.Stdout, "\r\n", stdLog.LstdFlags),
			logger.Config{
				SlowThreshold: conf.SlowThreshold,
				LogLevel:      logger.LogLevel(conf.LogLevel),
				Colorful:      true,
			},
		)
	} else {
		newLogger = logger.New(
			log.Logger(),
			logger.Config{
				SlowThreshold: conf.SlowThreshold,
				LogLevel:      logger.LogLevel(conf.LogLevel),
				Colorful:      false,
			},
		)
	}
	dia, dErr := d.NewDialectic(conf)
	if dErr != nil {
		return nil, dErr
	}
	db, err := gorm.Open(dia, &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("rdb open %s %s:%d fail: %v", conf.Type, conf.Host, conf.Port, err)
	}
	traceHook := gormtrace.Plugin(
		gormtrace.WithDBSystem(conf.Type),
		gormtrace.WithDBName(conf.Database),
		gormtrace.WithDBUser(conf.User),
		gormtrace.WithKeyValue(attribute.String("db.host", conf.Host)),
	)
	if err = db.Use(traceHook); err != nil {
		return nil, fmt.Errorf("rdb open %s %s:%d fail: %v", conf.Type, conf.Host, conf.Port, err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(conf.MaxIdleConns)
	sqlDB.SetMaxOpenConns(conf.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(conf.ConnMaxLifeTime)
	return db, nil
}
