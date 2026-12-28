import { useQueries } from '@tanstack/react-query'
import { useState } from 'react'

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
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { PublicSeriesMeeting } from '@/lib/api/models/portal-series'
import { registerSeriesFamilyMeeting, registerSeriesMeeting } from '@/lib/api/queries/portal-series'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { collectVisibleAnswers } from '@/lib/form-rules'

import { BulkRegisterMeetingFields, type MeetingFormDraft } from './BulkRegisterMeetingFields'
import {
  BulkRegisterResultStep,
  type BulkMeetingResult,
  type BulkResultStatus,
} from './BulkRegisterResultStep'
import { FamilyMembersField, type FamilyMemberDraft } from './FamilyMembersField'
import { formatMeetingDate, isMeetingRegistrable, readableReason } from './series-helpers'

interface BulkRegisterDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  seriesTitle: string
  meetings: PublicSeriesMeeting[]
  defaultName?: string
  defaultEmail?: string
}

const EMPTY_DRAFT: MeetingFormDraft = { session_id: '', area: '', answers: {} }

function classifyError(error: unknown): { status: BulkResultStatus; message: string } {
  const code = (error as { code?: string } | null)?.code
  const httpStatus = (error as { response?: { status?: number } } | null)?.response?.status
  const message = axiosErrorMessage(error)
  if (code === 'ECONNABORTED' || message.toLowerCase().includes('timeout')) {
    return { status: 'timeout', message: 'Permintaan melewati batas waktu.' }
  }
  if (httpStatus === 409 && /penuh|full|kuota/i.test(message)) {
    return { status: 'full', message }
  }
  return { status: 'failed', message }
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

  const selectedEvents = selectedSlugs
    .map((slug) => eventBySlug.get(slug))
    .filter((event): event is PublicEvent => Boolean(event))
  const selectedFailedSlugs = selectedSlugs.filter(
    (slug) => !eventBySlug.has(slug) && Boolean(queryBySlug.get(slug)?.isError),
  )
  const selectedLoadingSlugs = selectedSlugs.filter(
    (slug) => !eventBySlug.has(slug) && !queryBySlug.get(slug)?.isError,
  )
  const hasBlockedSelected = selectedFailedSlugs.length > 0 || selectedLoadingSlugs.length > 0
  const anySelectedAreaQuota = selectedEvents.some((event) => Boolean(event.enable_area_quota))

  function toggleSlug(slug: string, checked: boolean) {
    setSelectedSlugs((prev) =>
      checked ? Array.from(new Set([...prev, slug])) : prev.filter((item) => item !== slug),
    )
  }

  function validateFamily(): string {
    const unsupported = selectedSlugs.find((slug) => {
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
    if (selectedSlugs.length === 0) return 'Pilih minimal satu pertemuan.'
    if (selectedFailedSlugs.length > 0) {
      return 'Detail beberapa pertemuan terpilih gagal dimuat. Muat ulang atau hapus centang pertemuan tersebut.'
    }
    if (selectedLoadingSlugs.length > 0) {
      return 'Detail beberapa pertemuan terpilih masih dimuat. Tunggu sebentar sebelum mengirim.'
    }
    if (!name.trim()) return 'Nama lengkap wajib diisi.'
    if (!email.trim()) return 'Email wajib diisi.'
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

  async function submitOne(meeting: PublicSeriesMeeting): Promise<BulkMeetingResult> {
    const draft = drafts[meeting.slug] ?? EMPTY_DRAFT
    const event = eventBySlug.get(meeting.slug)
    if (!event) {
      return {
        meeting,
        status: 'failed',
        message: 'Detail pertemuan belum termuat atau gagal dimuat.',
      }
    }
    const fields = event.form_fields ?? []
    const answers = fields.length > 0 ? collectVisibleAnswers(fields, draft.answers) : undefined
    const hasAreaQuota = Boolean(event.enable_area_quota)

    try {
      if (mode === 'family') {
        const memberItems = [
          { name: name.trim(), area: hasAreaQuota ? draft.area || undefined : undefined },
          ...familyMembers.map((m) => ({
            name: m.name.trim(),
            area: hasAreaQuota ? m.area || undefined : undefined,
          })),
        ]
        const batch = await registerSeriesFamilyMeeting(meeting.slug, {
          email: email.trim(),
          phone: phone.trim() || undefined,
          members: memberItems.map((m) => m.name),
          member_items: hasAreaQuota ? memberItems : undefined,
          session_id: draft.session_id || undefined,
          area: hasAreaQuota ? draft.area || undefined : undefined,
          answers,
        })
        return {
          meeting,
          status: batch.pending_approval ? 'pending_approval' : 'ticket',
          message: batch.pending_approval
            ? 'Menunggu persetujuan panitia.'
            : `${batch.tickets.length} tiket keluarga diterbitkan.`,
          familyBatch: batch,
        }
      }

      const ticket = await registerSeriesMeeting(meeting.slug, {
        name: name.trim(),
        email: email.trim(),
        phone: phone.trim() || undefined,
        session_id: draft.session_id || undefined,
        area: hasAreaQuota ? draft.area || undefined : undefined,
        answers,
      })
      const pending = ticket.pending_approval || ticket.approval_status === 'pending'
      return {
        meeting,
        status: pending ? 'pending_approval' : 'ticket',
        message: pending ? 'Menunggu persetujuan panitia.' : 'Tiket berhasil diterbitkan.',
        ticket,
      }
    } catch (error) {
      const classified = classifyError(error)
      return { meeting, status: classified.status, message: classified.message }
    }
  }

  async function runSequential(targets: PublicSeriesMeeting[], seed: BulkMeetingResult[]) {
    setSubmitting(true)
    const next = [...seed]
    setResults(next)

    for (const meeting of targets) {
      const outcome = await submitOne(meeting)
      const existingIndex = next.findIndex((item) => item.meeting.slug === meeting.slug)
      if (existingIndex >= 0) next[existingIndex] = outcome
      else next.push(outcome)
      setResults([...next])
    }

    setSubmitting(false)
  }

  function handleSubmit() {
    const error = validate()
    setValidationError(error)
    if (error) return
    const targets = eligible.filter((meeting) => selectedSlugs.includes(meeting.slug))
    void runSequential(targets, [])
  }

  function handleRetryFailed() {
    if (!results) return
    const targets = results.filter((item) => item.status === 'failed').map((item) => item.meeting)
    if (targets.length === 0) return
    void runSequential(targets, results)
  }

  function handleOpenChange(nextOpen: boolean) {
    if (submitting) return
    if (!nextOpen) {
      setResults(null)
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

        {results ? (
          <BulkRegisterResultStep
            results={results}
            submitting={submitting}
            onRetryFailed={handleRetryFailed}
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
                <Label htmlFor="bulk-phone">Nomor HP / WhatsApp (opsional)</Label>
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
                inputClassName="mt-1.5 block w-full rounded-xl border border-[#c8d6d1] bg-white px-3.5 py-2.5 text-sm font-normal outline-none focus:border-[#086451]"
                onChange={setFamilyMembers}
              />
            )}

            <div className="space-y-3">
              <p className="text-sm font-bold text-[#163a35]">
                Pertemuan tersedia ({eligible.length})
              </p>
              {eligible.length === 0 ? (
                <p className="rounded-lg border border-[#dbe5df] bg-[#f7faf8] p-3 text-sm text-[#526c66]">
                  Saat ini belum ada pertemuan yang membuka pendaftaran.
                </p>
              ) : (
                <ul className="space-y-3">
                  {eligible.map((meeting) => {
                    const checked = selectedSlugs.includes(meeting.slug)
                    const event = eventBySlug.get(meeting.slug)
                    const draft = drafts[meeting.slug] ?? EMPTY_DRAFT
                    return (
                      <li
                        key={meeting.slug}
                        className="rounded-xl border border-[#dbe5df] bg-white p-3.5"
                      >
                        <div className="flex items-start gap-3">
                          <Checkbox
                            id={`pick-${meeting.slug}`}
                            checked={checked}
                            onCheckedChange={(state) => toggleSlug(meeting.slug, Boolean(state))}
                            className="mt-0.5"
                          />
                          <div className="min-w-0 flex-1">
                            <Label
                              htmlFor={`pick-${meeting.slug}`}
                              className="cursor-pointer font-bold text-[#163a35]"
                            >
                              P{meeting.position} · {meeting.title}
                            </Label>
                            <p className="mt-0.5 text-xs text-[#526c66]">
                              {formatMeetingDate(meeting.starts_at, meeting.timezone)}
                            </p>
                          </div>
                        </div>
                        {checked && event && (
                          <BulkRegisterMeetingFields
                            event={event}
                            draft={draft}
                            familyMode={mode === 'family'}
                            onChange={(next) =>
                              setDrafts((prev) => ({ ...prev, [meeting.slug]: next }))
                            }
                          />
                        )}
                        {checked && !event && queryBySlug.get(meeting.slug)?.isError && (
                          <div
                            role="alert"
                            className="mt-3 flex items-center justify-between gap-2 rounded-lg bg-[#fff0ea] p-2.5 text-xs text-[#982e10]"
                          >
                            <span>Detail pertemuan gagal dimuat.</span>
                            <button
                              type="button"
                              onClick={() => void queryBySlug.get(meeting.slug)?.refetch()}
                              className="cursor-pointer font-bold underline underline-offset-2"
                            >
                              Muat ulang
                            </button>
                          </div>
                        )}
                        {checked && !event && !queryBySlug.get(meeting.slug)?.isError && (
                          <p className="mt-3 border-t border-[#e5ede9] pt-2.5 text-xs text-[#526c66]">
                            Memuat detail pertemuan…
                          </p>
                        )}
                      </li>
                    )
                  })}
                </ul>
              )}
            </div>

            {excluded.length > 0 && (
              <div className="space-y-2 rounded-xl border border-[#e5ede9] bg-[#f7faf8] p-3.5">
                <p className="text-xs font-bold text-[#526c66]">
                  Tidak termasuk ({excluded.length})
                </p>
                <ul className="space-y-1 text-xs text-[#526c66]">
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
              <p role="alert" className="text-sm font-medium text-[#982e10]">
                {validationError}
              </p>
            )}

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => handleOpenChange(false)}>
                Batal
              </Button>
              <Button
                type="button"
                disabled={eligible.length === 0 || hasBlockedSelected}
                onClick={handleSubmit}
              >
                Konfirmasi & daftar ({selectedSlugs.length})
              </Button>
            </DialogFooter>
          </div>
        )}
      </DialogContent>
    </Dialog>
  )
}
