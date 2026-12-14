package container

import (
	"demae-con/internal/config"
	"demae-con/internal/image"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

const upperDirEnv string = "DEMAECON_UPPER_DIR"
const workDirEnv string = "DEMAECON_WORK_DIR"
const mergedDirEnv string = "DEMAECON_MERGED_DIR"
const lowerDirEnv string = "DEMAECON_LOWER_DIR"

func Run(imageName string, command []string) error {
	fmt.Printf("🍱 [demae-con] Preparing delivery for: %v\n", command)

	isImageExists, err := image.IsImageExisting(imageName)
	if err != nil {
		return fmt.Errorf("failed to check if image exists: %v", err)
	}
	if isImageExists == false {
		return fmt.Errorf("image %s does not exist. Please import it first.", imageName)
	}

	sec := time.Now().Unix()
	containerName := fmt.Sprintf("%s-%d", imageName, sec)
	rootFsDir, err := image.EnsureExtracted(imageName)
	if err != nil {
		return fmt.Errorf("failed to extract image: %v", err)
	}

	rootFs, err := MakeMountData(rootFsDir, containerName)
	if err != nil {
		return fmt.Errorf("failed to prepare rootfs: %v", err)
	}

	if err := rootFs.MountRootfs(); err != nil {
		return fmt.Errorf("failed to mount rootfs: %v", err)
	}
	defer func() {
		if err := rootFs.UnmountRootfs(); err != nil {
			fmt.Printf("failed to unmount rootfs: %v\n", err)
		}
	}()

	if len(command) == 0 {
		config, err := image.GetImageConfig(imageName)
		if err != nil {
			return fmt.Errorf("failed to get image config: %v", err)
		}
		command = config.Command
	}
	args := append([]string{"child"}, command...)
	cmd := exec.Command("/proc/self/exe", args...)

	containersDir, err := config.GetContainersDir()
	if err != nil {
		return fmt.Errorf("failed to get containers directory: %w", err)
	}
	containerPath := filepath.Join(containersDir, containerName)
	if err := os.MkdirAll(containerPath, 0755); err != nil {
		return fmt.Errorf("failed to create container directory: %w", err)
	}

	configPath := filepath.Join(containerPath, "config.json")
	containerConfig := ContainerConfig{
		ID:        containerName,
		ImageName: imageName,
		Command:   command,
	}
	configFile, err := os.OpenFile(configPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("failed to create container config file: %w", err)
	}
	configData, err := json.Marshal(containerConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal container config: %w", err)
	}
	if _, err := configFile.Write(configData); err != nil {
		return fmt.Errorf("failed to write container config: %w", err)
	}
	if err := configFile.Close(); err != nil {
		return fmt.Errorf("failed to close container config file: %w", err)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	envUpperDir := fmt.Sprintf("%s=%s", upperDirEnv, rootFs.UpperDir)
	envWorkDir := fmt.Sprintf("%s=%s", workDirEnv, rootFs.WorkDir)
	envMergedDir := fmt.Sprintf("%s=%s", mergedDirEnv, rootFs.MergedDir)
	envLowerDir := fmt.Sprintf("%s=%s", lowerDirEnv, rootFs.LowerDir)
	cmd.Env = append(os.Environ(), envUpperDir, envWorkDir, envMergedDir, envLowerDir)

	return cmd.Run()
}

func StartContainer(containerID string) error {
	containersDir, err := config.GetContainersDir()
	if err != nil {
		return fmt.Errorf("failed to get containers directory: %w", err)
	}

	containerPath := filepath.Join(containersDir, containerID)
	if _, err := os.Stat(containerPath); os.IsNotExist(err) {
		return fmt.Errorf("container %s does not exist", containerID)
	} else if err != nil {
		return fmt.Errorf("failed to check container path: %w", err)
	}

	configPath := filepath.Join(containerPath, "config.json")
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read container config: %w", err)
	}

	var containerConfig ContainerConfig
	if err := json.Unmarshal(configData, &containerConfig); err != nil {
		return fmt.Errorf("failed to unmarshal container config: %w", err)
	}

	rootFsDir, err := image.EnsureExtracted(containerConfig.ImageName)
	if err != nil {
		return fmt.Errorf("failed to extract image: %v", err)
	}

	rootFs, err := MakeMountData(rootFsDir, containerID)
	if err != nil {
		return fmt.Errorf("failed to prepare rootfs: %v", err)
	}
	// clean working directory
	// not implemented yet
	if err := rootFs.MountRootfs(); err != nil {
		return fmt.Errorf("failed to mount rootfs: %v", err)
	}
	defer func() {
		if err := rootFs.UnmountRootfs(); err != nil {
			fmt.Printf("failed to unmount rootfs: %v\n", err)
		}
	}()

	args := append([]string{"child"}, containerConfig.Command...)
	cmd := exec.Command("/proc/self/exe", args...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	envUpperDir := fmt.Sprintf("%s=%s", upperDirEnv, rootFs.UpperDir)
	envWorkDir := fmt.Sprintf("%s=%s", workDirEnv, rootFs.WorkDir)
	envMergedDir := fmt.Sprintf("%s=%s", mergedDirEnv, rootFs.MergedDir)
	envLowerDir := fmt.Sprintf("%s=%s", lowerDirEnv, rootFs.LowerDir)
	cmd.Env = append(os.Environ(), envUpperDir, envWorkDir, envMergedDir, envLowerDir)

	return cmd.Run()
}

func Child(command []string) error {
	upperDir, ok := os.LookupEnv(upperDirEnv)
	if !ok {
		return fmt.Errorf("%s environment variable not set", upperDirEnv)
	}
	workDir, ok := os.LookupEnv(workDirEnv)
	if !ok {
		return fmt.Errorf("%s environment variable not set", workDirEnv)
	}
	mergedDir, ok := os.LookupEnv(mergedDirEnv)
	if !ok {
		return fmt.Errorf("%s environment variable not set", mergedDirEnv)
	}
	lowerDir, ok := os.LookupEnv(lowerDirEnv)
	if !ok {
		return fmt.Errorf("%s environment variable not set", lowerDirEnv)
	}

	rootFs := RootFs{
		LowerDir: lowerDir,
		UpperDir: upperDir,
		WorkDir:  workDir,
		MergedDir: mergedDir,
	}

	if err := syscall.Sethostname([]byte("bento-box")); err != nil {
		return fmt.Errorf("failed to set hostname: %v", err)
	}

	if err := rootFs.ChrootToMerged(); err != nil {
		return fmt.Errorf("failed to chroot to merged directory: %v", err)
	}

	if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
		return fmt.Errorf("failed to mount proc: %v", err)
	}
	defer syscall.Unmount("/proc", 0) // this line will not be executed because of the exec call below

	cmd, err := exec.LookPath(command[0])
	if err != nil {
		return fmt.Errorf("failed to find command %s: %v", command[0], err)
	}
	
	env := []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"}

	if err := syscall.Exec(cmd, command, env); err != nil {
		return fmt.Errorf("failed to execute command %s: %v", command[0], err)
	}

	return nil
}

func ListContainers() ([]ContainerConfig, error) {
	var containers []ContainerConfig
	containersDir, err := config.GetContainersDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get containers directory: %w", err)
	}

	entries, err := os.ReadDir(containersDir)
	if errors.Is(err, os.ErrNotExist) {
		return containers, nil // Return empty list if directory does not exist
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read containers directory: %w", err)
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			// container := ContainerConfig{
			// 	ID: entry.Name(),
			// }
			configPath := filepath.Join(containersDir, entry.Name(), "config.json")
			if _, err := os.Stat(configPath); os.IsNotExist(err) {
				continue // Skip if config.json does not exist
			} else if err != nil {
				return nil, fmt.Errorf("failed to check config path for %s: %w", entry.Name(), err)
			}
			configData, err := os.ReadFile(configPath)
			if err != nil {
				return nil, fmt.Errorf("failed to read container config for %s: %w", entry.Name(), err)
			}

			var container ContainerConfig
			if err := json.Unmarshal(configData, &container); err != nil {
				return nil, fmt.Errorf("failed to unmarshal container config for %s: %w", entry.Name(), err)
			}
			containers = append(containers, container)
		}
	}
	return containers, nil
}

func RemoveContainer(containerID string) error {
	// containersDir, err := config.GetContainersDir()
	// if err != nil {
	// 	return fmt.Errorf("failed to get containers directory: %w", err)
	// }

	// containerPath := filepath.Join(containersDir, containerID)
	// if _, err := os.Stat(containerPath); os.IsNotExist(err) {
	// 	return fmt.Errorf("container %s does not exist", containerID)
	// } else if err != nil {
	// 	return fmt.Errorf("failed to check container path: %w", err)
	// }

	// if err := os.RemoveAll(containerPath); err != nil {
	// 	return fmt.Errorf("failed to remove container %s: %w", containerID, err)
	// }

	// fmt.Printf("Container %s removed successfully.\n", containerID)
	// return nil
	return fmt.Errorf("RemoveContainer is not allowed in this version.")
}
