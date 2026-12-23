import { useMemo, useRef, useState } from 'react'

import type { MapLinks } from '@/components/MapLinks'
import { FOCUS_FRAME_PADDING, type EventMarks, type MapFrame } from '@/lib/map-frame'
import type { MapData, StateData } from '@/types'

interface MapLinkStateOptions {
  map: MapData | null
  state: StateData | null
  /** Selected territory of the page. */
  selectedId: string | null
  /** Frame the page shows by default (phones: the viewer's territories). */
  baseFrame?: MapFrame
  /** Selects a territory, as a click on the map would. */
  onSelect: (territory: string) => void
  /**
   * Called when a link or a report event asks to see the map (phones switch
   * to the map); a code typed in an order leaves the view as it is.
   */
  onShowMap?: () => void
}

interface MapLinkState {
  links: MapLinks
  /** Frame to hand to the map: the last followed link, else the base frame. */
  frame?: MapFrame
  /** What a hovered link or card lights: territories and arrows. */
  highlighted: EventMarks
  selectedNoble: string | null
  /** Report event drawn on the map, until the selection changes. */
  eventMarks: EventMarks | null
}

const NO_MARKS: EventMarks = { territories: [] }

function toMarks(what: string | string[] | EventMarks | null): EventMarks {
  if (what === null) return NO_MARKS
  if (typeof what === 'string') return { territories: [what] }
  return Array.isArray(what) ? { territories: what } : what
}

function sameNumbers(a: number[] = [], b: number[] = []): boolean {
  return a.length === b.length && a.every((value, index) => value === b[index])
}

function sameMarks(a: EventMarks, b: EventMarks): boolean {
  const arrows = (marks: EventMarks) => marks.arrows ?? []
  return (
    sameNumbers(a.winterLines, b.winterLines) &&
    a.territories.length === b.territories.length &&
    a.territories.every((id, index) => id === b.territories[index]) &&
    arrows(a).length === arrows(b).length &&
    arrows(a).every(
      ([from, to], index) => from === arrows(b)[index][0] && to === arrows(b)[index][1],
    )
  )
}

interface Focus {
  frame: MapFrame
  noble?: string
  /** Base frame current when the link was followed. */
  baseKey?: string | number
}

/**
 * Map side of the links written in the report and the command post
 * (charte-graphique.md § Identifiants et liens vers la carte): following a
 * link frames the map on the territory and selects it, a noble's pawn gets
 * the selection halo, and hovering a link lights its territory.
 */
export function useMapLinkState({
  map,
  state,
  selectedId,
  baseFrame,
  onSelect,
  onShowMap,
}: MapLinkStateOptions): MapLinkState {
  const [focus, setFocus] = useState<Focus | null>(null)
  const [highlighted, setHighlighted] = useState<EventMarks>(NO_MARKS)
  const [shown, setShown] = useState<{
    marks: EventMarks
    selectedId: string | null
    turn: number | undefined
  } | null>(null)
  const followed = useRef(0)
  // Latest page values, read when a link is followed, so the context value
  // stays the same object between renders.
  const latest = useRef({
    baseKey: baseFrame?.key,
    onSelect,
    onShowMap,
    selectedId,
    turn: state?.turn,
  })
  latest.current = {
    baseKey: baseFrame?.key,
    onSelect,
    onShowMap,
    selectedId,
    turn: state?.turn,
  }

  const territoryNames = useMemo(
    () =>
      new Map(
        (map?.territories ?? []).map((territory) => [territory.id, territory.name]),
      ),
    [map],
  )
  const regions = useMemo(
    () =>
      new Map((map?.regions ?? []).map((region) => [region.seed, region.territories])),
    [map],
  )
  const nobles = useMemo(
    () => new Map((state?.nobles ?? []).map((noble) => [noble.code, noble])),
    [state],
  )
  const deceased = useMemo(
    () => new Map((state?.deceased ?? []).map((noble) => [noble.code, noble.name])),
    [state],
  )

  const links = useMemo<MapLinks>(() => {
    const frameOn = (territories: string[], prefix: 'link' | 'event', noble?: string) => {
      followed.current += 1
      setFocus({
        frame: {
          territories,
          key: `${prefix}:${followed.current}`,
          padding: FOCUS_FRAME_PADDING,
        },
        noble,
        baseKey: latest.current.baseKey,
      })
      setHighlighted(NO_MARKS)
    }
    const select = (territory: string, noble?: string) => {
      frameOn([territory], 'link', noble)
      setShown(null)
      latest.current.onSelect(territory)
    }
    return {
      focus: (territory, noble) => {
        select(territory, noble)
        latest.current.onShowMap?.()
      },
      follow: (territory) => select(territory),
      showEvent: (marks) => {
        if (marks.territories.length === 0) return
        frameOn(marks.territories, 'event')
        setShown({
          marks,
          selectedId: latest.current.selectedId,
          turn: latest.current.turn,
        })
        latest.current.onShowMap?.()
      },
      highlight: (what) =>
        setHighlighted((current) => {
          const next = toMarks(what)
          // mouseover repeats while the pointer crosses a card: keep the
          // same object so the map does not render again.
          return sameMarks(current, next) ? current : next
        }),
      regionTerritories: (seed) => regions.get(seed) ?? [seed],
      hasTerritory: (id) => territoryNames.has(id),
      territoryName: (id) => territoryNames.get(id),
      nobleName: (code) => nobles.get(code)?.name ?? deceased.get(code),
      nobleTerritory: (code) => {
        const location = nobles.get(code)?.location
        return location && territoryNames.has(location) ? location : undefined
      },
      isDeceased: (code) => deceased.has(code),
    }
  }, [territoryNames, regions, nobles, deceased])

  // A new base frame (another game or hotseat player) supersedes the link.
  const current = focus && focus.baseKey === baseFrame?.key ? focus : null
  return {
    links,
    frame: current?.frame ?? baseFrame,
    highlighted,
    // The event stays drawn until the selection or the turn changes.
    eventMarks:
      shown && shown.selectedId === selectedId && shown.turn === state?.turn
        ? shown.marks
        : null,
    selectedNoble:
      current?.noble && selectedId === current.frame.territories[0]
        ? current.noble
        : null,
  }
}
