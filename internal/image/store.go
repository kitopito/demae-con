package image

import (
	"archive/tar"
	"compress/gzip"
	"demae-con/internal/config"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type dirMeta struct {
	path    string
	mode    os.FileMode
	modTime time.Time
}

func SaveImage(rootPath string, imageName string) error {
	outputPath, err := config.GetImageArchivePath(imageName)
	if err != nil {
		return fmt.Errorf("failed to get image archive path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	//outFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	outFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open output file: %w", err)
	}
	defer outFile.Close()

	gzipWriter := gzip.NewWriter(outFile)
	defer gzipWriter.Close()
	
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()
	
	baseDir := rootPath
	err = filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		// fmt.Printf("🍱 hoge [demae-con] Adding to archive: %s\n", path)
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(baseDir, path)
		if err != nil {
			return err
		}

		if path == baseDir || relPath == "." {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		absolutePath, err := filepath.Abs(path)
		if err != nil {
			return err
		}

		var linkTarget string
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err = os.Readlink(path)
			if err != nil {
				return err
			}
		} else {
			linkTarget = ""
		}

		header, err := tar.FileInfoHeader(info, linkTarget)
		if err != nil {
			return err
		}

		header.Name = filepath.ToSlash(relPath)

		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}

		if d.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}

		file, err := os.Open(absolutePath)
		if err != nil {
			return err
		}
		// defer file.Close()

		_, err = io.Copy(tarWriter, file)
		file.Close()
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to create archive: %w", err)
	}

	configPath, err := config.GetConfigPath(imageName)
	if err != nil {
		return fmt.Errorf("failed to get image config path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	//configFile, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	configFile, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer configFile.Close()
	
	var config ImageConfig
	currentTime := time.Now().Format(time.RFC3339)
	config.Name = imageName
	config.Tag = "latest"
	config.CreatedAt = currentTime
	config.Command = []string{"/bin/sh"}
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	_, err = configFile.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return err
}

func ExtractImage(imageName string, outputDir string) error {
	archivePath, err := config.GetImageArchivePath(imageName)
	if err != nil {
		return fmt.Errorf("failed to get image archive path: %w", err)
	}
	// imageDir, err := config.GetImageStorePath(imageName)
	// if err != nil {
	// 	return fmt.Errorf("failed to get image store path: %w", err)
	// }

	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive file: %w", err)
	}
	defer archiveFile.Close()

	// outputPath, err := config.GetImageExtractedPath(imageName)
	// if err != nil {
	// 	return fmt.Errorf("failed to get image extracted path: %w", err)
	// }
	outputPath := outputDir
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	cleanOutputPath := filepath.Clean(outputPath) + string(os.PathSeparator)

	gzipReader, err := gzip.NewReader(archiveFile)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipReader.Close()

	var dirs []dirMeta
	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar header: %w", err)
		}

		// Ensure that the file path is within the output directory
		filePath := filepath.Join(outputPath, header.Name)
		if strings.HasPrefix(filepath.Clean(filePath) + string(os.PathSeparator), cleanOutputPath) == false &&
			filepath.Clean(filePath) != filepath.Clean(outputPath) {
			fmt.Printf("cleanFilePath: %s, cleanOutputPath: %s\n", filepath.Clean(filePath), cleanOutputPath)
			return fmt.Errorf("invalid file path: %s", filePath)
		}

		switch header.Typeflag {
			case tar.TypeDir:
				if err := os.MkdirAll(filePath, 0755); err != nil {
					return fmt.Errorf("failed to create directory: %w", err)
				}
				if err := os.Chmod(filePath, 0755); err != nil {
					return fmt.Errorf("failed to change directory mode: %w", err)
				}
				dirs = append(dirs, dirMeta{path: filePath, mode: os.FileMode(header.Mode), modTime: header.ModTime})
			case tar.TypeReg:
				if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
					return fmt.Errorf("failed to create parent directory: %w", err)
				}
				outFile, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
				if err != nil {
					return fmt.Errorf("failed to create file: %w", err)
				}
				if _, err := io.Copy(outFile, tarReader); err != nil {
					return fmt.Errorf("failed to copy file content: %w", err)
				}
				outFile.Close()
				if err := os.Chmod(filePath, os.FileMode(header.Mode)); err != nil {
					return fmt.Errorf("failed to change file mode: %w", err)
				}
				if err := os.Chtimes(filePath, header.AccessTime, header.ModTime); err != nil {
					return fmt.Errorf("failed to change file times: %w", err)
				}
			case tar.TypeSymlink:
				if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
					return fmt.Errorf("failed to create parent directory for symlink: %w", err)
				}
				_ = os.Remove(filePath) // Remove existing file or symlink if it exists
				if err := os.Symlink(header.Linkname, filePath); err != nil {
					return fmt.Errorf("failed to create symlink: %w", err)
				}
			case tar.TypeLink:
				if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
					return fmt.Errorf("failed to create parent directory for hard link: %w", err)
				}
				_ = os.Remove(filePath) // Remove existing file or link if it exists
				linkSrcPath := filepath.Join(outputPath, header.Linkname)
				if err := os.Link(linkSrcPath, filePath); err != nil {
					return fmt.Errorf("failed to create hard link: %w", err)
				}
			default:
				return fmt.Errorf("unsupported tar entry type: %v", header.Typeflag)
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return len(dirs[i].path) > len(dirs[j].path)
	})

	for _, dir := range dirs {
		if err := os.Chtimes(dir.path, dir.modTime, dir.modTime); err != nil {
			return fmt.Errorf("failed to change directory times: %w", err)
		}
		if err := os.Chmod(dir.path, dir.mode); err != nil {
			return fmt.Errorf("failed to change directory mode: %w", err)
		}
	}
	return nil
}

