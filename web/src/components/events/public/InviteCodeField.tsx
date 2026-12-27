import { useMutation } from '@tanstack/react-query'
import { IconCheck, IconLock } from '@tabler/icons-react'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries } from '@/lib/api/queries/public-events'

interface InviteCodeFieldProps {
  slug: string
  required: boolean
  code: string
  token: string
  inputClassName: string
  onCodeChange: (value: string) => void
}

export function InviteCodeField({
  slug,
  required,
  code,
  token,
  inputClassName,
  onCodeChange,
}: InviteCodeFieldProps) {
  const preview = useMutation(publicEventQueries.previewInvite(slug))

  if (token) {
    return (
      <div className="flex items-center gap-2 rounded-xl border border-[#b7dfd4] bg-[#eef8f5] px-3.5 py-2.5 text-sm text-[#086451]">
        <IconCheck size={18} aria-hidden />
        <span>Tautan undangan terdeteksi dan siap digunakan saat mendaftar.</span>
      </div>
    )
  }

  return (
    <div className="space-y-1.5">
      <label className="block text-sm font-bold">
        <span className="inline-flex items-center gap-1.5">
          <IconLock size={15} aria-hidden />
          Kode undangan{' '}
          {!required && <span className="font-normal text-[#526c66]">(opsional)</span>}
        </span>
        <div className="mt-1.5 flex gap-2">
          <input
            className={inputClassName + ' mt-0 font-mono uppercase'}
            value={code}
            required={required}
            maxLength={32}
            placeholder="Mis. INV-ABCD1234"
            onChange={(e) => {
              onCodeChange(e.target.value.toUpperCase())
              preview.reset()
            }}
          />
          <button
            type="button"
            disabled={!code.trim() || preview.isPending}
            onClick={() => preview.mutate({ code: code.trim() })}
            className="shrink-0 cursor-pointer rounded-xl border border-[#c8d6d1] px-3.5 text-sm font-bold text-[#086451] hover:bg-[#eef8f5] disabled:cursor-not-allowed disabled:opacity-50"
          >
            {preview.isPending ? 'Cek…' : 'Cek'}
          </button>
        </div>
      </label>
      {preview.data && (
        <p className="text-xs font-medium text-[#086451]">
          Undangan valid{preview.data.label ? ` (${preview.data.label})` : ''} · Sisa kuota:{' '}
          {preview.data.remaining_uses}
        </p>
      )}
      {preview.error && (
        <p role="alert" className="text-xs font-medium text-[#982e10]">
          {axiosErrorMessage(preview.error)}
        </p>
      )}
    </div>
  )
}
