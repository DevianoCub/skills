# 01 — filehash (Go)

## Goal
Practice Go concurrency and I/O: goroutines, channels/WaitGroup, file handling, and the `crypto/sha256` standard library. Build a tool you'd actually use to verify files.

## Task
Build a small CLI utility `filehash` that computes SHA-256 hashes for one or more files, hashing files concurrently.

### Behavior
- Accepts one or more file paths as arguments.
- Prints each file's SHA-256 hex digest and its path.
- Hashes multiple files concurrently (worker pool or bounded goroutines).
- On per-file errors (missing file, permission denied), report the error for that file but continue processing others; final exit code should be non-zero if any file failed.

### CLI
```text
filehash <file> [file...]
filehash -workers 4 <file> [file...]
```

Example:

```bash
filehash ./a.bin ./b.bin
# 3b2c...  ./a.bin
# 9f10...  ./b.bin

filehash -workers 2 *.iso
```

(You can pick the exact output format; make it stable and easy to pipe.)

## Requirements
- Use only the Go standard library.
- Concurrency must be bounded (do not spawn an unbounded goroutine per file without thinking) — a worker pool or a semaphore is fine.
- Avoid data races; verify with `go run -race` / `go test -race`.
- Stream file contents (`io.Copy` into a hasher) — do not read whole large files into memory.
- Handle errors explicitly; do not ignore `Close()`/copy errors.

## Suggested time
60–120 minutes.

## Hints
- `sha256.New()` implements `io.Writer`; `io.Copy(hasher, f)` is the core pattern.
- For deterministic output, collect results and print in input order (or clearly document unordered output). A small struct like `{idx, path, sum, err}` helps.
- `sync.WaitGroup` + a jobs channel is enough for a worker pool.
- `flag` package is fine for `-workers`.
- Test with `go test -race ./...` and with a big file to make sure you stream.

## Resources
- Go by Example — Goroutines: https://gobyexample.com/goroutines
- Go by Example — Worker Pools: https://gobyexample.com/worker-pools
- Go by Example — SHA256 Hashes: https://gobyexample.com/sha256-hashes
- `crypto/sha256`: https://pkg.go.dev/crypto/sha256
- `io.Copy`: https://pkg.go.dev/io#Copy
- `sync.WaitGroup`: https://pkg.go.dev/sync#WaitGroup

## Acceptance criteria
- [ ] Builds with `go build ./...`.
- [ ] Correct hashes (compare against `sha256sum` on a known file).
- [ ] Multiple files are processed concurrently with bounded workers.
- [ ] `go test -race ./...` passes (include at least one test for the hashing function).
- [ ] A bad path does not crash the whole run; error is reported and exit code is non-zero.
- [ ] Large files are streamed (no `os.ReadFile` on the target file).

## Stretch (optional)
- Add `-algo` (`sha256`/`sha1`/`md5`) to compare digests (useful for forensics labs).
- Add `-check <manifest>` mode that verifies hashes from a file (like `sha256sum -c`).
- Print progress/throughput for large files.
- Support `-json` output.
