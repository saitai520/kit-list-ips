# kit-list-ips — Agent instructions

Simple Go CLI that lists all non-loopback local IPv4 addresses plus the outbound IP (via UDP dial to 8.8.8.8:53 — sub-30ms).

## Build

```bash
go build -ldflags "-w -s" -o kit-list-ips .
```

Cross-compiles (build.sh): darwin/arm64 → `bin/kit-list-ips-xos-arm`. Windows amd64 and darwin amd64 are also in `bin/` but the build script has those commented out.

Version is injected at build time (ldflags `-X main.version=<value>`), but `build.sh` currently passes `-X main.env=${1}` which has no effect — the actual vars in main.go are `version`, `commit`, `buildTime`. Only `--version` flag is exposed.

Run: `./kit-list-ips`

## Deploy

`upload.sh` SCPs the binary in parallel (max 5 jobs) to a fixed list of hosts.

## Structure

- `main.go` — single file, zero external deps (stdlib only), Go 1.26.1
- `bin/` — pre-built binaries
- `build.sh`, `upload.sh` — dev workflow scripts

No tests, no CI, no lint/typecheck config. No `go mod tidy` needed (no external modules).
