package container

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const containerName string = "test-con"

func Run(command []string) error {
	fmt.Printf("🍱 [demae-con] Preparing delivery for: %v\n", command)

	rootFs, err := MakeMountData("testdata/base-rootfs", containerName)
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

	envUpperDir := fmt.Sprintf("DEMAECON_UPPER_DIR=%s", rootFs.UpperDir)
	envWorkDir := fmt.Sprintf("DEMAECON_WORK_DIR=%s", rootFs.WorkDir)
	envMergedDir := fmt.Sprintf("DEMAECON_MERGED_DIR=%s", rootFs.MergedDir)
	envLowerDir := fmt.Sprintf("DEMAECON_LOWER_DIR=%s", rootFs.LowerDir)
	cmd.Env = append(os.Environ(), envUpperDir, envWorkDir, envMergedDir, envLowerDir)

	return cmd.Run()
}

func Child(command []string) error {
	upperDir, ok := os.LookupEnv("DEMAECON_UPPER_DIR")
	if !ok {
		return fmt.Errorf("DEMAECON_UPPER_DIR environment variable not set")
	}
	workDir, ok := os.LookupEnv("DEMAECON_WORK_DIR")
	if !ok {
		return fmt.Errorf("DEMAECON_WORK_DIR environment variable not set")
	}
	mergedDir, ok := os.LookupEnv("DEMAECON_MERGED_DIR")
	if !ok {
		return fmt.Errorf("DEMAECON_MERGED_DIR environment variable not set")
	}
	lowerDir, ok := os.LookupEnv("DEMAECON_LOWER_DIR")
	if !ok {
		return fmt.Errorf("DEMAECON_LOWER_DIR environment variable not set")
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
	defer syscall.Unmount("/proc", 0)

	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}