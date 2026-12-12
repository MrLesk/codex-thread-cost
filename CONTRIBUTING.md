# Development

Users install the bundled executables through Codex. Only contributors need Go.

Run the core tests:

```text
go test ./src
```

Build for your current computer:

```text
go build -trimpath -ldflags="-s -w" -o thread-cost ./src
```

The binaries in `plugins/thread-cost/bin/` are built from `src/` with Go 1.27, `CGO_ENABLED=0`, `-buildvcs=false`, `-trimpath`, and `-ldflags="-s -w"`. Set `GOOS` and `GOARCH` to build each supported target:

| Go target | Package directory |
| --- | --- |
| darwin/arm64 | Darwin-arm64 |
| darwin/amd64 | Darwin-x86_64 |
| linux/arm64 | Linux-aarch64 |
| linux/amd64 | Linux-x86_64 |
| windows/arm64 | Windows-ARM64 |
| windows/amd64 | Windows-AMD64 |

Name the executable `thread-cost`, or `thread-cost.exe` on Windows. Rebuild the binaries whenever runtime code or embedded rates change.

Automated tests cover core pricing, usage accounting, and title behavior only.

After rebuilding all six binaries, regenerate and verify the checksum manifest from `plugins/thread-cost/bin/` in a shell with GNU coreutils.

```sh
sha256sum */thread-cost */thread-cost.exe > SHA256SUMS
sha256sum --check SHA256SUMS
```

Commit `SHA256SUMS` with the binaries.
