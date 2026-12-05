//go:build !postgres
// +build !postgres

package postgres

import (
	"fmt"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
)

type postgresDriver struct{}

var (
	_ dialect.Dialect = (*postgresDriver)(nil)
)

func init() {
	dialect.RegisterDialect("postgres", &postgresDriver{})
}

func (*postgresDriver) Driver() string {
	return "postgres"
}

func (*postgresDriver) Var() string {
	return "$%d"
}

func (*postgresDriver) VarRune() rune {
	return '$'
}

func (s postgresDriver) QuoteVar(n int) string {
	return string(s.VarRune()) + strconv.Itoa(n)
}

func (*postgresDriver) QuoteIdentifier(v string) string {
	return strconv.Quote(v)
}

func (*postgresDriver) QuoteRune() rune {
	return '"'
}

func (d postgresDriver) BuildSelectOneStmt(q dialect.SelectOneQuery) (string, error) {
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

func (d postgresDriver) BuildUpdateOneStmt(q dialect.UpdateOneQuery) (string, error) {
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

func (*postgresDriver) Config() *dialect.Config {
	return &dialect.Config{
		SupportReturning:      true,
		SupportFullJoin:       true,
		UseOnConflict:         true,
		UseRowValueComparison: true,
		SupportKeyLockModes:   true,
		UsePostgresQuoting:    true,
	}
}
