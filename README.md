# cosmoup

**cosmoup** is a toolchain installer/updater for [Cosmopolitan C](https://github.com/jart/cosmopolitan), considering it as `rustup` for Cosmopolitan C.

## Why This Exists

Cosmopolitan C is an original project by [Justine Tunney](https://justine.lol/) hosted at [jart/cosmopolitan](https://github.com/jart/cosmopolitan), which aims to build a single binary that runs on multiple operating systems (Linux, Windows, macOS, etc.) without requiring separate builds for each platform, empowering famous projects like [llamafile](https://github.com/mozilla-ai/llamafile). 

Previously, the official Cosmopolitan C project provided a prebuilt toolchain in the form of a zip file, where specific versions of the compiler, libraries, and other necessary components were bundled together. This approach was limiting for users who wanted to customize their toolchain or keep it up-to-date with the latest releases.

**cosmoup** was created to address these limitations by providing a flexible and automated way to assemble components of different versions into a single toolchain layout.

## What It Does

**cosmoup** defines a simple DSL named **CosmoupLang** that describes how to assemble a Cosmopolitan C toolchain from various sources (remote URLs, local directories, etc.). It parses and executes **CosmoupLang** scripts to produce a ready-to-use Cosmopolitan C toolchain layout.

## CosmoupLang

- Defines toolchain composition with a tiny DSL (`set`, `import`, `with`, `end`, `link`, `copy`, `exec`, `shexec`).
- Supports local packages and HTTP(S) package/script imports.
- Caches remote downloads and extracted archives in the user cache directory.
- Emits deterministic file actions and blocks conflicting destination paths before execution.
- Produces runnable wrapper scripts for `exec` directives.

## What "Package" Means Here

In `cosmoup`, a package is simply a source of files and/or `.cosmoup` scripts.

A package can be:

- a remote URL (zip, script, or other downloadable artifact)
- a local `.cosmoup` file
- a local directory

When scripts say `import <pkg>` or `copy <pkg> ...`, `<pkg>` means "where to load files/scripts from". It is not necessarily a package-manager package in the npm/apt sense.



## Current Runtime Behavior

The current entrypoint (`go run ./cmd/cosmoup`) does the following:

1. Uses cache directory: `${XDG_CACHE_HOME:-~/.cache}/cosmoup`.
2. Resolves root script: `root.cosmoup` (hard-coded in current `main`).
3. Plans all actions from imports/directives.
4. Detects conflicts among action destinations.
5. Removes `./.cosmocc/` if it exists.
6. Executes actions into `./.cosmocc`.

Note: there are no CLI flags yet; paths are currently fixed in code.

## Quick Start

### 1. Prerequisites

- Go 1.24+ (module targets Go 1.25).
- Linux/macOS environment (project currently emits shell-based trampolines and has partial Windows TODOs).

### 2. Run

```bash
go run ./cmd/cosmoup
```

If `root.cosmoup` is present and valid, output is written to:

```text
./.cosmocc
```

## Script Language

Each non-empty, non-comment line is:

```text
<verb> <object> [arg1 arg2 ...]
```

Comments start with `#`.
Quoted tokens (`"..."`) are supported.

### Variables

Use `set` and `${VAR}` interpolation:

```text
set REPO https://example.com/releases
import ${REPO}/core.cosmoup
```

Interpolation is done at parse time.

- Undefined variable -> parse error.
- Unterminated `${...` -> parse error.

### Directives

#### `set <name> <value>`

Defines a variable for later interpolation.

#### `import <pkg>`

Resolves and imports another package/script.

#### `with <pkg> [fs-only]` / `end with`

Temporarily changes the default package context for nested directives.

- `with <pkg>`: imports scripts from `<pkg>`, then enters block.
- `with <pkg> fs-only`: resolves package filesystem only, without importing its scripts.

`end` must match block name exactly:

```text
end with
```

#### Filesystem directives

Supported verbs:

- `link`
- `copy`
- `exec`
- `shexec`

Forms:

```text
<verb> <pkg> <src> <dst>
<verb> <pkg> <path>
```

Single-path form is shorthand for `<src> == <dst>`.

Special destination shorthand:

- If `<dst>` ends with `%`, final destination becomes `<dst-without-%><src>`.

Examples:

```text
copy ./toolchain include include
link ./toolchain bin/%
```

Path rules:

- Paths are normalized (`.` / `..` cleaned).
- Absolute paths are rejected.
- Paths starting with `..` are rejected.

### Execution semantics per verb

- `link`: create symlink in workdir to source file in package fs.
- `copy`: copy file bytes and preserve source mode bits.
- `exec`: create executable shell trampoline that invokes package binary through Cosmopolitan APE loader.
- `shexec`: currently behaves like `copy` (direct file copy), intended for shell-executable use.

## Package Resolution

`import` and package arguments accept:

### 1. HTTP/HTTPS URL

- Downloaded and cached by URL hash.
- If archive extraction is supported, extracted directory is used as package root.
- Otherwise treated as single script package.

### 2. Local `.cosmoup` file

- Treated as a single-script package.

### 3. Local directory

- All `*.cosmoup` files in that directory are parsed and imported.
- Filesystem operations read content from this directory.

`~` is expanded to user home for local paths.

## Conflict Detection

Before execution, planner verifies:

- No two actions write the same destination path.
- No action writes inside a path already written as a parent path by another action.

On conflict, a traced error is printed with directive origins.

## Example Root Script

`root.cosmoup` in this repository:

```text
set REPO "https://github.com/hsfzxjy/cosmocc-repack/releases/download/cosmocc_4.0.2-99-ge675aec98_z0.0.60"
import ${REPO}/bin.zip
import ${REPO}/include.zip
import ${REPO}/gcc.cosmoup
import ${REPO}/x86_64-lib.zip
import ${REPO}/aarch64-lib.zip
import ${REPO}/x86_64-lib-tiny.zip
import ${REPO}/aarch64-lib-tiny.zip
```

## License

See `LICENSE`.

