import type { NodeType } from '../types';

export const getNodeTypeColor = (type: NodeType): string => {
  const colors: Record<NodeType, string> = {
    pusher: '#1890ff',
    edge: '#52c41a',
    origin: '#fa8c16',
    player: '#722ed1'
  };
  return colors[type] || '#8c8c8c';
};

export const getStatusColor = (status: string): string => {
  const colors: Record<string, string> = {
    online: '#52c41a',
    offline: '#ff4d4f',
    warning: '#faad14',
    error: '#ff4d4f',
    normal: '#52c41a'
  };
  return colors[status] || '#8c8c8c';
};

export const getSeverityColor = (severity: string): string => {
  const colors: Record<string, string> = {
    critical: '#ff4d4f',
    warning: '#faad14',
    info: '#1890ff'
  };
  return colors[severity] || '#8c8c8c';
};

export const formatBitrate = (value: number): string => {
  if (value >= 1000) {
    return `${(value / 1000).toFixed(2)} Mbps`;
  }
  return `${value.toFixed(2)} Kbps`;
};

export const formatLatency = (value: number): string => {
  return `${value.toFixed(2)} ms`;
};

export const formatPacketLoss = (value: number): string => {
  return `${value.toFixed(2)}%`;
};
