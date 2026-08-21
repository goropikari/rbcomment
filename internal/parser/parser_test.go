package parser_test

import (
	"testing"

	"github.com/goropikari/rbcomment/internal/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRubyComments(t *testing.T) {
	t.Run("when Ruby comments precede symbols and appear inline: associates symbols and preserves ranges", func(t *testing.T) {
		// Arrange
		source := []byte("# docs\nclass Greeter\n  # TODO: greet\n  def hello(name) # NOTE: inline\n    name\n  end\nend\n")

		// Act
		comments, err := (parser.Parser{}).Parse(source, parser.Options{Path: "sample.rb", Mode: "all", Tags: []string{"TODO", "NOTE"}, ContextLines: 1})

		// Assert
		require.NoError(t, err)
		require.Len(t, comments, 3)
		require.NotNil(t, comments[0].SymbolName)
		assert.True(t, comments[0].IsDoc)
		assert.Equal(t, "Greeter", *comments[0].SymbolName)
		assert.Equal(t, 3, comments[1].CommentStart)
		assert.Equal(t, 3, comments[1].CommentEnd)
		assert.Equal(t, []string{"TODO"}, comments[1].Tags)
		assert.False(t, comments[2].IsDoc)
	})
}

func TestParseModes(t *testing.T) {
	t.Run("when doc mode receives an inline comment: excludes the inline comment", func(t *testing.T) {
		// Arrange
		source := []byte("# docs\nclass Greeter\n  # TODO: greet\n  def hello; end\nend\n")

		// Act
		docs, err := (parser.Parser{}).Parse(source, parser.Options{Mode: "doc", Tags: []string{"TODO"}, ContextLines: 1})

		// Assert
		require.NoError(t, err)
		assert.Len(t, docs, 2)
	})
	t.Run("when tagged mode receives a selected tag: emits only the tagged comment", func(t *testing.T) {
		// Arrange
		source := []byte("# docs\nclass Greeter\n  # TODO: greet\n  def hello; end\nend\n")

		// Act
		tagged, err := (parser.Parser{}).Parse(source, parser.Options{Mode: "tagged", Tags: []string{"TODO"}, ContextLines: 1})

		// Assert
		require.NoError(t, err)
		require.Len(t, tagged, 1)
		assert.Equal(t, "TODO: greet", tagged[0].Text)
	})
}

func TestParseCommentBlocks(t *testing.T) {
	t.Run("when consecutive comments are indented: groups them into one block", func(t *testing.T) {
		// Arrange
		source := []byte("class Greeter\n  # first line\n  # second line\n  def hello; end\nend\n")

		// Act
		comments, err := (parser.Parser{}).Parse(source, parser.Options{Mode: "all", ContextLines: 1})

		// Assert
		require.NoError(t, err)
		require.Len(t, comments, 1)
		assert.Equal(t, "first line\nsecond line", comments[0].Text)
		assert.Equal(t, 2, comments[0].CommentStart)
		assert.Equal(t, 3, comments[0].CommentEnd)
	})

	t.Run("when a comment follows code inline: keeps it separate from the next comment", func(t *testing.T) {
		// Arrange
		source := []byte("class Greeter\n  def hello; end # inline\n  # standalone\nend\n")

		// Act
		comments, err := (parser.Parser{}).Parse(source, parser.Options{Mode: "all", ContextLines: 1})

		// Assert
		require.NoError(t, err)
		require.Len(t, comments, 2)
		assert.Equal(t, "inline", comments[0].Text)
		assert.Equal(t, "standalone", comments[1].Text)
	})
}
