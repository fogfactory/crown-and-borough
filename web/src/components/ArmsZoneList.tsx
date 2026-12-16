import { useEffect, useId, useRef, useState } from 'react'
import { IconGripVertical, IconX } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'

export type Zone = 'ranked' | 'indifferent' | 'last'

/** The two explicit lists: whatever is in neither is indifferent. */
export interface ZoneState<T extends string> {
  ranked: T[]
  last: T[]
}

/**
 * The three zones of a catalogue. A value that is "last by default" (the
 * absence of a charge) is not selected unless ranked: it is never indifferent.
 */
export function zonesOf<T extends string>(
  catalog: readonly T[],
  { ranked, last }: ZoneState<T>,
  lastByDefault?: T,
): Record<Zone, T[]> {
  const rankedList = ranked.filter((id) => catalog.includes(id))
  const lastList = last.filter((id) => catalog.includes(id) && !rankedList.includes(id))
  if (
    lastByDefault &&
    !rankedList.includes(lastByDefault) &&
    !lastList.includes(lastByDefault)
  ) {
    lastList.push(lastByDefault)
  }
  return {
    ranked: rankedList,
    last: lastList,
    indifferent: catalog.filter(
      (id) => !rankedList.includes(id) && !lastList.includes(id),
    ),
  }
}

/**
 * Moves a card to a zone: at `index` among the ranked (the end by default),
 * at the end of the others. A card that is last by default cannot become
 * indifferent: it goes to the last zone.
 */
export function moveCard<T extends string>(
  state: ZoneState<T>,
  id: T,
  zone: Zone,
  index?: number,
  lastByDefault?: T,
): ZoneState<T> {
  const ranked = state.ranked.filter((entry) => entry !== id)
  const last = state.last.filter((entry) => entry !== id)
  const target = id === lastByDefault && zone === 'indifferent' ? 'last' : zone
  if (target === 'ranked') {
    ranked.splice(Math.max(0, Math.min(index ?? ranked.length, ranked.length)), 0, id)
  } else if (target === 'last') {
    last.push(id)
  }
  return { ranked, last }
}

/** Where a card is released: a zone, and for the ranked zone an index. */
interface DropTarget {
  zone: Zone
  index: number
}

function Card({
  id,
  zone,
  rank,
  label,
  nameLabel,
  swatch,
  onClick,
  onExclude,
  onGripKey,
  onHandleDown,
  onHandleMove,
  onHandleUp,
  dropBefore,
  dragging,
}: {
  id: string
  zone: Zone
  rank: number
  label: string
  /** What a click on the name does, for assistive technology. */
  nameLabel: string
  swatch: React.ReactNode
  onClick: () => void
  onExclude: () => void
  onGripKey: (event: React.KeyboardEvent) => void
  onHandleDown: (event: React.PointerEvent) => void
  onHandleMove: (event: React.PointerEvent) => void
  onHandleUp: (event: React.PointerEvent) => void
  dropBefore: boolean
  dragging: boolean
}) {
  const { t } = useLanguage()
  const gripProps = {
    'data-drag-handle': true,
    className:
      'flex cursor-grab touch-none select-none items-center px-0.5 py-1 text-ink-500',
    onPointerDown: onHandleDown,
    onPointerMove: onHandleMove,
    onPointerUp: onHandleUp,
    onPointerCancel: onHandleUp,
  }
  return (
    <li
      data-card-id={id}
      className={`rounded-md border bg-paper-50 text-sm text-ink-900 ${dropBefore ? 'border-l-4 border-l-brass-700' : ''} ${dragging ? 'opacity-40' : ''} ${zone === 'ranked' ? 'border-brass-700' : 'border-line'}`}
    >
      <div className="flex items-center">
        {zone === 'ranked' ? (
          <button
            type="button"
            data-card-grip
            aria-label={t('lobby.armsGrip', { name: label, rank })}
            onKeyDown={onGripKey}
            {...gripProps}
          >
            <IconGripVertical aria-hidden="true" className="size-4" />
          </button>
        ) : (
          <span role="presentation" {...gripProps}>
            <IconGripVertical aria-hidden="true" className="size-4" />
          </span>
        )}
        <button
          type="button"
          data-card-main
          aria-label={nameLabel}
          onClick={onClick}
          className="flex items-center gap-1.5 py-1 pr-1.5 hover:bg-paper-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-700"
        >
          {zone === 'ranked' && (
            <span
              className="label-caps text-2xs font-bold text-brass-700"
              aria-hidden="true"
            >
              {rank}
            </span>
          )}
          {swatch}
          <span>{label}</span>
        </button>
        {zone !== 'last' && (
          <button
            type="button"
            data-card-exclude
            aria-label={t('lobby.armsExclude', { name: label })}
            onClick={onExclude}
            className="px-1 py-1 text-ink-500 hover:text-ink-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brass-700"
          >
            <IconX aria-hidden="true" className="size-3.5" />
          </button>
        )}
      </div>
    </li>
  )
}

