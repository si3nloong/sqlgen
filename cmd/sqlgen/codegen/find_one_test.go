package codegen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
)

type customFindDialect struct{ dialect.Dialect }

func (d customFindDialect) BuildSelectOneStmt(q dialect.SelectOneQuery) (string, error) {
	predicates := make([]string, len(q.KeyColumns))
	for i, column := range q.KeyColumns {
		predicates[i] = column + " = " + d.QuoteVar(i+1)
	}
	return "SELECT " + strings.Join(q.Projections, ",") + " FROM " + q.Table + " WHERE " + strings.Join(predicates, " AND ") + " FETCH FIRST 1 ROW ONLY;", nil
}

func (d customFindDialect) BuildUpdateOneStmt(q dialect.UpdateOneQuery) (string, error) {
	predicates := make([]string, len(q.KeyColumns))
	for i, column := range q.KeyColumns {
		predicates[i] = column + " = " + d.QuoteVar(len(q.Assignments)+i+1)
	}
	return "UPDATE " + q.Table + " SET " + strings.Join(q.Assignments, ",") + " WHERE " + strings.Join(predicates, " AND ") + " /* custom update */;", nil
}

func TestCustomDialectFindOneGeneration(t *testing.T) {
	base, ok := dialect.GetDialect("mysql")
	if !ok {
		t.Skip("mysql excluded by build tags")
	}
	dialect.RegisterDialect("custom_find_one", customFindDialect{base})
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module customfindtest\n\ngo 1.27\nrequire github.com/si3nloong/sqlgen v0.0.0\nreplace github.com/si3nloong/sqlgen => "+strconv.Quote(root)+"\n")
	write("model.go", "package models\ntype Item struct { ID int64 `sql:\",pk,auto_increment\"` }\ntype Pair struct { A int `sql:\",pk\"`; B string `sql:\",pk\"` }\nfunc (p Pair) TableName() string { return p.B }\n"+"type UpdateItem struct { ID int64 `sql:\",pk,auto_increment\"`; Value int }\ntype UpdatePair struct { A int `sql:\",pk\"`; B string `sql:\",pk\"`; Value int }\nfunc (p UpdatePair) TableName() string { return p.B }\n")

	cfg := DefaultConfig()
	cfg.Driver = "custom_find_one"
	cfg.Source = []string{filepath.Join(dir, "model.go")}
	cfg.QuoteIdentifier = true
	cfg.SkipModTidy = true
	cfg.Database.Dir = filepath.Join(dir, "db")
	cfg.Database.Package = "db"
	cfg.Database.Operator.Dir = cfg.Database.Dir
	cfg.Database.Operator.Package = "db"
	if err := Generate(cfg); err != nil {
		t.Fatal(err)
	}
	write("model_test.go", "package models\nimport (\"testing\"; \"reflect\")\n"+`
func TestQueries(t *testing.T) {
 q, args := (Item{ID:42}).FindOneByPKStmt()
 if q != "SELECT `+"`id` FROM `item` WHERE `id`"+` = ? FETCH FIRST 1 ROW ONLY;" || !reflect.DeepEqual(args, []any{int64(42)}) { t.Fatal(q,args) }
 p := Pair{A:7, B:"tenant_42"}
 q, args = p.FindOneByPKStmt()
 if q != "SELECT `+"`a`,`b` FROM tenant_42 WHERE `a` = ? AND `b`"+` = ? FETCH FIRST 1 ROW ONLY;" || !reflect.DeepEqual(args, []any{int64(7),"tenant_42"}) { t.Fatal(q,args) }
 p.B = "tenant_43"
 q, _ = p.FindOneByPKStmt()
 if q != "SELECT `+"`a`,`b` FROM tenant_43 WHERE `a` = ? AND `b`"+` = ? FETCH FIRST 1 ROW ONLY;" { t.Fatal(q) }
}
`)
	write("update_test.go", "package models\nimport (\"testing\"; \"reflect\")\n"+`
func TestUpdates(t *testing.T) {
 q, args := (UpdateItem{ID:42, Value:9}).UpdateOneByPKStmt()
 if q != "UPDATE `+"`update_item` SET `value` = ? WHERE `id`"+` = ? /* custom update */;" || !reflect.DeepEqual(args, []any{int64(9),int64(42)}) { t.Fatal(q,args) }
 p := UpdatePair{A:7, B:"tenant_42", Value:9}
 q, args = p.UpdateOneByPKStmt()
 if q != "UPDATE tenant_42 SET `+"`value` = ? WHERE `a` = ? AND `b`"+` = ? /* custom update */;" || !reflect.DeepEqual(args, []any{int64(9),int64(7),"tenant_42"}) { t.Fatal(q,args) }
 p.B = "tenant_43"
 q, _ = p.UpdateOneByPKStmt()
 if q != "UPDATE tenant_43 SET `+"`value` = ? WHERE `a` = ? AND `b`"+` = ? /* custom update */;" { t.Fatal(q) }
}
`)

	cmd := exec.Command("go", "test", "-mod=mod", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated custom dialect module: %v\n%s", err, output)
	}
}
