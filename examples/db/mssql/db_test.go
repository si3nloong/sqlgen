package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/si3nloong/sqlgen/sequel"
)

// A real database/sql row pipeline with controlled results and captured SQL.
type recorder struct {
	query string
	args  []any
	count int
	calls int
}

func (r *recorder) ExecContext(_ context.Context, q string, args ...any) (sql.Result, error) {
	r.query = q
	r.args = args
	r.calls++
	return driver.RowsAffected(1), nil
}
func (r *recorder) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	db := sql.OpenDB(connector{r})
	rows, err := db.QueryContext(ctx, q, args...)
	db.Close()
	return rows, err
}
func (r *recorder) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	db := sql.OpenDB(connector{r})
	row := db.QueryRowContext(ctx, q, args...)
	db.Close()
	return row
}

type connector struct{ r *recorder }

func (c connector) Connect(context.Context) (driver.Conn, error) { return connection{c.r}, nil }
func (c connector) Driver() driver.Driver                        { return testDriver{} }

type testDriver struct{}

func (testDriver) Open(string) (driver.Conn, error) { return nil, errors.New("unused") }

type connection struct{ r *recorder }

func (connection) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (connection) Close() error                        { return nil }
func (connection) Begin() (driver.Tx, error)           { return nil, errors.New("unused") }
func (c connection) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	c.r.query = q
	c.r.calls++
	c.r.args = nil
	for _, a := range args {
		c.r.args = append(c.r.args, a.Value)
	}
	return &testRows{remaining: c.r.count}, nil
}

type testRows struct{ remaining int }

func (*testRows) Columns() []string { return []string{"id"} }
func (*testRows) Close() error      { return nil }
func (r *testRows) Next(dest []driver.Value) error {
	if r.remaining == 0 {
		return io.EOF
	}
	dest[0] = int64(r.remaining)
	r.remaining--
	return nil
}

type model struct{ ID int64 }

func (model) TableName() string        { return "items" }
func (model) Columns() []string        { return []string{"id"} }
func (m model) Values() []any          { return []any{m.ID} }
func (model) HasPK()                   {}
func (m model) PK() (string, int, any) { return "id", 0, m.ID }
func (m *model) Addrs() []any          { return []any{&m.ID} }

type noTable struct{ ID int64 }

func (m *noTable) Addrs() []any { return []any{&m.ID} }

func TestPlaceholders(t *testing.T) {
	if got := new(SqlStmt).Quote("你好's"); got != "N'你好''s'" {
		t.Fatal(got)
	}
	for _, offset := range []int{0, 8, 9, 98, 99, 100} {
		for _, count := range []int{0, 1, 2, 99, 100, 101} {
			var expected []string
			for i := 0; i < count; i++ {
				expected = append(expected, fmt.Sprintf("@p%d", offset+i+1))
			}
			if got := sqlPlaceholders(count, offset); got != strings.Join(expected, ",") {
				t.Fatalf("%d/%d: %s", offset, count, got)
			}
		}
	}
	s := AcquireStmt()
	defer ReleaseStmt(s)
	if s.Var(1) != "@p1" || s.Vars([]any{2, 3}) != "(@p2,@p3)" || s.Var(4) != "@p4" {
		t.Fatal(s.Args())
	}
}
func TestStatements(t *testing.T) {
	cases := []struct {
		stmt interface{ WriteSQL(sequel.Stmt) error }
		want string
	}{
		{SelectStmt{FromTable: "items", Limit: 10, Offset: 20}, "SELECT * FROM items ORDER BY (SELECT NULL) OFFSET 20 ROWS FETCH NEXT 10 ROWS ONLY;"},
		{SelectStmt{FromTable: "items", Offset: 20}, "SELECT * FROM items ORDER BY (SELECT NULL) OFFSET 20 ROWS;"},
		{SelectOneStmt{FromTable: "items"}, "SELECT TOP (1) * FROM items;"},
		{DeleteStmt{FromTable: "items", Limit: 5}, "DELETE TOP (5) FROM items;"},
		{UpdateStmt{Table: "items", Limit: 5, Set: []sequel.SetClause{func(w sequel.StmtWriter) { w.WriteString("name = " + w.Var("a")) }}}, "UPDATE TOP (5) items SET name = @p1;"},
	}
	for _, c := range cases {
		s := AcquireStmt()
		if err := c.stmt.WriteSQL(s); err != nil {
			t.Fatal(err)
		}
		if s.Query() != c.want {
			t.Errorf("got %q want %q", s.Query(), c.want)
		}
		ReleaseStmt(s)
	}
	if LockForUpdate.String() != "WITH (UPDLOCK, ROWLOCK)" || LockForShare.String() != "WITH (HOLDLOCK, ROWLOCK)" {
		t.Fatal(LockForUpdate, LockForShare)
	}
}

