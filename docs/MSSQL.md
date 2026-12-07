# Microsoft SQL Server

Select `mssql` in `sqlgen.yml`:

```yaml
driver: mssql
src:
  - ./models/*.go
quote_identifier: true
database:
  dir: ./db
  package: db
```

Install `github.com/microsoft/go-mssqldb` in your application and register its
`database/sql` driver:

```go
import (
    "database/sql"
    _ "github.com/microsoft/go-mssqldb"
)

conn, err := sql.Open("sqlserver", dsn)
```

`mssql` is sqlgen's dialect name; `sqlserver` is the connection driver name.
The generated code uses `@p1`, `@p2`, … parameters and bracket-quoted identifiers
when `quote_identifier` is enabled. SQL Server 2012 or later is required for
`OFFSET … FETCH` pagination.

Single inserts retrieve identity keys with `OUTPUT INSERTED`, since the connection
driver does not support `LastInsertId`. `InsertOne` returns `(sql.Result, error)`
and updates the model's identity field. Its result reports rows affected; do not
call `LastInsertId` on it. Batch inserts omit identity columns and return the
number of affected rows without populating each model's identity field.

Batch inserts split at 1,000 rows or 2,100 parameters. Upserts use `MERGE` with
`HOLDLOCK`, matching primary keys; `override` controls updates to existing rows.
Pass a transaction when a multi-batch insert or multi-row upsert must be atomic.

Go strings map to `nvarchar`, binary data to `varbinary(max)`, booleans to `bit`,
and `time.Time` to `datetimeoffset`. Collections and fallback JSON values use
`nvarchar(max)`. `uint64` maps to `decimal(20,0)` and is passed as decimal text to
preserve its full range. Custom type mappings remain configurable.

`SelectOneStmt` uses `TOP (1)`. `SelectStmt` uses `OFFSET … FETCH`, adding
`ORDER BY (SELECT NULL)` when pagination has no explicit ordering; provide an
`OrderBy` for stable pages. Update/delete limits use `TOP`. Direct update/delete
`OrderBy` clauses return an error because SQL Server does not support that syntax.
Row locks use `UPDLOCK` or `HOLDLOCK` table hints.

Migration generation is not implemented for this dialect. Identity inserts using
`OUTPUT` require a target table without enabled INSERT triggers; use a custom
statement with `OUTPUT INTO` for tables with such triggers.

See Microsoft's [Go driver documentation](https://learn.microsoft.com/en-us/sql/connect/golang/faq?view=sql-server-ver17)
for connection configuration and driver behavior.
