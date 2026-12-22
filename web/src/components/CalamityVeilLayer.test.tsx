import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { CalamityVeilLayer } from '@/components/MapIconLayers'
import { LanguageProvider } from '@/i18n/LanguageContext'
import type { Region, Territory } from '@/types'

function square(id: string, x: number): Territory {
  return {
    id,
    name: id,
    terrain: 'plain',
    village: false,
    points: [
      [x, 0],
      [x + 100, 0],
      [x + 100, 100],
      [x, 100],
    ],
    borders: [],
  }
}

const territories = [square('ROS', 0), square('BRU', 100), square('VAL', 200)]
const regions: Region[] = [
  { id: 'r1', seed: 'ROS', territories: ['ROS', 'BRU'] },
  { id: 'r2', seed: 'VAL', territories: ['VAL'] },
]

function renderVeil(afflicted: Region[]) {
  return render(
    <LanguageProvider>
      <svg>
        <CalamityVeilLayer
          regions={afflicted}
          territories={territories}
          width={300}
          height={100}
          annotationScale={1}
        />
      </svg>
    </LanguageProvider>,
  )
}

describe('CalamityVeilLayer', () => {
  it('draws one veil per afflicted region', () => {
    const { container } = renderVeil(regions)
    expect(container.querySelectorAll('[data-calamity-veil]')).toHaveLength(2)
  })

  it('draws nothing without afflicted regions', () => {
    const { container } = renderVeil([])
    expect(container.querySelector('[data-calamity-veil]')).toBeNull()
  })
})
