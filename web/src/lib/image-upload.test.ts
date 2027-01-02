import assert from 'node:assert/strict'
import test from 'node:test'

import { imageFileError } from './image-upload.ts'

test('imageFileError accepts supported images up to the limit', () => {
  for (const type of ['image/jpeg', 'image/png', 'image/webp']) {
    assert.equal(imageFileError({ type, size: 2 * 1024 * 1024 }, 2, 'logo'), '')
  }
})

test('imageFileError rejects SVG and oversized files', () => {
  assert.match(
    imageFileError({ type: 'image/svg+xml', size: 10 }, 2, 'logo'),
    /JPG, PNG, atau WebP/,
  )
  assert.equal(
    imageFileError({ type: 'image/png', size: 2 * 1024 * 1024 + 1 }, 2, 'logo'),
    'Ukuran logo maksimal 2 MB.',
  )
})
