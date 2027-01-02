/**
 * Permission keys issued by GET /api/v1/me. Mirrors the server catalog in
 * server/internal/lib/permission/catalog.go, which stays the source of truth.
 */
export const PERMISSIONS = {
  EVENTS_VIEW: 'events.view',
  EVENTS_CREATE: 'events.create',
  EVENTS_EDIT: 'events.edit',
  EVENTS_EDIT_PUBLISHED: 'events.edit_published',
  EVENTS_DELETE: 'events.delete',
  EVENTS_PUBLISH: 'events.publish',
  EVENTS_STAFF: 'events.staff',
  ATTENDEES_VIEW: 'attendees.view',
  ATTENDEES_EXPORT: 'attendees.export',
  ATTENDEES_MANAGE: 'attendees.manage',
  CHECKIN_SCAN: 'checkin.scan',
  CHECKIN_OVERRIDE: 'checkin.override',
  SERIES_MANAGE: 'series.manage',
  SERIES_CERT_ISSUE: 'series.cert_issue',
  MATERIALS_POLICY: 'materials.policy',
  MASTER_MANAGE: 'master.manage',
  COMMS_SEND: 'comms.send',
  COMMS_TEMPLATES: 'comms.templates',
  REPORTS_VIEW: 'reports.view',
  STOREFRONT_EDIT: 'storefront.edit',
  STOREFRONT_PUBLISH: 'storefront.publish',
  SETTINGS_MANAGE: 'settings.manage',
  USERS_VIEW: 'users.view',
  USERS_MANAGE: 'users.manage',
  ROLES_MANAGE: 'roles.manage',
  AUDIT_VIEW: 'audit.view',
} as const

export type Permission = (typeof PERMISSIONS)[keyof typeof PERMISSIONS]
