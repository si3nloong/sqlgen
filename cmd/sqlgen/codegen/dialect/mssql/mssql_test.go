package mssql

import (
	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	"go/types"
	"testing"
)

type column struct {
	dialect.GoColumn
	size     int
	identity bool
}

func (c column) Size() int          { return c.size }
func (c column) AutoIncr() bool     { return c.identity }
func (c column) GoType() types.Type { return types.Typ[types.Int64] }

func TestDialect(t *testing.T) {
	d, ok := dialect.GetDialect("mssql")
	if !ok {
		t.Fatal("not registered")
	}
	if d.Driver() != "mssql" || d.QuoteVar(12) != "@p12" || d.Var() != "@p%d" {
		t.Fatal(d)
	}
	if got := d.QuoteIdentifier("a]b"); got != "[a]]b]" {
		t.Fatal(got)
	}
	mappings := d.ColumnDataTypes()
	for name, want := range map[string]string{"bool": "bit", "int8": "smallint", "uint8": "tinyint", "uint16": "int", "int64": "bigint", "uint64": "decimal(20,0)", "float32": "real", "float64": "float(53)", "time.Time": "datetimeoffset", "[]byte": "varbinary(max)", "*": "nvarchar(max)"} {
		if got := mappings[name].DataType(column{}); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	if got := mappings["int64"].DataType(column{identity: true}); got != "bigint IDENTITY(1,1)" {
		t.Fatal(got)
	}
	for size, want := range map[int]string{0: "nvarchar(255)", 100: "nvarchar(100)", 4001: "nvarchar(max)"} {
		if got := mappings["string"].DataType(column{size: size}); got != want {
			t.Fatal(got)
		}
	}
}
