import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { login } from '../api';

function Login() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const navigate = useNavigate();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      const res = await login({ username, password });
      if (res.data.code === 200) {
        localStorage.setItem('token', res.data.token);
        localStorage.setItem('user_id', res.data.user_id);
        localStorage.setItem('role', res.data.role);
        navigate('/jobs');
      } else {
        setError(res.data.message || '登录失败');
      }
    } catch {
      setError('网络错误，请稍后重试');
    }
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>HR管理端登录</h1>
        {error && <p style={{ color: '#d63031', marginBottom: 16, textAlign: 'center' }}>{error}</p>}
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>用户名</label>
            <input value={username} onChange={(e) => setUsername(e.target.value)} required />
          </div>
          <div className="form-group">
            <label>密码</label>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          <button type="submit" className="btn btn-primary" style={{ width: '100%', padding: 12 }}>登录</button>
        </form>
        <div className="link">
          <Link to="/register">还没有账号？立即注册</Link>
        </div>
      </div>
    </div>
  );
}

export default Login;
