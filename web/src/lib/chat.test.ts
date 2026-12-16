import { describe, expect, it, vi } from 'vitest'

import {
  buildTimeline,
  chatLength,
  conversationKey,
  mergeMessages,
  normalizeChatMessage,
  otherHouse,
  sendChatText,
  splitChatMessage,
  toChatTimestamp,
  totalUnread,
  unreadCount,
  unreadByAuthor,
  initialChannel,
  channelStatus,
  type ChatMessage,
  type ChatPostBody,
} from '@/lib/chat'

function message(
  id: string,
  at: string,
  turn: number,
  extra: Partial<ChatMessage> = {},
): ChatMessage {
  return {
    id,
    channel: 'public',
    authorHouseId: 'P1',
    body: id,
    createdAt: toChatTimestamp(at) as string,
    turn: {
      turn,
      season: 'spring',
      year: 1011 + Math.floor((turn - 1) / 4),
      phase: 'regular',
    },
    ...extra,
  }
}

describe('splitChatMessage', () => {
  it('keeps a short text whole and drops nothing', () => {
    expect(splitChatMessage('  hello  ')).toEqual([{ text: 'hello', start: 0 }])
    expect(splitChatMessage('   ')).toEqual([])
  })

  it('never exceeds the chunk size', () => {
    const text = Array.from({ length: 400 }, (_, i) => `mot${i}`).join(' ')
    const chunks = splitChatMessage(text, 500, 100)
    expect(chunks.length).toBeGreaterThan(1)
    for (const chunk of chunks) expect(chatLength(chunk.text)).toBeLessThanOrEqual(500)
    expect(chunks.map((chunk) => chunk.text).join(' ')).toBe(text)
  })

  it('prefers a paragraph break to a sentence end', () => {
    const first = 'a'.repeat(100)
    const text = `${first}.  ${'b'.repeat(100)}.\n\n${'c'.repeat(100)}`
    const chunks = splitChatMessage(text, 250)
    expect(chunks.map((chunk) => chunk.text)).toEqual([
      `${first}.  ${'b'.repeat(100)}.`,
      'c'.repeat(100),
    ])
  })

  it('falls back to a sentence end, then to a word boundary', () => {
    const sentences = `${'a'.repeat(100)}. ${'b'.repeat(100)}. ${'c'.repeat(100)}`
    expect(splitChatMessage(sentences, 250).map((chunk) => chunk.text)).toEqual([
      `${'a'.repeat(100)}. ${'b'.repeat(100)}.`,
      'c'.repeat(100),
    ])
    const words = `${'a'.repeat(100)} ${'b'.repeat(100)} ${'c'.repeat(100)}`
    expect(splitChatMessage(words, 250).map((chunk) => chunk.text)).toEqual([
      `${'a'.repeat(100)} ${'b'.repeat(100)}`,
      'c'.repeat(100),
    ])
  })

  it('cuts exactly at the limit when a word boundary falls there', () => {
    const text = `${'a'.repeat(9)} ${'b'.repeat(9)}`
    expect(splitChatMessage(text, 9).map((chunk) => chunk.text)).toEqual([
      'a'.repeat(9),
      'b'.repeat(9),
    ])
  })

  it('cuts inside a word only when the word alone exceeds the size', () => {
    const chunks = splitChatMessage(`abc ${'x'.repeat(12)} def`, 5, 20)
    expect(chunks.map((chunk) => chunk.text)).toEqual([
      'abc',
      'xxxxx',
      'xxxxx',
      'xx',
      'def',
    ])
  })

  it('counts characters, not bytes or UTF-16 units', () => {
    const emoji = '😀'.repeat(300)
    const text = `${emoji} ${'é'.repeat(300)}`
    const chunks = splitChatMessage(text)
    expect(chunks.map((chunk) => chunk.text)).toEqual([emoji, 'é'.repeat(300)])
    expect(chatLength(text)).toBe(601)
    const cut = splitChatMessage('😀'.repeat(600), 500, 8)
    expect(cut.map((chunk) => Array.from(chunk.text).length)).toEqual([500, 100])
    for (const chunk of cut) expect(chunk.text).toBe(Array.from(chunk.text).join(''))
  })

  it('records where each chunk starts in the trimmed text', () => {
    const text = `${'a'.repeat(300)}\n\n${'b'.repeat(300)}`
    const chunks = splitChatMessage(text)
    expect(chunks[1].start).toBe(302)
    expect(text.slice(chunks[1].start)).toBe('b'.repeat(300))
  })

  it('falls back to denser breaks when paragraph breaks would need nine parts', () => {
    const paragraph = Array.from({ length: 88 }, () => 'word').join(' ')
    const text = Array.from({ length: 9 }, () => paragraph).join('\n\n')
    expect(chatLength(text)).toBeLessThanOrEqual(4000)
    const chunks = splitChatMessage(text)
    expect(chunks.length).toBeLessThanOrEqual(8)
    for (const chunk of chunks) expect(chatLength(chunk.text)).toBeLessThanOrEqual(500)
  })
})

