import { useState } from 'react'

/** A boxed section of the winter sheet that opens and closes, closed at first. */
export function Fold({
  id,
  summary,
  children,
}: {
  id: string
  summary: string
  children: React.ReactNode
}) {
  const [open, setOpen] = useState(false)
  return (
    <details
      data-winter-fold={id}
      open={open}
      onToggle={(event) => setOpen(event.currentTarget.open)}
      className="group rounded-md border border-winter-700/30 bg-paper-50 px-2 py-1.5 text-xs text-winter-700"
    >
      <summary className="flex cursor-pointer select-none items-center justify-between font-semibold">
        <span>{summary}</span>
        <span aria-hidden="true" className="transition-transform group-open:rotate-90">
          ›
        </span>
      </summary>
      <div className="mt-1 space-y-1">{children}</div>
    </details>
  )
}
