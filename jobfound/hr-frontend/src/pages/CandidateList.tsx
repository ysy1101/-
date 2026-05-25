import { useState, useEffect } from 'react';
import { getDeliveryList } from '../api';

interface Delivery {
  id: number;
  job_id: number;
  job_title: string;
  candidate_id: number;
  candidate_name: string;
  candidate_phone: string;
  resume_url: string;
  status: number;
  created_at: string;
}

const statusMap: Record<number, string> = { 1: '已投递', 2: '已查看', 3: '已邀请', 4: '已拒绝' };

function CandidateList() {
  const [deliveries, setDeliveries] = useState<Delivery[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);

  const loadData = async () => {
    try {
      const res = await getDeliveryList({ page, page_size: 10 });
      setDeliveries(res.data.deliveries || []);
      setTotal(res.data.total || 0);
    } catch (err) { console.error('API error:', err); }
  };

  useEffect(() => { loadData(); }, [page]);

  return (
    <div>
      <div className="page-header">
        <h1>候选人台账</h1>
      </div>

      <div className="card">
        <table>
          <thead>
            <tr>
              <th>投递ID</th>
              <th>岗位名称</th>
              <th>候选人</th>
              <th>联系电话</th>
              <th>简历文件</th>
              <th>状态</th>
              <th>投递时间</th>
            </tr>
          </thead>
          <tbody>
            {deliveries.map((d) => (
              <tr key={d.id}>
                <td>{d.id}</td>
                <td>{d.job_title}</td>
                <td>{d.candidate_name || '-'}</td>
                <td>{d.candidate_phone || '-'}</td>
                <td>{d.resume_url || '-'}</td>
                <td><span className={`badge ${d.status === 1 ? 'badge-pending' : 'badge-active'}`}>{statusMap[d.status] || '未知'}</span></td>
                <td>{d.created_at}</td>
              </tr>
            ))}
            {deliveries.length === 0 && (
              <tr><td colSpan={7} style={{ textAlign: 'center', padding: 24, color: '#b2bec3' }}>暂无投递记录</td></tr>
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
    </div>
  );
}

export default CandidateList;
