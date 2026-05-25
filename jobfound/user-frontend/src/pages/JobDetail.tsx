import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { getJobDetail, deliverResume, getResumeList, getUserInfo } from '../api';

interface Job {
  id: number;
  title: string;
  description: string;
  requirements: string;
  location: string;
  salary_min: number;
  salary_max: number;
  status: number;
  hr_name: string;
  created_at: string;
}

interface Resume {
  id: number;
  file_name: string;
}

function JobDetail() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [job, setJob] = useState<Job | null>(null);
  const [resumes, setResumes] = useState<Resume[]>([]);
  const [selectedResume, setSelectedResume] = useState(0);
  const [showDeliverModal, setShowDeliverModal] = useState(false);
  const [msg, setMsg] = useState('');
  const token = localStorage.getItem('token');

  useEffect(() => {
    if (id) {
      getJobDetail(+id).then((res) => setJob(res.data.job)).catch((err) => console.error('API error:', err));
    }
  }, [id]);

  const handleDeliver = async () => {
    // 检查资料完整性和简历
    try {
      const userRes = await loadUserProfile();
      const profile = userRes?.data?.user;
      if (!profile?.real_name || !profile?.phone || !profile?.education) {
        setMsg('请先完善个人资料（姓名、电话、学历）后再投递');
        return;
      }

      const resumeRes = await getResumeList({ page: 1, page_size: 20 });
      const resumeList = resumeRes.data.resumes || [];
      if (resumeList.length === 0) {
        setMsg('请先上传简历后再投递');
        return;
      }

      setResumes(resumeList);
      setShowDeliverModal(true);
    } catch {
      setMsg('请先登录后再投递');
    }
  };

  const loadUserProfile = async () => {
    try {
      return await getUserInfo();
    } catch { return null; }
  };

  const confirmDeliver = async () => {
    if (!selectedResume) {
      setMsg('请选择一份简历');
      return;
    }
    try {
      const res = await deliverResume({ job_id: job!.id, resume_id: selectedResume });
      if (res.data.code === 200) {
        alert('投递成功！');
        setShowDeliverModal(false);
      } else {
        setMsg(res.data.message || '投递失败');
      }
    } catch {
      setMsg('投递失败，请稍后重试');
    }
  };

  if (!job) return <div className="empty-state">加载中...</div>;

  return (
    <div>
      <button className="btn btn-sm" onClick={() => navigate(-1)} style={{ marginBottom: 16 }}>&lt; 返回列表</button>

      <div className="card">
        <h2 style={{ marginBottom: 12 }}>{job.title}</h2>
        <p style={{ color: '#636e72', marginBottom: 8 }}>发布者: {job.hr_name} | 地点: {job.location || '不限'}</p>
        <p style={{ color: '#d63031', fontWeight: 600, marginBottom: 16 }}>薪资: {job.salary_min}k - {job.salary_max}k</p>
        <div style={{ marginBottom: 16 }}>
          <h4 style={{ marginBottom: 8 }}>岗位描述</h4>
          <p style={{ color: '#636e72', lineHeight: 1.6, whiteSpace: 'pre-wrap' }}>{job.description || '暂无描述'}</p>
        </div>
        <div style={{ marginBottom: 16 }}>
          <h4 style={{ marginBottom: 8 }}>岗位要求</h4>
          <p style={{ color: '#636e72', lineHeight: 1.6, whiteSpace: 'pre-wrap' }}>{job.requirements || '暂无要求'}</p>
        </div>

        {msg && <div className="alert alert-warning">{msg}</div>}

        {token ? (
          job.status === 1 ? (
            <button className="btn btn-primary" onClick={handleDeliver}>一键投递</button>
          ) : (
            <button className="btn" disabled>岗位已下架</button>
          )
        ) : (
          <div className="alert alert-info">
            请先<a href="/login" style={{ color: '#0984e3' }}>登录</a>后投递
          </div>
        )}
      </div>

      {showDeliverModal && (
        <div className="modal-overlay" onClick={() => setShowDeliverModal(false)}>
          <div className="modal-box" onClick={(e) => e.stopPropagation()}>
            <h3>选择投递简历</h3>
            {msg && <div className="alert alert-warning">{msg}</div>}
            {resumes.map((r) => (
              <div key={r.id} style={{ marginBottom: 8 }}>
                <label>
                  <input
                    type="radio"
                    name="resume"
                    value={r.id}
                    checked={selectedResume === r.id}
                    onChange={() => setSelectedResume(r.id)}
                  />
                  {' '}{r.file_name}
                </label>
              </div>
            ))}
            <div className="btn-group" style={{ justifyContent: 'flex-end', marginTop: 16 }}>
              <button className="btn" onClick={() => setShowDeliverModal(false)}>取消</button>
              <button className="btn btn-primary" onClick={confirmDeliver}>确认投递</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default JobDetail;