/**
 * One contended list (tinctures or charges) as cards in three zones: ranked
 * (numbered, the order is the preference), indifferent (acceptable, the
 * default) and not selected (a last resort). A click moves a card to the end
 * of the ranking, or back; cards can be dragged between zones and within the
 * ranking (a pointer drag from the grip, which keeps touch scrolling alive);
 * a cross sends a card to not selected, and the grip of a ranked card moves
 * it with the arrow keys; every move is announced.
 */
export function ArmsZoneList<T extends string>({
  legend,
  catalog,
  state,
  onChange,
  label,
  swatch,
  lastByDefault,
}: {
  legend: string
  catalog: readonly T[]
  state: ZoneState<T>
  onChange: (state: ZoneState<T>) => void
  label: (id: T) => string
  swatch: (id: T) => React.ReactNode
  /** A card that is not selected unless ranked, never indifferent. */
  lastByDefault?: T
}) {
  const { t } = useLanguage()
  const rootRef = useRef<HTMLFieldSetElement>(null)
  const idPrefix = useId()
  const zones = zonesOf(catalog, state, lastByDefault)
  const [announcement, setAnnouncement] = useState('')
  const [focus, setFocus] = useState<{ id: T; part: 'main' | 'grip' } | null>(null)
  const [drag, setDrag] = useState<{
    id: T
    x: number
    y: number
    target: DropTarget | null
  } | null>(null)

  // After a move the card is a new element: give it the focus back.
  useEffect(() => {
    if (focus === null) return
    rootRef.current
      ?.querySelector<HTMLElement>(
        `[data-card-id="${focus.id}"] [data-card-${focus.part}]`,
      )
      ?.focus()
    setFocus(null)
  }, [focus, state])

  const apply = (id: T, zone: Zone, index?: number, part: 'main' | 'grip' = 'main') => {
    const next = moveCard(state, id, zone, index, lastByDefault)
    onChange(next)
    const after = zonesOf(catalog, next, lastByDefault)
    const name = label(id)
    setAnnouncement(
      after.ranked.includes(id)
        ? t('lobby.armsAnnounceRanked', {
            name,
            rank: after.ranked.indexOf(id) + 1,
            total: after.ranked.length,
          })
        : after.last.includes(id)
          ? t('lobby.armsAnnounceLast', { name })
          : t('lobby.armsAnnounceIndifferent', { name }),
    )
    setFocus({ id, part })
  }

  const click = (id: T, zone: Zone) => {
    // Indifferent joins the end of the ranking; anything else is relaxed.
    if (zone === 'indifferent') return apply(id, 'ranked')
    if (id === lastByDefault) return apply(id, zone === 'ranked' ? 'last' : 'ranked')
    apply(id, 'indifferent')
  }

  const exclude = (id: T) => apply(id, 'last')

  const gripKey = (id: T) => (event: React.KeyboardEvent) => {
    const step = { ArrowUp: -1, ArrowLeft: -1, ArrowDown: 1, ArrowRight: 1 }[event.key]
    if (step === undefined) return
    event.preventDefault()
    const at = zones.ranked.indexOf(id)
    const to = Math.max(0, Math.min(zones.ranked.length - 1, at + step))
    if (to !== at) apply(id, 'ranked', to, 'grip')
  }

  const nameLabel = (id: T, zone: Zone) =>
    zone === 'ranked' && id !== lastByDefault
      ? t('lobby.armsMakeIndifferent', { name: label(id) })
      : zone === 'ranked'
        ? t('lobby.armsExclude', { name: label(id) })
        : t('lobby.armsRankIt', { name: label(id) })

  const targetAt = (id: T, x: number, y: number): DropTarget | null => {
    const hit = document.elementFromPoint?.(x, y)
    const zoneEl = hit?.closest<HTMLElement>('[data-zone]')
    if (!zoneEl || !rootRef.current?.contains(zoneEl)) return null
    const zone = zoneEl.dataset.zone as Zone
    if (zone !== 'ranked') return { zone, index: 0 }
    const others = zones.ranked.filter((entry) => entry !== id)
    const cardEl = hit?.closest<HTMLElement>('[data-card-id]')
    const overId = cardEl?.dataset.cardId as T | undefined
    if (!cardEl || overId === undefined || overId === id) {
      return { zone, index: cardEl ? zones.ranked.indexOf(id) : others.length }
    }
    const rect = cardEl.getBoundingClientRect()
    const after = x > rect.left + rect.width / 2
    return { zone, index: others.indexOf(overId) + (after ? 1 : 0) }
  }

  const handleDown = (id: T) => (event: React.PointerEvent) => {
    if (event.pointerType === 'mouse' && event.button !== 0) return
    event.currentTarget.setPointerCapture?.(event.pointerId)
    setDrag({ id, x: event.clientX, y: event.clientY, target: null })
  }
  const handleMove = (id: T) => (event: React.PointerEvent) => {
    if (drag?.id !== id) return
    setDrag({
      id,
      x: event.clientX,
      y: event.clientY,
      target: targetAt(id, event.clientX, event.clientY),
    })
  }
  const handleUp = (id: T) => (event: React.PointerEvent) => {
    if (drag?.id !== id) return
    const target =
      event.type === 'pointercancel' ? null : targetAt(id, event.clientX, event.clientY)
    // A press on the grip that never moved (no target seen) is not a drop.
    const moved = drag.target !== null
    setDrag(null)
    if (target && moved)
      apply(id, target.zone, target.zone === 'ranked' ? target.index : undefined)
  }

  const zoneTitle: Record<Zone, string> = {
    ranked: t('lobby.armsZoneRanked'),
    indifferent: t('lobby.armsZoneIndifferent'),
    last: t('lobby.armsZoneLast'),
  }
  const zoneHint: Record<Zone, string> = {
    ranked: t('lobby.armsZoneRankedHint'),
    indifferent: t('lobby.armsZoneIndifferentHint'),
    last: t('lobby.armsZoneLastHint'),
  }
  const pristine =
    zones.ranked.length === 0 && zones.last.length === (lastByDefault ? 1 : 0)

  return (
    <fieldset ref={rootRef} className="space-y-2" data-arms-axis={legend}>
      <legend className="flex w-full flex-wrap items-center gap-3 font-display text-base font-semibold text-ink-900">
        {legend}
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={pristine}
          onClick={() => onChange({ ranked: [], last: [] })}
        >
          {t('lobby.armsReset')}
        </Button>
      </legend>
      {(['ranked', 'indifferent', 'last'] as const).map((zone) => (
        <section
          key={zone}
          data-zone={zone}
          aria-labelledby={`${idPrefix}-${zone}`}
          className={`rounded-md border border-dashed p-2 ${drag?.target?.zone === zone ? 'border-brass-700 bg-paper-200' : 'border-line'}`}
        >
          <h3 id={`${idPrefix}-${zone}`} className="text-xs font-semibold text-ink-700">
            {zoneTitle[zone]} ({zones[zone].length})
            <span className="ml-2 font-normal text-ink-500">{zoneHint[zone]}</span>
          </h3>
          {(() => {
            const Tag = zone === 'ranked' ? 'ol' : 'ul'
            return (
              <Tag className="mt-1 flex min-h-8 flex-wrap items-start gap-1.5">
                {zones[zone].length === 0 && (
                  <li className="list-none self-center px-1 text-xs italic text-ink-500">
                    {t('lobby.armsDropHere')}
                  </li>
                )}
                {zones[zone].map((id, position) => (
                  <Card
                    key={id}
                    id={id}
                    zone={zone}
                    rank={position + 1}
                    label={label(id)}
                    swatch={swatch(id)}
                    nameLabel={nameLabel(id, zone)}
                    onClick={() => click(id, zone)}
                    onExclude={() => exclude(id)}
                    onGripKey={gripKey(id)}
                    onHandleDown={handleDown(id)}
                    onHandleMove={handleMove(id)}
                    onHandleUp={handleUp(id)}
                    dragging={drag?.id === id}
                    dropBefore={
                      zone === 'ranked' &&
                      drag?.target?.zone === 'ranked' &&
                      drag.id !== id &&
                      zones.ranked.filter((entry) => entry !== drag.id)[
                        drag.target.index
                      ] === id
                    }
                  />
                ))}
              </Tag>
            )
          })()}
        </section>
      ))}
      <p className="sr-only" role="status" aria-live="polite">
        {announcement}
      </p>
      {drag && (
        <div
          aria-hidden="true"
          className="pointer-events-none fixed z-50 rounded-md border border-brass-700 bg-paper-50 px-2 py-1 text-sm shadow-md"
          style={{ left: drag.x + 8, top: drag.y + 8 }}
        >
          {label(drag.id)}
        </div>
      )}
    </fieldset>
  )
}
