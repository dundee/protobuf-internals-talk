all: repeated.pb.go
	go run .

%.pb.go: %.proto
	protoc --go_out=paths=source_relative:.  $<

install-dev-deps:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest