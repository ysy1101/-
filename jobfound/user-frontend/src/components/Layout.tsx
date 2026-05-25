import { Link, useLocation, useNavigate } from 'react-router-dom';

function Layout({ children }: { children: React.ReactNode }) {
  const location = useLocation();
  const navigate = useNavigate();
  const token = localStorage.getItem('token');

  const handleLogout = () => {
    localStorage.clear();
    navigate('/');
  };

  const isActive = (path: string) => location.pathname === path;

  return (
    <div>
      <nav className="navbar">
        <div>
          <Link to="/" style={{ fontSize: 18, fontWeight: 700, color: '#0984e3', textDecoration: 'none' }}>
            招聘平台
          </Link>
        </div>
        <div className="nav-links">
          <Link to="/" className={isActive('/') && location.pathname === '/' ? 'active' : ''}>岗位浏览</Link>
          {token ? (
            <>
              <Link to="/profile" className={isActive('/profile') ? 'active' : ''}>个人资料</Link>
              <Link to="/my-resumes" className={isActive('/my-resumes') ? 'active' : ''}>我的简历</Link>
              <Link to="/my-deliveries" className={isActive('/my-deliveries') ? 'active' : ''}>投递记录</Link>
              <button className="btn btn-sm btn-danger" onClick={handleLogout}>退出</button>
            </>
          ) : (
            <>
              <Link to="/login">登录</Link>
              <Link to="/register">注册</Link>
            </>
          )}
        </div>
      </nav>
      <div className="container">
        {children}
      </div>
    </div>
  );
}

export default Layout;
