import React from 'react';
import { Card, Progress, Row, Col, Statistic, Tag, List, Space } from 'antd';
import { TrophyOutlined, CheckCircleOutlined, WarningOutlined } from '@ant-design/icons';
import type { QualityScore } from '../types';
import { gradeColors } from '../types';

interface QualityScoreCardProps {
  score?: QualityScore;
  loading?: boolean;
}

const QualityScoreCard: React.FC<QualityScoreCardProps> = ({ score, loading }) => {
  if (!score) return null;

  const getProgressColor = (value: number) => {
    if (value >= 90) return '#52c41a';
    if (value >= 80) return '#1890ff';
    if (value >= 70) return '#faad14';
    if (value >= 60) return '#fa8c16';
    return '#ff4d4f';
  };

  const nodeScores = Object.values(score.node_scores || {});

  return (
    <Card
      loading={loading}
      title={
        <Space>
          <TrophyOutlined style={{ color: '#faad14', fontSize: 20 }} />
          <span>综合质量评分</span>
          <Tag color={gradeColors[score.grade]} style={{ marginLeft: 'auto' }}>
            {score.grade}
          </Tag>
        </Space>
      }
    >
      <Row gutter={[16, 16]}>
        <Col xs={24} md={8}>
          <div style={{ textAlign: 'center', padding: '20px 0' }}>
            <Progress
              type="dashboard"
              percent={score.overall_score}
              strokeColor={getProgressColor(score.overall_score)}
              width={160}
              format={(percent) => `${percent?.toFixed(1)} 分`}
            />
            <div style={{ marginTop: 16, color: '#888', fontSize: 13 }}>
              综合评分
            </div>
          </div>
        </Col>
        <Col xs={24} md={16}>
          <div style={{ marginBottom: 16 }}>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 8 }}>
              各节点评分
            </div>
            <Row gutter={[8, 8]}>
              {nodeScores.map((ns) => (
                <Col xs={12} sm={6} key={ns.node_id}>
                  <Card size="small" style={{ textAlign: 'center' }}>
                    <Statistic
                      value={ns.score}
                      suffix="分"
                      valueStyle={{
                        fontSize: 18,
                        color: gradeColors[ns.grade]
                      }}
                    />
                    <div style={{ fontSize: 11, color: '#888' }}>
                      {ns.node_id}
                    </div>
                    <Tag color={gradeColors[ns.grade]} style={{ marginTop: 4 }}>
                      {ns.grade}
                    </Tag>
                  </Card>
                </Col>
              ))}
            </Row>
          </div>
        </Col>
      </Row>

      {score.recommendations && score.recommendations.length > 0 && (
        <div style={{ marginTop: 16, paddingTop: 16, borderTop: '1px solid #f0f0f0' }}>
          <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 6 }}>
            {score.overall_score >= 80 ? (
              <CheckCircleOutlined style={{ color: '#52c41a' }} />
            ) : (
              <WarningOutlined style={{ color: '#faad14' }} />
            )}
            优化建议
          </div>
          <List
            size="small"
            dataSource={score.recommendations.slice(0, 5)}
            renderItem={(item) => (
              <List.Item style={{ padding: '4px 0', borderBottom: 'none' }}>
                <List.Item.Meta
                  description={item}
                />
              </List.Item>
            )}
          />
        </div>
      )}
    </Card>
  );
};

export default QualityScoreCard;
