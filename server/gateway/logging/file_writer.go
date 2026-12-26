package logging

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/OleksUMD/go-file-context/utils"
)

type FileRotatorWriter struct {
	maxSize         int64
	maxBackups      int
	maxLogsLifespan int
	backupCount     int
	currentFileSize int64
	logFileBaseName string
	logFilesBaseDir string
	logFilesPath    string
	logsRootPath    string
	mu              sync.Mutex
	currentLogFile  *os.File
	discard         bool
}

type FileRotatorOptions struct {
	MaxSize         int64
	MaxBackups      int
	MaxLogsLifespan int
	Discard         bool
	LogFileBaseName string
	LogFilesBaseDir string
}

func NewFileRotatorWriter(options *FileRotatorOptions) *FileRotatorWriter {
	if options == nil {
		options = &FileRotatorOptions{}
	}
	var rotator FileRotatorWriter
	rotator.maxBackups = options.MaxBackups
	rotator.maxSize = options.MaxSize
	rotator.maxLogsLifespan = options.MaxLogsLifespan
	rotator.logFileBaseName = options.LogFileBaseName
	rotator.logFilesBaseDir = options.LogFilesBaseDir
	rotator.discard = options.Discard
	// limit max file size to 20 MB the default is 10 MB
	if rotator.maxSize <= 0 || rotator.maxSize > (20<<20) {
		rotator.maxSize = 10 << 20 // 10 MB
	}
	if rotator.maxLogsLifespan <= 0 || rotator.maxLogsLifespan > 100 {
		rotator.maxLogsLifespan = 30 // 10 MB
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
	return &rotator
}

func (fr *FileRotatorWriter) Setup() error {
	err := fr.buildPaths()
	if err != nil {
		return err
	}

	logFile, err := fr.openOrCreate()
	if err != nil {
		return err
	}
	fr.currentLogFile = logFile
	return nil
}

func (fr *FileRotatorWriter) buildPaths() error {
	if fr.discard {
		return nil
	}
	logDirName := "client_" + clientId
	logRelPath := filepath.Join(fr.logFilesBaseDir, time.Now().Format("2006-01-02"), logDirName)

	pluginRootDir, err := utils.GetPluginRootDir()
	if err != nil {
		return err
	}

	logAbsPath := filepath.Join(pluginRootDir, logRelPath)
	if err := os.MkdirAll(logAbsPath, os.ModePerm); err != nil {
		return err
	}
	fr.logFilesPath = logAbsPath
	fr.logsRootPath = filepath.Join(pluginRootDir, fr.logFilesBaseDir)
	return nil
}

func (fr *FileRotatorWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	if fr.discard {
		return len(p), nil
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
	fr.backupCount++
	logFile, err := fr.create()
	if err != nil {
		return err
	}
	fr.currentLogFile = logFile
	return nil
}

func (fr *FileRotatorWriter) openOrCreate() (*os.File, error) {
	if fr.discard {
		return nil, nil
	}
	var logFile *os.File
	var err error
	logFile, err = fr.open()
	if err != nil {
		return nil, err
	}
	if logFile != nil {
		fileInfo, err := logFile.Stat()
		if err != nil {
			return nil, err
		}
		if fileInfo.Size() < fr.maxSize {
			fr.currentFileSize = fileInfo.Size()
			return logFile, nil
		}
		fr.backupCount++
	}
	return fr.create()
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
	file, err := os.OpenFile(filepath.Join(fr.logFilesPath, fr.getCurrentLogName()), os.O_RDWR, 0o666)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return file, nil
}

func (fr *FileRotatorWriter) create() (*os.File, error) {
	if fr.discard {
		return nil, nil
	}
	fr.mu.Lock()
	defer fr.mu.Unlock()
	if fr.backupCount >= fr.maxBackups {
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
	if fr.currentLogFile == nil {
		return nil
	}
	return fr.currentLogFile.Close()
}

func (fr *FileRotatorWriter) LogsDir() string {
	return fr.logsRootPath
}

func (fr *FileRotatorWriter) LogLifeSpan() time.Duration {
	return time.Hour * 24 * time.Duration(fr.maxLogsLifespan)
}

func (fr *FileRotatorWriter) getCurrentLogName() string {
	return fmt.Sprintf("%s.%d.log", fr.logFileBaseName, fr.backupCount)
}

func cleanupLogsDir(ctx context.Context, path string, life time.Duration) error {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	logNamePattern := `^[0-9]{4}-[0-9]{2}-[0-9]{2}$`
	r := regexp.MustCompile(logNamePattern)
	for _, entry := range dirEntries {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		if !entry.IsDir() {
			continue
		}
		eName := entry.Name()
		if r.MatchString(eName) {
			parsedTime, err := time.Parse(time.DateOnly, eName)
			if err != nil {
				return err
			}
			res := time.Now().Compare(parsedTime.Add(life))
			if res > 0 {
				err := os.RemoveAll(filepath.Join(path, eName))
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}
