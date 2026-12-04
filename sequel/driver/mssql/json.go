// Package mssql provides value encoders for SQL Server.
package mssql

import (
	"database/sql/driver"
	"github.com/si3nloong/sqlgen/sequel/encoding"
)

// JSONValue binds JSON as Unicode text. Sending JSON as []byte would bind a
// varbinary parameter instead of nvarchar with the SQL Server driver.
func JSONValue[T any](value T) driver.Valuer {
	return jsonText{encoding.JSONValue(value)}
}

type jsonText struct{ driver.Valuer }

func (v jsonText) Value() (driver.Value, error) {
	value, err := v.Valuer.Value()
	if err != nil {
		return nil, err
	}
	if b, ok := value.([]byte); ok {
		return string(b), nil
	}
	return value, nil
}
