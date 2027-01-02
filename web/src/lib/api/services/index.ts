import { memberServices } from './member'
import { organizer } from './organizer'
import { adminEvents } from './admin-events'
import { attendeesApi } from './attendees'
import { publicEvents } from './public-events'
import { authServices } from './auth'
import { categoryServices } from './category'
import { healthServices } from './health'
import { locationServices } from './location'
import { speakerServices } from './speaker'
import { seriesServices } from './series'
import { storefrontServices } from './storefront'
import { portalSeriesServices } from './portal-series'
import { emailService } from './email'
import { apiKeyServices } from './api-key'
import { eventMaterials } from './materials'
import { whatsappTemplateService } from './whatsapp'

export const services = {
  member: memberServices,
  organizer,
  adminEvents,
  attendees: attendeesApi,
  publicEvents,
  health: healthServices,
  auth: authServices,
  categories: categoryServices,
  speakers: speakerServices,
  locations: locationServices,
  series: seriesServices,
  storefront: storefrontServices,
  portalSeries: portalSeriesServices,
  email: emailService,
  apiKeys: apiKeyServices,
  materials: eventMaterials,
  whatsapp: whatsappTemplateService,
} as const
