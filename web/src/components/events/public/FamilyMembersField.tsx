import { IconPlus, IconTrash } from '@tabler/icons-react'

interface FamilyMembersFieldProps {
  members: string[]
  maxAdditional: number
  inputClassName: string
  onChange: (members: string[]) => void
}

export function FamilyMembersField({
  members,
  maxAdditional,
  inputClassName,
  onChange,
}: FamilyMembersFieldProps) {
  function updateMember(index: number, value: string) {
    onChange(members.map((item, i) => (i === index ? value : item)))
  }

  function removeMember(index: number) {
    onChange(members.filter((_, i) => i !== index))
  }

  function addMember() {
    if (members.length >= maxAdditional) return
    onChange([...members, ''])
  }

  const canAdd = members.length < maxAdditional

  return (
    <div className="space-y-3 rounded-2xl border border-[#dbe5df] bg-[#f7faf8] p-4">
      <div className="flex items-center justify-between gap-2">
        <div>
          <p className="text-sm font-bold text-[#163a35]">Anggota keluarga tambahan</p>
          <p className="text-xs text-[#526c66]">
            Setiap anggota mendapat QR dan kode masuk terpisah.
          </p>
        </div>
        <button
          type="button"
          onClick={addMember}
          disabled={!canAdd}
          className="inline-flex shrink-0 cursor-pointer items-center gap-1 rounded-lg border border-[#086451] bg-white px-2.5 py-1.5 text-xs font-bold text-[#086451] hover:bg-[#edf6f3] disabled:cursor-not-allowed disabled:opacity-50"
        >
          <IconPlus size={15} aria-hidden />
          Tambah
        </button>
      </div>

      {members.length > 0 && (
        <div className="space-y-2.5">
          {members.map((name, index) => (
            <div key={index} className="flex items-end gap-2">
              <label className="block min-w-0 flex-1 text-sm font-bold">
                Nama anggota #{index + 2}
                <input
                  className={inputClassName}
                  value={name}
                  onChange={(e) => updateMember(index, e.target.value)}
                  required
                  maxLength={150}
                  pattern=".*\S.*"
                  placeholder="Nama lengkap anggota"
                />
              </label>
              <button
                type="button"
                aria-label={`Hapus anggota #${index + 2}`}
                onClick={() => removeMember(index)}
                className="mb-1 flex size-11 shrink-0 cursor-pointer items-center justify-center rounded-xl border border-[#dbe5df] bg-white text-[#982e10] hover:bg-[#fff0ea]"
              >
                <IconTrash size={17} aria-hidden />
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
