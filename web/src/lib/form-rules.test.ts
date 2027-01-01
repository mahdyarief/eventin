import assert from 'node:assert/strict'
import test from 'node:test'

import { numberLimits } from './form-rules.ts'

test('numberLimits exposes the limits the browser can check', () => {
  assert.deepEqual(numberLimits({ operator: 'between', number: 1, number_max: 120 }), {
    min: 1,
    max: 120,
  })
  assert.deepEqual(numberLimits({ operator: 'min', number: 17 }), { min: 17 })
  assert.deepEqual(numberLimits({ operator: 'max', number: 60 }), { max: 60 })
  assert.deepEqual(numberLimits({ operator: 'eq', value: 'yes' }), {})
  assert.deepEqual(numberLimits(null), {})
})
