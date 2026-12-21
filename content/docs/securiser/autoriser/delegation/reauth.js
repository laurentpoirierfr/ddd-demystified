// VII.3.3 : changer l'IBAN de l'indemnité est un geste sensible (exigence
// E2). Une session ouverte depuis plus de AUTH_RECENT ne suffit pas : Mme
// Martin confirme son identité, Keycloak redemande son mot de passe.
const puppeteer = require("puppeteer");
const { ESPACE } = process.env;
const dossier = process.argv[2];
const nouvelIBAN = "FR76 3000 6000 0112 3456 7890 189";
const pause = (ms) => new Promise((r) => setTimeout(r, ms));
const ligne = (libelle, valeur) => console.log(`  ${libelle.padEnd(58)} : ${valeur}`);

(async () => {
  const navigateur = await puppeteer.launch({ executablePath: "/usr/bin/chromium-browser", args: ["--no-sandbox", "--disable-gpu"] });
  const page = await navigateur.newPage();
  await page.setViewport({ width: 1000, height: 560 });
  await page.emulateMediaFeatures([{ name: "prefers-color-scheme", value: "dark" }]);
  // L'appel que ferait l'écran, depuis la page : même origine, cookie de
  // session joint par le navigateur.
  const rectifier = () => page.evaluate(async (n, iban) => {
    const r = await fetch(`/api/espace/H-1042/sinistres/${n}/coordonnees`, {
      method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ iban }),
    });
    const p = await r.json();
    return `${r.status}${p.type && p.type !== "about:blank" ? " " + p.type : ""}${p.etat ? ", " + p.etat : ""}`;
  }, dossier, nouvelIBAN);
  const statut = (url) => page.evaluate((u) => fetch(u).then((r) => r.status), url);

  await page.goto(`${ESPACE}/auth/connexion?retour=/contrats/H-1042`, { waitUntil: "networkidle0" });
  await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector(".compte");
  ligne("connectée ; son espace H-1042", await statut("/api/espace/H-1042"));
  ligne("l'espace H-2077, celui de M. Durand", await statut("/api/espace/H-2077"));

  await pause(11000);
  ligne("11 s plus tard, elle relit son espace", await statut("/api/espace/H-1042"));
  ligne("elle change l'IBAN", await rectifier());

  // Confirmer son identité : la session Keycloak est ouverte, mais
  // max_age=0 l'oblige à redemander le mot de passe.
  await page.goto(`${ESPACE}/auth/connexion?renouveler=1&retour=/contrats/H-1042`, { waitUntil: "networkidle0" });
  const demande = (await page.$("#password")) !== null;
  ligne("confirmer son identité : Keycloak demande le mot de passe", demande ? "oui" : "non");
  await page.screenshot({ path: "/sortie/confirmer.png" });
  if (await page.$("#username")) await page.type("#username", "martin");
  await page.type("#password", "martin");
  await Promise.all([page.waitForNavigation({ waitUntil: "networkidle0" }), page.click("#kc-login")]);
  await page.waitForSelector(".compte");
  ligne("revenue sur", new URL(page.url()).pathname);
  ligne("elle change l'IBAN", await rectifier());
  await navigateur.close();
})().catch((e) => { console.error(e); process.exit(1); });
