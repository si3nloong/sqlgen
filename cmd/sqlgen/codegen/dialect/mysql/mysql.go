//go:build !mysql
// +build !mysql

package mysql

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	"github.com/si3nloong/sqlgen/cmd/sqlgen/compiler"
	"strings"
)

type mysqlDriver struct{}

var (
	_       dialect.Dialect = (*mysqlDriver)(nil)
	typeMap                 = map[string]string{
		compiler.Byte:    "CHAR",
		compiler.Rune:    "CHAR",
		compiler.String:  "VARCHAR(255)",
		compiler.Bool:    "BOOL",
		compiler.Int:     "INTEGER",
		compiler.Int8:    "TINYINT",
		compiler.Int16:   "SMALLINT",
		compiler.Int32:   "INTEGER",
		compiler.Int64:   "BIGINT",
		compiler.Uint:    "INTEGER UNSIGNED",
		compiler.Uint8:   "TINYINT UNSIGNED",
		compiler.Uint16:  "SMALLINT UNSIGNED",
		compiler.Uint32:  "INTEGER UNSIGNED",
		compiler.Uint64:  "BIGINT UNSIGNED",
		compiler.Float32: "FLOAT",
		compiler.Float64: "FLOAT",
		compiler.Time:    "DATETIME(6)",
	}
)

func init() {
	dialect.RegisterDialect("mysql", &mysqlDriver{})
}

func (mysqlDriver) Driver() string {
	return "mysql"
}

func (mysqlDriver) Var() string {
	return "?"
}

func (mysqlDriver) VarRune() rune {
	return '?'
}

func (mysqlDriver) QuoteVar(_ int) string {
	return "?"
}

func (mysqlDriver) QuoteIdentifier(v string) string {
	return "`" + strings.ReplaceAll(v, "`", "``") + "`"
}

func (mysqlDriver) QuoteRune() rune {
	return '`'
}

func (d mysqlDriver) BuildSelectOneStmt(q dialect.SelectOneQuery) (string, error) {
	if len(q.Projections) == 0 || len(q.KeyColumns) == 0 {
		return "", fmt.Errorf("sqlgen: find by primary key requires projections and key columns")
	}
	vars := make([]string, len(q.KeyColumns))
	for i := range vars {
		vars[i] = d.QuoteVar(i + 1)
	}
	predicate := q.KeyColumns[0] + " = " + vars[0]
	if len(q.KeyColumns) > 1 {
		predicate = "(" + strings.Join(q.KeyColumns, ",") + ") = (" + strings.Join(vars, ",") + ")"
	}
	return "SELECT " + strings.Join(q.Projections, ",") + " FROM " + q.Table + " WHERE " + predicate + " LIMIT 1;", nil
}

func (d mysqlDriver) BuildUpdateOneStmt(q dialect.UpdateOneQuery) (string, error) {
	if len(q.Assignments) == 0 || len(q.KeyColumns) == 0 {
		return "", fmt.Errorf("sqlgen: update by primary key requires assignments and key columns")
	}
	vars := make([]string, len(q.KeyColumns))
	for i := range vars {
		vars[i] = d.QuoteVar(len(q.Assignments) + i + 1)
	}
	predicate := q.KeyColumns[0] + " = " + vars[0]
	if len(q.KeyColumns) > 1 {
		predicate = "(" + strings.Join(q.KeyColumns, ",") + ") = (" + strings.Join(vars, ",") + ")"
	}
	return "UPDATE " + q.Table + " SET " + strings.Join(q.Assignments, ",") + " WHERE " + predicate + ";", nil
}

func (*mysqlDriver) Config() *dialect.Config {
	return &dialect.Config{
		SupportLimitInUpdateStmt: true,
		SupportLimitInDeleteStmt: true,
		UseRowValueComparison:    true,
	}
}
