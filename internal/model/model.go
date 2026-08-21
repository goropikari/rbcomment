package model

type Comment struct {
	Path           string   `json:"path"`
	Text           string   `json:"comment"`
	CommentStart   int      `json:"comment_start_line"`
	CommentEnd     int      `json:"comment_end_line"`
	CodeContext    string   `json:"code_context"`
	CodeStart      int      `json:"code_start_line"`
	CodeEnd        int      `json:"code_end_line"`
	IsDoc          bool     `json:"is_doc"`
	Tags           []string `json:"tags"`
	SymbolName     *string  `json:"symbol_name"`
	SymbolKind     *string  `json:"symbol_kind"`
	TotalFileLines int      `json:"total_file_lines"`
}
