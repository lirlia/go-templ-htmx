.PHONY: tools gen templ run fmt

tools:
	go get -tool github.com/ogen-go/ogen/cmd/ogen@latest
	go get -tool github.com/a-h/templ/cmd/templ@latest

gen: api/openapi.yaml
	go tool github.com/ogen-go/ogen/cmd/ogen --target internal/api/gen --clean api/openapi.yaml

templ:
	go tool github.com/a-h/templ/cmd/templ generate ./...

run:
	go run ./cmd/server

fmt:
	gofmt -w .

