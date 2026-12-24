---
kind: deck
id: army-cost
title: Le coût d'une armée
summary: Les rations d'une armée, ce que le terrain fournit et le plafond de troupes.
journey: feeding-armies
position: 1
minutes: 3
prerequisites: [move-and-take]
concepts: [ration, troop-cap, army]
---
kind: slide
id: rations-double
title: Chaque troupe double le besoin
why: "Diviser rapporte : deux armées de 2 mangent {{army_cost.2}} + {{army_cost.2}}, une armée de 4 mange {{army_cost.4}}."
cites: [rules-army-cost]
concepts: [ration]
tracks: [diplomacy, fief]
check:
  question: "Tu ajoutes une troupe à une armée. Que devient son besoin en rations ?"
  options:
    - "Il augmente d'une ration."
    - "Il double."
    - "Il ne change pas."
  answer: 1
  explain: "Une troupe seule demande une ration, et chaque troupe supplémentaire double le besoin : les grosses armées coûtent très cher."
---

Le ravitaillement est calculé à la **fin de chaque saison d'action**, jamais
en hiver.

| Troupes | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

Une grosse armée est un piège : elle coûte **plus que la somme de ses
parties**.

---
kind: slide
id: terrain-feeds
title: Le terrain nourrit d'abord
why: "Là où le sol nourrit peu, l'armée dépend de votre grille : surveillez le chemin vers vos stocks."
cites: [rules-supply-network]
concepts: [ration]
tracks: [fief]
---

Le terrain de la case nourrit l'armée qui s'y trouve :

| Terrain | Rations |
|---|---:|
| Plaine | {{ration_terrain.plain}} |
| Forêt | {{ration_terrain.forest}} |
| Colline | {{ration_terrain.hill}} |
| Montagne | {{ration_terrain.mountain}} |
| Marécage | {{ration_terrain.swamp}} |

Le reste vient de la **grille de ravitaillement**.

---
kind: slide
id: troop-cap
title: Un plafond de troupes par maison
why: "Fonder, annexer et monter de rang relèvent votre plafond. Les troupes au-delà disparaissent à la fin de l'hiver."
cites: [rules-troop-cap]
concepts: [troop-cap]
tracks: [diplomacy, fief]
---

Le plafond additionne :

- {{troop_cap.per_noble}} troupes par **noble** ;
- {{troop_cap.per_territory}} troupes par **territoire** de tes fiefs ou de ta
  capitale ;
- un **bonus par fief** selon son rang ; la garde du roi, de la reine et du pape.

Au-delà, on **ne recrute pas**. Les troupes en trop au début de l'hiver
**disparaissent** à sa fin.
