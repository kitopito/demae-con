package safeio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type SafeFS struct {
	BaseDir  string
	TrashDir string
	DryRun   bool
}

func NewSafeFS(baseDir, trashDir string, dryRun bool) *SafeFS {
	return &SafeFS{
		BaseDir:  baseDir,
		TrashDir: trashDir,
		DryRun:   dryRun,
	}
}

// move to /tmp
func (s *SafeFS) SafeRemoveAll(targetRelPath string) error {
	if targetRelPath == "" || targetRelPath == "." || targetRelPath == "/" {
		return fmt.Errorf("refusing to remove root or current directory")
	}

	baseAbs, err := filepath.Abs(s.BaseDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path of base directory: %w", err)
	}
	targetAbs, err := filepath.Abs(filepath.Join(s.BaseDir, targetRelPath))
	if err != nil {
		return fmt.Errorf("failed to get absolute path of target: %w", err)
	}

	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("target path %s is outside of base directory %s", targetAbs, baseAbs)
	}

	if s.DryRun {
		fmt.Printf("[Dry Run] Would move %s to trash\n", targetAbs)
		return nil
	}

	isTrashExists, err := dirExists(s.TrashDir)
	if err != nil {
		return fmt.Errorf("failed to check if trash directory exists: %w", err)
	}
	if !isTrashExists {
		if err := os.MkdirAll(s.TrashDir, 0755); err != nil {
			return fmt.Errorf("failed to create trash directory: %w", err)
		}
	}

	timestamp := time.Now().Format("20060102_150405")
	trashPath := filepath.Join(s.TrashDir, fmt.Sprintf("%s_%s", timestamp, filepath.Base(targetAbs)))

	return os.Rename(targetAbs, trashPath)
}

func (s *SafeFS) SafeRemove(targetRelPath string) error {
	if targetRelPath == "" || targetRelPath == "." || targetRelPath == "/" {
		return fmt.Errorf("refusing to remove root or current directory")
	}

	baseAbs, err := filepath.Abs(s.BaseDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path of base directory: %w", err)
	}
	targetAbs, err := filepath.Abs(filepath.Join(s.BaseDir, targetRelPath))
	if err != nil {
		return fmt.Errorf("failed to get absolute path of target: %w", err)
	}

	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("target path %s is outside of base directory %s", targetAbs, baseAbs)
	}

	if s.DryRun {
		fmt.Printf("[Dry Run] Would move %s to trash\n", targetAbs)
		return nil
	}

	isTrashExists, err := dirExists(s.TrashDir)
	if err != nil {
		return fmt.Errorf("failed to check if trash directory exists: %w", err)
	}
	if !isTrashExists {
		if err := os.MkdirAll(s.TrashDir, 0755); err != nil {
			return fmt.Errorf("failed to create trash directory: %w", err)
		}
	}

	timestamp := time.Now().Format("20060102_150405")
	trashPath := filepath.Join(s.TrashDir, fmt.Sprintf("%s_%s", timestamp, filepath.Base(targetAbs)))

	return os.Rename(targetAbs, trashPath)
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}
