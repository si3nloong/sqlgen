package dialect_test

import (
	"testing"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	_ "github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect/mssql"
	_ "github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect/mysql"
	_ "github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect/postgres"
	_ "github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect/sqlite"
)

func TestBuildSelectOneStmt(t *testing.T) {
	for _, tc := range []struct{ name, single, composite string }{
		{"mysql", "SELECT a,COALESCE(b,0) FROM items WHERE a = ? LIMIT 1;", "SELECT a,COALESCE(b,0) FROM items WHERE (a,b) = (?,?) LIMIT 1;"},
		{"sqlite", "SELECT a,COALESCE(b,0) FROM items WHERE a = ? LIMIT 1;", "SELECT a,COALESCE(b,0) FROM items WHERE (a,b) = (?,?) LIMIT 1;"},
		{"postgres", "SELECT a,COALESCE(b,0) FROM items WHERE a = $1 LIMIT 1;", "SELECT a,COALESCE(b,0) FROM items WHERE (a,b) = ($1,$2) LIMIT 1;"},
		{"mssql", "SELECT TOP (1) a,COALESCE(b,0) FROM items WHERE a = @p1;", "SELECT TOP (1) a,COALESCE(b,0) FROM items WHERE a = @p1 AND b = @p2;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, ok := dialect.GetDialect(tc.name)
			if !ok {
				t.Skip("dialect excluded by build tags")
			}
			q := dialect.SelectOneQuery{Table: "items", Projections: []string{"a", "COALESCE(b,0)"}, KeyColumns: []string{"a"}}
			got, err := d.BuildSelectOneStmt(q)
			if err != nil || got != tc.single {
				t.Fatalf("got %q, %v; want %q", got, err, tc.single)
			}
			q.KeyColumns = append(q.KeyColumns, "b")
			got, err = d.BuildSelectOneStmt(q)
			if err != nil || got != tc.composite {
				t.Fatalf("got %q, %v; want %q", got, err, tc.composite)
			}
			q.KeyColumns = nil
			if _, err := d.BuildSelectOneStmt(q); err == nil {
				t.Fatal("missing primary key accepted")
			}
			q.KeyColumns = []string{"a"}
			q.Projections = nil
			if _, err := d.BuildSelectOneStmt(q); err == nil {
				t.Fatal("missing projections accepted")
			}
		})
	}
}
