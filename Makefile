.PHONY: proto
proto:
	cd backend && go run google.golang.org/protobuf/cmd/protoc-gen-go@latest --version
	cd backend && go run google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest --version
	protoc --proto_path=. \
		--go_out=backend --go_opt=paths=source_relative \
		--go-grpc_out=backend --go-grpc_opt=paths=source_relative \
		--plugin=protoc-gen-go=$$(cd backend && go list -f '{{.Dir}}' -m google.golang.org/protobuf)/cmd/protoc-gen-go \
		--plugin=protoc-gen-go-grpc=$$(cd backend && go list -f '{{.Dir}}' -m google.golang.org/grpc)/cmd/protoc-gen-go-grpc \
		proto/chat.proto