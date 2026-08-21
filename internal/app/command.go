package app

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

type exitError int

func (e exitError) Error() string { return fmt.Sprintf("command exited with status %d", e) }

type commandFlags struct {
	mode, config, tags, exclude, excludeComments string
	contextLines                                 int
	strict                                       bool
}

func NewCommand(stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	rootFlags := &commandFlags{}

	root := &cobra.Command{
		Use:   "rbcomment [flags] [file|directory ...]",
		Short: "Extract comments from Ruby source files",
		Long: `Ruby ソースコードからコメントを抽出し、1 コメント 1 行の JSON Lines として標準出力に出力します。

入力には Ruby ファイル、ディレクトリ、またはパスを 1 行ずつ並べた標準入力を指定できます。
ディレクトリは再帰的に探索し、.git と vendor はデフォルトで除外します。

モード:
  all     すべてのコメント（デフォルト）
  doc     直後のクラス、モジュール、メソッドなどに関連するコメント
  tagged  --tags で指定したタグを含むコメント

設定ファイルはプロジェクトの .rbcomment.yaml、または ~/.rbcomment/config.yaml
から自動的に読み込まれます。--config を指定すると別の設定ファイルを使えます。

コードコンテキストはコメントの後ろ 3 行がデフォルトです。出力にはコメントの行範囲、
コードコンテキスト、タグ、関連シンボル、ドキュメントコメント判定が含まれます。`,
		Example: `  # Ruby ファイルを解析
  rbcomment app/models/user.rb

  # ディレクトリを再帰的に解析
  rbcomment app/

  # 標準入力からパスを受け取る
  printf '%s\n' app/models/user.rb | rbcomment

  # TODO と FIXME のコメントだけを抽出
  rbcomment --mode tagged --tags TODO,FIXME app/

  # ドキュメントコメントを抽出し、コンテキストを 1 行にする
  rbcomment --mode doc --context-lines 1 lib/`,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return commandStatus(runPaths(args, stdin, stdout, stderr, rootFlags.options(cmd)))
		},
	}
	root.SetOut(stderr)
	root.SetErr(stderr)
	addFlags(root, rootFlags)

	diffFlags := &commandFlags{}
	diff := &cobra.Command{
		Use:   "diff [ref] [-- path ...]",
		Short: "Extract comments affected by Git changes",
		Long: `Git の変更行に重なる Ruby コメントだけを抽出します。

ref を省略すると HEAD と作業ツリーの差分を使います。ref の後ろに -- を置くと、
対象パスを限定できます。出力は通常の rbcomment と同じ JSON Lines です。

Git リポジトリの外で実行した場合や、Git の差分を取得できない場合はエラーになります。`,
		Example: `  # HEAD と作業ツリーの変更
  rbcomment diff

  # HEAD^ との差分を指定
  rbcomment diff HEAD^

  # 対象パスを限定
  rbcomment diff HEAD -- app/models/user.rb lib/`,
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, paths := diffArguments(cmd, args)
			return commandStatus(runDiff(ref, paths, stdout, stderr, diffFlags.options(cmd)))
		},
	}
	addFlags(diff, diffFlags)
	root.AddCommand(diff)

	return root
}

func addFlags(cmd *cobra.Command, flags *commandFlags) {
	cmd.Flags().StringVar(&flags.tags, "tags", "", "tagged モードで抽出するタグ（カンマ区切り、例: TODO,FIXME）")
	cmd.Flags().StringVar(&flags.exclude, "exclude", "", "再帰探索から除外するディレクトリ名（カンマ区切り）")
	cmd.Flags().StringVar(&flags.excludeComments, "exclude-comments", "", "完全一致で除外するコメント本文（カンマ区切り）")
	cmd.Flags().StringVar(&flags.mode, "mode", "", "抽出モード: all, doc, tagged（デフォルト: all）")
	cmd.Flags().StringVar(&flags.config, "config", "", "設定ファイルのパス（未指定時は .rbcomment.yaml または ~/.rbcomment/config.yaml）")
	cmd.Flags().IntVar(&flags.contextLines, "context-lines", 3, "コメントの後ろに含めるコード行数")
	cmd.Flags().BoolVar(&flags.strict, "strict", false, "ファイル読み込み・解析エラー時に処理を中断する")
}

func (flags *commandFlags) options(cmd *cobra.Command) Options {
	var contextLines *int
	if cmd.Flags().Changed("context-lines") {
		contextLines = &flags.contextLines
	}

	return Options{
		Mode:            flags.mode,
		Config:          flags.config,
		Tags:            split(flags.tags),
		Exclude:         split(flags.exclude),
		ExcludeComments: split(flags.excludeComments),
		ContextLines:    contextLines,
		Strict:          flags.strict,
	}
}

func diffArguments(cmd *cobra.Command, args []string) (string, []string) {
	ref := "HEAD"
	paths := []string{}
	dash := cmd.Flags().ArgsLenAtDash()

	if dash >= 0 {
		if dash > 0 {
			ref = args[0]
		}

		return ref, args[dash:]
	}

	if len(args) > 0 {
		ref = args[0]
	}

	if len(args) > 1 {
		paths = args[1:]
	}

	return ref, paths
}

func commandStatus(status int) error {
	if status == 0 {
		return nil
	}

	return exitError(status)
}
