import type { ReactNode } from 'react'

import { HelpPopover } from '@/components/HelpPopover'
import { NobleRef, TerritoryRef, useMapLinks } from '@/components/MapLinks'
import type { RulesSection } from '@/components/RulesPanel'
import { Fold } from '@/components/WinterLineDetails'
import { useLanguage } from '@/i18n/LanguageContext'
import type { MessageKey } from '@/i18n/messages'
import type { TroopCapBreakdown, TroopCapMarkedArmy } from '@/types'

/** A list of references separated by commas. */
function Joined({ items }: { items: ReactNode[] }) {
  return (
    <>
      {items.map((item, index) => (
        <span key={index}>
          {index > 0 && ', '}
          {item}
        </span>
      ))}
    </>
  )
}

function Distance({ steps }: { steps: number | null }) {
  return <>{steps === null ? '∞' : steps}</>
}

/**
 * The foldable card under the Troops line of the winter sheet
 * (specs/plafond-troupes.md, "Interface"): the cap term by term, the armies
 * that would be demobilized in the order of the list frozen at the opening of
 * winter, and the ways to avoid it. Hovering an army lights it on the map.
 */
export function TroopCapCard({
  breakdown,
  armies,
  vanish,
  onOpenRules,
}: {
  breakdown: TroopCapBreakdown
  armies: TroopCapMarkedArmy[]
  vanish: number
  onOpenRules?: (section: RulesSection) => void
}) {
  const { t } = useLanguage()
  const links = useMapLinks()
  const ranks = breakdown.ranks ?? []
  const guards = breakdown.guards ?? []
  const excluded = breakdown.excluded ?? []

  return (
    <Fold
      id="troop-cap"
      summary={t('troopCap.summary', { count: armies.length, cap: breakdown.total })}
    >
      <div data-testid="troop-cap-card" className="space-y-2 text-ink-700">
        <div className="flex items-start justify-between gap-2">
          <h4 className="font-semibold">
            {t('troopCap.calculation', { cap: breakdown.total })}
          </h4>
          <HelpPopover
            topic={t('troopCap.topic')}
            help={t('troopCap.help')}
            rulesSection="troop-cap"
            onOpenRules={onOpenRules}
          />
        </div>
        <ul data-troop-cap-terms className="list-disc space-y-0.5 pl-5">
          <li data-troop-cap-term="nobles">
            {t('troopCap.nobles', {
              count: breakdown.nobles.length,
              each: breakdown.perNoble,
              sum: breakdown.nobles.length * breakdown.perNoble,
            })}
            {breakdown.nobles.length > 0 && (
              <>
                {' '}
                <Joined
                  items={breakdown.nobles.map((noble) => (
                    <span key={noble.code}>
                      <NobleRef code={noble.code} />
                      {noble.status === 'hostage' && ` ${t('troopCap.hostage')}`}
                    </span>
                  ))}
                />
              </>
            )}
          </li>
          {excluded.length > 0 && (
            <li data-troop-cap-term="excluded">
              {t('troopCap.excluded')}{' '}
              <Joined
                items={excluded.map((code) => (
                  <NobleRef key={code} code={code} />
                ))}
              />
            </li>
          )}
          <li data-troop-cap-term="territories">
            {t('troopCap.territories', {
              count: breakdown.territories.length,
              each: breakdown.perTerritory,
              sum: breakdown.territories.length * breakdown.perTerritory,
            })}
            {breakdown.territories.length > 0 && (
              <>
                {' '}
                <Joined
                  items={breakdown.territories.map((id) => (
                    <TerritoryRef key={id} id={id} />
                  ))}
                />
              </>
            )}
          </li>
          {ranks.map((rank) => (
            <li key={rank.fief} data-troop-cap-term="rank">
              {t('troopCap.rank', {
                title: t(`fief.title.${rank.title}` as MessageKey),
                bonus: rank.bonus,
              })}{' '}
              <TerritoryRef id={rank.capital} />
            </li>
          ))}
          {guards.map((guard) => (
            <li key={guard.kind} data-troop-cap-term="guard">
              {t(`troopCap.guard.${guard.kind}` as MessageKey, { amount: guard.amount })}{' '}
              <NobleRef code={guard.noble} />
            </li>
          ))}
        </ul>
        <p data-troop-cap-total className="font-semibold">
          {t('troopCap.total', { cap: breakdown.total })}
        </p>

        <h4 className="font-semibold">{t('troopCap.armiesTitle')}</h4>
        {armies.length === 0 ? (
          <p data-troop-cap-empty>{t('troopCap.none')}</p>
        ) : (
          <>
            <p>{t('troopCap.armiesIntro', { vanish })}</p>
            <ol data-troop-cap-armies className="list-decimal space-y-0.5 pl-5">
              {armies.map((army) => {
                const light = () => links?.highlight(army.territory)
                return (
                  <li
                    key={army.territory}
                    data-troop-cap-army={army.territory}
                    tabIndex={0}
                    onMouseEnter={light}
                    onFocus={light}
                    onMouseLeave={() => links?.highlight(null)}
                    onBlur={() => links?.highlight(null)}
                    className="rounded px-1 py-0.5 hover:bg-winter-100 focus:bg-winter-100 focus:outline focus:outline-1 focus:outline-ink-900"
                  >
                    <TerritoryRef id={army.territory} />
                    {t('troopCap.colon')}
                    {t(army.partial ? 'troopCap.armyPartial' : 'troopCap.armyWhole', {
                      marked: army.marked,
                      size: army.size,
                    })}
                    {' · '}
                    {army.born ? (
                      t('troopCap.born')
                    ) : (
                      <>
                        {t(army.led ? 'troopCap.led' : 'troopCap.notLed')}
                        {' · '}
                        {t('troopCap.distances')}{' '}
                        <span data-troop-cap-distances>
                          {t('troopCap.grid')} <Distance steps={army.grid} />
                          {' / '}
                          {t('troopCap.fief')} <Distance steps={army.fief} />
                          {' / '}
                          {t('troopCap.house')} <Distance steps={army.house} />
                        </span>
                      </>
                    )}
                  </li>
                )
              })}
            </ol>
            <p>{t('troopCap.order')}</p>
          </>
        )}
        <p>{t('troopCap.frozen')}</p>
        <p data-troop-cap-levers>{t('troopCap.levers')}</p>
      </div>
    </Fold>
  )
}
