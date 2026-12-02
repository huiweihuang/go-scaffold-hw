package connector

import (
	"fmt"
	"gorm.io/driver/postgres"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	RegisterDialectic(&mysqlDialectic{}, "mysql")
	RegisterDialectic(&mysqlDialectic{}, "postgres")
}

type mysqlDialectic struct {
}

func (d *mysqlDialectic) makeDbURI(parentConf DatabaseConfig) string {
	parseTimeValue := "False"
	if parentConf.ParseTime {
		parseTimeValue = "True"
	}
	if parentConf.Type == "mysql" {
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%s&loc=%s",
			parentConf.User,
			parentConf.Password,
			parentConf.Host,
			parentConf.Port,
			parentConf.Database,
			parentConf.Charset,
			parseTimeValue,
			parentConf.TimeLoc,
		)
	} else {
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
			parentConf.Host,
			parentConf.User,
			parentConf.Password,
			parentConf.Database,
			parentConf.Port,
		)
	}
}

func (d *mysqlDialectic) NewDialectic(conf DatabaseConfig) (gorm.Dialector, error) {
	if conf.Host == "" || conf.Port == 0 {
		return nil, fmt.Errorf("invalid connection conf %s:%d", conf.Host, conf.Port)
	}
	if conf.Type == "mysql" {
		return mysql.Open(d.makeDbURI(conf)), nil
	} else {
		return postgres.Open(d.makeDbURI(conf)), nil
	}
}