func EnsureExtracted(imageName string) (string, error) {
	extractedPath, err := config.GetImageExtractedPath(imageName)
	if err != nil {
		return "", fmt.Errorf("failed to get extracted path: %w", err)
	}
	
	_, err = os.Stat(extractedPath)
	isDirNotExist := os.IsNotExist(err)
	if err != nil && errors.Is(err, os.ErrNotExist) == false {
		return "", err
	}

	isDirEmpty := false
	if err == nil {
		var entries []os.DirEntry
		entries, err = os.ReadDir(extractedPath)
		if err != nil {
			return "", fmt.Errorf("failed to read extracted directory: %w", err)
		}
		isDirEmpty = (len(entries) == 0)
	}

	if isDirNotExist || isDirEmpty {
		if err := ExtractImage(imageName, extractedPath); err != nil {
			return "", fmt.Errorf("failed to extract image: %w", err)
		}
	} else if err != nil {
		return "", fmt.Errorf("failed to check extracted path: %w", err)
	}

	return extractedPath, nil
}

func IsImageExisting(imageName string) (bool, error) {
	imagePath, err := config.GetImageStorePath(imageName)
	if err != nil {
		return false, fmt.Errorf("failed to get image store path: %w", err)
	}

	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("failed to check image store path: %w", err)
	}

	return true, nil
}

func ListImages() ([]ImageConfig, error) {
	var images []ImageConfig
	imagesDir, err := config.GetImagesDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get images directory: %w", err)
	}

	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read images directory: %w", err)
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			imagePath := filepath.Join(imagesDir, entry.Name())
			configPath := filepath.Join(imagePath, "config.json")
			configData, err := os.ReadFile(configPath)
			if err != nil {
				fmt.Printf("  %s (failed to read config: %v)\n", entry.Name(), err)
				continue
			}

			var imageConfig ImageConfig
			if err := json.Unmarshal(configData, &imageConfig); err != nil {
				fmt.Printf("  %s (failed to unmarshal config: %v)\n", entry.Name(), err)
				continue
			}
			images = append(images, imageConfig)
			// fmt.Printf("%s:%s    %s\n", imageConfig.Name, imageConfig.Tag, imageConfig.CreatedAt)
		}
	}
	return images, nil
}

func GetImageConfig(imageName string) (*ImageConfig, error) {
	imagePath, err := config.GetImageStorePath(imageName)
	if err != nil {
		return nil, fmt.Errorf("failed to get image store path: %w", err)
	}
	configPath := filepath.Join(imagePath, "config.json")
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var imageConfig ImageConfig
	if err := json.Unmarshal(configData, &imageConfig); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &imageConfig, nil
}
