.PHONY: tools templ run fmt

tools:
	go get -tool github.com/a-h/templ/cmd/templ@latest

templ:
	go tool github.com/a-h/templ/cmd/templ generate ./...

run:
	go run ./cmd/server

fmt:
	gofmt -w .