describe('buildTimeline', () => {
  it('opens each turn with messages with a separator and skips empty turns', () => {
    const items = buildTimeline([
      message('b', '2026-01-01T10:00:02Z', 5, { authorHouseId: 'P2' }),
      message('a', '2026-01-01T10:00:00Z', 1),
      message('c', '2026-01-01T10:00:03Z', 5),
    ])
    expect(items.map((item) => item.kind)).toEqual([
      'separator',
      'message',
      'separator',
      'message',
      'message',
    ])
    const separators = items.flatMap((item) =>
      item.kind === 'separator' ? [item.turn.turn] : [],
    )
    expect(separators).toEqual([1, 5])
  })

  it('appends a final separator for the current turn only when it has no message yet', () => {
    const turn = {
      turn: 6,
      season: 'summer' as const,
      year: 1012,
      phase: 'regular' as const,
    }
    const items = buildTimeline([message('a', '2026-01-01T10:00:00Z', 5)], turn)
    expect(items.at(-1)).toMatchObject({ kind: 'separator', current: true, turn })
    const inTurn = buildTimeline([message('a', '2026-01-01T10:00:00Z', 6)], turn)
    expect(inTurn.filter((item) => item.kind === 'separator')).toHaveLength(1)
    expect(buildTimeline([], turn)).toEqual([])
  })

  it('groups consecutive parts of one batch by one author', () => {
    const batch = { batchId: 'x', parts: 3 }
    const items = buildTimeline([
      message('1', '2026-01-01T10:00:00Z', 1, { ...batch, part: 1 }),
      message('2', '2026-01-01T10:00:01Z', 1, { ...batch, part: 2 }),
      message('3', '2026-01-01T10:00:02Z', 1, { ...batch, part: 3 }),
      message('4', '2026-01-01T10:00:03Z', 1),
    ])
    const groups = items.flatMap((item) =>
      item.kind === 'message' ? [item.messages.length] : [],
    )
    expect(groups).toEqual([3, 1])
  })

  it('does not group parts interleaved with another author or split by a turn', () => {
    const batch = { batchId: 'x', parts: 2 }
    const interleaved = buildTimeline([
      message('1', '2026-01-01T10:00:00Z', 1, { ...batch, part: 1 }),
      message('2', '2026-01-01T10:00:01Z', 1, { authorHouseId: 'P2' }),
      message('3', '2026-01-01T10:00:02Z', 1, { ...batch, part: 2 }),
    ])
    expect(interleaved.filter((item) => item.kind === 'message')).toHaveLength(3)
    const overTurns = buildTimeline([
      message('1', '2026-01-01T10:00:00Z', 1, { ...batch, part: 1 }),
      message('2', '2026-01-01T10:00:01Z', 2, { ...batch, part: 2 }),
    ])
    expect(overTurns.filter((item) => item.kind === 'message')).toHaveLength(2)
  })
})

describe('house rename events', () => {
  it('keeps a rename as its own timeline entry', () => {
    const rename = message('r', '2026-01-01T10:00:01Z', 5, {
      kind: 'house_renamed',
      previousName: 'P1',
      body: 'House Stark',
    })
    const items = buildTimeline([
      message('a', '2026-01-01T10:00:00Z', 5, { batchId: 'b', part: 1, parts: 2 }),
      rename,
      message('c', '2026-01-01T10:00:02Z', 5, { batchId: 'b', part: 2, parts: 2 }),
    ])
    expect(items.map((item) => item.kind)).toEqual([
      'separator',
      'message',
      'event',
      'message',
    ])
  })

  it('reads the event fields of a stored message', () => {
    const normalized = normalizeChatMessage({
      id: 'r',
      channel: 'public',
      authorHouseId: 'P1',
      body: 'House Stark',
      createdAt: '2026-01-01T10:00:00Z',
      turn: { turn: 1, season: 'spring', year: 1011, phase: 'regular' },
      kind: 'house_renamed',
      previousName: 'P1',
    })
    expect(normalized).toMatchObject({ kind: 'house_renamed', previousName: 'P1' })
  })
})

