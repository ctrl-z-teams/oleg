import { useState, useEffect } from 'react';
import './style.css';
import { ConnectToServer, Login, Register, Logout, GetCurrentUser, GetConversations, GetMessages, SendMessage, SearchUsers } from '../wailsjs/go/main/App';
import { models } from '../wailsjs/go/models';

type User = models.User;
type Conversation = models.Conversation;
type Message = models.Message;

function App() {
  const [currentUser, setCurrentUser] = useState<User | null>(null);
  const [isLogin, setIsLogin] = useState(true);
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [serverAddr, setServerAddr] = useState('');
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [selectedConv, setSelectedConv] = useState<Conversation | null>(null);
  const [selectedUser, setSelectedUser] = useState<User | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [messageText, setMessageText] = useState('');
  const [error, setError] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [searchResults, setSearchResults] = useState<User[]>([]);

  useEffect(() => {
    GetCurrentUser().then(user => {
      if (user && user.id) {
        setCurrentUser(user);
        loadConversations();
      }
    }).catch(() => {});
  }, []);

  const loadConversations = async () => {
    try {
      const convs = await GetConversations();
      setConversations(convs || []);
    } catch (err: any) {
      setError(err.message || 'Failed to load conversations');
    }
  };

  const loadMessages = async (convId: string) => {
    try {
      const msgs = await GetMessages(convId);
      setMessages(msgs || []);
    } catch (err: any) {
      setError(err.message || 'Failed to load messages');
    }
  };

  const handleAuth = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    
    // Если указан serverAddr, переподключаемся
    if (serverAddr.trim()) {
      try {
        const parts = serverAddr.split(',').map(s => s.trim());
        const backendAddr = parts[0] || '';
        const checkerAddr = parts[1] || '';
        await ConnectToServer(backendAddr, checkerAddr);
      } catch (err: any) {
        setError(err.message || 'Failed to connect to server');
        return;
      }
    }

    // Авторизуемся
    try {
      const resp = isLogin 
        ? await Login(username, password)
        : await Register(username, email, password);
      if (resp && resp.user) {
        setCurrentUser(resp.user);
        await loadConversations();
      }
    } catch (err: any) {
      setError(err.message || 'Authentication failed');
    }
  };

  const handleLogout = async () => {
    try {
      await Logout();
      setCurrentUser(null);
      setConversations([]);
      setSelectedConv(null);
      setSelectedUser(null);
      setMessages([]);
      setSearchResults([]);
    } catch (err: any) {
      setError(err.message || 'Logout failed');
    }
  };

  const handleSendMessage = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!messageText.trim()) return;

    let recipientId: string | undefined;
    
    if (selectedConv) {
      recipientId = selectedConv.participants.find(p => p.id !== currentUser?.id)?.id;
    } else if (selectedUser) {
      recipientId = selectedUser.id;
    }

    if (!recipientId) return;

    try {
      const msg = await SendMessage(recipientId, messageText);
      
      if (msg.validationError) {
        setError(`Validation Error: ${msg.checkerComment}`);
        setMessages([...messages, msg]);
      } else {
        setMessages([...messages, msg]);
        setMessageText('');
        setError('');
        // Reload conversations to update the list
        await loadConversations();
      }
    } catch (err: any) {
      setError(err.message || 'Failed to send message');
    }
  };

  const handleSearch = async () => {
    if (!searchQuery.trim()) return;
    try {
      const users = await SearchUsers(searchQuery);
      setSearchResults(users || []);
    } catch (err: any) {
      setError(err.message || 'Search failed');
    }
  };

  const selectConversation = (conv: Conversation) => {
    setSelectedConv(conv);
    setSelectedUser(null);
    setMessages([]);
    loadMessages(conv.id);
  };

  const selectUser = (user: User) => {
    // Check if conversation already exists
    const existingConv = conversations.find(conv => 
      conv.participants.some(p => p.id === user.id)
    );

    if (existingConv) {
      selectConversation(existingConv);
    } else {
      // Start new conversation
      setSelectedUser(user);
      setSelectedConv(null);
      setMessages([]);
    }
    setSearchResults([]);
    setSearchQuery('');
  };

  if (!currentUser) {
    return (
      <div className="min-h-screen bg-gradient-to-br from-blue-900 via-gray-900 to-purple-900 flex items-center justify-center p-4">
        <div className="bg-gray-800/90 backdrop-blur-sm p-8 rounded-2xl shadow-2xl w-full max-w-md border border-gray-700">
          <div className="text-center mb-8">
            <div className="w-20 h-20 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full mx-auto mb-4 flex items-center justify-center">
              <svg className="w-10 h-10 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
              </svg>
            </div>
            <h1 className="text-3xl font-bold text-white mb-2">Guardian Messenger</h1>
            <p className="text-gray-400 text-sm">Secure messaging platform</p>
          </div>
          
          <div className="flex mb-6 bg-gray-700/50 rounded-xl p-1">
            <button
              onClick={() => setIsLogin(true)}
              className={`flex-1 py-2.5 rounded-lg transition-all font-medium ${
                isLogin 
                  ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg' 
                  : 'text-gray-300 hover:text-white'
              }`}
            >
              Login
            </button>
            <button
              onClick={() => setIsLogin(false)}
              className={`flex-1 py-2.5 rounded-lg transition-all font-medium ${
                !isLogin 
                  ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg' 
                  : 'text-gray-300 hover:text-white'
              }`}
            >
              Register
            </button>
          </div>

          <form onSubmit={handleAuth} className="space-y-4">
            <input
              type="text"
              placeholder="Server address (optional, e.g., 192.168.1.100:50051, 192.168.1.100:50052)"
              value={serverAddr}
              onChange={(e) => setServerAddr(e.target.value)}
              className="w-full px-4 py-3 bg-gray-700/50 text-white rounded-xl focus:outline-none focus:ring-2 focus:ring-purple-500 border border-gray-600 transition text-sm"
            />
            <input
              type="text"
              placeholder="Username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="w-full px-4 py-3 bg-gray-700/50 text-white rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 border border-gray-600 transition"
              required
            />
            {!isLogin && (
              <input
                type="email"
                placeholder="Email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="w-full px-4 py-3 bg-gray-700/50 text-white rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 border border-gray-600 transition"
                required
              />
            )}
            <input
              type="password"
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-4 py-3 bg-gray-700/50 text-white rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 border border-gray-600 transition"
              required
            />
            <button
              type="submit"
              className="w-full bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 text-white py-3 rounded-xl transition font-medium shadow-lg"
            >
              {isLogin ? 'Login' : 'Register'}
            </button>
          </form>

          {error && (
            <div className="mt-4 p-3 bg-red-600/20 border border-red-500 text-red-200 rounded-xl text-sm">
              {error}
            </div>
          )}
        </div>
      </div>
    );
  }

  const chatPartner = selectedConv 
    ? selectedConv.participants.find(p => p.id !== currentUser.id)
    : selectedUser;

  return (
    <div className="h-screen bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900 flex">
      {/* Sidebar */}
      <div className="w-80 bg-gray-800/50 backdrop-blur-sm border-r border-gray-700/50 flex flex-col">
        <div className="p-4 border-b border-gray-700/50 bg-gray-800/80">
          <div className="flex items-center justify-between mb-3">
            <div>
              <h2 className="text-xl font-bold text-white">Chats</h2>
              <p className="text-sm text-gray-400">@{currentUser.username}</p>
            </div>
            <button
              onClick={handleLogout}
              className="p-2 hover:bg-gray-700 rounded-lg transition text-gray-400 hover:text-white"
              title="Logout"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
              </svg>
            </button>
          </div>
        </div>

        <div className="p-4 border-b border-gray-700/50">
          <div className="flex gap-2">
            <input
              type="text"
              placeholder="Search users..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleSearch()}
              className="flex-1 px-3 py-2 bg-gray-700/50 text-white rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 border border-gray-600"
            />
            <button
              onClick={handleSearch}
              className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm transition"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </button>
          </div>
          {searchResults.length > 0 && (
            <div className="mt-2 bg-gray-700/50 rounded-lg p-2 max-h-40 overflow-y-auto border border-gray-600">
              {searchResults.map(user => (
                <div 
                  key={user.id} 
                  onClick={() => selectUser(user)}
                  className="p-2 hover:bg-gray-600 rounded cursor-pointer text-white text-sm flex items-center gap-2"
                >
                  <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-xs font-bold">
                    {user.username[0].toUpperCase()}
                  </div>
                  <span>@{user.username}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="flex-1 overflow-y-auto">
          {conversations.map(conv => {
            const otherUser = conv.participants.find(p => p.id !== currentUser.id);
            return (
              <div
                key={conv.id}
                onClick={() => selectConversation(conv)}
                className={`p-4 border-b border-gray-700/50 cursor-pointer hover:bg-gray-700/30 transition ${
                  selectedConv?.id === conv.id ? 'bg-gray-700/50' : ''
                }`}
              >
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-sm font-bold text-white">
                    {otherUser?.username[0].toUpperCase()}
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="font-semibold text-white">@{otherUser?.username}</div>
                    {conv.lastMessage && (
                      <div className="text-sm text-gray-400 truncate">
                        {conv.lastMessage.textContent}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>

      {/* Chat Area */}
      <div className="flex-1 flex flex-col">
        {chatPartner ? (
          <>
            <div className="p-4 bg-gray-800/80 backdrop-blur-sm border-b border-gray-700/50">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-purple-600 rounded-full flex items-center justify-center text-sm font-bold text-white">
                  {chatPartner.username[0].toUpperCase()}
                </div>
                <div>
                  <h3 className="text-lg font-semibold text-white">
                    @{chatPartner.username}
                  </h3>
                  <p className="text-xs text-gray-400">
                    {selectedUser ? 'New conversation' : 'Active'}
                  </p>
                </div>
              </div>
            </div>

            <div className="flex-1 overflow-y-auto p-4 space-y-3">
              {messages.map((msg, idx) => {
                const isOwn = msg.senderId === currentUser.id;
                return (
                  <div key={idx} className={`flex ${isOwn ? 'justify-end' : 'justify-start'}`}>
                    <div
                      className={`max-w-md px-4 py-2 rounded-2xl shadow-lg ${
                        msg.validationError
                          ? 'bg-red-600/90 text-white'
                          : isOwn
                          ? 'bg-gradient-to-r from-blue-600 to-blue-500 text-white'
                          : 'bg-gray-700/90 text-white'
                      }`}
                    >
                      <div>{msg.textContent}</div>
                      {msg.validationError && (
                        <div className="text-xs mt-1 opacity-90 flex items-center gap-1">
                          <svg className="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                          </svg>
                          {msg.checkerComment}
                        </div>
                      )}
                      {msg.checkerComment && !msg.validationError && (
                        <div className="text-xs mt-1 opacity-75 flex items-center gap-1">
                          <svg className="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                          </svg>
                          {msg.checkerComment}
                        </div>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>

            <form onSubmit={handleSendMessage} className="p-4 bg-gray-800/80 backdrop-blur-sm border-t border-gray-700/50">
              <div className="flex gap-2">
                <input
                  type="text"
                  placeholder="Type a message..."
                  value={messageText}
                  onChange={(e) => setMessageText(e.target.value)}
                  className="flex-1 px-4 py-3 bg-gray-700/50 text-white rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 border border-gray-600"
                />
                <button
                  type="submit"
                  className="px-6 py-3 bg-gradient-to-r from-blue-600 to-blue-500 hover:from-blue-700 hover:to-blue-600 text-white rounded-xl transition font-medium shadow-lg"
                >
                  Send
                </button>
              </div>
              {error && (
                <div className="mt-2 p-2 bg-red-600/20 border border-red-500 text-red-200 rounded-lg text-sm">
                  {error}
                </div>
              )}
            </form>
          </>
        ) : (
          <div className="flex-1 flex items-center justify-center text-gray-500">
            <div className="text-center">
              <svg className="w-20 h-20 mx-auto mb-4 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
              </svg>
              <p className="text-lg">Select a conversation to start messaging</p>
              <p className="text-sm text-gray-600 mt-2">or search for users to start a new chat</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

export default App;
