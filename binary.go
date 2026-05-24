package composego

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// Binary names the resolved compose invocation: either the v2 plugin
// ("docker compose", split as base="docker" + sub="compose") or the v1
// standalone binary ("docker-compose", base="docker-compose" + sub="").
type Binary struct {
	Base string
	Sub  string
}

// Args returns the binary tokens followed by extra, suitable for
// exec.Command (...).
func (b Binary) Args(extra ...string) (string, []string) {
	if b.Sub != "" {
		return b.Base, append([]string{b.Sub}, extra...)
	}
	return b.Base, extra
}

var (
	detectOnce sync.Once
	detected   Binary
	detectErr  error
)

// ResolveBinary picks the compose invocation to use:
//
//  1. $COMPOSEGO_BINARY — if set, used verbatim. Split on the first
//     space, so `docker compose`, `docker-compose`, or
//     `/usr/local/bin/docker compose` all work.
//  2. `docker compose` if `docker` is on PATH and `docker compose
//     version` exits 0.
//  3. `docker-compose` if it's on PATH.
//
// Result is cached for the life of the process — compose binaries
// don't move around mid-run.
func ResolveBinary(ctx context.Context) (Binary, error) {
	detectOnce.Do(func() {
		detected, detectErr = detectBinary(ctx)
	})
	return detected, detectErr
}

func detectBinary(ctx context.Context) (Binary, error) {
	if override := strings.TrimSpace(os.Getenv("COMPOSEGO_BINARY")); override != "" {
		base, sub, _ := strings.Cut(override, " ")
		return Binary{Base: base, Sub: strings.TrimSpace(sub)}, nil
	}
	if _, err := exec.LookPath("docker"); err == nil {
		probe := exec.CommandContext(ctx, "docker", "compose", "version")
		if err := probe.Run(); err == nil {
			return Binary{Base: "docker", Sub: "compose"}, nil
		}
	}
	if path, err := exec.LookPath("docker-compose"); err == nil {
		return Binary{Base: path}, nil
	}
	return Binary{}, errNotFound
}
