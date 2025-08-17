#!/bin/bash
set -e

# Go to project root
cd "$(dirname "$0")/.."

echo "Building protoc plugins locally..."

# Build plugins to tools/bin
mkdir -p tools/bin
cd tools
go build -o bin/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go@latest
go build -o bin/protoc-gen-go-grpc google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
cd ..

echo "Running protoc..."
PATH="tools/bin:$PATH" protoc \
  --go_out=backend/proto \
  --go_opt=paths=source_relative \
  --go-grpc_out=backend/proto \
  --go-grpc_opt=paths=source_relative \
  -I proto \
  proto/chat.proto

echo "Generated protobuf files successfully"

# Clean up
rm -rf tools/bin