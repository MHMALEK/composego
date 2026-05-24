# composego

A small, typed Go wrapper around `docker compose` (v2 plugin) and `docker-compose` (v1 standalone).

It's not a reimplementation — every operation shells out to compose itself. What composego adds is a **typed options surface**, **automatic binary detection**, and **pure arg-building helpers** so call sites stay readable and the arg construction is unit-testable.

```go
err := composego.Up(ctx, composego.UpOpts{
    GlobalOpts: composego.GlobalOpts{
        Profiles: []string{"api", "db"},
    },
    Detached: true,
    Build:    true,
})
```

vs. the hand-rolled version:

```go
cmd := exec.Command("docker", "compose", "-f", "docker-compose.yml",
    "--profile", "api", "--profile", "db", "up", "-d", "--build")
cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
_ = cmd.Run()
```

## Install

```sh
go get github.com/MHMALEK/composego
```

Requires Go 1.21+. Either `docker compose` or `docker-compose` must be on `PATH`.

## Supported operations

| Function | Compose subcommand |
|---|---|
| `composego.Up`    | `compose up`    |
| `composego.Down`  | `compose down`  |
| `composego.Logs`  | `compose logs`  |
| `composego.Run`   | `compose run`   |
| `composego.Build` | `compose build` |
| `composego.Ps`    | `compose ps`    |
| `composego.Exec`  | `compose exec`  |

Each operation has a paired `Build<Op>Args(opts) []string` helper that's pure — useful for table-driven tests without touching docker.

## Binary resolution

`composego.ResolveBinary` picks one of:

1. `$COMPOSEGO_BINARY` — verbatim if set. Split on first space: `docker compose`, `docker-compose`, `/usr/local/bin/docker compose` all valid.
2. `docker compose` (v2 plugin) — preferred if `docker compose version` exits 0.
3. `docker-compose` (v1 standalone) — fallback.

If none are found, all operations return `composego.ErrBinaryNotFound`.

## Capturing output

Package-level functions stream to `os.Stdout` / `os.Stderr`. To capture, use a `Runner`:

```go
var buf bytes.Buffer
runner := composego.Runner{Stdout: &buf, Stderr: &buf}
_ = runner.Ps(ctx, composego.PsOpts{All: true, Format: "json"})
fmt.Println(buf.String())
```

## Example

See [examples/basic](examples/basic) for a tiny up → logs → down flow.

## Why this exists

This was extracted from a CLI that orchestrated a multi-service dev environment and ended up with `os/exec.Command("docker-compose", ...)` boilerplate sprinkled across half a dozen subcommands. Centralizing the arg construction made:

- **Call sites readable** — they describe *intent* (`UpOpts{Detached: true, Build: true}`) instead of an opaque `[]string` of flags.
- **Args testable** — the order, presence, and value of every flag is verifiable without shelling out.
- **Compose v1↔v2 transition trivial** — one detection function instead of every call site picking.

## License

[MIT](LICENSE)
