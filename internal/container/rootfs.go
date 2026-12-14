package container

import (
	"demae-con/internal/config"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

type RootFs struct {
	LowerDir string
	UpperDir string
	WorkDir  string
	MergedDir string
	ContainerID string
}

func MakeMountData(rootfs string, containerID string) (*RootFs, error) {
	absRootfs, err := filepath.Abs(rootfs)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path of rootfs: %w", err)
	}

	// containerDir := filepath.Join(".demae-con/containers", containerID)
	containersDir, err := config.GetContainersDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get containers directory: %w", err)
	}
	containerDir := filepath.Join(containersDir, containerID)
	ofsDir, err := filepath.Abs(containerDir)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path of work directory: %w", err)
	}

	upperDir := filepath.Join(ofsDir, "upper")
	workDir := filepath.Join(ofsDir, "work")
	mergedDir := filepath.Join(ofsDir, "merged")
	lowerDir := absRootfs


	return &RootFs{
		LowerDir: lowerDir,
		UpperDir: upperDir,
		WorkDir:  workDir,
		MergedDir: mergedDir,
		ContainerID: containerID,
	}, nil
}

func (ofsData RootFs) MountRootfs() error {
	upperDir := ofsData.UpperDir
	workDir := ofsData.WorkDir
	mergedDir := ofsData.MergedDir
	lowerDir := ofsData.LowerDir

	err := os.MkdirAll(upperDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create upper directory: %w", err)
	}
	err = os.MkdirAll(workDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create work directory: %w", err)
	}
	err = os.MkdirAll(mergedDir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create merged directory: %w", err)
	}

	var mountData string
	mountData = "lowerdir=" + lowerDir + ",upperdir=" + upperDir + ",workdir=" + workDir
	err = syscall.Mount("overlay", mergedDir, "overlay", 0, mountData)
	return err
}

func (ofsData RootFs) UnmountRootfs() error {
	mergedDir := ofsData.MergedDir
	err := syscall.Unmount(mergedDir, 0)
	if err != nil {
		return fmt.Errorf("failed to unmount merged directory: %w", err)
	}
	return nil
}

func (ofsData RootFs) ChrootToMerged() error {
	mergedDir := ofsData.MergedDir
	if err := syscall.Chroot(mergedDir); err != nil {
		return fmt.Errorf("failed to chroot to %s: %w", mergedDir, err)
	}
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("failed to change directory to /: %w", err)
	}
	return nil
}