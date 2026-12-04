---
name: sqlgen
description: Use and maintain github.com/si3nloong/sqlgen, the Go struct-based SQL code generator. Apply when defining sqlgen models and configuration, generating database helpers, using its generated APIs, or fixing its compiler, templates, dialects, and runtime packages. Excludes sqlc and unrelated tools named sqlgen.
---

# sqlgen

Help users build database code from Go structs and maintain the generator that produces it. sqlgen uses Go types, generated methods, generics, and `database/sql`; it is a code generator rather than an ORM. Preserve its emphasis on compile-time work and low runtime overhead.

## Establish the project context

Determine whether the request concerns an application using sqlgen or development of sqlgen itself. Inspect the relevant models, configuration, generated files, and module versions before choosing APIs or changing code.

Paths below are relative to the sqlgen repository root. In an application repository, use its installed version and generated output as the authority. If the source is unavailable, request only the relevant configuration, model, or generated signature needed to resolve uncertainty; do not invent an API from an older example.

Prefer executable source and tests over prose when they disagree. Some documentation contains older configuration keys and method signatures. `CONTRIBUTING.md` also contains unrelated gopherize instructions, and the root Makefile's build target points to a nonexistent root `main.go`; neither is a reliable build recipe for this checkout.

## Model and configuration workflow

1. Identify the target driver and existing configuration. Implemented dialects are `mysql`, `postgres`, and `sqlite`. The `mssql` constant and initializer choice do not establish an implemented dialect.
2. Define or update Go structs and tags, then generate their methods. Keep application logic outside generated files.
3. Inspect generated SQL, arguments, scanners, and signatures for the affected model. Compile the consuming package and exercise the relevant behavior.

Configuration is discovered in the current working directory, in this order: `sqlgen.yml`, `.sqlgen.yml`, `.sqlgen.yaml`, `sqlgen.yaml`. Use the caller's working directory deliberately because source and output locations depend on it.

A small configuration for a MySQL application is:

```yaml
src:
  - ./model/**/*.go
driver: mysql
struct_tag: sql
naming_convention: snake_case
quote_identifier: true
exec:
  filename: generated.go
database:
  dir: db
  package: db
  filename: db.go
```

Adapt the driver and paths to the user's project. `cmd/sqlgen/codegen/config.go` defines the actual YAML schema and defaults. In particular, identifier quoting uses `quote_identifier`, not the older documented `skip_escape` key. Generation runs `go mod tidy` unless `skip_mod_tidy: true`; account for module-file changes when regenerating.

Use the configured struct tag, which defaults to `sql`. Common model conventions include:

- `sql:"customer_name"` to override a column name.
- `sql:",pk"` or `sql:",primary_key"` for a primary key; multiple tagged fields define a composite key.
- `sql:",pk,auto_increment"` for an auto-incrementing primary key.
- `sql:",readonly"` for a field excluded from inserts.
- A marker field such as ``_ sequel.TableName `sql:"custom_table"` `` to set the table name (see `examples/testcase/schema/table-name/model.go`).

Check `cmd/sqlgen/compiler/parser.go`, `compiler/tag.go`, and the closest fixture under `examples/testcase/` for less common tags, embedded types, pointers, aliases, custom scanners, and serializers. Avoid assuming every option listed in older documentation is implemented. `sql.Scanner` and `database/sql/driver.Valuer` are the relevant standard interfaces for custom database conversions. Configured type overrides use `data_types` entries with `data_type`, `scan`, `value`, and optional `sql_scan` and `sql_value`; verify the template expression against an existing fixture before adding one.

## Run generation and use the output

With the CLI installed, run these from the application's module directory as appropriate:

```sh
sqlgen                         # Generate using discovered configuration.
sqlgen -c sqlgen.yml            # Generate using an explicit configuration.
sqlgen generate './model/**/*.go'
```

The `generate` subcommand accepts exactly one source argument and replaces the configured source list. Quote glob patterns so the shell does not expand them into multiple arguments. In the current CLI, `-c` belongs to the root command; use `sqlgen -c path/to/config.yml` for explicit configuration rather than assuming `generate -c` works. The declared `generate --watch` and `--force` flags currently have no implemented behavior.

