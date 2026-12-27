import { useQuery } from '@tanstack/react-query'
import { queries } from '@/lib/api/queries'
import { getStoredAccessToken, getStoredRefreshToken } from '@/lib/auth/token-storage'

export function usePublicUser() {
  const enabled = Boolean(getStoredAccessToken() || getStoredRefreshToken())
  const profile = useQuery({ ...queries.auth.profile(), enabled })
  return enabled ? profile.data?.data : undefined
}
