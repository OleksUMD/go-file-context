package utils

import (
	"os"
	"path/filepath"
)

func GetPluginRootDir() (string, error) {
	bin, err := os.Executable()
	if err != nil {
		return "", err
	}
	binBase := filepath.Dir(bin)
	return filepath.Dir(binBase), nil
}
