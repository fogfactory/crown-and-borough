---
kind: track
id: diplomacy
title: Diplomacy player
assumes: You know simultaneous orders, support, cutting and negotiation.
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
done_when: You know what differs from Diplomacy and you can write a chain.
---
kind: track
id: fief
title: Fief player
assumes: You know houses, nobles, fiefs and marriages, but not simultaneous resolution.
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
done_when: You can write orders, predict a combat and read your report.
---
kind: track
id: beginner
title: "Beginner: my first turn"
assumes: No prior knowledge of board or strategy games.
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
done_when: You know what earns points, how to write and seal orders, move an army, predict a combat, feed your troops and read your turn report.
---
kind: track
id: beginner-next
title: "Beginner: going further"
assumes: "You read “Beginner: my first turn” and played a few seasons."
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
done_when: You master winter, nobles, the crown and the Church, and the small rules that win games.
---
kind: track
id: veteran
title: Veteran player
assumes: You read rules fast and mostly want the pitfalls and edge cases.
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
done_when: You know the edge cases of chains, maneuvers and supports.
