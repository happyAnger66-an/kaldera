import { Card, Empty } from 'antd';

export default function DeploymentsPage() {
  return (
    <Card title="部署列表">
      <Empty description="InferenceDeployment CR 与 kaldera-controller 尚未实现（M1）。PoC 集群上的 ModelServing 可由 kubectl 查看。" />
    </Card>
  );
}
