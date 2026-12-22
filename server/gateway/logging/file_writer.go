package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"

	"github.com/OleksUMD/go-file-context/utils"
)

type FileRotatorWriter struct {
	maxSize         int64
	maxBackups      int
	backupCount     int
	currentFileSize int64
	logFileBaseName string
	logFilesBaseDir string
	logFilesPath    string
	mu              sync.Mutex
	currentLogFile  *os.File
}

type FileRotatorOptions struct {
	maxSize         int64
	maxBackups      int
	logFileBaseName string
	logFilesBaseDir string
}

func NewFileRotatorWriter(options *FileRotatorOptions) (*FileRotatorWriter, error) {
	var rotator FileRotatorWriter
	rotator.maxBackups = options.maxBackups
	rotator.maxSize = options.maxSize
	rotator.logFileBaseName = options.logFileBaseName
	rotator.logFilesBaseDir = options.logFilesBaseDir
	// limit max file size to 20 MB the default is 10 MB
	if rotator.maxSize <= 0 || rotator.maxSize > (20<<20) {
		rotator.maxSize = 10 << 20 // 10 MB
	}
	if rotator.maxBackups <= 0 {
		rotator.maxBackups = 5
	}
	if rotator.logFileBaseName == "" {
		rotator.logFileBaseName = "gcp_plugin_server"
	}
	if rotator.logFilesBaseDir == "" {
		rotator.logFilesBaseDir = "logs"
	}
	logAbsPath, err := createLogDir(rotator.logFilesBaseDir)
	if err != nil {
		return nil, err
	}
	rotator.logFilesPath = logAbsPath
	if err := rotator.openOrCreate(); err != nil {
		return nil, err
	}
	return &rotator, nil
}

func (fr *FileRotatorWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	pSize := int64(len(p))

	if (fr.currentFileSize + pSize) > fr.maxSize {
		if err := fr.Close(); err != nil {
			return 0, err
		}
		if err := fr.rotate(); err != nil {
			return 0, err
		}
	}
	fr.mu.Lock()
	defer fr.mu.Unlock()
	n, err = fr.currentLogFile.Write(p)
	fr.currentFileSize += pSize
	return n, err
}

func (fr *FileRotatorWriter) rotate() error {
	return nil
}

func (fr *FileRotatorWriter) openOrCreate() error {
	var logFile *os.File
	var err error
	logFile, err = fr.open()
	if err != nil {
		return err
	}
	if logFile == nil {
		logFile, err = fr.create()
		if err != nil {
			return err
		}
	}
	fr.currentLogFile = logFile
	return nil
}

func (fr *FileRotatorWriter) open() (*os.File, error) {
	dirEntries, err := os.ReadDir(fr.logFilesPath)
	if err != nil {
		return nil, err
	}

	subExpName := "back"
	logNamePattern := fmt.Sprintf(`%s\.(?P<%s>[1-9]+)\.log`, fr.logFileBaseName, subExpName)
	r := regexp.MustCompile(logNamePattern)

	var logs []string
	for _, entry := range dirEntries {
		if entry.IsDir() {
			continue
		}
		eName := entry.Name()
		if r.MatchString(eName) {
			logs = append(logs, eName)
		}
	}

	if len(logs) == 0 {
		return nil, nil
	}

	var lastLogName string

	for _, l := range logs {
		backupStrIdx := r.SubexpIndex(subExpName)
		backupStr := r.FindStringSubmatch(l)[backupStrIdx]
		backupNum, err := strconv.Atoi(backupStr)
		if err != nil {
			return nil, err
		}
		if backupNum == fr.maxBackups {
			lastLogName = l
			fr.backupCount = fr.maxBackups
			break
		}
		if backupNum > fr.backupCount && backupNum < fr.maxBackups {
			lastLogName = l
			fr.backupCount = backupNum
		}
	}
	if lastLogName == "" {
		return nil, nil
	}
	file, err := os.OpenFile(filepath.Join(fr.logFilesBaseDir, lastLogName), os.O_RDWR, 0o666)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (fr *FileRotatorWriter) create() (*os.File, error) {
	fr.mu.Lock()
	defer fr.mu.Unlock()
	if fr.backupCount == fr.maxBackups {
		fr.backupCount = 1
	}
	if fr.backupCount == 0 {
		fr.backupCount++
	}
	fr.currentFileSize = 0
	logFile, err := os.Create(filepath.Join(fr.logFilesPath, fr.getCurrentLogName()))
	if err != nil {
		return nil, err
	}
	fr.currentLogFile = logFile
	return logFile, nil
}

func (fr *FileRotatorWriter) Close() error {
	return fr.currentLogFile.Close()
}

func (fr *FileRotatorWriter) getCurrentLogName() string {
	return fmt.Sprintf("%s.%d.log", fr.logFileBaseName, fr.backupCount)
}

func createLogDir(logDirName string) (string, error) {
	pluginRootDir, err := utils.GetPluginRootDir()
	if err != nil {
		return "", err
	}
	logAbsPath := filepath.Join(pluginRootDir, logDirName)
	if err := os.MkdirAll(logAbsPath, os.ModePerm); err != nil {
		return "", err
	}
	return logAbsPath, nil
}
