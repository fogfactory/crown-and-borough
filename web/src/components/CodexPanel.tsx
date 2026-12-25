import { useEffect, useState, type ReactNode } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'

import { PageHeader } from '@/components/PageHeader'
import { Alert } from '@/components/ui/alert'
import { Card, CardContent } from '@/components/ui/card'
import { useLanguage } from '@/i18n/LanguageContext'
import { cn } from '@/lib/utils'
import {
  loadCodexConcept,
  loadCodexRule,
  loadCodexJourneys,
  loadCodexTrack,
  loadCodexTracks,
  type CodexConcept,
  type CodexDeck,
  type CodexJourney,
  type CodexResolvedTrack,
  type CodexRulePassage,
  type CodexSlide,
  type CodexTrack,
} from '@/lib/codex'

// Markdown of a slide or of a cited rule.
const proseClass =
  'space-y-2 text-sm leading-snug text-ink-900 [&_blockquote]:border-l-4 [&_blockquote]:border-brass-700 [&_blockquote]:pl-3 [&_code]:rounded [&_code]:bg-paper-100 [&_code]:px-1 [&_code]:font-mono [&_li]:ml-5 [&_li]:list-disc [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-paper-100 [&_pre]:p-2 [&_table]:w-full [&_td]:border [&_td]:border-line [&_td]:px-2 [&_th]:border [&_th]:border-line [&_th]:px-2'

// The game icons stay small and keep their ratio; any other image is a picture.
const proseComponents: Components = {
  img: ({ src, alt }) =>
    src?.includes('/icons/') ? (
      <img
        src={src}
        alt={alt ?? ''}
        className="mx-0.5 inline h-7 w-auto max-w-none align-middle"
      />
    ) : (
      <img src={src} alt={alt ?? ''} className="mx-auto my-2 max-w-full rounded-md" />
    ),
}

// The emblem of each profile, taken from the game's icons.
const PROFILE_ICONS: Record<string, string> = {
  diplomacy: '/rules/icons/noble.webp',
  fief: '/rules/icons/castle-capital.webp',
  beginner: '/rules/icons/army.webp',
  veteran: '/rules/icons/king.webp',
}

const buttonClass =
  'rounded-md border border-line px-3 py-1.5 text-sm font-semibold text-ink-900 transition hover:bg-paper-100 disabled:cursor-not-allowed disabled:opacity-40'

// The page of the codex. While a deck is open on a phone, the page header
// disappears and the cards take the whole screen.
function CodexFrame({ reading, children }: { reading: boolean; children: ReactNode }) {
  const { t } = useLanguage()
  return (
    <div className="space-y-6">
      <div className={reading ? 'hidden sm:block' : undefined}>
        <PageHeader title={t('codex.pageTitle')} intro={t('codex.pageIntro')} />
      </div>
      <Card
        className={cn(
          'border-line',
          reading &&
            'fixed inset-0 z-50 overflow-y-auto rounded-none sm:static sm:z-auto sm:overflow-hidden sm:rounded-xl',
        )}
      >
        <CardContent className={reading ? 'p-3 sm:p-8' : 'p-4 sm:p-8'}>
          {children}
        </CardContent>
      </Card>
    </div>
  )
}

