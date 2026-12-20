import { cleanup } from '@testing-library/react'
import { afterEach, vi } from 'vitest'

// Chaque test part d'un écran vide, d'un réseau neuf et d'une horloge réelle.
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})
