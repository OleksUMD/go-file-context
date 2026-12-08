package jrpc_server_test

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	tmpFileAbsPath, err := createTmpTestFile()

	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if p := recover(); p != nil {
			cleanup(tmpFileAbsPath)
		}
	}()
	code := m.Run()
	cleanup(tmpFileAbsPath)
	os.Exit(code)
}

func createTmpTestFile() (string, error) {
	fileName := "test_file.go"
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	absFilePath := filepath.Join(dir, fileName)
	file, err := os.Open(absFilePath)
	if err == nil {
		defer file.Close()
		return absFilePath, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	fileBody := `package main

import "fmt"

const TestUnusedConst = "TestUnusedConst"

func main() {
  fmt.Println("Temporary Test File")
}
	`
	err = os.WriteFile(absFilePath, []byte(fileBody), 0o644)
	if err != nil {
		return "", err
	}
	return absFilePath, nil
}

func cleanup(path string) {
	if path != "" {
		err := os.Remove(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Println(err)
		}
	}
}
