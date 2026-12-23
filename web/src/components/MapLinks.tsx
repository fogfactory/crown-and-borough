import { createContext, useContext, useEffect, useRef, type ReactNode } from 'react'

import { useLanguage } from '@/i18n/LanguageContext'
import type { EventMarks } from '@/lib/map-frame'
import { cn } from '@/lib/utils'

/**
 * What a page offers to the names it writes outside the order sheets
 * (charte-graphique.md § Identifiants et liens vers la carte): framing and
 * selecting a territory on the map, and lighting it while a link is hovered.
 */
export interface MapLinks {
  /** Frames and selects the territory; `noble` also gets the pawn halo. */
  focus: (territory: string, noble?: string) => void
  /**
   * Frames and selects the territory a player types in an order, staying in
   * the current view: phones keep their Orders tab (charte-graphique.md
   * § Saisie des ordres).
   */
  follow: (territory: string) => void
  /**
   * Frames the map on a report event and draws it there until the next
   * selection (charte-graphique.md § Rapport de tour).
   */
  showEvent: (marks: EventMarks) => void
  /**
   * Lights a territory, several, or a whole event (territories and the arrows
   * between them) on the map, or nothing with null.
   */
  highlight: (what: string | string[] | EventMarks | null) => void
  /** Territories of the region seeded at a territory; the seed alone if none. */
  regionTerritories: (seed: string) => string[]
  /** Whether the territory exists on the map. */
  hasTerritory: (territory: string) => boolean
  /** Commune name of a territory. */
  territoryName: (territory: string) => string | undefined
  /** Full name of a noble the viewer knows, living or dead. */
  nobleName: (code: string) => string | undefined
  /** Territory where the viewer knows the noble stands, if any. */
  nobleTerritory: (code: string) => string | undefined
  /** Whether the noble is dead. */
  isDeceased: (code: string) => boolean
}

const MapLinksContext = createContext<MapLinks | null>(null)

export function MapLinksProvider({
  value,
  children,
}: {
  value: MapLinks | null
  children: ReactNode
}) {
  return <MapLinksContext.Provider value={value}>{children}</MapLinksContext.Provider>
}

export function useMapLinks(): MapLinks | null {
  return useContext(MapLinksContext)
}

/** A code after a full label: « Rochevent (RVE) ». */
export function CodeTag({ code }: { code: string }) {
  return <span className="font-mono text-[0.9em] text-ink-500">({code})</span>
}

const LINK_CLASS =
  'inline cursor-pointer rounded-sm p-0 text-left text-inherit underline decoration-brass-700 decoration-dotted underline-offset-2 hover:decoration-solid focus-visible:decoration-solid'

/**
 * Lights territories on the map for as long as the caller says so, and puts
 * them out if the caller unmounts while they are lit.
 */
export function useMapHighlight() {
  const links = useMapLinks()
  const lit = useRef(false)
  const linksRef = useRef(links)
  linksRef.current = links
  useEffect(
    () => () => {
      if (lit.current) linksRef.current?.highlight(null)
    },
    [],
  )
  return {
    on: (what: string | string[] | EventMarks) => {
      lit.current = true
      links?.highlight(what)
    },
    off: () => {
      lit.current = false
      links?.highlight(null)
    },
    /** The caller is done lighting, as when a followed link takes over. */
    release: () => {
      lit.current = false
    },
  }
}

/**
 * A link to the map. One territory: following it frames and selects it (with
 * the noble's halo). Several: following it frames them together and draws
 * them, selecting none.
 */
function MapLink({
  territory,
  lights,
  noble,
  children,
}: {
  territory: string | string[]
  /** Territories lit while hovered, when more than the linked one. */
  lights?: string[]
  noble?: string
  children: ReactNode
}) {
  const links = useMapLinks()
  const light = useMapHighlight()
  if (!links) return <span>{children}</span>
  const lit = lights ?? territory
  return (
    <button
      type="button"
      data-map-link={typeof territory === 'string' ? territory : territory.join(' ')}
      className={LINK_CLASS}
      onClick={() => {
        light.release()
        if (typeof territory === 'string') links.focus(territory, noble)
        else links.showEvent({ territories: territory })
      }}
      onMouseEnter={() => light.on(lit)}
      onMouseLeave={light.off}
      onFocus={() => light.on(lit)}
      onBlur={light.off}
    >
      {children}
    </button>
  )
}

/**
 * A name a player wrote (chat), kept as written and linked to the map: a
 * commune frames its territory, a noble the territory where it stands. A name
 * borne by several (homonymous nobles, or a noble and a commune) lights all
 * their territories and frames them together. Without a known place, it stays
 * text.
 */
