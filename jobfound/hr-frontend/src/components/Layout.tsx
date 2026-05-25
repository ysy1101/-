import { NavLink, useNavigate } from 'react-router-dom';

function Layout({ children }: { children: React.ReactNode }) {
  const navigate = useNavigate();

  const handleLogout = () => {
    localStorage.clear();
    navigate('/login');
  };

  return (
    <div className="layout">
      <nav className="sidebar">
        <h2>HR管理端</h2>
        <NavLink to="/jobs" className={({ isActive }) => isActive ? 'active' : ''}>
          岗位管理
        </NavLink>
        <NavLink to="/candidates" className={({ isActive }) => isActive ? 'active' : ''}>
          候选人台账
        </NavLink>
        <NavLink to="/ai-chat" className={({ isActive }) => isActive ? 'active' : ''}>
          AI智能问答
        </NavLink>
        <button className="logout-btn" onClick={handleLogout}>退出登录</button>
      </nav>
      <main className="main-content">
        {children}
      </main>
    </div>
  );
}

export default Layout;
