import assert from 'node:assert/strict'
import test from 'node:test'

import { formatPrice } from './price.ts'

test('formats rupiah the Indonesian way and shows zero or missing as free', () => {
  assert.equal(formatPrice(50000), 'Rp50.000')
  assert.equal(formatPrice(1250000), 'Rp1.250.000')
  assert.equal(formatPrice(0), 'Gratis')
  assert.equal(formatPrice(undefined), 'Gratis')
})
