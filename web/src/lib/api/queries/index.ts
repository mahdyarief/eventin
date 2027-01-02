import { memberQueries } from './member'
import { organizerQueries } from './organizer'
import { adminEventQueries } from './admin-events'
import { attendeeQueries } from './attendees'
import { publicEventQueries } from './public-events'
import { authQueries } from './auth'
import { categoryQueries } from './category'
import { healthQueries } from './health'
import { locationQueries } from './location'
import { speakerQueries } from './speaker'
import { seriesQueries } from './series'
import { storefrontQueries } from './storefront'
import { portalSeriesQueries } from './portal-series'
import { emailQueries } from './email'
import { apiKeyQueries } from './api-key'
import { materialQueries } from './materials'
import { whatsappTemplateQueries } from './whatsapp'

export const queries = {
  member: memberQueries,
  organizer: organizerQueries,
  adminEvents: adminEventQueries,
  attendees: attendeeQueries,
  publicEvents: publicEventQueries,
  health: healthQueries,
  auth: authQueries,
  categories: categoryQueries,
  speakers: speakerQueries,
  locations: locationQueries,
  series: seriesQueries,
  storefront: storefrontQueries,
  portalSeries: portalSeriesQueries,
  email: emailQueries,
  apiKeys: apiKeyQueries,
  materials: materialQueries,
  whatsapp: whatsappTemplateQueries,
} as const
