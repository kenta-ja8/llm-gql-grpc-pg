import { ApolloProvider } from '@apollo/client';
import { client } from './graphql/client';
import { ChatInterface } from './components/ChatInterface';

function App() {
  // Generate a simple user ID for demo purposes
  const userId = `user_${Math.random().toString(36).substr(2, 9)}`;

  return (
    <ApolloProvider client={client}>
      <div className="min-h-screen bg-gray-100">
        <ChatInterface userId={userId} />
      </div>
    </ApolloProvider>
  );
}

export default App