/** The codex: guided journeys made of short decks, one slide at a time. */
export function CodexPanel() {
  const { language, t } = useLanguage()
  const [journeys, setJourneys] = useState<CodexJourney[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [deck, setDeck] = useState<CodexDeck | null>(null)
  const [tracks, setTracks] = useState<CodexTrack[]>([])
  const [trackId, setTrackId] = useState<string | null>(null)
  const [track, setTrack] = useState<CodexResolvedTrack | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    Promise.all([
      loadCodexJourneys(language, controller.signal),
      loadCodexTracks(language, controller.signal),
    ])
      .then(([loadedJourneys, loadedTracks]) => {
        setJourneys(loadedJourneys)
        setTracks(loadedTracks)
        setError(null)
      })
      .catch((loadError: unknown) => {
        if (controller.signal.aborted) return
        setError(
          t('codex.loadFailed', {
            status: loadError instanceof Error ? loadError.message : '500',
          }),
        )
      })
    return () => controller.abort()
  }, [language, t])

  // The decks of the chosen profile, read again when the language changes.
  useEffect(() => {
    if (!trackId) return
    const controller = new AbortController()
    loadCodexTrack(trackId, language, controller.signal)
      .then(setTrack)
      .catch(() => {
        if (!controller.signal.aborted) setTrackId(null)
      })
    return () => controller.abort()
  }, [trackId, language])

  if (error) {
    return (
      <CodexFrame reading={false}>
        <Alert role="alert">{error}</Alert>
      </CodexFrame>
    )
  }
  if (!journeys) {
    return (
      <CodexFrame reading={false}>
        <p className="text-sm text-ink-500">{t('codex.loading')}</p>
      </CodexFrame>
    )
  }

  if (deck) {
    // The deck of the language being read: the selection survives a language
    // switch because the decks are looked up again by id.
    const pool =
      trackId && track
        ? track.deck_list
        : journeys.flatMap((journey) => journey.deck_list)
    const current = pool.find((candidate) => candidate.id === deck.id) ?? deck
    return (
      <CodexFrame reading>
        <DeckViewer deck={current} onClose={() => setDeck(null)} />
      </CodexFrame>
    )
  }

  if (trackId && track) {
    return (
      <CodexFrame reading={false}>
        <TrackView
          track={track}
          onBack={() => {
            setTrackId(null)
            setTrack(null)
          }}
          onOpen={setDeck}
        />
      </CodexFrame>
    )
  }

  return (
    <CodexFrame reading={false}>
      <div className="space-y-8">
        {tracks.length > 0 && (
          <section
            aria-labelledby="codex-profiles"
            className="-mx-1 space-y-4 rounded-2xl bg-ink-900 p-4 text-paper-50 shadow-inner sm:p-6"
          >
            <div>
              <p className="text-xs font-semibold uppercase tracking-[0.2em] text-brass-300">
                {t('codex.profileKicker')}
              </p>
              <h2 id="codex-profiles" className="font-display text-2xl">
                {t('codex.profileTitle')}
              </h2>
            </div>
            <ul className="grid gap-3 sm:grid-cols-2">
              {tracks.map((candidate) => (
                <li key={candidate.id}>
                  <button
                    type="button"
                    onClick={() => setTrackId(candidate.id)}
                    className="group flex h-full w-full items-center gap-3 rounded-xl border border-brass-500/50 bg-ink-700/60 p-3 text-left transition hover:border-brass-300 hover:bg-ink-700"
                  >
                    <span className="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-paper-100 ring-2 ring-brass-400">
                      <img
                        src={PROFILE_ICONS[candidate.id] ?? '/rules/icons/shield.webp'}
                        alt=""
                        className="h-9 w-auto"
                      />
                    </span>
                    <span className="min-w-0">
                      <span className="block font-display text-lg leading-tight text-brass-300">
                        {candidate.title}
                      </span>
                      <span className="mt-0.5 block text-sm leading-snug text-paper-200">
                        {candidate.assumes}
                      </span>
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}
        <h2 className="border-b border-line pb-1 font-display text-xl text-ink-900">
          {t('codex.themesTitle')}
        </h2>
        {journeys.map((journey) => (
          <section
            key={journey.id}
            aria-labelledby={`journey-${journey.id}`}
            className="space-y-3"
          >
            <div>
              <h2
                id={`journey-${journey.id}`}
                className="font-display text-xl text-ink-900"
              >
                {journey.title}
              </h2>
              <p className="text-sm text-ink-500">{journey.goal}</p>
            </div>
            <ol className="divide-y divide-line overflow-hidden rounded-lg border border-line bg-paper-50">
              {journey.deck_list.map((candidate, index) => (
                <li key={candidate.id}>
                  <button
                    type="button"
                    onClick={() => setDeck(candidate)}
                    className="flex w-full items-center gap-3 px-3 py-2.5 text-left transition hover:bg-paper-100"
                  >
                    <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-brass-500 text-xs font-bold text-brass-700">
                      {index + 1}
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block font-semibold leading-tight text-ink-900">
                        {candidate.title}
                        <TipBadge deck={candidate} />
                      </span>
                      <span className="block truncate text-xs text-ink-500">
                        {candidate.summary}
                      </span>
                    </span>
                    <span className="shrink-0 text-xs text-ink-500">
                      {t('codex.deckMeta', {
                        slides: candidate.slides.length,
                        minutes: candidate.minutes,
                      })}
                    </span>
                  </button>
                </li>
              ))}
            </ol>
            <p className="text-sm italic text-ink-500">{journey.done_when}</p>
          </section>
        ))}
      </div>
    </CodexFrame>
  )
}

function TipBadge({ deck }: { deck: CodexDeck }) {
  const { t } = useLanguage()
  if (deck.kind !== 'tip') return null
  return (
    <span className="ml-2 rounded-full border border-brass-700 px-2 py-0.5 align-middle text-xs font-semibold text-brass-700">
      {t('codex.tipBadge')}
    </span>
  )
}

// The decks of a profile, in reading order.
function TrackView({
  track,
  onBack,
  onOpen,
}: {
  track: CodexResolvedTrack
  onBack: () => void
  onOpen: (deck: CodexDeck) => void
}) {
  const { t } = useLanguage()
  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        <button type="button" className={buttonClass} onClick={onBack}>
          {t('codex.backToList')}
        </button>
        <h2 className="font-display text-xl text-ink-900">{track.title}</h2>
      </div>
      <p className="text-sm text-ink-500">{track.assumes}</p>
      <ol className="grid gap-3 sm:grid-cols-2">
        {track.deck_list.map((candidate, index) => (
          <li key={candidate.id}>
            <button
              type="button"
              onClick={() => onOpen(candidate)}
              className="h-full w-full rounded-lg border border-line bg-paper-50 p-4 text-left transition hover:border-brass-700 hover:bg-paper-100"
            >
              <span className="block font-semibold text-ink-900">
                {index + 1}. {candidate.title}
                <TipBadge deck={candidate} />
              </span>
              <span className="mt-1 block text-sm text-ink-500">{candidate.summary}</span>
              <span className="mt-2 block text-xs text-ink-500">
                {t(candidate.mode === 'skim' ? 'codex.modeSkim' : 'codex.modeFull')} ·{' '}
                {t('codex.slideCount', { slides: candidate.slides.length })}
              </span>
            </button>
          </li>
        ))}
      </ol>
      <p className="text-sm italic text-ink-500">{track.done_when}</p>
    </div>
  )
}

// A page is what fits on one phone screen: the body of a slide, or its quiz.
interface CodexPage {
  slide: CodexSlide
  quiz: boolean
}

function deckPages(deck: CodexDeck): CodexPage[] {
  return deck.slides.flatMap((slide) => [
    { slide, quiz: false },
    ...(slide.check ? [{ slide, quiz: true }] : []),
  ])
}

function DeckViewer({ deck, onClose }: { deck: CodexDeck; onClose: () => void }) {
  const { t } = useLanguage()
  const [index, setIndex] = useState(0)
  const pages = deckPages(deck)
  const last = pages.length - 1
  const page = pages[Math.min(index, last)]

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'ArrowRight') setIndex((value) => Math.min(value + 1, last))
      if (event.key === 'ArrowLeft') setIndex((value) => Math.max(value - 1, 0))
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [last])

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between gap-2">
        <button type="button" className={buttonClass} onClick={onClose}>
          {t('codex.back')}
        </button>
        <h2 className="truncate font-display text-base text-ink-900 sm:text-xl">
          {deck.title}
        </h2>
        <span className="shrink-0 text-xs text-ink-500" aria-live="polite">
          {t('codex.slideOf', { current: index + 1, total: pages.length })}
        </span>
      </div>

      <div
        role="progressbar"
        aria-valuemin={1}
        aria-valuemax={pages.length}
        aria-valuenow={index + 1}
        className="h-1.5 w-full overflow-hidden rounded-full bg-paper-100"
      >
        <div
          className="h-full bg-brass-700 transition-all"
          style={{ width: `${((index + 1) / pages.length) * 100}%` }}
        />
      </div>

      {page.quiz && page.slide.check ? (
        <QuizPage
          key={`${page.slide.id}-quiz`}
          slide={page.slide}
          check={page.slide.check}
        />
      ) : (
        <SlideView key={page.slide.id} slide={page.slide} />
      )}

      <div className="flex justify-between">
        <button
          type="button"
          className={buttonClass}
          disabled={index === 0}
          onClick={() => setIndex(index - 1)}
        >
          {t('codex.previous')}
        </button>
        {index < last ? (
          <button
            type="button"
            className={buttonClass}
            onClick={() => setIndex(index + 1)}
          >
            {t('codex.next')}
          </button>
        ) : (
          <button type="button" className={buttonClass} onClick={onClose}>
            {t('codex.finish')}
          </button>
        )}
      </div>
    </div>
  )
}

