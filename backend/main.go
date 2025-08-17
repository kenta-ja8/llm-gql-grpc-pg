package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strings"
	"time"

	chat "github.com/kenta/llm-gql-grpc/backend/proto"
	"google.golang.org/grpc"
)

type chatServer struct {
	chat.UnimplementedChatServiceServer
}

func (s *chatServer) SendMessage(ctx context.Context, req *chat.MessageRequest) (*chat.MessageResponse, error) {
	log.Printf("Received message from user %s: %s", req.UserId, req.Message)

	aiResponse, err := callGemini(req.Message)
	if err != nil {
		log.Printf("Error calling gemini: %v", err)
		return nil, fmt.Errorf("failed to get AI response: %w", err)
	}

	response := &chat.MessageResponse{
		Id:         generateID(),
		UserId:     req.UserId,
		Message:    req.Message,
		AiResponse: aiResponse,
		Timestamp:  time.Now().Unix(),
	}

	return response, nil
}

func main() {
	// Create a listener on TCP port 8080
	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a gRPC server object
	s := grpc.NewServer()

	// Attach the ChatService to the server
	chatSrv := &chatServer{}
	chat.RegisterChatServiceServer(s, chatSrv)

	log.Println("gRPC server listening on :8080")

	// Start the server
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func callGemini(message string) (string, error) {
	log.Printf("Calling gemini with message: %s", message)
	
	// Execute gemini command
	cmd := exec.Command("gemini", "-p", fmt.Sprintf("質問: %s", message))
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Error executing gemini command: %v", err)
		// Fallback to mock response if gemini command fails
		return fmt.Sprintf("申し訳ありませんが、現在AIサービスが利用できません。入力されたメッセージ「%s」を受け取りました。", message), nil
	}

	response := strings.TrimSpace(string(output))
	if response == "" {
		return "申し訳ありませんが、応答を生成できませんでした。", nil
	}

	log.Printf("Gemini response: %s", response)
	return response, nil
}

func generateID() string {
	return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}