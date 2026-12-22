// VII.7.2 : le menu dans le navigateur, pour l'anonyme puis pour Mme
// Martin, connectée ; les écrans en thème sombre.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;

const entrees = (page) => page.$$eval(".menu a", (as) => as.map((a) => a.textContent.trim()).join(" · "));

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.setViewport({ width: 1000, height: 560 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  await page.goto(`${ESPACE}/urgence`, { waitUntil: "networkidle0" });
  await page.waitForSelector(".menu a");
  console.log("== Dans le navigateur, l'anonyme");
  console.log("  menu : " + (await entrees(page)));
  await page.screenshot({ path: "/sortie/anonyme.png" });

  await page.goto(`${ESPACE}/auth/connexion?retour=%2Fcontrats`, { waitUntil: "networkidle0" });
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector("main table");
  console.log("\n== Mme Martin, connectée, sur « Mes contrats »");
  console.log("  menu    : " + (await entrees(page)));
  const lignes = await page.$$eval("main tbody tr", (trs) => trs.map((tr) => [...tr.cells].map((c) => c.textContent).join(" | ")));
  console.log("  contrats: " + lignes.join(" ; "));
  await page.screenshot({ path: "/sortie/martin.png" });
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
