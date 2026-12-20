.PHONY: run start test cli install-cli keys swagger

run:
	go run .

start:
	find . -name "*.go" | entr -r ./start.sh

test:
	go test ./...

cli:
	go build -o bin/chefanna ./cmd

install-cli:
	go install ./cmd/...

keys:
	go run ./cmd/keygen

swagger:
	swag init --generalInfo main.go --output ./docs --parseDependency --parseInternal
