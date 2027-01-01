import { IconClock } from '@tabler/icons-react'

interface PendingApprovalViewProps {
  eventTitle: string
  names: string[]
  onBack: () => void
}

export function PendingApprovalView({ eventTitle, names, onBack }: PendingApprovalViewProps) {
  const count = names.length
  return (
    <div className="space-y-4">
      <div className="flex items-start gap-3 rounded-2xl border border-warning/30 bg-warning-soft p-4 text-foreground">
        <IconClock size={22} className="mt-0.5 shrink-0 text-warning" aria-hidden />
        <div className="space-y-1">
          <h2 className="text-lg font-extrabold">Menunggu persetujuan panitia</h2>
          <p className="text-sm text-warning">
            Pendaftaran Anda untuk <strong>{eventTitle}</strong> telah diterima dan sedang ditinjau
            oleh admin. Tiket QR akan diterbitkan dan dikirim ke email Anda setelah disetujui.
          </p>
        </div>
      </div>
      {count > 0 && (
        <div className="rounded-xl border border-border p-3.5 text-sm">
          <p className="mb-1.5 font-bold text-foreground">Peserta terdaftar ({count})</p>
          <ul className="list-inside list-disc space-y-0.5 text-muted-foreground">
            {names.map((name, idx) => (
              <li key={`${name}-${idx}`}>{name}</li>
            ))}
          </ul>
        </div>
      )}
      <button
        type="button"
        onClick={onBack}
        className="block w-full cursor-pointer py-2 text-center text-sm font-bold text-primary underline-offset-4 hover:underline"
      >
        Kembali ke halaman acara
      </button>
    </div>
  )
}
