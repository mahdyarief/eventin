import { Input } from '@/components/ui/input'

interface EventInfoFieldsProps {
  subtitle: string
  organizerName: string
  onSubtitleChange: (value: string) => void
  onOrganizerNameChange: (value: string) => void
}

const MAX_LENGTH = 250

/** Optional facts shown on the public page exactly as the organizer wrote them. */
export function EventInfoFields({
  subtitle,
  organizerName,
  onSubtitleChange,
  onOrganizerNameChange,
}: EventInfoFieldsProps) {
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @xl:grid-cols-2">
      <label>
        Tema / subjudul (opsional)
        <Input
          dir="auto"
          maxLength={MAX_LENGTH}
          value={subtitle}
          onChange={(e) => onSubtitleChange(e.target.value)}
          placeholder="Menyambut Ramadan dengan Ilmu"
        />
      </label>
      <label>
        Penyelenggara (opsional)
        <Input
          dir="auto"
          maxLength={MAX_LENGTH}
          value={organizerName}
          onChange={(e) => onOrganizerNameChange(e.target.value)}
          placeholder="Nama majelis atau panitia"
        />
      </label>
    </div>
  )
}
