import {
  Children,
  isValidElement,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import rehypeRaw from 'rehype-raw'
import remarkGfm from 'remark-gfm'

import { Alert } from '@/components/ui/alert'
import { useLanguage } from '@/i18n/LanguageContext'
import { apiTextRequest, type TokenProvider } from '@/lib/api'

export const RULE_SECTION_IDS = {
  'action-orders': 'rules-action-orders',
  'winter-orders': 'rules-winter-orders',
  'supply-network': 'rules-supply-network',
  'bonus-cards': 'rules-bonus-cards',
  calamities: 'rules-calamities',
  'noble-deck': 'rules-noble-deck',
  claims: 'rules-claims',
  dignities: 'rules-dignities',
  'troop-cap': 'rules-troop-cap',
} as const

export type RulesSection = keyof typeof RULE_SECTION_IDS

// An order sheet written in the rules (```orders block), drawn like the order
// editor: monospace, bold order symbols, `#` comments muted.
function OrdersSheet({ text }: { text: string }) {
  return (
    <pre className="mt-3 overflow-x-auto rounded-lg border border-line/60 bg-paper-50 p-3 font-mono text-xs leading-relaxed text-ink-900">
      {text
        .replace(/\n$/, '')
        .split('\n')
        .map((line, index) => {
          const hash = line.indexOf('#')
          const order = hash < 0 ? line : line.slice(0, hash)
          const comment = hash < 0 ? '' : line.slice(hash)
          return (
            <div key={index}>
              {order.split(/(\s+)/).map((token, tokenIndex) =>
                /^[A-Z]$/.test(token) ? (
                  <strong key={tokenIndex} className="font-bold text-brass-700">
                    {token}
                  </strong>
                ) : (
                  token
                ),
              )}
              {comment && <span className="italic text-ink-500">{comment}</span>}
            </div>
          )
        })}
    </pre>
  )
}

function ordersSheetText(children: ReactNode): string | null {
  const child = Children.toArray(children)[0]
  if (!isValidElement<{ className?: string; children?: ReactNode }>(child)) return null
  if (!child.props.className?.includes('language-orders')) return null
  return Children.toArray(child.props.children).join('')
}

/** A section (level 1) or subsection (level 2) heading of the rules. */
interface TocEntry {
  id: string
  text: string
  level: 1 | 2
  /** Line of the heading in the Markdown source (1-based). */
  line: number
}

/** Lists the `##` and `###` headings of a Markdown document, code blocks excluded. */
function parseHeadings(markdown: string): TocEntry[] {
  const entries: TocEntry[] = []
  let inFence = false
  markdown.split('\n').forEach((line, index) => {
    if (line.startsWith('```')) {
      inFence = !inFence
      return
    }
    const match = !inFence && /^(#{2,3}) +(.+?) *$/.exec(line)
    if (!match) return
    // Inline HTML (the pawns beside a title) and emphasis marks are not text.
    const text = match[2]
      .replace(/<[^>]*>/g, '')
      .replace(/[*_`]/g, '')
      .trim()
    entries.push({
      id: `rules-toc-${entries.length}`,
      text,
      level: match[1].length === 2 ? 1 : 2,
      line: index + 1,
    })
  })
  return entries
}

interface RulesPanelProps {
  variant?: 'panel' | 'page'
  targetSection?: RulesSection
  navigationKey?: number
  gameId?: string
  tokenProvider?: TokenProvider
}

export function RulesPanel({
  variant = 'panel',
  targetSection,
  navigationKey = 0,
  gameId,
  tokenProvider,
}: RulesPanelProps) {
  const { language, t } = useLanguage()
  const [rulesMarkdown, setRulesMarkdown] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const rulesContainerRef = useRef<HTMLDivElement>(null)
  const getIdToken = tokenProvider?.getIdToken

  useEffect(() => {
    const controller = new AbortController()

    const loadRules = async () => {
      try {
        const path = gameId
          ? `/api/games/${encodeURIComponent(gameId)}/rules?lang=${language}`
          : `/api/rules?lang=${language}`
        const content = getIdToken
          ? await apiTextRequest({ getIdToken }, path)
          : await fetch(path, { signal: controller.signal }).then(async (response) => {
              if (!response.ok) {
                throw new Error(t('rules.loadFailed', { status: response.status }))
              }
              return response.text()
            })
        if (!content.trim()) {
          throw new Error(t('rules.empty'))
        }
        if (!controller.signal.aborted) {
          setRulesMarkdown(content)
          setError(null)
        }
      } catch (loadError) {
        if (!controller.signal.aborted) {
          setError(
            loadError instanceof Error
              ? loadError.message
              : t('rules.loadFailed', { status: 500 }),
          )
        }
      }
    }

    void loadRules()
    return () => controller.abort()
  }, [gameId, getIdToken, language, t])

  // The table of contents lists the section and subsection headings of the
  // document; each heading is given the id of its entry by its source line.
  const toc = useMemo(() => parseHeadings(rulesMarkdown ?? ''), [rulesMarkdown])
  const tocIdByLine = useMemo(
    () => new Map(toc.map((entry) => [entry.line, entry.id])),
    [toc],
  )
  const headingId = useCallback(
    (node: { position?: { start: { line: number } } } | undefined) =>
      tocIdByLine.get(node?.position?.start.line ?? 0),
    [tocIdByLine],
  )

  useEffect(() => {
    if (!targetSection || !rulesMarkdown) return

    const container = rulesContainerRef.current
    const findAnchor = () =>
      container?.querySelector<HTMLElement>(`#${RULE_SECTION_IDS[targetSection]}`)
    const frame = window.requestAnimationFrame(() => {
      findAnchor()?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
    })
    // Images above the anchor load after the first scroll and push it down:
    // keep it in place until the reader scrolls (or four seconds pass).
    const keepInPlace = () => findAnchor()?.scrollIntoView?.({ block: 'start' })
    const userInput = ['wheel', 'touchstart', 'keydown'] as const
    const stop = () => {
      container?.removeEventListener('load', keepInPlace, true)
      for (const type of userInput) window.removeEventListener(type, stop)
    }
    container?.addEventListener('load', keepInPlace, true)
    for (const type of userInput) window.addEventListener(type, stop, { passive: true })
    const stopTimer = window.setTimeout(stop, 4000)

    return () => {
      window.cancelAnimationFrame(frame)
      window.clearTimeout(stopTimer)
      stop()
    }
  }, [navigationKey, rulesMarkdown, targetSection])

  // Stable components: a new object per render would remount the whole document.
  const markdownComponents = useMemo<Components>(
    () => ({
      h1: ({ children }) => (
        <h2 className="mb-4 font-display text-2xl font-bold text-ink-900">{children}</h2>
      ),
      h2: ({ node, children }) => (
        <h3
          id={headingId(node)}
          className="mt-7 border-t border-line/60 pt-4 font-display text-lg font-medium text-ink-900 first:mt-0 first:border-t-0 first:pt-0"
        >
          {children}
        </h3>
      ),
      h3: ({ node, children }) => (
        <h4 id={headingId(node)} className="mt-5 font-bold text-ink-700">
          {children}
        </h4>
      ),
      p: ({ children }) => <p className="mt-2 first:mt-0">{children}</p>,
      ul: ({ children }) => <ul className="mt-2 list-disc space-y-1 pl-5">{children}</ul>,
      ol: ({ children }) => (
        <ol className="mt-2 list-decimal space-y-1 pl-5">{children}</ol>
      ),
      li: ({ children }) => <li className="pl-1">{children}</li>,
      blockquote: ({ children }) => (
        <blockquote className="mt-3 border-l-4 border-brass-700/50 bg-paper-100 px-3 py-2 italic text-ink-500">
          {children}
        </blockquote>
      ),
      code: ({ children }) => (
        <code className="rounded bg-paper-100 px-1.5 py-0.5 font-mono text-[0.85em] text-vermilion-700">
          {children}
        </code>
      ),
      pre: ({ children }) => {
        const sheet = ordersSheetText(children)
        if (sheet !== null) return <OrdersSheet text={sheet} />
        return (
          <pre className="mt-3 overflow-x-auto rounded-lg border border-line/60 bg-ink-900 p-3 font-mono text-xs leading-relaxed text-paper-50">
            {children}
          </pre>
        )
      },
      table: ({ children }) => (
        <div className="mt-3 overflow-x-auto rounded-lg border border-line/60">
          <table className="min-w-full border-collapse text-left text-xs">
            {children}
          </table>
        </div>
      ),
      th: ({ children }) => (
        <th className="border-b border-line/70 bg-paper-100 px-2.5 py-2 font-semibold text-ink-900">
          {children}
        </th>
      ),
      td: ({ children }) => (
        <td className="border-b border-line/40 px-2.5 py-2 align-top last:border-b-0">
          {children}
        </td>
      ),
      hr: () => <hr className="my-5 border-line/60" />,
      img: ({ src, alt, width }) =>
        width ? (
          <img
            src={src}
            alt={alt ?? ''}
            width={width}
            className="inline-block align-text-bottom"
          />
        ) : (
          <img
            src={src}
            alt={alt ?? ''}
            loading="lazy"
            className="mx-auto mt-3 block h-auto max-h-[32rem] w-auto max-w-full rounded-lg border border-line/60"
          />
        ),
      a: ({ children, href, id }) =>
        href?.startsWith('#') ? (
          <a
            href={href}
            onClick={(event) => {
              event.preventDefault()
              rulesContainerRef.current
                ?.querySelector<HTMLElement>(`#${CSS.escape(href.slice(1))}`)
                ?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
            }}
            className="font-medium text-vermilion-700 underline decoration-brass-700/40 underline-offset-2 hover:text-brass-700"
          >
            {children}
          </a>
        ) : href ? (
          <a
            href={href}
            target="_blank"
            rel="noreferrer"
            className="font-medium text-vermilion-700 underline decoration-brass-700/40 underline-offset-2 hover:text-brass-700"
          >
            {children}
          </a>
        ) : (
          // Anchor of a rules section (`<a id="rules-…"></a>` in the markdown).
          <span id={id}>{children}</span>
        ),
      strong: ({ children }) => (
        <strong className="font-semibold text-ink-900">{children}</strong>
      ),
    }),
    [headingId],
  )

  return (
    <section aria-label={t('app.rules')} className="min-w-0">
      <div className="mb-4 flex items-start justify-between gap-3">
        <p className="text-xs leading-relaxed text-ink-500">{t('rules.reference')}</p>
        <span className="shrink-0 rounded-md border border-line bg-paper-100 px-2 py-1 label-caps text-2xs font-bold text-ink-500">
          {language.toUpperCase()}
        </span>
      </div>

      {error ? (
        <Alert role="alert">{error}</Alert>
      ) : rulesMarkdown ? (
        <div
          ref={rulesContainerRef}
          className={
            variant === 'page'
              ? 'mx-auto max-w-3xl text-base leading-relaxed text-ink-700'
              : 'max-h-[70vh] overflow-y-auto pr-1 text-sm leading-relaxed text-ink-700'
          }
        >
          {toc.length > 0 && (
            <details className="mb-4 rounded-lg border border-line/60 bg-paper-100 px-3 py-2">
              <summary className="cursor-pointer font-semibold text-ink-900">
                {t('rules.toc')}
              </summary>
              <nav
                aria-label={t('rules.toc')}
                className={variant === 'page' ? 'mt-2' : 'mt-2 max-h-72 overflow-y-auto'}
              >
                <ul className="space-y-0.5">
                  {toc.map((entry) => (
                    <li
                      key={entry.id}
                      className={
                        entry.level === 1 ? 'mt-1.5 font-medium' : 'pl-4 text-xs'
                      }
                    >
                      <a
                        href={`#${entry.id}`}
                        onClick={(event) => {
                          event.preventDefault()
                          rulesContainerRef.current
                            ?.querySelector<HTMLElement>(`#${entry.id}`)
                            ?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
                        }}
                        className="text-vermilion-700 underline decoration-brass-700/40 underline-offset-2 hover:text-brass-700"
                      >
                        {entry.text}
                      </a>
                    </li>
                  ))}
                </ul>
              </nav>
            </details>
          )}
          <ReactMarkdown
            remarkPlugins={[remarkGfm]}
            rehypePlugins={[rehypeRaw]}
            components={markdownComponents}
          >
            {rulesMarkdown}
          </ReactMarkdown>
        </div>
      ) : (
        <p className="rounded-lg border border-dashed border-line bg-paper-100 px-3 py-4 text-sm italic text-ink-500">
          {t('rules.loading')}
        </p>
      )}
    </section>
  )
}
