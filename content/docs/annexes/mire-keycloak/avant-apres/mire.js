// Annexe D : la mire de connexion du realm « assurance », vue d'un vrai
// navigateur. Pour chaque thème de couleurs demandé, la page de connexion,
// ce qu'elle dit, et une capture ; puis un mot de passe faux, et le refus.
//   node mire.js PHASE clair|sombre…
const puppeteer = require("puppeteer");
const { KEYCLOAK } = process.env;
const [phase, ...schemas] = process.argv.slice(2);

// La demande d'autorisation du BFF (chapitre VII.2.1), avec un défi PKCE
// fixe : on n'ira pas jusqu'à l'échange du code.
const mire = `${KEYCLOAK}/realms/assurance/protocol/openid-connect/auth?` + new URLSearchParams({
  client_id: "espace-assure",
  redirect_uri: "http://127.0.0.1:18145/auth/retour",
  response_type: "code",
  scope: "openid",
  state: "annexe-d",
  code_challenge: "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM",
  code_challenge_method: "S256",
});

// viser : chaque sélecteur de la feuille du thème doit trouver au moins un
// élément de la page (ici, celle du refus, qui a aussi le message d'erreur).
// Un sélecteur qui ne trouve plus rien après une montée de version de
// Keycloak est une règle devenue sans effet : à revoir.
const viser = async (page) => {
  const resultats = await page.evaluate(() => {
    const feuille = [...document.styleSheets].find((f) => f.href && f.href.endsWith("/assurance.css"));
    const selecteurs = [...feuille.cssRules].flatMap((r) => r.selectorText.split(",").map((x) => x.trim()));
    // Un pseudo-élément (::before) ne se cherche pas : on cherche son élément.
    return selecteurs.map((s) => [s, document.querySelectorAll(s.replace(/::?(before|after)$/, "")).length]);
  });
  const vides = resultats.filter(([, n]) => n === 0).map(([s]) => s);
  const hors = new Set([".pf-v5-theme-dark"]); // posée seulement en mode sombre
  const manquants = vides.filter((s) => !hors.has(s));
  console.log(`  sélecteurs: ${resultats.length} dans assurance.css ; sans élément sur la page : ${manquants.length ? manquants.join(", ") : "aucun"}`);
};

const texte = (page, sel) => page.$eval(sel, (e) => e.textContent.trim().replace(/\s+/g, " ")).catch(() => "—");

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  for (const schema of schemas) {
    const page = await navigateur.newPage();
    await page.setViewport({ width: 1000, height: 620 });
    await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: schema === "sombre" ? "dark" : "light" }]);
    await page.goto(mire, { waitUntil: "networkidle0" });
    if (schema === schemas[0]) {
      console.log(`  onglet    : ${await page.title()}`);
      console.log(`  bandeau   : ${await texte(page, "#kc-header-wrapper")}`);
      console.log(`  titre     : ${await texte(page, "#kc-page-title")}`);
      console.log(`  champs    : ${await texte(page, "label[for=username]")} ; ${await texte(page, "label[for=password]")}`);
      console.log(`  bouton    : ${await page.$eval("#kc-login", (e) => e.value || e.textContent.trim())}`);
      const css = await page.$$eval("link[rel=stylesheet]", (ls) => ls.map((l) => new URL(l.href).pathname.replace(/^\/resources\/[^/]+\//, "")));
      console.log(`  feuilles  : ${css.join(", ")}`);
    }
    const fond = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
    const sombre = await page.evaluate(() => document.documentElement.classList.contains("pf-v5-theme-dark"));
    console.log(`  ${schema.padEnd(9)} : fond ${fond}, classe pf-v5-theme-dark ${sombre}`);
    await page.screenshot({ path: `/sortie/${phase}-${schema}.png` });
    if (schema === schemas[0]) {
      await page.type("#username", "martin");
      await page.type("#password", "pas-le-bon");
      await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
      console.log(`  refus     : ${await texte(page, ".kc-feedback-text, #input-error")}`);
      await page.screenshot({ path: `/sortie/${phase}-refus.png` });
      if (phase === "apres") await viser(page);
    }
    await page.close();
  }
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
