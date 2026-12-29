package utils

import (
	"errors"
	"log"
	"os"
	"path/filepath"
)

func CreateValidGoFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, validGoFile)
}

func CreateInValidGoFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, invalidGoFile)
}

func CreateValidPyFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, validPyFile)
}

func CreateInValidPyFile(fileName string) (string, error) {
	return createTmpTestFile(fileName, invalidPyFile)
}

func createTmpTestFile(fileName, body string) (string, error) {
	dir, err := GetPluginRootDir()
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
