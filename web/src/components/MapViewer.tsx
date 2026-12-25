import {
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from 'react'

import {
  LEGEND_SECTIONS,
  LEGEND_TOGGLE_ICONS,
  MapLegend,
  TERRAIN_LABEL_KEYS,
  type LegendSectionId,
} from '@/components/MapLegend'
import { MapControls } from '@/components/MapControls'
import { HeraldryDefs, armyBearerFoot } from '@/components/MapHeraldry'
import { EngravedTerrainLayer, snowPatternVariant } from '@/components/MapDecorations'
import {
  CalamityIconLayer,
  CalamityVeilLayer,
  CardIconLayer,
  ImpassableBorderChain,
  LakeLayer,
} from '@/components/MapIconLayers'
import {
  IntentionsOverlay,
  SupportTotalsLayer,
  type ArmyPack,
} from '@/components/MapIntentionsOverlay'
import { anchorIntentions, markTransferInterceptions } from '@/lib/intent-overlay'
import { borderLinks } from '@/lib/intent-marks'
import {
  RegionBadges,
  RegionBands,
  RegionEffectMarkers,
  RegionRings,
} from '@/components/MapRegionLayers'
import { MapSvgDefs } from '@/components/MapSvgDefs'
import {
  LiveLayer,
  OwnershipLayer,
  TerritoryColorLayer,
  TerritoryLabels,
  armyAnchor,
} from '@/components/MapTerritoryLayers'
import { WinterOrdersOverlay } from '@/components/MapWinterOrdersOverlay'
import { useLanguage } from '@/i18n/LanguageContext'
import type { Intention } from '@/lib/intent-overlay'
import type { WinterIntention } from '@/lib/winter-overlay'
import { isOccupiedAgainstController } from '@/lib/occupation'
import { NEUTRAL_PLAYER_ID } from '@/types'
import type { EventMarks, MapFrame } from '@/lib/map-frame'
import { EventArrows } from '@/components/MapEventArrows'
import {
  boundsOf,
  centroid,
  footprintBoundary,
  pointsToPath,
  territoryCenters,
} from '@/lib/map-svg-geometry'
import { armyDrawingOwner, resolveArmsByOwner } from '@/lib/heraldry'
import { nobleAttributesByCode } from '@/lib/noble-attributes'
import { hasSupplySource } from '@/lib/supply'
import {
  NAME_MIN_SCREEN_PX,
  nameScreenSize,
  particularTerritoryIds,
  territoryLabelLayout,
} from '@/lib/territory-labels'
import { useMapBorders } from '@/lib/use-map-borders'
import { useElementSize } from '@/lib/use-element-size'
import { isPickModifier } from '@/lib/map-gestures'
import { armyIconAt, supplyAnchors } from '@/lib/supply-layers'
import { SupplyGridLayer } from '@/components/MapSupplyGridLayer'
import { NeighborOrdersLayer } from '@/components/MapNeighborOrdersLayer'
import { ordersTowardsNeighbors } from '@/lib/borders'
import { SupplyLinesLayer } from '@/components/MapSupplyLinesLayer'
import { useMapGestures } from '@/lib/use-map-gestures'
import { useRegionEffectIcons } from '@/lib/use-region-effect-icons'
import { useRegionLayout } from '@/lib/use-region-layout'
import type { DisplayToggle } from '@/lib/use-intention-layers'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import type {
  MapData,
  PlayerId,
  Point,
  StateData,
  SupplyLine,
  TransferLine,
} from '@/types'
import {
  MAP_BACKGROUND,
  MAP_INK,
  MAP_PAPER_FILL,
  MAP_PARCHMENT,
  NEUTRAL_ARMY_COLOR,
  PLAYER_PALETTE,
  PLAYER_RED,
  SEASON_VEILS,
  SELECTION_HALO,
  SELECTION_STROKE,
  SUPPLY_HATCH_PERIOD,
  SUPPLY_HATCH_STRIPE,
  SUPPLY_OUTLINE_HALO_WIDTH,
  SUPPLY_OUTLINE_WIDTH,
  SUPPLY_POTENTIAL_DASH,
  SUPPLY_POTENTIAL_OUTLINE_WIDTH,
  SUPPLY_WASH_OPACITY,
} from '@/lib/map-palette'

const OUTER_BORDER_WIDTH = 2.2
const PASSABLE_BORDER_WIDTH = 1.7
const SELECTION_STROKE_WIDTH = 2.5
/** Selected territory's box on screen, in pixels from the map's top left. */
export interface ScreenBox {
  left: number
  top: number
  right: number
  bottom: number
}

/** Width of the brass halo inside a selected territory, in map units. */
const SELECTION_HALO_WIDTH = 8

const NO_HIGHLIGHT: EventMarks = { territories: [] }
const NO_TOGGLES: DisplayToggle[] = []

interface MapViewerProps {
  map: MapData
  state: StateData
  onSelect?: (id: string | null) => void
  /** Selected territory, when the page controls the selection. */
  selectedId?: string | null
  /**
   * Offered each territory Ctrl/Cmd+clicked; returning true takes the click
   * (an open order form filling its field) and leaves the selection as it is.
   * A plain click only selects.
   */
  onPick?: (id: string) => boolean
  /** Pans and zooms onto these territories each time its key changes. */
  frame?: MapFrame
  /** The recenter button reframes `frame` instead of showing the whole map. */
  recenterOnFrame?: boolean
  /** Territories lit, and arrows drawn, while a link or a report event is hovered (charte § Identifiants). */
  highlighted?: EventMarks
  /** Noble whose pawn wears the selection halo. */
  selectedNoble?: string | null
  /** Report event drawn on the map: its territories outlined, its moves arrowed. */
  eventMarks?: EventMarks | null
  /**
   * Drawn over the map next to the selected territory (its cartouche), given
   * the territory's box on screen and the map's size.
   */
  selectionOverlay?: (
    anchor: ScreenBox,
    size: { width: number; height: number },
  ) => React.ReactNode
  supply?: SupplyLine | null
  intentions?: Intention[]
  winterIntentions?: WinterIntention[]
  /** Troops marked for demobilization by army territory, following the draft (else the state's own marks). */
  troopMarks?: { player: string; marked: Record<string, number> }
  showIntentions?: boolean
  intentionsColor?: string
  /** Winter orders layer, drawn and offered in the legend in winter only. */
  showWinterOrders?: boolean
  /** Colours controlled and occupied territories by player (hidden by default). */
  showTerritoryColors?: boolean
  showRegions?: boolean
  showCalamities?: boolean
  showCards?: boolean
  /** Checkboxes of the legend's display section, one per layer (see `useIntentionLayers`). */
  displayToggles?: DisplayToggle[]
  /** Deck-order drafts per player, parsed into the card overlay. */
  specialOrders?: Array<{ player: PlayerId; text: string }>
  /** Grid layer of the action turns (the state has no grid in winter). */
  showSupplyGrid?: boolean
  /** Army supply lines layer of the action turns. */
  showSupplyLines?: boolean
  /** Priced transfer of the selected territory: its intercepted cells are marked. */
  transferLine?: TransferLine | null
}

export function MapViewer({
  map,
  state,
  onSelect,
  selectedId: controlledSelectedId,
  onPick,
  frame,
  recenterOnFrame = false,
  highlighted = NO_HIGHLIGHT,
  selectedNoble = null,
  eventMarks = null,
  selectionOverlay,
  supply,
  intentions = [],
  winterIntentions = [],
  troopMarks,
  showIntentions = false,
  intentionsColor = PLAYER_RED,
  showWinterOrders = true,
  showTerritoryColors = false,
  showRegions = false,
  showCalamities = true,
  showCards = true,
  displayToggles = NO_TOGGLES,
  specialOrders = [],
  showSupplyGrid = false,
  showSupplyLines = false,
  transferLine = null,
}: MapViewerProps) {
  const { t } = useLanguage()
  const [ownSelectedId, setSelectedId] = useState<string | null>(null)
  const selectedId =
    controlledSelectedId === undefined ? ownSelectedId : controlledSelectedId
  const [openLegends, setOpenLegends] = useState<LegendSectionId[]>([])
  // The candidacy turn reads as the winter it precedes, but the world is still
  // the autumn one: veil and snow follow the phase, not the season.
  const inWinter = state.phase === 'winter'
  const veilSeason = state.phase === 'candidacy' ? 'autumn' : state.season
  // The grid and the supply lines belong to the action turns.
  const supplyGrid = state.supplyGrid
  const offeredToggles = useMemo(
    () => displayToggles.filter((toggle) => toggle.when?.(state) ?? true),
    [displayToggles, state],
  )
  const hasDisplayToggles = offeredToggles.length > 0
  const hasSupplyLayers = offeredToggles.some(
    (toggle) => toggle.id === 'supplyGrid' || toggle.id === 'supplyLines',
  )

  const {
    mapWidth,
    mapHeight,
    outerBorders,
    sharedBorders,
    annotationScale,
    impassableBorderIcons,
    lakes,
  } = useMapBorders(map)
  const borderLinkList = useMemo(() => borderLinks(map), [map])
  // Unique per viewer: two maps in one page must not share the mask.
  const lakeMaskId = `lake-cutout-${useId().replace(/:/g, '')}`
  const {
    regionsActive,
    regionStyleByID,
    regionsById,
    regionBySeed,
    regionOutlines,
    interiorRegionIDs,
    regionBands,
    regionHoleTesters,
    bandMargin,
  } = useRegionLayout(map, showRegions, mapWidth, mapHeight)
  const { calamityIcons, calamityRegions, cardIcons } = useRegionEffectIcons({
    map,
    state,
    specialOrders,
    showCalamities,
    showCards,
  })

  const bandMarginX = bandMargin
  const bandMarginY = bandMarginX
  const viewWidth = mapWidth + bandMarginX * 2
  const viewHeight = mapHeight + bandMarginY * 2

  const selectTerritory = (id: string | null, modifier = false) => {
    if (modifier && id !== null && onPick?.(id)) return
    const nextId = id !== null && id !== selectedId ? id : null
    setSelectedId(nextId)
    onSelect?.(nextId)
  }

  const handleTerritoryKeyDown = (
    event: ReactKeyboardEvent<SVGPathElement>,
    id: string,
  ) => {
    if (event.key !== 'Enter' && event.key !== ' ') {
      return
    }

    event.preventDefault()
    selectTerritory(id, isPickModifier(event))
  }

  // The territory whose name and terrain tooltip is shown: asked for by a
  // double click, or a long press on a touch screen; any other press closes it.
  const [inspectedId, setInspectedId] = useState<string | null>(null)
  useEffect(() => {
    if (inspectedId === null) return
    const timer = setTimeout(() => setInspectedId(null), 4000)
    return () => clearTimeout(timer)
  }, [inspectedId])

  const { svgRef, view, isDragging, pointerHandlers, zoomBy, frameOn } = useMapGestures({
    viewWidth,
    viewHeight,
    bandMarginX,
    bandMarginY,
    mapWidth,
    mapHeight,
    onTap: selectTerritory,
    onInspect: (id, doubleTap) => {
      setInspectedId(id)
      // The first tap of a double click toggled the selection: a territory that
      // was selected is back, as the tooltip is about it.
      if (doubleTap && id !== selectedId) selectTerritory(id)
    },
    onPressStart: () => setInspectedId(null),
  })
  const svgSize = useElementSize(svgRef)
  // Frame once per key, after the SVG has its size.
  const framedKey = useRef<string | number | null>(null)
  const frameNow = (wanted: MapFrame) => {
    const ids = new Set(wanted.territories)
    const bounds = boundsOf(
      map.territories
        .filter((territory) => ids.has(territory.id))
        .map((territory) => territory.points),
    )
    if (bounds) frameOn(bounds, Math.max(mapWidth, mapHeight) * (wanted.padding ?? 0.04))
  }
  // The frame follows the element while the viewer has not moved the map: a
  // modal settles its layout after the first measure, which would leave the
  // map framed for a size it no longer has.
  const framedSize = useRef({ width: 0, height: 0 })
  const moved = useRef(false)
  useEffect(() => {
    if (!frame) return
    if (svgSize.width === 0 || svgSize.height === 0) return
    const sameKey = frame.key === framedKey.current
    const sameSize =
      framedSize.current.width === svgSize.width &&
      framedSize.current.height === svgSize.height
    if (sameKey && (sameSize || moved.current)) return
    if (!sameKey) moved.current = false
    framedKey.current = frame.key
    framedSize.current = { width: svgSize.width, height: svgSize.height }
    frameNow(frame)
  })
  const onControlsZoom = (factor: number) => {
    moved.current = true
    if (factor === 0 && recenterOnFrame && frame) frameNow(frame)
    else zoomBy(factor)
  }
  // "meet": the viewBox fits the narrower side of the element.
  const pixelsPerUnit =
    svgSize.width > 0 && svgSize.height > 0
      ? Math.min(svgSize.width / viewWidth, svgSize.height / viewHeight) * view.k
      : 0
  // Ordinary territories show their name once it reads at 10 px; until the
  // element is measured, names show.
  const showOrdinaryNames =
    pixelsPerUnit === 0 ||
    nameScreenSize(annotationScale, pixelsPerUnit) >= NAME_MIN_SCREEN_PX
  const particularIds = useMemo(
    () =>
      particularTerritoryIds(
        state,
        (map.regions ?? []).map((region) => region.seed),
      ),
    [state, map.regions],
  )
  const labelLayouts = useMemo(
    () =>
      new Map(
        map.territories.map((territory) => [
          territory.id,
          territoryLabelLayout(
            territory,
            showOrdinaryNames || particularIds.has(territory.id),
          ),
        ]),
      ),
    [map.territories, particularIds, showOrdinaryNames],
  )

  // Where each army's pack stands: intentions leave the foot of its flag and
  // the supports it receives are summed beside it.
  const hasIntentions = showIntentions && intentions.length > 0
  const armyPacks = useMemo(() => {
    const packs = new Map<string, ArmyPack>()
    if (!hasIntentions) return packs
    const territoriesById = new Map(
      map.territories.map((territory) => [territory.id, territory]),
    )
    for (const territoryState of state.territories) {
      if (!territoryState.army) continue
      const territory = territoriesById.get(territoryState.id)
      if (!territory) continue
      const [x, feet] = armyAnchor(
        territory,
        labelLayouts.get(territory.id),
        annotationScale,
      )
      const [footX, footY] = armyBearerFoot(
        territoryState.army.size,
        territory.id,
        !showOrdinaryNames,
      )
      packs.set(territory.id, {
        foot: [x + footX * annotationScale, feet + footY * annotationScale],
        owner: territoryState.army.owner,
      })
    }
    return packs
  }, [
    annotationScale,
    hasIntentions,
    labelLayouts,
    map,
    showOrdinaryNames,
    state.territories,
  ])

  // Where the supply lines end: the middle of the icon of each army.
  const supplyArmyPoints = useMemo(() => {
    const points = new Map<string, Point>()
    if (!showSupplyLines) return points
    const territoriesById = new Map(
      map.territories.map((territory) => [territory.id, territory]),
    )
    for (const territoryState of state.territories) {
      const territory = territoriesById.get(territoryState.id)
      if (!territoryState.army || !territory) continue
      points.set(
        territory.id,
        armyIconAt(
          armyAnchor(territory, labelLayouts.get(territory.id), annotationScale),
          annotationScale,
        ),
      )
    }
    return points
  }, [annotationScale, labelLayouts, map.territories, showSupplyLines, state.territories])

  const anchoredIntentions = useMemo(() => {
    if (!showIntentions || intentions.length === 0) return intentions
    const anchors = new Map(
      Array.from(
        armyPacks,
        ([id, pack]) => [id, pack.foot] as [string, [number, number]],
      ),
    )
    return markTransferInterceptions(
      map,
      anchorIntentions(map, intentions, anchors),
      transferLine,
    )
  }, [armyPacks, intentions, map, showIntentions, transferLine])

  const playerColors = useMemo(() => {
    const colorsByPlayer = new Map(
      state.players.map((player) => [player.id, player.color]),
    )
    const owners = Array.from(
      new Set<string>([
        ...state.players.map((player) => player.id),
        ...state.territories.flatMap((territoryState) =>
          territoryState.owner ? [territoryState.owner] : [],
        ),
        ...state.territories.flatMap((territoryState) =>
          territoryState.army ? [territoryState.army.owner] : [],
        ),
        ...state.nobles.map((noble) => noble.owner),
      ]),
    ).sort((first, second) => first.localeCompare(second))
    return new Map(
      owners.map((owner, index) => [
        owner,
        owner === NEUTRAL_PLAYER_ID
          ? NEUTRAL_ARMY_COLOR
          : (colorsByPlayer.get(owner) ?? PLAYER_PALETTE[index % PLAYER_PALETTE.length]),
      ]),
    )
  }, [state])
  const centers = useMemo(() => territoryCenters(map.territories), [map.territories])
  const supplyPoints = useMemo(
    () => supplyAnchors(centers, state.territories, annotationScale),
    [centers, state.territories, annotationScale],
  )
  const stocks = useMemo(
    () => new Map(state.territories.map((entry) => [entry.id, entry.resources] as const)),
    [state.territories],
  )
  const armsByOwner = resolveArmsByOwner(state, playerColors)
  const armyOwners = new Set(
    state.territories.flatMap((territoryState) =>
      territoryState.army
        ? [armyDrawingOwner(armsByOwner, territoryState.army.owner)]
        : [],
    ),
  )
  const occupiedOwners = new Set(
    state.territories.flatMap((territoryState) =>
      isOccupiedAgainstController(territoryState) && territoryState.owner
        ? [territoryState.owner, NEUTRAL_PLAYER_ID]
        : [],
    ),
  )
  const nobleAttributes = useMemo(() => nobleAttributesByCode(state), [state])
  // Where the selected territory sits on screen: map units through the pan
  // and zoom, then the "meet" fit of the viewBox in the element.
  const selectedAnchor = useMemo<ScreenBox | null>(() => {
    if (!selectionOverlay || !selectedId || svgSize.width === 0) return null
    const territory = map.territories.find((candidate) => candidate.id === selectedId)
    const bounds = territory ? boundsOf([territory.points]) : null
    if (!bounds) return null
    const scale = Math.min(svgSize.width / viewWidth, svgSize.height / viewHeight)
    const offsetX = (svgSize.width - viewWidth * scale) / 2
    const offsetY = (svgSize.height - viewHeight * scale) / 2
    const toX = (x: number) => offsetX + (x * view.k + view.x + bandMarginX) * scale
    const toY = (y: number) => offsetY + (y * view.k + view.y + bandMarginY) * scale
    return {
      left: toX(bounds[0]),
      top: toY(bounds[1]),
      right: toX(bounds[2]),
      bottom: toY(bounds[3]),
    }
  }, [
    selectionOverlay,
    selectedId,
    svgSize,
    map.territories,
    viewWidth,
    viewHeight,
    view,
    bandMarginX,
    bandMarginY,
  ])
  const selectedTerritoryState = state.territories.find(
    (territoryState) => territoryState.id === selectedId,
  )
  const selectedSupply =
    supply?.territory === selectedId &&
    ((supply.kind === 'army' && Boolean(selectedTerritoryState?.army)) ||
      (supply.kind === 'source' &&
        !selectedTerritoryState?.army &&
        hasSupplySource(selectedTerritoryState)))
      ? supply
      : null
  const { supplyReachable, supplyBoundary, supplyPotential, supplyPotentialBoundary } =
    useMemo(() => {
      const reachable = new Set(selectedSupply?.reachable ?? [])
      const potential = new Set(
        (selectedSupply?.potential ?? []).filter((id) => !reachable.has(id)),
      )
      const boundary = footprintBoundary(map.territories, reachable)
      const solid = new Set(boundary.map((edge) => edge.key))
      return {
        supplyReachable: reachable,
        supplyBoundary: boundary,
        supplyPotential: potential,
        supplyPotentialBoundary: footprintBoundary(
          map.territories,
          new Set([...potential, ...reachable]),
        ).filter((edge) => !solid.has(edge.key)),
      }
    }, [selectedSupply, map.territories])
  // The orders the army of the selected territory can send to each neighbour.
  const selectedOrigin = selectedId ? centers.get(selectedId) : undefined
  const selectedMapTerritory = selectedTerritoryState?.army
    ? map.territories.find((territory) => territory.id === selectedId)
    : undefined
  const neighborOrders = useMemo(
    () => (selectedMapTerritory ? ordersTowardsNeighbors(selectedMapTerritory) : null),
    [selectedMapTerritory],
  )
  // The point lakes (corner contacts) the selected territory touches, by neighbour.
  const neighborLakePoints = useMemo(() => {
    const points = new Map<string, Point>()
    if (!neighborOrders) return points
    for (const contact of map.cornerContacts ?? []) {
      if (contact.kind !== 'lake' || !selectedId) continue
      const [first, second] = contact.between
      if (first === selectedId) points.set(second, contact.point)
      else if (second === selectedId) points.set(first, contact.point)
    }
    return points
  }, [map.cornerContacts, selectedId, neighborOrders])
  const supplyColor = playerColors.get(selectedSupply?.armyOwner ?? '') ?? PLAYER_RED
  const supplyPathPoints = (selectedSupply?.path ?? []).flatMap((territoryID) => {
    const territory = map.territories.find((candidate) => candidate.id === territoryID)
    return territory ? [centroid(territory.points)] : []
  })
  const passableBorderDots = `0.1 ${4.5 * annotationScale}`
  const supplyPathDash = `${8 * annotationScale} ${5 * annotationScale}`
  const supplyEndpointDash = `${3 * annotationScale} ${3 * annotationScale}`

  return (
    <TooltipProvider delayDuration={100}>
      <div
        className={`relative h-full w-full overflow-hidden ${
          isDragging ? 'cursor-grabbing' : 'cursor-grab'
        }`}
      >
        <svg
          ref={svgRef}
          className="h-full w-full select-none"
          viewBox={`${-bandMarginX} ${-bandMarginY} ${viewWidth} ${viewHeight}`}
          preserveAspectRatio="xMidYMid meet"
          role="group"
          aria-label={t('map.territories')}
          {...pointerHandlers}
          onPointerDown={(event) => {
            moved.current = true
            pointerHandlers.onPointerDown(event)
          }}
          onWheel={() => {
            moved.current = true
          }}
          style={{ touchAction: 'none' }}
        >
          <rect width={mapWidth} height={mapHeight} fill={MAP_BACKGROUND} />
          <g transform={`translate(${view.x} ${view.y}) scale(${view.k})`}>
            <MapSvgDefs
              territories={map.territories}
              annotationScale={annotationScale}
              bandMarginX={bandMarginX}
              bandMarginY={bandMarginY}
              viewWidth={viewWidth}
              viewHeight={viewHeight}
              intentionsColor={intentionsColor}
            />
            <defs>
              <HeraldryDefs
                armsByOwner={armsByOwner}
                armyOwners={armyOwners}
                occupiedOwners={occupiedOwners}
              />
            </defs>

            <RegionBands
              bands={regionBands}
              regionStyleByID={regionStyleByID}
              regionsById={regionsById}
              territories={map.territories}
              mapWidth={mapWidth}
              mapHeight={mapHeight}
            />

            <g aria-label={t('map.terrains')}>
              {map.territories.map((territory) => (
                <Tooltip key={territory.id} open={inspectedId === territory.id}>
                  <TooltipTrigger asChild>
                    <path
                      data-territory-id={territory.id}
                      d={pointsToPath(territory.points)}
                      fill={MAP_PAPER_FILL}
                      stroke="none"
                      tabIndex={0}
                      role="button"
                      aria-pressed={territory.id === selectedId}
                      aria-label={t('map.territoryLabel', {
                        name: territory.name,
                        terrain: t(TERRAIN_LABEL_KEYS[territory.terrain]),
                      })}
                      onKeyDown={(event) => handleTerritoryKeyDown(event, territory.id)}
                    />
                  </TooltipTrigger>
                  <TooltipContent side="top" sideOffset={8}>
                    <div className="space-y-0.5">
                      <p className="font-semibold">{territory.name}</p>
                      <p>{t(TERRAIN_LABEL_KEYS[territory.terrain])}</p>
                    </div>
                  </TooltipContent>
                </Tooltip>
              ))}
            </g>

            <EngravedTerrainLayer
              territories={map.territories}
              annotationScale={annotationScale}
              label={t('map.terrainTextures')}
            />
            {/* Water lies under every overlay: regions, veils, control, selection. */}
            <defs>
              <mask
                id={lakeMaskId}
                maskUnits="userSpaceOnUse"
                x={-bandMarginX}
                y={-bandMarginY}
                width={viewWidth}
                height={viewHeight}
              >
                <rect
                  x={-bandMarginX}
                  y={-bandMarginY}
                  width={viewWidth}
                  height={viewHeight}
                  fill="white"
                />
                {lakes.map(({ key, shore }) => (
                  <path key={key} d={shore} fill="black" fillRule="evenodd" />
                ))}
              </mask>
            </defs>
            <LakeLayer lakes={lakes} annotationScale={annotationScale} />
            {regionsActive && (
              <RegionRings
                outlines={regionOutlines}
                regionStyleByID={regionStyleByID}
                regionHoleTesters={regionHoleTesters}
                annotationScale={annotationScale}
              />
            )}

            <g
              aria-label={t(inWinter ? 'map.winterVeil' : 'map.seasonVeil')}
              data-season-veil={veilSeason}
              data-winter-veil-overlay={inWinter || undefined}
              pointerEvents="none"
            >
              <rect
                x={-bandMarginX}
                y={-bandMarginY}
                width={viewWidth}
                height={viewHeight}
                fill={SEASON_VEILS[veilSeason].color}
                opacity={SEASON_VEILS[veilSeason].opacity}
              />
            </g>
            {inWinter && (
              <g aria-label={t('map.winterSnow')} pointerEvents="none">
                {map.territories.map((territory) => (
                  <path
                    key={territory.id}
                    d={pointsToPath(territory.points)}
                    fill={`url(#winter-snow-${snowPatternVariant(territory.id)})`}
                  />
                ))}
              </g>
            )}
            <CalamityVeilLayer
              regions={calamityRegions}
              territories={map.territories}
              width={mapWidth}
              height={mapHeight}
              annotationScale={annotationScale}
            />
            {showTerritoryColors && (
              <TerritoryColorLayer
                territories={map.territories}
                state={state}
                playerColors={playerColors}
              />
            )}

            {(supplyReachable.size > 0 || supplyPotential.size > 0) && (
              <g aria-label={t('map.supplyZone')} pointerEvents="none">
                <defs>
                  <pattern
                    id="supply-potential-hatch"
                    width={SUPPLY_HATCH_PERIOD}
                    height={SUPPLY_HATCH_PERIOD}
                    patternUnits="userSpaceOnUse"
                    patternTransform="rotate(-45)"
                  >
                    <rect
                      width={SUPPLY_HATCH_PERIOD}
                      height={SUPPLY_HATCH_STRIPE}
                      fill={supplyColor}
                      fillOpacity={SUPPLY_WASH_OPACITY}
                    />
                  </pattern>
                </defs>
                {map.territories.map((territory) => {
                  const real = supplyReachable.has(territory.id)
                  if (!real && !supplyPotential.has(territory.id)) {
                    return null
                  }

                  return (
                    <path
                      key={territory.id}
                      {...(real
                        ? { 'data-supply-territory-id': territory.id }
                        : { 'data-supply-potential-id': territory.id })}
                      d={pointsToPath(territory.points)}
                      fill={real ? supplyColor : 'url(#supply-potential-hatch)'}
                      fillOpacity={real ? SUPPLY_WASH_OPACITY : undefined}
                    />
                  )
                })}
                {supplyPotentialBoundary.map((edge) => (
                  <line
                    key={edge.key}
                    data-supply-potential-edge
                    x1={edge.from[0]}
                    y1={edge.from[1]}
                    x2={edge.to[0]}
                    y2={edge.to[1]}
                    stroke={supplyColor}
                    strokeWidth={SUPPLY_POTENTIAL_OUTLINE_WIDTH}
                    strokeDasharray={SUPPLY_POTENTIAL_DASH}
                    strokeOpacity="0.8"
                    vectorEffect="non-scaling-stroke"
                  />
                ))}
                {supplyBoundary.map((edge) => (
                  <g key={edge.key} data-supply-footprint-edge>
                    <line
                      x1={edge.from[0]}
                      y1={edge.from[1]}
                      x2={edge.to[0]}
                      y2={edge.to[1]}
                      stroke={MAP_PAPER_FILL}
                      strokeWidth={SUPPLY_OUTLINE_HALO_WIDTH}
                      strokeOpacity="0.8"
                      strokeLinecap="round"
                      vectorEffect="non-scaling-stroke"
                    />
                    <line
                      x1={edge.from[0]}
                      y1={edge.from[1]}
                      x2={edge.to[0]}
                      y2={edge.to[1]}
                      stroke={supplyColor}
                      strokeWidth={SUPPLY_OUTLINE_WIDTH}
                      strokeLinecap="round"
                      vectorEffect="non-scaling-stroke"
                    />
                  </g>
                ))}
              </g>
            )}

            <g aria-label={t('map.outerBorders')} pointerEvents="none">
              {outerBorders.map((border) => (
                <line
                  key={border.key}
                  x1={border.from[0]}
                  y1={border.from[1]}
                  x2={border.to[0]}
                  y2={border.to[1]}
                  stroke={MAP_INK}
                  strokeWidth={OUTER_BORDER_WIDTH}
                  strokeLinecap="round"
                  vectorEffect="non-scaling-stroke"
                />
              ))}
            </g>

            <g aria-label={t('map.borders')} pointerEvents="none">
              {/* Water covers the dotted borders it crosses. */}
              <g mask={`url(#${lakeMaskId})`}>
                {sharedBorders
                  .filter((border) => border.kind === 'none')
                  .map((border) => (
                    <line
                      key={border.key}
                      x1={border.from[0]}
                      y1={border.from[1]}
                      x2={border.to[0]}
                      y2={border.to[1]}
                      stroke={MAP_INK}
                      strokeOpacity="0.75"
                      strokeWidth={PASSABLE_BORDER_WIDTH}
                      strokeDasharray={passableBorderDots}
                      strokeLinecap="round"
                      vectorEffect="non-scaling-stroke"
                    />
                  ))}
              </g>
              <ImpassableBorderChain icons={impassableBorderIcons} />
            </g>

            <g aria-label={t('map.selection')} pointerEvents="none">
              {map.territories.map((territory) => {
                if (
                  highlighted.territories.includes(territory.id) &&
                  territory.id !== selectedId
                ) {
                  return (
                    <path
                      key={territory.id}
                      data-highlighted-territory={territory.id}
                      d={pointsToPath(territory.points)}
                      fill={SELECTION_HALO}
                      fillOpacity="0.18"
                      stroke={SELECTION_STROKE}
                      strokeWidth={SELECTION_STROKE_WIDTH}
                      strokeDasharray="4 3"
                      strokeLinejoin="round"
                      vectorEffect="non-scaling-stroke"
                    />
                  )
                }
                if (territory.id !== selectedId) {
                  return null
                }

                const outline = pointsToPath(territory.points)
                return (
                  <g key={territory.id} data-selected-territory={territory.id}>
                    <path
                      d={outline}
                      fill="none"
                      stroke={SELECTION_HALO}
                      strokeOpacity="0.3"
                      strokeWidth={SELECTION_HALO_WIDTH * 2 * annotationScale}
                      strokeLinejoin="round"
                      clipPath={`url(#territory-clip-${territory.id})`}
                    />
                    <path
                      d={outline}
                      fill="none"
                      stroke={SELECTION_STROKE}
                      strokeWidth={SELECTION_STROKE_WIDTH}
                      strokeLinejoin="round"
                      vectorEffect="non-scaling-stroke"
                    />
                  </g>
                )
              })}
              <EventArrows
                arrows={highlighted.arrows}
                territories={map.territories}
                scale={annotationScale}
              />
            </g>

            {eventMarks && (
              <g aria-label={t('map.reportEvent')} pointerEvents="none" data-event-marks>
                {map.territories
                  .filter((territory) => eventMarks.territories.includes(territory.id))
                  .map((territory) => (
                    <path
                      key={territory.id}
                      data-event-territory={territory.id}
                      d={pointsToPath(territory.points)}
                      fill={SELECTION_HALO}
                      fillOpacity="0.25"
                      stroke={SELECTION_STROKE}
                      strokeWidth={SELECTION_STROKE_WIDTH * 1.4}
                      strokeLinejoin="round"
                      vectorEffect="non-scaling-stroke"
                    />
                  ))}
                <EventArrows
                  arrows={eventMarks.arrows}
                  territories={map.territories}
                  scale={annotationScale}
                />
              </g>
            )}

            {supplyPathPoints.length > 0 && (
              <g aria-label={t('map.supplyLine')} pointerEvents="none">
                <polyline
                  points={supplyPathPoints.map(([x, y]) => `${x},${y}`).join(' ')}
                  fill="none"
                  stroke={supplyColor}
                  strokeWidth="5"
                  strokeDasharray={supplyPathDash}
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  vectorEffect="non-scaling-stroke"
                />
                <circle
                  cx={supplyPathPoints[0][0]}
                  cy={supplyPathPoints[0][1]}
                  r={7 * annotationScale}
                  fill={MAP_PARCHMENT}
                  stroke={supplyColor}
                  strokeWidth="3"
                  vectorEffect="non-scaling-stroke"
                />
                {supplyPathPoints.length > 1 && (
                  <circle
                    cx={supplyPathPoints[supplyPathPoints.length - 1][0]}
                    cy={supplyPathPoints[supplyPathPoints.length - 1][1]}
                    r={13 * annotationScale}
                    fill="none"
                    stroke={supplyColor}
                    strokeWidth="2"
                    strokeDasharray={supplyEndpointDash}
                    vectorEffect="non-scaling-stroke"
                  />
                )}
              </g>
            )}

            {supplyGrid && showSupplyLines && !inWinter && (
              <SupplyLinesLayer
                part="secondary"
                centers={supplyPoints}
                armyPoints={supplyArmyPoints}
                lines={supplyGrid.lines}
                playerColors={playerColors}
                annotationScale={annotationScale}
              />
            )}
            {supplyGrid && showSupplyGrid && (
              <SupplyGridLayer
                centers={supplyPoints}
                grid={supplyGrid}
                playerColors={playerColors}
                annotationScale={annotationScale}
              />
            )}
            {supplyGrid && showSupplyLines && !inWinter && (
              <SupplyLinesLayer
                part="main"
                centers={supplyPoints}
                armyPoints={supplyArmyPoints}
                lines={supplyGrid.lines}
                playerColors={playerColors}
                annotationScale={annotationScale}
              />
            )}

            <CalamityIconLayer icons={calamityIcons} />
            <CardIconLayer icons={cardIcons} />
            <OwnershipLayer
              territories={map.territories}
              state={state}
              annotationScale={annotationScale}
              fiefs={state.fiefs ?? []}
              labelLayouts={labelLayouts}
            />
            {showIntentions && (
              <SupportTotalsLayer
                intentions={anchoredIntentions}
                armyPacks={armyPacks}
                playerColors={playerColors}
                annotationScale={annotationScale}
              />
            )}
            <LiveLayer
              territories={map.territories}
              state={state}
              playerColors={playerColors}
              armsByOwner={armsByOwner}
              nobleAttributes={nobleAttributes}
              annotationScale={annotationScale}
              selectedNoble={selectedNoble}
              compactArmies={!showOrdinaryNames}
              labelLayouts={labelLayouts}
              troopMarks={troopMarks}
            />
            {supplyGrid && showSupplyLines && !inWinter && (
              <SupplyLinesLayer
                part="pastilles"
                centers={supplyPoints}
                armyPoints={supplyArmyPoints}
                lines={supplyGrid.lines}
                playerColors={playerColors}
                annotationScale={annotationScale}
              />
            )}

            <TerritoryLabels
              territories={map.territories}
              labelLayouts={labelLayouts}
              regionsActive={regionsActive}
              regionBySeed={regionBySeed}
              regionStyleByID={regionStyleByID}
              annotationScale={annotationScale}
            />

            {regionsActive && (
              <RegionBadges
                regions={map.regions ?? []}
                interiorRegionIDs={interiorRegionIDs}
                territories={map.territories}
                annotationScale={annotationScale}
              />
            )}

            {showRegions && (state.activeRegionEffects?.length ?? 0) > 0 && (
              <RegionEffectMarkers
                effects={state.activeRegionEffects}
                regions={map.regions}
                territories={map.territories}
                annotationScale={annotationScale}
              />
            )}

            {/* Intentions draw on top in every season (layer order, charter). */}
            {showIntentions && (
              <IntentionsOverlay
                intentions={anchoredIntentions}
                annotationScale={annotationScale}
                intentionsColor={intentionsColor}
                borderLinks={borderLinkList}
              />
            )}

            {neighborOrders && selectedOrigin && !inWinter && (
              <NeighborOrdersLayer
                origin={selectedOrigin}
                centers={centers}
                orders={neighborOrders}
                lakePoints={neighborLakePoints}
                annotationScale={annotationScale}
              />
            )}

            {showWinterOrders &&
              state.season === 'winter' &&
              winterIntentions.length > 0 && (
                <WinterOrdersOverlay
                  territories={map.territories}
                  winterIntentions={winterIntentions}
                  annotationScale={annotationScale}
                  stocks={stocks}
                  lightedLines={highlighted.winterLines}
                />
              )}
          </g>
        </svg>

        <MapControls onZoom={onControlsZoom} />

        {selectionOverlay && selectedAnchor && selectionOverlay(selectedAnchor, svgSize)}

        <div className="pointer-events-none absolute left-3 top-3 z-10 flex flex-col gap-2">
          <div className="flex gap-1.5">
            {LEGEND_SECTIONS.filter(
              (section) =>
                (section !== 'display' || hasDisplayToggles) &&
                (section !== 'supply' || hasSupplyLayers),
            ).map((section) => {
              const open = openLegends.includes(section)
              const label = `${t(open ? 'legend.hide' : 'legend.show')}: ${t(
                `legend.section.${section}`,
              )}`
              return (
                <button
                  key={section}
                  type="button"
                  data-legend-toggle={section}
                  aria-expanded={open}
                  aria-label={label}
                  title={t(`legend.tip.${section}`)}
                  className={`pointer-events-auto flex size-9 items-center justify-center rounded-lg border border-line shadow-md transition hover:bg-paper-100 hover:text-ink-900 focus-visible:ring-2 focus-visible:ring-brass-700/40 focus-visible:outline-none ${
                    open ? 'bg-paper-100 text-ink-900' : 'bg-paper-50 text-ink-700'
                  }`}
                  onClick={() =>
                    setOpenLegends((current) =>
                      current.includes(section)
                        ? current.filter((entry) => entry !== section)
                        : [...current, section],
                    )
                  }
                >
                  <svg
                    aria-hidden="true"
                    viewBox="0 0 24 24"
                    className="size-4"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  >
                    {LEGEND_TOGGLE_ICONS[section]}
                  </svg>
                </button>
              )
            })}
          </div>
          {openLegends.map((section) => (
            <div
              key={section}
              className="pointer-events-auto max-h-[calc(100vh-10rem)] w-64 max-w-[calc(100vw-1.5rem)] overflow-y-auto"
            >
              <MapLegend section={section} toggles={offeredToggles} />
            </div>
          ))}
        </div>
      </div>
    </TooltipProvider>
  )
}
