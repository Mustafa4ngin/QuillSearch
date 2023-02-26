FROM golang:1.22.4-bookworm

ENTRYPOINT []

WORKDIR /testbed/QuillSearch

COPY . .

RUN go build ./cmd/quillsearch/

RUN go test ./... -count=1 -timeout 120s