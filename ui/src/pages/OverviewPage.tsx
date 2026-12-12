import { Alert, Card, Col, Row, Statistic } from 'antd';

export default function OverviewPage() {
  return (
    <div>
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message="集群快照接口（internal/cluster）尚未实现"
        description="本页统计为占位。5000pro PoC 集群（k3s + Volcano 1.16.1 + Kthena v0.3.0，6×RTX PRO 5000 可用）就绪后，此处展示按卡型的训练/推理/空闲分布与队列水位。"
      />
      <Row gutter={16}>
        <Col span={6}><Card><Statistic title="GPU 总数（按卡型聚合）" value="--" /></Card></Col>
        <Col span={6}><Card><Statistic title="训练占用" value="--" /></Card></Col>
        <Col span={6}><Card><Statistic title="推理占用" value="--" /></Card></Col>
        <Col span={6}><Card><Statistic title="空闲" value="--" /></Card></Col>
      </Row>
      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={12}><Card title="推理服务 Ready / 总数">-- / --</Card></Col>
        <Col span={12}><Card title="Volcano 队列水位">待接入 Queue 快照</Card></Col>
      </Row>
    </div>
  );
}
