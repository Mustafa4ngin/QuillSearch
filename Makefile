.PHONY: build test bench clean lint run

build:
	go build -o quillsearch ./cmd/quillsearch/

test:
	go test ./... -count=1 -timeout 120s

test-verbose:
	go test ./... -count=1 -v -timeout 120s

bench:
	go test ./tests/... -bench=. -benchmem -count=1

clean:
	rm -f quillsearch
	go clean ./...

run: build
	./quillsearch

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

loc:
	@find . -name "*.go" -not -path "./.git/*" | xargs wc -l | tail -1
	@echo "Files:" && find . -name "*.go" -not -path "./.git/*" | wc -l

fmt:
	gofmt -w .

vet:
	go vet ./...