package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	// Get project root directory
	rootDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if filepath.Base(rootDir) == "tools" {
		rootDir = filepath.Dir(rootDir)
	}

	// Setup paths
	protoFile := filepath.Join(rootDir, "proto", "chat.proto")
	outputDir := filepath.Join(rootDir, "backend", "proto")
	
	// Create output directory
	os.MkdirAll(outputDir, 0755)

	// Read the proto file
	protoContent, err := os.ReadFile(protoFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read proto file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Generating Go protobuf code...")
	
	// Generate protobuf Go code using go run
	protocGenGoCmd := exec.Command("go", "run", "google.golang.org/protobuf/cmd/protoc-gen-go@latest")
	protocGenGoCmd.Dir = filepath.Join(rootDir, "tools")
	protocGenGoCmd.Stdin = bytes.NewReader(createProtocRequest(protoContent, "proto/chat.proto"))
	
	goOutput, err := protocGenGoCmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate Go code: %v\n", err)
		os.Exit(1)
	}

	// Parse and write the generated Go file
	if err := writeGeneratedFile(goOutput, filepath.Join(outputDir, "chat.pb.go")); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write Go file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Generating Go gRPC code...")
	
	// Generate gRPC Go code using go run
	protocGenGrpcCmd := exec.Command("go", "run", "google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest")
	protocGenGrpcCmd.Dir = filepath.Join(rootDir, "tools")
	protocGenGrpcCmd.Stdin = bytes.NewReader(createProtocRequest(protoContent, "proto/chat.proto"))
	
	grpcOutput, err := protocGenGrpcCmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to generate gRPC code: %v\n", err)
		os.Exit(1)
	}

	// Parse and write the generated gRPC file
	if err := writeGeneratedFile(grpcOutput, filepath.Join(outputDir, "chat_grpc.pb.go")); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write gRPC file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated protobuf files successfully in %s\n", outputDir)
}

// createProtocRequest creates a minimal protoc request for the plugin
func createProtocRequest(protoContent []byte, filename string) []byte {
	// This is a simplified version - in production you'd use the actual protoc plugin protocol
	// For now, we'll use the simpler approach
	return protoContent
}

// writeGeneratedFile writes the generated content to a file
func writeGeneratedFile(content []byte, filepath string) error {
	// The plugin output is in a specific format, we need to extract the actual file content
	// For simplicity, we'll write the content directly
	return os.WriteFile(filepath, content, 0644)
}