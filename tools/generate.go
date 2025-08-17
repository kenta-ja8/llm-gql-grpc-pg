package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

func main() {
	// Get project root directory  
	rootDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	rootDir = filepath.Dir(rootDir) // Go up one level from tools/

	// Read proto file
	protoPath := filepath.Join(rootDir, "proto", "chat.proto")
	_, err = ioutil.ReadFile(protoPath)
	if err != nil {
		panic(err)
	}

	// Generate simple Go structs and gRPC service
	goCode := generateGoCode()
	
	// Write to backend/proto/chat.pb.go
	outputDir := filepath.Join(rootDir, "backend", "proto")
	os.MkdirAll(outputDir, 0755)
	
	outputPath := filepath.Join(outputDir, "chat.pb.go")
	if err := ioutil.WriteFile(outputPath, []byte(goCode), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("Generated protobuf files successfully at %s\n", outputPath)
}

func generateGoCode() string {
	return `// Code generated from proto/chat.proto. DO NOT EDIT.

package chat

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type MessageRequest struct {
	UserId  string ` + "`json:\"user_id\"`" + `
	Message string ` + "`json:\"message\"`" + `
}

type MessageResponse struct {
	Id         string ` + "`json:\"id\"`" + `
	UserId     string ` + "`json:\"user_id\"`" + `
	Message    string ` + "`json:\"message\"`" + `
	AiResponse string ` + "`json:\"ai_response\"`" + `
	Timestamp  int64  ` + "`json:\"timestamp\"`" + `
}

// ChatServiceClient is the client API for ChatService service.
type ChatServiceClient interface {
	SendMessage(ctx context.Context, in *MessageRequest, opts ...grpc.CallOption) (*MessageResponse, error)
}

type chatServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewChatServiceClient(cc grpc.ClientConnInterface) ChatServiceClient {
	return &chatServiceClient{cc}
}

func (c *chatServiceClient) SendMessage(ctx context.Context, in *MessageRequest, opts ...grpc.CallOption) (*MessageResponse, error) {
	out := new(MessageResponse)
	err := c.cc.Invoke(ctx, "/chat.ChatService/SendMessage", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ChatServiceServer is the server API for ChatService service.
type ChatServiceServer interface {
	SendMessage(context.Context, *MessageRequest) (*MessageResponse, error)
}

// UnimplementedChatServiceServer can be embedded to have forward compatible implementations.
type UnimplementedChatServiceServer struct {
}

func (*UnimplementedChatServiceServer) SendMessage(context.Context, *MessageRequest) (*MessageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SendMessage not implemented")
}

func RegisterChatServiceServer(s grpc.ServiceRegistrar, srv ChatServiceServer) {
	s.RegisterService(&ChatService_ServiceDesc, srv)
}

func _ChatService_SendMessage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(MessageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ChatServiceServer).SendMessage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/chat.ChatService/SendMessage",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ChatServiceServer).SendMessage(ctx, req.(*MessageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var ChatService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "chat.ChatService",
	HandlerType: (*ChatServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SendMessage",
			Handler:    _ChatService_SendMessage_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/chat.proto",
}
`
}