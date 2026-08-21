# rbcomment

Extract comments from Ruby source code as review-ready JSON Lines. rbcomment is the Ruby-oriented counterpart to [gocomment](https://github.com/goropikari/gocomment) and uses Tree-sitter Ruby.

It is distributed as a Go binary, so Ruby and gems are not required at runtime.

日本語: [README.ja.md](README.ja.md)

## Installation

```sh
go install github.com/goropikari/rbcomment/cmd/rbcomment@latest
```

Or build from source:

```sh
git clone https://github.com/goropikari/rbcomment.git
cd rbcomment
go build -o rbcomment ./cmd/rbcomment
```

## Usage

Input can be Ruby files, directories, or paths read from standard input. Output is one JSON object per comment as JSON Lines.

```sh
rbcomment app/models/user.rb
rbcomment app/
printf '%s\n' app/models/user.rb | rbcomment
rbcomment --mode tagged --tags TODO,FIXME app/
rbcomment --mode doc lib/
rbcomment diff
```

Modes are `all` (default), `doc`, and `tagged`. Code context contains the following three lines by default; use `--context-lines` to change it. `--strict` makes file and parse errors return a non-zero status.

Use `rbcomment diff [ref] [-- path ...]` to emit comments overlapping changed Git lines. The default ref is `HEAD`.

## Configuration

rbcomment loads `.rbcomment.yaml` from the project root or `~/.rbcomment/config.yaml`. Use `--config` to select another file.

```yaml
mode: tagged
tags: [TODO, FIXME]
context_lines: 1
exclude: [vendor, tmp]
exclude_comments: ["# generated"]
```

## Output schema

Each JSON Lines record conforms to [`schema/rbcomment.schema.json`](schema/rbcomment.schema.json). It contains the source path, comment text and line range, code context and line range, tags, documentation status, associated symbol, and total file lines.

## Development

```sh
make fmt
make lint
make test
make build
```

Ruby syntax is parsed with Tree-sitter, without requiring a Ruby runtime.
