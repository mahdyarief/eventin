import assert from 'node:assert/strict'
import test from 'node:test'

import {
  canAccessAdmin,
  canOpenSettingsMenu,
  hasAnyPermission,
  hasPermission,
} from './permissions.ts'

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

test('canAccessAdmin allows event managers and any storefront permission only', () => {
  assert.equal(canAccessAdmin({ is_superuser: false, can_manage: true, permissions: [] }), true)
  assert.equal(
    canAccessAdmin({ is_superuser: false, can_manage: false, permissions: ['storefront.edit'] }),
    true,
  )
  assert.equal(
    canAccessAdmin({ is_superuser: false, can_manage: false, permissions: ['storefront.publish'] }),
    true,
  )
  assert.equal(
    canAccessAdmin({ is_superuser: false, can_manage: false, permissions: ['events.view'] }),
    false,
  )
  assert.equal(canAccessAdmin({ is_superuser: false, can_manage: false, permissions: [] }), false)
  assert.equal(canAccessAdmin(null), false)
})

test('canOpenSettingsMenu includes settings.manage and any storefront permission', () => {
  assert.equal(canOpenSettingsMenu({ is_superuser: false, permissions: ['settings.manage'] }), true)
  assert.equal(canOpenSettingsMenu({ is_superuser: false, permissions: ['storefront.edit'] }), true)
  assert.equal(
    canOpenSettingsMenu({ is_superuser: false, permissions: ['storefront.publish'] }),
    true,
  )
  assert.equal(canOpenSettingsMenu({ is_superuser: false, permissions: ['events.view'] }), false)
  assert.equal(canOpenSettingsMenu({ is_superuser: true, permissions: [] }), true)
})
