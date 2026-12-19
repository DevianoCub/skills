# `os` in Go — practical notes for `filehash`

`os` is the standard package for interacting with the operating system: process args, files, exit codes, env, processes, etc. For this task you mainly need args, file opening, and exit codes.

## 1) `os.Args` — command-line arguments

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    fmt.Println(os.Args)
    // go run . a.txt b.txt
    // os.Args = ["./filehash", "a.txt", "b.txt"]
    // os.Args[0] = program name
    // os.Args[1:] = user-provided args
}
```

`os.Args` is just a string slice. For flags like `-workers 4`, prefer the stdlib `flag` package:

```go
import "flag"

workers := flag.Int("workers", 4, "number of concurrent workers")
flag.Parse()

files := flag.Args() // positional args after flags
```

`flag.Parse()` reads `os.Args[1:]`; after that `flag.Args()` returns file paths.

## 2) `os.Open` — open a file for reading

```go
f, err := os.Open("a.bin")
if err != nil {
    // file not found, no permissions, it's a directory, etc.
    fmt.Fprintln(os.Stderr, "open:", err)
    return
}
defer f.Close() // close when function returns
```

- `os.Open(name)` opens a file **read-only**.
- Returns `(*os.File, error)`.
- If `err != nil`, do not use `f`.
- `*os.File` implements `io.Reader` (and `io.Writer` when opened for writing), so you can pass it to `io.Copy`, `bufio.NewScanner`, hashers, etc.

Core pattern for this task:

```go
f, err := os.Open(path)
if err != nil {
    return err
}
defer f.Close()

h := sha256.New()
if _, err := io.Copy(h, f); err != nil { // streams in chunks, not whole file
    return err
}
sum := h.Sum(nil)
```

Why not `os.ReadFile`? `os.ReadFile` reads the **whole file into memory**. `io.Copy` streams it with a buffer, which is better for large files.

## 3) `os.Create` / `os.OpenFile` (for later)

```go
out, err := os.Create("out.txt") // create/truncate for writing
```

```go
f, err := os.OpenFile("log.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
```

Not needed for `filehash`, but useful: `Open` = read, `Create` = write, `OpenFile` = full control (flags + permissions).

## 4) `f.Close()` — why it matters

```go
f, err := os.Open(path)
if err != nil { return err }
defer f.Close()
```

`Close()` releases the OS file descriptor. If you open many files and never close them, you can hit `too many open files`.

Nuance: `Close()` can also return an error. For read-only files, `defer f.Close()` is usually fine. For writes, check close errors explicitly (buffered data may be lost). Start simple here.

## 5) `os.Exit` — exit code

```go
os.Exit(0) // success
os.Exit(1) // error
```

In shell:

```bash
./filehash a.bin
echo $?   # 0 on success, non-zero on error
```

Nuance: `os.Exit` terminates the process **immediately**; `defer` does not run. Common pattern:

```go
func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

Put logic in `run() error`; keep `main` small. Then `defer`s inside `run()` still work.

## 6) `os.Stderr` / `os.Stdout`

```go
fmt.Println("hash...")                  // stdout (normal output)
fmt.Fprintln(os.Stderr, "open:", err)   // stderr (errors)
```

Important for CLI tools: output can be piped (`filehash *.bin > sums.txt`) while errors stay separate.

## 7) `os.Stat` (sometimes useful)

```go
info, err := os.Stat(path)
if err != nil { /* does not exist / no access */ }
fmt.Println(info.Size())
fmt.Println(info.IsDir())
```

Can be useful if you want a clean error when a directory is passed.

## 8) Small skeleton idea (not a full solution)

```go
func hashFile(path string) (string, error) {
    f, err := os.Open(path)
    if err != nil {
        return "", err
    }
    defer f.Close()

    h := sha256.New()
    if _, err := io.Copy(h, f); err != nil {
        return "", err
    }
    return hex.EncodeToString(h.Sum(nil)), nil
}

func run() error {
    // parse flags
    // collect paths
    // start workers
    // print results / return error if any file failed
    return nil
}

func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

Main idea: `os` gives you the "door" to files/args/process, then you pass `*os.File` into stdlib interfaces (`io.Reader`) so the code stays composable.
