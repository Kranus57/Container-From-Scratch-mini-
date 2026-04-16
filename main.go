package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// docker run image program and params
// go run main.go run <cmd> <params>
func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run main.go run <cmd> <params>")
	}

	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		log.Fatalf("bad command: %q", os.Args[1])
	}
}

func run() {
	if len(os.Args) < 3 {
		log.Fatal("usage: go run main.go run <cmd> <params>")
	}

	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	if err := cmd.Run(); err != nil {
		log.Fatalf("run failed: %v", err)
	}
}

func child() {
	if len(os.Args) < 3 {
		log.Fatal("usage: go run main.go child <cmd> <params>")
	}

	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	if err := cg(); err != nil {
		log.Fatalf("cgroup setup failed: %v", err)
	}

	if err := syscall.Sethostname([]byte("container")); err != nil {
		log.Fatalf("sethostname failed: %v", err)
	}

	rootfs := os.Getenv("ROOTFS")
	if rootfs != "" {
		if err := syscall.Chroot(rootfs); err != nil {
			log.Fatalf("chroot(%q) failed: %v", rootfs, err)
		}
		if err := syscall.Chdir("/"); err != nil {
			log.Fatalf("chdir failed: %v", err)
		}
	}

	if err := syscall.Mount("proc", "proc", "proc", 0, ""); err != nil {
		log.Fatalf("mount proc failed: %v", err)
	}
	defer func() {
		if err := syscall.Unmount("/proc", 0); err != nil {
			log.Printf("warning: failed to unmount /proc: %v", err)
		}
	}()

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatalf("child command failed: %v", err)
	}
}

func cg() error {
	cgroups := "/sys/fs/cgroup/"
	pids := filepath.Join(cgroups, "pids")
	group := filepath.Join(pids, "mydocker")

	if err := os.Mkdir(group, 0755); err != nil && !os.IsExist(err) {
		return err
	}

	if err := os.WriteFile(filepath.Join(group, "pids.max"), []byte("10"), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(group, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(group, "notify_on_release"), []byte("1"), 0700); err != nil {
		return err
	}

	return nil
}
