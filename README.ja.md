# rbcomment

Ruby ソースコードのコメントを抽出し、レビューで扱いやすい JSON Lines として出力する CLI です。[gocomment](https://github.com/goropikari/gocomment) の Ruby 向け実装で、Tree-sitter Ruby を使用します。

Go のバイナリとして配布するため、実行時に Ruby や gem は必要ありません。

English: [README.md](README.md)

## インストール

```sh
go install github.com/goropikari/rbcomment/cmd/rbcomment@latest
```

ソースからビルドする場合:

```sh
git clone https://github.com/goropikari/rbcomment.git
cd rbcomment
go build -o rbcomment ./cmd/rbcomment
```

## 使い方

Ruby ファイル、ディレクトリ、または標準入力からパスを受け取ります。出力は 1 コメント 1 行の JSON Lines です。

```sh
rbcomment app/models/user.rb
rbcomment app/
printf '%s\n' app/models/user.rb | rbcomment
rbcomment --mode tagged --tags TODO,FIXME app/
rbcomment --mode doc lib/
rbcomment diff
```

モードは `all`（デフォルト）、`doc`、`tagged` です。コードコンテキストはデフォルトでコメントの後ろ 3 行です。`--context-lines` で変更できます。`--strict` を指定すると、ファイル・解析エラー時に終了ステータスが 0 以外になります。

`rbcomment diff [ref] [-- path ...]` は Git の変更行に重なるコメントだけを出力します。ref のデフォルトは `HEAD` です。

## 設定

プロジェクトルートの `.rbcomment.yaml` または `~/.rbcomment/config.yaml` を読み込みます。`--config` で別のファイルを指定できます。

```yaml
mode: tagged
tags: [TODO, FIXME]
context_lines: 1
exclude: [vendor, tmp]
exclude_comments: ["# generated"]
```

## 出力スキーマ

JSON Lines の各レコードは [`schema/rbcomment.schema.json`](schema/rbcomment.schema.json) に準拠します。ソースパス、コメント本文と行範囲、コードコンテキスト、タグ、doc 判定、関連シンボル、ファイル総行数を含みます。

## 開発

```sh
make fmt
make lint
make test
make build
```
