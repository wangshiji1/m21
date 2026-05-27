import axios from 'axios';
import type { Stream, Topology, MetricData, Alert, AlertRule, AggregatedMetric, QualityScore, DiagnosticResult, ReportConfig } from '../types';

const api = axios.create({
  baseURL: '/api',
  timeout: 10000
});

export const streamApi = {
  getStreams: () => api.get<{ streams: Stream[] }>('/streams'),
  getStream: (id: string) => api.get<{ stream: Stream }>(`/streams/${id}`),
  getTopology: (id: string) => api.get<{ topology: Topology }>(`/streams/${id}/topology`),
  getMetrics: (id: string) => api.get<{ metrics: MetricData[] }>(`/streams/${id}/metrics`),
  getLatestMetrics: (id: string, nodeId?: string) =>
    api.get<{ metrics?: MetricData[]; metric?: MetricData }>(`/streams/${id}/metrics/latest`, {
      params: { node_id: nodeId }
    }),
  getAggregated: (id: string, nodeId?: string) =>
    api.get<{ aggregated?: AggregatedMetric[]; aggregated?: AggregatedMetric }>(`/streams/${id}/aggregated`, {
      params: { node_id: nodeId }
    }),
  getAlerts: (id: string, limit?: number) =>
    api.get<{ alerts: Alert[] }>(`/streams/${id}/alerts`, { params: { limit } }),
  getQualityScore: (id: string) =>
    api.get<{ score: QualityScore }>(`/streams/${id}/quality-score`),
  getDiagnostic: (id: string) =>
    api.get<{ diagnostic: DiagnosticResult }>(`/streams/${id}/diagnostic`)
};

export const qualityApi = {
  getAllScores: () => api.get<{ scores: Record<string, QualityScore> }>('/quality-scores')
};

export const reportApi = {
  getConfigs: () => api.get<{ configs: ReportConfig[] }>('/reports'),
  createConfig: (config: ReportConfig) => api.post<{ config: ReportConfig }>('/reports', config),
  getConfig: (id: string) => api.get<{ config: ReportConfig }>(`/reports/${id}`),
  updateConfig: (id: string, config: ReportConfig) => api.put(`/reports/${id}`, config),
  deleteConfig: (id: string) => api.delete(`/reports/${id}`),
  executeReport: (id: string) => api.post(`/reports/${id}/execute`)
};

export const alertApi = {
  getAllAlerts: (limit?: number) =>
    api.get<{ alerts: Alert[] }>('/alerts', { params: { limit } }),
  resolveAlert: (id: string) => api.put(`/alerts/${id}/resolve`),
  getRules: () => api.get<{ rules: AlertRule[] }>('/alert-rules'),
  updateRule: (id: string, enabled: boolean) =>
    api.put(`/alert-rules/${id}`, { enabled })
};

export const metricsApi = {
  getHistory: (params: {
    stream_id: string;
    node_id?: string;
    start?: string;
    end?: string;
    aggregation?: string;
    raw?: boolean;
  }) => api.get('/metrics/history', { params })
};

export default api;
