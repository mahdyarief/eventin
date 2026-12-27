/** GET /health — liveness plus a real database ping, wrapped in the eventin envelope. */
export type Health = {
  status: 'ok' | 'unavailable'
}
