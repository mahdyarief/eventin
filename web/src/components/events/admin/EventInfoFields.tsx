import { Input } from '@/components/ui/input'

interface EventInfoFieldsProps {
  subtitle: string
  organizerName: string
  price: string
  onSubtitleChange: (value: string) => void
  onOrganizerNameChange: (value: string) => void
  onPriceChange: (value: string) => void
}

const MAX_LENGTH = 250
const MAX_PRICE = 2_147_483_647 // the server stores a 32-bit integer

/** Optional facts shown on the public page. */
export function EventInfoFields({
  subtitle,
  organizerName,
  price,
  onSubtitleChange,
  onOrganizerNameChange,
  onPriceChange,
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
      <label>
        HTM / Harga (Rp)
        <Input
          type="number"
          inputMode="numeric"
          min={0}
          max={MAX_PRICE}
          step={1}
          value={price}
          onChange={(e) => onPriceChange(e.target.value)}
          placeholder="50000"
        />
        <span className="text-xs font-normal text-muted-foreground">
          Isi angka tanpa titik. 0 = Gratis.
        </span>
      </label>
    </div>
  )
}
