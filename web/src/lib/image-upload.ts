export const IMAGE_ACCEPT = 'image/jpeg,image/png,image/webp'

const MIB = 1024 * 1024

/** Early feedback before an upload; the server checks the content again. Returns '' when valid. */
export function imageFileError(
  file: Pick<File, 'type' | 'size'>,
  maxMiB: number,
  label: string,
): string {
  if (!IMAGE_ACCEPT.split(',').includes(file.type)) {
    return 'Format gambar harus JPG, PNG, atau WebP.'
  }
  if (file.size > maxMiB * MIB) return `Ukuran ${label} maksimal ${maxMiB} MB.`
  return ''
}
