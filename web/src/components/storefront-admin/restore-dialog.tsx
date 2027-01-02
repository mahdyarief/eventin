import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { restoreDialogCopy } from '@/lib/storefront-revision'

export function RestoreDialog({
  target,
  pending,
  error,
  onClose,
  onConfirm,
  onCloseAutoFocus,
}: {
  target: number | null
  pending: boolean
  error: string | null
  onClose: () => void
  onConfirm: () => void
  onCloseAutoFocus?: (event: Event) => void
}) {
  const copy = restoreDialogCopy(target ?? 0)

  function handleOpenChange(open: boolean) {
    if (open || pending) return
    onClose()
  }

  return (
    <AlertDialog open={target !== null} onOpenChange={handleOpenChange}>
      <AlertDialogContent
        className="w-[calc(100%-2rem)] max-w-lg rounded-lg"
        onCloseAutoFocus={onCloseAutoFocus}
      >
        <AlertDialogHeader>
          <AlertDialogTitle>{copy.title}</AlertDialogTitle>
          <AlertDialogDescription>{copy.description}</AlertDialogDescription>
        </AlertDialogHeader>
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {error}
          </p>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={(event) => {
              event.preventDefault()
              onConfirm()
            }}
          >
            {pending ? 'Memulihkan…' : copy.confirmLabel}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
