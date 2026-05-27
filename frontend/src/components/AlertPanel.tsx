import React from 'react';
import { List, Tag, Button, Empty, Badge } from 'antd';
import { WarningOutlined, CheckCircleOutlined, BellOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import type { Alert } from '../types';
import { getSeverityColor, nodeTypeNames } from '../utils';

interface AlertPanelProps {
  alerts: Alert[];
  loading?: boolean;
  onResolve?: (alertId: string) => void;
}

const AlertPanel: React.FC<AlertPanelProps> = ({ alerts, loading, onResolve }) => {
  const getIcon = (severity: string) => {
    switch (severity) {
      case 'critical':
        return <Badge status="error" />;
      case 'warning':
        return <Badge status="warning" />;
      default:
        return <Badge status="info" />;
    }
  };

  const getSeverityLabel = (severity: string) => {
    const labels: Record<string, string> = {
      critical: '严重',
      warning: '警告',
      info: '信息'
    };
    return labels[severity] || severity;
  };

  return (
    <div>
      <div style={{ marginBottom: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
        <BellOutlined style={{ fontSize: 18, color: '#faad14' }} />
        <span style={{ fontWeight: 600, fontSize: 16 }}>告警信息</span>
        <Tag color="red" style={{ marginLeft: 8 }}>
          {alerts.filter(a => !a.resolved).length} 未处理
        </Tag>
      </div>
      
      {alerts.length === 0 ? (
        <Empty description="暂无告警" />
      ) : (
        <List
          loading={loading}
          dataSource={alerts}
          renderItem={(alert) => (
            <List.Item
              key={alert.id}
              style={{
                padding: '12px 16px',
                backgroundColor: alert.resolved ? '#f6ffed' : '#fff2f0',
                borderRadius: 8,
                marginBottom: 8,
                border: alert.resolved ? '1px solid #b7eb8f' : '1px solid #ffccc7'
              }}
              actions={
                !alert.resolved && onResolve
                  ? [
                      <Button
                        size="small"
                        type="primary"
                        ghost
                        onClick={() => onResolve(alert.id)}
                      >
                        标记已处理
                      </Button>
                    ]
                  : []
              }
            >
              <List.Item.Meta
                avatar={getIcon(alert.severity)}
                title={
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <Tag color={getSeverityColor(alert.severity)}>
                      {getSeverityLabel(alert.severity)}
                    </Tag>
                    <span style={{ fontSize: 12, color: '#888' }}>
                      {nodeTypeNames[alert.node_type]} [{alert.node_id}]
                    </span>
                    {alert.resolved && (
                      <Tag icon={<CheckCircleOutlined />} color="success">
                        已处理
                      </Tag>
                    )}
                  </div>
                }
                description={
                  <div>
                    <div style={{ color: '#333', marginBottom: 4 }}>{alert.message}</div>
                    <div style={{ fontSize: 12, color: '#999' }}>
                      {dayjs(alert.timestamp).format('YYYY-MM-DD HH:mm:ss')}
                    </div>
                  </div>
                }
              />
            </List.Item>
          )}
        />
      )}
    </div>
  );
};

export default AlertPanel;
