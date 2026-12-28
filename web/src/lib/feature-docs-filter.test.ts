import assert from 'node:assert/strict'
import test from 'node:test'

import { FEATURE_CATEGORIES } from '../data/feature-docs.ts'
import { ALL_CATEGORIES, countByStatus, filterFeatureCategories } from './feature-docs-filter.ts'

test('filterFeatureCategories keeps every category when nothing is filtered', () => {
  const result = filterFeatureCategories(FEATURE_CATEGORIES, ALL_CATEGORIES, '')
  assert.equal(result.length, FEATURE_CATEGORIES.length)
})

test('filterFeatureCategories narrows to one category and searches case-insensitively', () => {
  const result = filterFeatureCategories(FEATURE_CATEGORIES, 'master', 'PEMATERI')
  assert.deepEqual(
    result.map((category) => category.id),
    ['master'],
  )
  assert.deepEqual(
    result[0].features.map((feature) => feature.title),
    ['Pemateri'],
  )
})

test('filterFeatureCategories drops categories without matches', () => {
  assert.deepEqual(filterFeatureCategories(FEATURE_CATEGORIES, ALL_CATEGORIES, 'zzz-kosong'), [])
})

test('countByStatus counts every feature exactly once', () => {
  const counts = countByStatus(FEATURE_CATEGORIES)
  const total = FEATURE_CATEGORIES.reduce((sum, category) => sum + category.features.length, 0)
  assert.equal(counts.Tersedia + counts['Backend siap'] + counts['CI siap'], total)
  assert.ok(counts['CI siap'] > 0)
})
