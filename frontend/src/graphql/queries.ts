import { gql } from '@apollo/client';

export const SEND_MESSAGE = gql`
  mutation SendMessage($userId: String!, $message: String!) {
    sendMessage(userId: $userId, message: $message) {
      id
      userId
      message
      aiResponse
      timestamp
    }
  }
`;

export const MESSAGE_SUBSCRIPTION = gql`
  subscription MessageAdded {
    messageAdded {
      id
      userId
      message
      aiResponse
      timestamp
    }
  }
`;

export const MESSAGE_STREAMING_SUBSCRIPTION = gql`
  subscription MessageStreaming {
    messageStreaming {
      id
      userId
      message
      aiResponseChunk
      isComplete
      timestamp
    }
  }
`;

export const HELLO_QUERY = gql`
  query Hello {
    hello
  }
`;