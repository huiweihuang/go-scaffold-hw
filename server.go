package go_scaffold

import (
	"github.com/huiweihuang/go-scaffold-hw/conf"
	"github.com/huiweihuang/go-scaffold-hw/server"
	"github.com/huiweihuang/go-scaffold-hw/server/web"
)

func Start(cfg server.Config, app web.IApplicationImpl) error {
	if err := web.StartHTTPServer(cfg, app); err != nil {
		return err
	}
	return nil
}

func ConfigRun(cfg any, groupID, dataID string) error {
	return conf.Run(cfg, groupID, dataID)
}
