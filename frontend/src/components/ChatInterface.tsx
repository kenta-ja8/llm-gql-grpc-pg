import React, { useState, useEffect, useRef } from 'react';
import { useMutation, useSubscription } from '@apollo/client';
import { SEND_MESSAGE, MESSAGE_SUBSCRIPTION, MESSAGE_STREAMING_SUBSCRIPTION } from '../graphql/queries';

interface Message {
  id: string;
  userId: string;
  message: string;
  aiResponse: string;
  timestamp: number;
}

interface ChatMessage {
  id: string;
  text: string;
  isUser: boolean;
  timestamp: number;
  isOptimistic?: boolean;
  isStreaming?: boolean; // ストリーミング中かどうか
}

interface ChatInterfaceProps {
  userId: string;
}

export const ChatInterface: React.FC<ChatInterfaceProps> = ({ userId }) => {
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([]);
  const [inputMessage, setInputMessage] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [streamingMessages, setStreamingMessages] = useState<{[key: string]: string}>({}); // メッセージIDをキーとしたストリーミングテキスト
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const [sendMessage] = useMutation(SEND_MESSAGE);

  const { data: subscriptionData } = useSubscription(MESSAGE_SUBSCRIPTION);
  const { data: streamingData } = useSubscription(MESSAGE_STREAMING_SUBSCRIPTION);

  // Auto-scroll to bottom when new messages arrive
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [chatMessages]);

  // Handle subscription data - fallback for non-streaming messages
  useEffect(() => {
    if (subscriptionData?.messageAdded) {
      const newMessage = subscriptionData.messageAdded;
      
      setChatMessages(prev => {
        // ストリーミングメッセージが既に存在する場合は、従来のサブスクリプションを無視
        const existingAiMsg = prev.find(msg => msg.id === newMessage.id && !msg.isUser);
        if (existingAiMsg) {
          console.log('🔄 ストリーミング中のため従来のサブスクリプションをスキップ:', newMessage.id);
          return prev; // ストリーミング中なので何もしない
        }
        
        // Remove any optimistic user message for this response
        const withoutOptimistic = prev.filter(msg => 
          !(msg.isOptimistic && msg.text === newMessage.message)
        );
        
        // Add user message only if it doesn't exist
        const userMsgExists = prev.some(msg => msg.id === `user_${newMessage.id}`);
        const userMsg: ChatMessage | null = !userMsgExists ? {
          id: `user_${newMessage.id}`,
          text: newMessage.message,
          isUser: true,
          timestamp: newMessage.timestamp,
        } : null;
        
        // Add AI message only if no streaming version exists
        const aiMsg: ChatMessage = {
          id: newMessage.id,
          text: newMessage.aiResponse,
          isUser: false,
          timestamp: newMessage.timestamp,
          isStreaming: false,
        };
        
        const newMessages = userMsg ? [userMsg, aiMsg] : [aiMsg];
        return [...withoutOptimistic, ...newMessages];
      });
      setIsLoading(false);
    }
  }, [subscriptionData]);

  // Handle streaming data
  useEffect(() => {
    if (streamingData?.messageStreaming) {
      const chunk = streamingData.messageStreaming;
      
      // ストリーミングメッセージの状態を更新し、同時にチャットメッセージも更新
      setStreamingMessages(prev => {
        const currentText = prev[chunk.id] || '';
        const newText = currentText + chunk.aiResponseChunk;
        
        // 同時にチャットメッセージも更新
        setChatMessages(chatPrev => {
          const existingIndex = chatPrev.findIndex(msg => msg.id === chunk.id && !msg.isUser);
          
          if (existingIndex >= 0) {
            // 既存のAIメッセージを更新
            const updated = [...chatPrev];
            updated[existingIndex] = {
              ...updated[existingIndex],
              text: newText, // 累積されたテキストを使用
              isStreaming: !chunk.isComplete,
            };
            return updated;
          } else {
            // 新しいストリーミングメッセージの場合、ユーザーメッセージと一緒に追加
            const userMsgExists = chatPrev.some(msg => msg.id === `user_${chunk.id}`);
            
            // optimisticメッセージを削除
            const withoutOptimistic = chatPrev.filter(msg => 
              !(msg.isOptimistic && msg.isUser)
            );
            
            const messages = [...withoutOptimistic];
            
            // ユーザーメッセージがない場合は追加
            if (!userMsgExists) {
              const userMsg: ChatMessage = {
                id: `user_${chunk.id}`,
                text: chunk.message,
                isUser: true,
                timestamp: chunk.timestamp,
              };
              messages.push(userMsg);
            }
            
            // AIメッセージを追加
            const aiMsg: ChatMessage = {
              id: chunk.id,
              text: newText, // 累積されたテキストを使用
              isUser: false,
              timestamp: chunk.timestamp,
              isStreaming: !chunk.isComplete,
            };
            messages.push(aiMsg);
            
            return messages;
          }
          
          return chatPrev;
        });
        
        return { ...prev, [chunk.id]: newText };
      });

      // ストリーミング完了時にストリーミング状態をクリアし、ローディングを終了
      if (chunk.isComplete) {
        setStreamingMessages(prev => {
          const { [chunk.id]: _, ...rest } = prev;
          return rest;
        });
        setIsLoading(false);
      }
    }
  }, [streamingData]); // streamingMessagesを依存配列から削除

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inputMessage.trim()) return;

    const messageToSend = inputMessage;
    setInputMessage('');
    setIsLoading(true);

    // Optimistic update - immediately show user message
    const optimisticMessage: ChatMessage = {
      id: `optimistic_${Date.now()}`,
      text: messageToSend,
      isUser: true,
      timestamp: Math.floor(Date.now() / 1000),
      isOptimistic: true,
    };
    
    setChatMessages(prev => [...prev, optimisticMessage]);

    try {
      await sendMessage({
        variables: {
          userId,
          message: messageToSend,
        },
      });
    } catch (error) {
      console.error('Error sending message:', error);
      setIsLoading(false);
      // Remove optimistic message on error and restore input
      setChatMessages(prev => prev.filter(msg => msg.id !== optimisticMessage.id));
      setInputMessage(messageToSend);
    }
  };

  const formatTimestamp = (timestamp: number) => {
    return new Date(timestamp * 1000).toLocaleTimeString();
  };

  return (
    <div className="flex flex-col h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 px-6 py-4 shadow-sm">
        <div className="max-w-4xl mx-auto flex items-center justify-between">
          <h1 className="text-xl font-semibold text-gray-900 flex items-center space-x-2">
            <span className="text-2xl">🤖</span>
            <span>ChatGPT</span>
          </h1>
          <div className="text-sm text-gray-500">
            {userId ? `ユーザー: ${userId}` : ''}
          </div>
        </div>
      </div>

      {/* Messages Area */}
      <div className="flex-1 overflow-y-auto">
        {chatMessages.length === 0 && (
          <div className="flex items-center justify-center h-full">
            <div className="text-center text-gray-500">
              <div className="text-4xl mb-4">💬</div>
              <p className="text-xl font-medium mb-2">チャットを開始しましょう</p>
              <p className="text-sm text-gray-400">何でもお聞きください</p>
            </div>
          </div>
        )}
        
        {chatMessages.map((msg) => (
          <div key={msg.id} className={`py-6 px-4 ${!msg.isUser ? 'bg-gray-50' : 'bg-white'}`}>
            <div className="max-w-4xl mx-auto">
              {msg.isUser ? (
                /* User Message - Right aligned */
                <div className="flex justify-end mb-4">
                  <div className="flex items-start space-x-3 max-w-2xl">
                    <div className="flex-1">
                      <div className="bg-blue-600 text-white rounded-2xl px-6 py-3">
                        <div className={`whitespace-pre-wrap ${msg.isOptimistic ? 'opacity-70' : ''}`}>
                          {msg.text}
                        </div>
                      </div>
                      <div className="text-xs text-gray-400 mt-1 text-right">
                        {msg.isOptimistic ? '送信中...' : formatTimestamp(msg.timestamp)}
                      </div>
                    </div>
                    <div className="w-8 h-8 rounded-full bg-blue-600 flex items-center justify-center text-white text-sm font-semibold flex-shrink-0">
                      あ
                    </div>
                  </div>
                </div>
              ) : (
                /* AI Message - Left aligned */
                <div className="flex items-start space-x-4">
                  <div className="w-8 h-8 rounded-full bg-green-600 flex items-center justify-center text-white text-sm font-semibold flex-shrink-0">
                    🤖
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="text-sm font-medium text-gray-900 mb-2">
                      ChatGPT
                    </div>
                    <div className="text-gray-800 whitespace-pre-wrap leading-relaxed">
                      {msg.text}
                      {msg.isStreaming && (
                        <span className="inline-block w-2 h-4 bg-gray-600 ml-1 animate-pulse"></span>
                      )}
                    </div>
                    <div className="text-xs text-gray-400 mt-2">
                      {formatTimestamp(msg.timestamp)}
                    </div>
                  </div>
                </div>
              )}
            </div>
          </div>
        ))}
        
        {/* Loading indicator */}
        {isLoading && (
          <div className="py-6 px-4 bg-gray-50">
            <div className="max-w-4xl mx-auto">
              <div className="flex items-start space-x-4">
                <div className="w-8 h-8 rounded-full bg-green-600 flex items-center justify-center text-white text-sm font-semibold flex-shrink-0">
                  🤖
                </div>
                <div className="flex-1 min-w-0">
                  <div className="text-sm font-medium text-gray-900 mb-2">
                    ChatGPT
                  </div>
                  <div className="flex items-center space-x-2 text-gray-600">
                    <div className="flex space-x-1">
                      <div className="w-2 h-2 bg-gray-500 rounded-full animate-bounce" style={{animationDelay: '0ms'}}></div>
                      <div className="w-2 h-2 bg-gray-500 rounded-full animate-bounce" style={{animationDelay: '150ms'}}></div>
                      <div className="w-2 h-2 bg-gray-500 rounded-full animate-bounce" style={{animationDelay: '300ms'}}></div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}
        
        <div ref={messagesEndRef} />
      </div>

      {/* Input Form */}
      <div className="bg-white border-t border-gray-200 p-4 shadow-lg">
        <div className="max-w-4xl mx-auto">
          <form onSubmit={handleSendMessage} className="relative flex items-end space-x-4">
            <div className="flex-1 relative">
              <textarea
                value={inputMessage}
                onChange={(e) => setInputMessage(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && !e.shiftKey) {
                    e.preventDefault();
                    handleSendMessage(e);
                  }
                }}
                placeholder="メッセージを送信する..."
                className="w-full border border-gray-300 rounded-2xl px-4 py-3 pr-12 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500 resize-none max-h-32 min-h-[48px]"
                disabled={isLoading}
                rows={1}
                style={{
                  height: 'auto',
                  minHeight: '48px',
                }}
                onInput={(e) => {
                  const target = e.target as HTMLTextAreaElement;
                  target.style.height = 'auto';
                  target.style.height = Math.min(target.scrollHeight, 128) + 'px';
                }}
              />
              <button
                type="submit"
                disabled={isLoading || !inputMessage.trim()}
                className={`absolute right-2 top-1/2 transform -translate-y-1/2 rounded-full p-2 transition-all duration-200 ${
                  inputMessage.trim() && !isLoading 
                    ? 'bg-blue-600 hover:bg-blue-700 text-white shadow-md' 
                    : 'bg-gray-100 text-gray-400 cursor-not-allowed'
                }`}
              >
                {isLoading ? (
                  <div className="w-4 h-4 border-2 border-gray-300 border-t-blue-600 rounded-full animate-spin"></div>
                ) : (
                  <svg 
                    className="w-4 h-4" 
                    fill="none" 
                    stroke="currentColor" 
                    viewBox="0 0 24 24"
                  >
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
                  </svg>
                )}
              </button>
            </div>
          </form>
          <div className="text-xs text-gray-500 mt-2 text-center">
            Enterで送信、Shift+Enterで改行
          </div>
        </div>
      </div>
    </div>
  );
};