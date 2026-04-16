# Minimal Go Container Runtime

A small Go program that demonstrates how to create a simple container-like runtime using Linux namespaces, cgroups, and `chroot`.

## What this project does

- spawns a child process in new UTS, PID, and mount namespaces
- sets a custom hostname inside the container
- optionally performs `chroot` into a bundled root filesystem
- mounts `/proc` for the isolated process
- creates a PID cgroup to limit container process count

## Why this is useful

This project is a learning/demo runtime, not a production container engine. It shows the low-level primitives used by container systems such as Docker and `runc`.

## Files

- `main.go` - the runtime source code
- `Dockerfile` - multi-stage build for a static binary on `scratch`

## Build and run locally

Build the binary:

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mydocker main.go
```

Run a command in the container runtime:

```bash
./mydocker run /bin/echo hello
```

If you want to use a root filesystem, set `ROOTFS` before the command:

```bash
ROOTFS=/path/to/rootfs ./mydocker run /bin/echo hello
```

### Supported runtime commands

- `run` — the only user-facing command to start a new container process
- `child` — internal command used by the runtime (do not call directly)

### Common examples

```bash
# Print a message inside the container namespace
./mydocker run /bin/echo hello

# Run a shell if the binary exists in the rootfs
ROOTFS=/path/to/rootfs ./mydocker run /bin/sh -c "echo hi && ls /"

# Show process information from the isolated PID namespace
ROOTFS=/path/to/rootfs ./mydocker run /bin/ps aux

# Print the current working directory inside the container
ROOTFS=/path/to/rootfs ./mydocker run /bin/pwd

# Inspect environment variables inside the runtime
ROOTFS=/path/to/rootfs ./mydocker run /usr/bin/env

# List mounted filesystems inside the container
ROOTFS=/path/to/rootfs ./mydocker run /bin/mount
```

> Note: The runtime can execute any command that exists in the provided `ROOTFS` or on the host when no rootfs is set. The command path must be absolute or available in the selected environment.

## Notes

> Note: This runtime is designed for terminal-only usage. It does not require Docker and is intended to run directly on a Linux host with namespaces and cgroups enabled.

## Notes for `scratch`

- `Dockerfile` uses a multi-stage build to compile a static Go binary.
- The final image is based on `scratch`, so it contains only the binary.
- The runtime itself does not require any shell or package manager inside the final image.

## Terminal-only scratch usage

You can run this container runtime without Docker by creating a minimal root filesystem on your host and using `ROOTFS`.

1. Build the static runtime:

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mydocker main.go
```

2. Create a minimal rootfs directory:

```bash
mkdir -p rootfs/{bin,proc,sys}
```

3. Copy a static command into the rootfs. For example, if your system has static BusyBox:

```bash
cp /bin/busybox rootfs/bin/
chmod +x rootfs/bin/busybox
```

If the binary is dynamic, copy its required libs under `rootfs/lib` or `rootfs/lib64`.

4. Run the runtime as root:

```bash
sudo ROOTFS=$(pwd)/rootfs ./mydocker run /bin/busybox echo hello
```

5. Run additional commands inside the isolated namespace:

```bash
sudo ROOTFS=$(pwd)/rootfs ./mydocker run /bin/busybox sh -c "pwd && ls /"
```

> Note: This runtime creates namespaces and cgroups, so it usually requires root privileges or equivalent capabilities.

## Improvements you can make

- add proper cleanup for created cgroup directories
- support additional namespace isolation like network or IPC
- mount a minimal rootfs automatically instead of requiring `ROOTFS`
- add CLI flags rather than relying on positional args
- add logging, command validation, and better error reporting
