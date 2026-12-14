import { SafetyCertificateOutlined } from '@ant-design/icons'
import { Alert, Button, Card, Checkbox, Form, Input, Modal, Popconfirm, Space, Switch, Table, Tag, Tooltip, Typography, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { useRevalidator } from 'react-router'

import { createRole, deleteRole, listPermissions, listRoles, updateRole } from '../api/roles'
import type { PermissionGroup, Role, RoleInput, RoleUpdate } from '../types/role'

type RoleForm = {
  code: string
  name: string
  description: string
  canAccessAdmin: boolean
}

export default function Roles() {
  const revalidator = useRevalidator()
  const [roles, setRoles] = useState<Role[]>([])
  const [groups, setGroups] = useState<PermissionGroup[]>([])
  const [loading, setLoading] = useState(true)
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const [editing, setEditing] = useState<Role | null>(null)
  const [selectedPermissions, setSelectedPermissions] = useState<string[]>([])
  const [form] = Form.useForm<RoleForm>()
  const canAccessAdmin = Form.useWatch('canAccessAdmin', form) ?? true

  const refresh = useCallback(async () => {
    setLoading(true)
    try {
      const [roleList, permGroups] = await Promise.all([listRoles(), listPermissions()])
      setRoles(roleList)
      setGroups(permGroups)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '角色数据加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { void refresh() }, [refresh])

  const allPermissionKeys = useMemo(
    () => groups.flatMap(group => group.items.map(item => item.key)),
    [groups],
  )

  const permissionNameMap = useMemo(() => {
    const map = new Map<string, string>()
    for (const group of groups) {
      for (const item of group.items) map.set(item.key, item.name)
    }
    return map
  }, [groups])

  function openModal(role?: Role) {
    setEditing(role ?? null)
    form.resetFields()
    if (role) {
      form.setFieldsValue({
        code: role.code,
        name: role.name,
        description: role.description,
        canAccessAdmin: role.canAccessAdmin,
      })
      setSelectedPermissions(role.code === 'super_admin' ? allPermissionKeys : role.permissions)
    } else {
      form.setFieldsValue({ code: '', name: '', description: '', canAccessAdmin: true })
      setSelectedPermissions([])
    }
    setOpen(true)
  }

  function toggleGroup(group: PermissionGroup, checked: boolean) {
    const keys = group.items.map(item => item.key)
    setSelectedPermissions(prev => {
      const set = new Set(prev)
      for (const key of keys) {
        if (checked) set.add(key)
        else set.delete(key)
      }
      return Array.from(set)
    })
  }

  function toggleItem(key: string, checked: boolean) {
    setSelectedPermissions(prev => {
      const set = new Set(prev)
      if (checked) set.add(key)
      else set.delete(key)
      return Array.from(set)
    })
  }

  async function save(values: RoleForm) {
    setSaving(true)
    const permissions = values.canAccessAdmin
      ? (editing?.code === 'super_admin' ? allPermissionKeys : selectedPermissions)
      : []
    try {
      if (editing) {
        const payload: RoleUpdate = {
          name: values.name,
          description: values.description ?? '',
          canAccessAdmin: values.canAccessAdmin,
          permissions,
        }
        await updateRole(editing.id, payload)
      } else {
        const payload: RoleInput = {
          code: values.code,
          name: values.name,
          description: values.description ?? '',
          canAccessAdmin: values.canAccessAdmin,
          permissions,
        }
        await createRole(payload)
      }
      setOpen(false)
      message.success('角色配置已保存')
      await refresh()
      revalidator.revalidate()
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '保存失败')
    } finally {
      setSaving(false)
    }
  }

  async function remove(role: Role) {
    try {
      await deleteRole(role.id)
      message.success('角色已删除')
      await refresh()
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '删除失败')
    }
  }

  const isSuperAdmin = editing?.code === 'super_admin'
  const isReader = editing?.code === 'reader'

  const columns: ColumnsType<Role> = [
    {
      title: '角色名称',
      dataIndex: 'name',
      width: 220,
      render: (_, role) => (
        <div>
          <Space size={6}>
            <strong>{role.name}</strong>
            {role.isSystem && <Tag color={role.code === 'super_admin' ? 'gold' : 'default'}>内置</Tag>}
          </Space>
          {role.description && <div className="role-desc">{role.description}</div>}
        </div>
      ),
    },
    {
      title: '标识',
      dataIndex: 'code',
      width: 140,
      render: (code: string) => <Typography.Text code>{code}</Typography.Text>,
    },
    {
      title: '后台访问',
      dataIndex: 'canAccessAdmin',
      width: 130,
      render: (allowed: boolean) => <Tag color={allowed ? 'blue' : 'default'}>{allowed ? '允许登录后台' : '仅限前台'}</Tag>,
    },
    {
      title: '菜单权限',
      dataIndex: 'permissions',
      render: (perms: string[], role) => {
        if (!role.canAccessAdmin) return <Typography.Text type="secondary">无后台权限</Typography.Text>
        if (role.code === 'super_admin') return <Tag color="gold">全部菜单权限（{allPermissionKeys.length} 项）</Tag>
        if (perms.length === 0) return <Typography.Text type="secondary">仅工作台与个人设置</Typography.Text>
        const labels = perms.map(key => permissionNameMap.get(key) ?? key)
        const visible = labels.slice(0, 4)
        const rest = labels.slice(4)
        return (
          <Space size={[4, 4]} wrap>
            {visible.map(label => <Tag key={label}>{label}</Tag>)}
            {rest.length > 0 && <Tooltip title={rest.join('、')}><Tag color="processing">+{rest.length}</Tag></Tooltip>}
          </Space>
        )
      },
    },
    {
      title: '用户数',
      dataIndex: 'userCount',
      width: 90,
      render: (count: number) => `${count} 人`,
    },
    {
      title: '操作',
      width: 170,
      render: (_, role) => {
        const deleteDisabled = role.isSystem || role.userCount > 0
        const deleteTip = role.isSystem
          ? '系统内置角色不可删除'
          : role.userCount > 0
            ? '仍有用户使用此角色，请先在用户管理中更换角色'
            : ''
        return (
          <Space>
            <Button size="small" type="link" onClick={() => openModal(role)}>配置权限</Button>
            {deleteDisabled ? (
              <Tooltip title={deleteTip}><Button danger disabled size="small" type="link">删除</Button></Tooltip>
            ) : (
              <Popconfirm title={`确认删除角色「${role.name}」？`} onConfirm={() => void remove(role)}>
                <Button danger size="small" type="link">删除</Button>
              </Popconfirm>
            )}
          </Space>
        )
      },
    },
  ]

  return (
    <section className="admin-page">
      <div className="admin-page-heading">
        <div>
          <Typography.Title level={2}>角色权限</Typography.Title>
          <Typography.Text type="secondary">创建管理角色并分配后台菜单权限，再去「用户管理」给账号绑定对应角色</Typography.Text>
        </div>
        <Button icon={<SafetyCertificateOutlined />} type="primary" onClick={() => openModal()}>新增角色</Button>
      </div>

      <Table columns={columns} dataSource={roles} loading={loading} pagination={false} rowKey="id" />

      <Modal destroyOnHidden footer={null} onCancel={() => setOpen(false)} open={open} title={editing ? `配置角色：${editing.name}` : '新增角色'} width={680}>
        <Form<RoleForm> form={form} layout="vertical" onFinish={values => void save(values)}>
          {!editing && (
            <Form.Item label="角色标识" name="code" rules={[{ required: true, message: '请输入角色标识' }, { pattern: /^[a-z0-9_]{2,64}$/, message: '2–64 位小写字母、数字或下划线' }, { validator: (_, val: string) => val?.trim().toLowerCase() === 'admin' ? Promise.reject(new Error('admin 为保留标识，请使用其他名称')) : Promise.resolve() }]} extra="创建后不可修改，例如：content_ops、reviewer">
              <Input autoComplete="off" maxLength={64} placeholder="例如 content_ops" />
            </Form.Item>
          )}
          <Form.Item label="角色名称" name="name" rules={[{ required: true, whitespace: true, message: '请输入角色名称' }, { max: 64 }]}>
            <Input maxLength={64} placeholder="例如 内容运营" />
          </Form.Item>
          <Form.Item label="角色说明" name="description" rules={[{ max: 255 }]}>
            <Input maxLength={255} placeholder="可选，简述此角色负责的范围" />
          </Form.Item>
          <Form.Item label="允许登录管理后台" name="canAccessAdmin" valuePropName="checked" extra={isSuperAdmin ? '超级管理员始终允许登录后台' : isReader ? '普通读者固定仅限前台登录' : '关闭后，该角色用户只能登录博客前台，无法进入管理后台'}>
            <Switch disabled={isSuperAdmin || isReader} />
          </Form.Item>

          {canAccessAdmin && (
            <div className="role-permissions-section">
              <div className="role-permissions-header">
                <Typography.Text strong>菜单权限（所有后台角色默认拥有「工作台」和「个人设置」）</Typography.Text>
                {!isSuperAdmin && (
                  <Space size="small">
                    <Button size="small" type="link" onClick={() => setSelectedPermissions(allPermissionKeys)}>全选</Button>
                    <Button size="small" type="link" onClick={() => setSelectedPermissions([])}>清空</Button>
                  </Space>
                )}
              </div>
              {isSuperAdmin && <Alert className="role-permissions-alert" message="超级管理员默认拥有全部菜单权限，不可裁剪。" showIcon type="info" />}
              <div className="role-permissions-grid">
                {groups.map(group => {
                  const groupKeys = group.items.map(item => item.key)
                  const selectedCount = groupKeys.filter(key => selectedPermissions.includes(key)).length
                  const allChecked = selectedCount === groupKeys.length && groupKeys.length > 0
                  const indeterminate = selectedCount > 0 && selectedCount < groupKeys.length
                  return (
                    <Card
                      key={group.key}
                      size="small"
                      title={(
                        <Checkbox
                          checked={allChecked}
                          disabled={isSuperAdmin}
                          indeterminate={indeterminate}
                          onChange={e => toggleGroup(group, e.target.checked)}
                        >
                          {group.name}
                        </Checkbox>
                      )}
                    >
                      <div className="role-permission-items">
                        {group.items.map(item => (
                          <Checkbox
                            key={item.key}
                            checked={selectedPermissions.includes(item.key)}
                            disabled={isSuperAdmin}
                            onChange={e => toggleItem(item.key, e.target.checked)}
                          >
                            {item.name}
                          </Checkbox>
                        ))}
                      </div>
                    </Card>
                  )
                })}
              </div>
            </div>
          )}

          <div className="role-modal-footer">
            <Button onClick={() => setOpen(false)}>取消</Button>
            <Button htmlType="submit" loading={saving} type="primary">保存配置</Button>
          </div>
        </Form>
      </Modal>
    </section>
  )
}
