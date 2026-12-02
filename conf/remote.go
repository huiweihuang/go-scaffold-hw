package conf

import (
	"errors"
	"strconv"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/clients/config_client"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

var (
	nacosLogDir    string
	nacosConfDir   string
	nacosServer    string
	nacosNamespace string
	enableNacos    bool
)

type Nacos struct {
	ServerAddr string
	NameSpace  string
	DingToken  string
	RConfDir   string
	Enable     string
}

func SetConfig(nc Nacos) {
	enable, _ := strconv.ParseBool(nc.Enable)
	nacosConfDir = nc.RConfDir
	nacosServer = nc.ServerAddr
	nacosNamespace = nc.NameSpace
	enableNacos = enable
}

func RemoteRun(conf any, groupID, dataID string) ([]byte, error) {
	return remoteConfigListen(conf, groupID, dataID)
}

func remoteConfigListen(conf any, groupID, dataID string) ([]byte, error) {
	if !enableNacos {
		return nil, errors.New("不读取远程配置")
	}
	configClient := newConfigClient(dataID)

	cdatas, err := configClient.GetConfig(vo.ConfigParam{
		DataId: dataID,
		Group:  groupID,
	})
	if err != nil {
		return nil, err
	}
	// 监听配置
	changeCallback := func(namespace string, group string, dataId string, data string) {
		if err := loadConfig(conf, []byte(data)); err != nil {
			log.Errorf("load config err: %v", err)
		}
	}

	configClient.ListenConfig(vo.ConfigParam{
		DataId:   dataID,
		Group:    groupID,
		OnChange: changeCallback,
	})
	return []byte(cdatas), nil
}

func newConfigClient(configName string) config_client.IConfigClient {
	clientConfig := constant.ClientConfig{
		TimeoutMs:           10 * 1000,
		BeatInterval:        5 * 1000,
		ListenInterval:      30 * 1000,
		NotLoadCacheAtStart: true,
		LogDir:              nacosLogDir,
		NamespaceId:         nacosNamespace,
		CacheDir:            nacosConfDir,
		LogLevel:            "error",
		//ConfigCacheName:     configName,
	}
	serverConfig := []constant.ServerConfig{
		{
			IpAddr:      nacosServer,
			Port:        8848,
			ContextPath: "/nacos",
		},
	}
	client, err := clients.CreateConfigClient(map[string]interface{}{
		constant.KEY_CLIENT_CONFIG:  clientConfig,
		constant.KEY_SERVER_CONFIGS: serverConfig,
	})
	if err != nil {
		panic("create config client err: " + err.Error())
	}
	return client
}
