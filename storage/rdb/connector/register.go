package connector

var supportConnectors map[string]IDBConnector = make(map[string]IDBConnector)

func RegisterConnector(connector IDBConnector, dbTypes ...string) {
	for _, dbType := range dbTypes {
		supportConnectors[dbType] = connector
	}
}

func RegisterDialectic(dialectic IDBDialectic, dbTypes ...string) {
	RegisterConnector(&baseConnector{IDBDialectic: dialectic}, dbTypes...)
}
