import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type {
  MaterialOpenResult,
  MemberSeriesDetail,
  MemberSeriesSummary,
  PublicSeriesDetail,
} from '../models/portal-series'

const publicBase = '/api/v1/public/series'
const memberBase = '/api/v1/me/series'

const publicPath = (slug: string) => `${publicBase}/${encodeURIComponent(slug)}`
const memberPersonPath = (seriesId: string, personRef: string) =>
  `${memberBase}/${encodeURIComponent(seriesId)}/people/${encodeURIComponent(personRef)}`

function filenameFromDisposition(header?: string): string {
  if (!header) return 'materi.pdf'
  const match = /filename\*?=(?:UTF-8''|")?([^";\r\n]+)"?/i.exec(header)
  if (!match?.[1]) return 'materi.pdf'
  try {
    return decodeURIComponent(match[1].trim())
  } catch {
    return match[1].trim()
  }
}

async function extractJsonUrl(data: Blob): Promise<string> {
  const text = await data.text()
  const parsed = JSON.parse(text) as { data?: { url?: string }; url?: string }
  const url = parsed?.data?.url ?? parsed?.url ?? ''
  if (!url) throw new Error('Tautan materi tidak tersedia.')
  return url
}

async function parseOpenResponse(
  data: Blob,
  headers: Record<string, unknown>,
): Promise<MaterialOpenResult> {
  const contentType = String(headers['content-type'] ?? data.type ?? '').toLowerCase()
  if (contentType.includes('application/json')) {
    return { kind: 'url', url: await extractJsonUrl(data) }
  }
  const disposition = headers['content-disposition'] as string | undefined
  return { kind: 'pdf', blob: data, filename: filenameFromDisposition(disposition) }
}

export const portalSeriesServices = {
  publicDetail: (slug: string) => api.get<ApiItemResponse<PublicSeriesDetail>>(publicPath(slug)),

  openPublicMaterial: async (slug: string, materialId: string): Promise<MaterialOpenResult> => {
    const res = await api.get<Blob>(
      `${publicPath(slug)}/materials/${encodeURIComponent(materialId)}/open`,
      { responseType: 'blob' },
    )
    return parseOpenResponse(res.data, res.headers as Record<string, unknown>)
  },

  memberList: () => api.get<ApiItemResponse<MemberSeriesSummary[]>>(memberBase),

  memberDetail: (seriesId: string, personRef: string) =>
    api.get<ApiItemResponse<MemberSeriesDetail>>(memberPersonPath(seriesId, personRef)),

  openMemberMaterial: async (
    seriesId: string,
    personRef: string,
    materialId: string,
  ): Promise<MaterialOpenResult> => {
    const res = await api.post<Blob>(
      `${memberPersonPath(seriesId, personRef)}/materials/${encodeURIComponent(materialId)}/open`,
      undefined,
      { responseType: 'blob' },
    )
    return parseOpenResponse(res.data, res.headers as Record<string, unknown>)
  },

  downloadCertificatePdf: (seriesId: string, personRef: string, certificateId: string) =>
    api.get<Blob>(
      `${memberPersonPath(seriesId, personRef)}/certificates/${encodeURIComponent(certificateId)}/pdf`,
      { responseType: 'blob' },
    ),
}
