import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { DiscordLink } from '@/components/DiscordLink'
import { LanguageProvider } from '@/i18n/LanguageContext'

function renderLink(language: 'en' | 'fr' = 'en') {
  return render(
    <LanguageProvider initialLanguage={language}>
      <DiscordLink />
    </LanguageProvider>,
  )
}

describe('DiscordLink', () => {
  afterEach(() => vi.unstubAllEnvs())

  it('links to the invitation in a new tab without leaking the opener', () => {
    vi.stubEnv('VITE_DISCORD_INVITE_URL', 'https://discord.gg/abc')
    renderLink()

    const link = screen.getByRole('link', { name: 'Join the Discord server' })
    expect(link).toHaveAttribute('href', 'https://discord.gg/abc')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  it('is labelled in French when the language is French', () => {
    vi.stubEnv('VITE_DISCORD_INVITE_URL', 'https://discord.gg/abc')
    renderLink('fr')

    expect(
      screen.getByRole('link', { name: 'Rejoindre le serveur Discord' }),
    ).toBeInTheDocument()
  })

  it.each(['', '   ', 'javascript:alert(1)', 'http://discord.gg/abc', 'nope'])(
    'renders nothing for the invitation %j',
    (value) => {
      vi.stubEnv('VITE_DISCORD_INVITE_URL', value)
      renderLink()

      expect(screen.queryByRole('link')).not.toBeInTheDocument()
    },
  )
})
