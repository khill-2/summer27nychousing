.PHONY: run test lint
run:
	go run ./cmd/tracker
test:
	go test ./...
lint:
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@v0.6.1 ./...

.PHONY: demo
demo:
	go run ./cmd/tracker -demo
