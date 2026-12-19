# 01 — logfilter (Rust)

## Goal
Practice Rust basics that matter for real CLI tools: argument handling, file I/O, iterators, `Result`-based error handling, and small tests.

## Task
Build a small CLI utility `logfilter` that filters lines from a file (or stdin) by a substring/pattern.

### Behavior
- Reads input from a file path argument, or from `stdin` when no file is given.
- Prints only lines that match the given query.
- Exit code `0` on success (including "no matches"), non-zero on runtime errors (file not found, read error, bad args).

### CLI
Support at least:

```text
logfilter <query> [file]
logfilter -i <query> [file]      # case-insensitive match
logfilter -n <query> [file]      # prefix output with line number
logfilter -i -n <query> [file]   # flags can be combined
```

Examples:

```bash
echo -e "INFO started\nERROR boom\ninfo done" | logfilter ERROR
# ERROR boom

logfilter -i error app.log
# INFO ...? (no)  -> prints lines containing "error" in any case

logfilter -n -i error app.log
# 12: ERROR boom
```

(Exact formatting is up to you, but make it consistent and document it in a short `--help`.)

## Requirements
- No external crates required (std is enough). `clap` is optional, but try manual arg parsing first — it's good practice.
- Do not `unwrap()` on user input / I/O paths; return/print meaningful errors.
- Handle stdin and file input through a common code path (e.g. read from `impl BufRead`).
- Keep functions small and testable.

## Suggested time
60–120 minutes.

## Hints
- Model args as a small struct (e.g. `Config { query, path, ignore_case, line_numbers }`).
- For case-insensitive matching, compare on a normalized copy (`to_lowercase()`), but be mindful of what you normalize.
- `std::io::stdin().lock()` gives a `BufRead`; `BufReader<File>` does too.
- Write the matcher as a pure function so you can unit test it without touching the filesystem.

## Resources
- The Rust Book — Error Handling: https://doc.rust-lang.org/book/ch09-00-error-handling.html
- The Rust Book — An I/O Project (`minigrep`): https://doc.rust-lang.org/book/ch12-00-an-io-project.html
- `std::io::BufRead`: https://doc.rust-lang.org/std/io/trait.BufRead.html
- `std::env::args`: https://doc.rust-lang.org/std/env/fn.args.html
- Command Line Apps in Rust (book): https://rust-cli.github.io/book/

## Acceptance criteria
- [ ] Builds with `cargo build`.
- [ ] Works with both file and stdin.
- [ ] `-i` and `-n` work (including combined).
- [ ] Bad input produces a clear error and non-zero exit.
- [ ] At least 2 unit tests for the matching/formatting logic.
- [ ] No panics on normal bad input (missing file, missing args).

## Stretch (optional)
- Add `-v` (invert match).
- Add `-c` (count matches only).
- Support multiple files and print `filename:` prefix.
- Exit with code `1` when no matches (like `grep`) and document the choice.
