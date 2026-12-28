import assert from 'node:assert/strict'
import test from 'node:test'

import {
  createMonitorPollState,
  isMonitorDataStale,
  nextMonitorPollState,
} from './monitor-stale.ts'

test('marks monitor data stale after 2 consecutive polling failures and resets on success', () => {
  let state = createMonitorPollState('evt-1')
  assert.equal(isMonitorDataStale(state), false)

  // Initial successful load at t=100
  state = nextMonitorPollState(state, 'evt-1', 100, 0)
  assert.equal(state.consecutiveFailures, 0)
  assert.equal(isMonitorDataStale(state), false)

  // First failed poll at t=200 (still not stale)
  state = nextMonitorPollState(state, 'evt-1', 100, 200)
  assert.equal(state.consecutiveFailures, 1)
  assert.equal(isMonitorDataStale(state), false)

  // Duplicate render with same errorUpdatedAt does not double-count
  state = nextMonitorPollState(state, 'evt-1', 100, 200)
  assert.equal(state.consecutiveFailures, 1)
  assert.equal(isMonitorDataStale(state), false)

  // Second consecutive failed poll at t=300 -> stale
  state = nextMonitorPollState(state, 'evt-1', 100, 300)
  assert.equal(state.consecutiveFailures, 2)
  assert.equal(isMonitorDataStale(state), true)

  // Subsequent successful poll at t=400 resets stale indicator
  state = nextMonitorPollState(state, 'evt-1', 400, 300)
  assert.equal(state.consecutiveFailures, 0)
  assert.equal(isMonitorDataStale(state), false)
})

test('resets failure count when switching events', () => {
  let state = createMonitorPollState('evt-1')
  state = nextMonitorPollState(state, 'evt-1', 0, 100)
  state = nextMonitorPollState(state, 'evt-1', 0, 200)
  assert.equal(isMonitorDataStale(state), true)

  state = nextMonitorPollState(state, 'evt-2', 0, 0)
  assert.equal(state.eventId, 'evt-2')
  assert.equal(state.consecutiveFailures, 0)
  assert.equal(isMonitorDataStale(state), false)
})
