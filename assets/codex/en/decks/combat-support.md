---
kind: deck
id: combat-support
title: Combat and support
summary: How an action season settles attacks, supports and defenses.
journey: support-and-standoffs
position: 1
minutes: 5
prerequisites: [orders-chain]
concepts: [chain, strength, support, support-cut, stalemate, head-on, maneuver]
balance_assumptions:
  noble_command_bonus: 1
  castle_defense_bonus: 1
  city_defense_bonus: 2
---
kind: slide
id: all-at-once
title: Everyone plays at the same time
cites: [rules-seasons, rules-chain]
concepts: [chain]
tracks: [diplomacy, veteran]
---

The engine reads **all intentions together** before moving a single army: no
first come, first served.

An army with no chain is **No Orders**: it stays put and defends.

To predict a turn, **compare strengths**, territory by territory.

---
kind: slide
id: army-strength
title: The strength of an army
cites: [rules-army-strength]
concepts: [strength]
tracks: [diplomacy, veteran]
---

| | Strength | |
|---|---|---|
| ![](/rules/icons/army.webp) Army | its **size** | |
| ![](/rules/icons/noble.webp) Free noble **on the territory** | **+{{noble_command_bonus}}** | |
| **Supporting** armies | their size | without their noble |
| ![](/rules/icons/castle.webp) Active castle | **+{{castle_defense_bonus}}** | defense only |
| ![](/rules/icons/castle-capital.webp) City | **+{{city_defense_bonus}}** | defense only |

---
kind: slide
id: who-enters
title: Who enters the territory?
cites: [rules-army-strength, rules-stalemate, rules-head-on]
gdd: [gdd-armies-force]
concepts: [strength, stalemate, head-on]
image: /codex/tie.svg
image_alt: "Two armies of strength 3 attack the same empty territory: none enters"
check:
  question: "Two armies of strength 3 attack the same empty territory. What happens?"
  options:
    - "The older one enters."
    - "They both enter and merge."
    - "Neither enters: it is a stalemate."
  answer: 2
  explain: "The top strength must be strictly unique among attackers. A tie blocks everyone, even on an empty territory."
---

**The strongest wins, if it is alone at the top.**

- Attacker and defender tied: the **defense** wins.
- Several attacks tied: **none** enters.
- **Head-on**: the stronger dislodges the other; on a tie, both fail.

In the diagrams, arrows carry the order symbol: `A`, `S`, `M`.

---
kind: slide
id: support-basics
title: Supporting an army
cites: [rules-orders-table, rules-support]
concepts: [support]
tracks: [diplomacy, veteran]
---

`XXX S YYY` supports the **defense** of the army staying on `YYY`.
`XXX S YYY - ZZZ` supports the **attack** from `YYY` to `ZZZ`.

A support adds the **size** of the supporting army, for any player. It must be **neighboring** (plain border or marsh). An army that
**attacks** gives up any defensive support.

---
kind: slide
id: cutting-support
title: Cutting a support
why: "Attack a rival's supporter from another direction: even a failed attack cuts the support."
cites: [rules-support-cut]
concepts: [support-cut]
tracks: [diplomacy, veteran]
image: /codex/cutting-support.svg
image_alt: Fougères-du-Marais supports Rosemont's attack; an attack from Boisrond cuts that support
check:
  question: "Fougères supports Rosemont's attack on Beaufort. The army on Beaufort attacks Fougères. Is the support cut?"
  options:
    - "No: the attack comes from Beaufort, the destination of the support."
    - "Yes, any attack cuts."
    - "Only if the attack succeeds."
  answer: 0
  explain: "An attack coming from the destination of an offensive support (or from the supported territory in defense) does not cut. And a failed attack still cuts when it comes from elsewhere."
---

A support is **cut** if the supporting army is attacked by **another player**,
**from a territory other than the one supported**.

The attack **does not need to succeed**. A **dislodged** army also loses its
support; a **famished** army cannot support.

---
kind: slide
id: failed-attacks-block
title: A failed attack still blocks
why: "A repelled attack still blocks its destination: even a doomed attack can deny a rival."
cites: [rules-failed-attack, rules-head-on]
concepts: [head-on]
tracks: [veteran]
check:
  question: "An attack is repelled. Does it still block its destination for the other attackers?"
  options:
    - "No: once it is repelled, the territory is free for the others."
    - "Yes, unless it lost a head-on."
    - "Yes, in every case."
  answer: 1
  explain: "A repelled attack keeps forbidding its destination to the other attackers. The only exception: one that lost a head-on does not block its destination."
---

A **repelled** attack keeps forbidding its destination to the other
attackers.

**Exception**: one that lost a **head-on** does not block its destination.

---
kind: slide
id: maneuver-strength
title: Troops that leave weigh nothing
why: "Troops that leave weigh nothing: a group on the move weakens the territory it leaves."
cites: [rules-maneuver, rules-maneuver-combat]
concepts: [maneuver]
tracks: [diplomacy, veteran]
---

A maneuver `M` (see "Moving and holding territories") is **planned at the start of the turn** and
**applied at the end**. During the turn:

- the troops that **stay** make the army's strength;
- the ones that **leave** have **no effect** on combat;
- the army neither attacks nor supports.

A group whose destination is held, taken or contested **goes back to its
starting territory**.

---
kind: slide
id: worked-turn
title: A turn, end to end
cites: [rules-worked-example]
concepts: [strength, support, stalemate]
tracks: [diplomacy]
image: /codex/worked-turn.svg
image_alt: Rosemont attacks Beaufort with Fougères-du-Marais' support, 4 against 3
---

Hugues attacks Beaufort (Brune) from Rosemont (ROS), with Fougères-du-Marais'
(FOU) support:

```text
ROS A BEA
FOU S ROS - BEA
```

Attack: 2 troops + 1 noble + 1 support = **4**. Defense: 2 + 1 = **3**.
Hugues enters; Brune falls back to Norgard (NOR).
