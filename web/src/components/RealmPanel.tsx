import { useMemo, type ReactNode } from 'react'
import {
  IconBuildingChurch,
  IconCrown,
  IconHierarchy2,
  IconShield,
} from '@tabler/icons-react'

import { RegionLabel, TerritoryRef } from '@/components/MapLinks'
import { NobleHolder } from '@/components/NobleHolder'
import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import { nobleAttributesByCode } from '@/lib/noble-attributes'
import { royalIssuerOf } from '@/lib/royal'
import { richTranslate } from '@/lib/rich-text'
import type { Claim, FiefTitle, Player, StateData, Territory } from '@/types'

const FIEF_TITLE_KEYS: Record<FiefTitle, MessageKey> = {
  barony: 'fief.title.barony',
  county: 'fief.title.county',
  marquisate: 'fief.title.marquisate',
  duchy: 'fief.title.duchy',
}

interface RealmPanelProps {
  state: StateData
  /** Map territories, to write the fiefs' capitals in full. */
  territories?: Territory[]
  /** Opens the lineage and alliances window. */
  onOpenLineage?: () => void
  /** The house of the viewer, listed first among the houses; absent for an observer. */
  viewerId?: string
}

/**
 * The living claims on the royal couple, first heir first, one per heir: they
 * are the heirs of the crown (politique.md § Claim sur le couple royal).
 */
function royalClaims(state: StateData): Claim[] {
  const royal = new Set([state.king, state.queen].filter(Boolean))
  return (state.claims ?? [])
    .filter((claim) => !claim.ended && royal.has(claim.target))
    .sort((a, b) => a.rank - b.rank || a.turn - b.turn)
    .filter((claim, index, claims) => claims.findIndex((other) => other.heir === claim.heir) === index)
}

/**
 * The houses in reading order: the viewer's, their ally's, then the others by
 * score, highest first, and by name.
 */
function orderedHouses(state: StateData, viewerId: string | undefined): Player[] {
  const allyId = viewerId ? state.victory?.players[viewerId]?.partner : undefined
  const rank = (player: Player) =>
    player.id === viewerId ? 0 : player.id === allyId ? 1 : 2
  const score = (player: Player) => state.scores?.[player.id]?.total ?? 0
  return [...state.players].sort(
    (a, b) => rank(a) - rank(b) || score(b) - score(a) || a.name.localeCompare(b.name),
  )
}

/**
 * Realm bookmark (charte-graphique.md § Marque-page Royaume): the crown
 * (politique.md) and the Church (pope, cardinals, one bishop per bishopric),
 * which concern the whole kingdom.
 */
