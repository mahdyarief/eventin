import { useQueries } from '@tanstack/react-query'
import { useState } from 'react'

import { LoadingState } from '@/components/block/common/loading-state'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { PublicSeriesMeeting } from '@/lib/api/models/portal-series'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

import {
  EMPTY_MEETING_DRAFT,
  isLockedBulkStatus,
  makeBulkIdempotencyKey,
  submitBulkMeeting,
  type BulkMeetingResult,
} from './bulk-register-helpers'
import { BulkRegisterMeetingFields, type MeetingFormDraft } from './BulkRegisterMeetingFields'
import { BulkRegisterResultStep } from './BulkRegisterResultStep'
import { FamilyMembersField, type FamilyMemberDraft } from './FamilyMembersField'
import { isMeetingRegistrable, readableReason } from './series-helpers'

interface BulkRegisterDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  seriesTitle: string
  meetings: PublicSeriesMeeting[]
  defaultName?: string
  defaultEmail?: string
}

export function BulkRegisterDialog({
  open,
  onOpenChange,
  seriesTitle,
  meetings,
  defaultName = '',
  defaultEmail = '',
}: BulkRegisterDialogProps) {
  const eligible = meetings.filter((m) => isMeetingRegistrable(m.registration_state, m.phase))
  const excluded = meetings.filter((m) => !isMeetingRegistrable(m.registration_state, m.phase))

  const [selectedSlugs, setSelectedSlugs] = useState<string[]>(() => eligible.map((m) => m.slug))
  const [mode, setMode] = useState<'individual' | 'family'>('individual')
  const [name, setName] = useState(defaultName)
  const [email, setEmail] = useState(defaultEmail)
  const [phone, setPhone] = useState('')
  const [familyMembers, setFamilyMembers] = useState<FamilyMemberDraft[]>([])
  const [drafts, setDrafts] = useState<Record<string, MeetingFormDraft>>({})
  const [validationError, setValidationError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [results, setResults] = useState<BulkMeetingResult[] | null>(null)
  const [showResults, setShowResults] = useState(false)
  const [idempotencyKeys, setIdempotencyKeys] = useState<Record<string, string>>({})
  const [reconciledSlugs, setReconciledSlugs] = useState<Record<string, boolean>>({})

  const detailQueries = useQueries({
    queries: eligible.map((meeting) => ({
      ...publicEventQueries.detail(meeting.slug),
      enabled: open,
    })),
  })

  const eventBySlug = new Map<string, PublicEvent>()
  const queryBySlug = new Map<string, (typeof detailQueries)[number]>()
  detailQueries.forEach((query, index) => {
    const meeting = eligible[index]
    if (!meeting) return
    queryBySlug.set(meeting.slug, query)
    if (query.data) eventBySlug.set(meeting.slug, query.data)
  })

  const lockedSlugs = new Set(
    (results ?? [])
      .filter((item) => isLockedBulkStatus(item.status))
      .map((item) => item.meeting.slug),
  )

  const selectedActiveSlugs = selectedSlugs.filter((slug) => !lockedSlugs.has(slug))
  const selectedEvents = selectedActiveSlugs
    .map((slug) => eventBySlug.get(slug))
    .filter((event): event is PublicEvent => Boolean(event))
  const selectedFailedSlugs = selectedActiveSlugs.filter(
    (slug) => !eventBySlug.has(slug) && Boolean(queryBySlug.get(slug)?.isError),
  )
  const selectedUnloadedSlugs = selectedActiveSlugs.filter(
    (slug) => !eventBySlug.has(slug) && !queryBySlug.get(slug)?.isError,
  )
  const hasBlockedSelected = selectedFailedSlugs.length > 0 || selectedUnloadedSlugs.length > 0
  const anySelectedAreaQuota = selectedEvents.some((event) => Boolean(event.enable_area_quota))

  const phoneRequired = selectedEvents.some((event) => Boolean(event.require_phone))

  function toggleSlug(slug: string, checked: boolean) {
    if (lockedSlugs.has(slug)) return
    setSelectedSlugs((prev) =>
      checked ? Array.from(new Set([...prev, slug])) : prev.filter((item) => item !== slug),
    )
  }

  function validateFamily(): string {
    const unsupported = selectedActiveSlugs.find((slug) => {
      const event = eventBySlug.get(slug)
      return event && !event.allow_family_registration
    })
    if (unsupported) {
      return 'Ada pertemuan terpilih yang tidak mendukung pendaftaran keluarga.'
    }
    if (familyMembers.some((member) => !member.name.trim())) {
      return 'Lengkapi nama seluruh anggota keluarga tambahan.'
    }
    if (anySelectedAreaQuota && familyMembers.some((member) => !member.area)) {
      return 'Pilih area (Ikhwan/Akhwat) untuk seluruh anggota keluarga tambahan.'
    }
    return ''
  }

  function validate(): string {
    if (selectedActiveSlugs.length === 0)
      return 'Pilih minimal satu pertemuan yang belum terdaftar.'
    if (selectedFailedSlugs.length > 0) {
      return 'Detail beberapa pertemuan terpilih gagal dimuat. Muat ulang atau hapus centang pertemuan tersebut.'
    }
    if (selectedUnloadedSlugs.length > 0) {
      return 'Detail beberapa pertemuan terpilih belum tervalidasi atau masih dimuat. Tunggu sebentar sebelum mengirim.'
    }
    if (!name.trim()) return 'Nama lengkap wajib diisi.'
    if (!email.trim()) return 'Email wajib diisi.'
    if (phoneRequired && !phone.trim()) return 'Nomor WhatsApp wajib diisi.'
    const missingArea = selectedEvents.find(
      (event) => Boolean(event.enable_area_quota) && !drafts[event.slug]?.area,
    )
    if (missingArea) {
      return mode === 'family'
        ? `Pilih area peserta utama untuk "${missingArea.title}".`
        : `Pilih area untuk "${missingArea.title}".`
    }
    if (mode === 'family') return validateFamily()
    return ''
  }

  async function runSequential(
    targets: PublicSeriesMeeting[],
    seed: BulkMeetingResult[],
    reuseKeyForTimeout: boolean,
  ) {
    setSubmitting(true)
    setShowResults(true)
    const next = [...seed]
    const nextKeys = { ...idempotencyKeys }
    setResults(next)

    for (const meeting of targets) {
      const existing = next.find((item) => item.meeting.slug === meeting.slug)
      if (existing && isLockedBulkStatus(existing.status)) continue

      const key =
        reuseKeyForTimeout && nextKeys[meeting.slug]
          ? nextKeys[meeting.slug]
          : makeBulkIdempotencyKey()
      nextKeys[meeting.slug] = key
      setIdempotencyKeys({ ...nextKeys })

      const outcome = await submitBulkMeeting({
        meeting,
        event: eventBySlug.get(meeting.slug),
        draft: drafts[meeting.slug] ?? EMPTY_MEETING_DRAFT,
        mode,
        name,
        email,
        phone,
        familyMembers,
        idempotencyKey: key,
      })
      const existingIndex = next.findIndex((item) => item.meeting.slug === meeting.slug)
      if (existingIndex >= 0) next[existingIndex] = outcome
      else next.push(outcome)
      setResults([...next])
      if (outcome.status !== 'timeout') {
        setReconciledSlugs((prev) => ({ ...prev, [meeting.slug]: false }))
      }
    }

    setSubmitting(false)
  }

  function handleSubmit() {
    const error = validate()
    setValidationError(error)
    if (error) return
    const targets = eligible.filter((meeting) => selectedActiveSlugs.includes(meeting.slug))
    const seed = (results ?? []).filter((item) => isLockedBulkStatus(item.status))
    void runSequential(targets, seed, false)
  }

  function handleRetryOne(slug: string) {
    if (!results) return
    const existing = results.find((item) => item.meeting.slug === slug)
    if (!existing || isLockedBulkStatus(existing.status)) return
    const isTimeout = existing.status === 'timeout'
    if (isTimeout && !reconciledSlugs[slug]) return
    void runSequential([existing.meeting], results, isTimeout)
  }

  function handleRetryFailed() {
    if (!results) return
    const targets = results.filter((item) => item.status === 'failed').map((item) => item.meeting)
    if (targets.length === 0) return
    void runSequential(targets, results, false)
  }

  function handleEditRow(slug: string) {
    if (lockedSlugs.has(slug)) return
    setSelectedSlugs((prev) => (prev.includes(slug) ? prev : [...prev, slug]))
    setShowResults(false)
    setValidationError('')
  }

  function handleOpenChange(nextOpen: boolean) {
    if (submitting) return
    if (!nextOpen) {
      setResults(null)
      setShowResults(false)
      setIdempotencyKeys({})
      setReconciledSlugs({})
      setValidationError('')
    }
    onOpenChange(nextOpen)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>Daftar semua · {seriesTitle}</DialogTitle>
          <DialogDescription>
            Pilih pertemuan yang tersedia, isi kontak sekali, lalu kirim berurutan per pertemuan.
            Tidak ada jaminan kursi lintas acara.
          </DialogDescription>
        </DialogHeader>

        {showResults && results ? (
          <BulkRegisterResultStep
            results={results}
            submitting={submitting}
            reconciledSlugs={reconciledSlugs}
            onToggleReconciled={(slug, checked) =>
              setReconciledSlugs((prev) => ({ ...prev, [slug]: checked }))
            }
            onRetryOne={handleRetryOne}
            onRetryFailed={handleRetryFailed}
            onEditRow={handleEditRow}
            onClose={() => handleOpenChange(false)}
          />
        ) : (
          <div className="space-y-5">
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                variant={mode === 'individual' ? 'primary' : 'outline'}
                size="sm"
                onClick={() => setMode('individual')}
              >
                Individu
              </Button>
              <Button
                type="button"
                variant={mode === 'family' ? 'primary' : 'outline'}
                size="sm"
                onClick={() => setMode('family')}
              >
                Keluarga
              </Button>
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label htmlFor="bulk-name">Nama lengkap</Label>
                <Input
                  id="bulk-name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Nama peserta utama"
                />
              </div>
              <div className="space-y-1.5">
                <Label htmlFor="bulk-email">Email</Label>
                <Input
                  id="bulk-email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="nama@contoh.id"
                />
              </div>
              <div className="space-y-1.5 sm:col-span-2">
                <Label htmlFor="bulk-phone">
                  Nomor HP / WhatsApp{phoneRequired ? '' : ' (opsional)'}
                </Label>
                <Input
                  id="bulk-phone"
                  type="tel"
                  value={phone}
                  onChange={(e) => setPhone(e.target.value)}
                  placeholder="08xxxxxxxxxx"
                />
              </div>
            </div>

            {mode === 'family' && (
              <FamilyMembersField
                members={familyMembers}
                maxAdditional={10}
                enableAreaQuota={anySelectedAreaQuota}
                onChange={setFamilyMembers}
              />
            )}

            <div className="space-y-3">
              <p className="text-sm font-bold text-foreground">
                Pertemuan tersedia ({eligible.length})
              </p>
              {eligible.length === 0 ? (
                <p className="rounded-lg border border-border bg-muted/50 p-3 text-sm text-muted-foreground">
                  Saat ini belum ada pertemuan yang membuka pendaftaran.
                </p>
              ) : (
                <ul className="space-y-3">
                  {eligible.map((meeting) => {
                    const locked = lockedSlugs.has(meeting.slug)
                    const checked = locked || selectedSlugs.includes(meeting.slug)
                    const event = eventBySlug.get(meeting.slug)
                    const draft = drafts[meeting.slug] ?? EMPTY_MEETING_DRAFT
                    return (
                      <li
                        key={meeting.slug}
                        className="rounded-xl border border-border bg-card p-3.5"
                      >
                        <div className="flex items-start gap-3">
                          <Checkbox
                            id={`pick-${meeting.slug}`}
                            checked={checked}
                            disabled={locked}
                            onCheckedChange={(state) => toggleSlug(meeting.slug, Boolean(state))}
                            className="mt-0.5"
                          />
                          <div className="min-w-0 flex-1">
                            <Label
                              htmlFor={`pick-${meeting.slug}`}
                              className="cursor-pointer font-bold text-foreground"
                            >
                              P{meeting.position} · {meeting.title}
                              {locked ? ' (sudah terdaftar)' : ''}
                            </Label>
                            <p className="mt-0.5 text-xs text-muted-foreground">
                              {formatEventSchedule(meeting)} ·{' '}
                              <span className="font-semibold text-foreground">
                                HTM: {formatPrice(meeting.price)}
                              </span>
                            </p>
                          </div>
                        </div>
                        {!locked && checked && event && (
                          <BulkRegisterMeetingFields
                            event={event}
                            draft={draft}
                            familyMode={mode === 'family'}
                            onChange={(next) =>
                              setDrafts((prev) => ({ ...prev, [meeting.slug]: next }))
                            }
                          />
                        )}
                        {!locked && checked && !event && queryBySlug.get(meeting.slug)?.isError && (
                          <div
                            role="alert"
                            className="mt-3 flex items-center justify-between gap-2 rounded-lg bg-destructive-soft p-2.5 text-xs text-destructive"
                          >
                            <span>Detail pertemuan gagal dimuat.</span>
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              onClick={() => void queryBySlug.get(meeting.slug)?.refetch()}
                            >
                              Muat ulang
                            </Button>
                          </div>
                        )}
                        {!locked &&
                          checked &&
                          !event &&
                          !queryBySlug.get(meeting.slug)?.isError && (
                            <LoadingState
                              label="Memuat detail pertemuan…"
                              className="mt-3 pt-2.5"
                            />
                          )}
                      </li>
                    )
                  })}
                </ul>
              )}
            </div>

            {excluded.length > 0 && (
              <div className="space-y-2 rounded-xl border border-border bg-muted/50 p-3.5">
                <p className="text-xs font-bold text-muted-foreground">
                  Tidak termasuk ({excluded.length})
                </p>
                <ul className="space-y-1 text-xs text-muted-foreground">
                  {excluded.map((meeting) => (
                    <li key={meeting.slug}>
                      P{meeting.position} · {meeting.title} —{' '}
                      {readableReason(meeting.reason) || meeting.registration_state}
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {validationError && (
              <p role="alert" className="text-sm font-medium text-destructive">
                {validationError}
              </p>
            )}

            <DialogFooter>
              {results && results.length > 0 && (
                <Button type="button" variant="outline" onClick={() => setShowResults(true)}>
                  Lihat hasil sebelumnya
                </Button>
              )}
              <Button type="button" variant="outline" onClick={() => handleOpenChange(false)}>
                Batal
              </Button>
              <Button
                type="button"
                disabled={selectedActiveSlugs.length === 0 || hasBlockedSelected}
                onClick={handleSubmit}
              >
                Konfirmasi & daftar ({selectedActiveSlugs.length})
              </Button>
            </DialogFooter>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
