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

func (s *chatServer) SendMessageStream(req *chat.MessageRequest, stream chat.ChatService_SendMessageStreamServer) error {
	log.Printf("Received streaming message from user %s: %s", req.UserId, req.Message)

	messageID := generateID()
	timestamp := time.Now().Unix()

	// Geminiをストリーミングモードで呼び出し
	err := callGeminiStream(req.Message, func(chunk string, isComplete bool) error {
		messageChunk := &chat.MessageChunk{
			Id:               messageID,
			UserId:           req.UserId,
			Message:          req.Message,
			AiResponseChunk:  chunk,
			IsComplete:       isComplete,
			Timestamp:        timestamp,
		}

		if err := stream.Send(messageChunk); err != nil {
			log.Printf("Error sending chunk: %v", err)
			return err
		}

		return nil
	})

	if err != nil {
		log.Printf("Error in streaming call to gemini: %v", err)
		return fmt.Errorf("failed to get streaming AI response: %w", err)
	}

	return nil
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

func callGeminiStream(message string, onChunk func(chunk string, isComplete bool) error) error {
	log.Printf("Calling gemini stream with message: %s", message)
	
	// 環境にGeminiコマンドが存在するかチェック
	_, err := exec.LookPath("gemini")
	if err != nil {
		log.Printf("Gemini command not found in PATH: %v", err)
		log.Printf("Using mock streaming response instead")
		return mockStreamingResponse(message, onChunk)
	}
	
	// Geminiコマンドをストリーミングモードで実行
	cmd := exec.Command("gemini", "-p", fmt.Sprintf("質問: %s", message))
	
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Printf("Error creating stdout pipe: %v", err)
		// フォールバックとして模擬ストリーミングを実行
		return mockStreamingResponse(message, onChunk)
	}
	
	log.Printf("Starting gemini command...")
	if err := cmd.Start(); err != nil {
		log.Printf("Error starting gemini command: %v", err)
		log.Printf("Falling back to mock streaming response")
		return mockStreamingResponse(message, onChunk)
	}
	
	log.Printf("Starting to read gemini output with UTF-8 rune processing...")
	
	// UTF-8対応のrune（文字）単位でストリーミング処理
	var currentChunk strings.Builder
	
	// より大きなバッファで読み取り、UTF-8文字を正しく処理
	buffer := make([]byte, 4096)
	var accumulated strings.Builder
	runeCount := 0
	
	for {
		n, err := stdout.Read(buffer)
		if n > 0 {
			// 読み取ったバイトを文字列に変換
			text := string(buffer[:n])
			accumulated.WriteString(text)
			
			// 蓄積された文字列をrune単位で処理
			accumulatedText := accumulated.String()
			runes := []rune(accumulatedText)
			
			processedRunes := 0
			for i, r := range runes {
				runeCount++
				char := string(r)
				currentChunk.WriteString(char)
				
				// 日本語対応の単語境界（スペース、改行、句読点、助詞境界）で区切る
				if char == " " || char == "\n" || char == "。" || char == "、" || char == "！" || char == "？" || 
				   char == "」" || char == "』" || char == ")" || char == "）" || char == ":" || char == "：" ||
				   char == "(" || char == "（" || char == "「" || char == "『" || char == "." || char == "," {
					chunkText := currentChunk.String()
					if len(strings.TrimSpace(chunkText)) > 0 {
						log.Printf("Sending chunk %d (runes: %d): '%s'", runeCount, len([]rune(chunkText)), chunkText)
						if err := onChunk(chunkText, false); err != nil {
							log.Printf("Error in onChunk for chunk %d: %v", runeCount, err)
							cmd.Process.Kill()
							return err
						}
					}
					currentChunk.Reset()
				}
				processedRunes = i + 1
			}
			
			// 処理済みの部分を蓄積バッファから削除
			if processedRunes < len(runes) {
				accumulated.Reset()
				accumulated.WriteString(string(runes[processedRunes:]))
			} else {
				accumulated.Reset()
			}
		}
		
		if err != nil {
			if err.Error() == "EOF" {
				log.Printf("Reached EOF, total runes processed: %d", runeCount)
				break
			}
			log.Printf("Error reading gemini output: %v", err)
			break
		}
	}
	
	// 残りのバッファがあれば送信
	if currentChunk.Len() > 0 {
		finalChunk := currentChunk.String()
		log.Printf("Sending final chunk: '%s'", finalChunk)
		if err := onChunk(finalChunk, false); err != nil {
			log.Printf("Error sending final chunk: %v", err)
			return err
		}
	}
	
	// 最後のチャンクを送信（完了フラグ付き）
	log.Printf("Sending completion chunk...")
	if err := onChunk("", true); err != nil {
		log.Printf("Error sending completion chunk: %v", err)
		return err
	}
	
	log.Printf("Waiting for gemini command to finish...")
	if err := cmd.Wait(); err != nil {
		log.Printf("Gemini command finished with error: %v", err)
	} else {
		log.Printf("Gemini command finished successfully")
	}
	
	log.Printf("callGeminiStream completed successfully")
	return nil
}

func mockStreamingResponse(message string, onChunk func(chunk string, isComplete bool) error) error {
	log.Printf("Using mock streaming response for message: %s", message)
	
	// フォールバック用の模擬応答
	response := fmt.Sprintf("こんにちは！AIアシスタントです。「%s」についてお答えします。現在、システムの接続に問題がありますが、モックレスポンスでストリーミング動作をデモンストレーションしています。", message)
	
	log.Printf("Mock streaming will send response of %d characters", len(response))
	
	var currentChunk strings.Builder
	runes := []rune(response)
	
	for i, r := range runes {
		char := string(r)
		currentChunk.WriteString(char)
		
		// 日本語対応の単語境界で区切る
		if char == " " || char == "。" || char == "、" || char == "！" || char == "？" || 
		   char == "」" || char == "』" || char == ")" || char == "）" || char == ":" || char == "：" ||
		   char == "(" || char == "（" || char == "「" || char == "『" || char == "." || char == "," ||
		   i == len(runes)-1 {
			chunkText := currentChunk.String()
			isComplete := i == len(runes)-1
			
			if len(strings.TrimSpace(chunkText)) > 0 {
				log.Printf("Sending mock chunk %d/%d: '%s' (complete: %v)", i+1, len(runes), chunkText, isComplete)
				
				if err := onChunk(chunkText, isComplete); err != nil {
					log.Printf("Error in mock onChunk: %v", err)
					return err
				}
			}
			
			currentChunk.Reset()
			
			// より自然な遅延（50-150ms）
			time.Sleep(time.Duration(50+i%100) * time.Millisecond)
		}
	}
	
	log.Printf("Mock streaming completed for message: %s", message)
	return nil
}

func generateID() string {
	return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}