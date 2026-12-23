---
kind: deck
id: combat-support
title: Combat and support
summary: How an action season settles attacks, supports and defenses.
journey: support-and-standoffs
position: 1
minutes: 6
prerequisites: []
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
gdd: [gdd-cycle-seasons, gdd-armies-force]
concepts: [chain]
---

In spring, summer and autumn every player writes their chains in secret. The
engine then reads **all intentions together**, before moving a single army:
there is no first come, first served and no turn order between houses.

- An army runs **one line per season**: `ROS A ATL`.
- An army **without a chain** is "Sans Ordre" (no orders): it stays put and
  defends normally.
- What a neighbouring army does does **not** change what you wrote; only the
  resolution decides its effect.

Remember the method: to predict a turn, do not replay orders one by one.
**Compare strengths**, square by square.

---
kind: slide
id: army-strength
title: The strength of an army
cites: [rules-army-strength]
gdd: [gdd-armies-force]
concepts: [strength]
---

A square only ever holds one army. Its strength is the sum of:

- its **size**, in troops;
- **+{{noble_command_bonus}}** if one of your free nobles is **on its square**
  (commanding from afar gives nothing);
- **+ the size of every army that supports it**, without its noble bonus
  (see below);
- **when attacking only**: sacrificed troops, a bet by your noble covered in
  its own deck;
- **when defending only**: **+{{castle_defense_bonus}}** for an active castle
  or fortified village, **+{{city_defense_bonus}}** for a city (never
  stacked).

A starving army defends at strength `s − 1` with no noble bonus; famine is
covered in the "Feeding your armies" journey.

> **Remember.** Stronghold bonuses only help on defense: an army that attacks
> does not carry them along.

---
kind: slide
id: who-enters
title: Who enters the square?
cites: [rules-army-strength, rules-stalemate, rules-head-on]
gdd: [gdd-armies-force]
concepts: [strength, stalemate, head-on]
check:
  question: "Two armies of strength 3 attack the same empty square. What happens?"
  options:
    - "The older one enters."
    - "Neither enters: it is a stalemate."
    - "They both enter and merge."
  answer: 1
  explain: "The top strength must be strictly unique among attackers. A tie blocks everyone, even on an empty square."
---

**The strongest wins, provided it is alone at the top.**

- **Attacker against defender on a tie**: the defense has the edge. The
  attacking army stays put.
- **Several attacks tied** on the same square: none of them enters, even if
  the square is empty.
- **Head-on** (A attacks B and B attacks A): the stronger one dislodges the
  other. On a tie, or between two armies of the same player, both fail.
- **Circle** (A→B, B→C, C→A): everyone advances, if nothing else opposes it.
- **Against your own army**: an attack on one of your armies that stays put is
  resolved like any other. If it is strictly the strongest, the attacked army
  is dislodged and retreats.

A dislodged army retreats in full; the retreat rules have their own deck.

---
kind: slide
id: support-basics
title: Supporting an army
cites: [rules-orders-table, rules-support]
gdd: [gdd-armies-force, gdd-chain-syntax]
concepts: [support]
---

A support adds **the size of the supporting army** to the strength of the
supported army, **with no noble bonus**: a supporting army's noble adds
nothing. It works for an army of **any player**.

| Order | Syntax | Helps… |
|---|---|---|
| Defensive support | `XXX S YYY` | the army that **stays** on `YYY` |
| Offensive support | `XXX S YYY - ZZZ` | the attack from `YYY` to `ZZZ` |

- **Defensive**: any army that does not leave its square benefits: hold,
  support, pillage or Sans Ordre.
- **An army that attacks gives it up**, even if its attack fails.
- **Borders**: the supporting army must neighbor the supported square. A
  support crosses a plain border or a marsh; the supported attack only crosses
  a plain border.
- **Offensive**: the support only counts if the supported army **really
  carries out** the announced attack. For one of your own armies, that attack
  must be its current order.

