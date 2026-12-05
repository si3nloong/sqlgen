package sequel

import (
	"context"
	"database/sql"
	"fmt"
	"io"
)

// For rename table name
type TableName struct{}

type (
	ConvertFunc[T any] func(T) any
	QueryFunc          func(placeholder string) string
	WhereClause        func(StmtWriter)
	// JoinClause writes a JOIN, including its leading space, using the shared
	// statement writer. SQL validity is checked by the database.
	JoinClause func(StmtWriter)
	SetClause  func(StmtWriter)
)

type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Databaser interface {
	DatabaseName() string
}

type Tabler interface {
	TableName() string
}

type Columner interface {
	Columns() []string
}

type SQLColumner interface {
	SQLColumns() []string
}

type Valuer interface {
	Values() []any
}

type Scanner interface {
	Addrs() []any
}

type PtrScanner[T any] interface {
	*T
	Scanner
}

type Keyer interface {
	HasPK()
}

type PrimaryKeyer interface {
	Keyer
	PK() (string, int, any)
}

type AutoIncrKeyer interface {
	PrimaryKeyer
	IsAutoIncr()
}

type AutoIncrKeyScanner interface {
	ScanAutoIncr(int64) error
}

type CompositeKeyer interface {
	Keyer
	CompositeKey() ([]string, []int, []any)
}

type KeyFinder interface {
	Keyer
	FindOneByPKStmt() (string, []any)
}

type KeyUpdater interface {
	Keyer
	UpdateOneByPKStmt() (string, []any)
}

type KeyDeleter interface {
	Keyer
	DeleteOneByPKStmt() (string, []any)
}

type SingleInserter interface {
	InsertOneStmt() (string, []any)
}

type SQLInsertColumner interface {
	InsertColumnsSQL() string
}

type SQLInsertPlaceholderer interface {
	InsertPlaceholdersSQL(row int) string
}

type Inserter interface {
	Tabler
	Columner
	Valuer
	SQLInsertColumner
	SQLInsertPlaceholderer
	InsertValues() []any
}

type ColumnConflicter interface {
	ConflictColumns() []string
}

type ColumnValuer interface {
	Tabler
	Columner
	Valuer
}

type KeyScanner interface {
	Keyer
	Tabler
	Columner
}

type KeyValuer interface {
	Keyer
	Tabler
	Columner
	Valuer
}

type KeyValueScanner[T any] interface {
	KeyValuer
	PtrScanner[T]
}

type KeyPtrScanner[T any] interface {
	KeyScanner
	PtrScanner[T]
}

type RowLevelLocker interface {
	SQLLock() string
}

type StmtWriter interface {
	io.Writer
	io.StringWriter
	fmt.Formatter
	Quote(v string) string
	Var(v any) string
	// Vars will group the values in parenthesis
	Vars(vals []any) string
}

type Stmt interface {
	StmtWriter
	Query() string
	Args() []any
	Reset()
}

type ColumnClause[T any] interface {
	ColumnName() string
	Value() T
}

type ColumnConvertClause[T any] interface {
	ColumnClause[T]
	Convert(T) any
}

type SQLColumnClause[T any] interface {
	ColumnConvertClause[T]
	SQLColumn(placeholder string) string
}

type OrderByClause interface {
	ColumnName() string
	Asc() bool
	Desc() bool
}
