import { create } from 'zustand';
import type { Stream, MetricData, Alert } from '../types';

interface AppState {
  streams: Stream[];
  currentStreamId: string;
  latestMetrics: Record<string, MetricData[]>;
  recentAlerts: Alert[];
  setStreams: (streams: Stream[]) => void;
  setCurrentStreamId: (id: string) => void;
  setLatestMetrics: (metrics: Record<string, MetricData[]>) => void;
  addAlert: (alert: Alert) => void;
  setRecentAlerts: (alerts: Alert[]) => void;
}

export const useAppStore = create<AppState>((set) => ({
  streams: [],
  currentStreamId: '',
  latestMetrics: {},
  recentAlerts: [],
  setStreams: (streams) => set({ streams }),
  setCurrentStreamId: (id) => set({ currentStreamId: id }),
  setLatestMetrics: (metrics) => set({ latestMetrics: metrics }),
  addAlert: (alert) =>
    set((state) => ({
      recentAlerts: [alert, ...state.recentAlerts].slice(0, 100)
    })),
  setRecentAlerts: (alerts) => set({ recentAlerts: alerts })
}));
