package config

import (
	"path/filepath"
)

func GetBaseDirPath() (string, error) {
	baseDir, err := filepath.Abs(".demae-con")
	if err != nil {
		return "", err
	}
	return baseDir, nil
}

func GetConfigPath(imageName string) (string, error) {
	imagePath, err := GetImageStorePath(imageName)
	if err != nil {
		return "", err
	}
	return filepath.Join(imagePath, "config.json"), nil
}

func GetImageStorePath(imageName string) (string, error) {
	baseDir, err := GetBaseDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, "images", imageName), nil
}

func GetImageArchivePath(imageName string) (string, error) {
	imagePath, err := GetImageStorePath(imageName)
	if err != nil {
		return "", err
	}
	return filepath.Join(imagePath, "layer.tar.gz"), nil
}

func GetImageExtractedPath(imageName string) (string, error) {
	baseDir, err := GetBaseDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, "extracted", imageName), nil
}

func GetImagesDir() (string, error) {
	baseDir, err := GetBaseDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, "images"), nil
}

func GetContainersDir() (string, error) {
	baseDir, err := GetBaseDirPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, "containers"), nil
}
