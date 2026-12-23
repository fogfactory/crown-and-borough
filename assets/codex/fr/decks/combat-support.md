---
kind: deck
id: combat-support
title: Combats et soutiens
summary: Comment une saison d'action tranche les attaques, les soutiens et les défenses.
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
title: Tout le monde joue en même temps
cites: [rules-seasons, rules-chain]
gdd: [gdd-cycle-seasons, gdd-armies-force]
concepts: [chain]
---

Au printemps, en été et en automne, chaque joueur écrit ses chaînes en secret.
Le moteur lit ensuite **toutes les intentions ensemble**, avant de déplacer
la moindre armée : il n'y a ni premier arrivé ni ordre de jeu entre les maisons.

- Une armée exécute **une seule ligne par saison** : `ROS A ATL`.
- Une armée **sans chaîne** est « Sans Ordre » : elle reste sur place et se
  défend normalement.
- Ce que fait l'armée voisine ne change **pas** ce que tu as écrit : seule la
  résolution en tranche l'effet.

Retiens la méthode : pour prévoir un tour, on ne rejoue pas les ordres un par
un, on **compare des forces** case par case.

---
kind: slide
id: army-strength
title: La force d'une armée
cites: [rules-army-strength]
gdd: [gdd-armies-force]
concepts: [strength]
---

Une case ne porte jamais qu'une armée. Sa force est la somme de :

- sa **taille**, en troupes ;
- **+{{noble_command_bonus}}** si un de tes nobles libres est **sur sa case**
  (commander à distance ne donne rien) ;
- **+ la taille de chaque armée qui la soutient**, sans son bonus de noble
  (voir plus loin) ;
- **en attaque seulement** : les troupes sacrifiées, un pari de ton noble
  traité dans son propre deck ;
- **en défense seulement** : **+{{castle_defense_bonus}}** pour un château ou
  un village fortifié actif, **+{{city_defense_bonus}}** pour une cité
  (jamais cumulés).

Une armée affamée se défend à la force `s − 1` et sans bonus de noble : la
famine se règle dans le parcours « Nourrir ses armées ».

> **À retenir.** Les bonus de place forte ne servent qu'à défendre : une armée
> qui attaque ne les emporte pas avec elle.

---
kind: slide
id: who-enters
title: Qui entre sur la case ?
cites: [rules-army-strength, rules-stalemate, rules-head-on]
gdd: [gdd-armies-force]
concepts: [strength, stalemate, head-on]
check:
  question: "Deux armées de force 3 attaquent la même case vide. Que se passe-t-il ?"
  options:
    - "La plus ancienne entre."
    - "Aucune n'entre : c'est un statu quo."
    - "Elles entrent et fusionnent."
  answer: 1
  explain: "La force doit être strictement unique au sommet entre attaquants. Une égalité bloque tout le monde, même sur une case vide."
---

**La plus forte l'emporte, à condition d'être seule en tête.**

- **Attaquant contre défenseur à égalité** : avantage à la défense. L'armée
  attaquante reste sur place.
- **Plusieurs attaques à égalité** sur une même case : aucune n'y entre, même
  si la case est vide.
- **Face-à-face** (A attaque B et B attaque A) : la plus forte déloge l'autre.
  À égalité, ou entre deux armées du même joueur, les deux échouent.
- **Cercle** (A→B, B→C, C→A) : tout le monde avance, si rien d'autre ne s'y
  oppose.
- **Contre ta propre armée** : une attaque contre une de tes armées qui reste
  en place se résout comme toute autre. Si elle est strictement la plus forte,
  l'armée attaquée est délogée et bat en retraite.

L'armée délogée recule en entier ; ses règles de repli ont leur propre deck.

---
kind: slide
id: support-basics
title: Soutenir une armée
cites: [rules-orders-table, rules-support]
gdd: [gdd-armies-force, gdd-chain-syntax]
concepts: [support]
---

Un soutien ajoute **la taille de l'armée qui soutient** à la force de l'armée
soutenue, **sans bonus de noble** : le noble d'une armée soutenante n'ajoute
rien. Il vaut pour l'armée de **n'importe quel joueur**.

| Ordre | Syntaxe | Aide… |
|---|---|---|
| Soutien défensif | `XXX S YYY` | l'armée qui **reste** sur `YYY` |
| Soutien offensif | `XXX S YYY - ZZZ` | l'attaque de `YYY` vers `ZZZ` |

- **Défensif** : toute armée qui ne quitte pas sa case en profite : maintien,
  soutien, pillage ou Sans Ordre.
- **Une armée qui attaque y renonce**, même si son attaque échoue.
- **Frontières** : l'armée qui soutient doit être voisine de la case soutenue.
  Le soutien traverse une frontière simple ou un marais ; l'attaque soutenue,
  elle, ne passe que par une frontière simple.
- **Offensif** : le soutien ne compte que si l'armée soutenue **exécute bien**
  l'attaque annoncée. Pour une de tes propres armées, cette attaque doit être
  son ordre en cours.

