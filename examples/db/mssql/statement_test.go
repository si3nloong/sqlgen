package mssql

import (
	"reflect"
	"testing"

	"github.com/si3nloong/sqlgen/sequel"
)

// Verify SQL Server syntax and argument ordering through the public statement
// and operator APIs. These examples run without a SQL Server connection.
func TestStatementOperators(t *testing.T) {
	id := sequel.PrimitiveColumn("id", int64(0))
	name := sequel.PrimitiveColumn("name", "")
	tests := []struct {
		name  string
		stmt  interface{ WriteSQL(sequel.Stmt) error }
		query string
		args  []any
	}{
		{
			name:  "ordered pagination",
			stmt:  SelectStmt{FromTable: "users", Where: And(GreaterThan(id, int64(10)), In(name, []string{"Ada", "Bob"})), OrderBy: []sequel.OrderByClause{Asc(name), Desc(id)}, Limit: 5, Offset: 10},
			query: "SELECT * FROM users WHERE (id > @p1 AND name IN (@p2,@p3)) ORDER BY name,id DESC OFFSET 10 ROWS FETCH NEXT 5 ROWS ONLY;",
			args:  []any{int64(10), "Ada", "Bob"},
		},
		{
			name:  "single row join",
			stmt:  SelectOneStmt{FromTable: "users u", Select: []string{"u.id", "p.name"}, Where: Equal(sequel.PrimitiveColumn("u.id", int64(0)), int64(42))}.LeftJoin("profiles p", OnColumn(ColumnRef("u.id"), ColumnRef("p.user_id"))),
			query: "SELECT TOP (1) u.id,p.name FROM users u LEFT JOIN profiles p ON u.id = p.user_id WHERE u.id = @p1;",
			args:  []any{int64(42)},
		},
		{
			name:  "update argument numbering",
			stmt:  UpdateStmt{Table: "users", Set: []sequel.SetClause{Set(name, "Ada")}, Where: In(id, []int64{42, 43}), Limit: 2},
			query: "UPDATE TOP (2) users SET name = @p1 WHERE id IN (@p2,@p3);",
			args:  []any{"Ada", int64(42), int64(43)},
		},
		{
			name:  "delete limit and predicate",
			stmt:  DeleteStmt{FromTable: "users", Where: Between(id, int64(10), int64(20)), Limit: 5},
			query: "DELETE TOP (5) FROM users WHERE id BETWEEN @p1 AND @p2;",
			args:  []any{int64(10), int64(20)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var w SqlStmt
			if err := tt.stmt.WriteSQL(&w); err != nil {
				t.Fatal(err)
			}
			if w.Query() != tt.query || !reflect.DeepEqual(w.Args(), tt.args) {
				t.Fatalf("got %q %#v; want %q %#v", w.Query(), w.Args(), tt.query, tt.args)
			}
		})
	}
}

func TestInvalidStatements(t *testing.T) {
	tests := []struct {
		name    string
		stmt    interface{ WriteSQL(sequel.Stmt) error }
		message string
	}{
		{"select table", SelectStmt{}, "missing table name for SELECT statement"},
		{"single select table", SelectOneStmt{}, "missing table name for SELECT statement"},
		{"update table", UpdateStmt{}, "missing table name for UPDATE statement"},
		{"delete table", DeleteStmt{}, "missing table name for DELETE FROM statement"},
		{"update ordering", UpdateStmt{Table: "users", OrderBy: []sequel.OrderByClause{sequel.OrderByColumn("id", true)}}, "mssql: UPDATE does not support ORDER BY"},
		{"delete ordering", DeleteStmt{FromTable: "users", OrderBy: []sequel.OrderByClause{sequel.OrderByColumn("id", true)}}, "mssql: DELETE does not support ORDER BY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var w SqlStmt
			w.WriteString("prefix " + w.Var("existing"))
			before := w.Query()
			err := tt.stmt.WriteSQL(&w)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("got %v, want %s", err, tt.message)
			}
			if w.Query() != before || !reflect.DeepEqual(w.Args(), []any{"existing"}) {
				t.Fatal("invalid statement changed writer")
			}
		})
	}
}
