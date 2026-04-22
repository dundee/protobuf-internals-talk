all: test.pb.go
	go run .

%.pb.go: %.proto
	protoc --go_out=paths=source_relative:.  $<

install-dev-deps:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

protoscope:
	printf '\x08\x05\x12\x03\x47\x6f\x21\x1a\x03\x01\x02\x03' | protoscope

test:
	go test -v .

bench:
	go test -benchmem -bench .
