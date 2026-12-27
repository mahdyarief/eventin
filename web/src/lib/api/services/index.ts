import { memberServices } from './member'
import { organizer } from './organizer'
import { adminEvents } from './admin-events'
import { publicEvents } from './public-events'
import { authServices } from './auth'
import { categoryServices } from './category'
import { healthServices } from './health'

export const services = {
  member: memberServices,
  organizer,
  adminEvents,
  publicEvents,
  health: healthServices,
  auth: authServices,
  categories: categoryServices,
} as const
