package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintJSON(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]string{"key": "value"}
	err := PrintJSON(&buf, data)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), `"key": "value"`)
}

func TestTable(t *testing.T) {
	var buf bytes.Buffer
	tbl := NewTable(&buf, "NAME", "VALUE")
	tbl.Row("foo", "bar")
	tbl.Row("baz", "qux")
	require.NoError(t, tbl.Flush())

	out := buf.String()
	assert.Contains(t, out, "NAME")
	assert.Contains(t, out, "foo")
	assert.Contains(t, out, "baz")
}
