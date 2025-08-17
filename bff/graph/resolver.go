package graph

import (
	"github.com/kenta/llm-gql-grpc/bff/internal/broker"
	"github.com/kenta/llm-gql-grpc/bff/internal/grpcclient"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct{
	ChatClient *grpcclient.ChatClient
	MessageBroker *broker.MessageBroker
}
