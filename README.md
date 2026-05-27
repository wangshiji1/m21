# 直播全链路质量监控系统

基于 Go 微服务架构 + React 的直播全链路质量监控系统，实现对推流端、边缘节点、源站、播放端全链路的网络指标、码率、丢包、延迟等数据的实时采集、分析、告警和可视化展示。

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                     React 前端 (3000)                       │
│  ┌───────────┬─────────────┬──────────┬──────────────────┐  │
│  │ 链路拓扑图│ 实时指标面板│ 历史图表│  告警中心        │  │
│  └───────────┴─────────────┴──────────┴──────────────────┘  │
└─────────────────────────────┬───────────────────────────────┘
                              │
                              │ HTTP / WebSocket
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Go 后端 API (8080)                      │
│  ┌──────────┬──────────┬──────────┬──────────┐            │
│  │ 指标采集│ 数据聚合│ 告警判断│ 数据存储│            │
│  └──────────┴──────────┴──────────┴──────────┘            │
└─────────────────────────────┬───────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    InfluxDB 时序数据库                      │
└─────────────────────────────────────────────────────────────┘
```

## 核心功能模块

### 后端模块 (Go)

1. **指标采集模块** (`collector`)
   - 定时采集推流端、边缘节点、源站、播放端的网络指标
   - 采集参数：码率、丢包率、延迟、抖动、CPU、内存、网络流量
   - 支持多路直播流并行采集

2. **数据聚合模块** (`aggregator`)
   - 实时聚合滑动窗口内的指标数据
   - 计算平均值、最大值、最小值
   - 支持可配置的时间窗口

3. **告警判断模块** (`alerter`)
   - 基于规则的异常检测
   - 支持多维度阈值配置
   - 告警去重和抑制
   - 告警状态管理

4. **数据存储模块** (`storage`)
   - 基于 InfluxDB 的时序数据存储
   - 支持历史数据查询
   - 聚合查询优化

5. **API 服务模块** (`api`)
   - RESTful API 接口
   - WebSocket 实时推送
   - CORS 跨域支持

### 前端模块 (React)

1. **链路拓扑图** (`TopologyGraph`)
   - 基于 D3.js 的可交互拓扑图
   - 节点拖拽定位
   - 异常节点高亮标记
   - 节点点击选中

2. **实时指标面板** (`MetricPanel`)
   - 多节点指标卡片展示
   - 健康度评分
   - 实时数据刷新
   - 资源使用进度条

3. **历史趋势图表** (`HistoryChart`)
   - 基于 ECharts 的趋势图
   - 多指标切换
   - 时间范围选择
   - 数据聚合展示

4. **告警中心** (`AlertPanel`)
   - 实时告警列表
   - 告警级别分类
   - 告警处理操作
   - 未处理告警统计

## 快速开始

### 方式一：Docker Compose 启动（推荐）

```bash
# 克隆项目
git clone <repository-url>
cd m21

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 访问前端
http://localhost:3000
```

### 方式二：本地开发启动

#### 启动 InfluxDB
```bash
docker run -d -p 8086:8086 \
  --name influxdb \
  -e DOCKER_INFLUXDB_INIT_MODE=setup \
  -e DOCKER_INFLUXDB_INIT_USERNAME=admin \
  -e DOCKER_INFLUXDB_INIT_PASSWORD=admin123 \
  -e DOCKER_INFLUXDB_INIT_ORG=live-monitor \
  -e DOCKER_INFLUXDB_INIT_BUCKET=metrics \
  -e DOCKER_INFLUXDB_INIT_ADMIN_TOKEN=your-token \
  influxdb:2.7
```

#### 启动后端
```bash
cd backend

# 安装依赖
go mod tidy

# 运行服务
go run cmd/server/main.go
```

#### 启动前端
```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

## API 接口文档

### 直播流管理

- `GET /api/streams` - 获取所有直播流
- `GET /api/streams/:id` - 获取指定直播流详情
- `GET /api/streams/:id/topology` - 获取链路拓扑
- `GET /api/streams/:id/metrics` - 获取实时指标
- `GET /api/streams/:id/aggregated` - 获取聚合指标

### 告警管理

