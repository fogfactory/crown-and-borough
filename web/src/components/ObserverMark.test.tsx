import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { LanguageProvider } from '@/i18n/LanguageContext'

import { ObserverMark } from './ObserverMark'

describe('ObserverMark', () => {
  it('is labelled for assistive technologies', () => {
    render(
      <LanguageProvider>
        <ObserverMark />
      </LanguageProvider>,
    )
    expect(screen.getByRole('img', { name: /Observer|Observateur/ })).toBeTruthy()
  })
})
