import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

const key = {
  id: '1',
  name: 'Agent Uji',
  key_prefix: 'evk_abc',
  scopes: ['events.view'],
  created_by_name: 'Panitia',
  created_at: '2027-01-01T00:00:00Z',
  last_used_at: '2027-01-02T03:04:00Z',
  expires_at: null,
  revoked_at: null,
}
const keys = [key, { ...key, id: '2', revoked_at: '2027-01-02T00:00:00Z' }]

const { APIKeysSection } = await importApp<{ APIKeysSection: ComponentType }>(
  'components/integrations/api-keys-section.tsx',
  {
    '@tanstack/react-query': `
      export const useQuery = () => ({ isSuccess: true, data: ${JSON.stringify(keys)} });
      export const useMutation = () => ({ isPending: false });
      export const useQueryClient = () => null;`,
    '@/lib/api/axios-error': 'export const axiosErrorMessage = () => "";',
    '@/lib/api/queries/access': 'export const accessKeys = {};',
    '@/lib/api/queries/api-key': 'export const apiKeyKeys = {}; export const apiKeyQueries = {};',
    './api-key-created-dialog': 'export const APIKeyCreatedDialog = () => null;',
    './api-key-form-dialog': 'export const APIKeyFormDialog = () => null;',
  },
)

const cellTexts = (html: string, tag: 'th' | 'td') =>
  [...html.matchAll(new RegExp(`<${tag}[ >].*?</${tag}>`, 'gs'))].map(([cell]) =>
    cell.replace(/<[^>]*>/g, ''),
  )

// The sticky Aksi column covers the far end of the table when it overflows, so the status
// must sit at the start, where it is readable without scrolling.
test('API key status sits next to the name, away from the sticky action column', () => {
  const html = renderToStaticMarkup(createElement(APIKeysSection))
  const headers = cellTexts(html, 'th')
  assert.deepEqual(headers.slice(0, 2), ['Nama', 'Status'])
  assert.equal(headers.at(-1), 'Aksi')

  const cells = cellTexts(html, 'td')
  const statuses = keys.map((_, row) => cells[row * headers.length + 1])
  assert.deepEqual(statuses, ['Aktif', 'Dicabut'])
})

// Table cells grow to their longest unbreakable text, which would push columns under Aksi.
test('API key name and last-used cells can wrap instead of widening the table', () => {
  const html = renderToStaticMarkup(createElement(APIKeysSection))
  const classes = [...html.matchAll(/<td[^>]* class="([^"]*)"/g)].map(([, value]) =>
    value.split(' '),
  )
  const lastUsed = cellTexts(html, 'th').indexOf('Terakhir dipakai')
  // break-words leaves the cell's minimum width unchanged; only wrap-anywhere shrinks it.
  assert.ok(classes[0].includes('wrap-anywhere'))
  assert.ok(!classes[lastUsed].includes('whitespace-nowrap'))
})
