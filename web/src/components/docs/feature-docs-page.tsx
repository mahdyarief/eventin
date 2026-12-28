import { Link } from '@tanstack/react-router'
import {
  IconArrowUpRight,
  IconBook,
  IconMapPin,
  IconSearch,
  IconShieldLock,
} from '@tabler/icons-react'
import { useMemo, useState } from 'react'

import EmptyState from '@/components/block/common/empty-state'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input, InputWrapper } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { cn } from '@/lib/utils'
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

const categoryOptions = [
  { id: ALL_CATEGORIES, title: 'Semua', count: TOTAL_FEATURES },
  ...FEATURE_CATEGORIES.map((c) => ({ id: c.id, title: c.title, count: c.features.length })),
]

export function FeatureDocsPage() {
  const [categoryId, setCategoryId] = useState(ALL_CATEGORIES)
  const [search, setSearch] = useState('')
  const categories = useMemo(
    () => filterFeatureCategories(FEATURE_CATEGORIES, categoryId, search),
    [categoryId, search],
  )
  const counts = useMemo(() => countByStatus(FEATURE_CATEGORIES), [])

  return (
    <main className="mx-auto w-full max-w-7xl min-w-0 py-3 md:px-5 md:py-6 lg:grid lg:grid-cols-[230px_minmax(0,1fr)] lg:gap-6">
      <aside
        aria-label="Navigasi dokumentasi"
        className="hidden min-w-0 lg:sticky lg:top-20 lg:grid lg:gap-3 lg:self-start"
      >
        <SearchInput value={search} onChange={setSearch} />
        <nav aria-label="Kategori" className="grid gap-0.5">
          {categoryOptions.map((option) => {
            const active = option.id === categoryId
            return (
              <button
                key={option.id}
                type="button"
                aria-current={active ? 'page' : undefined}
                onClick={() => setCategoryId(option.id)}
                className={cn(
                  'flex min-w-0 items-center justify-between gap-2 rounded-md px-2.5 py-1.5 text-start text-sm transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
                  active ? 'bg-primary/10 font-medium text-primary' : 'text-muted-foreground',
                )}
              >
                <span className="truncate">{option.title}</span>
                <span className="text-xs tabular-nums">{option.count}</span>
              </button>
            )
          })}
        </nav>
      </aside>

      <div className="grid w-full min-w-0 gap-6">
        <header className="min-w-0">
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Dokumentasi</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Katalog fitur Eventin, letak menunya, dan izin yang dibutuhkan.
          </p>
        </header>

        <div className="grid min-w-0 gap-3 sm:grid-cols-2 lg:hidden">
          <SearchInput value={search} onChange={setSearch} />
          <Select value={categoryId} onValueChange={setCategoryId}>
            <SelectTrigger aria-label="Pilih kategori" size="lg" className="w-full min-w-0">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {categoryOptions.map((option) => (
                <SelectItem key={option.id} value={option.id}>
                  {option.title} ({option.count})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <section
          aria-label="Ringkasan status"
          className="grid min-w-0 grid-cols-2 gap-3 sm:grid-cols-4"
        >
          <SummaryCard label="Total" value={TOTAL_FEATURES} hint="Seluruh kategori" />
          {FEATURE_STATUSES.map((status) => (
            <SummaryCard
              key={status}
              label={status}
              value={counts[status]}
              hint={STATUS_HINT[status]}
            />
          ))}
        </section>

        {categories.length === 0 ? (
          <EmptyState
            icon={IconBook}
            title="Fitur tidak ditemukan"
            description="Ubah kata kunci atau pilih kategori lain."
          />
        ) : (
          categories.map((category) => (
            <section
              key={category.id}
              aria-labelledby={`docs-${category.id}`}
              className="grid min-w-0 gap-3"
            >
              <h2 id={`docs-${category.id}`} className="text-lg font-semibold break-words">
                {category.title}
                <span className="ms-2 text-sm font-normal text-muted-foreground">
                  {category.features.length} fitur
                </span>
              </h2>
              <div className="grid min-w-0 grid-cols-1 gap-4 md:grid-cols-2">
                {category.features.map((feature) => (
                  <FeatureCard key={feature.title} feature={feature} />
                ))}
              </div>
            </section>
          ))
        )}
      </div>
    </main>
  )
}

function SearchInput({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return (
    <InputWrapper className="h-10 w-full min-w-0">
      <IconSearch />
      <Input
        type="search"
        aria-label="Cari fitur"
        placeholder="Cari fitur, menu, atau izin…"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </InputWrapper>
  )
}

function SummaryCard({ label, value, hint }: { label: string; value: number; hint: string }) {
  return (
    <Card className="min-w-0">
      <CardContent className="grid min-w-0 gap-1 p-4">
        <span className="truncate text-sm text-muted-foreground">{label}</span>
        <span className="text-2xl font-semibold tabular-nums">{value}</span>
        <span className="text-xs break-words text-muted-foreground">{hint}</span>
      </CardContent>
    </Card>
  )
}

function FeatureCard({ feature }: { feature: FeatureDoc }) {
  return (
    <Card className="min-w-0 break-words">
      <CardHeader className="flex-row items-start justify-between gap-3 py-3">
        <CardTitle className="min-w-0 text-base">{feature.title}</CardTitle>
        <Badge variant={STATUS_VARIANT[feature.status]} appearance="light" size="sm">
          {feature.status}
        </Badge>
      </CardHeader>
      <CardContent className="grid gap-2 pt-0 text-sm">
        <p className="text-muted-foreground">{feature.summary}</p>
        {feature.location && (
          <p className="flex items-start gap-1.5">
            <IconMapPin className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
            <LocationLink feature={feature} />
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

const LINK_CLASS =
  'inline-flex items-start gap-1 font-medium text-primary underline-offset-4 hover:underline focus-visible:rounded-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none'

function LocationLink({ feature }: { feature: FeatureDoc }) {
  const { location, href, external } = feature
  if (!href) return <span className="min-w-0">{location}</span>
  const arrow = <IconArrowUpRight className="mt-0.5 size-3.5 shrink-0" aria-hidden />
  if (external) {
    return (
      <a href={href} target="_blank" rel="noopener noreferrer" className={LINK_CLASS}>
        <span className="min-w-0">{location}</span>
        {arrow}
        <span className="sr-only">(tab baru)</span>
      </a>
    )
  }
  return (
    <Link to={href} className={LINK_CLASS}>
      <span className="min-w-0">{location}</span>
      {arrow}
    </Link>
  )
}
