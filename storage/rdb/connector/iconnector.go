package connector

import "gorm.io/gorm"

type IDBConnector interface {
	Open(DatabaseConfig) (*gorm.DB, error)
}

type IDBDialectic interface {
	NewDialectic(DatabaseConfig) (gorm.Dialector, error)
}
