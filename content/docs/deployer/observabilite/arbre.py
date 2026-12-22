#!/usr/bin/env python3
"""Affiche une trace Jaeger (API v3, format OTLP JSON, sur l'entrée) en arbre :
un span par ligne, indenté sous son parent, avec son service et sa durée.

  arbre.py [--sans-sql] [--attributs]   < trace.json
"""
import json
import sys

sans_sql = "--sans-sql" in sys.argv
attributs = "--attributs" in sys.argv
SQL = {"BEGIN", "COMMIT", "ROLLBACK", "SELECT", "INSERT", "UPDATE", "DELETE", "pool.acquire", "prepare", "connect"}

doc = json.load(sys.stdin)
spans = {}
for rs in doc["result"]["resourceSpans"]:
    service = next(a["value"]["stringValue"] for a in rs["resource"]["attributes"] if a["key"] == "service.name")
    for ss in rs["scopeSpans"]:
        for s in ss["spans"]:
            s["service"] = service
            spans[s["spanId"]] = s

enfants = {}
for s in spans.values():
    parent = s.get("parentSpanId", "")
    enfants.setdefault(parent if parent in spans else "", []).append(s)


def duree(s):
    return (int(s["endTimeUnixNano"]) - int(s["startTimeUnixNano"])) / 1e6


def valeur(v):
    return next(iter(v.values()), "") if v else ""


def afficher(parent, profondeur):
    for s in sorted(enfants.get(parent, []), key=lambda s: int(s["startTimeUnixNano"])):
        if sans_sql and s["name"] in SQL:
            continue
        nom = "  " * profondeur + s["name"]
        groupe = next((valeur(a["value"]) for a in s.get("attributes", []) if a["key"] == "messaging.consumer.group.name"), "")
        if groupe:
            nom += f" ({groupe.split('@')[0]})"
        print(f"  {nom:<66} {s['service']:<17} {duree(s):8.1f} ms")
        if attributs:
            for a in sorted(s.get("attributes", []), key=lambda a: a["key"]):
                print(f"  {'  ' * profondeur}    · {a['key']} = {valeur(a['value'])}")
        afficher(s["spanId"], profondeur + 1)


afficher("", 0)
print(f"  {len(spans)} spans, {len({s['service'] for s in spans.values()})} services")
