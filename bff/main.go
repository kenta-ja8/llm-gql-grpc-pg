package main

import (
	"log"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/websocket"
	"github.com/kenta/llm-gql-grpc/bff/graph"
	"github.com/kenta/llm-gql-grpc/bff/graph/generated"
	"github.com/kenta/llm-gql-grpc/bff/internal/broker"
	"github.com/kenta/llm-gql-grpc/bff/internal/grpcclient"
)

const defaultPort = "8081"
const grpcServerAddr = "localhost:8080"

func main() {
	// Initialize gRPC client
	chatClient, err := grpcclient.NewChatClient(grpcServerAddr)
	if err != nil {
		log.Fatalf("Failed to connect to backend server: %v", err)
	}
	defer chatClient.Close()

	// Initialize message broker for subscriptions
	messageBroker := broker.NewMessageBroker()

	// Initialize resolver with dependencies
	resolver := &graph.Resolver{
		ChatClient:    chatClient,
		MessageBroker: messageBroker,
	}

	// Create GraphQL server
	srv := handler.New(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver,
	}))

	// Add transports (SSE must be first for subscriptions)
	srv.AddTransport(transport.SSE{
		KeepAlivePingInterval: 10 * time.Second,
	})
	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10,
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	})

	// Add extensions
	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	// Add CORS middleware
	http.HandleFunc("/query", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Cache-Control")

		if r.Method == "OPTIONS" {
			return
		}

		srv.ServeHTTP(w, r)
	})

	// Add playground
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))

	log.Printf("GraphQL BFF server running on http://localhost:%s/", defaultPort)
	log.Printf("GraphQL Playground available at http://localhost:%s/", defaultPort)
	log.Fatal(http.ListenAndServe(":"+defaultPort, nil))
}