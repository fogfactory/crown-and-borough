---
kind: track
id: diplomacy
title: Joueur de Diplomacy
assumes: Tu connais les ordres simultanés, le soutien, la coupure et la négociation.
steps:
  - { deck: bridge-diplomacy, mode: full }
  - { deck: goal-and-influence, mode: skim }
  - { deck: seasons-and-sealing, mode: skim }
  - { deck: orders-chain, mode: skim }
  - { deck: move-and-take, mode: skim }
  - { deck: combat-support, mode: skim }
  - { deck: retreats, mode: skim }
  - { deck: borders, mode: skim }
  - { deck: sacrifice, mode: skim }
  - { deck: strongholds, mode: skim }
  - { deck: army-cost, mode: skim }
  - { deck: supply-grid, mode: skim }
  - { deck: famine, mode: skim }
  - { deck: transfers, mode: skim }
  - { deck: winter-sheet, mode: skim }
  - { deck: build, mode: skim }
  - { deck: found-fief, mode: skim }
  - { deck: winter-stocks, mode: skim }
  - { deck: noble-deck, mode: skim }
  - { deck: hostages, mode: skim }
  - { deck: marriages, mode: skim }
  - { deck: claims-succession, mode: skim }
  - { deck: dignities, mode: skim }
  - { deck: crown, mode: skim }
  - { deck: church, mode: skim }
  - { deck: cards, mode: skim }
  - { deck: endgame, mode: skim }
  - { deck: strategy, mode: skim }
done_when: Tu sais ce qui change par rapport à Diplomacy et tu peux écrire une chaîne.
---
kind: track
id: fief
title: Joueur de Fief
assumes: Tu connais les maisons, les nobles, les fiefs et les mariages, mais pas la résolution simultanée.
steps:
  - { deck: bridge-fief, mode: full }
  - { deck: goal-and-influence, mode: skim }
  - { deck: seasons-and-sealing, mode: full }
  - { deck: orders-chain, mode: full }
  - { deck: move-and-take, mode: full }
  - { deck: combat-support, mode: full }
  - { deck: retreats, mode: skim }
  - { deck: borders, mode: skim }
  - { deck: sacrifice, mode: skim }
  - { deck: strongholds, mode: skim }
  - { deck: army-cost, mode: skim }
  - { deck: supply-grid, mode: skim }
  - { deck: famine, mode: skim }
  - { deck: transfers, mode: skim }
  - { deck: winter-sheet, mode: skim }
  - { deck: build, mode: skim }
  - { deck: found-fief, mode: skim }
  - { deck: noble-deck, mode: skim }
  - { deck: hostages, mode: skim }
  - { deck: marriages, mode: skim }
  - { deck: claims-succession, mode: skim }
  - { deck: dignities, mode: skim }
  - { deck: crown, mode: skim }
  - { deck: church, mode: skim }
  - { deck: cards, mode: skim }
  - { deck: endgame, mode: skim }
  - { deck: strategy, mode: skim }
done_when: Tu sais écrire des ordres, prévoir un combat et lire ton rapport.
---
kind: track
id: beginner
title: "Débutant : mon premier tour"
assumes: Aucune connaissance préalable des jeux de plateau ou de stratégie.
steps:
  - { deck: wargame-primer, mode: full }
  - { deck: goal-and-influence, mode: full }
  - { deck: seasons-and-sealing, mode: full }
  - { deck: orders-chain, mode: full }
  - { deck: move-and-take, mode: full }
  - { deck: combat-support, mode: full }
  - { deck: army-cost, mode: full }
  - { deck: supply-grid, mode: full }
  - { deck: famine, mode: full }
  - { deck: reading-the-report, mode: full }
done_when: Tu sais ce qui rapporte des points, écrire et sceller des ordres, déplacer une armée, prévoir un combat, nourrir tes troupes et lire ton rapport de tour.
---
kind: track
id: beginner-next
title: "Débutant : aller plus loin"
assumes: "Tu as lu « Débutant : mon premier tour » et joué quelques saisons."
steps:
  - { deck: retreats, mode: full }
  - { deck: borders, mode: full }
  - { deck: sacrifice, mode: full }
  - { deck: strongholds, mode: full }
  - { deck: transfers, mode: full }
  - { deck: income-production, mode: full }
  - { deck: winter-sheet, mode: full }
  - { deck: build, mode: full }
  - { deck: found-fief, mode: full }
  - { deck: winter-stocks, mode: full }
  - { deck: noble-deck, mode: full }
  - { deck: hostages, mode: full }
  - { deck: marriages, mode: full }
  - { deck: claims-succession, mode: full }
  - { deck: dignities, mode: full }
  - { deck: crown, mode: full }
  - { deck: church, mode: full }
  - { deck: cards, mode: full }
  - { deck: endgame, mode: full }
  - { deck: strategy, mode: full }
done_when: Tu maîtrises l’hiver, les nobles, la couronne et l’Église, et les petites règles qui font gagner.
---
kind: track
id: veteran
title: Joueur confirmé
assumes: Tu lis vite des règles et tu veux surtout les pièges et les cas limites.
steps:
  - { deck: orders-chain, mode: skim }
  - { deck: move-and-take, mode: skim }
  - { deck: combat-support, mode: skim }
  - { deck: retreats, mode: skim }
  - { deck: borders, mode: skim }
  - { deck: sacrifice, mode: skim }
  - { deck: strongholds, mode: skim }
  - { deck: supply-grid, mode: skim }
  - { deck: famine, mode: skim }
  - { deck: transfers, mode: skim }
  - { deck: winter-sheet, mode: skim }
  - { deck: found-fief, mode: skim }
  - { deck: winter-stocks, mode: skim }
  - { deck: hostages, mode: skim }
  - { deck: marriages, mode: skim }
  - { deck: claims-succession, mode: skim }
  - { deck: dignities, mode: skim }
  - { deck: crown, mode: skim }
  - { deck: church, mode: skim }
  - { deck: cards, mode: skim }
  - { deck: endgame, mode: skim }
  - { deck: edge-cases, mode: full }
  - { deck: edge-cases-houses, mode: full }
  - { deck: strategy, mode: full }
done_when: Tu connais les cas limites des chaînes, des manœuvres et des soutiens.
