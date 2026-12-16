import { FORTIFICATION_WALL_GLYPH, MARKER_GLYPHS } from '@/components/MapMarkers'
import { useLanguage } from '@/i18n/LanguageContext'
import { GAME_ICON_GLYPHS } from '@/lib/game-icon-glyphs'
import {
  CARD_CREDITS,
  CC_BY_URL,
  CREDIT_AUTHORS,
  GAME_ICONS_URL,
  MARKER_CREDITS,
  iconUrl,
  MEUBLE_USED_CREDITS,
  type PreviewKey,
  type UsedIconCredit,
} from '@/lib/credits'
import { MEUBLE_PATHS } from '@/lib/meubles'

/** A small preview of the icon, in ink on the page. */
function IconPreview({ preview }: { preview: PreviewKey }) {
  let path: string
  let transform: string | undefined
  if (preview.kind === 'meuble') {
    path = MEUBLE_PATHS[preview.key]
  } else if (preview.kind === 'glyph') {
    const glyph = GAME_ICON_GLYPHS[preview.key]
    path = glyph.path
    transform = glyph.transform
  } else {
    path = preview.key === 'wall' ? FORTIFICATION_WALL_GLYPH : MARKER_GLYPHS[preview.key]
  }
  return (
    <svg
      viewBox="0 0 512 512"
      className="size-8 shrink-0 text-ink-900"
      aria-hidden="true"
    >
      <g transform={transform}>
        <path d={path} fill="currentColor" />
      </g>
    </svg>
  )
}

function CreditGroup({
  id,
  title,
  intro,
  credits,
}: {
  id: string
  title: string
  intro: string
  credits: UsedIconCredit[]
}) {
  const { t } = useLanguage()
  return (
    <section
      className="space-y-3"
      aria-labelledby={`credits-${id}`}
      data-credits-group={id}
    >
      <div>
        <h2
          id={`credits-${id}`}
          className="font-display text-xl font-semibold text-ink-900"
        >
          {title}
        </h2>
        <p className="mt-1 text-sm text-ink-500">{intro}</p>
      </div>
      <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        {credits.map((credit) => (
          <li
            key={`${credit.author}/${credit.slug}`}
            data-credit={credit.slug}
            className="flex items-center gap-3 rounded-md bg-paper-100 px-3 py-2 text-sm"
          >
            <IconPreview preview={credit.preview} />
            <span className="min-w-0">
              <ExternalLink href={iconUrl(credit)}>{credit.name}</ExternalLink>
              <span className="block text-xs text-ink-500">
                {t('credits.by', { author: CREDIT_AUTHORS[credit.author].name })}
                {credit.use !== 'credits.use.meuble' && <> · {t(credit.use)}</>}
              </span>
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}

function ExternalLink({ href, children }: { href: string; children: React.ReactNode }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      className="font-semibold text-brass-700 underline-offset-4 hover:underline"
    >
      {children}
    </a>
  )
}

/** The attribution of every game-icons.net icon of the game (CC BY 3.0). */
export function CreditsPanel() {
  const { t } = useLanguage()
  return (
    <div className="space-y-8">
      <p className="text-sm text-ink-700">
        {t('credits.thanks')}{' '}
        <ExternalLink href={GAME_ICONS_URL}>game-icons.net</ExternalLink>.{' '}
        {t('credits.licence')} <ExternalLink href={CC_BY_URL}>CC BY 3.0</ExternalLink>.{' '}
        {t('credits.changes')}
      </p>
      <CreditGroup
        id="markers"
        title={t('credits.markers')}
        intro={t('credits.markersIntro')}
        credits={MARKER_CREDITS}
      />
      <CreditGroup
        id="cards"
        title={t('credits.cards')}
        intro={t('credits.cardsIntro')}
        credits={CARD_CREDITS}
      />
      <CreditGroup
        id="houses"
        title={t('credits.houses')}
        intro={t('credits.housesIntro')}
        credits={MEUBLE_USED_CREDITS}
      />
    </div>
  )
}
