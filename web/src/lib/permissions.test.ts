import assert from 'node:assert/strict'
import test from 'node:test'

import { hasAnyPermission, hasPermission } from './permissions.ts'

const editor = { is_superuser: false, permissions: ['events.view', 'master.manage'] }

test('hasPermission reads the permission list', () => {
  assert.equal(hasPermission(editor, 'master.manage'), true)
  assert.equal(hasPermission(editor, 'users.view'), false)
})

test('hasPermission lets super users bypass the list', () => {
  assert.equal(hasPermission({ is_superuser: true, permissions: [] }, 'users.manage'), true)
})

test('hasPermission denies a missing user or permission list', () => {
  assert.equal(hasPermission(undefined, 'events.view'), false)
  assert.equal(hasPermission(null, 'events.view'), false)
  assert.equal(
    hasPermission({ is_superuser: false } as unknown as typeof editor, 'events.view'),
    false,
  )
})

test('hasAnyPermission needs one match', () => {
  assert.equal(hasAnyPermission(editor, ['users.view', 'events.view']), true)
  assert.equal(hasAnyPermission(editor, ['users.view', 'audit.view']), false)
  assert.equal(hasAnyPermission(editor, []), false)
})
