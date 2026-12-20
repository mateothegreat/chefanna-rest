.PHONY: dist

dist:
	@if ! command -v tygo &> /dev/null; then go install github.com/gzuidhof/tygo@latest; fi
	tygo generate
