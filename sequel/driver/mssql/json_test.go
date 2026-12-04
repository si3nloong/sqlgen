package mssql

import (
	"strings"
	"testing"
)

func TestJSONValue(t *testing.T) {
	value, err := JSONValue(map[string]string{"name": "你好"}).Value()
	if err != nil {
		t.Fatal(err)
	}
	str, ok := value.(string)
	if !ok || strings.TrimSpace(str) != `{"name":"你好"}` {
		t.Fatal(value)
	}
	value, err = JSONValue[any](nil).Value()
	if err != nil || value != nil {
		t.Fatal(value, err)
	}
	if _, err = JSONValue(make(chan int)).Value(); err == nil {
		t.Fatal("expected JSON encoding error")
	}
}
