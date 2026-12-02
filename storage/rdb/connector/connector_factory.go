package connector

import "fmt"

func CreateDBConnector(dType string) (IDBConnector, error) {
	if dType == "" {
		dType = "mysql"
	}
	c, ok := supportConnectors[dType]
	if !ok {
		return nil, fmt.Errorf("rdb not support db type: %s", dType)
	}
	return c, nil
}