package core

import "github.com/amritraaz909/url-shortener-linkanalytics/store"

// CoreParams holds the dependencies of the business layer and implements
// store.CoreOperations.
type CoreParams struct {
	Db store.DBOperations
}

// NewCore wires a CoreParams and returns it as a store.CoreOperations, so
// callers (webserver/handlers) depend on the interface, not this type.
func NewCore(db store.DBOperations) store.CoreOperations {
	return &CoreParams{Db: db}
}
