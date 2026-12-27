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
}
