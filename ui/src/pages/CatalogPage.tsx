import { Button, Card, Col, Input, Row, Tag } from 'antd';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { MODELS } from '../catalog';

export default function CatalogPage() {
  const [kw, setKw] = useState('');
  const nav = useNavigate();
  const list = MODELS.filter((m) => m.name.toLowerCase().includes(kw.toLowerCase()));
  return (
    <div>
      <Input.Search
        placeholder="搜索模型"
        style={{ maxWidth: 360, marginBottom: 16 }}
        onChange={(e) => setKw(e.target.value)}
      />
      <Row gutter={[16, 16]}>
        {list.map((m) => (
          <Col span={8} key={m.id}>
            <Card
              title={m.name}
              actions={[
                <Button type="link" key="deploy" onClick={() => nav(`/deploy?model=${m.id}`)}>
                  部署
                </Button>,
              ]}
            >
              <p>
                <Tag color="blue">{m.paramsB}B</Tag>
                <Tag>{m.engine}</Tag>
                <Tag color="purple">{m.arch.kvLoraRank ? 'MLA' : 'GQA'}</Tag>
              </p>
              <p style={{ color: '#5d6678', minHeight: 44 }}>{m.desc}</p>
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
}
