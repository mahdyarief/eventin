/* eslint-disable @typescript-eslint/no-namespace -- namespace groups the model type aliases */
export namespace Models {
  export type ManagedEvent = import('./admin-event').ManagedEvent
  export type EventFormField = import('./event-form').EventFormField
  export type Attendee = import('./attendee').Attendee
  export type Health = import('./health').Health
  export type User = import('./user').User
  export type SignInData = import('./user').SignInData
  export type Category = import('./category').Category
  export type Speaker = import('./speaker').Speaker
  export type Location = import('./location').Location
  export type EventSeries = import('./series').EventSeries
  export type PublicSeriesDetail = import('./portal-series').PublicSeriesDetail
  export type EmailTemplateView = import('./email').EmailTemplateView
  export type EmailJob = import('./email').EmailJob
  export type EventInvite = import('./invite').EventInvite
  export type EventMaterial = import('./material').EventMaterial
  export type EventVolunteer = import('./volunteer').EventVolunteer
  export type EventVolunteerShift = import('./volunteer').EventVolunteerShift
  export type WaitlistEntry = import('./waitlist').WaitlistEntry
  export type WhatsAppTemplateView = import('./whatsapp').WhatsAppTemplateView
}
