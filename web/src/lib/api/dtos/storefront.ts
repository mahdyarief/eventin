export interface StorefrontRevisionsFilter {
  limit?: number
  before?: number
}

export interface StorefrontRollbackDto {
  revision: number
  expected_live_revision: number
}
