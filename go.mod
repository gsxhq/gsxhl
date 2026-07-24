module github.com/gsxhq/gsxhl

go 1.26.1

require (
	github.com/gsxhq/tree-sitter-gsx v0.0.0
	github.com/jackielii/go-tree-sitter-highlight v0.1.0
	github.com/tree-sitter/go-tree-sitter v0.25.0
	github.com/tree-sitter/tree-sitter-css v0.25.0
	github.com/tree-sitter/tree-sitter-javascript v0.25.0
)

require github.com/mattn/go-pointer v0.0.1 // indirect

replace github.com/gsxhq/tree-sitter-gsx => ../tree-sitter-gsx