describe('unread counts', () => {
  const messages = [
    message('a', '2026-01-01T10:00:00Z', 1, { authorHouseId: 'P2' }),
    message('b', '2026-01-01T10:00:05Z', 1, { authorHouseId: 'P1' }),
    message('c', '2026-01-01T10:00:10Z', 1, { authorHouseId: 'P2' }),
  ]

  it('counts only others’ messages after the read cursor', () => {
    expect(unreadCount(messages, toChatTimestamp('2026-01-01T10:00:00Z'), 'P1')).toBe(1)
    expect(unreadCount(messages, toChatTimestamp('2026-01-01T10:00:10Z'), 'P1')).toBe(0)
  })

  it('counts everything from others when the channel was never read', () => {
    expect(unreadCount(messages, undefined, 'P1')).toBe(2)
  })

  it('sums the channels', () => {
    expect(totalUnread({ public: 2, P1_P2: 3 })).toBe(5)
  })
})

describe('helpers', () => {
  it('builds conversation keys like the backend', () => {
    expect(conversationKey('P3', 'P1')).toBe('P1_P3')
    expect(otherHouse('P1_P3', 'P3')).toBe('P1')
    expect(otherHouse('P1_P3', 'P2')).toBeNull()
  })

  it('keeps microseconds and a fixed width in timestamps', () => {
    expect(toChatTimestamp('2026-01-01T10:00:00.5Z')).toBe(
      '2026-01-01T10:00:00.500000000Z',
    )
    expect(toChatTimestamp({ seconds: 1767261600, nanoseconds: 123456000 })).toBe(
      '2026-01-01T10:00:00.123456000Z',
    )
    expect(toChatTimestamp('nope')).toBeUndefined()
  })

  it('merges pages without duplicates, oldest first', () => {
    const a = message('a', '2026-01-01T10:00:00Z', 1)
    const b = message('b', '2026-01-01T10:00:01Z', 1)
    expect(mergeMessages([b], [a, b]).map((m) => m.id)).toEqual(['a', 'b'])
  })
})

