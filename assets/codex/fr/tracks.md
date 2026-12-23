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
done_when: Tu sais écrire des ordres, prévoir un combat et lire ton rapport.
---
kind: track
id: beginner
title: Débutant
assumes: Aucune connaissance préalable des jeux de plateau ou de stratégie.
steps:
  - { deck: wargame-primer, mode: full }
  - { deck: goal-and-influence, mode: full }
  - { deck: seasons-and-sealing, mode: full }
  - { deck: orders-chain, mode: full }
  - { deck: move-and-take, mode: full }
  - { deck: reading-the-report, mode: full }
  - { deck: combat-support, mode: full }
done_when: Tu sais ce qui rapporte des points, comment écrire et sceller des ordres, et lire un rapport.
---
kind: track
id: veteran
title: Joueur confirmé
assumes: Tu lis vite des règles et tu veux surtout les pièges et les cas limites.
steps:
  - { deck: orders-chain, mode: skim }
  - { deck: move-and-take, mode: skim }
  - { deck: combat-support, mode: skim }
done_when: Tu connais les cas limites des chaînes, des manœuvres et des soutiens.
