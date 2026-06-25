package store

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	configFileName       = "config.json"
	appDataDirName       = "Persona OS"
	legacyAppDataDirName = "persona-os"
)

type appConfig struct {
	DataPath  string `json:"dataPath"`
	LastRoute string `json:"lastRoute"`
}

func defaultConfigDir() string {
	if dir := os.Getenv("DATA_DIR"); dir != "" {
		return dir
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	migrateLegacyConfigDir(configDir)
	return filepath.Join(configDir, appDataDirName)
}

func migrateLegacyConfigDir(configDir string) {
	newDir := filepath.Join(configDir, appDataDirName)
	if _, err := os.Stat(newDir); err == nil {
		return
	} else if !os.IsNotExist(err) {
		panic(err)
	}

	legacyDir := filepath.Join(configDir, legacyAppDataDirName)
	if _, err := os.Stat(legacyDir); os.IsNotExist(err) {
		return
	} else if err != nil {
		panic(err)
	}

	if err := os.Rename(legacyDir, newDir); err != nil {
		panic(fmt.Errorf("migrate legacy data directory: %w", err))
	}
}

func normalizeConfigDataPath(cfg *appConfig) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return
	}

	resolved, err := resolveDataPath(cfg.DataPath)
	if err != nil {
		return
	}

	newPath := filepath.Join(configDir, appDataDirName)
	legacyPath := filepath.Join(configDir, legacyAppDataDirName)
	if filepath.Clean(resolved) != filepath.Clean(legacyPath) {
		return
	}

	if !dirHasEntityData(newPath) {
		return
	}

	cfg.DataPath = newPath
	if err := saveConfigFile(*cfg); err != nil {
		panic(err)
	}
}

func dirHasEntityData(dir string) bool {
	entries, err := os.ReadDir(filepath.Join(dir, "domains"))
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		return true
	}

	return false
}

func configFilePath() string {
	return filepath.Join(defaultConfigDir(), configFileName)
}

func loadConfig() appConfig {
	if err := os.MkdirAll(defaultConfigDir(), 0755); err != nil {
		panic(err)
	}

	data, err := os.ReadFile(configFilePath())
	if err != nil {
		if os.IsNotExist(err) {
			cfg := appConfig{DataPath: defaultConfigDir()}
			if err := saveConfigFile(cfg); err != nil {
				panic(err)
			}
			return cfg
		}
		panic(err)
	}

	var cfg appConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}
	if cfg.DataPath == "" {
		cfg.DataPath = defaultConfigDir()
	}
	normalizeConfigDataPath(&cfg)
	return cfg
}

func saveConfigFile(cfg appConfig) error {
	if err := os.MkdirAll(defaultConfigDir(), 0755); err != nil {
		return err
	}

	data, err := marshalJSON(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(configFilePath(), data, 0644)
}

func resolveDataPath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("data path cannot be empty")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	return filepath.Clean(absPath), nil
}

func GetDataPath() string {
	cfg := loadConfig()
	path, err := resolveDataPath(cfg.DataPath)
	if err != nil {
		panic(err)
	}
	return path
}

func SetDataPath(path string) error {
	newPath, err := resolveDataPath(path)
	if err != nil {
		return err
	}

	oldPath := GetDataPath()
	if oldPath == newPath {
		return nil
	}

	if err := os.MkdirAll(newPath, 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	skip := map[string]bool{}
	if filepath.Clean(oldPath) == filepath.Clean(defaultConfigDir()) {
		skip[configFileName] = true
	}

	if err := moveDirectoryContents(oldPath, newPath, skip); err != nil {
		return err
	}

	cfg := loadConfig()
	cfg.DataPath = newPath
	return saveConfigFile(cfg)
}

func GetLastRoute() string {
	return loadConfig().LastRoute
}

func SetLastRoute(route string) error {
	cfg := loadConfig()
	cfg.LastRoute = route
	return saveConfigFile(cfg)
}

func moveDirectoryContents(srcDir, dstDir string, skip map[string]bool) error {
	srcDir = filepath.Clean(srcDir)
	dstDir = filepath.Clean(dstDir)

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if skip[entry.Name()] {
			continue
		}

		srcPath := filepath.Clean(filepath.Join(srcDir, entry.Name()))
		if srcPath == dstDir || isDescendant(srcPath, dstDir) {
			continue
		}

		dstPath := filepath.Join(dstDir, entry.Name())
		if err := movePath(srcPath, dstPath); err != nil {
			return fmt.Errorf("move %s: %w", entry.Name(), err)
		}
	}

	return nil
}

func isDescendant(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != "." && !strings.HasPrefix(rel, "..")
}

func movePath(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("destination already exists: %s", dst)
	} else if !os.IsNotExist(err) {
		return err
	}

	if err := os.Rename(src, dst); err == nil {
		return nil
	}

	if err := copyPath(src, dst); err != nil {
		return err
	}

	return os.RemoveAll(src)
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode()); err != nil {
			return err
		}

		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
