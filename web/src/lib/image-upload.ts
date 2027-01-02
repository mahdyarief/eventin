const MIB = 1024 * 1024

export interface ImageRule {
  accept: string
  formats: string
  maxMiB: number
  label: string
}

export const BANNER_RULE: ImageRule = {
  accept: 'image/jpeg,image/png,image/webp',
  formats: 'JPG, PNG, atau WebP',
  maxMiB: 3,
  label: 'poster atau banner',
}

// No WebP: the server decodes site images and has no WebP decoder.
export const SITE_IMAGE_RULE: ImageRule = {
  accept: 'image/jpeg,image/png',
  formats: 'JPG atau PNG',
  maxMiB: 2,
  label: 'gambar',
}

/** Early feedback before an upload; the server checks the content again. Returns '' when valid. */
export function imageFileError(file: Pick<File, 'type' | 'size'>, rule: ImageRule): string {
  if (!rule.accept.split(',').includes(file.type)) {
    return `Format gambar harus ${rule.formats}.`
  }
  if (file.size > rule.maxMiB * MIB) return `Ukuran ${rule.label} maksimal ${rule.maxMiB} MB.`
  return ''
}
