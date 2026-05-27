import React from 'react';
import { Card, Tag, Steps, List, Space, Alert, Typography } from 'antd';
import {
  BulbOutlined,
  SearchOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  WarningOutlined
} from '@ant-design/icons';
import type { DiagnosticResult } from '../types';
import { nodeTypeNames } from '../types';

const { Text, Title } = Typography;

interface DiagnosticPanelProps {
  diagnostic?: DiagnosticResult;
  loading?: boolean;
}

const DiagnosticPanel: React.FC<DiagnosticPanelProps> = ({ diagnostic, loading }) => {
  if (!diagnostic) return null;

  const getSeverityIcon = (severity: string) => {
    switch (severity) {
      case 'critical':
        return <ExclamationCircleOutlined style={{ color: '#ff4d4f', fontSize: 24 }} />;
      case 'warning':
        return <WarningOutlined style={{ color: '#faad14', fontSize: 24 }} />;
      default:
        return <CheckCircleOutlined style={{ color: '#52c41a', fontSize: 24 }} />;
    }
  };

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'critical':
        return '#ff4d4f';
      case 'warning':
        return '#faad14';
      default:
        return '#52c41a';
    }
  };

  const metricNames: Record<string, string> = {
    bitrate: '码率',
    packet_loss: '丢包率',
    latency: '延迟',
    jitter: '抖动'
  };

  return (
    <Card
      loading={loading}
      title={
        <Space>
          <SearchOutlined style={{ fontSize: 18 }} />
          <span>智能根因诊断</span>
          {diagnostic.has_issue ? (
            <Tag color="red" style={{ marginLeft: 'auto' }}>
              检测到异常
            </Tag>
          ) : (
            <Tag color="green" style={{ marginLeft: 'auto' }}>
              运行正常
            </Tag>
          )}
        </Space>
      }
    >
      {!diagnostic.has_issue ? (
        <div style={{ textAlign: 'center', padding: '40px 0' }}>
          <CheckCircleOutlined style={{ fontSize: 48, color: '#52c41a' }} />
          <div style={{ marginTop: 16, fontSize: 16, color: '#52c41a' }}>
            链路运行正常，未检测到异常
          </div>
        </div>
      ) : (
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <Alert
            showIcon
            icon={getSeverityIcon(diagnostic.severity)}
            message={
              <Space>
                <span style={{ color: getSeverityColor(diagnostic.severity), fontWeight: 600 }}>
                  发现异常
                </span>
                <Tag color={getSeverityColor(diagnostic.severity)}>
                  {diagnostic.severity === 'critical' ? '严重' : '警告'}
                </Tag>
              </Space>
            }
            description={
              diagnostic.root_cause_node ? (
                <div>
                  问题节点: <Text strong>{diagnostic.root_cause_node.name}</Text>
                  {' '}
                  <Text type="secondary">
                    ({nodeTypeNames[diagnostic.root_cause_node.type]})
                  </Text>
                  {diagnostic.root_cause_metric && (
                    <div style={{ marginTop: 4 }}>
                      {metricNames[diagnostic.root_cause_metric] || diagnostic.root_cause_metric}:
                      {' '}
                      <Text type="danger" strong>
                        {diagnostic.root_cause_value?.toFixed(2)}
                      </Text>
                      {' / '}
                      阈值: {diagnostic.threshold}
                    </div>
                  )}
                </div>
              ) : (
                <span>检测到潜在问题，请检查各节点指标</span>
              )
            }
            type={diagnostic.severity === 'critical' ? 'error' : 'warning'}
            style={{ marginBottom: 16 }}
          />

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 6 }}>
              <SearchOutlined />
              诊断分析路径
            </div>
            <Steps
              direction="vertical"
              size="small"
              current={diagnostic.analysis_path.length}
              items={diagnostic.analysis_path.map((step, index) => ({
                title: step,
                status: 'finish'
              }))}
            />
          </div>

          {diagnostic.affected_nodes && diagnostic.affected_nodes.length > 0 && (
            <div>
              <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 8 }}>
                受影响节点
              </div>
              <Space wrap>
                {diagnostic.affected_nodes.map(nodeId => (
                  <Tag key={nodeId} color="orange">
                    {nodeId}
                  </Tag>
                ))}
              </Space>
            </div>
          )}

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 12, display: 'flex', alignItems: 'center', gap: 6 }}>
              <BulbOutlined style={{ color: '#faad14' }} />
              修复建议
            </div>
            <List
              size="small"
              dataSource={diagnostic.suggestions}
              renderItem={(item, index) => (
                <List.Item style={{ padding: '8px 0', borderBottom: 'none' }}>
                  <Space>
                    <Tag color="blue">{index + 1}</Tag>
                    <span>{item}</span>
                  </Space>
                </List.Item>
              )}
            />
          </div>
        </Space>
      )}
    </Card>
  );
};

export default DiagnosticPanel;
