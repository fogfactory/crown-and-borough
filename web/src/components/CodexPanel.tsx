import { useEffect, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

import { Alert } from '@/components/ui/alert'
import { useLanguage } from '@/i18n/LanguageContext'
import {
  loadCodexConcept,
  loadCodexJourneys,
  type CodexConcept,
  type CodexDeck,
  type CodexJourney,
  type CodexSlide,
} from '@/lib/codex'

const buttonClass =
  'rounded-md border border-line px-3 py-1.5 text-sm font-semibold text-ink-900 transition hover:bg-paper-100 disabled:cursor-not-allowed disabled:opacity-40'

/** The codex: guided journeys made of short decks, one slide at a time. */
export function CodexPanel() {
  const { language, t } = useLanguage()
  const [journeys, setJourneys] = useState<CodexJourney[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [deck, setDeck] = useState<CodexDeck | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    loadCodexJourneys(language, controller.signal)
      .then((loaded) => {
        setJourneys(loaded)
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

  if (error) return <Alert role="alert">{error}</Alert>
  if (!journeys) return <p className="text-sm text-ink-500">{t('codex.loading')}</p>

  if (deck) {
    // The deck of the language being read: the selection survives a language
    // switch because the decks are looked up again by id.
    const current =
      journeys.flatMap((journey) => journey.deck_list).find((candidate) => candidate.id === deck.id) ??
      deck
    return <DeckViewer deck={current} onClose={() => setDeck(null)} />
  }

  return (
    <div className="space-y-8">
      {journeys.map((journey) => (
        <section key={journey.id} aria-labelledby={`journey-${journey.id}`} className="space-y-3">
          <div>
            <h2 id={`journey-${journey.id}`} className="font-display text-xl text-ink-900">
              {journey.title}
            </h2>
            <p className="text-sm text-ink-500">{journey.goal}</p>
          </div>
          <ol className="grid gap-3 sm:grid-cols-2">
            {journey.deck_list.map((candidate) => (
              <li key={candidate.id}>
                <button
                  type="button"
                  onClick={() => setDeck(candidate)}
                  className="h-full w-full rounded-lg border border-line bg-paper-50 p-4 text-left transition hover:border-brass-700 hover:bg-paper-100"
                >
                  <span className="block font-semibold text-ink-900">{candidate.title}</span>
                  <span className="mt-1 block text-sm text-ink-500">{candidate.summary}</span>
                  <span className="mt-2 block text-xs text-ink-500">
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
  )
}

function DeckViewer({ deck, onClose }: { deck: CodexDeck; onClose: () => void }) {
  const { t } = useLanguage()
  const [index, setIndex] = useState(0)
  const last = deck.slides.length - 1
  const slide = deck.slides[Math.min(index, last)]

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'ArrowRight') setIndex((value) => Math.min(value + 1, last))
      if (event.key === 'ArrowLeft') setIndex((value) => Math.max(value - 1, 0))
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [last])

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <button type="button" className={buttonClass} onClick={onClose}>
          {t('codex.back')}
        </button>
        <h2 className="font-display text-xl text-ink-900">{deck.title}</h2>
        <span className="text-sm text-ink-500" aria-live="polite">
          {t('codex.slideOf', { current: index + 1, total: deck.slides.length })}
        </span>
      </div>

      <div
        role="progressbar"
        aria-valuemin={1}
        aria-valuemax={deck.slides.length}
        aria-valuenow={index + 1}
        className="h-1.5 w-full overflow-hidden rounded-full bg-paper-100"
      >
        <div
          className="h-full bg-brass-700 transition-all"
          style={{ width: `${((index + 1) / deck.slides.length) * 100}%` }}
        />
      </div>

      <SlideView key={slide.id} slide={slide} />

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
          <button type="button" className={buttonClass} onClick={() => setIndex(index + 1)}>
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
  const { t } = useLanguage()
  return (
    <article className="space-y-4 rounded-lg border border-line bg-paper-50 p-4 sm:p-6">
      <h3 className="font-display text-lg text-ink-900">{slide.title}</h3>
      <div className="space-y-3 text-sm leading-relaxed text-ink-900 [&_blockquote]:border-l-4 [&_blockquote]:border-brass-700 [&_blockquote]:pl-3 [&_code]:rounded [&_code]:bg-paper-100 [&_code]:px-1 [&_code]:font-mono [&_li]:ml-5 [&_li]:list-disc [&_pre]:overflow-x-auto [&_pre]:rounded-lg [&_pre]:bg-paper-100 [&_pre]:p-3 [&_table]:w-full [&_td]:border [&_td]:border-line [&_td]:px-2 [&_th]:border [&_th]:border-line [&_th]:px-2">
        <ReactMarkdown remarkPlugins={[remarkGfm]}>{slide.body}</ReactMarkdown>
      </div>
      {slide.check && <Quiz check={slide.check} />}
      <ConceptChips ids={slide.concepts} />
      <p className="text-xs text-ink-500">
        {t('codex.cites')} {slide.cites.map((id) => (
          <code key={id} className="mr-1">
            {id}
          </code>
        ))}
      </p>
    </article>
  )
}

function Quiz({ check }: { check: NonNullable<CodexSlide['check']> }) {
  const { t } = useLanguage()
  const [picked, setPicked] = useState<number | null>(null)
  return (
    <div className="space-y-2 rounded-md border border-line p-3">
      <p className="font-semibold text-ink-900">{check.question}</p>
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
          <strong>{picked === check.answer ? t('codex.correct') : t('codex.incorrect')}</strong>{' '}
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
      {selected && <p className="rounded-md bg-paper-100 p-3 text-sm">{selected.definition}</p>}
    </div>
  )
}