describe('sendChatText', () => {
  const long = `${'a'.repeat(400)}\n\n${'b'.repeat(400)}\n\n${'c'.repeat(400)}`

  it('sends one message without batch fields', async () => {
    const post = vi.fn().mockResolvedValue(undefined)
    const outcome = await sendChatText({ text: 'bonjour', post })
    expect(post).toHaveBeenCalledWith({ body: 'bonjour' })
    expect(outcome).toMatchObject({ sent: 1, total: 1, remaining: '', cancelled: false })
  })

  it('sends the chunks in order, waiting for each acknowledgement and the delay', async () => {
    const events: string[] = []
    const post = vi.fn(async (body: ChatPostBody) => {
      events.push(`post ${body.part}`)
      await Promise.resolve()
      events.push(`ack ${body.part}`)
    })
    const wait = vi.fn(async (ms: number) => {
      events.push(`wait ${ms}`)
    })
    const progress: Array<[number, number]> = []
    const outcome = await sendChatText({
      text: long,
      post,
      wait,
      newBatchId: () => 'batch-1',
      onProgress: (done, total) => progress.push([done, total]),
    })
    expect(events).toEqual([
      'post 1',
      'ack 1',
      'wait 1000',
      'post 2',
      'ack 2',
      'wait 1000',
      'post 3',
      'ack 3',
    ])
    expect(
      post.mock.calls.map(([body]) => [body.batchId, body.part, body.parts]),
    ).toEqual([
      ['batch-1', 1, 3],
      ['batch-1', 2, 3],
      ['batch-1', 3, 3],
    ])
    expect(progress).toEqual([
      [1, 3],
      [2, 3],
      [3, 3],
    ])
    expect(outcome).toMatchObject({ sent: 3, remaining: '' })
  })

  it('stops at a failure and returns the unsent text', async () => {
    const failure = new Error('boom')
    const post = vi.fn().mockResolvedValueOnce(undefined).mockRejectedValueOnce(failure)
    const outcome = await sendChatText({ text: long, post, wait: async () => undefined })
    expect(post).toHaveBeenCalledTimes(2)
    expect(outcome.sent).toBe(1)
    expect(outcome.error).toBe(failure)
    expect(outcome.remaining).toBe(`${'b'.repeat(400)}\n\n${'c'.repeat(400)}`)
  })

  it('returns the rest to the input when cancelled between two chunks', async () => {
    const controller = new AbortController()
    const post = vi.fn(async () => {
      controller.abort()
    })
    const outcome = await sendChatText({
      text: long,
      post,
      signal: controller.signal,
      wait: async () => undefined,
    })
    expect(post).toHaveBeenCalledTimes(1)
    expect(outcome).toMatchObject({ sent: 1, total: 3, cancelled: true })
    expect(outcome.remaining).toBe(`${'b'.repeat(400)}\n\n${'c'.repeat(400)}`)
  })

  it('really waits at least the minimum interval between chunks', async () => {
    vi.useFakeTimers()
    try {
      const post = vi.fn().mockResolvedValue(undefined)
      const pending = sendChatText({ text: long, post })
      await vi.advanceTimersByTimeAsync(0)
      expect(post).toHaveBeenCalledTimes(1)
      await vi.advanceTimersByTimeAsync(999)
      expect(post).toHaveBeenCalledTimes(1)
      await vi.advanceTimersByTimeAsync(1)
      expect(post).toHaveBeenCalledTimes(2)
      await vi.advanceTimersByTimeAsync(1000)
      await expect(pending).resolves.toMatchObject({ sent: 3 })
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('unread by author and initial channel', () => {
  const at = (id: string, author: string, time: string) =>
    ({ id, authorHouseId: author, createdAt: toChatTimestamp(time) }) as ChatMessage
  it('groups unread messages by author, ignoring own and read ones', () => {
    const messages = [
      at('1', 'P2', '2026-01-01T10:00:00Z'),
      at('2', 'P3', '2026-01-01T10:00:05Z'),
      at('3', 'P3', '2026-01-01T10:00:06Z'),
      at('4', 'P1', '2026-01-01T10:00:07Z'),
    ]
    expect(
      unreadByAuthor(messages, toChatTimestamp('2026-01-01T10:00:01Z') as string, 'P1'),
    ).toEqual({ P3: 2 })
  })
  it('picks the single conversation with unread, else public', () => {
    expect(initialChannel({ public: 0, P1_P2: 2, P1_P3: 0 })).toBe('P1_P2')
    expect(initialChannel({ P1_P2: 2, P1_P3: 1 })).toBe('public')
    expect(initialChannel({})).toBe('public')
  })
})

describe('channelStatus', () => {
  const other = message('a', '2026-01-01T10:00:00Z', 1, { authorHouseId: 'P2' })
  const mine = message('b', '2026-01-01T10:00:10Z', 1, { authorHouseId: 'P1' })
  const read = toChatTimestamp('2026-01-01T10:00:05Z')
  const readAll = toChatTimestamp('2026-01-01T11:00:00Z')

  it('is unread while another house wrote after the read cursor', () => {
    expect(channelStatus([other], {}, 'P1')).toBe('unread')
    expect(
      channelStatus(
        [other],
        { lastReadAt: toChatTimestamp('2026-01-01T09:00:00Z') },
        'P1',
      ),
    ).toBe('unread')
  })

  it('is unanswered when everything is read and the last message is from another house', () => {
    expect(channelStatus([other], { lastReadAt: read }, 'P1')).toBe('unanswered')
  })

  it('is answered when the last message is the own house, or the channel is empty', () => {
    expect(channelStatus([other, mine], { lastReadAt: readAll }, 'P1')).toBe('answered')
    expect(channelStatus([], {}, 'P1')).toBe('answered')
  })

  it('is answered once acknowledged, and unread then unanswered again after a new message', () => {
    const acknowledgedAt = toChatTimestamp('2026-01-01T10:30:00Z')
    expect(channelStatus([other], { lastReadAt: read, acknowledgedAt }, 'P1')).toBe(
      'answered',
    )
    const again = message('c', '2026-01-01T10:40:00Z', 1, { authorHouseId: 'P2' })
    expect(
      channelStatus([other, again], { lastReadAt: read, acknowledgedAt }, 'P1'),
    ).toBe('unread')
    expect(
      channelStatus([other, again], { lastReadAt: readAll, acknowledgedAt }, 'P1'),
    ).toBe('unanswered')
  })

  it('ignores system events for the last message', () => {
    const renamed = message('d', '2026-01-01T10:50:00Z', 1, {
      authorHouseId: 'P2',
      kind: 'house_renamed',
    })
    expect(channelStatus([other, mine, renamed], { lastReadAt: readAll }, 'P1')).toBe(
      'answered',
    )
  })
})

describe('initialChannel with unanswered channels', () => {
  it('falls back to unanswered channels when nothing is unread', () => {
    expect(initialChannel({ public: 0, P1_P2: 0 }, ['P1_P2'])).toBe('P1_P2')
    expect(initialChannel({ public: 0, P1_P2: 0 }, ['P1_P2', 'public'])).toBe('public')
    expect(initialChannel({ public: 0, P1_P2: 1 }, ['P1_P3'])).toBe('P1_P2')
  })
})