For work on this repository, execute the local CLI with `go run ./cmd/sqlgen` from its root, or build it with `go build -o /tmp/sqlgen ./cmd/sqlgen`. Avoid an installed binary when validating changes to the local generator.

Generated model methods and generated database helpers work together. Inspect the actual output before using insert, upsert, primary-key lookup, update, delete, or pagination helpers; do not infer signatures or generic constraints from the README alone. Preserve argument ordering and the alignment between columns, values, and scan destinations. Auto-increment and readonly fields can make insert columns differ from the full column list.

Use bound parameters for values. MySQL and SQLite use `?`; PostgreSQL uses numbered placeholders such as `$1`, including continuous numbering across compound expressions and multiple rows. Identifier quoting and SQL capabilities also differ by dialect. Review the relevant dialect implementation and generated helper tests before transferring SQL behavior between drivers.

`sqlgen migrate '<source>' <output-directory>` writes SQL migration files; it does not apply them to a database. Review the generated up/down SQL and existing destination files before replacing or executing migrations. A request to generate code does not imply applying schema changes.

## Maintain the generator

Use this map to locate the source of a change:

| Concern | Source |
| --- | --- |
| CLI behavior | `cmd/sqlgen/main.go`, `generate.go`, `init.go`, `migrate.go` |
| Configuration and defaults | `cmd/sqlgen/codegen/config.go` |
| Go AST/types, tags, model discovery | `cmd/sqlgen/compiler/` |
| Generation orchestration and model methods | `cmd/sqlgen/codegen/codegen.go`, `generate.go` |
| Database helpers and operators | `cmd/sqlgen/codegen/templates/` |
| SQL types, placeholders, quoting, migrations | `cmd/sqlgen/codegen/dialect/{mysql,postgres,sqlite}/` |
| Runtime interfaces and conversions | `sequel/`, including `sequel/encoding/` and `sequel/types/` |
| Model fixtures and expected output | `examples/testcase/` |
| Generated helper examples and SQL rendering tests | `examples/db/{mysql,postgres,sqlite}/` |

Fix generator behavior at its source, then regenerate affected artifacts. `cmd/sqlgen/codegen/templates/*.go.tpl` are executable templates; `examples/testcase/**/generated.go.tpl` files are golden expected outputs. Treat these roles differently: update a golden file only after reviewing the intended change in emitted code. Generated files can lack the usual header when `skip_header` is enabled.

For shared template changes, consider all three dialects and the Go-version-specific database template. Preserve runtime interface compatibility with generated models and helpers. Changes involving conversions should cover nil and non-nil pointers, SQL NULL, and custom Scanner/Valuer behavior when relevant; SQL changes should check rendered statements and argument order, not just successful compilation.

## Validate changes

Read `go.work` and the module files for the required Go version. This checkout declares Go 1.27 and has three modules: the root runtime, `cmd/sqlgen`, and `examples`. A root `go test ./...` does not cover the nested modules.

Choose checks based on the changed behavior. From the repository root:

```sh
go test ./...                                      # Root runtime packages.
go test ./cmd/sqlgen/...                           # CLI, compiler, generator, dialects.
go test ./examples/db/...                          # SQL rendering and operator tests.
go test ./cmd/sqlgen/codegen -run '^TestDatabaseTemplate$' -count=1
```

`TestDatabaseTemplate` renders, compiles, and exercises generated database code for all three dialects in a temporary module. Use it for database template changes.

For model generation changes, `go test ./examples/testdata_test.go` regenerates checked-in model and database outputs and compares the model outputs with their `.tpl` goldens. Inspect the working tree first and review the resulting diff afterward; this test writes files and may tidy module dependencies.

`go test ./examples/testcase/...` covers generated API integration and round trips. MySQL tests use `SQLGEN_MYSQL_DSN` or a disposable Docker container; `SQLGEN_REQUIRE_MYSQL=1` makes unavailable MySQL infrastructure fail instead of skip. Use a dedicated test database. SQLite tests use `go-sqlite3` and require a suitable CGO toolchain. Report skipped integration coverage accurately.

For a skill or documentation-only edit, validate the changed text and references without regenerating code or running database tests. For code changes, report what changed, the checks actually run, and any remaining coverage gaps.
