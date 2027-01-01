import { isAxiosError } from 'axios'

import { throwAxiosError } from '../api/axios-error'
import { getQueryClient } from '../providers/react-query'
import { services } from '../api/services'
import { clearAuthTokens, setAuthTokens } from './token-storage'

interface SignInWithEmailParams {
  email: string
  password: string
}

/**
 * Authenticate against the Go API (VITE_API_URL) with email + password.
 * Authula answers without the `{data}` envelope: the tokens sit at the top
 * level, next to the user and session objects.
 */
export async function signInWithEmail({ email, password }: SignInWithEmailParams) {
  try {
    const res = await services.auth.signIn({ email, password })
    const payload = res?.data

    if (!payload?.access_token) {
      throw new Error('Server tidak mengirim token masuk. Coba lagi.')
    }

    getQueryClient().clear()
    setAuthTokens({
      accessToken: payload.access_token,
      refreshToken: payload.refresh_token,
      expiresIn: payload.expires_in,
    })

    return payload
  } catch (error) {
    throwAxiosError(error as Error)
  }
}

/**
 * Sign out: the API ends the session, then the stored tokens are dropped.
 * Best-effort — a session that is already gone still leaves the client signed out.
 */
export async function signOut() {
  try {
    await services.auth.signOut()
  } catch {
    // Ignore: there is no session left to end.
  } finally {
    clearAuthTokens()
    getQueryClient().clear()
  }
}

export async function signUpMember(body: { name: string; email: string; password: string }) {
  await services.auth.signUp({ ...body, callback_url: window.location.origin + '/sign-in' })
}

export class OAuthUnavailableError extends Error {
  constructor() {
    super('Masuk dengan Google belum tersedia')
    this.name = 'OAuthUnavailableError'
  }
}

/**
 * Start Authula's Google OAuth2 flow and redirect the browser to Google.
 */
export async function startGoogleSignIn() {
  const redirectTo = window.location.origin + '/sign-in?oauth=google'
  try {
    const res = await services.auth.googleAuthorize(redirectTo)
    const authUrl = res?.data?.auth_url
    if (!authUrl) {
      throw new OAuthUnavailableError()
    }
    const parsed = new URL(authUrl)
    if (parsed.protocol !== 'https:' && parsed.protocol !== 'http:') {
      throw new OAuthUnavailableError()
    }
    window.location.assign(parsed.toString())
  } catch (error) {
    if (error instanceof OAuthUnavailableError) throw error
    if (
      isAxiosError(error) &&
      error.response &&
      [400, 404, 405, 501].includes(error.response.status)
    ) {
      throw new OAuthUnavailableError()
    }
    throw error
  }
}

/**
 * Exchange an active Authula cookie session (e.g. after Google OAuth redirect)
 * for the bearer access/refresh token pair expected by the API client.
 */
export async function exchangeSessionForTokens() {
  try {
    const res = await services.auth.exchangeSessionToken()
    const payload = res?.data

    if (!payload?.access_token) {
      throw new Error('Server tidak mengirim token masuk. Coba lagi.')
    }

    getQueryClient().clear()
    setAuthTokens({
      accessToken: payload.access_token,
      refreshToken: payload.refresh_token,
      expiresIn: payload.expires_in,
    })

    return payload
  } catch (error) {
    throwAxiosError(error as Error)
  }
}
