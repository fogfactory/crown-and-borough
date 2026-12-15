import { CreditsPanel } from '@/components/CreditsPanel'
import { FaqPanel } from '@/components/FaqPanel'
import { PageHeader } from '@/components/PageHeader'
import { RulesPanel } from '@/components/RulesPanel'
import { Card, CardContent } from '@/components/ui/card'
import { useLanguage } from '@/i18n/LanguageContext'

export type InfoPageKind = 'rules' | 'faq' | 'credits'

const PAGES = {
  rules: { title: 'rules.pageTitle', intro: 'rules.pageIntro' },
  faq: { title: 'faq.title', intro: 'faq.intro' },
  credits: { title: 'credits.title', intro: 'credits.intro' },
} as const

export function InfoPage({ kind }: { kind: InfoPageKind }) {
  const { t } = useLanguage()

  return (
    <div className="space-y-6">
      <PageHeader title={t(PAGES[kind].title)} intro={t(PAGES[kind].intro)} />

      <Card className="border-line">
        <CardContent className="p-4 sm:p-8">
          {kind === 'rules' && <RulesPanel variant="page" />}
          {kind === 'faq' && <FaqPanel showHeading={false} />}
          {kind === 'credits' && <CreditsPanel />}
        </CardContent>
      </Card>
    </div>
  )
}
