.PHONY: test sync-queries

test:
	go test ./...

# Refresh the copied CSS/JavaScript highlight queries from the grammar
# versions go.mod pins. //go:embed cannot read across module boundaries, so
# these two files are copies; this target is how they stay honest. The gsx
# query is not copied — it arrives with its parser from tree-sitter-gsx.
#
# Run after bumping either grammar, then `make test`: TestQueriesCompile
# checks each query against the grammar it is paired with.
sync-queries:
	@set -e; \
	css=$$(go list -m -f '{{.Dir}}' github.com/tree-sitter/tree-sitter-css); \
	js=$$(go list -m -f '{{.Dir}}' github.com/tree-sitter/tree-sitter-javascript); \
	cp "$$css/queries/highlights.scm" queries/css/highlights.scm; \
	cp "$$js/queries/highlights.scm" queries/javascript/highlights.scm; \
	chmod +w queries/css/highlights.scm queries/javascript/highlights.scm; \
	echo "synced queries from:"; echo "  $$css"; echo "  $$js"
