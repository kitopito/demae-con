package container

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func Run(command []string) error {
	fmt.Printf("🍱 [demae-con] Preparing delivery for: %v\n", command)

	args := append([]string{"child"}, command...)
	cmd := exec.Command("/proc/self/exe", args...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	return cmd.Run()
}

func Child(command []string) error {
	if err := syscall.Sethostname([]byte("bento-box")); err != nil {
		return fmt.Errorf("failed to set hostname: %v", err)
	}

	rootfs, err := filepath.Abs("testdata/base-rootfs")
	if err != nil {
		return fmt.Errorf("failed to get absolute path of rootfs: %v", err)
	}
	if err := syscall.Chroot(rootfs); err != nil {
		return fmt.Errorf("failed to chroot to %s: %v", rootfs, err)
	}
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("failed to change directory to /: %v", err)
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