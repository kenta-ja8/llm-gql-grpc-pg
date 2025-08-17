package grpcclient

import (
	"context"
	"log"
	"time"

	chat "github.com/kenta/llm-gql-grpc/backend/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ChatClient struct {
	conn   *grpc.ClientConn
	client chat.ChatServiceClient
}

func NewChatClient(serverAddr string) (*ChatClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, serverAddr, 
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, err
	}

	client := chat.NewChatServiceClient(conn)

	return &ChatClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *ChatClient) SendMessage(ctx context.Context, userID, message string) (*chat.MessageResponse, error) {
	req := &chat.MessageRequest{
		UserId:  userID,
		Message: message,
	}

	resp, err := c.client.SendMessage(ctx, req)
	if err != nil {
		log.Printf("Error sending message via gRPC: %v", err)
		return nil, err
	}

	return resp, nil
}

func (c *ChatClient) Close() error {
	return c.conn.Close()
}