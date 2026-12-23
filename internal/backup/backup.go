package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const keepBackups = 10

func Save(root, name string, data []byte) (string, error) {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return "", fmt.Errorf("不正なバックアップ名です")
	}
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", fmt.Errorf("バックアップ先を作れません: %w", err)
	}
	for i := 0; i < 1000; i++ {
		timestamp := time.Now().UTC().Format("20060102T150405.000000000Z")
		path := filepath.Join(dir, timestamp)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if os.IsExist(err) {
			time.Sleep(time.Nanosecond)
			continue
		}
		if err != nil {
			return "", fmt.Errorf("バックアップを保存できません: %w", err)
		}
		if _, err := file.Write(data); err != nil {
			file.Close()
			os.Remove(path)
			return "", fmt.Errorf("バックアップを書けません: %w", err)
		}
		if err := file.Close(); err != nil {
			os.Remove(path)
			return "", fmt.Errorf("バックアップを閉じられません: %w", err)
		}
		return path, nil
	}
	return "", fmt.Errorf("バックアップ名を作れません")
}

func Cleanup(root, name string) error {
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
		return fmt.Errorf("不正なバックアップ名です")
	}
	dir := filepath.Join(root, name)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("バックアップ一覧を読めません: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() > entries[j].Name()
	})
	if len(entries) <= keepBackups {
		return nil
	}
	for _, entry := range entries[keepBackups:] {
		if entry.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
			return fmt.Errorf("古いバックアップを削除できません: %w", err)
		}
	}
	return nil
}
