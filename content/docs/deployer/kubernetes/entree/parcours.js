// VIII.2.3 : Mme Martin dans le cluster, par Traefik : l'espace assuré sur
// espace.localhost, la connexion sur keycloak.localhost ; écran en thème
// sombre.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;

const entrees = (page) => page.$$eval(".menu a", (as) => as.map((a) => a.textContent.trim()).join(" · "));

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.setViewport({ width: 1000, height: 560 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  await page.goto(`${ESPACE}/auth/connexion?retour=%2Fcontrats`, { waitUntil: "networkidle0" });
  console.log("  page de connexion : " + new URL(page.url()).host);
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector("main table").catch(async (e) => { console.error(page.url(), await page.$eval("main", (m) => m.textContent)); throw e; });
  console.log("  de retour sur     : " + new URL(page.url()).host + new URL(page.url()).pathname);
  console.log("  menu              : " + (await entrees(page)));
  const lignes = await page.$$eval("main tbody tr", (trs) => trs.map((tr) => [...tr.cells].map((c) => c.textContent).join(" | ")));
  console.log("  contrats          : " + lignes.join(" ; "));
  await page.screenshot({ path: "/sortie/martin.png" });
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
