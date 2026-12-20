import { expect, test, type Page } from '@playwright/test'

const SINISTRES = process.env.SINISTRES ?? 'http://127.0.0.1:18142'
const IBAN = 'FR76 3000 6000 0112 3456 7890 189'

// declarer remplit le formulaire comme l'assuré, et rend le numéro du
// dossier que l'écran annonce.
async function declarer(page: Page, nature: string, iban = IBAN) {
  await page.getByLabel('Nature').selectOption({ label: nature })
  await page.getByLabel('Survenu le').fill('2026-04-02')
  await page.getByLabel('IBAN').fill(iban)
  await page.getByRole('button', { name: 'Déclarer' }).click()
}
async function numeroDeclare(page: Page) {
  await expect(page.getByRole('status')).toHaveText(/^Sinistre S-\d+ déclaré\.$/)
  return (await page.getByRole('status').textContent())!.match(/S-\d+/)![0]
}
const dossier = (page: Page, numero: string) => page.getByRole('row', { name: new RegExp(numero) })

test.beforeEach(async ({ page }) => {
  await page.goto('/contrats/H-1042')
  await expect(page.getByRole('heading', { name: 'Contrat H-1042' })).toBeVisible()
})

test('déclarer un dégât des eaux, et le voir réglé sans recharger la page', async ({ page, request }) => {
  await declarer(page, 'Dégât des eaux')
  const numero = await numeroDeclare(page)
  await expect(dossier(page, numero)).toContainText('en expertise')
  // L'expert envoie son rapport ; la saga fait le reste (chapitre V.5).
  const rapport = await request.post(`${SINISTRES}/v1/sinistres/${numero}/expertise`, {
    data: { dommages_centimes: 200000 },
  })
  expect(rapport.status()).toBe(200)
  // Pas d'attente fixe : l'expectation se répète jusqu'à ce que l'écran le
  // dise, ou jusqu'au délai (le suivi recharge à 1, 3, 7, 15 s…).
  await expect(dossier(page, numero)).toContainText('réglé', { timeout: 20_000 })
  await expect(dossier(page, numero)).toContainText(/1\s700,00/)
})

test('un vol que le contrat ne couvre pas : déclaré, puis refusé avec son motif', async ({ page }) => {
  await declarer(page, 'Vol')
  const numero = await numeroDeclare(page)
  await expect(dossier(page, numero)).toContainText('refusé')
  await expect(dossier(page, numero)).toContainText('vol : garantie non souscrite')
})

test('un IBAN faux : le refus sous le champ, et aucun dossier', async ({ page }) => {
  const avant = await page.getByRole('row').count()
  await declarer(page, 'Incendie', 'FR76 3000 6000 0112 3456 7890 198')
  const iban = page.getByLabel('IBAN')
  await expect(iban).toHaveAttribute('aria-invalid', 'true')
  await expect(iban).toHaveAccessibleDescription('IBAN invalide : clé de contrôle fausse')
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Contrat H-1042' })).toBeVisible()
  expect(await page.getByRole('row').count()).toBe(avant)
})
