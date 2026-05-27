import React, { useState } from 'react';
import ReactECharts from 'echarts-for-react';
import { Card, Select, DatePicker, Space, Tag, Alert } from 'antd';
import { InfoCircleOutlined } from '@ant-design/icons';
import type { Dayjs } from 'dayjs';
import dayjs from 'dayjs';

const { RangePicker } = DatePicker;

interface HistoryChartProps {
  data: any[];
  loading?: boolean;
  aggregation?: string;
  error?: string;
  onTimeRangeChange?: (start: string, end: string) => void;
}

const HistoryChart: React.FC<HistoryChartProps> = ({
  data,
  loading,
  aggregation = 'auto',
  error,
  onTimeRangeChange
}) => {
  const [metricType, setMetricType] = useState<string>('bitrate');

  const metrics = [
    { value: 'bitrate', label: '码率 (Kbps)', color: '#1890ff' },
    { value: 'packet_loss', label: '丢包率 (%)', color: '#ff4d4f' },
    { value: 'latency', label: '延迟 (ms)', color: '#722ed1' },
    { value: 'jitter', label: '抖动 (ms)', color: '#fa8c16' }
  ];

  const aggregationLabels: Record<string, string> = {
    '1m': '1分钟',
    '5m': '5分钟',
    '15m': '15分钟',
    '1h': '1小时',
    '6h': '6小时',
    '1d': '1天'
  };

  const getChartOption = () => {
    const metric = metrics.find(m => m.value === metricType);
    const times = data.map(d => {
      if (aggregation === '1d' || aggregation === '6h') {
        return dayjs(d.time).format('MM-DD HH:mm');
      } else if (aggregation === '1h') {
        return dayjs(d.time).format('HH:mm');
      }
      return dayjs(d.time).format('HH:mm:ss');
    });
    const values = data.map(d => d[metricType]);

    return {
      tooltip: {
        trigger: 'axis',
        backgroundColor: 'rgba(255, 255, 255, 0.95)',
        borderColor: '#ddd',
        borderWidth: 1,
        textStyle: { color: '#333' }
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      dataZoom: [
        {
          type: 'inside',
          start: 0,
          end: 100
        },
        {
          type: 'slider',
          start: 0,
          end: 100,
          height: 20,
          bottom: 10
        }
      ],
      xAxis: {
        type: 'category',
        data: times,
        boundaryGap: false,
        axisLine: { lineStyle: { color: '#ddd' } },
        axisLabel: {
          color: '#666',
          rotate: data.length > 20 ? 30 : 0
        }
      },
      yAxis: {
        type: 'value',
        axisLine: { lineStyle: { color: '#ddd' } },
        axisLabel: { color: '#666' },
        splitLine: { lineStyle: { color: '#f0f0f0' } }
      },
      series: [
        {
          name: metric?.label,
          type: 'line',
          smooth: true,
          symbol: data.length < 50 ? 'circle' : 'none',
          symbolSize: 4,
          data: values,
          lineStyle: { color: metric?.color, width: 2 },
          areaStyle: {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: metric?.color + '40' },
                { offset: 1, color: metric?.color + '05' }
              ]
            }
          },
          markLine: metricType === 'packet_loss' ? {
            silent: true,
            data: [{
              yAxis: 5,
              lineStyle: { color: '#ff4d4f', type: 'dashed' },
              label: { formatter: '告警阈值', color: '#ff4d4f' }
            }]
          } : undefined
        }
      ]
    };
  };

  const handleTimeChange = (dates: [Dayjs, Dayjs] | null) => {
    if (dates && dates[0] && dates[1]) {
      const duration = dates[1].diff(dates[0], 'hour');
      if (duration > 24 * 30) {
        return;
      }
      onTimeRangeChange?.(dates[0].toISOString(), dates[1].toISOString());
    }
  };

  const quickRanges = [
    { label: '最近15分钟', hours: 0.25 },
    { label: '最近1小时', hours: 1 },
    { label: '最近6小时', hours: 6 },
    { label: '最近24小时', hours: 24 },
    { label: '最近7天', hours: 24 * 7 }
  ];

  return (
    <Card
      loading={loading}
      title={
        <Space>
          <span>历史趋势</span>
          {aggregation && (
            <Tag color="blue">
              聚合级别: {aggregationLabels[aggregation] || aggregation}
            </Tag>
          )}
          {data.length > 0 && (
            <Tag color="green">
              数据点: {data.length}
            </Tag>
          )}
        </Space>
      }
      extra={
        <Space wrap>
          {quickRanges.map(range => (
            <a
              key={range.label}
              onClick={() => {
                const end = dayjs();
                const start = end.subtract(range.hours, 'hour');
                onTimeRangeChange?.(start.toISOString(), end.toISOString());
              }}
            >
              {range.label}
            </a>
          ))}
          <RangePicker
            showTime
            defaultValue={[dayjs().subtract(1, 'hour'), dayjs()]}
            onChange={handleTimeChange as any}
            allowClear={false}
          />
          <Select
            value={metricType}
            onChange={setMetricType}
            style={{ width: 140 }}
            options={metrics}
          />
        </Space>
      }
    >
      {error && (
        <Alert
          message="查询失败"
          description={error}
          type="error"
          showIcon
          style={{ marginBottom: 16 }}
        />
      )}
      <div style={{ height: 380 }}>
        {data.length > 0 ? (
          <ReactECharts
            option={getChartOption()}
            style={{ height: '100%' }}
            opts={{ renderer: 'canvas' }}
          />
        ) : (
          <div style={{
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            height: '100%',
            color: '#999',
            gap: 12
          }}>
            <InfoCircleOutlined style={{ fontSize: 48, color: '#d9d9d9' }} />
            <div>暂无数据，请选择时间范围</div>
            <div style={{ fontSize: 12, color: '#bfbfbf' }}>
              支持查询最近30天内的数据
            </div>
          </div>
        )}
      </div>
    </Card>
  );
};

export default HistoryChart;
