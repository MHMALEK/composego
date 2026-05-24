package composego

import "strconv"

// GlobalOpts are the flags that go *before* the subcommand on the
// compose command line: -f <file>, --profile <p>, --project-name <name>,
// --env-file <file>. They appear in every operation so they live on
// their own type and are embedded into each *Opts struct.
type GlobalOpts struct {
	// Files → emitted as `-f <file>` for each entry. Empty defaults to
	// the compose file resolution that docker compose itself does
	// (docker-compose.yml / compose.yaml in the working directory).
	Files []string
	// Profiles → emitted as `--profile <p>` for each entry.
	Profiles []string
	// ProjectName → `--project-name <name>`. Empty leaves it to compose's
	// default (the working-directory basename).
	ProjectName string
	// EnvFile → `--env-file <file>`. Empty leaves compose's default.
	EnvFile string
	// Dir → working directory for the invocation. Empty = process cwd.
	Dir string
}

func (g GlobalOpts) argsPrefix() []string {
	out := make([]string, 0, 2*len(g.Files)+2*len(g.Profiles)+4)
	for _, f := range g.Files {
		out = append(out, "-f", f)
	}
	for _, p := range g.Profiles {
		out = append(out, "--profile", p)
	}
	if g.ProjectName != "" {
		out = append(out, "--project-name", g.ProjectName)
	}
	if g.EnvFile != "" {
		out = append(out, "--env-file", g.EnvFile)
	}
	return out
}

// UpOpts configures `up`. Zero-value runs `up` against the default
// compose file in the current directory with no profiles or services.
type UpOpts struct {
	GlobalOpts
	Detached       bool     // -d
	Build          bool     // --build
	ForceRecreate  bool     // --force-recreate
	NoRecreate     bool     // --no-recreate
	RemoveOrphans  bool     // --remove-orphans
	AbortOnExit    bool     // --abort-on-container-exit
	Wait           bool     // --wait (block until services healthy)
	Pull           string   // --pull <policy>: missing|always|never
	Scale          []string // --scale SERVICE=N (one flag per entry)
	Services       []string // positional service filter
}

// BuildUpArgs returns the argv for `compose up` with the given opts.
// Pure: useful for table-driven tests without touching docker.
func BuildUpArgs(opts UpOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "up")
	if opts.Detached {
		args = append(args, "-d")
	}
	if opts.Build {
		args = append(args, "--build")
	}
	if opts.ForceRecreate {
		args = append(args, "--force-recreate")
	}
	if opts.NoRecreate {
		args = append(args, "--no-recreate")
	}
	if opts.RemoveOrphans {
		args = append(args, "--remove-orphans")
	}
	if opts.AbortOnExit {
		args = append(args, "--abort-on-container-exit")
	}
	if opts.Wait {
		args = append(args, "--wait")
	}
	if opts.Pull != "" {
		args = append(args, "--pull", opts.Pull)
	}
	for _, s := range opts.Scale {
		args = append(args, "--scale", s)
	}
	args = append(args, opts.Services...)
	return args
}

// DownOpts configures `down`.
type DownOpts struct {
	GlobalOpts
	Volumes       bool   // -v: remove named volumes
	RemoveOrphans bool   // --remove-orphans
	RemoveImages  string // --rmi <type>: all|local
	Timeout       int    // -t <seconds>; 0 = no flag
}

// BuildDownArgs returns the argv for `compose down`.
func BuildDownArgs(opts DownOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "down")
	if opts.Volumes {
		args = append(args, "-v")
	}
	if opts.RemoveOrphans {
		args = append(args, "--remove-orphans")
	}
	if opts.RemoveImages != "" {
		args = append(args, "--rmi", opts.RemoveImages)
	}
	if opts.Timeout > 0 {
		args = append(args, "-t", strconv.Itoa(opts.Timeout))
	}
	return args
}

// LogsOpts configures `logs`.
type LogsOpts struct {
	GlobalOpts
	Tail       int      // --tail N (0 = no flag)
	Since      string   // --since <duration|timestamp>
	Until      string   // --until <duration|timestamp>
	Follow     bool     // --follow / -f
	Timestamps bool     // --timestamps
	NoColor    bool     // --no-color
	Services   []string // positional service filter
}

