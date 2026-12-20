import { act, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { espace, fauxBFF, sinistre } from '../test/faux-bff'
import { EspacePage } from './EspacePage'

// Le suivi, sur une horloge simulée : les 60 secondes du chapitre VI.2.2
// passent en quelques millisecondes.
describe('Suivre un dossier qui avance seul', () => {
  it('recharge à 1, 3 et 7 s tant qu’un dossier avance, puis plus du tout', async () => {
    vi.useFakeTimers()
    const enExpertise = { status: 200, corps: espace([sinistre({ etat: 'en_expertise' })]) }
    const regle = { status: 200, corps: espace([sinistre({ etat: 'regle', indemnite_centimes: 170000 })]) }
    const requetes = fauxBFF(enExpertise, enExpertise, enExpertise, regle)
    const debut = Date.now()
    render(<EspacePage contrat="H-1042" />)
    // Le premier chargement d'abord : sans minuteur en attente, l'horloge
    // sauterait les 7 s avant que le suivi n'ait commencé.
    await act(() => vi.advanceTimersByTimeAsync(0))
    await act(() => vi.advanceTimersByTimeAsync(7_000))
    expect(screen.getByRole('row', { name: /S-000001/ }).textContent).toContain('réglé')
    await act(() => vi.advanceTimersByTimeAsync(60_000))
    expect(requetes.map((r) => r.a - debut)).toEqual([0, 1000, 3000, 7000])
  })
})
