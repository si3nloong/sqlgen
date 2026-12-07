package examples

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen"
	"github.com/stretchr/testify/require"
)

func TestAll(t *testing.T) {
	const rootDir = "./testcase"

	require.NoError(t, codegen.Generate(&codegen.Config{
		Source:     []string{rootDir + "/**/*.go"},
		SkipHeader: true,
		// Driver:     codegen.Postgres,
		Database: &codegen.DatabaseConfig{
			Package: "mysqldb",
			Dir:     "./db/mysql",
		},
		// QuoteIdentifier: true,
		Exec: codegen.ExecConfig{
			SkipEmpty: false,
		},
		DataTypes: map[string]*codegen.DataType{
			"github.com/paulmach/orb.Point": {
				DataType:   "POINT NOT NULL",
				SQLScanner: toPtr("ST_AsBinary({{.}},4326)"),
				Scanner:    `github.com/paulmach/orb/encoding/ewkb.Scanner({{.}})`,
				SQLValuer:  toPtr("ST_GeomFromEWKB({{.}})"),
				Valuer:     `github.com/paulmach/orb/encoding/ewkb.Value({{.}},4326)`,
			},
			"github.com/gofrs/uuid/v5.UUID": {
				DataType: "UUID",
			},
			"encoding/json.Number": {
				DataType: "VARCHAR(20)",
				Scanner:  "github.com/si3nloong/sqlgen/examples/testcase/struct-field/json.Number({{.}})",
				Valuer:   "{{.}}.String()",
			},
		},
	}))

	require.NoError(t, codegen.Generate(&codegen.Config{
		Source:     []string{},
		SkipHeader: true,
		Driver:     codegen.Postgres,
		Database: &codegen.DatabaseConfig{
			Package: "postgresdb",
			Dir:     "./db/postgres",
		},
	}))

	require.NoError(t, codegen.Generate(&codegen.Config{
		Source:     []string{},
		SkipHeader: true,
		Driver:     codegen.Sqlite,
		Database: &codegen.DatabaseConfig{
			Package: "sqlite",
			Dir:     "./db/sqlite",
		},
	}))

	require.NoError(t, codegen.Generate(&codegen.Config{
		Source:     []string{},
		SkipHeader: true,
		Driver:     codegen.MsSQL,
		Database: &codegen.DatabaseConfig{
			Package: "mssql",
			Dir:     "./db/mssql",
		},
	}))

	// Re-generate all files
	if err := generateModel(t, rootDir); err != nil {
		t.Fatal(err)
	}
}

func toPtr[T any](v T) *T {
	return &v
}

func generateModel(t *testing.T, rootDir string) error {
	return filepath.Walk(rootDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}

		// if fileutil.IsDirEmptyFiles(path) {
		// 	return nil
		// }

		// Read result file
		expected, err := os.ReadFile(filepath.Join(path, codegen.DefaultGeneratedFile+".tpl"))
		if os.IsNotExist(err) {
			return nil
		} else if err != nil {
			return fmt.Errorf("%w, happened in directory %q", err, path)
		}

		actual, err := os.ReadFile(filepath.Join(path, codegen.DefaultGeneratedFile))
		if err != nil {
			return err
		}

		t.Run(fmt.Sprintf("Test %q is correct", path), func(t *testing.T) {
			require.Equal(t, expected, actual)
		})

		return nil
	})
}
