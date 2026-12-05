package dialect

import (
	"database/sql/driver"
	"errors"
	"go/types"
	"io"
	"sync"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/compiler"
)

var (
	dialectMap     sync.Map
	defaultDialect = "mysql"

	ErrSkipMigration = errors.New("no migration required")
)

type UpFunc func(w io.Writer) error
type DownFunc func(w io.Writer) error

type GoExpr string

// Config selects the SQL features used by the database helper template.
// These settings describe generated behavior, not every feature a server supports.
type Config struct {
	SupportReturning         bool // INSERT uses RETURNING and scans the returned rows.
	SupportLimitInUpdateStmt bool
	SupportLimitInDeleteStmt bool
	SupportFullJoin          bool
	UseOutputInserted        bool // INSERT reads identity values with OUTPUT INSERTED.
	UseMergeUpsert           bool
	UseOnConflict            bool
	UseTop                   bool // SELECT/UPDATE/DELETE put the row limit after the verb.
	UseOffsetFetch           bool
	UseRowValueComparison    bool
	UseLockHints             bool
	SupportKeyLockModes      bool
	UsePostgresQuoting       bool
	UseUnicodeStringLiterals bool
	MaxInsertRows            int // Zero means no configured batch limit.
	MaxBindParams            int // Zero means no configured parameter limit.
}

// SelectOneQuery contains prepared SQL fragments, not Go source expressions.
// Table is an opaque SQL fragment and must be included unchanged: the generator
// may substitute a runtime table name. Projections and KeyColumns are already
// escaped according to the generator configuration. Placeholders must follow
// KeyColumns order, starting at 1.
type SelectOneQuery struct {
	Table       string
	Projections []string
	KeyColumns  []string
}

// UpdateOneQuery contains prepared SQL fragments, not Go source expressions.
// Table must be included unchanged to support runtime table names. Assignments
// contain escaped columns and SQL value expressions, with one argument each in
// assignment order. KeyColumns are escaped; their placeholders start at
// len(Assignments)+1, and follow KeyColumns order.
type UpdateOneQuery struct {
	Table       string
	Assignments []string
	KeyColumns  []string
}

type Dialect interface {
	// Config returns non-nil settings for generated database helpers.
	Config() *Config

	// BuildUpdateOneStmt builds a complete query, including its terminating semicolon.
	BuildUpdateOneStmt(UpdateOneQuery) (string, error)

	// BuildSelectOneStmt builds a complete query, including its terminating semicolon.
	BuildSelectOneStmt(SelectOneQuery) (string, error)

	// SQL driver name
	Driver() string
	// Argument string to escape SQL injection
	QuoteVar(n int) string
	VarRune() rune
	Var() string

	// Character to escape table, column name
	QuoteIdentifier(s string) string

	// Quote rune can be ' or " or `
	QuoteRune() rune

	// Column data types
	ColumnDataTypes() map[string]*ColumnType

	// To create migration
	Migrate(t *compiler.Table) (UpFunc, DownFunc)
}

type Column interface {
	DataType(column compiler.Column) string
	Scanner() GoExpr
	Valuer() GoExpr
	SQLScanner() (GoExpr, bool)
	SQLValuer() (GoExpr, bool)
}

type ColumnType struct {
	DataType   func(col GoColumn) string
	Scanner    string
	Valuer     string
	SQLScanner *string
	SQLValuer  *string
}

type GoColumn interface {
	// Go field name
	GoName() string

	// Go field path
	//	eg. A.nested.Field
	GoPath() string

	// Go actual type
	GoType() types.Type

	// Is it a go nullable type? such as
	// pointer, slice, map or chan
	GoNullable() bool

	// SQL column name
	ColumnName() string

	// SQL data type
	DataType() string

	// SQL default value, this can be
	// 	string, []byte, bool, int64, float64, sql.RawBytes
	Default() (driver.Value, bool)

	// Determine whether this column is auto increment or not
	AutoIncr() bool

	// Key is to identify whether column is primary or foreign key
	Key() bool

	// Column size that declared by user
	Size() int

	// CharacterMaxLength() (int64, bool)

	// NumericPrecision() (int64, bool)

	// DatetimePrecision() (int64, bool)
}

func RegisterDialect(name string, d Dialect) {
	if d == nil {
		panic("sqlgen: cannot register nil as dialect")
	}
	dialectMap.Store(name, d)
}

func GetDialect(name string) (Dialect, bool) {
	v, ok := dialectMap.Load(name)
	if !ok {
		return nil, ok
	}
	return v.(Dialect), ok
}

func DefaultDialect() Dialect {
	v, _ := dialectMap.Load(defaultDialect)
	return v.(Dialect)
}
