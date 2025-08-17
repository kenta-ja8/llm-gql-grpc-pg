package grpcclient

import (
	"context"
	"io"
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

func (c *ChatClient) SendMessageStream(ctx context.Context, userID, message string, onChunk func(*chat.MessageChunk) error) error {
	log.Printf("Starting gRPC stream for user: %s, message: %s", userID, message)
	
	req := &chat.MessageRequest{
		UserId:  userID,
		Message: message,
	}

	log.Printf("Creating gRPC stream...")
	stream, err := c.client.SendMessageStream(ctx, req)
	if err != nil {
		log.Printf("Error creating stream via gRPC: %v", err)
		return err
	}

	log.Printf("gRPC stream created successfully, starting to receive chunks...")
	chunkCount := 0
	
	for {
		chunk, err := stream.Recv()
		if err == io.EOF {
			log.Printf("gRPC stream ended (EOF), total chunks received: %d", chunkCount)
			break
		}
		if err != nil {
			log.Printf("Error receiving chunk via gRPC: %v", err)
			return err
		}

		chunkCount++
		log.Printf("Received gRPC chunk %d: '%s' (complete: %v)", chunkCount, chunk.AiResponseChunk, chunk.IsComplete)

		// 受信したチャンクを処理
		if err := onChunk(chunk); err != nil {
			log.Printf("Error processing chunk %d: %v", chunkCount, err)
			return err
		}

		// 完了チャンクの場合は終了
		if chunk.IsComplete {
			log.Printf("Received completion chunk, ending stream")
			break
		}
	}

	log.Printf("gRPC streaming completed successfully, total chunks: %d", chunkCount)
	return nil
}

func (c *ChatClient) Close() error {
	return c.conn.Close()
}