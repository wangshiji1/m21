import { useEffect, useRef, useCallback } from 'react';
import type { WSMessage, MetricData, Alert } from '../types';
import { useAppStore } from '../store';

interface UseWebSocketOptions {
  url: string;
  onMessage?: (message: WSMessage) => void;
}

export const useWebSocket = ({ url, onMessage }: UseWebSocketOptions) => {
  const wsRef = useRef<WebSocket | null>(null);
  const { setLatestMetrics, addAlert } = useAppStore();

  const connect = useCallback(() => {
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log('WebSocket connected');
    };

    ws.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data);
        
        if (message.type === 'metrics') {
          const metrics = message.data as Record<string, MetricData[]>;
          setLatestMetrics(metrics);
        } else if (message.type === 'alert') {
          const alert = message.data as Alert;
          addAlert(alert);
        }

        onMessage?.(message);
      } catch (e) {
        console.error('Failed to parse WebSocket message:', e);
      }
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected, reconnecting...');
      setTimeout(connect, 3000);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };
  }, [url, onMessage, setLatestMetrics, addAlert]);

  useEffect(() => {
    connect();
    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [connect]);

  return wsRef;
};
