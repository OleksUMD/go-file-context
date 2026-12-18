package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHelpers(t *testing.T) {
	//
	invFileName := "some_invalid_go_file.go"
	valFileName := "some_valid_go_file.go"
	valFilePath, err := CreateValidGoFile(valFileName)
	assert.NoError(t, err)
	invFilePath, err := CreateInValidGoFile(invFileName)
	assert.NoError(t, err)

	// trying to create the same file again
	secValFilePath, err := CreateValidGoFile(valFileName)
	assert.NoError(t, err)
	assert.Equal(t, valFilePath, secValFilePath)
	CleanupPath(valFilePath)
	CleanupPath(invFilePath)
}
