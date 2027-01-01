/** Admission price (HTM) in whole rupiah; 0 or missing means free. */
export function formatPrice(price?: number): string {
  return price ? `Rp${price.toLocaleString('id-ID')}` : 'Gratis'
}
