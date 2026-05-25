import { useState, useEffect, useRef } from 'react';
import { chatAI, getConversationHistory } from '../api';

interface Message {
  role: string;
  content: string;
  created_at?: string;
}

function AIChat() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 页面加载时拉取历史对话
  useEffect(() => {
    loadHistory();
  }, []);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const loadHistory = async () => {
    try {
      const res = await getConversationHistory(50);
      if (res.data.messages) {
        setMessages(res.data.messages);
      }
    } catch { /* history load is best-effort */ }
  };

  const handleSend = async () => {
    if (!input.trim() || loading) return;
    const question = input.trim();
    setInput('');
    setMessages((prev) => [...prev, { role: 'user', content: question }]);
    setLoading(true);

    try {
      const res = await chatAI(question);
      if (res.data.code === 200) {
        setMessages((prev) => [...prev, { role: 'assistant', content: res.data.answer }]);
      } else {
        setMessages((prev) => [...prev, { role: 'assistant', content: '抱歉，AI暂不可用：' + (res.data.message || '') }]);
      }
    } catch {
      setMessages((prev) => [...prev, { role: 'assistant', content: '网络错误，请稍后重试' }]);
    } finally {
      setLoading(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  return (
    <div>
      <div className="page-header">
        <h1>AI智能问答</h1>
        <p style={{ color: '#636e72', marginTop: 8 }}>
          您可以询问：投递总人数、岗位热度排名、候选人筛选、单岗位统计等
        </p>
      </div>

      <div className="ai-chat-container">
        <div className="ai-chat-messages">
          {messages.length === 0 && (
            <div style={{ textAlign: 'center', padding: 40, color: '#b2bec3' }}>
              <p>欢迎使用AI招聘助手！</p>
              <p style={{ marginTop: 8, fontSize: 13 }}>请在上方输入您的问题</p>
            </div>
          )}
          {messages.map((msg, idx) => (
            <div key={idx} className={`ai-message ${msg.role}`}>
              <div style={{ fontSize: 11, opacity: 0.7, marginBottom: 4 }}>
                {msg.role === 'user' ? 'HR' : 'AI助手'}
                {msg.created_at && ` · ${msg.created_at}`}
              </div>
              {msg.content}
            </div>
          ))}
          {loading && (
            <div className="ai-message assistant" style={{ opacity: 0.7 }}>
              <div style={{ fontSize: 11, opacity: 0.7, marginBottom: 4 }}>AI助手</div>
              思考中...
            </div>
          )}
          <div ref={messagesEndRef} />
        </div>

        <div className="ai-chat-input">
          <input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="输入您的问题，如：当前投递总人数是多少？"
            disabled={loading}
          />
          <button className="btn btn-primary" onClick={handleSend} disabled={loading}>
            {loading ? '发送中...' : '发送'}
          </button>
        </div>
      </div>
    </div>
  );
}

export default AIChat;
