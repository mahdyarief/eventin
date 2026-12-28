/** Turns an organizer contact (https URL, email, or phone) into a link, or undefined if unrecognized. */
export function contactLink(contact: string) {
  if (/^https:\/\//i.test(contact)) return contact
  if (/^[^\s@]+@[^\s@]+$/.test(contact)) return 'mailto:' + contact
  if (/^\+?[\d\s()-]+$/.test(contact)) return 'tel:' + contact.replace(/[^\d+]/g, '')
}