// BuildLogsArgs returns the argv for `compose logs`.
func BuildLogsArgs(opts LogsOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "logs")
	if opts.Timestamps {
		args = append(args, "--timestamps")
	}
	if opts.Tail > 0 {
		args = append(args, "--tail", strconv.Itoa(opts.Tail))
	}
	if opts.Follow {
		args = append(args, "--follow")
	}
	if opts.Since != "" {
		args = append(args, "--since", opts.Since)
	}
	if opts.Until != "" {
		args = append(args, "--until", opts.Until)
	}
	if opts.NoColor {
		args = append(args, "--no-color")
	}
	args = append(args, opts.Services...)
	return args
}

// RunOpts configures `run`.
type RunOpts struct {
	GlobalOpts
	Service    string            // required
	Cmd        []string          // appended after Service
	Rm         bool              // --rm
	NoDeps     bool              // --no-deps
	Detached   bool              // -d
	Entrypoint string            // --entrypoint <cmd>
	Env        map[string]string // -e KEY=VAL for each entry
	User       string            // -u <user>
	WorkDir    string            // -w <dir>
	Volumes    []string          // -v <spec>
	Ports      []string          // -p <spec>
}

// BuildRunArgs returns the argv for `compose run`. Panics if Service is
// empty; callers should validate before calling.
func BuildRunArgs(opts RunOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "run")
	if opts.Rm {
		args = append(args, "--rm")
	}
	if opts.NoDeps {
		args = append(args, "--no-deps")
	}
	if opts.Detached {
		args = append(args, "-d")
	}
	if opts.Entrypoint != "" {
		args = append(args, "--entrypoint", opts.Entrypoint)
	}
	for k, v := range opts.Env {
		args = append(args, "-e", k+"="+v)
	}
	if opts.User != "" {
		args = append(args, "-u", opts.User)
	}
	if opts.WorkDir != "" {
		args = append(args, "-w", opts.WorkDir)
	}
	for _, v := range opts.Volumes {
		args = append(args, "-v", v)
	}
	for _, p := range opts.Ports {
		args = append(args, "-p", p)
	}
	args = append(args, opts.Service)
	args = append(args, opts.Cmd...)
	return args
}

// BuildOpts configures `build`.
type BuildOpts struct {
	GlobalOpts
	NoCache  bool
	Pull     bool
	Parallel bool // (legacy; v2 builds in parallel by default)
	Services []string
}

// BuildBuildArgs returns the argv for `compose build`.
func BuildBuildArgs(opts BuildOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "build")
	if opts.NoCache {
		args = append(args, "--no-cache")
	}
	if opts.Pull {
		args = append(args, "--pull")
	}
	if opts.Parallel {
		args = append(args, "--parallel")
	}
	args = append(args, opts.Services...)
	return args
}

// PsOpts configures `ps`.
type PsOpts struct {
	GlobalOpts
	All      bool     // -a
	Quiet    bool     // -q
	Format   string   // --format <fmt>: table|json
	Services []string // positional filter
}

// BuildPsArgs returns the argv for `compose ps`.
func BuildPsArgs(opts PsOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "ps")
	if opts.All {
		args = append(args, "-a")
	}
	if opts.Quiet {
		args = append(args, "-q")
	}
	if opts.Format != "" {
		args = append(args, "--format", opts.Format)
	}
	args = append(args, opts.Services...)
	return args
}

// ExecOpts configures `exec`.
type ExecOpts struct {
	GlobalOpts
	Service     string            // required
	Cmd         []string          // command to exec
	Detached    bool              // -d
	NoTTY       bool              // -T (disable pseudo-TTY allocation)
	User        string            // -u <user>
	WorkDir     string            // -w <dir>
	Env         map[string]string // -e KEY=VAL
	Privileged  bool              // --privileged
	Index       int               // --index N (0 = no flag)
}

// BuildExecArgs returns the argv for `compose exec`.
func BuildExecArgs(opts ExecOpts) []string {
	args := opts.argsPrefix()
	args = append(args, "exec")
	if opts.Detached {
		args = append(args, "-d")
	}
	if opts.NoTTY {
		args = append(args, "-T")
	}
	if opts.User != "" {
		args = append(args, "-u", opts.User)
	}
	if opts.WorkDir != "" {
		args = append(args, "-w", opts.WorkDir)
	}
	for k, v := range opts.Env {
		args = append(args, "-e", k+"="+v)
	}
	if opts.Privileged {
		args = append(args, "--privileged")
	}
	if opts.Index > 0 {
		args = append(args, "--index", strconv.Itoa(opts.Index))
	}
	args = append(args, opts.Service)
	args = append(args, opts.Cmd...)
	return args
}
