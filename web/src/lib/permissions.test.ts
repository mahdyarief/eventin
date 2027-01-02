import assert from 'node:assert/strict'
import test from 'node:test'

import {
  appRouteRedirectPath,
  authenticatedRedirectPath,
  canAccessAdmin,
  canOpenSettingsMenu,
  hasAnyPermission,
  hasPermission,
  isStorefrontOnlyUser,
  settingsSectionsFor,
  STOREFRONT_ONLY_NAV_URLS,
} from './permissions.ts'

const editor = { is_superuser: false, permissions: ['events.view', 'master.manage'] }
const superUser = { is_superuser: true, can_manage: true, permissions: [] }
const eventManager = { is_superuser: false, can_manage: true, permissions: ['events.view'] }
const eventAndStorefront = {
  is_superuser: false,
  can_manage: true,
  permissions: ['events.view', 'storefront.edit'],
}
const storefrontEditOnly = {
  is_superuser: false,
  can_manage: false,
  permissions: ['storefront.edit'],
}
const storefrontPublishOnly = {
  is_superuser: false,
  can_manage: false,
  permissions: ['storefront.publish'],
}
const storefrontBoth = {
  is_superuser: false,
  can_manage: false,
  permissions: ['storefront.edit', 'storefront.publish'],
}
const plainUser = { is_superuser: false, can_manage: false, permissions: [] }
const masterOnlyNoEvents = {
  is_superuser: false,
  can_manage: false,
  permissions: ['master.manage'],
}

test('hasPermission reads the permission list', () => {
  assert.equal(hasPermission(editor, 'master.manage'), true)
  assert.equal(hasPermission(editor, 'users.view'), false)
})

test('hasPermission lets super users bypass the list', () => {
  assert.equal(hasPermission(superUser, 'users.manage'), true)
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

test('isStorefrontOnlyUser separates storefront-only from event managers and plain users', () => {
  assert.equal(isStorefrontOnlyUser(storefrontEditOnly), true)
  assert.equal(isStorefrontOnlyUser(storefrontPublishOnly), true)
  assert.equal(isStorefrontOnlyUser(storefrontBoth), true)

  assert.equal(isStorefrontOnlyUser(superUser), false)
  assert.equal(isStorefrontOnlyUser(eventManager), false)
  assert.equal(isStorefrontOnlyUser(eventAndStorefront), false)
  assert.equal(isStorefrontOnlyUser(plainUser), false)
  assert.equal(isStorefrontOnlyUser(masterOnlyNoEvents), false)
  assert.equal(isStorefrontOnlyUser(null), false)
})

test('canAccessAdmin allows event managers and any storefront permission only', () => {
  assert.equal(canAccessAdmin(superUser), true)
  assert.equal(canAccessAdmin(eventManager), true)
  assert.equal(canAccessAdmin(storefrontEditOnly), true)
  assert.equal(canAccessAdmin(storefrontPublishOnly), true)
  assert.equal(canAccessAdmin(storefrontBoth), true)
  assert.equal(canAccessAdmin(plainUser), false)
  assert.equal(canAccessAdmin(masterOnlyNoEvents), false)
  assert.equal(canAccessAdmin(null), false)
})

test('authenticatedRedirectPath handles all three account types', () => {
  // Event managers and super users
  assert.equal(authenticatedRedirectPath(superUser, true), '/dashboard')
  assert.equal(authenticatedRedirectPath(superUser, false), '/dashboard')
  assert.equal(authenticatedRedirectPath(eventManager, true), '/dashboard')
  assert.equal(authenticatedRedirectPath(eventAndStorefront, true), '/dashboard')
  assert.equal(authenticatedRedirectPath(eventManager, false), '/member')

  // Storefront-only accounts
  assert.equal(authenticatedRedirectPath(storefrontEditOnly, true), '/settings')
  assert.equal(authenticatedRedirectPath(storefrontPublishOnly, true), '/settings')
  assert.equal(authenticatedRedirectPath(storefrontBoth, true), '/settings')
  assert.equal(authenticatedRedirectPath(storefrontBoth, false), '/member')

  // Plain accounts (no storefront, no event access)
  assert.equal(authenticatedRedirectPath(plainUser, true), '/member')
  assert.equal(authenticatedRedirectPath(plainUser, false), '/member')
  assert.equal(authenticatedRedirectPath(masterOnlyNoEvents, true), '/member')
  assert.equal(authenticatedRedirectPath(null, true), '/member')
})

test('appRouteRedirectPath restricts storefront-only accounts strictly to /settings', () => {
  const blockedRoutes = [
    '/dashboard',
    '/master/categories',
    '/master/locations',
    '/master/speakers',
    '/series',
    '/series/123',
    '/attendees',
    '/events/new',
    '/events/123',
    '/email-history',
    '/system/access',
    '/system/docs',
  ]

  // 1. Storefront-only: allowed on /settings only, redirected to /settings everywhere else.
  for (const sfUser of [storefrontEditOnly, storefrontPublishOnly, storefrontBoth]) {
    assert.equal(appRouteRedirectPath(sfUser, '/settings'), null)
    assert.equal(appRouteRedirectPath(sfUser, '/settings/'), null)
    for (const path of blockedRoutes) {
      assert.equal(
        appRouteRedirectPath(sfUser, path),
        '/settings',
        `expected ${path} to redirect storefront-only user to /settings`,
      )
    }
  }

  // 2. Event managers / super users: allowed everywhere in /(app), unchanged behavior.
  for (const manager of [superUser, eventManager, eventAndStorefront]) {
    assert.equal(appRouteRedirectPath(manager, '/settings'), null)
    for (const path of blockedRoutes) {
      assert.equal(appRouteRedirectPath(manager, path), null)
    }
  }

  // 3. Plain accounts: redirected to /member everywhere in /(app), unchanged behavior.
  for (const plain of [plainUser, masterOnlyNoEvents, null]) {
    assert.equal(appRouteRedirectPath(plain, '/settings'), '/member')
    for (const path of blockedRoutes) {
      assert.equal(appRouteRedirectPath(plain, path), '/member')
    }
  }
})

test('canOpenSettingsMenu and STOREFRONT_ONLY_NAV_URLS limit sidebar exposure', () => {
  assert.equal(canOpenSettingsMenu({ is_superuser: false, permissions: ['settings.manage'] }), true)
  assert.equal(canOpenSettingsMenu(storefrontEditOnly), true)
  assert.equal(canOpenSettingsMenu(storefrontPublishOnly), true)
  assert.equal(canOpenSettingsMenu(eventManager), false)
  assert.equal(canOpenSettingsMenu(superUser), true)
  assert.deepEqual([...STOREFRONT_ONLY_NAV_URLS].sort(), ['/', '/settings'])
})

test('settingsSectionsFor prevents exposing non-storefront sections without settings.manage', () => {
  assert.deepEqual(settingsSectionsFor(storefrontEditOnly), {
    manageSettings: false,
    storefrontEdit: true,
    storefrontPublish: false,
  })
  assert.deepEqual(settingsSectionsFor(storefrontPublishOnly), {
    manageSettings: false,
    storefrontEdit: false,
    storefrontPublish: true,
  })
  assert.deepEqual(settingsSectionsFor(storefrontBoth), {
    manageSettings: false,
    storefrontEdit: true,
    storefrontPublish: true,
  })
  assert.deepEqual(settingsSectionsFor(superUser), {
    manageSettings: true,
    storefrontEdit: true,
    storefrontPublish: true,
  })
  assert.deepEqual(settingsSectionsFor(plainUser), {
    manageSettings: false,
    storefrontEdit: false,
    storefrontPublish: false,
  })
})