export function MapMention({
  territory,
  nobles,
  children,
}: {
  territory?: string
  nobles: string[]
  children: ReactNode
}) {
  const links = useMapLinks()
  if (!links) return <>{children}</>
  const own = territory && links.hasTerritory(territory) ? territory : undefined
  const located = nobles.flatMap((code) => {
    const at = links.nobleTerritory(code)
    return at ? [{ code, at }] : []
  })
  const territories = [...new Set([own, ...located.map((noble) => noble.at)])].filter(
    (id): id is string => id !== undefined,
  )
  if (territories.length === 0) return <>{children}</>
  if (territories.length > 1) return <MapLink territory={territories}>{children}</MapLink>
  // A lone noble gets its halo; a commune, even with a noble standing there, does not.
  const noble = !own && located.length === 1 ? located[0].code : undefined
  return (
    <MapLink territory={territories[0]} noble={noble}>
      {children}
    </MapLink>
  )
}

/**
 * A territory written in full without a link, « Rochevent (RVE) »; the code
 * alone when its name is unknown (charte-graphique.md § Identifiants et liens
 * vers la carte).
 */
export function TerritoryLabel({ id, name }: { id: string; name?: string }) {
  const links = useMapLinks()
  const fullName = name ?? links?.territoryName(id)
  return fullName ? (
    <>
      {fullName} <CodeTag code={id} />
    </>
  ) : (
    <>{id}</>
  )
}

/** A territory written in full, « Rochevent (RVE) », linked to the map. */
export function TerritoryRef({
  id,
  name,
  lights,
  className,
}: {
  id: string
  /** Commune name; the code alone when unknown. */
  name?: string
  /** A region's territories: all of them light up, the seat stays the target. */
  lights?: string[]
  className?: string
}) {
  const links = useMapLinks()
  const label = (
    <span className={className}>
      <TerritoryLabel id={id} name={name} />
    </span>
  )
  if (!links?.hasTerritory(id)) return label
  return (
    <MapLink territory={id} lights={lights}>
      {label}
    </MapLink>
  )
}

/**
 * A region written as its seed territory, « Rochepierre (RPI) »: hovering the
 * link lights the whole region, following it selects the seed.
 */
export function RegionRef({ id, name }: { id: string; name?: string }) {
  const links = useMapLinks()
  return <TerritoryRef id={id} name={name} lights={links?.regionTerritories(id)} />
}

/**
 * A region written as a label of the caller's own (a bishopric name): the
 * link lights the whole region on hover and frames its seed territory.
 */
export function RegionLabel({
  seed,
  className,
  children,
}: {
  seed: string
  className?: string
  children: ReactNode
}) {
  const links = useMapLinks()
  const label = <span className={className}>{children}</span>
  if (!links?.hasTerritory(seed)) return label
  return (
    <MapLink territory={seed} lights={links.regionTerritories(seed)}>
      {label}
    </MapLink>
  )
}

/**
 * A noble written in full, « Rainaud de Rochevent (RAI) », linked to the
 * territory where it stands. A dead noble, or one whose position the viewer
 * does not know, stays plain text with a tooltip.
 */
export function NobleRef({
  code,
  name,
  className,
}: {
  code: string
  name?: string
  className?: string
}) {
  const { t } = useLanguage()
  const links = useMapLinks()
  const fullName = name ?? links?.nobleName(code)
  const label = fullName ? (
    <>
      {fullName} <CodeTag code={code} />
    </>
  ) : (
    code
  )
  if (!links) return <span className={className}>{label}</span>
  const territory = links.nobleTerritory(code)
  if (links.isDeceased(code) || !territory) {
    return (
      <span
        className={cn(className, 'cursor-help')}
        title={t(links.isDeceased(code) ? 'links.deceased' : 'links.positionUnknown')}
      >
        {label}
      </span>
    )
  }
  return (
    <MapLink territory={territory} noble={code}>
      <span className={className}>{label}</span>
    </MapLink>
  )
}

/**
 * The handlers that light `what` on the map while an element is hovered or
 * focused, and clear it when the pointer or the focus leaves.
 */
export function lightOnHover(
  links: MapLinks | null,
  what: Parameters<MapLinks['highlight']>[0],
) {
  const light = () => links?.highlight(what)
  const clear = () => links?.highlight(null)
  return { onMouseEnter: light, onFocus: light, onMouseLeave: clear, onBlur: clear }
}

/** `TerritoryLabel` as plain text, for an accessible name. */
export function territoryText(links: MapLinks | null, id: string): string {
  const name = links?.territoryName(id)
  return name ? `${name} (${id})` : id
}
