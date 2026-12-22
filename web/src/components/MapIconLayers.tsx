import { useId, useMemo } from 'react'

import { GameIconGlyph } from '@/components/MapMarkers'
import { useLanguage } from '@/i18n/LanguageContext'
import { GAME_ICON_GLYPHS } from '@/lib/game-icon-glyphs'
import { pointsToPath } from '@/lib/map-svg-geometry'
import { computeRegionOutlines } from '@/lib/region-geometry'
import type { Region, Territory } from '@/types'
import type { LakeShape } from '@/lib/lake-shapes'
import type { ImpassableBorderIcon } from '@/lib/map-borders'
import type { CalamityIcon, ScatteredIcon } from '@/lib/region-effect-icons'
import { BORDER_SYMBOL_BOX, borderSymbolId } from '@/components/MapDecorations'
import {
  CALAMITY_VEIL,
  LAKE_DEPTHS,
  LAKE_LINE,
  LAKE_WATER,
  MAP_HALO,
  MAP_INK,
  MAP_PAPER_FILL,
} from '@/lib/map-palette'

/**
 * Bodies of water drawn over the lake frontiers: an ink shore around a
 * pale water fill, then rings that darken towards the middle (depth).
 */
export function LakeLayer({
  lakes,
  annotationScale,
}: {
  lakes: LakeShape[]
  annotationScale: number
}) {
  return (
    <g data-lake-layer="true" pointerEvents="none">
      {lakes.map(({ key, shore, rings }) => (
        <g key={key} data-lake={key}>
          <path d={shore} fill={LAKE_WATER} fillRule="evenodd" />
          {rings.map((ring, index) => (
            <path
              key={index}
              d={ring.d}
              fill={LAKE_DEPTHS[Math.min(index, LAKE_DEPTHS.length - 1)]}
              fillRule="evenodd"
              stroke={LAKE_LINE}
              strokeOpacity={ring.opacity}
              strokeWidth={annotationScale}
              strokeLinejoin="round"
            />
          ))}
          <path
            d={shore}
            fill="none"
            stroke={MAP_INK}
            strokeWidth={1.1 * annotationScale}
            strokeLinejoin="round"
          />
        </g>
      ))}
    </g>
  )
}

/**
 * Icon series strung along the impassable frontiers: peaks or dense marsh,
 * by the terrains the frontier separates (and the lake point contacts).
 */
export function ImpassableBorderChain({ icons }: { icons: ImpassableBorderIcon[] }) {
  return (
    <g data-impassable-chain="true">
      {icons.map(({ key, kind, placement }) =>
        kind === 'mountains' ? (
          <g key={key} data-border-kind={kind}>
            <GameIconGlyph
              glyph={GAME_ICON_GLYPHS['peaks']}
              x={placement.x - placement.size / 2}
              y={placement.y - placement.size / 2}
              size={placement.size}
              fill={MAP_INK}
              stroke={MAP_HALO}
              strokeWidth={20}
              opacity={1}
            />
          </g>
        ) : (
          <use
            key={key}
            href={`#${borderSymbolId(kind)}`}
            data-border-kind={kind}
            transform={`translate(${placement.x} ${placement.y}) rotate(${
              (placement.rotation * 180) / Math.PI
            }) scale(${placement.size / BORDER_SYMBOL_BOX})`}
          />
        ),
      )}
    </g>
  )
}

/**
 * Ink veil over each afflicted region, strongest at its heart and fading to
 * nothing along the region's own boundary: the borders of its territories do
 * not show, only the whole region stands out. Drawn under the borders and the
 * pieces, which stay legible.
 */