type item struct {
	ID   int64
	Name string
}

func (item) TableName() string                    { return "items" }
func (item) Columns() []string                    { return []string{"id", "name"} }
func (v item) Values() []any                      { return []any{v.ID, v.Name} }
func (item) HasPK()                               {}
func (v item) PK() (string, int, any)             { return "id", 0, v.ID }
func (v *item) Addrs() []any                      { return []any{&v.ID, &v.Name} }
func (item) IsAutoIncr()                          {}
func (v *item) ScanAutoIncr(id int64) error       { v.ID = id; return nil }
func (item) InsertColumnsSQL() string             { return "(name)" }
func (v item) InsertValues() []any                { return []any{v.Name} }
func (item) InsertPlaceholdersSQL(row int) string { return "(" + wrapVar(row+1) + ")" }
func (v item) InsertOneStmt() (string, []any) {
	return "INSERT INTO items (name) OUTPUT INSERTED.id VALUES (@p1);", []any{v.Name}
}

func TestInsertIdentityAndBatch(t *testing.T) {
	r := &recorder{count: 42}
	v := item{Name: "hello"}
	if _, err := InsertOne(context.Background(), r, &v); err != nil {
		t.Fatal(err)
	}
	if v.ID != 42 || !strings.Contains(r.query, "OUTPUT INSERTED.id") {
		t.Fatal(v, r.query)
	}
	r = &recorder{}
	if _, err := Insert(context.Background(), r, []item{{Name: "a"}, {Name: "b"}}); err != nil {
		t.Fatal(err)
	}
	if r.query != "INSERT INTO items (name) VALUES (@p1),(@p2);" || !reflect.DeepEqual(r.args, []any{"a", "b"}) {
		t.Fatal(r.query, r.args)
	}
	r = &recorder{}
	if _, err := Insert(context.Background(), r, make([]item, 1001)); err != nil {
		t.Fatal(err)
	}
	if r.calls != 2 || len(r.args) != 1 || r.query != "INSERT INTO items (name) VALUES (@p1);" {
		t.Fatal(r.calls, r.query)
	}
}
func TestUpsert(t *testing.T) {
	r := &recorder{}
	v := item{ID: 1, Name: "a"}
	if _, err := UpsertOne(context.Background(), r, &v, true); err != nil {
		t.Fatal(err)
	}
	want := "MERGE INTO items WITH (HOLDLOCK) AS target USING (VALUES (@p1,@p2)) AS source (id,name) ON target.id = source.id WHEN MATCHED THEN UPDATE SET target.name = source.name WHEN NOT MATCHED THEN INSERT (name) VALUES (source.name);"
	if r.query != want {
		t.Fatal(r.query)
	}
	if _, err := Upsert[item, *item](context.Background(), r, []item{v}, false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(r.query, "WHEN MATCHED") {
		t.Fatal(r.query)
	}
}

type composite struct{ A, B, Value int64 }

func (composite) TableName() string { return "pairs" }
func (composite) Columns() []string { return []string{"a", "b", "value"} }
func (v composite) Values() []any   { return []any{v.A, v.B, v.Value} }
func (composite) HasPK()            {}
func (v composite) CompositeKey() ([]string, []int, []any) {
	return []string{"a", "b"}, []int{0, 1}, []any{v.A, v.B}
}
func (v *composite) Addrs() []any { return []any{&v.A} }
func TestKeys(t *testing.T) {
	r := &recorder{count: 1}
	v := composite{A: 1, B: 2, Value: 3}
	if err := FindByPK(context.Background(), r, &v); err != nil {
		t.Fatal(err)
	}
	if r.query != "SELECT TOP (1) a,b,value FROM pairs WHERE a = @p1 AND b = @p2;" {
		t.Fatal(r.query)
	}
	if _, err := UpdateByPK(context.Background(), r, v); err != nil {
		t.Fatal(err)
	}
	if r.query != "UPDATE pairs SET value = @p1 WHERE a = @p2 AND b = @p3;" || !reflect.DeepEqual(r.args, []any{int64(3), int64(1), int64(2)}) {
		t.Fatal(r.query, r.args)
	}
	if _, err := DeleteByPK(context.Background(), r, v); err != nil {
		t.Fatal(err)
	}
	if r.query != "DELETE FROM pairs WHERE a = @p1 AND b = @p2;" {
		t.Fatal(r.query)
	}

}

func TestPagination(t *testing.T) {
	r := Paginate[model, *model](PaginateStmt{Limit: 5, OrderBy: []sequel.OrderByClause{sequel.OrderByColumn("id", true)}, Where: func(w sequel.StmtWriter) { w.WriteString("id <> " + w.Var(0)) }})
	s := AcquireStmt()
	defer ReleaseStmt(s)
	if err := r.writePage(s, model{ID: 7}, true, false); err != nil {
		t.Fatal(err)
	}
	if s.Query() != "SELECT id FROM items WHERE (id <> @p1) AND ((id >= @p2)) ORDER BY id ASC OFFSET 0 ROWS FETCH NEXT 6 ROWS ONLY;" {
		t.Fatal(s.Query())
	}
	s.Reset()
	c := Paginate[composite, *composite](PaginateStmt{Limit: 2})
	if err := c.writePage(s, composite{A: 1, B: 2}, true, true); err != nil {
		t.Fatal(err)
	}
	if s.Query() != "SELECT a,b,value FROM pairs WHERE ((a < @p1) OR (a = @p2 AND b <= @p3)) ORDER BY a DESC,b DESC OFFSET 0 ROWS FETCH NEXT 3 ROWS ONLY;" {
		t.Fatal(s.Query())
	}
}

func TestBoundDatabaseMethods(t *testing.T) {
	r := &recorder{count: 42}
	database := sql.OpenDB(connector{r})
	t.Cleanup(func() { database.Close() })
	conn, err := database.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	bound := NewDB(conn)
	value := item{Name: "Ada"}
	result, err := bound.InsertOne(t.Context(), &value)
	if err != nil {
		t.Fatal(err)
	}
	if value.ID != 42 || r.query != "INSERT INTO items (name) OUTPUT INSERTED.id VALUES (@p1);" || !reflect.DeepEqual(r.args, []any{"Ada"}) {
		t.Fatal(value, r.query, r.args)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		t.Fatal(n, err)
	}

	r.count = 1
	found, err := bound.QueryOneStmt[model, *model](t.Context(), func(model) SelectOneStmt {
		return SelectOneStmt{Where: Equal(sequel.PrimitiveColumn("id", int64(0)), int64(1))}
	})
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != 1 || r.query != "SELECT TOP (1) id FROM items WHERE id = @p1;" || !reflect.DeepEqual(r.args, []any{int64(1)}) {
		t.Fatal(found, r.query, r.args)
	}
}
