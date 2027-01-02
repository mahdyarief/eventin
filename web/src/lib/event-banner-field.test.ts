import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

const { EventBannerField } = await importApp<{
  EventBannerField: ComponentType<{ event: { id: string; banner_url: string } }>
}>('components/events/admin/EventBannerField.tsx', {
  '@tanstack/react-query': 'export const useMutation = () => ({ mutate() {} });',
  '@/lib/api/axios-error': "export const axiosErrorMessage = () => '';",
  '@/lib/api/queries/admin-events':
    'export const adminEventQueries = { uploadBanner() {}, deleteBanner() {} };',
  '@/lib/api/queries/organizer':
    "export const useOrganizer = () => ({ hero_url: '', hero_hidden: false });",
})

const previewOf = (bannerURL: string) =>
  renderToStaticMarkup(
    createElement(EventBannerField, { event: { id: '1', banner_url: bannerURL } }),
  ).match(/<img[^>]*>/)?.[0] ?? ''

test('the admin preview shows an uploaded poster whole', () => {
  assert.match(previewOf('/poster.jpg'), /src="\/poster\.jpg".*object-contain/)
  assert.doesNotMatch(previewOf('/poster.jpg'), /object-cover/)
})

test('the admin preview crops the site picture like the event page does', () => {
  assert.match(previewOf(''), /src="\/mosque\.webp".*object-cover/)
})
