package mssql

import (
	"fmt"
	"time"

	"github.com/si3nloong/sqlgen/cmd/sqlgen/codegen/dialect"
	"github.com/si3nloong/sqlgen/cmd/sqlgen/internal/goutil"
	mssqltype "github.com/si3nloong/sqlgen/sequel/driver/mssql"
	"github.com/si3nloong/sqlgen/sequel/encoding"
	"github.com/si3nloong/sqlgen/sequel/sqltype"
)

func (s *mssqlDriver) ColumnDataTypes() map[string]*dialect.ColumnType {
	dataTypes := map[string]*dialect.ColumnType{
		"rune": {
			DataType: s.columnDataType("int"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Int32Scanner[int32, *int32], "{{elemType}}", "{{addr}}"),
		},
		"byte": {
			DataType: s.columnDataType("tinyint"),
			Valuer:   "{{goPath}}",
			Scanner:  "{{addrOfGoPath}}",
		},
		"string": {
			DataType: s.stringDataType,
			Valuer:   "(string)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.StringScanner[string, *string], "{{elemType}}", "{{addr}}"),
		},
		"bool": {
			DataType: s.columnDataType("bit", false),
			Valuer:   "(bool)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.BoolScanner[bool, *bool], "{{elemType}}", "{{addr}}"),
		},
		"int": {
			DataType: s.columnDataType("bigint", false),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.IntScanner[int, *int], "{{elemType}}", "{{addr}}"),
		},
		"int8": {
			DataType: s.columnDataType("smallint"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Int8Scanner[int8, *int8], "{{elemType}}", "{{addr}}"),
		},
		"int16": {
			DataType: s.columnDataType("smallint"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Int16Scanner[int16, *int16], "{{elemType}}", "{{addr}}"),
		},
		"int32": {
			DataType: s.columnDataType("int"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Int32Scanner[int32, *int32], "{{elemType}}", "{{addr}}"),
		},
		"int64": {
			DataType: s.columnDataType("bigint", false),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Int64Scanner[int64, *int64], "{{elemType}}", "{{addr}}"),
		},
		"uint": {
			DataType: s.columnDataType("bigint", false),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.UintScanner[uint, *uint], "{{elemType}}", "{{addr}}"),
		},
		"uint8": {
			DataType: s.columnDataType("tinyint"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Uint8Scanner[uint8, *uint8], "{{elemType}}", "{{addr}}"),
		},
		"uint16": {
			DataType: s.columnDataType("int"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Uint16Scanner[uint16, *uint16], "{{elemType}}", "{{addr}}"),
		},
		"uint32": {
			DataType: s.columnDataType("bigint"),
			Valuer:   "(int64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Uint32Scanner[uint32, *uint32], "{{elemType}}", "{{addr}}"),
		},
		"uint64": {
			DataType: s.columnDataType("decimal(20,0)"),
			Valuer:   "strconv.FormatUint(uint64({{goPath}}), 10)",
			Scanner:  goutil.GenericFuncName(encoding.Uint64Scanner[uint64, *uint64], "{{elemType}}", "{{addr}}"),
		},
		"float32": {
			DataType: s.columnDataType("real"),
			Valuer:   "(float64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Float32Scanner[float32, *float32], "{{elemType}}", "{{addr}}"),
		},
		"float64": {
			DataType: s.columnDataType("float(53)", int64(0)),
			Valuer:   "(float64)({{goPath}})",
			Scanner:  goutil.GenericFuncName(encoding.Float64Scanner[float64, *float64], "{{elemType}}", "{{addr}}"),
		},
		"time.Time": {
			DataType: s.columnDataType("datetimeoffset"),
			Valuer:   "(time.Time)({{goPath}})",
			Scanner:  goutil.GenericFunc(encoding.TimeScanner[*time.Time], "{{addr}}"),
		},
		"sql.RawBytes": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "database/sql.RawBytes({{goPath}})",
			Scanner:  "(*database/sql.RawBytes)({{addrOfGoPath}})",
		},
		"encoding/json.RawMessage": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(string)({{goPath}})",
			Scanner:  "({{addrOfGoPath}})",
		},
		"[...]rune": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "string({{goPath}}[:])",
			Scanner:  goutil.GenericFunc(encoding.RuneArrayScanner[rune], "{{goPath}}[:]", "{{len}}"),
		},
		"[...]byte": {
			DataType: s.columnDataType("varbinary(max)"),
			Valuer:   "{{goPath}}[:]",
			Scanner:  goutil.GenericFunc(encoding.ByteArrayScanner[byte], "{{goPath}}[:]", "{{len}}"),
		},
		"[]string": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.StringSlice[string]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.StringSlice[string]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]byte": {
			DataType: s.columnDataType("varbinary(max)"),
			Valuer:   "{{goPath}}",
			Scanner:  goutil.GenericFuncName(encoding.StringScanner[[]byte, *[]byte], "{{baseType}}", "{{addr}}"),
		},
		"[]bool": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.BoolSlice[bool]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.BoolSlice[bool]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]int": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.IntSlice[int]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.IntSlice[int]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]int8": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Int8Slice[int8]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Int8Slice[int8]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]int16": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Int16Slice[int16]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Int16Slice[int16]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]int32": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Int32Slice[int32]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Int32Slice[int32]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]int64": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Int64Slice[int64]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Int64Slice[int64]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]uint": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.UintSlice[uint]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.UintSlice[uint]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]uint8": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Uint8Slice[uint8]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Uint8Slice[uint8]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]uint16": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Uint16Slice[uint16]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Uint16Slice[uint16]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]uint32": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Uint32Slice[uint32]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Uint32Slice[uint32]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]uint64": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Uint64Slice[uint64]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Uint64Slice[uint64]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]float32": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Float32Slice[float32]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Float32Slice[float32]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"[]float64": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   "(" + goutil.GetTypeName(sqltype.Float64Slice[float64]{}) + "[{{elemType}}])({{goPath}})",
			Scanner:  "(*" + goutil.GetTypeName(sqltype.Float64Slice[float64]{}) + "[{{elemType}}])({{addrOfGoPath}})",
		},
		"*": {
			DataType: s.columnDataType("nvarchar(max)"),
			Valuer:   goutil.GenericFunc(mssqltype.JSONValue[any], "{{goPath}}"),
			Scanner:  goutil.GenericFunc(encoding.JSONScanner[any], "{{addr}}"),
		},
	}
	return dataTypes
}

func (*mssqlDriver) columnDataType(dataType string, _ ...any) func(dialect.GoColumn) string {
	return func(column dialect.GoColumn) string {
		if column.AutoIncr() {
			return dataType + " IDENTITY(1,1)"
		}
		return dataType
	}
}
func (*mssqlDriver) stringDataType(column dialect.GoColumn) string {
	size := column.Size()
	if size == 0 {
		size = 255
	}
	if size < 0 || size > 4000 {
		return "nvarchar(max)"
	}
	return fmt.Sprintf("nvarchar(%d)", size)
}