---
kind: slide
id: cutting-support
title: Couper un soutien
cites: [rules-support-cut]
gdd: [gdd-armies-force]
concepts: [support-cut]
check:
  question: "FOU soutient ROS (défensif). Une armée adverse venue de ROS attaque FOU. Le soutien est-il coupé ?"
  options:
    - "Oui, toute attaque coupe."
    - "Non : l'attaque vient de la case soutenue."
    - "Seulement si l'attaque réussit."
  answer: 1
  explain: "Une attaque venue de la case soutenue (la cible d'un soutien défensif, la destination d'un soutien offensif) ne coupe pas. Et une attaque qui échoue coupe quand même, si elle vient d'ailleurs."
---

Un soutien est **coupé** quand l'armée qui soutient est attaquée par un autre
joueur, **depuis une case autre que celle qu'elle soutient** :

- soutien défensif `FOU S ROS` : une attaque de ROS ne coupe pas ;
- soutien offensif `FOU S ROS - ATL` : une attaque d'ATL ne coupe pas.

Trois précisions qui font gagner des parties :

1. **L'attaque n'a pas besoin de réussir.** Un coup de sonde repoussé suffit à
   couper.
2. **Délogée, une armée qui soutient perd aussi son soutien.**
3. **Une armée affamée ne soutient pas du tout.**

Couper un soutien est souvent plus rentable que d'attaquer la cible : tu
retires une force à ton adversaire sans avoir à le vaincre.

---
kind: slide
id: failed-attacks-block
title: Une attaque ratée bloque quand même
cites: [rules-failed-attack, rules-head-on]
gdd: [gdd-armies-force]
concepts: [head-on]
check:
  question: "Une attaque vers ATL est repoussée. Une deuxième armée, moins forte, visait aussi ATL. Peut-elle y entrer ?"
  options:
    - "Oui : la case est libre."
    - "Non : l'attaque repoussée bloque encore ATL."
    - "Oui, si elle gagne un face-à-face."
  answer: 1
  explain: "Seule exception : l'attaque qui a perdu un face-à-face ne bloque pas sa destination."
---

Une attaque **repoussée** continue d'interdire sa destination aux autres
attaquants, même si son armée est ensuite délogée.

**Exception** : l'attaque qui a **perdu un face-à-face** ne bloque pas sa destination.

Conséquence pratique : deux attaques adverses qui s'annulent sur une case
laissent la case à son défenseur, mais aussi à personne d'autre. Une
troisième armée ne s'y glisse pas.

---
kind: slide
id: maneuver-strength
title: Les troupes qui partent ne pèsent rien
cites: [rules-maneuver, rules-maneuver-combat]
gdd: [gdd-armies-force, gdd-chain-syntax]
concepts: [maneuver]
---

Une manœuvre `XXX M DEST…` est **planifiée au début du tour** et **appliquée à
la fin**. Pendant le tour :

- les troupes qui **restent** forment la force de l'armée (défense, soutiens
  défensifs reçus, bonus de noble seulement si un noble reste) ;
- les troupes qui **partent** n'ont **aucun effet** sur le combat ;
- l'armée **n'attaque ni ne soutient** ;
- une attaque sur la case de départ **n'annule pas** la manœuvre.

Une armée qui part en entier n'a plus de défenseur : seuls les soutiens
défensifs reçus et le bonus fixe d'un château la protègent. Garder une troupe,
comme dans `BRI M BRI/1 ATL+`, lui rend un défenseur.

À l'arrivée, un groupe dont la destination est tenue par l'ennemi, prise par
un attaquant adverse ou vide mais disputée **retourne sur sa case de départ**.

> `M` remplace le maintien `H`, la jonction `J` et la dispersion `D`, qui sont
> dépréciés. N'écris plus que `M`.

---
kind: slide
id: worked-turn
title: Un tour de bout en bout
cites: [rules-worked-example]
gdd: [gdd-armies-force]
concepts: [strength, support, stalemate]
---

Hugues tient **ROS** (2 troupes, noble HUG) et **FOU** (1 troupe, noble ODA).
Brune tient **ATL** (2 troupes, noble MIA, pas de place forte). **NOR** est
vide et touche ATL.

```text
HUG
ROS A ATL
```

```text
ODA
FOU S ROS - ATL
```

Brune n'écrit rien : son armée est Sans Ordre et se défend.

| | Calcul | Force |
|---|---|---:|
| Attaque ROS → ATL | 2 troupes + 1 noble | 3 |
| Soutien de FOU | 1 troupe (le noble n'ajoute rien) | 1 |
| **Total de l'attaque** | | **4** |
| Défense d'ATL | 2 troupes + 1 noble | **3** |

4 contre 3 : l'attaque est strictement la plus forte. Hugues entre dans ATL ;
l'armée de Brune recule vers NOR, case vide et non attaquée, et MIA la suit.

Brune, qui a combattu, lit le détail dans son rapport. Un joueur extérieur voit
seulement qu'ATL a changé de mains.

**Pour t'entraîner.** Brune attaque FOU depuis ATL, la même saison. Le
soutien de FOU est-il coupé ? *(Réponse : non. L'attaque vient d'ATL, la
destination du soutien offensif. Un soutien se coupe depuis une autre case.)*
