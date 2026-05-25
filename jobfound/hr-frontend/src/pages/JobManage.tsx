import { useState, useEffect } from 'react';
import { getJobList, createJob, updateJob, deleteJob } from '../api';

interface Job {
  id: number;
  title: string;
  description: string;
  requirements: string;
  location: string;
  salary_min: number;
  salary_max: number;
  status: number;
}

const emptyJob = { title: '', description: '', requirements: '', location: '', salary_min: 0, salary_max: 0 };

function JobManage() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [showModal, setShowModal] = useState(false);
  const [editingJob, setEditingJob] = useState<Job | null>(null);
  const [form, setForm] = useState(emptyJob);

  const loadJobs = async () => {
    try {
      const res = await getJobList({ page, page_size: 10 });
      setJobs(res.data.jobs || []);
      setTotal(res.data.total || 0);
    } catch (err) { console.error('API error:', err); }
  };

  useEffect(() => { loadJobs(); }, [page]);

  const openCreate = () => {
    setEditingJob(null);
    setForm(emptyJob);
    setShowModal(true);
  };

  const openEdit = (job: Job) => {
    setEditingJob(job);
    setForm({
      title: job.title,
      description: job.description,
      requirements: job.requirements,
      location: job.location,
      salary_min: job.salary_min,
      salary_max: job.salary_max,
    });
    setShowModal(true);
  };

  const handleSubmit = async () => {
    try {
      if (editingJob) {
        await updateJob(editingJob.id, form);
      } else {
        await createJob(form);
      }
      setShowModal(false);
      loadJobs();
    } catch (err) { console.error('API error:', err); }
  };

  const handleDelete = async (jobId: number) => {
    if (!confirm('确认下架该岗位？')) return;
    try {
      await deleteJob(jobId);
      loadJobs();
    } catch (err) { console.error('API error:', err); }
  };

  return (
    <div>
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h1>岗位管理</h1>
        <button className="btn btn-primary" onClick={openCreate}>发布新岗位</button>
      </div>

      <div className="card">
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>岗位名称</th>
              <th>地点</th>
              <th>薪资范围</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {jobs.map((job) => (
              <tr key={job.id}>
                <td>{job.id}</td>
                <td>{job.title}</td>
                <td>{job.location}</td>
                <td>{job.salary_min}k - {job.salary_max}k</td>
                <td>
                  <span className={`badge ${job.status === 1 ? 'badge-active' : 'badge-inactive'}`}>
                    {job.status === 1 ? '在招' : '已下架'}
                  </span>
                </td>
                <td>
                  <div className="btn-group">
                    <button className="btn btn-warning btn-sm" onClick={() => openEdit(job)}>编辑</button>
                    {job.status === 1 && (
                      <button className="btn btn-danger btn-sm" onClick={() => handleDelete(job.id)}>下架</button>
                    )}
                  </div>
                </td>
              </tr>
            ))}
            {jobs.length === 0 && (
              <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: '#b2bec3' }}>暂无岗位数据</td></tr>
            )}
          </tbody>
        </table>

        {total > 10 && (
          <div className="pagination">
            <button className="btn btn-sm" disabled={page <= 1} onClick={() => setPage(page - 1)}>上一页</button>
            <span>第 {page} / {Math.ceil(total / 10)} 页</span>
            <button className="btn btn-sm" disabled={page >= Math.ceil(total / 10)} onClick={() => setPage(page + 1)}>下一页</button>
          </div>
        )}
      </div>

      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h2>{editingJob ? '编辑岗位' : '发布新岗位'}</h2>
            <div className="form-group">
              <label>岗位名称 *</label>
              <input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
            </div>
            <div className="form-group">
              <label>岗位描述</label>
              <textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
            </div>
            <div className="form-group">
              <label>岗位要求</label>
              <textarea value={form.requirements} onChange={(e) => setForm({ ...form, requirements: e.target.value })} />
            </div>
            <div className="form-group">
              <label>工作地点</label>
              <input value={form.location} onChange={(e) => setForm({ ...form, location: e.target.value })} />
            </div>
            <div style={{ display: 'flex', gap: 12 }}>
              <div className="form-group" style={{ flex: 1 }}>
                <label>最低薪资(k)</label>
                <input type="number" value={form.salary_min} onChange={(e) => setForm({ ...form, salary_min: +e.target.value })} />
              </div>
              <div className="form-group" style={{ flex: 1 }}>
                <label>最高薪资(k)</label>
                <input type="number" value={form.salary_max} onChange={(e) => setForm({ ...form, salary_max: +e.target.value })} />
              </div>
            </div>
            <div className="btn-group" style={{ justifyContent: 'flex-end', marginTop: 16 }}>
              <button className="btn" onClick={() => setShowModal(false)}>取消</button>
              <button className="btn btn-primary" onClick={handleSubmit}>{editingJob ? '保存' : '发布'}</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default JobManage;
