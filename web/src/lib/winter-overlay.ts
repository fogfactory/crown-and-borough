import type { PlayerId, WinterLinePreview } from '@/types'

export type WinterIntentionKind =
  | 'build'
  | 'recruit_troop'
  | 'recruit_noble'
  | 'transfer_noble'
  | 'hostage'
  | 'dungeon'
  | 'capital'
  | 'transfer'
  | 'fief_found'
  | 'fief_assign'
  | 'fief_annex'
  | 'fief_rank'
  | 'fief_renounce'
  | 'royal'
  | 'error'

export type WinterIntentionSource = 'draft' | 'submitted'

export interface WinterIntention {
  kind: WinterIntentionKind
  line: number
  valid: boolean
  source: WinterIntentionSource
  color?: string
  /** Player whose arms draw the intention's pieces. */
  player?: PlayerId
  territory?: string
  /** Present only for `fief_found` (a founding or a split): the whole group, capital first. */
  territories?: string[]
  sourceTerritory?: string
  targetTerritory?: string
  amount?: number
  noble?: string
  infrastructure?: 'mill' | 'castle' | 'supply_depot'
  level?: number
  /** Engine rejection reason, translated with `reports.reason.*`. */
  reason?: string
  reasonValues?: Record<string, string | number>
  /** Already localized explanation of a line that does not parse. */
  message?: string
  warning?: boolean
  label: string
}

export interface WinterOverlayOptions {
  source?: WinterIntentionSource
  color?: string
  player?: PlayerId
}

const INSUFFICIENT_RESOURCES = 'insufficient_resources'

function lineText(draft: string, line: number): string {
  return draft.replace(/\r\n/g, '\n').split('\n')[line - 1]?.trim() || `Line ${line}`
}

function kindOf(preview: WinterLinePreview): WinterIntentionKind {
  switch (preview.type) {
    case 'build':
      return 'build'
    case 'recruit_troop':
      return 'recruit_troop'
    case 'recruit_noble':
      return 'recruit_noble'
    case 'transfer_noble':
      return 'transfer_noble'
    case 'hostage':
      return 'hostage'
    case 'dungeon':
      return 'dungeon'
    case 'elect_capital':
      return 'capital'
    case 'transfer':
      return 'transfer'
    case 'found_fief':
      return 'fief_found'
    case 'assign_fief':
      return 'fief_assign'
    case 'annex_territory':
      return 'fief_annex'
    case 'change_rank':
      return 'fief_rank'
    case 'renounce_title':
      return 'fief_renounce'
    case 'royal_annex':
    case 'royal_rank':
    case 'royal_found':
    case 'royal_grant':
      return 'royal'
    default:
      return 'error'
  }
}

/**
 * Turns the server's simulated winter lines into map intentions. A line the
 * engine would refuse only for lack of resources stays drawn as a warning;
 * any other refusal or a malformed line becomes an error marker.
 */
export function buildWinterIntentions(
  lines: WinterLinePreview[],
  draft: string,
  options: WinterOverlayOptions = {},
): WinterIntention[] {
  const source = options.source ?? 'draft'
  return lines.flatMap((preview): WinterIntention[] => {
    if (preview.status === 'discard') return []
    // Draws, discards and dignities touch no territory: nothing to draw on the map
    // unless the engine refuses them.
    if (
      (preview.type === 'draw_noble' ||
        preview.type === 'play_dignity' ||
        preview.type === 'calamity_veto' ||
        preview.type === 'renounce_claim' ||
        preview.type === 'discard_noble_card') &&
      preview.status !== 'rejected' &&
      preview.status !== 'invalid'
    ) {
      return []
    }
    const label = lineText(draft, preview.line)
    const common = {
      line: preview.line,
      source,
      color: options.color,
      player: options.player,
      label,
    }
    if (preview.status === 'invalid') {
      return [{ ...common, kind: 'error', valid: false, message: preview.message }]
    }
    const warning =
      preview.status === 'rejected' && preview.reason === INSUFFICIENT_RESOURCES
    const refused = preview.status === 'rejected' && !warning
    const transfer = preview.type === 'transfer'
    return [
      {
        ...common,
        kind: refused ? 'error' : kindOf(preview),
        valid: !refused,
        warning: warning || undefined,
        reason: preview.reason,
        territory: transfer && !refused ? undefined : preview.territory,
        sourceTerritory: transfer ? preview.source : undefined,
        targetTerritory: transfer ? preview.target : undefined,
        amount: transfer ? preview.amount : undefined,
        noble: preview.noble,
        infrastructure: preview.infrastructure,
        level: preview.level,
        territories: preview.type === 'found_fief' ? preview.territories : undefined,
      },
    ]
  })
}
