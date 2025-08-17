import { ApolloClient, InMemoryCache, split, HttpLink, ApolloLink, Observable } from '@apollo/client';
import { getMainDefinition } from '@apollo/client/utilities';
import { print } from 'graphql';

const httpLink = new HttpLink({
  uri: 'http://localhost:8081/query',
});

// Custom SSE Link for GraphQL subscriptions
class SSELink extends ApolloLink {
  private uri: string;

  constructor(uri: string) {
    super();
    this.uri = uri;
  }

  request(operation: any, forward?: any): Observable<any> | null {
    return new Observable(observer => {
      const query = print(operation.query);
      const variables = operation.variables || {};
      
      // Create GraphQL request payload for gqlgen SSE
      const payload = {
        query: query,
        variables: variables
      };

      console.log('🔗 SSE Link: Opening SSE connection with payload:', payload);

      // gqlgen SSE requires POST with specific headers
      fetch(this.uri, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Accept': 'text/event-stream',
        },
        body: JSON.stringify(payload)
      }).then(response => {
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        console.log('✅ SSE Link: Connection established');
        
        const reader = response.body?.getReader();
        if (!reader) {
          throw new Error('Response body is not readable');
        }

        const decoder = new TextDecoder();
        let buffer = '';
        
        function readStream() {
          reader.read().then(({ done, value }) => {
            if (done) {
              console.log('🔌 SSE Link: Stream ended');
              observer.complete();
              return;
            }
            
            // Decode the chunk and add to buffer
            buffer += decoder.decode(value, { stream: true });
            
            // Process complete lines
            const lines = buffer.split('\n');
            buffer = lines.pop() || ''; // Keep incomplete line in buffer
            
            for (const line of lines) {
              if (line.startsWith('data: ')) {
                try {
                  const dataStr = line.slice(6).trim();
                  if (dataStr) {
                    const data = JSON.parse(dataStr);
                    console.log('📨 SSE Link: Received message:', data);
                    
                    // ストリーミングデータの詳細ログ
                    if (data.data?.messageStreaming) {
                      const chunk = data.data.messageStreaming;
                      console.log(`🔥 Chunk received: ID=${chunk.id}, chunk="${chunk.aiResponseChunk}", complete=${chunk.isComplete}`);
                    }
                    
                    if (data.errors) {
                      observer.error(new Error(data.errors[0].message));
                      return;
                    }
                    
                    if (data.data) {
                      observer.next(data);
                    }
                  }
                } catch (error) {
                  console.error('❌ SSE Link: Error parsing message:', error);
                }
              } else if (line.startsWith('event: ')) {
                console.log('📋 SSE Link: Event type:', line.slice(7));
              } else if (line.trim() === '') {
                // Empty line indicates end of event
              }
            }
            
            readStream();
          }).catch(error => {
            console.error('❌ SSE Link: Stream read error:', error);
            observer.error(error);
          });
        }
        
        readStream();
        
      }).catch(error => {
        console.error('❌ SSE Link: Fetch error:', error);
        observer.error(error);
      });

      // Return cleanup function
      return () => {
        console.log('🔌 SSE Link: Cleaning up connection');
      };
    });
  }
}

const sseLink = new SSELink('http://localhost:8081/query');

// The split function takes three parameters:
//
// * A function that's called for each operation to execute
// * The Link to use for an operation if the function returns a "truthy" value
// * The Link to use for an operation if the function returns a "falsy" value
const splitLink = split(
  ({ query }) => {
    const definition = getMainDefinition(query);
    return (
      definition.kind === 'OperationDefinition' &&
      definition.operation === 'subscription'
    );
  },
  sseLink,
  httpLink,
);

export const client = new ApolloClient({
  link: splitLink,
  cache: new InMemoryCache(),
});