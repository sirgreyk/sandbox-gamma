.PHONY: all test test-rust test-go fmt clean

all: test

test: test-rust test-go

test-rust:
	cd matrix && cargo test

test-go:
	cd todo && go test ./...

fmt:
	cd matrix && cargo fmt
	cd todo && gofmt -w .

clean:
	rm -rf matrix/target todo/todo.json
