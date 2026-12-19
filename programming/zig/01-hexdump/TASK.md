# 01 — hexdump (Zig)

## Goal
Practice Zig's systems side: file I/O, slices/bytes, formatting, error unions, and manual memory/allocator awareness. `hexdump` is a classic utility and handy for cybersec work.

## Task
Build a small CLI utility `hexdump` that prints a file's contents in a hex + ASCII view.

### Behavior
- Takes a file path as an argument (reading from stdin is a stretch goal).
- Prints output in rows of 16 bytes (configurable row size is optional).
- Each row shows: offset, hex bytes, and ASCII representation.
- Non-printable bytes are rendered as `.` in the ASCII column.
- Handles empty files cleanly (no crash, no garbage output).

### Example
```text
00000000  48 65 6c 6c 6f 2c 20 57  6f 72 6c 64 21 0a        |Hello, World!.|
```

(Exact spacing/format is your choice; keep it readable and consistent.)

## Requirements
- Buildable with Zig (use `zig build` or `zig run` — your choice when you init).
- No third-party dependencies.
- Do not load the entire file into memory blindly; read in chunks/buffers.
- Handle errors with Zig's error handling (`!`, `try`, `catch`) — no silent failures.
- Be careful with bounds when formatting the last (short) row.

## Suggested time
60–120 minutes.

## Hints
- A fixed buffer (e.g. `[4096]u8`) is enough; process it in 16-byte rows.
- `std.fs.cwd().openFile` / `std.io` (or the current Zig std I/O API for your Zig version) — check your local `zig version` and use matching docs.
- For ASCII: printable range is roughly `0x20..=0x7E`.
- Format with `std.fmt` / writer APIs; keep formatting logic separate from file reading so it's easy to reason about.
- Watch out for the final partial line: pad hex columns so ASCII stays aligned.

## Resources
- Zig Language Reference: https://ziglang.org/documentation/master/
- Zig Standard Library docs (match your version): https://ziglang.org/documentation/master/std/
- Zig Guide — Working with Files (community): https://zig.guide/standard-library/files/
- ZigLearn: https://ziglang.org/learn/
- `zig help` / `zig std` (opens local std docs) — useful offline.

## Acceptance criteria
- [ ] Builds/runs with your chosen Zig setup.
- [ ] Correct offset/hex/ASCII output for a known small file.
- [ ] Last line is formatted correctly when file size is not a multiple of 16.
- [ ] Non-printable bytes show as `.`.
- [ ] Empty file produces no panic/corrupt output.
- [ ] Reads in chunks (not one giant allocation of the whole file).

## Stretch (optional)
- Support `-n <bytes>` (limit output length) and `-s <offset>` (seek).
- Read from stdin when no file is given or when file is `-`.
- Add a canonical `xxd`-compatible mode.
- Colorize non-ASCII/null bytes (ANSI) behind a flag.
