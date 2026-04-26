package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRootCmd(t *testing.T) {
	cmd := rootCmd()
	assert.Equal(t, "clamp", cmd.Use)
	assert.Equal(t, "clamp resources for a command.", cmd.Short)
}
