import type { FeatureCategory, FeatureDoc, FeatureStatus } from '../data/feature-docs.ts'

export const ALL_CATEGORIES = 'all'

function matchesQuery(feature: FeatureDoc, query: string): boolean {
  const haystack = [feature.title, feature.summary, feature.location ?? '', feature.access]
  return haystack.some((text) => text.toLowerCase().includes(query))
}

/** Categories narrowed to the chosen category and search text; empty categories are dropped. */
export function filterFeatureCategories(
  categories: FeatureCategory[],
  categoryId: string,
  search: string,
): FeatureCategory[] {
  const query = search.trim().toLowerCase()
  return categories
    .filter((category) => categoryId === ALL_CATEGORIES || category.id === categoryId)
    .map((category) => ({
      ...category,
      features: category.features.filter((feature) => !query || matchesQuery(feature, query)),
    }))
    .filter((category) => category.features.length > 0)
}

/** Number of features per status across the given categories. */
export function countByStatus(categories: FeatureCategory[]): Record<FeatureStatus, number> {
  const counts: Record<FeatureStatus, number> = { Tersedia: 0, 'Backend siap': 0, 'CI siap': 0 }
  for (const feature of categories.flatMap((category) => category.features)) {
    counts[feature.status] += 1
  }
  return counts
}
