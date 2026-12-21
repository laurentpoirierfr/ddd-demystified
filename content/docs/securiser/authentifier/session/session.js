// VII.2.2 : la session de Mme Martin, vue du navigateur. Où sont les jetons ?
// Puis une page piégée, sur un autre port, qui tente une déclaration ; puis
// la déconnexion.
const puppeteer = require("puppeteer");
const { ESPACE, PIEGE } = process.env;

async function remplir(page, selecteur, valeur) {
  await page.evaluate((sel, v) => {
    const el = document.querySelector(sel);
    const proto = el.tagName === "SELECT" ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(el, v);
    el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
  }, selecteur, valeur);
}

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.setViewport({ width: 1000, height: 520 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  // Toutes les réponses du BFF : un jeton (un JWT commence par « eyJ ») y
  // serait-il passé ?
  let reponses = 0, jwt = 0;
  page.on("response", async (r) => {
    if (!r.url().startsWith(ESPACE)) return;
    reponses++;
    const entetes = JSON.stringify(r.headers());
    const corps = r.status() >= 300 && r.status() < 400 ? "" : await r.text().catch(() => "");
    if (/eyJ[\w-]+\.eyJ/.test(entetes + corps)) jwt++;
  });

  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  await Promise.all([page.waitForNavigation(), page.click("[role=alert] a")]);
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector(".compte");

  await remplir(page, "select[aria-label=Nature]", "degat-des-eaux");
  await remplir(page, "input[aria-label='Survenu le']", "2026-04-02");
  await remplir(page, "input[aria-label=IBAN]", "FR76 3000 6000 0112 3456 7890 189");
  await page.click("button[type=submit]");
  await page.waitForSelector("form [role=status]");
  const declare = await page.$eval("form [role=status]", (e) => e.textContent);

  console.log("== Connectée, Mme Martin déclare depuis son espace");
  console.log(`  ${declare}`);
  console.log("\n== Ce que le navigateur détient");
  const cookie = (await page.cookies(ESPACE)).find((c) => c.name.endsWith("espace_session"));
  console.log(`  cookie ${cookie.name} : HttpOnly ${cookie.httpOnly}, SameSite ${cookie.sameSite}, Secure ${cookie.secure}`);
  console.log(`  document.cookie vu par le script de la page : « ${await page.evaluate(() => document.cookie)} »`);
  console.log(`  localStorage, sessionStorage : ${await page.evaluate(() => localStorage.length + sessionStorage.length)} entrée`);
  console.log(`  réponses du BFF : ${reponses}, dont ${jwt} contenant un jeton`);

  console.log("\n== Une page piégée, sur un autre port, poste une déclaration");
  const attendue = page.waitForResponse((r) => r.url().startsWith(ESPACE) && r.request().method() === "POST");
  await page.goto(`${PIEGE}/piege.html`);
  const reponse = await attendue;
  console.log(`  POST depuis ${new URL(PIEGE).origin} : ${reponse.status()} ${JSON.parse(await reponse.text()).detail}`);

  console.log("\n== Déconnexion");
  await page.goto(`${ESPACE}/contrats/H-1042`, { waitUntil: "networkidle0" });
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click(".compte button")]);
  console.log(`  revenue sur ${new URL(page.url()).pathname}, /api/moi : ${await page.evaluate(() => fetch("/api/moi").then((r) => r.text()).then((t) => t.trim()))}`);
  const ancien = await fetch(`${ESPACE}/api/espace/H-1042`, { headers: { Cookie: `${cookie.name}=${cookie.value}` } });
  console.log(`  l'ancien cookie, rejoué : ${ancien.status}`);
  await page.goto(`${ESPACE}/auth/connexion?retour=/`, { waitUntil: "networkidle0" });
  console.log(`  se reconnecter : Keycloak redemande le mot de passe : ${(await page.$("#password")) ? "oui" : "non"}`);
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
