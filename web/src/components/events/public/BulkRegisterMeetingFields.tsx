import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { PublicEvent } from '@/lib/api/queries/public-events'
import type { FormAnswers } from '@/lib/form-rules'

import { DynamicFormFields } from './DynamicFormFields'

export interface MeetingFormDraft {
  session_id: string
  area: '' | 'ikhwan' | 'akhwat'
  answers: FormAnswers
}

interface BulkRegisterMeetingFieldsProps {
  event: PublicEvent
  draft: MeetingFormDraft
  familyMode: boolean
  onChange: (next: MeetingFormDraft) => void
}

export function BulkRegisterMeetingFields({
  event,
  draft,
  familyMode,
  onChange,
}: BulkRegisterMeetingFieldsProps) {
  const sessions = event.sessions ?? []
  const fields = event.form_fields ?? []
  const needsFamilyWarning = familyMode && !event.allow_family_registration
  const hasControls =
    sessions.length > 0 ||
    Boolean(event.enable_area_quota) ||
    fields.length > 0 ||
    needsFamilyWarning

  if (!hasControls) return null

  return (
    <div className="mt-3 space-y-3 border-t border-border pt-3">
      {needsFamilyWarning && (
        <p role="alert" className="rounded-lg bg-warning-soft p-2.5 text-xs text-warning">
          Pertemuan ini tidak mendukung pendaftaran keluarga. Hapus centang pertemuan ini atau
          gunakan mode individu.
        </p>
      )}

      {sessions.length > 0 && (
        <div className="space-y-1.5">
          <Label htmlFor={`session-${event.id}`}>Sesi</Label>
          <Select
            value={draft.session_id}
            onValueChange={(value) => onChange({ ...draft, session_id: value })}
          >
            <SelectTrigger id={`session-${event.id}`} className="w-full">
              <SelectValue placeholder="Pilih sesi" />
            </SelectTrigger>
            <SelectContent>
              {sessions.map((session) => (
                <SelectItem key={session.id} value={session.id}>
                  {session.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}

      {event.enable_area_quota && (
        <div className="space-y-1.5">
          <Label htmlFor={`area-${event.id}`}>{familyMode ? 'Area peserta utama' : 'Area'}</Label>
          <Select
            value={draft.area}
            onValueChange={(value) =>
              onChange({ ...draft, area: value as '' | 'ikhwan' | 'akhwat' })
            }
          >
            <SelectTrigger id={`area-${event.id}`} className="w-full">
              <SelectValue placeholder="Pilih area" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ikhwan">Ikhwan</SelectItem>
              <SelectItem value="akhwat">Akhwat</SelectItem>
            </SelectContent>
          </Select>
          {familyMode && (
            <p className="text-xs text-muted-foreground">
              Area anggota tambahan mengikuti pilihan pada daftar anggota keluarga.
            </p>
          )}
        </div>
      )}

      {fields.length > 0 && (
        <DynamicFormFields
          fields={fields}
          answers={draft.answers}
          onChange={(key, value) =>
            onChange({ ...draft, answers: { ...draft.answers, [key]: value } })
          }
        />
      )}
    </div>
  )
}
