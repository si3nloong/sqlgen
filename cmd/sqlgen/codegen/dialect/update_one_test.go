package dialect_test

import (
	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	"testing"
)

func TestBuildUpdateOneStmt(t *testing.T) {
	for _, name := range []string{"mysql", "sqlite", "postgres", "mssql"} {
		t.Run(name, func(t *testing.T) {
			d, ok := dialect.GetDialect(name)
			if !ok {
				t.Skip("dialect excluded by build tags")
			}
			q := dialect.UpdateOneQuery{Table: "items", Assignments: []string{"name = " + d.QuoteVar(1), "value = COALESCE(" + d.QuoteVar(2) + ",0)"}, KeyColumns: []string{"id"}}
			prefix := "UPDATE items SET " + q.Assignments[0] + "," + q.Assignments[1] + " WHERE "
			want := prefix + "id = " + d.QuoteVar(3) + ";"
			got, err := d.BuildUpdateOneStmt(q)
			if err != nil || got != want {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
			q.KeyColumns = append(q.KeyColumns, "tenant")
			want = prefix + "(id,tenant) = (" + d.QuoteVar(3) + "," + d.QuoteVar(4) + ");"
			if name == "mssql" {
				want = prefix + "id = @p3 AND tenant = @p4;"
			}
			got, err = d.BuildUpdateOneStmt(q)
			if err != nil || got != want {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
			q.KeyColumns = nil
			if _, err := d.BuildUpdateOneStmt(q); err == nil {
				t.Fatal("missing key accepted")
			}
			q.KeyColumns = []string{"id"}
			q.Assignments = nil
			if _, err := d.BuildUpdateOneStmt(q); err == nil {
				t.Fatal("missing assignments accepted")
			}
		})
	}
}