function SlideView({ slide }: { slide: CodexSlide }) {
  const { language, t } = useLanguage()
  return (
    <article className="space-y-3 rounded-lg sm:border sm:border-line sm:bg-paper-50 sm:p-6">
      <h3 className="font-display text-base text-ink-900 sm:text-lg">{slide.title}</h3>
      {slide.image && (
        <img
          src={slide.image.replace('{lang}', language)}
          alt={slide.image_alt}
          className="mx-auto max-h-[40dvh] w-full rounded-md object-contain"
        />
      )}
      <div className={proseClass}>
        <ReactMarkdown remarkPlugins={[remarkGfm]} components={proseComponents}>
          {slide.body}
        </ReactMarkdown>
      </div>
      {slide.why && (
        <p className="rounded-md border-l-4 border-brass-700 bg-paper-100 px-3 py-2 text-sm text-ink-900">
          <span className="font-semibold">{t('codex.why')}</span> {slide.why}
        </p>
      )}
      <ConceptChips ids={slide.concepts} />
      <RuleCites ids={slide.cites} />
    </article>
  )
}

function QuizPage({
  slide,
  check,
}: {
  slide: CodexSlide
  check: NonNullable<CodexSlide['check']>
}) {
  const { t } = useLanguage()
  return (
    <article className="space-y-3 rounded-lg sm:border sm:border-line sm:bg-paper-50 sm:p-6">
      <h3 className="font-display text-base text-ink-900 sm:text-lg">
        {t('codex.quizTitle')} <span className="text-ink-500">· {slide.title}</span>
      </h3>
      <Quiz check={check} />
    </article>
  )
}

