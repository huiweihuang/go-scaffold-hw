package conf

import (
	"errors"
	"fmt"
	"io/ioutil"
	"reflect"
	"strings"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/server"
	"github.com/huiweihuang/go-scaffold-hw/storage/es"
	"github.com/huiweihuang/go-scaffold-hw/storage/mongo"
	"github.com/huiweihuang/go-scaffold-hw/storage/oss"
	//pgConnector "github.com/huiweihuang/go-scaffold-hw/storage/postgresql/connector"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb/connector"
	"github.com/huiweihuang/go-scaffold-hw/storage/redis"
	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"github.com/spf13/cobra"
	"gopkg.in/ini.v1"
)

var nc = &Nacos{}

func ParseFlag(cmd *cobra.Command) {
	cmd.PersistentFlags().StringVarP(&nc.Enable, "EnableNacos", "e", "false", "describ nacos enable ")
	cmd.PersistentFlags().StringVarP(&nc.ServerAddr, "ServerAddr", "s", "127.0.0.1:8848", "describ nacos service addr")
	cmd.PersistentFlags().StringVarP(&nc.NameSpace, "NameSpace", "n", "dev", "describ nacos name space")
	cmd.PersistentFlags().StringVarP(&nc.RConfDir, "ConfDir", "r", "/app/app/http/remoteconfigs", "describ nacos config path")
}

func Run(conf any, groupID, dataID string) error {
	if conf == nil {
		return errors.New("conf is nil")
	}

	SetConfig(*nc)
	data, err := RemoteRun(conf, groupID, dataID)
	if err != nil {
		if reflect.DeepEqual(err, errors.New("不读取远程配置")) {
			data, err = ioutil.ReadFile(nc.RConfDir)
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("remote config get failed")
		}
	}

	return loadConfig(conf, data)
}

func loadConfig(conf any, data []byte) error {
	cc, err := ini.LoadSources(ini.LoadOptions{
		SpaceBeforeInlineComment: true,
		AllowShadows:             true,
	}, data)
	if err != nil {
		return err
	}
	if err = cc.MapTo(conf); err != nil {
		return err
	}

	ref := reflect.TypeOf(conf)
	val := reflect.ValueOf(conf)
	if ref.Kind() == reflect.Ptr {
		ref = ref.Elem()
		val = val.Elem()
	}
	var s *server.Config
	var l *log.Config
	var redisCfg = make(map[string]redis.Config)
	var mysqlCfg = make(map[string]connector.DatabaseConfig)
	//var postgresCfg = make(map[string]pgConnector.DatabaseConfig)
	var ossCfg = make(map[string]oss.Config)
	var esCfg = make(map[string]es.Config)
	var mongodbCfg = make(map[string]mongo.Config)

	for i := 0; i < val.NumField(); i++ {
		if val.Field(i).Kind() == reflect.Struct || val.Field(i).Kind() == reflect.Ptr {
			name := ref.Field(i).Tag.Get("ini")
			switch tmp := val.Field(i).Interface().(type) {
			case server.Config:
				s = &tmp
			case *server.Config:
				s = tmp
			case log.Config:
				l = &tmp
			case *log.Config:
				l = tmp
			case redis.Config:
				redisCfg[name] = tmp
			case *redis.Config:
				redisCfg[name] = *tmp
			case connector.DatabaseConfig:
				mysqlCfg[name] = tmp
			case *connector.DatabaseConfig:
				mysqlCfg[name] = *tmp
			case oss.Config:
				ossCfg[name] = tmp
			case *oss.Config:
				ossCfg[name] = *tmp
			case es.Config:
				esCfg[name] = tmp
			case *es.Config:
				esCfg[name] = *tmp
			case mongo.Config:
				mongodbCfg[name] = tmp
			case *mongo.Config:
				mongodbCfg[name] = *tmp
				//case pgConnector.DatabaseConfig:
				//	postgresCfg[name] = tmp
				//case *pgConnector.DatabaseConfig:
				//	postgresCfg[name] = *tmp
			}
		}
	}

	if s == nil || l == nil {
		return errors.New("conf is not valid")
	}

	log.Init(*l)

	if err = log.InitTrace(*s, *l); err != nil {
		return fmt.Errorf("init trace failed, err: %v", err)
	}

	// 初始化redis
	for s2, config := range redisCfg {
		if err = storagemanager.Make(&redis.Manager{}, s2, config); err != nil {
			return fmt.Errorf("init redis failed, err: %v", err)
		}
	}

	// 初始化mysql
	for s2, config := range mysqlCfg {
		// 线上环境不初始化带版本号的mysql-v 的数据库
		if s.Env != "online" && strings.Contains(s2, "mysql-v") {
			continue
		}
		if err = storagemanager.Make(&rdb.Manager{}, s2, config); err != nil {
			return fmt.Errorf("init mysql failed, err: %v", err)
		}
	}

	// 初始化oss
	for s2, config := range ossCfg {
		if err = storagemanager.Make(&oss.Manager{}, s2, config); err != nil {
			return fmt.Errorf("init oss failed, err: %v", err)
		}
	}

	// 初始化es
	for s2, config := range esCfg {
		if err = storagemanager.Make(&es.Manager{}, s2, config); err != nil {
			return fmt.Errorf("init es failed, err: %v", err)
		}
	}

	// 初始化mongodb
	for name, config := range mongodbCfg {
		if err = storagemanager.Make(&mongo.Manager{}, name, config); err != nil {
			return fmt.Errorf("init mongodb failed, err: %v", err)
		}
	}

	// 初始化postgres
	//for s2, config := range postgresCfg {
	//	if err = storagemanager.Make(&pg.Manager{}, s2, config); err != nil {
	//		return fmt.Errorf("init postgres failed, err: %v", err)
	//	}
	//}
	return nil
}
