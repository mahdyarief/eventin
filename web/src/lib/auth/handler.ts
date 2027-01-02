import { redirect } from '@tanstack/react-router'

import type { AuthSession } from '@/types/auth'

import { queries } from '../api/queries'
import { appRouteRedirectPath, authenticatedRedirectPath } from '../permissions'
import { getQueryClient } from '../providers/react-query'
import { getStoredAccessToken, getStoredRefreshToken } from './token-storage'

/**
 * Read the session issued by our own backend.
 *
 * Tokens live in cookies (see `token-storage.ts`). The user comes from the
 * shared profile query, so the route guard and the sidebar ask the API once.
 */
async function getBackendSession(): Promise<AuthSession | null> {
  const accessToken = getStoredAccessToken()
  const refreshToken = getStoredRefreshToken()

  // The access-token cookie expires with the token; a refresh token alone is
  // still a session, since the axios interceptor trades it on the first 401.
  if (!accessToken && !refreshToken) {
    return null
  }

  try {
    // The profile query returns the API envelope, like every other query.
    const profile = await getQueryClient().ensureQueryData(queries.auth.profile())
    // Read again: the request above may have rotated the tokens.
    const token = getStoredAccessToken() ?? ''

    return {
      user: profile.data,
      session: { token },
      data: {
        accessToken: token,
        refreshToken: getStoredRefreshToken() ?? undefined,
        provider: 'custom' as const,
      },
    }
  } catch {
    return null
  }
}

export async function requireSession(admin = false, pathname = '/'): Promise<AuthSession> {
  const session = await getBackendSession()
  if (!session) {
    throw redirect({ to: admin ? '/admin' : '/sign-in', replace: true })
  }
  const target = admin ? appRouteRedirectPath(session.user, pathname) : null
  if (target) {
    throw redirect({ to: target, replace: true })
  }
  if (!admin && session.user.is_superuser) {
    throw redirect({ to: '/dashboard', replace: true })
  }
  return session
}

export async function getSession(): Promise<AuthSession | null> {
  return getBackendSession()
}

export async function redirectIfAuthenticated(admin = false) {
  const session = await getBackendSession()
  if (!session) return
  throw redirect({ to: authenticatedRedirectPath(session.user, admin), replace: true })
}
