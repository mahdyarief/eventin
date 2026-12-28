import { IconExternalLink } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import type { InputHTMLAttributes } from 'react'

import { Input } from '@/components/ui/input'
import { queries } from '@/lib/api/queries'
import { isSafeGoogleMapsUrl } from '@/lib/maps-url'

interface SpeakerPickerProps {
  speakerId: string
  inputProps: InputHTMLAttributes<HTMLInputElement>
  onSelect: (speakerId: string, displayName?: string) => void
}

export function SpeakerDirectoryPicker({ speakerId, inputProps, onSelect }: SpeakerPickerProps) {
  const { data } = useQuery(queries.speakers.list({ offset: 0, limit: 100, sorted: 'name:asc' }))
  const speakers = data?.data ?? []
  const showManual = speakers.length === 0 || !speakerId

  return (
    <div className="grid min-w-0 gap-2">
      {speakers.length > 0 && (
        <select
          aria-label="Pilih dari direktori pemateri"
          value={speakerId}
          onChange={(e) => {
            const nextId = e.target.value
            const picked = speakers.find((item) => item.id === nextId)
            if (!picked) {
              onSelect('', undefined)
              return
            }
            const displayName = [picked.title.trim(), picked.name.trim()].filter(Boolean).join(' ')
            onSelect(picked.id, displayName)
          }}
        >
          <option value="">Input manual / tanpa tautan direktori</option>
          {speakers.map((item) => {
            const label = [item.title.trim(), item.name.trim()].filter(Boolean).join(' ')
            return (
              <option key={item.id} value={item.id}>
                {label}
              </option>
            )
          })}
        </select>
      )}
      {showManual && <Input {...inputProps} placeholder="Ketik nama pemateri" />}
    </div>
  )
}

interface LocationPickerProps {
  locationId: string
  inputProps: InputHTMLAttributes<HTMLInputElement>
  onSelect: (locationId: string, name?: string, defaultGate?: string) => void
}

export function LocationDirectoryPicker({ locationId, inputProps, onSelect }: LocationPickerProps) {
  const { data } = useQuery(queries.locations.list({ offset: 0, limit: 100, sorted: 'name:asc' }))
  const locations = data?.data ?? []
  const selected = locations.find((item) => item.id === locationId)
  const hasSafeMap = Boolean(selected?.maps_url && isSafeGoogleMapsUrl(selected.maps_url))
  const showManual = locations.length === 0 || !locationId

  return (
    <div className="grid min-w-0 gap-2">
      {locations.length > 0 && (
        <select
          aria-label="Pilih dari direktori lokasi"
          value={locationId}
          onChange={(e) => {
            const nextId = e.target.value
            const picked = locations.find((item) => item.id === nextId)
            if (!picked) {
              onSelect('', undefined, undefined)
              return
            }
            onSelect(picked.id, picked.name, picked.default_gate)
          }}
        >
          <option value="">Input manual / tanpa tautan direktori</option>
          {locations.map((item) => (
            <option key={item.id} value={item.id}>
              {item.name}
            </option>
          ))}
        </select>
      )}
      {showManual && <Input required {...inputProps} placeholder="Ketik nama lokasi" />}
      {hasSafeMap && selected && (
        <a
          href={selected.maps_url}
          target="_blank"
          rel="noopener noreferrer"
          className="inline-flex w-fit items-center gap-1 text-xs font-normal text-primary underline-offset-4 hover:underline"
        >
          <span>Pratinjau Google Maps</span>
          <IconExternalLink className="size-3.5" aria-hidden />
        </a>
      )}
    </div>
  )
}
