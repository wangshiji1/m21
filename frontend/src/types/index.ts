export type NodeType = 'pusher' | 'edge' | 'origin' | 'player';

export interface Node {
  id: string;
  name: string;
  type: NodeType;
  ip?: string;
  url?: string;
  status: string;
  location?: string;
}

export interface Stream {
  id: string;
  name: string;
  push_url: string;
  status: string;
  nodes: Node[];
}

export interface MetricData {
  stream_id: string;
  node_id: string;
  node_type: NodeType;
  timestamp: string;
  bitrate: number;
  packet_loss: number;
  latency: number;
  jitter: number;
  cpu_usage?: number;
  memory_usage?: number;
  network_in?: number;
  network_out?: number;
}

export interface AlertRule {
  id: string;
  metric: string;
  threshold: number;
  operator: string;
  severity: string;
  enabled: boolean;
}

export interface Alert {
  id: string;
  stream_id: string;
  node_id: string;
  node_type: NodeType;
  metric: string;
  value: number;
  threshold: number;
  severity: string;
  message: string;
  timestamp: string;
  resolved: boolean;
}

export interface Link {
  source: string;
  target: string;
  status: string;
}

export interface Topology {
  stream: Stream;
  links: Link[];
}

export interface AggregatedMetric {
  stream_id: string;
  node_id: string;
  node_type: NodeType;
  time_window: string;
  avg_bitrate: number;
  max_bitrate: number;
  min_bitrate: number;
  avg_packet_loss: number;
  max_packet_loss: number;
  avg_latency: number;
  max_latency: number;
  avg_jitter: number;
  start_timestamp: string;
  end_timestamp: string;
}

export interface WSMessage {
  type: string;
  data: any;
}

export const nodeTypeNames: Record<NodeType, string> = {
  pusher: '推流端',
  edge: '边缘节点',
  origin: '源站',
  player: '播放端'
};

export const nodeTypeColors: Record<NodeType, string> = {
  pusher: '#1890ff',
  edge: '#52c41a',
  origin: '#fa8c16',
  player: '#722ed1'
};

export interface NodeScore {
  node_id: string;
  node_type: NodeType;
  score: number;
  grade: string;
  metric_scores: Record<string, number>;
  issues: string[];
}

export interface QualityScore {
  stream_id: string;
  overall_score: number;
  grade: string;
  node_scores: Record<string, NodeScore>;
  timestamp: string;
  recommendations: string[];
}

export interface DiagnosticResult {
  stream_id: string;
  has_issue: boolean;
  root_cause_node?: Node;
  root_cause_metric?: string;
  root_cause_value?: number;
  threshold?: number;
  severity: string;
  suggestions: string[];
  affected_nodes: string[];
  analysis_path: string[];
  timestamp: string;
}

export interface ReportConfig {
  id?: string;
  name: string;
  stream_ids: string[];
  email_receivers: string[];
  cron_expression: string;
  format: string;
  enabled: boolean;
  last_sent_time?: string;
}

export const gradeColors: Record<string, string> = {
  '优秀': '#52c41a',
  '良好': '#1890ff',
  '中等': '#faad14',
  '及格': '#fa8c16',
  '较差': '#ff4d4f'
};
