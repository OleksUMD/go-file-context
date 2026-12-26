package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHelpers(t *testing.T) {
	//
	invGoFileName := "some_invalid_go_file.go"
	valGoFileName := "some_valid_go_file.go"
	invPyFileName := "some_invalid_go_file.py"
	valPyFileName := "some_valid_go_file.py"
	valGoFilePath, err := CreateValidGoFile(valGoFileName)
	assert.NoError(t, err)
	invGoFilePath, err := CreateInValidGoFile(invGoFileName)
	assert.NoError(t, err)

	valPyFilePath, err := CreateValidPyFile(valPyFileName)
	assert.NoError(t, err)
	invPyFilePath, err := CreateInValidPyFile(invPyFileName)
	assert.NoError(t, err)
	// trying to create the same file again
	secValFilePath, err := CreateValidGoFile(valGoFileName)
	assert.NoError(t, err)
	assert.Equal(t, valGoFilePath, secValFilePath)
	CleanupPath(valGoFilePath)
	CleanupPath(invGoFilePath)
	CleanupPath(valPyFilePath)
	CleanupPath(invPyFilePath)
	path, err := GetPluginRootDir()
	assert.NoError(t, err)
	assert.NotEmpty(t, path)
}
