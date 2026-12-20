package jrpc_server_test

import (
	"log"
	"os"
	"testing"

	"github.com/OleksUMD/go-file-context/utils"
)

func TestMain(m *testing.M) {
	tmpFileAbsPath, err := utils.CreateValidGoFile("test_jrpc_server_file.go")

	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if p := recover(); p != nil {
			utils.CleanupPath(tmpFileAbsPath)
		}
	}()
	code := m.Run()
	utils.CleanupPath(tmpFileAbsPath)
	os.Exit(code)
}
