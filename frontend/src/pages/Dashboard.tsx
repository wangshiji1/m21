import React, { useState, useEffect } from 'react';
import { Layout, Menu, Select, Row, Col, Card, Button, Space, Tag, Typography } from 'antd';
import {
  DashboardOutlined,
  LineChartOutlined,
  ThunderboltOutlined,
  MenuUnfoldOutlined,
  MenuFoldOutlined,
  FileTextOutlined
} from '@ant-design/icons';
import dayjs from 'dayjs';
import { useNavigate } from 'react-router-dom';
import TopologyGraph from '../components/TopologyGraph';
import MetricPanel from '../components/MetricPanel';
import HistoryChart from '../components/HistoryChart';
import AlertPanel from '../components/AlertPanel';
import QualityScoreCard from '../components/QualityScoreCard';
import DiagnosticPanel from '../components/DiagnosticPanel';
import { streamApi, alertApi, metricsApi } from '../api';
import { useAppStore } from '../store';
import { useWebSocket } from '../hooks/useWebSocket';
import type { Topology, Alert, MetricData, QualityScore, DiagnosticResult } from '../types';

const { Header, Sider, Content } = Layout;
const { Title } = Typography;

const Dashboard: React.FC = () => {
  const navigate = useNavigate();
  const [collapsed, setCollapsed] = useState(false);
  const { streams, currentStreamId, setStreams, setCurrentStreamId, latestMetrics, recentAlerts, setRecentAlerts, addAlert } = useAppStore();
  const [topology, setTopology] = useState<Topology | null>(null);
  const [historyData, setHistoryData] = useState<any[]>([]);
  const [aggregation, setAggregation] = useState<string>('1m');
  const [historyError, setHistoryError] = useState<string>('');
  const [selectedNode, setSelectedNode] = useState<string>('');
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [loading, setLoading] = useState(false);
  const [qualityScore, setQualityScore] = useState<QualityScore | null>(null);
  const [diagnostic, setDiagnostic] = useState<DiagnosticResult | null>(null);

  useWebSocket({
    url: `ws://${window.location.host}/api/ws`,
    onMessage: (msg) => {
      if (msg.type === 'alert') {
        alertApi.getAllAlerts(50).then(res => {
          setAlerts(res.data.alerts);
        });
      }
    }
  });

  useEffect(() => {
    streamApi.getStreams().then(res => {
      const data = res.data.streams;
      setStreams(data);
      if (data.length > 0 && !currentStreamId) {
        setCurrentStreamId(data[0].id);
      }
    });
  }, [setStreams, currentStreamId, setCurrentStreamId);

  useEffect(() => {
    if (currentStreamId) {
      loadTopology();
      loadAlerts();
      loadHistory();
      loadQualityScore();
      loadDiagnostic();
    }
  }, [currentStreamId]);

  const loadQualityScore = () => {
    streamApi.getQualityScore(currentStreamId).then(res => {
      setQualityScore(res.data.score);
    }).catch(() => {});
  };

  const loadDiagnostic = () => {
    streamApi.getDiagnostic(currentStreamId).then(res => {
      setDiagnostic(res.data.diagnostic);
    }).catch(() => {});
  };

  const loadTopology = () => {
    streamApi.getTopology(currentStreamId).then(res => {
      setTopology(res.data.topology);
    });
  };

  const loadAlerts = () => {
    alertApi.getAllAlerts(50).then(res => {
      setAlerts(res.data.alerts);
      setRecentAlerts(res.data.alerts.filter(a => !a.resolved));
    });
  };

  const loadHistory = (start?: string, end?: string) => {
    setLoading(true);
    setHistoryError('');
    const params: any = {
      stream_id: currentStreamId,
      aggregation: 'auto',
      auto_downsample: 'true'
    };
    if (start) params.start = start;
    if (end) params.end = end;
    if (selectedNode) params.node_id = selectedNode;

    metricsApi.getHistory(params).then(res => {
      setHistoryData(res.data.data || []);
      setAggregation(res.data.aggregation || 'auto');
    }).catch(err => {
      const errMsg = err.response?.data?.error || err.message || '查询失败';
      setHistoryError(errMsg);
      setHistoryData([]);
    }).finally(() => {
      setLoading(false);
    });
  };

  const handleStreamChange = (value: string) => {
    setCurrentStreamId(value);
    setSelectedNode('');
  };

  const handleNodeClick = (nodeId: string) => {
    setSelectedNode(nodeId);
    loadHistory();
  };

  const handleResolveAlert = (alertId: string) => {
    alertApi.resolveAlert(alertId).then(() => {
      loadAlerts();
    });
  };

  const handleTimeRangeChange = (start: string, end: string) => {
    loadHistory(start, end);
  };

  const alertNodeIds = new Set(
    alerts.filter(a => !a.resolved).map(a => a.node_id)
  );

  const currentMetrics = latestMetrics[currentStreamId] || [];

  const currentStream = streams.find(s => s.id === currentStreamId);

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{
        background: '#001529',
        display: 'flex',
        alignItems: 'center',
        padding: '0 24px',
        color: 'white'
      }}>
        <Space size={16}>
          <DashboardOutlined style={{ fontSize: 24 }} />
          <Title level={4} style={{ color: 'white', margin: 0 }}>
            直播全链路质量监控系统
          </Title>
        </Space>
        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 16 }}>
          <Button
            icon={<FileTextOutlined />}
            onClick={() => navigate('/reports')}
          >
            报表管理
          </Button>
          <Select
            value={currentStreamId}
            onChange={handleStreamChange}
            style={{ width: 200 }}
            options={streams.map(s => ({ label: s.name, value: s.id }))}
          />
          {currentStream && (
            <Tag color={currentStream.status === 'live' ? 'green' : 'red'}>
              {currentStream.status === 'live' ? '直播中' : '离线'}
            </Tag>
          )}
        </div>
      </Header>
      <Layout>
        <Sider
          trigger={null}
          collapsible
          collapsed={collapsed}
          width={280}
          collapsedWidth={0}
          style={{ background: '#fff', borderRight: '1px solid #f0f0f0' }}
        >
          <div style={{ padding: 16 }}>
            <AlertPanel
              alerts={alerts}
              onResolve={handleResolveAlert}
            />
          </div>
        </Sider>
        <Layout style={{ padding: '24px' }}>
          <Content>
            <Row gutter={[16, 16]}>
              <Col xs={24} lg={16}>
                <Card title="链路拓扑图" extra={
                  <Space>
                    {selectedNode && (
                    <Button size="small">已选择: {selectedNode}</Button>
                  )}
                  <Button
                    type="text"
                    icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                    onClick={() => setCollapsed(!collapsed)}
                  />
                  </Space>
                }>
                  {topology && (
                    <TopologyGraph
                      topology={topology}
                      onNodeClick={handleNodeClick}
                      alertNodes={alertNodeIds}
                      selectedNodeId={selectedNode}
                    />
                  )}
                </Card>
              </Col>
              <Col xs={24} lg={8}>
                <QualityScoreCard score={qualityScore || undefined} />
                <Card title="节点图例" style={{ marginTop: 16 }}>
                  <Space direction="vertical" size="middle" style={{ width: '100%' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div style={{ width: 12, height: 12, borderRadius: '50%', background: '#1890ff' }} />
                      <span>推流端</span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div style={{ width: 12, height: 12, borderRadius: '50%', background: '#52c41a' }} />
                      <span>边缘节点</span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div style={{ width: 12, height: 12, borderRadius: '50%', background: '#fa8c16' }} />
                      <span>源站</span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div style={{ width: 12, height: 12, borderRadius: '50%', background: '#722ed1' }} />
                      <span>播放端</span>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div style={{ width: 12, height: 12, borderRadius: '50%', background: '#ff4d4f' }} />
                      <span>异常节点</span>
                    </div>
                  </Space>
                </Card>
                <Card title="系统状态" style={{ marginTop: 16 }}>
                  <Space direction="vertical" size="middle" style={{ width: '100%' }}>
                    <div>
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: '#888' }}>节点总数</span>
                        <span style={{ fontWeight: 600 }}>{currentMetrics.length}</span>
                      </div>
                    </div>
                    <div>
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: '#888' }}>异常节点</span>
                        <span style={{ fontWeight: 600, color: '#ff4d4f' }}>{alertNodeIds.size</span>
                      </div>
                    </div>
                    <div>
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: '#888' }}>未处理告警</span>
                        <span style={{ fontWeight: 600, color: '#faad14' }}>{alerts.filter(a => !a.resolved).length}</span>
                      </div>
                    </div>
                    <div>
                      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                        <span style={{ color: '#888' }}>最后更新</span>
                        <span style={{ fontWeight: 600 }}>{dayjs().format('HH:mm:ss')}</span>
                      </div>
                    </div>
                  </Space>
                </Card>
              </Col>
            </Row>

            <div style={{ marginTop: 16 }}>
              <Card title="实时指标面板">
                <MetricPanel metrics={currentMetrics} />
              </Card>
            </div>

            <div style={{ marginTop: 16 }}>
              <HistoryChart
                data={historyData}
                loading={loading}
                aggregation={aggregation}
                error={historyError}
                onTimeRangeChange={handleTimeRangeChange}
              />
            </div>

            <div style={{ marginTop: 16 }}>
              <DiagnosticPanel diagnostic={diagnostic || undefined} />
            </div>
          </Content>
        </Layout>
      </Layout>
    </Layout>
  );
};

export default Dashboard;