export function RealmPanel({
  state,
  territories = [],
  onOpenLineage,
  viewerId,
}: RealmPanelProps) {
  const { t } = useLanguage()
  const attributes = useMemo(() => nobleAttributesByCode(state), [state])
  const holder = (code: string | undefined) => (
    <NobleHolder
      code={code}
      nobles={state.nobles}
      players={state.players}
      attributes={attributes}
    />
  )

  const crownFiefs = (state.fiefs ?? []).filter((fief) => fief.crown)
  const heirs = royalClaims(state)
  const hasCrown = Boolean(state.king || state.queen || crownFiefs.length > 0)
  const issuer = royalIssuerOf(state)
  const regent = issuer && issuer.code !== state.king ? issuer : undefined

  const bishoprics = state.bishoprics ?? []
  const cardinals = state.cardinals ?? []
  const hasChurch = Boolean(state.pope || bishoprics.length > 0 || cardinals.length > 0)

  const territoryName = (id: string) =>
    territories.find((territory) => territory.id === id)?.name

  return (
    <div className="space-y-5">
      {onOpenLineage && (
        <Button
          type="button"
          variant="outline"
          className="w-full"
          onClick={onOpenLineage}
        >
          <IconHierarchy2 aria-hidden="true" className="size-4" />
          {t('realm.openLineage')}
        </Button>
      )}
      {!hasCrown && !hasChurch && (
        <p className="text-sm italic text-ink-500">{t('realm.empty')}</p>
      )}
      {hasCrown && (
        <RealmSection
          icon={<IconCrown aria-hidden="true" className="size-4" />}
          title={t('crown.title')}
          dataAttribute="data-realm-crown"
        >
          <RealmRow label={t('crown.king')}>{holder(state.king)}</RealmRow>
          {state.queen && (
            <RealmRow
              label={t(state.queenDowager ? 'crown.queenDowager' : 'crown.queen')}
            >
              {holder(state.queen)}
            </RealmRow>
          )}
          {regent && (
            <RealmRow label={t('crown.regent')} data-crown-regent>
              {holder(regent.code)}
            </RealmRow>
          )}
          {heirs.map((claim) => {
            const heir = state.nobles.find((noble) => noble.code === claim.heir)
            return (
              <RealmRow
                key={claim.heir}
                label={t(heir?.sex === 'female' ? 'crown.princess' : 'crown.prince')}
              >
                {holder(claim.heir)}
              </RealmRow>
            )
          })}
          {crownFiefs.length > 0 && (
            <RealmRow label={t('crown.fiefs')}>
              <ul className="space-y-0.5">
                {crownFiefs.map((fief) => (
                  <li key={fief.capital} data-crown-fief={fief.capital}>
                    {richTranslate(t, 'map.fiefLabel', {
                      title: t(FIEF_TITLE_KEYS[fief.title]),
                      capital: (
                        <TerritoryRef
                          id={fief.capital}
                          name={territoryName(fief.capital)}
                        />
                      ),
                    })}
                    {' · '}
                    {t('realm.fiefTerritories', { count: fief.territories.length })}
                  </li>
                ))}
              </ul>
            </RealmRow>
          )}
        </RealmSection>
      )}
      {hasChurch && (
        <RealmSection
          icon={<IconBuildingChurch aria-hidden="true" className="size-4" />}
          title={t('realm.church')}
          dataAttribute="data-realm-church"
        >
          <RealmRow label={t('map.hierarchyPope')}>{holder(state.pope)}</RealmRow>
          <RealmRow label={t('map.hierarchyCardinals')}>
            {cardinals.length === 0 ? (
              holder(undefined)
            ) : (
              <ul className="space-y-0.5">
                {cardinals.map((code) => (
                  <li key={code}>{holder(code)}</li>
                ))}
              </ul>
            )}
          </RealmRow>
          {bishoprics.length > 0 && (
            <RealmRow label={t('map.hierarchyBishops')}>
              <ul className="space-y-0.5">
                {bishoprics.map((bishopric) => (
                  <li key={bishopric.region} data-bishopric={bishopric.region}>
                    <RegionLabel seed={bishopric.region} className="font-semibold">
                      {bishopric.name}
                    </RegionLabel>
                    {' : '}
                    {holder(bishopric.bishop)}
                    {(bishopric.abbesses ?? []).map((code) => (
                      <span key={code} data-abbess={code}>
                        {' · '}
                        {t('map.hierarchyAbbess')} {holder(code)}
                      </span>
                    ))}
                  </li>
                ))}
              </ul>
            </RealmRow>
          )}
        </RealmSection>
      )}
      {state.players.length > 0 && (
        <RealmSection
          icon={<IconShield aria-hidden="true" className="size-4" />}
          title={t('realm.houses')}
          dataAttribute="data-realm-houses"
        >
          {orderedHouses(state, viewerId).map((house) => (
            <RealmRow
              key={house.id}
              label={house.name}
              data-house={house.id}
              aside={
                state.scores?.[house.id]
                  ? t('realm.houseScore', { score: state.scores[house.id].total })
                  : undefined
              }
            >
              <ul className="space-y-0.5">
                {(house.succession ??
                  state.nobles
                    .filter((noble) => noble.owner === house.id)
                    .map((noble) => noble.code)
                ).map((code) => (
                  <li key={code}>{holder(code)}</li>
                ))}
              </ul>
            </RealmRow>
          ))}
        </RealmSection>
      )}
    </div>
  )
}

function RealmSection({
  icon,
  title,
  dataAttribute,
  children,
}: {
  icon: ReactNode
  title: string
  dataAttribute: string
  children: ReactNode
}) {
  return (
    <section {...{ [dataAttribute]: true }} className="space-y-2">
      <h3 className="flex items-center gap-2 border-b border-line pb-1 font-display text-base font-semibold text-ink-900">
        {icon}
        {title}
      </h3>
      <dl className="space-y-2 text-sm text-ink-700">{children}</dl>
    </section>
  )
}

function RealmRow({
  label,
  aside,
  children,
  ...rest
}: {
  label: string
  /** Shown after the label, in a lighter tone. */
  aside?: string
  children: ReactNode
  'data-crown-regent'?: boolean
  'data-house'?: string
}) {
  return (
    <div {...rest}>
      <dt className="text-xs font-semibold uppercase tracking-[0.12em] text-ink-500">
        {label}
        {aside && <span className="ml-2 font-normal normal-case tracking-normal">{aside}</span>}
      </dt>
      <dd className="mt-0.5">{children}</dd>
    </div>
  )
}
