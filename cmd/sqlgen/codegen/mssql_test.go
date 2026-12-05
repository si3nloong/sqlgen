package codegen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// Exercise the complete pipeline, including compiled generated model methods and
// the database wrappers (generic methods), not just SQL template fragments.
func TestMSSQLGeneration(t *testing.T) {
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
	write("go.mod", "module mssqltest\n\ngo 1.27\nrequire github.com/si3nloong/sqlgen v0.0.0\nreplace github.com/si3nloong/sqlgen => "+strconv.Quote(root)+"\n")
	write("model.go", "package models\nimport \"time\"\ntype Item struct { ID int64 `sql:\",pk,auto_increment\"`; Name string; Large uint64; Created time.Time; Data []byte; Tags []string; Meta map[string]string }\ntype Pair struct { A int `sql:\",pk\"`; B string `sql:\",pk\"`; Value int }\n")
	cfg := DefaultConfig()
	cfg.Driver = MsSQL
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
	write("model_test.go", `package models
import ("testing"; "strings"; "reflect"; "github.com/si3nloong/sqlgen/sequel")
var _ sequel.Inserter = Item{}
func TestGenerated(t *testing.T) {
 v:=Item{Name:"a"};q,args:=v.InsertOneStmt()
 if !strings.Contains(q,"OUTPUT INSERTED.[id] VALUES (@p1,@p2,@p3,@p4,@p5,@p6)") || len(args)!=6 {t.Fatal(q,args)}
 if v.InsertPlaceholdersSQL(1)!="(@p7,@p8,@p9,@p10,@p11,@p12)" {t.Fatal(v.InsertPlaceholdersSQL(1))}
 if v.InsertValues()[1]!="0" {t.Fatal(v.InsertValues())}
 p:=Pair{A:1,B:"b",Value:2};q,args=p.FindOneByPKStmt()
 if q!="SELECT TOP (1) [a],[b],[value] FROM [pair] WHERE [a] = @p1 AND [b] = @p2;" {t.Fatal(q)}
 q,args=p.UpdateOneByPKStmt()
 if q!="UPDATE [pair] SET [value] = @p1 WHERE [a] = @p2 AND [b] = @p3;" || !reflect.DeepEqual(args,[]any{int64(2),int64(1),"b"}) {t.Fatal(q,args)}
}
`)
	cmd := exec.Command("go", "test", "-mod=mod", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated mssql module: %v\n%s", err, output)
	}
}
