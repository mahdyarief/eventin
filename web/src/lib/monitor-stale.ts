export const MONITOR_STALE_FAILURE_THRESHOLD = 2

export type MonitorPollState = {
  eventId: string
  consecutiveFailures: number
  lastErrorAt: number
  lastSuccessAt: number
}

export function createMonitorPollState(eventId: string): MonitorPollState {
  return {
    eventId,
    consecutiveFailures: 0,
    lastErrorAt: 0,
    lastSuccessAt: 0,
  }
}

export function nextMonitorPollState(
  prev: MonitorPollState,
  eventId: string,
  dataUpdatedAt: number,
  errorUpdatedAt: number,
): MonitorPollState {
  const base = prev.eventId === eventId ? prev : createMonitorPollState(eventId)

  const hasNewSuccess = dataUpdatedAt > base.lastSuccessAt && dataUpdatedAt >= errorUpdatedAt
  if (hasNewSuccess) {
    return {
      eventId,
      consecutiveFailures: 0,
      lastErrorAt: Math.max(base.lastErrorAt, errorUpdatedAt),
      lastSuccessAt: dataUpdatedAt,
    }
  }

  const hasNewError = errorUpdatedAt > base.lastErrorAt
  if (hasNewError) {
    return {
      eventId,
      consecutiveFailures: base.consecutiveFailures + 1,
      lastErrorAt: errorUpdatedAt,
      lastSuccessAt: base.lastSuccessAt,
    }
  }

  return base
}

export function isMonitorDataStale(state: MonitorPollState): boolean {
  return state.consecutiveFailures >= MONITOR_STALE_FAILURE_THRESHOLD
}
