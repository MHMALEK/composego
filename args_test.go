package composego

import (
	"reflect"
	"sort"
	"testing"
)

func TestBuildUpArgs(t *testing.T) {
	cases := []struct {
		name string
		opts UpOpts
		want []string
	}{
		{
			name: "zero value — bare up",
			opts: UpOpts{},
			want: []string{"up"},
		},
		{
			name: "single file + profile + build",
			opts: UpOpts{
				GlobalOpts: GlobalOpts{
					Files:    []string{"compose.yml"},
					Profiles: []string{"api"},
				},
				Build: true,
			},
			want: []string{"-f", "compose.yml", "--profile", "api", "up", "--build"},
		},
		{
			name: "multiple profiles preserve order",
			opts: UpOpts{
				GlobalOpts: GlobalOpts{
					Profiles: []string{"api", "db", "auth"},
				},
				Build: true,
			},
			want: []string{
				"--profile", "api",
				"--profile", "db",
				"--profile", "auth",
				"up", "--build",
			},
		},
		{
			name: "detached + service filter",
			opts: UpOpts{
				Detached: true,
				Services: []string{"api"},
			},
			want: []string{"up", "-d", "api"},
		},
		{
			name: "all the optional flags",
			opts: UpOpts{
				Detached:      true,
				Build:         true,
				ForceRecreate: true,
				RemoveOrphans: true,
				Wait:          true,
				Pull:          "always",
				Scale:         []string{"worker=3"},
			},
			want: []string{
				"up", "-d", "--build", "--force-recreate",
				"--remove-orphans", "--wait", "--pull", "always",
				"--scale", "worker=3",
			},
		},
		{
			name: "project name + env file",
			opts: UpOpts{
				GlobalOpts: GlobalOpts{
					ProjectName: "demo",
					EnvFile:     ".env.local",
				},
				Detached: true,
			},
			want: []string{"--project-name", "demo", "--env-file", ".env.local", "up", "-d"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildUpArgs(tc.opts)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BuildUpArgs:\n got:  %v\n want: %v", got, tc.want)
			}
		})
	}
}

func TestBuildDownArgs(t *testing.T) {
	cases := []struct {
		name string
		opts DownOpts
		want []string
	}{
		{
			name: "zero value",
			opts: DownOpts{},
			want: []string{"down"},
		},
		{
			name: "remove volumes + orphans + images=all + timeout",
			opts: DownOpts{
				Volumes:       true,
				RemoveOrphans: true,
				RemoveImages:  "all",
				Timeout:       10,
			},
			want: []string{"down", "-v", "--remove-orphans", "--rmi", "all", "-t", "10"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildDownArgs(tc.opts)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BuildDownArgs:\n got:  %v\n want: %v", got, tc.want)
			}
		})
	}
}

func TestBuildLogsArgs(t *testing.T) {
	cases := []struct {
		name string
		opts LogsOpts
		want []string
	}{
		{
			name: "zero value",
			opts: LogsOpts{},
			want: []string{"logs"},
		},
		{
			name: "tail + follow + timestamps",
			opts: LogsOpts{Tail: 200, Follow: true, Timestamps: true},
			want: []string{"logs", "--timestamps", "--tail", "200", "--follow"},
		},
		{
			name: "since + until + service filter",
			opts: LogsOpts{
				Since:    "15m",
				Until:    "1m",
				Services: []string{"api", "db"},
			},
			want: []string{"logs", "--since", "15m", "--until", "1m", "api", "db"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildLogsArgs(tc.opts)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BuildLogsArgs:\n got:  %v\n want: %v", got, tc.want)
			}
		})
	}
}

func TestBuildRunArgs(t *testing.T) {
	opts := RunOpts{
		Service:    "worker",
		Cmd:        []string{"pytest", "-q"},
		Rm:         true,
		NoDeps:     true,
		Entrypoint: "/bin/bash",
		User:       "1000:1000",
		WorkDir:    "/app",
		Volumes:    []string{"./tmp:/tmp"},
		Ports:      []string{"8080:8080"},
	}
	got := BuildRunArgs(opts)

	// Env is a map so iteration order isn't stable — exclude it from
	// this case and test it separately.
	want := []string{
		"run", "--rm", "--no-deps",
		"--entrypoint", "/bin/bash",
		"-u", "1000:1000",
		"-w", "/app",
		"-v", "./tmp:/tmp",
		"-p", "8080:8080",
		"worker", "pytest", "-q",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildRunArgs:\n got:  %v\n want: %v", got, want)
	}
}

func TestBuildRunArgs_EnvOrderIndependent(t *testing.T) {
	got := BuildRunArgs(RunOpts{
		Service: "worker",
		Env:     map[string]string{"FOO": "1", "BAR": "2"},
	})
	// Pull out the -e KEY=VAL pairs and sort for a deterministic compare.
	var envPairs []string
	var rest []string
	for i := 0; i < len(got); i++ {
		if got[i] == "-e" && i+1 < len(got) {
			envPairs = append(envPairs, got[i+1])
			i++
			continue
		}
		rest = append(rest, got[i])
	}
	sort.Strings(envPairs)
	wantEnv := []string{"BAR=2", "FOO=1"}
	if !reflect.DeepEqual(envPairs, wantEnv) {
		t.Errorf("env pairs:\n got:  %v\n want: %v", envPairs, wantEnv)
	}
	wantRest := []string{"run", "worker"}
	if !reflect.DeepEqual(rest, wantRest) {
		t.Errorf("non-env args:\n got:  %v\n want: %v", rest, wantRest)
	}
}

func TestBuildBuildArgs(t *testing.T) {
	got := BuildBuildArgs(BuildOpts{NoCache: true, Pull: true, Services: []string{"api"}})
	want := []string{"build", "--no-cache", "--pull", "api"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildBuildArgs:\n got:  %v\n want: %v", got, want)
	}
}

func TestBuildPsArgs(t *testing.T) {
	got := BuildPsArgs(PsOpts{All: true, Format: "json"})
	want := []string{"ps", "-a", "--format", "json"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildPsArgs:\n got:  %v\n want: %v", got, want)
	}
}

func TestBuildExecArgs(t *testing.T) {
	got := BuildExecArgs(ExecOpts{
		Service: "api",
		Cmd:     []string{"bash"},
		NoTTY:   true,
		WorkDir: "/app",
	})
	want := []string{"exec", "-T", "-w", "/app", "api", "bash"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BuildExecArgs:\n got:  %v\n want: %v", got, want)
	}
}

func TestBinaryArgs(t *testing.T) {
	cases := []struct {
		bin      Binary
		extra    []string
		wantBase string
		wantArgs []string
	}{
		{Binary{Base: "docker", Sub: "compose"}, []string{"up", "-d"}, "docker", []string{"compose", "up", "-d"}},
		{Binary{Base: "docker-compose"}, []string{"up", "-d"}, "docker-compose", []string{"up", "-d"}},
	}
	for _, tc := range cases {
		base, args := tc.bin.Args(tc.extra...)
		if base != tc.wantBase || !reflect.DeepEqual(args, tc.wantArgs) {
			t.Errorf("Binary.Args:\n got:  %s %v\n want: %s %v", base, args, tc.wantBase, tc.wantArgs)
		}
	}
}