---
kind: slide
id: cutting-support
title: Cutting a support
cites: [rules-support-cut]
gdd: [gdd-armies-force]
concepts: [support-cut]
check:
  question: "FOU defensively supports ROS. An enemy army coming from ROS attacks FOU. Is the support cut?"
  options:
    - "Yes, any attack cuts."
    - "No: the attack comes from the supported square."
    - "Only if the attack succeeds."
  answer: 1
  explain: "An attack coming from the supported square (the target of a defensive support, the destination of an offensive one) does not cut. And a failed attack still cuts when it comes from elsewhere."
---

A support is **cut** when the supporting army is attacked by another player,
**from a square other than the one it supports**:

- defensive support `FOU S ROS`: an attack from ROS does not cut;
- offensive support `FOU S ROS - ATL`: an attack from ATL does not cut.

Three details that win games:

1. **The attack does not need to succeed.** A repelled probe is enough to cut.
2. **A supporting army that is dislodged also loses its support.**
3. **A starving army cannot support at all.**

Cutting a support is often better value than attacking the target: you remove
strength from your opponent without having to beat them.

---
kind: slide
id: failed-attacks-block
title: A failed attack still blocks
cites: [rules-failed-attack, rules-head-on]
gdd: [gdd-armies-force]
concepts: [head-on]
check:
  question: "An attack on ATL is repelled. A second, weaker army also aimed at ATL. Can it enter?"
  options:
    - "Yes: the square is free."
    - "No: the repelled attack still blocks ATL."
    - "Yes, if it wins a head-on."
  answer: 1
  explain: "The only exception is an attack that lost a head-on: it does not block its destination."
---

A **repelled** attack keeps forbidding its destination to the other
attackers, even if its army is later dislodged.

**Exception**: an attack that **lost a head-on** does not block its destination.

In practice, two opposing attacks that cancel out on a square leave it to its
defender, and to nobody else. A third army does not slip in.

---
kind: slide
id: maneuver-strength
title: Troops that leave weigh nothing
cites: [rules-maneuver, rules-maneuver-combat]
gdd: [gdd-armies-force, gdd-chain-syntax]
concepts: [maneuver]
---

A maneuver `XXX M DEST…` is **planned at the start of the turn** and
**applied at the end**. During the turn:

- the troops that **stay** form the army's strength (defense, defensive
  supports received, noble bonus only if a noble stays);
- the troops that **leave** have **no effect** on combat;
- the army **neither attacks nor supports**;
- an attack on the starting square does **not cancel** the maneuver.

An army that leaves entirely has no defender left: only the defensive supports
it receives and a castle's fixed bonus protect it. Keeping one troop, as in
`BRI M BRI/1 ATL+`, gives it a defender back.

On arrival, a group whose destination is held by the enemy, taken by an
opposing attacker, or empty but contested **goes back to its starting
square**.

> `M` replaces hold `H`, join `J` and dispersal `D`, which are deprecated.
> Write `M` only.

---
kind: slide
id: worked-turn
title: A turn, end to end
cites: [rules-worked-example]
gdd: [gdd-armies-force]
concepts: [strength, support, stalemate]
---

Hugues holds **ROS** (2 troops, noble HUG) and **FOU** (1 troop, noble ODA).
Brune holds **ATL** (2 troops, noble MIA, no stronghold). **NOR** is empty and
touches ATL.

```text
HUG
ROS A ATL
```

```text
ODA
FOU S ROS - ATL
```

Brune writes nothing: her army is Sans Ordre and defends.

| | Calculation | Strength |
|---|---|---:|
| Attack ROS → ATL | 2 troops + 1 noble | 3 |
| FOU's support | 1 troop (the noble adds nothing) | 1 |
| **Attack total** | | **4** |
| ATL's defense | 2 troops + 1 noble | **3** |

4 against 3: the attack is strictly the strongest. Hugues enters ATL; Brune's
army retreats to NOR, an empty square that was not attacked, and MIA follows.

Brune, who fought, reads the detail in her report. An outside player only sees
that ATL changed hands.

**Try it.** Brune attacks FOU from ATL the same season. Is FOU's support cut?
*(Answer: no. The attack comes from ATL, the destination of the offensive
support. A support is cut from another square.)*
