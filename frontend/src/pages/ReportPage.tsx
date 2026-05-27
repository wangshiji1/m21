import React, { useState, useEffect } from 'react';
import {
  PageHeader,
  Button,
  Table,
  Space,
  Tag,
  Modal,
  Form,
  Input,
  Select,
  Switch,
  message,
  Popconfirm,
  Card
} from 'antd';
import {
  PlusOutlined,
  PlayCircleOutlined,
  EditOutlined,
  DeleteOutlined,
  MailOutlined
} from '@ant-design/icons';
import type { ReportConfig } from '../types';
import { reportApi, streamApi } from '../api';
import dayjs from 'dayjs';

const { Option } = Select;
const { TextArea } = Input;

const ReportPage: React.FC = () => {
  const [configs, setConfigs] = useState<ReportConfig[]>([]);
  const [streams, setStreams] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingConfig, setEditingConfig] = useState<ReportConfig | null>(null);
  const [form] = Form.useForm();

  useEffect(() => {
    loadConfigs();
    loadStreams();
  }, []);

  const loadConfigs = () => {
    setLoading(true);
    reportApi.getConfigs()
      .then(res => setConfigs(res.data.configs || []))
      .finally(() => setLoading(false));
  };

  const loadStreams = () => {
    streamApi.getStreams()
      .then(res => setStreams(res.data.streams || []));
  };

  const handleCreate = () => {
    setEditingConfig(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (config: ReportConfig) => {
    setEditingConfig(config);
    form.setFieldsValue({
      name: config.name,
      stream_ids: config.stream_ids,
      email_receivers: config.email_receivers?.join(', '),
      cron_expression: config.cron_expression,
      format: config.format,
      enabled: config.enabled
    });
    setModalVisible(true);
  };

  const handleDelete = (id: string) => {
    reportApi.deleteConfig(id)
      .then(() => {
        message.success('删除成功');
        loadConfigs();
      });
  };

  const handleExecute = (id: string) => {
    reportApi.executeReport(id)
      .then(() => {
        message.success('报表生成任务已启动，请稍后查看邮箱');
      });
  };

  const handleSubmit = (values: any) => {
    const config: ReportConfig = {
      ...editingConfig,
      name: values.name,
      stream_ids: values.stream_ids,
      email_receivers: values.email_receivers?.split(',').map((e: string) => e.trim()).filter(Boolean) || [],
      cron_expression: values.cron_expression,
      format: values.format,
      enabled: values.enabled
    };

    if (editingConfig?.id) {
      reportApi.updateConfig(editingConfig.id, config)
        .then(() => {
          message.success('更新成功');
          setModalVisible(false);
          loadConfigs();
        });
    } else {
      reportApi.createConfig(config)
        .then(() => {
          message.success('创建成功');
          setModalVisible(false);
          loadConfigs();
        });
    }
  };

  const columns = [
    {
      title: '报表名称',
      dataIndex: 'name',
      key: 'name',
      render: (text: string) => <b>{text}</b>
    },
    {
      title: '监控流',
      dataIndex: 'stream_ids',
      key: 'stream_ids',
      render: (ids: string[]) => (
        <Space wrap>
          {ids?.map(id => (
            <Tag key={id} color="blue">{id}</Tag>
          ))}
        </Space>
      )
    },
    {
      title: '收件人',
      dataIndex: 'email_receivers',
      key: 'email_receivers',
      render: (emails: string[]) => emails?.slice(0, 2).join(', ') + (emails?.length > 2 ? '...' : '')
    },
    {
      title: '执行频率',
      dataIndex: 'cron_expression',
      key: 'cron_expression',
      render: (cron: string) => {
        const labels: Record<string, string> = {
          '0 0 9 * * ?': '每天 09:00',
          '0 0 9 * * 1': '每周一 09:00',
          '0 0 9 1 * ?': '每月 1 日 09:00',
          '0 */30 * * * ?': '每 30 分钟',
          '0 0 * * * ?': '每小时'
        };
        return labels[cron] || cron;
      }
    },
    {
      title: '格式',
      dataIndex: 'format',
      key: 'format',
      render: (format: string) => format?.toUpperCase()
    },
    {
      title: '上次发送',
      dataIndex: 'last_sent_time',
      key: 'last_sent_time',
      render: (time: string) => time ? dayjs(time).format('MM-DD HH:mm') : '-'
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (enabled: boolean) => (
        <Tag color={enabled ? 'green' : 'default'}>
          {enabled ? '已启用' : '已禁用'}
        </Tag>
      )
    },
    {
      title: '操作',
      key: 'actions',
      fixed: 'right' as const,
      width: 180,
      render: (_: any, record: ReportConfig) => (
        <Space>
          <Button
            size="small"
            type="primary"
            icon={<PlayCircleOutlined />}
            onClick={() => handleExecute(record.id!)}
          >
            立即执行
          </Button>
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定删除此报表配置？"
            onConfirm={() => handleDelete(record.id!)}
          >
            <Button size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      )
    }
  ];

  return (
    <div style={{ padding: 24 }}>
      <Card>
        <PageHeader
          title="报表管理"
          subTitle="配置定时监控报表，自动推送至邮箱"
          extra={[
            <Button key="1" type="primary" icon={<PlusOutlined />} onClick={handleCreate}>
              新建报表
            </Button>
          ]}
        />

        <Table
          columns={columns}
          dataSource={configs}
          rowKey="id"
          loading={loading}
          pagination={{ pageSize: 10 }}
        />

        <Modal
          title={editingConfig ? '编辑报表' : '新建报表'}
          open={modalVisible}
          onCancel={() => setModalVisible(false)}
          footer={null}
          width={600}
        >
          <Form
            form={form}
            layout="vertical"
            onFinish={handleSubmit}
            initialValues={{
              enabled: true,
              format: 'csv',
              cron_expression: '0 0 9 * * ?'
            }}
          >
            <Form.Item
              label="报表名称"
              name="name"
              rules={[{ required: true, message: '请输入报表名称' }]}
            >
              <Input placeholder="例如：每日直播质量报告" />
            </Form.Item>

            <Form.Item
              label="监控流"
              name="stream_ids"
              rules={[{ required: true, message: '请选择要监控的流' }]}
            >
              <Select mode="multiple" placeholder="选择直播流">
                {streams.map(s => (
                  <Option key={s.id} value={s.id}>{s.name}</Option>
                ))}
              </Select>
            </Form.Item>

            <Form.Item
              label={
                <span>
                  <MailOutlined style={{ marginRight: 4 }} />
                  收件人邮箱
                </span>
              }
              name="email_receivers"
              rules={[{ required: true, message: '请输入收件人邮箱' }]}
              extra="多个邮箱用逗号分隔"
            >
              <TextArea
                rows={3}
                placeholder="例如：admin@example.com, user@example.com"
              />
            </Form.Item>

            <Form.Item
              label="执行频率"
              name="cron_expression"
              rules={[{ required: true, message: '请选择执行频率' }]}
            >
              <Select>
                <Option value="0 */30 * * * ?">每 30 分钟</Option>
                <Option value="0 0 * * * ?">每小时</Option>
                <Option value="0 0 9 * * ?">每天 09:00</Option>
                <Option value="0 0 9 * * 1">每周一 09:00</Option>
                <Option value="0 0 9 1 * ?">每月 1 日 09:00</Option>
              </Select>
            </Form.Item>

            <Form.Item label="导出格式" name="format">
              <Select>
                <Option value="csv">CSV</Option>
                <Option value="json">JSON</Option>
              </Select>
            </Form.Item>

            <Form.Item label="启用" name="enabled" valuePropName="checked">
              <Switch />
            </Form.Item>

            <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
              <Space>
                <Button onClick={() => setModalVisible(false)}>取消</Button>
                <Button type="primary" htmlType="submit">
                  {editingConfig ? '更新' : '创建'}
                </Button>
              </Space>
            </Form.Item>
          </Form>
        </Modal>
      </Card>
    </div>
  );
};

export default ReportPage;