- `GET /api/alerts` - 获取所有告警
- `PUT /api/alerts/:id/resolve` - 标记告警已处理
- `GET /api/alert-rules` - 获取告警规则
- `PUT /api/alert-rules/:id` - 更新告警规则

### 历史数据

- `GET /api/metrics/history` - 查询历史指标数据

### WebSocket

- `ws://host/api/ws` - 实时数据推送通道
  - 消息类型: `metrics` (指标数据), `alert` (告警数据)

## 配置说明

### 后端配置 (backend/config/config.yaml)

```yaml
server:
  port: 8080                     # 服务端口
  mode: debug                    # 运行模式: debug/release

influxdb:
  addr: http://localhost:8086    # InfluxDB 地址
  token: your-token              # 访问令牌
  org: live-monitor              # 组织名称
  bucket: metrics                # 数据桶名称

collector:
  interval_seconds: 5            # 采集间隔（秒）
  streams:                       # 直播流配置
    - id: "stream_001"
      name: "主直播流"
      push_url: "rtmp://127.0.0.1:1935/live"
      edge_nodes:
        - id: "edge_001"
          name: "边缘节点1"
          ip: "192.168.1.101"
      origin:
        id: "origin_001"
        name: "源站1"
        ip: "10.0.0.1"
      players:
        - id: "player_001"
          name: "播放端1"
          ip: "172.16.0.50"

alert:
  enabled: true
  rules:
    - metric: "packet_loss"      # 监控指标: packet_loss/latency/bitrate/jitter
      threshold: 5.0              # 阈值
      operator: ">"               # 比较符: >, <, >=, <=, ==
      severity: "warning"         # 级别: critical/warning/info
```

## 技术栈

### 后端
- **Go 1.21** - 高性能编程语言
- **Gin** - Web 框架
- **InfluxDB Client** - 时序数据库客户端
- **Gorilla WebSocket** - WebSocket 支持
- **Viper** - 配置管理
- **Cron** - 定时任务

### 前端
- **React 18** - UI 框架
- **TypeScript** - 类型安全
- **Vite** - 构建工具
- **Ant Design** - UI 组件库
- **ECharts** - 图表库
- **D3.js** - 可视化库
- **Zustand** - 状态管理
- **Axios** - HTTP 客户端
- **Day.js** - 日期处理

## 监控指标说明

| 指标 | 说明 | 单位 | 推荐阈值 |
|------|------|------|----------|
| bitrate | 码率 | Kbps | > 200 |
| packet_loss | 丢包率 | % | < 5 |
| latency | 延迟 | ms | < 500 |
| jitter | 抖动 | ms | < 50 |
| cpu_usage | CPU 使用率 | % | < 80 |
| memory_usage | 内存使用率 | % | < 80 |

## 项目结构

```
m21/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   └── server/
│   │       └── main.go         # 主入口
│   ├── internal/
│   │   ├── collector/          # 指标采集模块
│   │   ├── aggregator/         # 数据聚合模块
│   │   ├── alerter/            # 告警判断模块
│   │   ├── storage/            # 数据存储模块
│   │   ├── api/                # API 服务模块
│   │   └── models/             # 数据模型
│   ├── config/                 # 配置文件
│   ├── pkg/
│   │   └── utils/              # 工具函数
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── frontend/                   # React 前端
│   ├── src/
│   │   ├── components/         # 组件
│   │   ├── pages/              # 页面
│   │   ├── api/                # API 接口
│   │   ├── store/              # 状态管理
│   │   ├── hooks/              # 自定义 Hooks
│   │   ├── types/              # 类型定义
│   │   ├── utils/              # 工具函数
│   │   └── main.tsx            # 入口文件
│   ├── package.json
│   ├── vite.config.ts
│   └── Dockerfile
├── docker-compose.yml          # Docker 编排
└── README.md                   # 项目文档
```

## 扩展建议

1. **真实数据接入**：当前采集模块为模拟数据，可接入真实的流媒体服务器 API (SRS, Ant Media Server 等)
2. **告警通知**：扩展告警模块，支持邮件、钉钉、企业微信、短信等通知方式
3. **权限管理**：添加用户认证和权限控制
4. **多租户支持**：支持多组织、多项目的数据隔离
5. **智能分析**：集成机器学习模型进行异常预测和根因分析

## License

MIT
