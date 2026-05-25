import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { getJobList } from '../api';

interface Job {
  id: number;
  title: string;
  description: string;
  location: string;
  salary_min: number;
  salary_max: number;
  status: number;
  hr_name: string;
  created_at: string;
}

function JobList() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState('');
  const [search, setSearch] = useState('');
  const navigate = useNavigate();

  const loadJobs = async () => {
    try {
      const res = await getJobList({ page, page_size: 12, keyword: search });
      setJobs(res.data.jobs || []);
      setTotal(res.data.total || 0);
    } catch (err) { console.error('API error:', err); }
  };

  useEffect(() => { loadJobs(); }, [page, search]);

  const handleSearch = () => {
    setPage(1);
    setSearch(keyword);
  };

  return (
    <div>
      <h1 style={{ marginBottom: 24 }}>岗位列表</h1>

      <div style={{ display: 'flex', gap: 8, marginBottom: 24 }}>
        <input
          style={{ flex: 1, padding: '10px 12px', border: '1px solid #dfe6e9', borderRadius: 4, fontSize: 14 }}
          placeholder="搜索岗位名称..."
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
        />
        <button className="btn btn-primary" onClick={handleSearch}>搜索</button>
      </div>

      <div className="job-grid">
        {jobs.map((job) => (
          <div key={job.id} className="job-card" onClick={() => navigate(`/jobs/${job.id}`)}>
            <h3>{job.title}</h3>
            <div className="meta">地点: {job.location || '不限'}</div>
            <div className="meta">HR: {job.hr_name}</div>
            <div className="meta salary">薪资: {job.salary_min}k - {job.salary_max}k</div>
            <div className="meta">发布时间: {job.created_at}</div>
          </div>
        ))}
      </div>

      {jobs.length === 0 && (
        <div className="empty-state">暂无岗位信息</div>
      )}

      {total > 12 && (
        <div className="pagination">
          <button className="btn btn-sm" disabled={page <= 1} onClick={() => setPage(page - 1)}>上一页</button>
          <span>第 {page} / {Math.ceil(total / 12)} 页</span>
          <button className="btn btn-sm" disabled={page >= Math.ceil(total / 12)} onClick={() => setPage(page + 1)}>下一页</button>
        </div>
      )}
    </div>
  );
}

export default JobList;
