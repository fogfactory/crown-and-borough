import { useId, useMemo, useRef, useState } from 'react'

import { Input } from '@/components/ui/input'
import { useLanguage } from '@/i18n/LanguageContext'
import { filterTimezones, timezoneOptions } from '@/lib/rhythm'
import { cn } from '@/lib/utils'

interface TimezoneComboboxProps {
  value: string
  onChange: (timezone: string) => void
}

/**
 * Searchable IANA time zone field (ARIA combobox with a listbox popup): typing
 * filters the list, the arrow keys move through it, Enter picks, Escape closes.
 * What is typed is the value, so an unknown zone is caught by the draft validation.
 */
export function TimezoneCombobox({ value, onChange }: TimezoneComboboxProps) {
  const { t } = useLanguage()
  const id = useId()
  const listId = `${id}-list`
  const listRef = useRef<HTMLUListElement>(null)
  const [open, setOpen] = useState(false)
  // Only typed text narrows the list: opening on a chosen zone shows them all.
  const [filtering, setFiltering] = useState(false)
  const [active, setActive] = useState(0)

  const zones = useMemo(
    () => (filtering ? filterTimezones(value) : timezoneOptions()),
    [filtering, value],
  )
  const current = Math.min(active, Math.max(zones.length - 1, 0))
  const optionId = (index: number) => `${id}-option-${index}`
  const expanded = open

  const reveal = (index: number) => {
    setActive(index)
    listRef.current?.children[index]?.scrollIntoView?.({ block: 'nearest' })
  }
  const show = () => {
    if (open) return
    setOpen(true)
    const selected = timezoneOptions().indexOf(value)
    setActive(Math.max(selected, 0))
    if (selected > 0) {
      // Once the list is rendered, bring the chosen zone into view.
      setTimeout(
        () => listRef.current?.children[selected]?.scrollIntoView?.({ block: 'nearest' }),
        0,
      )
    }
  }
  const close = () => {
    setOpen(false)
    setFiltering(false)
  }
  const choose = (zone: string) => {
    onChange(zone)
    close()
  }

  return (
    <div
      className="relative"
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) close()
      }}
    >
      <label htmlFor={id} className="block space-y-1.5">
        <span className="font-semibold text-ink-700">{t('rhythm.timezone')}</span>
      </label>
      <Input
        id={id}
        type="text"
        role="combobox"
        aria-expanded={expanded}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={
          expanded && zones.length > 0 ? optionId(current) : undefined
        }
        autoComplete="off"
        spellCheck={false}
        value={value}
        className="mt-1.5"
        onFocus={(event) => {
          // Typing replaces the zone instead of extending it.
          event.currentTarget.select()
          show()
        }}
        onClick={show}
        onChange={(event) => {
          onChange(event.target.value)
          setFiltering(true)
          setActive(0)
          setOpen(true)
        }}
        onKeyDown={(event) => {
          if (event.key === 'ArrowDown') {
            event.preventDefault()
            if (!open) show()
            else if (zones.length > 0) reveal((current + 1) % zones.length)
          } else if (event.key === 'ArrowUp') {
            event.preventDefault()
            if (!open) show()
            else if (zones.length > 0) reveal((current - 1 + zones.length) % zones.length)
          } else if (event.key === 'Enter' && open && zones.length > 0) {
            event.preventDefault()
            choose(zones[current])
          } else if (event.key === 'Escape' && open) {
            event.preventDefault()
            close()
          }
        }}
      />
      {open && (
        <ul
          ref={listRef}
          id={listId}
          role="listbox"
          aria-label={t('rhythm.timezoneList')}
          className="absolute z-20 mt-1 max-h-56 w-full overflow-auto rounded-lg border border-line-strong bg-paper-50 py-1 text-sm shadow-lg"
        >
          {zones.length === 0 ? (
            <li role="presentation" className="px-3 py-1.5 text-ink-500">
              {t('rhythm.timezoneNone')}
            </li>
          ) : (
            zones.map((zone, index) => (
              <li
                key={zone}
                id={optionId(index)}
                role="option"
                aria-selected={zone === value}
                // Keep the focus in the field so the blur does not close the list first.
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => choose(zone)}
                className={cn(
                  'cursor-pointer px-3 py-1.5',
                  index === current && 'bg-brass-700/15',
                  zone === value && 'font-semibold text-ink-900',
                )}
              >
                {zone}
              </li>
            ))
          )}
        </ul>
      )}
    </div>
  )
}
