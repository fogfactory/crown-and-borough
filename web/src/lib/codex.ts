// Types and requests of the learning codex (GET /api/codex/..., public).

export interface CodexCheck {
  question: string
  options: string[]
  answer: number
  explain: string
}

export interface CodexSlide {
  id: string
  title: string
  kind: string
  cites: string[]
  concepts: string[]
  check?: CodexCheck | null
  image?: string
  image_alt?: string
  why?: string
  body: string
}

export interface CodexDeck {
  id: string
  kind?: string
  title: string
  summary: string
  minutes: number
  slides: CodexSlide[]
}

export interface CodexJourney {
  id: string
  title: string
  goal: string
  done_when: string
  deck_list: CodexDeck[]
}

export interface CodexTrack {
  id: string
  title: string
  assumes: string
  done_when: string
}

export interface CodexTrackDeck extends CodexDeck {
  mode: 'full' | 'skim'
}

export interface CodexResolvedTrack extends CodexTrack {
  deck_list: CodexTrackDeck[]
}

export interface CodexConcept {
  id: string
  name: string
  definition: string
  aliases: string[] | null
}

async function codexRequest<T>(
  path: string,
  language: string,
  signal?: AbortSignal,
): Promise<T> {
  const separator = path.includes('?') ? '&' : '?'
  const response = await fetch(`/api/codex/${path}${separator}lang=${language}`, {
    signal,
  })
  if (!response.ok) {
    throw new Error(String(response.status))
  }
  return (await response.json()) as T
}

/** Loads every journey with its decks. */
export async function loadCodexJourneys(
  language: string,
  signal?: AbortSignal,
): Promise<CodexJourney[]> {
  const summaries = await codexRequest<{ id: string }[]>('journeys', language, signal)
  return Promise.all(
    summaries.map((journey) =>
      codexRequest<CodexJourney>(
        `journeys/${encodeURIComponent(journey.id)}`,
        language,
        signal,
      ),
    ),
  )
}

export function loadCodexConcept(
  id: string,
  language: string,
  signal?: AbortSignal,
): Promise<CodexConcept> {
  return codexRequest<CodexConcept>(
    `concepts/${encodeURIComponent(id)}`,
    language,
    signal,
  )
}

export interface CodexRulePassage {
  id: string
  title: string
  text: string
}

/** Loads the canonical passage of the player rules that carries an anchor. */
export function loadCodexRule(
  id: string,
  language: string,
  signal?: AbortSignal,
): Promise<CodexRulePassage> {
  return codexRequest<CodexRulePassage>(
    `rules/${encodeURIComponent(id)}`,
    language,
    signal,
  )
}

/** Loads the profiles (personas) a player can follow. */
export function loadCodexTracks(
  language: string,
  signal?: AbortSignal,
): Promise<CodexTrack[]> {
  return codexRequest<CodexTrack[]>('tracks', language, signal)
}

/** Loads the decks of a profile, a skimmed deck holding its essential slides. */
export function loadCodexTrack(
  id: string,
  language: string,
  signal?: AbortSignal,
): Promise<CodexResolvedTrack> {
  return codexRequest<CodexResolvedTrack>(
    `tracks/${encodeURIComponent(id)}`,
    language,
    signal,
  )
}
