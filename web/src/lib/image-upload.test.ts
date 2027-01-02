import assert from 'node:assert/strict'
import test from 'node:test'

import { BANNER_RULE, imageFileError, SITE_IMAGE_RULE } from './image-upload.ts'

const MIB = 1024 * 1024

test('imageFileError accepts supported images up to the limit', () => {
  for (const type of ['image/jpeg', 'image/png']) {
    assert.equal(imageFileError({ type, size: 2 * MIB }, SITE_IMAGE_RULE), '')
  }
  assert.equal(imageFileError({ type: 'image/webp', size: 3 * MIB }, BANNER_RULE), '')
})

test('imageFileError rejects SVG, WebP site images, and oversized files', () => {
  assert.match(imageFileError({ type: 'image/svg+xml', size: 10 }, BANNER_RULE), /atau WebP/)
  assert.equal(
    imageFileError({ type: 'image/webp', size: 10 }, SITE_IMAGE_RULE),
    'Format gambar harus JPG atau PNG.',
  )
  assert.equal(
    imageFileError({ type: 'image/png', size: 2 * MIB + 1 }, SITE_IMAGE_RULE),
    'Ukuran gambar maksimal 2 MB.',
  )
})
