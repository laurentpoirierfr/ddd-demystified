import { defineConfig } from '@playwright/test'

// Les parcours de bout en bout : l'application servie par le BFF, devant le
// vrai système (Contrats, Sinistres, Indemnisation, PostgreSQL, Redpanda,
// NATS). ESPACE est l'adresse du BFF ; SINISTRES celle de l'API Sinistres,
// pour jouer l'expert, qui n'a pas d'écran ici.
export default defineConfig({
  testDir: 'e2e',
  // Un seul système, partagé : les parcours passent l'un après l'autre.
  workers: 1,
  retries: 0,
  reporter: [['list']],
  outputDir: '/tmp/playwright',
  use: {
    baseURL: process.env.ESPACE ?? 'http://127.0.0.1:18145',
    colorScheme: 'dark',
    trace: 'retain-on-failure',
  },
})
