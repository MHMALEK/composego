// Package composego is a small, typed wrapper around `docker compose`
// (v2 plugin) and `docker-compose` (v1 standalone).
//
// It's not a reimplementation — every operation shells out to compose
// itself. What composego adds is a typed options surface, automatic
// binary detection, and pure arg-building helpers so call sites stay
// readable ("Up with profile X detached") and the arg construction is
// unit-testable.
//
// # Quick start
//
//	import "github.com/MHMALEK/composego"
//
//	err := composego.Up(ctx, composego.UpOpts{
//	    GlobalOpts: composego.GlobalOpts{Profiles: []string{"api"}},
//	    Detached:   true,
//	    Build:      true,
//	})
//
// # Binary resolution
//
// composego prefers `docker compose` (the v2 plugin). It falls back to
// `docker-compose` (v1 standalone) if the v2 plugin is unavailable. Set
// $COMPOSEGO_BINARY to force a specific binary, e.g.
// `COMPOSEGO_BINARY="docker-compose"`.
package composego

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// Runner controls how a compose invocation is executed. Zero-value uses
// os.Stdin / os.Stdout / os.Stderr — i.e. compose's output streams to
// the calling process. Override Stdout / Stderr / Stdin to capture
// output for testing, piping, or buffered display.
type Runner struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// DefaultRunner is the runner used by package-level Up / Down / Logs /
// etc. It streams to the calling process.
var DefaultRunner = Runner{}

// Up runs `compose up` with the given options against the default
// runner. Equivalent to DefaultRunner.Up(ctx, opts).
func Up(ctx context.Context, opts UpOpts) error { return DefaultRunner.Up(ctx, opts) }

// Down runs `compose down`.
func Down(ctx context.Context, opts DownOpts) error { return DefaultRunner.Down(ctx, opts) }

// Logs runs `compose logs`.
func Logs(ctx context.Context, opts LogsOpts) error { return DefaultRunner.Logs(ctx, opts) }

// Run runs `compose run <service> <cmd...>`.
func Run(ctx context.Context, opts RunOpts) error { return DefaultRunner.Run(ctx, opts) }

// Build runs `compose build`.
func Build(ctx context.Context, opts BuildOpts) error { return DefaultRunner.Build(ctx, opts) }

// Ps runs `compose ps`.
func Ps(ctx context.Context, opts PsOpts) error { return DefaultRunner.Ps(ctx, opts) }

// Exec runs `compose exec <service> <cmd...>`.
func Exec(ctx context.Context, opts ExecOpts) error { return DefaultRunner.Exec(ctx, opts) }

// Up runs `compose up` with this runner's stdio wiring.
func (r Runner) Up(ctx context.Context, opts UpOpts) error {
	return r.exec(ctx, opts.Dir, BuildUpArgs(opts))
}

// Down runs `compose down`.
func (r Runner) Down(ctx context.Context, opts DownOpts) error {
	return r.exec(ctx, opts.Dir, BuildDownArgs(opts))
}

// Logs runs `compose logs`.
func (r Runner) Logs(ctx context.Context, opts LogsOpts) error {
	return r.exec(ctx, opts.Dir, BuildLogsArgs(opts))
}

// Run runs `compose run`. Returns an error if opts.Service is empty.
func (r Runner) Run(ctx context.Context, opts RunOpts) error {
	if opts.Service == "" {
		return fmt.Errorf("composego.Run: opts.Service is required")
	}
	return r.exec(ctx, opts.Dir, BuildRunArgs(opts))
}

// Build runs `compose build`.
func (r Runner) Build(ctx context.Context, opts BuildOpts) error {
	return r.exec(ctx, opts.Dir, BuildBuildArgs(opts))
}

// Ps runs `compose ps`.
func (r Runner) Ps(ctx context.Context, opts PsOpts) error {
	return r.exec(ctx, opts.Dir, BuildPsArgs(opts))
}

// Exec runs `compose exec`. Returns an error if opts.Service is empty.
func (r Runner) Exec(ctx context.Context, opts ExecOpts) error {
	if opts.Service == "" {
		return fmt.Errorf("composego.Exec: opts.Service is required")
	}
	return r.exec(ctx, opts.Dir, BuildExecArgs(opts))
}

func (r Runner) exec(ctx context.Context, dir string, args []string) error {
	bin, err := ResolveBinary(ctx)
	if err != nil {
		return err
	}
	base, full := bin.Args(args...)
	cmd := exec.CommandContext(ctx, base, full...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdin = orDefault(r.Stdin, os.Stdin)
	cmd.Stdout = orDefaultW(r.Stdout, os.Stdout)
	cmd.Stderr = orDefaultW(r.Stderr, os.Stderr)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %v: %w", base, full, err)
	}
	return nil
}

func orDefault(r io.Reader, d io.Reader) io.Reader {
	if r == nil {
		return d
	}
	return r
}

func orDefaultW(w io.Writer, d io.Writer) io.Writer {
	if w == nil {
		return d
	}
	return w
}
