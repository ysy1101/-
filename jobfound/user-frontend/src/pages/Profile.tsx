import { useState, useEffect } from 'react';
import { getUserInfo, updateUserInfo } from '../api';

function Profile() {
  const [form, setForm] = useState({
    real_name: '',
    phone: '',
    education: '',
    school: '',
    experience: '',
    skills: '',
  });
  const [msg, setMsg] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadProfile();
  }, []);

  const loadProfile = async () => {
    try {
      const res = await getUserInfo();
      if (res.data.user) {
        const u = res.data.user;
        setForm({
          real_name: u.real_name || '',
          phone: u.phone || '',
          education: u.education || '',
          school: u.school || '',
          experience: u.experience || '',
          skills: u.skills || '',
        });
      }
    } catch (err) { console.error('API error:', err); }
  };

  const handleSave = async () => {
    setLoading(true);
    setMsg('');
    try {
      const res = await updateUserInfo(form);
      if (res.data.code === 200) {
        setMsg('保存成功');
      } else {
        setMsg(res.data.message || '保存失败');
      }
    } catch {
      setMsg('保存失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <h1 style={{ marginBottom: 24 }}>个人资料</h1>
      <div className="card" style={{ maxWidth: 600 }}>
        {msg && <div className={`alert ${msg.includes('成功') ? 'alert-info' : 'alert-warning'}`}>{msg}</div>}
        <div className="form-group">
          <label>真实姓名 *</label>
          <input value={form.real_name} onChange={(e) => setForm({ ...form, real_name: e.target.value })} placeholder="必填" />
        </div>
        <div className="form-group">
          <label>联系电话 *</label>
          <input value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} placeholder="必填" />
        </div>
        <div className="form-group">
          <label>最高学历 *</label>
          <select value={form.education} onChange={(e) => setForm({ ...form, education: e.target.value })} style={{ width: '100%', padding: '10px 12px', border: '1px solid #dfe6e9', borderRadius: 4, fontSize: 14 }}>
            <option value="">请选择</option>
            <option value="大专">大专</option>
            <option value="本科">本科</option>
            <option value="硕士">硕士</option>
            <option value="博士">博士</option>
            <option value="高中">高中</option>
          </select>
        </div>
        <div className="form-group">
          <label>毕业院校</label>
          <input value={form.school} onChange={(e) => setForm({ ...form, school: e.target.value })} />
        </div>
        <div className="form-group">
          <label>工作/项目经历</label>
          <textarea value={form.experience} onChange={(e) => setForm({ ...form, experience: e.target.value })} placeholder="描述您的工作或项目经历" />
        </div>
        <div className="form-group">
          <label>核心技能标签</label>
          <input value={form.skills} onChange={(e) => setForm({ ...form, skills: e.target.value })} placeholder="如: Java, Python, React，用逗号分隔" />
        </div>
        <button className="btn btn-primary" onClick={handleSave} disabled={loading}>
          {loading ? '保存中...' : '保存资料'}
        </button>
      </div>
    </div>
  );
}

export default Profile;
