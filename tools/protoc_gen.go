package main

import (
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
	protoPath := filepath.Join(rootDir, "proto", "chat.proto")
	outputDir := filepath.Join(rootDir, "backend", "proto")
	
	// Create output directory
	os.MkdirAll(outputDir, 0755)

	// Run protoc with go run for the plugins
	cmd := exec.Command("protoc",
		"--plugin=protoc-gen-go="+filepath.Join(rootDir, "tools", "run-protoc-gen-go.sh"),
		"--plugin=protoc-gen-go-grpc="+filepath.Join(rootDir, "tools", "run-protoc-gen-go-grpc.sh"),
		"--go_out="+outputDir,
		"--go_opt=paths=source_relative",
		"--go-grpc_out="+outputDir,
		"--go-grpc_opt=paths=source_relative",
		"-I", filepath.Join(rootDir, "proto"),
		"chat.proto",
	)
	
	cmd.Dir = rootDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to run protoc: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Generated protobuf files successfully\n")
}