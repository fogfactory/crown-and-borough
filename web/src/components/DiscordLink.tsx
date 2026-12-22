import { IconBrandDiscord } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import { cn } from '@/lib/utils'

/** Invitation link of the community server, set at build time; empty when unset or not HTTPS. */
export function discordInviteUrl(): string {
  const raw = import.meta.env.VITE_DISCORD_INVITE_URL?.trim() ?? ''
  try {
    const url = new URL(raw)
    return url.protocol === 'https:' ? url.href : ''
  } catch {
    return ''
  }
}

/** Icon link to the Discord invitation, opened in a new tab; renders nothing without an invitation. */
export function DiscordLink({ className }: { className?: string }) {
  const { t } = useLanguage()
  const href = discordInviteUrl()
  if (!href) return null

  return (
    <Button
      asChild
      variant="ghost"
      size="icon"
      className={cn('size-11 text-ink-500 lg:size-8', className)}
    >
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer"
        aria-label={t('app.discord')}
        title={t('app.discord')}
      >
        <IconBrandDiscord aria-hidden="true" className="size-5" />
      </a>
    </Button>
  )
}
