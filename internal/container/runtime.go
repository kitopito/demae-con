package container

import (
	"demae-con/internal/config"
	"demae-con/internal/image"
	"fmt"
	"os"
	"os/exec"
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
	if err != nil || isImageExists == false {
		return fmt.Errorf("image not found: %s", imageName)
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
	defer rootFs.UnmountRootfs()

	args := append([]string{"child"}, command...)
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

func ListContainers() error {
	containersDir, err := config.GetContainersDir()
	if err != nil {
		return fmt.Errorf("failed to get containers directory: %w", err)
	}

	entries, err := os.ReadDir(containersDir)
	if err != nil {
		return fmt.Errorf("failed to read containers directory: %w", err)
	}
	
	fmt.Println("CONTAINERS:")
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("%s\n", entry.Name())
		}
	}
	return nil
}
