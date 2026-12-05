//go:build !sqlite
// +build !sqlite

package sqlite

import (
	"fmt"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
)

type sqliteDriver struct{}

var (
	_ dialect.Dialect = (*sqliteDriver)(nil)
)

func init() {
	dialect.RegisterDialect("sqlite", &sqliteDriver{})
}

func (*sqliteDriver) Driver() string {
	return "sqlite"
}

func (*sqliteDriver) Var() string {
	return "?"
}

func (*sqliteDriver) VarRune() rune {
	return '?'
}

func (*sqliteDriver) QuoteVar(_ int) string {
	return "?"
}

func (*sqliteDriver) QuoteIdentifier(v string) string {
	return strconv.Quote(v)
}

func (*sqliteDriver) QuoteRune() rune {
	return '"'
}

func (d sqliteDriver) BuildSelectOneStmt(q dialect.SelectOneQuery) (string, error) {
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

func (d sqliteDriver) BuildUpdateOneStmt(q dialect.UpdateOneQuery) (string, error) {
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

func (*sqliteDriver) Config() *dialect.Config {
	return &dialect.Config{
		SupportLimitInUpdateStmt: true,
		SupportLimitInDeleteStmt: true,
		SupportFullJoin:          true,
		UseRowValueComparison:    true,
	}
}
