import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { register } from '../api';

function Register() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [error, setError] = useState('');
  const navigate = useNavigate();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      const res = await register({ username, password, role: 1, phone, email });
      if (res.data.code === 200) {
        alert('注册成功！请登录');
        navigate('/login');
      } else {
        setError(res.data.message || '注册失败');
      }
    } catch {
      setError('网络错误，请稍后重试');
    }
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>注册HR账号</h1>
        {error && <p style={{ color: '#d63031', marginBottom: 16, textAlign: 'center' }}>{error}</p>}
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>用户名 *</label>
            <input value={username} onChange={(e) => setUsername(e.target.value)} required />
          </div>
          <div className="form-group">
            <label>密码 *</label>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </div>
          <div className="form-group">
            <label>邮箱</label>
            <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </div>
          <div className="form-group">
            <label>手机号</label>
            <input value={phone} onChange={(e) => setPhone(e.target.value)} />
          </div>
          <button type="submit" className="btn btn-primary" style={{ width: '100%', padding: 12 }}>注册</button>
        </form>
        <div className="link">
          <Link to="/login">已有账号？去登录</Link>
        </div>
      </div>
    </div>
  );
}

export default Register;