function Quiz({ check }: { check: NonNullable<CodexSlide['check']> }) {
  const { t } = useLanguage()
  const [picked, setPicked] = useState<number | null>(null)
  return (
    <div className="space-y-2">
      <p className="text-sm font-semibold text-ink-900">{check.question}</p>
      <ul className="space-y-1">
        {check.options.map((option, optionIndex) => (
          <li key={option}>
            <button
              type="button"
              disabled={picked !== null}
              onClick={() => setPicked(optionIndex)}
              className={`w-full rounded-md border px-3 py-1.5 text-left text-sm ${
                picked === null
                  ? 'border-line hover:bg-paper-100'
                  : optionIndex === check.answer
                    ? 'border-green-700 bg-green-50'
                    : picked === optionIndex
                      ? 'border-red-700 bg-red-50'
                      : 'border-line opacity-60'
              }`}
            >
              {option}
            </button>
          </li>
        ))}
      </ul>
      {picked !== null && (
        <p role="status" className="text-sm">
          <strong>
            {picked === check.answer ? t('codex.correct') : t('codex.incorrect')}
          </strong>{' '}
          {check.explain}
        </p>
      )}
    </div>
  )
}

function ConceptChips({ ids }: { ids: string[] }) {
  const { language, t } = useLanguage()
  const [concepts, setConcepts] = useState<CodexConcept[]>([])
  const [open, setOpen] = useState<string | null>(null)
  const key = ids.join(',')

  useEffect(() => {
    const controller = new AbortController()
    Promise.all(ids.map((id) => loadCodexConcept(id, language, controller.signal)))
      .then(setConcepts)
      .catch(() => setConcepts([]))
    return () => controller.abort()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, language])

  if (concepts.length === 0) return null
  const selected = concepts.find((concept) => concept.id === open)
  return (
    <div className="space-y-2">
      <p className="text-xs font-semibold uppercase tracking-wide text-ink-500">
        {t('codex.concepts')}
      </p>
      <div className="flex flex-wrap gap-2">
        {concepts.map((concept) => (
          <button
            key={concept.id}
            type="button"
            aria-pressed={open === concept.id}
            className="rounded-full border border-line px-2.5 py-0.5 text-xs font-semibold hover:bg-paper-100"
            onClick={() => setOpen(open === concept.id ? null : concept.id)}
          >
            {concept.name}
          </button>
        ))}
      </div>
      {selected && (
        <p className="rounded-md bg-paper-100 p-3 text-sm">{selected.definition}</p>
      )}
    </div>
  )
}

// The rules a slide comes from, each one a link opening the canonical passage.
function RuleCites({ ids }: { ids: string[] }) {
  const { language, t } = useLanguage()
  const [passages, setPassages] = useState<CodexRulePassage[] | null>(null)
  const [failed, setFailed] = useState(false)

  const load = (open: boolean) => {
    if (!open || passages) return
    Promise.all(ids.map((id) => loadCodexRule(id, language)))
      .then(setPassages)
      .catch(() => setFailed(true))
  }

  return (
    <details
      className="text-xs text-ink-500"
      onToggle={(event) => load(event.currentTarget.open)}
    >
      <summary className="cursor-pointer">{t('codex.cites')}</summary>
      <div className="mt-2 space-y-1">
        {failed && <p>{t('codex.ruleFailed')}</p>}
        {!failed && !passages && <p>{t('codex.ruleLoading')}</p>}
        {passages?.map((passage) => (
          <details
            key={passage.id}
            className="rounded-md border border-line bg-paper-100 p-2"
          >
            <summary className="cursor-pointer font-semibold text-ink-900 underline decoration-dotted">
              {passage.title}{' '}
              <code className="ml-1 font-normal text-ink-500">{passage.id}</code>
            </summary>
            <div className={`mt-2 ${proseClass}`}>
              <ReactMarkdown remarkPlugins={[remarkGfm]} components={proseComponents}>
                {passage.text}
              </ReactMarkdown>
            </div>
          </details>
        ))}
      </div>
    </details>
  )
}
