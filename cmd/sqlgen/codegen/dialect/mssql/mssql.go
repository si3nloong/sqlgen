package mssql

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	"github.com/si3nloong/sqlgen/cmd/sqlgen/compiler"
)

type mssqlDriver struct{}

var _ dialect.Dialect = (*mssqlDriver)(nil)

func init() {
	dialect.RegisterDialect("mssql", &mssqlDriver{})
}

func (*mssqlDriver) Driver() string        { return "mssql" }
func (*mssqlDriver) Var() string           { return "@p%d" }
func (*mssqlDriver) VarRune() rune         { return '@' }
func (*mssqlDriver) QuoteVar(n int) string { return "@p" + strconv.Itoa(n) }
func (*mssqlDriver) QuoteIdentifier(v string) string {
	return "[" + strings.ReplaceAll(v, "]", "]]") + "]"
}
func (*mssqlDriver) QuoteRune() rune { return '[' }

// Migration generation is not implemented for this dialect.
func (*mssqlDriver) Migrate(*compiler.Table) (dialect.UpFunc, dialect.DownFunc) {
	return func(io.Writer) error { return dialect.ErrSkipMigration }, func(io.Writer) error { return dialect.ErrSkipMigration }
}

func (d mssqlDriver) BuildSelectOneStmt(q dialect.SelectOneQuery) (string, error) {
	if len(q.Projections) == 0 || len(q.KeyColumns) == 0 {
		return "", fmt.Errorf("sqlgen: find by primary key requires projections and key columns")
	}
	predicates := make([]string, len(q.KeyColumns))
	for i, column := range q.KeyColumns {
		predicates[i] = column + " = " + d.QuoteVar(i+1)
	}
	return "SELECT TOP (1) " + strings.Join(q.Projections, ",") + " FROM " + q.Table + " WHERE " + strings.Join(predicates, " AND ") + ";", nil
}
