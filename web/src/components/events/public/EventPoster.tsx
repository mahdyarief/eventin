import { XIcon, ZoomIn } from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'

/** The uploaded picture, never cropped: posters carry text up to their edges. */
export function EventPoster({ src, eventTitle }: { src: string; eventTitle: string }) {
  const label = `Poster ${eventTitle}`
  return (
    <Dialog>
      <DialogTrigger asChild>
        {/* The size of the picture is unknown until it loads, so the frame has a fixed height. */}
        <Button
          variant="ghost"
          className="mt-4 flex h-72 w-full cursor-zoom-in flex-col gap-0 overflow-hidden rounded-3xl bg-muted px-3 pt-3 pb-0 sm:h-96"
        >
          <img src={src} alt={label} className="min-h-0 w-full flex-1 object-contain" />
          <span className="flex h-10 shrink-0 items-center gap-1.5 font-semibold">
            <ZoomIn size={16} aria-hidden />
            Perbesar
          </span>
        </Button>
      </DialogTrigger>
      <DialogContent
        aria-describedby={undefined}
        showCloseButton={false}
        className="w-max min-w-[min(20rem,calc(100%-1rem))] max-w-[calc(100%-1rem)] gap-3 p-3 sm:max-w-[calc(100%-2rem)]"
      >
        {/* w-0 min-w-full: the picture sets the width of the dialog, not a long title. */}
        <DialogHeader className="min-h-11 w-0 min-w-full justify-center pr-14 text-left">
          <DialogTitle className="line-clamp-2 leading-snug wrap-anywhere" dir="auto">
            {label}
          </DialogTitle>
        </DialogHeader>
        <img
          src={src}
          alt={label}
          className="mx-auto h-auto max-h-[calc(100dvh-8rem)] w-auto max-w-full"
        />
        {/* The shared close button is 36px; public pages need a 44px target. */}
        <DialogClose asChild>
          <Button variant="ghost" size="icon" className="absolute top-3 right-3 size-11">
            <XIcon />
            <span className="sr-only">Tutup</span>
          </Button>
        </DialogClose>
      </DialogContent>
    </Dialog>
  )
}
