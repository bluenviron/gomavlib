test-cmd:
	go build -o /dev/null ./cmd/...
	go test -v -race -coverprofile=coverage-cmd.txt ./cmd/...

test-examples:
	go build -o /dev/null ./examples/...

test-pkg:
	go test -v -race -coverprofile=coverage-pkg.txt ./pkg/...

test-root:
	go test -v -race -coverprofile=coverage-root.txt .

test: test-cmd test-examples test-pkg test-root
