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
} as const
