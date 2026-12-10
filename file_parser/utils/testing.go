package utils

import (
	"errors"
	"log"
	"os"
	"path/filepath"
)

const validGoFile = `package testpackage

import (
  "fmt"
	"os"
)

const TestUnusedConst = "TestUnusedConst"
var TestUnusedVar = "TestUnusedVar"

type TestInterface interface {
  TestFunc()
}

type TestStruct struct {
  TestField string
}

func(ts *TestStruct) TestMethod() string {
  return "test_string"
}

func main() {
  fmt.Println("Temporary Test File")
}
	`
const invalidGoFile = `package testpackage

import "fmt"

const TestUnusedConst = "TestUnusedConst"
var TestUnusedVar = "TestUnusedVar"

typo TestInterface interface {
  TestFunc()
}

type TestStruct struct {
  TestField string
}

func main() {
  invalidDecl = "invalid variable declaration"
  fmt.Println("Temporary Test File")
}
	`

func CreateValidGoFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, validGoFile)
}

func CreateInValidGoFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, invalidGoFile)
}

func createTmpTestFile(fileName, body string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	absFilePath := filepath.Join(dir, fileName)
	file, err := os.Open(absFilePath)
	if err == nil {
		defer func() {
			_ = file.Close()
		}()
		return absFilePath, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	err = os.WriteFile(absFilePath, []byte(body), 0o644)
	if err != nil {
		return "", err
	}
	return absFilePath, nil
}

func CleanupPath(path string) {
	if path != "" {
		err := os.Remove(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Println(err)
		}
	}
}
