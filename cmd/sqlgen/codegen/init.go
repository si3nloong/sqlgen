package codegen

import (
	"bytes"
	"fmt"
	"go/types"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/goccy/go-yaml"
	"golang.org/x/tools/imports"
)

func Init(cfg *Config) error {
	f, err := os.OpenFile(DefaultConfigFile, os.O_RDWR|os.O_CREATE|os.O_TRUNC, os.ModePerm)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := yaml.NewEncoder(f, yaml.WithComment(yaml.CommentMap{
		"$.src":               []*yaml.Comment{yaml.HeadComment(" Where are all the model files located? Globs are supported eg: src/**/*.go")},
		"$.driver":            []*yaml.Comment{yaml.HeadComment(` Optional: possibly values : "mysql", "postgres", "sqlite" or "mssql". Default value is "mysql".`)},
		"$.naming_convention": []*yaml.Comment{yaml.HeadComment(` Optional: possibly values : "snake_case", "camelCase" or "PascalCase". Default value is "snake_case".`)},
		"$.struct_tag":        []*yaml.Comment{yaml.HeadComment(` Optional: the struct tag for "sqlgen" to read from. Default is "sql".`)},
		"$.quote_identifier":  []*yaml.Comment{yaml.HeadComment(` Optional: whether to quote the table or column name. Default value is "false"`)},
		"$.strict":            []*yaml.Comment{yaml.HeadComment(` Optional: enables a wide range of type checking behavior that results in stronger guarantees of program correctness. Default value is "true".`)},
		"$.exec":              []*yaml.Comment{yaml.HeadComment(` Optional: where should the generated model code go?`)},
		"$.exec.skip_empty":   []*yaml.Comment{yaml.HeadComment(` Optional: whether to not generate codes for struct that has no field.`)},
		"$.database":          []*yaml.Comment{yaml.HeadComment(` Optional: where should the generated database code go?`)},
		"$.source_map":        []*yaml.Comment{yaml.HeadComment(` Optional: generate source map. Default value is "false".`)},
		"$.skip_mod_tidy":     []*yaml.Comment{yaml.HeadComment(` Optional: set to skip running "go mod tidy" when generating server code.`)},
		"$.skip_header":       []*yaml.Comment{yaml.HeadComment(` Optional: turn on to not generate any file header in generated files.`)},
		"$.data_types":        []*yaml.Comment{yaml.HeadComment(` Optional: configure column type mapping for go types.`)},
	})).Encode(cfg); err != nil {
		return err
	}

	return f.Close()
}

func renderTemplate(
	g *Generator,
	tmplName string,
	pkgPath string,
	pkgName string,
	dstDir string,
	dstFilename string,
) error {
	blr := new(bytes.Buffer)

	impPkg := NewPackage(pkgPath, pkgName)
	tmpl, err := template.New(tmplName).Funcs(template.FuncMap{
		"keyFinderMethod":  func() string { return methodName(sqlKeyFinder) },
		"keyUpdaterMethod": func() string { return methodName(sqlKeyUpdater) },
		"driver":           g.dialect.Driver,
		"config":           g.dialect.Config,
		"quote":            g.Quote,
		"quoteVar":         g.dialect.QuoteVar,
		"isStaticVar": func() bool {
			return g.dialect.QuoteVar(1) == g.dialect.QuoteVar(2)
		},
		"reserveImport": reserveImport(impPkg),
		"varRune": func() string {
			return strings.TrimSuffix(g.dialect.QuoteVar(0), "0")
		},
	}).ParseFS(codegenTemplates, "templates/"+tmplName)
	if err != nil {
		return err
	}

	if err := tmpl.Execute(blr, struct{}{}); err != nil {
		return err
	}

	w := new(bytes.Buffer)
	g.buildHeader(w)
	fprintfln(w, "package %s", pkgName)
	fmt.Fprintln(w)

	if len(impPkg.imports) > 0 {
		fprintfln(w, "import (")
		for _, pkg := range impPkg.imports {
			if filepath.Base(pkg.Path()) == pkg.Name() {
				fprintfln(w, strconv.Quote(pkg.Path()))
			} else {
				fprintfln(w, pkg.Name()+strconv.Quote(pkg.Path()))
			}
		}
		fprintfln(w, ")")
	}

	if _, err := io.Copy(w, blr); err != nil {
		return err
	}

	if err := os.MkdirAll(dstDir, os.ModePerm); err != nil {
		return err
	}
	fileDest := filepath.Join(dstDir, dstFilename)

	formatted, err := imports.Process(fileDest, w.Bytes(), &imports.Options{Comments: true})
	if err != nil {
		return err
	}

	slog.Info("Creating " + fileDest)
	if err := os.WriteFile(fileDest, formatted, os.ModePerm); err != nil {
		return err
	}
	return nil
}

func reserveImport(impPkgs *Package) func(pkgPath string, aliases ...string) string {
	return func(pkgPath string, aliases ...string) string {
		name := filepath.Base(pkgPath)
		if len(aliases) > 0 {
			name = aliases[0]
		}
		impPkgs.Import(types.NewPackage(pkgPath, name))
		return ""
	}
}
