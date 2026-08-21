# rbcomment

Ruby のコメントを抽出し、レビューやコード分析で扱いやすい JSON Lines として出力する CLI です。[gocomment](https://github.com/goropikari/gocomment) の Ruby 向け実装として、Tree-sitter Ruby でソースコードを解析します。

Go のバイナリとして配布するため、実行時に Ruby や gem は必要ありません。

## インストール

Go がインストールされている場合は、次のコマンドでインストールできます。

```sh
go install github.com/goropikari/rbcomment/cmd/rbcomment@latest
```

または、リポジトリを取得してビルドします。

```sh
git clone https://github.com/goropikari/rbcomment.git
cd rbcomment
go build -o rbcomment ./cmd/rbcomment
```

## 使い方

ファイル、ディレクトリ、または標準入力からパスを受け取ります。出力は 1 コメント 1 行の JSON Lines です。

```sh
# Ruby ファイルを解析
rbcomment app/models/user.rb

# ディレクトリを再帰的に解析
rbcomment app/

# 標準入力からパスを受け取る
printf '%s\n' app/models/user.rb | rbcomment

# TODO / FIXME などのタグ付きコメントだけを抽出
rbcomment --mode tagged --tags TODO,FIXME app/

# ドキュメントコメントだけを抽出
rbcomment --mode doc lib/

# Git の変更行に関係するコメントだけを抽出
rbcomment diff
```

### モード

- `all`：すべてのコメント（デフォルト）
- `doc`：直後のクラス、モジュール、メソッドなどに関連するドキュメントコメント
- `tagged`：`TODO`、`FIXME`、`NOTE` など指定したタグを含むコメント

コードコンテキストはデフォルトでコメントの後ろ 3 行です。変更できます。

```sh
rbcomment --context-lines 1 app/models/user.rb
rbcomment --strict app/models/user.rb
```

`--strict` を指定すると、解析エラーが発生した場合に終了ステータスが 0 以外になります。

## 設定

プロジェクトルートの `.rbcomment.yaml`、または `~/.rbcomment/config.yaml` を自動的に読み込みます。`--config` で明示的な設定ファイルも指定できます。

```yaml
mode: tagged
tags:
  - TODO
  - FIXME
context_lines: 1
exclude:
  - vendor
  - tmp
exclude_comments:
  - "# generated"
```

CLI オプションは設定ファイルの値より優先されます。`exclude` には再帰探索から除外するディレクトリ名、`exclude_comments` には完全一致で除外するコメント本文を指定します。

## JSON Lines の主なフィールド

各行には次の情報が含まれます。

- `path`：Ruby ファイルのパス
- `comment`：コメント本文
- `comment_start_line` / `comment_end_line`：コメントの行範囲
- `code_context`：コメントに続くコードコンテキスト
- `code_start_line` / `code_end_line`：コードコンテキストの行範囲
- `is_doc`：ドキュメントコメントかどうか
- `tags`：検出されたタグ
- `symbol_name` / `symbol_kind`：関連するシンボル
- `total_file_lines`：ファイル総行数

## 開発

```sh
make fmt
make lint
make test
make build
```

Tree-sitter Ruby の文法を使っているため、Ruby の構文を Ruby ランタイムなしで解析できます。
