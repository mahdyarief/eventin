import { IconBook, IconMapPin, IconSearch, IconShieldLock } from '@tabler/icons-react'
import { useMemo, useState } from 'react'

import EmptyState from '@/components/block/common/empty-state'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, InputWrapper } from '@/components/ui/input'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  FEATURE_CATEGORIES,
  FEATURE_STATUSES,
  type FeatureDoc,
  type FeatureStatus,
} from '@/data/feature-docs'
import { ALL_CATEGORIES, countByStatus, filterFeatureCategories } from '@/lib/feature-docs-filter'

const STATUS_VARIANT: Record<FeatureStatus, 'success' | 'warning' | 'info'> = {
  Tersedia: 'success',
  'Backend siap': 'warning',
  'CI siap': 'info',
}

const STATUS_HINT: Record<FeatureStatus, string> = {
  Tersedia: 'Bisa dipakai dari web',
  'Backend siap': 'API siap, UI menyusul',
  'CI siap': 'Pipeline build siap',
}

const TOTAL_FEATURES = FEATURE_CATEGORIES.reduce((sum, c) => sum + c.features.length, 0)

export function FeatureDocsPage() {
  const [categoryId, setCategoryId] = useState(ALL_CATEGORIES)
  const [search, setSearch] = useState('')
  const categories = useMemo(
    () => filterFeatureCategories(FEATURE_CATEGORIES, categoryId, search),
    [categoryId, search],
  )
  const counts = useMemo(() => countByStatus(FEATURE_CATEGORIES), [])

  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Dokumentasi</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Katalog fitur Eventin, letak menunya, dan izin yang dibutuhkan.
        </p>
      </header>

      <section aria-label="Ringkasan status" className="grid gap-3 sm:grid-cols-4">
        <SummaryCard label="Total fitur" value={TOTAL_FEATURES} hint="Seluruh kategori" />
        {FEATURE_STATUSES.map((status) => (
          <SummaryCard
            key={status}
            label={status}
            value={counts[status]}
            hint={STATUS_HINT[status]}
          />
        ))}
      </section>

      <div className="grid gap-3">
        <InputWrapper className="h-10 max-w-md">
          <IconSearch />
          <Input
            type="search"
            aria-label="Cari fitur"
            placeholder="Cari fitur, menu, atau izin…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </InputWrapper>
        <Tabs value={categoryId} onValueChange={setCategoryId}>
          <div className="overflow-x-auto pb-1">
            <TabsList aria-label="Filter kategori">
              <TabsTrigger value={ALL_CATEGORIES}>Semua</TabsTrigger>
              {FEATURE_CATEGORIES.map((category) => (
                <TabsTrigger key={category.id} value={category.id}>
                  {category.title}
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
        </Tabs>
      </div>

      {categories.length === 0 ? (
        <EmptyState
          icon={IconBook}
          title="Fitur tidak ditemukan"
          description="Ubah kata kunci atau pilih kategori lain."
        />
      ) : (
        categories.map((category) => (
          <section key={category.id} aria-labelledby={`docs-${category.id}`} className="grid gap-3">
            <h2 id={`docs-${category.id}`} className="text-lg font-semibold">
              {category.title}
              <span className="ms-2 text-sm font-normal text-muted-foreground">
                {category.features.length} fitur
              </span>
            </h2>
            <div className="grid gap-3 md:grid-cols-2">
              {category.features.map((feature) => (
                <FeatureCard key={feature.title} feature={feature} />
              ))}
            </div>
          </section>
        ))
      )}
    </main>
  )
}

function SummaryCard({ label, value, hint }: { label: string; value: number; hint: string }) {
  return (
    <Card>
      <CardContent className="grid gap-1 p-4">
        <span className="text-sm text-muted-foreground">{label}</span>
        <span className="text-2xl font-semibold tabular-nums">{value}</span>
        <span className="text-xs text-muted-foreground">{hint}</span>
      </CardContent>
    </Card>
  )
}

function FeatureCard({ feature }: { feature: FeatureDoc }) {
  return (
    <Card>
      <CardHeader className="flex-row items-start justify-between gap-3 py-3">
        <CardTitle className="text-base">{feature.title}</CardTitle>
        <Badge variant={STATUS_VARIANT[feature.status]} appearance="light" size="sm">
          {feature.status}
        </Badge>
      </CardHeader>
      <CardContent className="grid gap-2 pt-0 text-sm">
        <p className="text-muted-foreground">{feature.summary}</p>
        {feature.location && (
          <p className="flex items-start gap-1.5">
            <IconMapPin className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
            <span>{feature.location}</span>
          </p>
        )}
        <p className="flex items-start gap-1.5">
          <IconShieldLock className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
          <span>{feature.access}</span>
        </p>
      </CardContent>
    </Card>
  )
}
