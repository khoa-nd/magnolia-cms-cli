package version

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInfo(t *testing.T) {
	info := Info()
	assert.Contains(t, info, "magcli")
	assert.Contains(t, info, Version)
	assert.Contains(t, info, Commit)
}

func TestShort(t *testing.T) {
	assert.Equal(t, Version, Short())
}
