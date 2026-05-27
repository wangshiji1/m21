import React from 'react';
import { Card, Row, Col, Statistic, Tag, Progress } from 'antd';
import {
  DashboardOutlined,
  WifiOutlined,
  ThunderboltOutlined,
  BarChartOutlined,
  CpuOutlined,
  DatabaseOutlined
} from '@ant-design/icons';
import type { MetricData } from '../types';
import { formatBitrate, formatLatency, formatPacketLoss, getNodeTypeColor } from '../utils';

interface MetricPanelProps {
  metrics: MetricData[];
  loading?: boolean;
}

const MetricPanel: React.FC<MetricPanelProps> = ({ metrics, loading }) => {
  const getNodeTitle = (metric: MetricData) => {
    const typeNames: Record<string, string> = {
      pusher: '推流端',
      edge: '边缘节点',
      origin: '源站',
      player: '播放端'
    };
    return `${typeNames[metric.node_type]} - ${metric.node_id}`;
  };

  const getHealthScore = (metric: MetricData): number => {
    let score = 100;
    if (metric.packet_loss > 5) score -= 30;
    else if (metric.packet_loss > 1) score -= 15;
    if (metric.latency > 500) score -= 25;
    else if (metric.latency > 200) score -= 10;
    if (metric.bitrate < 200) score -= 20;
    return Math.max(0, score);
  };

  const getHealthColor = (score: number): string => {
    if (score >= 80) return '#52c41a';
    if (score >= 60) return '#faad14';
    return '#ff4d4f';
  };

  return (
    <div>
      <Row gutter={[16, 16]}>
        {metrics.map((metric) => {
          const healthScore = getHealthScore(metric);
          return (
            <Col xs={24} sm={12} lg={6} key={metric.node_id}>
              <Card
                loading={loading}
                size="small"
                title={
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <div
                      style={{
                        width: 8,
                        height: 8,
                        borderRadius: '50%',
                        backgroundColor: getNodeTypeColor(metric.node_type)
                      }}
                    />
                    <span style={{ fontSize: 13 }}>{getNodeTitle(metric)}</span>
                    <Tag color={getHealthColor(healthScore)} style={{ marginLeft: 'auto' }}>
                      {healthScore}分
                    </Tag>
                  </div>
                }
                style={{ height: '100%' }}
              >
                <Row gutter={[8, 8]}>
                  <Col span={12}>
                    <Statistic
                      title={<span style={{ fontSize: 12 }}><BarChartOutlined /> 码率</span>}
                      value={metric.bitrate}
                      suffix="Kbps"
                      valueStyle={{ fontSize: 14, color: metric.bitrate < 200 ? '#ff4d4f' : '#1890ff' }}
                    />
                  </Col>
                  <Col span={12}>
                    <Statistic
                      title={<span style={{ fontSize: 12 }}><WifiOutlined /> 丢包</span>}
                      value={metric.packet_loss}
                      suffix="%"
                      valueStyle={{ fontSize: 14, color: metric.packet_loss > 5 ? '#ff4d4f' : '#52c41a' }}
                    />
                  </Col>
                  <Col span={12}>
                    <Statistic
                      title={<span style={{ fontSize: 12 }}><ThunderboltOutlined /> 延迟</span>}
                      value={metric.latency}
                      suffix="ms"
                      valueStyle={{ fontSize: 14, color: metric.latency > 500 ? '#ff4d4f' : '#722ed1' }}
                    />
                  </Col>
                  <Col span={12}>
                    <Statistic
                      title={<span style={{ fontSize: 12 }}><DashboardOutlined /> 抖动</span>}
                      value={metric.jitter}
                      suffix="ms"
                      valueStyle={{ fontSize: 14 }}
                    />
                  </Col>
                </Row>
                {metric.cpu_usage !== undefined && (
                  <div style={{ marginTop: 12 }}>
                    <Row gutter={8}>
                      <Col span={12}>
                        <div style={{ fontSize: 12, color: '#888', marginBottom: 4 }}>
                          <CpuOutlined /> CPU
                        </div>
                        <Progress
                          size="small"
                          percent={metric.cpu_usage}
                          strokeColor={metric.cpu_usage > 80 ? '#ff4d4f' : '#1890ff'}
                        />
                      </Col>
                      <Col span={12}>
                        <div style={{ fontSize: 12, color: '#888', marginBottom: 4 }}>
                          <DatabaseOutlined /> 内存
                        </div>
                        <Progress
                          size="small"
                          percent={metric.memory_usage}
                          strokeColor={metric.memory_usage > 80 ? '#ff4d4f' : '#52c41a'}
                        />
                      </Col>
                    </Row>
                  </div>
                )}
              </Card>
            </Col>
          );
        })}
      </Row>
    </div>
  );
};

export default MetricPanel;