export function CalamityVeilLayer({
  regions,
  territories,
  width,
  height,
  annotationScale,
}: {
  regions: Region[]
  territories: Territory[]
  width: number
  height: number
  annotationScale: number
}) {
  const { t } = useLanguage()
  const veilId = `calamity-veil-${useId().replace(/:/g, '')}`
  const outlines = useMemo(
    () =>
      regions.length > 0 ? computeRegionOutlines(territories, regions).outlines : null,
    [regions, territories],
  )
  if (!outlines || regions.length === 0) return null

  const reach = CALAMITY_VEIL.reach * annotationScale
  return (
    <g aria-label={t('map.calamityVeil')} pointerEvents="none">
      <defs>
        <filter id={`${veilId}-blur`} x="-10%" y="-10%" width="120%" height="120%">
          <feGaussianBlur stdDeviation={reach / 2} />
        </filter>
      </defs>
      {regions.map((region) => {
        const outline = outlines.get(region.id)
        if (!outline) return null
        const shape = outline.loops.map(pointsToPath).join(' ')
        const id = `${veilId}-${region.id}`
        return (
          <g key={region.id} data-calamity-veil={region.id}>
            <clipPath id={`${id}-clip`}>
              <path d={shape} clipRule="evenodd" />
            </clipPath>
            <mask
              id={`${id}-mask`}
              maskUnits="userSpaceOnUse"
              x="-200"
              y="-200"
              width={width + 400}
              height={height + 400}
            >
              <g filter={`url(#${veilId}-blur)`}>
                <path d={shape} fill="white" fillRule="evenodd" />
                <path d={shape} fill="none" stroke="black" strokeWidth={reach} />
              </g>
            </mask>
            <g clipPath={`url(#${id}-clip)`}>
              <rect
                x="-200"
                y="-200"
                width={width + 400}
                height={height + 400}
                fill={MAP_INK}
                opacity={CALAMITY_VEIL.opacity}
                mask={`url(#${id}-mask)`}
              />
            </g>
          </g>
        )
      })}
    </g>
  )
}

/** Active calamities, struck through in ink when a card counters them. */
export function CalamityIconLayer({ icons }: { icons: CalamityIcon[] }) {
  const { t } = useLanguage()
  if (icons.length === 0) return null

  return (
    <g aria-label={t('map.calamityOverlay')} pointerEvents="none">
      {icons.map((icon) => (
        <g key={icon.key}>
          <GameIconGlyph
            glyph={icon.glyph}
            x={icon.placement.x - icon.placement.size / 2}
            y={icon.placement.y - icon.placement.size / 2}
            size={icon.placement.size}
            fill={icon.fill}
            stroke={icon.stroke}
            strokeWidth={icon.strokeWidth}
            opacity={icon.opacity}
            rotation={(icon.placement.rotation * 180) / Math.PI}
          />
          {icon.canceled && (
            <g pointerEvents="none" data-calamity-canceled="true" strokeLinecap="round">
              <line
                x1={icon.placement.x - icon.placement.size * 0.45}
                y1={icon.placement.y - icon.placement.size * 0.45}
                x2={icon.placement.x + icon.placement.size * 0.45}
                y2={icon.placement.y + icon.placement.size * 0.45}
                stroke={MAP_PAPER_FILL}
                strokeWidth={icon.placement.size * 0.2}
              />
              <line
                x1={icon.placement.x - icon.placement.size * 0.45}
                y1={icon.placement.y - icon.placement.size * 0.45}
                x2={icon.placement.x + icon.placement.size * 0.45}
                y2={icon.placement.y + icon.placement.size * 0.45}
                stroke={MAP_INK}
                strokeWidth={icon.placement.size * 0.1}
              />
            </g>
          )}
        </g>
      ))}
    </g>
  )
}

/** Drafted deck cards scattered over their target territory or region. */
export function CardIconLayer({ icons }: { icons: ScatteredIcon[] }) {
  const { t } = useLanguage()
  if (icons.length === 0) return null

  return (
    <g aria-label={t('map.cardOverlay')} pointerEvents="none">
      {icons.map((icon) => (
        <GameIconGlyph
          key={icon.key}
          glyph={icon.glyph}
          x={icon.placement.x - icon.placement.size / 2}
          y={icon.placement.y - icon.placement.size / 2}
          size={icon.placement.size}
          fill={icon.fill}
          stroke={icon.stroke}
          strokeWidth={icon.strokeWidth}
          opacity={icon.opacity}
          rotation={(icon.placement.rotation * 180) / Math.PI}
        />
      ))}
    </g>
  )
}
