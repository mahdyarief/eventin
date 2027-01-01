import SimpleAlertDialog from '@/components/block/common/simple-alert-dialog'

interface SeriesDeleteDialogProps {
  title: string
  onClose: () => void
  onConfirm: () => void
}

/** Mount it to ask; it reports back through onClose. */
export function SeriesDeleteDialog({ title, onClose, onConfirm }: SeriesDeleteDialogProps) {
  return (
    <SimpleAlertDialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`Hapus seri "${title}"?`}
      description="Seri yang memiliki riwayat selesai, check-in, atau sertifikat tidak dapat dihapus."
      confirmText="Hapus seri"
      onConfirm={onConfirm}
    />
  )
}
