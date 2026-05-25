import { useState, useEffect, useRef } from 'react';
import { getResumeList, uploadResume, deleteResume } from '../api';

interface Resume {
  id: number;
  file_name: string;
  file_path: string;
  file_size: number;
  file_type: string;
  download_url: string;
  uploaded_at: string;
}

const ALLOWED_TYPES = ['.pdf', '.doc', '.docx'];
const ALLOWED_MIME = [
  'application/pdf',
  'application/msword',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
];

function MyResumes() {
  const [resumes, setResumes] = useState<Resume[]>([]);
  const [uploading, setUploading] = useState(false);
  const [msg, setMsg] = useState('');
  const fileInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => { loadResumes(); }, []);

  const loadResumes = async () => {
    try {
      const res = await getResumeList({ page: 1, page_size: 50 });
      setResumes(res.data.resumes || []);
    } catch (err) { console.error('API error:', err); }
  };

  const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    // 验证文件类型
    const ext = '.' + file.name.split('.').pop()?.toLowerCase();
    if (!ALLOWED_TYPES.includes(ext) || !ALLOWED_MIME.includes(file.type)) {
      setMsg('仅支持 PDF、DOC、DOCX 格式文件');
      return;
    }

    if (file.size > 10 * 1024 * 1024) {
      setMsg('文件大小不能超过10MB');
      return;
    }

    setUploading(true);
    setMsg('');

    try {
      // 通过后端代理上传到 OSS
      const formData = new FormData();
      formData.append('file', file);
      const res = await uploadResume(formData);

      if (res.data.code === 200) {
        setMsg('上传成功');
        loadResumes();
      } else {
        setMsg(res.data.message || '上传失败');
      }
    } catch (err: any) {
      setMsg('上传失败: ' + (err.message || '网络错误'));
    } finally {
      setUploading(false);
      if (fileInputRef.current) fileInputRef.current.value = '';
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm('确认删除此简历？')) return;
    try {
      const res = await deleteResume(id);
      if (res.data.code === 200) {
        loadResumes();
      } else {
        setMsg(res.data.message || '删除失败');
      }
    } catch {
      setMsg('删除失败');
    }
  };

  const formatSize = (bytes: number) => {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <h1>我的简历</h1>
        <div>
          <input
            ref={fileInputRef}
            type="file"
            accept=".pdf,.doc,.docx"
            onChange={handleUpload}
            style={{ display: 'none' }}
          />
          <button
            className="btn btn-primary"
            onClick={() => fileInputRef.current?.click()}
            disabled={uploading}
          >
            {uploading ? '上传中...' : '上传简历'}
          </button>
        </div>
      </div>

      {msg && <div className={`alert ${msg.includes('成功') ? 'alert-info' : 'alert-warning'}`}>{msg}</div>}

      <div className="card">
        <table>
          <thead>
            <tr>
              <th>文件名</th>
              <th>大小</th>
              <th>类型</th>
              <th>上传时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            {resumes.map((r) => (
              <tr key={r.id}>
                <td>{r.file_name}</td>
                <td>{formatSize(r.file_size)}</td>
                <td>{r.file_type || '-'}</td>
                <td>{r.uploaded_at}</td>
                <td>
                  <div className="btn-group">
                    {r.download_url && (
                      <a href={r.download_url} target="_blank" rel="noreferrer" className="btn btn-success btn-sm" style={{ textDecoration: 'none' }}>
                        下载
                      </a>
                    )}
                    <button className="btn btn-danger btn-sm" onClick={() => handleDelete(r.id)}>删除</button>
                  </div>
                </td>
              </tr>
            ))}
            {resumes.length === 0 && (
              <tr><td colSpan={5} style={{ textAlign: 'center', padding: 24, color: '#b2bec3' }}>暂无简历，请上传</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default MyResumes;
