# Résume les imports de chaque paquet du service : ce qu'il importe du
# module, et combien de bibliothèques tierces. Lit la sortie de go list.
import sys

M = sys.argv[1]


def court(chemin, regrouper=True):
    c = chemin[len(M):].replace("internal/", "")
    return "platform" if regrouper and c.startswith("platform/") else c


print(f"{'paquet':20} {'importe du module':48} tierces")
RANG = ["domain", "app", "adapters", "platform", "cmd"]
lignes = sorted((l.strip().split("|") for l in sys.stdin),
                key=lambda x: (next((i for i, r in enumerate(RANG) if court(x[0], False).startswith(r)), 9), x[0]))
for p, imps, n in lignes:
    if n == "0" or p.endswith("/db") or "/test" in p or p.endswith("apptest"):
        continue
    imps = [i for i in imps.split(",") if i]
    internes = sorted({court(i) for i in imps if i.startswith(M)})
    tierces = {i.split("/")[1] if i.startswith("github.com") else "/".join(i.split("/")[:2])
               for i in imps if not i.startswith(M) and "." in i.split("/")[0]}
    print(f"{court(p, False):20} {' '.join(internes) or '—':48} {len(tierces)}".rstrip())
