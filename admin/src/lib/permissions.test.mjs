import assert from 'node:assert/strict'
import test from 'node:test'

import { hasPermission, PERMISSIONS } from './permissions.ts'

test('super admin always has every permission', () => {
  const superAdmin = {
    id: 1,
    username: 'admin',
    displayName: 'Admin',
    role: 'super_admin',
    roleId: 1,
    roleName: '超级管理员',
    isSuperAdmin: true,
    permissions: [],
  }
  assert.equal(hasPermission(superAdmin, PERMISSIONS.ROLES), true)
  assert.equal(hasPermission(superAdmin, PERMISSIONS.POSTS, PERMISSIONS.SETTINGS), true)
})

test('custom role checks granted menu permissions accurately', () => {
  const editor = {
    id: 2,
    username: 'editor',
    displayName: 'Editor',
    role: 'editor',
    roleId: 2,
    roleName: '内容编辑',
    isSuperAdmin: false,
    permissions: [PERMISSIONS.POSTS, PERMISSIONS.MEDIA],
  }
  assert.equal(hasPermission(editor, PERMISSIONS.POSTS), true)
  assert.equal(hasPermission(editor, PERMISSIONS.ROLES, PERMISSIONS.POSTS), true)
  assert.equal(hasPermission(editor, PERMISSIONS.ROLES), false)
  assert.equal(hasPermission(editor, PERMISSIONS.USERS), false)
  assert.equal(hasPermission(null, PERMISSIONS.POSTS), false)
})
