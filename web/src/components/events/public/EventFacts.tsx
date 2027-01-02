import {
  Building2,
  CalendarDays,
  DoorOpen,
  ExternalLink,
  MapPin,
  Mic,
  Ticket,
  Users,
} from 'lucide-react'

import type { PublicEvent } from '@/lib/api/queries/public-events'
import { eventHijriDate, formatEventTime, formatGregorianDate } from '@/lib/event-date'
import { isSafeGoogleMapsUrl } from '@/lib/maps-url'
import { formatPrice } from '@/lib/price'

import { HijriDate } from './HijriDate'

function genderQuota(event: PublicEvent) {
  if (!event.enable_area_quota) return ''
  return [
    event.ikhwan_capacity != null && `Ikhwan ${event.ikhwan_capacity.toLocaleString('id-ID')}`,
    event.akhwat_capacity != null && `Akhwat ${event.akhwat_capacity.toLocaleString('id-ID')}`,
  ]
    .filter(Boolean)
    .join(' · ')
}

export function EventFacts({ event }: { event: PublicEvent }) {
  const mapsUrl =
    event.location_maps_url && isSafeGoogleMapsUrl(event.location_maps_url)
      ? event.location_maps_url
      : ''
  const facts = [
    {
      Icon: CalendarDays,
      label: 'Waktu',
      value: `${formatGregorianDate(event.starts_at, event.timezone)} · ${formatEventTime(event)}`,
      hijri: eventHijriDate(event),
    },
    { Icon: MapPin, label: 'Lokasi', value: event.location, link: mapsUrl },
    { Icon: Ticket, label: 'HTM', value: formatPrice(event.price) },
    { Icon: DoorOpen, label: 'Pintu masuk', value: event.gate },
    { Icon: Mic, label: 'Pemateri', value: event.speaker },
    { Icon: Users, label: 'Kuota peserta', value: genderQuota(event) },
    { Icon: Building2, label: 'Penyelenggara', value: event.organizer_name },
  ]
  return (
    <dl className="mt-6 grid gap-4 text-foreground sm:px-2">
      {facts.map(
        ({ Icon, label, value, link, hijri }) =>
          value && (
            <div key={label} className="grid grid-cols-[auto_1fr] gap-x-3">
              <Icon size={21} className="row-span-2 mt-0.5" aria-hidden />
              <dt className="text-sm text-muted-foreground">{label}</dt>
              {/* dir="auto" per line keeps Arabic honorifics and names in their own direction. */}
              <dd className="font-bold wrap-anywhere" dir="auto">
                {value}
                {hijri && <HijriDate text={hijri} className="mt-2 w-fit rounded-lg px-4 py-2.5" />}
                {link && (
                  <a
                    href={link}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="mt-1 flex w-fit items-center gap-1 text-sm font-semibold text-primary underline-offset-4 hover:underline"
                  >
                    <span>Buka di Google Maps</span>
                    <ExternalLink size={15} aria-hidden />
                  </a>
                )}
              </dd>
            </div>
          ),
      )}
    </dl>
  )
}
