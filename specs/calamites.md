# Tirage des calamités à chaque tour

**Issue :** [#916](https://github.com/fogfactory/crown-and-borough/issues/916)
(extraite de #787, idée n° 1) — cible `develop` (changement cassant : le
moment des pioches, la taille de la pioche et les dignités changent pour les
parties en cours).

**Statut :** proposition, à valider avant implémentation. Ce fichier compare à
l'état actuel (autorisé pour un thème pas encore livré) ; la comparaison
disparaît à l'implémentation, quand seule la règle finale est reportée dans
[`gdd.md`](gdd.md), [`ordres-speciaux.md`](ordres-speciaux.md),
[`dames.md`](dames.md), [`hiver.md`](hiver.md) et les règles joueurs (FR/EN).

## Décisions de conception retenues

- **Même mécanisme qu'avant** : une seule pioche d'événements (cartes bonus et
  calamités mélangées). Les calamités ne sont jamais tirées pour elles-mêmes :
  un joueur qui pioche une carte bonus rencontre des calamités, qui sont mises
  de côté pour l'année suivante.
- **La pioche passe de l'hiver aux tours d'action** : les cartes (événements et
  nobles) se piochent à chaque tour de printemps, d'été et d'automne, **jamais
  en hiver**. La **main passe à 3 cartes** (`hand_limit`).
- **Saison et région tirées à l'hiver** : pendant l'année `A`, on ne met de côté
  que le kind des calamités rencontrées ; à l'hiver, leur saison et leur région
  de l'année `A+1` sont tirées, après les rituels des dignités.
- **Slots calculés sur le nombre de régions** : la carte compte `N + 1`
  régions ; dans les pires saisons, la moitié des régions (arrondie au
  supérieur) peut être frappée.
- **Plus d'augure du printemps** : les calamités qui frappent une saison sont
  publiques au début de ce tour (pour pouvoir les annuler avec des cartes) ;
  des rumeurs vagues annoncent la charge de l'année à venir.
- **Dignités** : la Sorcière n'a plus qu'un rituel ; une nouvelle dignité,
  l'Enchanteresse, fait l'inverse ; l'Astrologue peut agir sur la pioche ou sur
  les calamités mises de côté.
- **Taille de la pioche** revue, bonus et calamités ensemble (tableau complet
  ci-dessous).

## État actuel (rappel)

- À l'hiver seulement, chaque joueur pioche jusqu'à `draw_orders_limit` (2)
  cartes, tous decks confondus, dont au plus une du deck de nobles ; chaque
  calamité rencontrée est mise de côté et programmée (saison au hasard parmi
  les slots libres, région au hasard) puis la pioche continue
  (`drawUsefulDeckCard`, `programCalamity` dans
  `internal/engine/winter_deck.go`). Une calamité sans slot libre est défaussée.
- Slots par saison : `calamity_slots` (1) + 1 par tranche de 4 joueurs.
- Taille : `2 + N` calamités et `6 + 6N` bonus, calée pour qu'un joueur qui
  pioche 2 cartes rencontre une calamité une fois sur deux (mains de 4 bonus).
- La main (`hand_limit`) est de 6 cartes, partagée avec le deck de nobles ; les
  défausses (`D C`) se font sur la feuille d'hiver.
- L'augure du printemps révèle publiquement kind, saison et région de toutes les
  calamités de l'année ; la fin de l'année défausse les cartes
  (`retireCurrentAugury`).

## Référence : le jeu de plateau Fief

Les règles de *Fief: France 1429* (dont ce jeu s'inspire) :

- chaque manche, un joueur pioche jusqu'à **2 cartes** dans la pioche
  « fortune et désastre », ou une carte de seigneur et une carte de fortune,
  jamais deux seigneurs ; main de 3 cartes ; il peut défausser avant de
  piocher ;
- les désastres (peste, famine, mauvais temps) sont posés sur une région et
  résolus après les pioches de tous les joueurs ;
- **plusieurs désastres peuvent coexister sur une même région** : aucune règle
  n'impose des régions distinctes. Les cartes de la bonne famille les annulent
  (Soleil annule mauvais temps, Bonne récolte annule famine).

Conséquences ici : le rythme « piocher à chaque tour, 2 cartes dont une de
personnage au plus, défausse possible » est celui de Fief ; **une région peut
subir plusieurs calamités la même saison** (la peste et la famine se
cumulent). Deux calamités de même kind sur la même région et la même saison
seraient redondantes : la région du second tirage est alors retirée parmi les
régions qui n'ont pas déjà ce kind cette saison-là.

## Règle proposée

### Pioche à chaque tour d'action

- À chaque tour de printemps, d'été et d'automne, les défausses et les cartes
  jouées de la feuille `special` sont appliquées **avant** le tirage. Chaque
  joueur pioche ensuite jusqu'à `draw_orders_limit` (2) cartes, dans la limite
  des places libres de sa main (`hand_limit` = **3**, partagée avec le deck de
  nobles) : défausser 1 carte fait piocher 1 carte, en défausser 2 en fait
  piocher 2, en défausser 3 en fait encore piocher 2.
- Au plus une des cartes piochées vient du deck de nobles, par l'ordre `T N`
  (champ `special` des tours d'action) ; les autres sont des cartes de la
  pioche d'événements (bonus ; les calamités rencontrées sont mises de côté).
- La défausse (`D C`) et la pioche de nobles (`T N`) quittent la feuille d'hiver :
  **aucun tirage en hiver**.
- Une calamité rencontrée est mise de côté **sans saison ni région** : seul son
  kind est connu. Si l'année est déjà pleine (`3 s` calamités mises de côté),
  elle est défaussée.
- **À l'hiver**, après les rituels des dignités (voir Dignités), la saison de
  chaque calamité mise de côté est tirée au hasard parmi celles de l'année
  suivante qui ont encore un slot libre, puis sa région au hasard (une calamité
  fixée par la Sorcière garde sa région ; kind déjà présent exclu, voir Fief).
  Graine : seed de partie, tour, carte.
- La première année ne subit aucune calamité ; les premières sont mises de côté
  pendant l'année 1 et frappent l'année 2.
- Ordre de l'hiver pour les calamités : (1) les calamités qui ont frappé
  l'année écoulée vont à la défausse (elles ne reviennent dans la pioche qu'au
  remélange, quand la pioche est vide) ; (2) rituels des dignités ; (3) tirage
  des saisons puis des régions de l'année suivante.
- **Données** : une calamité mise de côté est un état `en attente` (carte et
  kind seulement) ; elle ne reçoit sa saison et sa région (`Calamity` actuel,
  `Season` et `RegionSeed`) qu'à l'étape 3. La structure d'augure annuelle
  (`Auguries`, `Revealed`) est remplacée par cet état et par la liste des
  calamités de l'année en cours.

### Connaissance des calamités

Plus d'augure du printemps : au **début de chaque tour d'action**, les
calamités qui frappent cette saison (kind et région) sont **publiques**, pour
que les joueurs puissent les annuler avec leurs cartes (Beau temps, Récolte
abondante) pendant le tour. Rien n'est annoncé de la saison suivante, hors les
rumeurs de charge de l'année (voir Rumeurs d'augure).

### Slots

La carte compte `R = N + 1` régions. Slots par saison
`s = ⌈R / 2⌉ = ⌈(N + 1) / 2⌉` : dans les pires saisons, au plus la moitié des
régions est frappée (arrondi supérieur). Total annuel `3 s`.

| `N` | `R` | `s` actuel | `s` proposé | Régions frappées au pire / `R` | Max / an proposé |
|---|---|---|---|---|---|
| 2 | 3 | 1 | 2 | 2 / 3 | 6 |
| 3 | 4 | 1 | 2 | 2 / 4 | 6 |
| 4 | 5 | 2 | 3 | 3 / 5 | 9 |
| 5 | 6 | 2 | 3 | 3 / 6 | 9 |
| 6 | 7 | 2 | 4 | 4 / 7 | 12 |
| 7 | 8 | 2 | 4 | 4 / 8 | 12 |
| 8 | 9 | 3 | 5 | 5 / 9 | 15 |

L'arrondi supérieur rend la table à 2 joueurs très dure (2 régions sur 3
frappables dans la même saison). Le paramétrage suit le nombre de régions :
`calamity_slots` devient un ratio de régions (`calamity_slot_region_ratio: 2`,
arrondi supérieur) au lieu de `calamity_slot_players_per_extra`.

### Taille de la pioche (tableau complet)

La main passant de 6 à 3 cartes, les tailles de pioche sont **divisées par 2**
par rapport au calibrage `C = 9 s` / bonus de l'étude à main de 6 : `C ≈ 4,5 s`
calamités et la moitié des bonus. La part de calamités reste ≈ 31 %, donc
l'invariant « une pioche de 2 cartes rencontre une calamité » vaut ≈ 62 % avec 2
cartes bonus en main (une place occupée par un noble) et ≈ 70 % avec 3 cartes
bonus (aucun noble en main) : la part reste ≈ 31 %, la fourchette 62–70 % est
la plage normale.

Contraintes :

1. Calamités `C ≈ 4,5 s`. Les calamités tirées reviennent dans la pioche au
   remélange de la défausse, pas à l'hiver : tant que la pioche n'est pas vide,
   elle ne contient que les calamités pas encore tirées. Quand les `C` calamités
   ont toutes été tirées dans un cycle de pioche, les tirages suivants ne
   rencontrent que des cartes bonus jusqu'au remélange (simulation : 4 à 7 % des
   cartes piochées, plus souvent à 2 joueurs). C'est le comportement normal d'un
   deck, comme aujourd'hui, et pas un risque propre à une saison chargée.
2. Bonus `B` = moitié du calibrage à main de 6.
3. Mains pleines : au moins 6 cartes bonus à piocher quand toutes les mains
   sont pleines (`B − 3N ≥ 6`).

| `N` | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|
| Régions `R` / slots par saison `s` | 3 / 2 | 4 / 2 | 5 / 3 | 6 / 3 | 7 / 4 | 8 / 4 | 9 / 5 |
| **Calamités `C`** | 9 | 9 | 14 | 14 | 18 | 18 | 22 |
| plague | 1 | 1 | 1 | 1 | 2 | 2 | 2 |
| bad_weather | 4 | 4 | 7 | 7 | 8 | 8 | 10 |
| famine | 4 | 4 | 6 | 6 | 8 | 8 | 10 |
| **Cartes bonus `B`** | 18 | 20 | 30 | 32 | 41 | 43 | 52 |
| fair_weather | 4 | 5 | 7 | 7 | 10 | 10 | 12 |
| abundant_harvest | 4 | 5 | 7 | 7 | 10 | 10 | 12 |
| revolt | 2 | 2 | 3 | 3 | 3 | 4 | 4 |
| seigneurial_tax | 3 | 3 | 5 | 5 | 6 | 7 | 8 |
| tunnel | 2 | 2 | 2 | 3 | 3 | 3 | 4 |
| ambush | 1 | 1 | 2 | 3 | 3 | 3 | 4 |
| assassination | 1 | 1 | 2 | 2 | 3 | 3 | 4 |
| justice | 1 | 1 | 2 | 2 | 3 | 3 | 4 |
| **Total de la pioche** | 27 | 29 | 44 | 46 | 59 | 61 | 74 |
| Part de calamités | 33 % | 31 % | 32 % | 30 % | 31 % | 30 % | 30 % |
| Pioche actuelle (`6+6N` + `2+N`) | 22 | 29 | 36 | 43 | 50 | 57 | 64 |
| P(≥ 1 calamité en 2 pioches, mains à 2 bonus) | 64 % | 64 % | 63 % | 63 % | 62 % | 62 % | 62 % |
| P(≥ 1 calamité en 2 pioches, mains à 3 bonus) | 69 % | 71 % | 69 % | 71 % | 69 % | 70 % | 69 % |
| Bonus à piocher, mains pleines (`B − 3N`) | 12 | 11 | 18 | 17 | 23 | 22 | 28 |

Le contrôle `special_balance` d'`assetgen` vérifie la contrainte 3 ;
`bonus_cards_*` et `calamity_cards_*` sont remplacés par une formule fondée sur
`s` (ou par une table par nombre de joueurs).

#### Probabilité de rencontrer une calamité selon l'avancement

Hypothèses : mains vides au départ (aucune carte bonus distribuée) ; les
joueurs piochent d'abord **1 carte bonus par tour** (ils préfèrent une carte de
personnage), puis **2** au milieu de partie, puis **1 ou moins** quand la main
est pleine de cartes intéressantes ; au plus 2 cartes bonus en main (la
troisième place est prise par un noble) ; un joueur joue ou défausse une carte
bonus avec une probabilité de 25 % (début), 60 % (milieu), 40 % (fin) par tour,
avant son tirage. Simulation Monte Carlo (1 000 parties par taille de table,
10 ans) ; « début » = ans 1–2, « milieu » = ans 3–6, « fin » = ans 7–10.

| `N` | Joueur : ≥ 1 calamité au tirage (début / milieu / fin) | Table : ≥ 1 calamité mise de côté par tour d'action (début / milieu / fin) | Calamités mises de côté par an (début / milieu / fin) | Capacité `3 s` | Remplissage des slots (début / milieu / fin) |
|---|---|---|---|---|---|
| 2 | 33 / 60 / 39 % | 33 / 37 / 22 % | 1,5 / 1,7 / 1,0 | 6 | 26 / 29 / 16 % |
| 3 | 31 / 58 / 39 % | 41 / 44 / 33 % | 2,1 / 2,1 / 1,5 | 6 | 34 / 35 / 25 % |
| 4 | 32 / 58 / 39 % | 50 / 56 / 40 % | 2,9 / 3,1 / 2,0 | 9 | 33 / 34 / 23 % |
| 5 | 30 / 57 / 39 % | 55 / 61 / 48 % | 3,4 / 3,4 / 2,5 | 9 | 38 / 38 / 28 % |
| 6 | 31 / 57 / 38 % | 61 / 68 / 54 % | 4,2 / 4,3 / 3,1 | 12 | 35 / 36 / 26 % |
| 7 | 30 / 56 / 38 % | 64 / 72 / 58 % | 4,6 / 4,7 / 3,4 | 12 | 38 / 39 / 28 % |
| 8 | 30 / 56 / 38 % | 68 / 76 / 63 % | 5,4 / 5,3 / 3,9 | 15 | 36 / 36 / 26 % |
| Actuel (calamités / an, ≈ `0,4 N`) | — | — | 0,8 à 3,2 | 3 à 9 | 27 à 36 % |

Lecture : avec une main de 3, les mains se remplissent vite et le flux est
régulier du début au milieu de partie, puis baisse en fin de partie. Le nombre
de calamités par an est de 1,2 à 2 fois l'actuel (≈ 2 fois à 2 joueurs au
milieu de partie, ≈ 1,2 fois en fin), du même ordre que celui de l'étude à main
de 6 ; les slots se remplissent en moyenne à 16–39 %. Pour
remonter l'intensité, les leviers sont `C` (jusqu'à `6 s`, qui lève aussi le
risque d'épuisement) et la part de calamités.

### Rumeurs d'augure

À la fin de chaque tour d'action, une phrase publique des rapports décrit le
remplissage des slots de l'année suivante (`mises de côté / 3 s`), sans kind,
saison ni région (les saisons ne sont tirées qu'à l'hiver). Six paliers :

| Remplissage | Ton | Exemple (contenu de jeu, en français) |
|---|---|---|
| 0 | calme | « Le ciel est clair, les paysans ne parlent que des foires. » |
| ≤ 25 % | inquiétude légère | « On parle de corbeaux sur les clochers. » |
| ≤ 50 % | présages | « Les vieilles disent que l'année qui vient sera dure. » |
| ≤ 75 % | alarme | « Des prêcheurs annoncent des fléaux ; les granges se vident. » |
| < 100 % | apocalypse proche | « Les cloches sonnent sans sonneur : on creuse déjà des fosses. » |
| 100 % (slots pleins) | apocalypse | « Les cavaliers sont en route : nulle terre ne sera épargnée. » |

Les phrases vivent dans les assets de contenu (FR/EN), jamais dans le code.
« De curieux présages » reste réservé aux rituels des dignités.

## Dignités

Toutes agissent en hiver, sur les calamités mises de côté pour l'année suivante,
dont seul le kind est connu : leur saison et leur région ne sont tirées
qu'après les rituels. **Ordre de résolution d'hiver : Astrologue, puis
Enchanteresse, puis Sorcière, puis tirage des saisons et des régions** (voir
Pioche).

### Astrologue

L'Astrologue peut agir sur la pioche **ou** sur les calamités mises de côté :

- elle voit **4 calamités (leur kind) au total** : **3 parmi les calamités mises
  de côté** (choisies par la graine de partie ; elle ne les voit pas toutes) et
  **1 parmi les prochaines de la pioche**. S'il y a moins de 3 calamités mises
  de côté, la pioche complète jusqu'à 4 ;
- elle en raye une seule par hiver, par l'ordre `D A NNN CAL` (voir Syntaxe des
  rituels) : la première **parmi les 4 calamités visibles de l'Astrologue** de
  kind `CAL`, en commençant par celles mises de côté. Une calamité de la pioche
  rayée est défaussée. Une calamité mise de côté rayée est **remplacée par la
  prochaine calamité de la pioche** (les cartes bonus sont sautées et restent à
  leur place), qui compte comme mise de côté.

*Incohérence à corriger dans `dames.md` :* le passif écrit « les 3 prochaines
calamités (toutes celles de l'année suivante, à trois par an au maximum) » alors
que l'implémentation parle des 3 prochaines cartes de la pioche.

### Sorcière [cachée]

Un seul rituel, d'hiver :

- `D S NNN CAL` : si une calamité de kind `CAL` (`PE`, `MT`, `FA`) est parmi
  celles mises de côté pour l'année suivante, elle frappera la **région où se
  trouve la Sorcière** au moment du rituel (sa saison est tirée ensuite, au
  hasard parmi les slots libres). La Sorcière pourra ensuite quitter la région.
  Sinon, le rituel échoue.

Le rituel de la saison (`S R NNN N`) disparaît ; l'ordre devient
`D S NNN CAL`. Si plusieurs calamités du kind sont mises de côté, la première
par ordre de mise de côté est détournée.

Si la région de la Sorcière subit déjà une calamité de ce kind (fixée par une
autre Sorcière), le rituel **réussit sans rien changer** et sans événement
particulier : la calamité est déjà sur sa région. Un détournement ne crée donc
jamais deux calamités de même kind sur une région la même saison.

### Enchanteresse [cachée] (nouvelle dignité)

L'inverse de la Sorcière, **cachée comme elle** (révélée, elle est excommuniée
d'office ; elle se pose comme toute dignité cachée, sur une noble du joueur
qui ne porte pas déjà de dignité cachée). Même rituel d'hiver, même syntaxe :
si une calamité de kind `CAL` est mise de côté, elle **ne frappera pas** la
région de l'Enchanteresse au moment du rituel (sa région est tirée au hasard
parmi les autres). Sinon, le rituel échoue.

### Syntaxe des rituels

Les ordres de dignité ont la famille **`D`** (comme `D N` : jouer une dignité ;
`D C` : défausser), suivie de **la lettre de la dignité** (`S`, `E`, `A`), puis
`NNN` (noble qui porte la dignité) et `CAL` (calamité visée, `PE`, `MT` ou `FA`) :

| Ordre | Dignité de `NNN` | Effet |
|---|---|---|
| `D S NNN CAL` | Sorcière | fixe la première calamité mise de côté de kind `CAL` sur sa région |
| `D E NNN CAL` | Enchanteresse | écarte la première calamité mise de côté de kind `CAL` de sa région |
| `D A NNN CAL` | Astrologue | raye la première des 4 calamités visibles de l'Astrologue de kind `CAL` (mises de côté d'abord, puis pioche) |

Un rituel par noble et par hiver : si une feuille d'hiver contient deux
ordres de rituel sur la même noble (par exemple `D A NNN PE` et `D S NNN PE`,
une dame pouvant porter Astrologue et Sorcière), **la feuille entière est
rejetée à la validation**, à la soumission (`ritual_duplicate_noble`) : elle
n'est pas enregistrée, l'API renvoie l'erreur et l'interface l'affiche au
joueur, qui corrige sa feuille. Il n'y a donc plus de rejet à la résolution
(`ritual_already_used` disparaît). Ces ordres remplacent `S R NNN CAL` /
`S R NNN N` (Sorcière) et `V C NNN I` (Astrologue). Le noble appartient au joueur
qui soumet l'ordre. **La Sorcière n'a pas besoin d'être libre** (elle peut être
au cachot : sa région est celle où elle se trouve) ; la même règle vaut pour
l'Enchanteresse, par symétrie. L'Astrologue garde sa règle actuelle : prisonnière
ou morte, sa vision cesse.

Aucune ambiguïté : les deuxièmes lettres `S`, `E` et `A` n'existent pas dans
les ordres `D N` et `D C`, et le préfixe `D` écarte les ordres `A N XXX`
(annoblir), `E C XXX` (capitale) et `R N` / `R T` (recruter). Le parseur n'a pas
à lire la forme du troisième jeton.

**Dignités par noble.** Rien ne change : une dame peut porter une dignité visible
et une dignité cachée (`dignity_exclusive`, `CanReceive`), la lettre de l'ordre
disant laquelle agit.

**Placer une dignité sur un noble adverse.** Vérifié dans le code
(`dignityOrder`, `winter_noble_deck_orders.go`) : une dignité **visible**
(D'Arc, Châtelaine, Abbesse, Herboriste, Astrologue) peut se jouer sur un noble
de n'importe quel joueur ; une dignité **cachée** (Éon, Correspondante,
Espionne, Empoisonneuse, Sorcière, et l'Enchanteresse) ne se joue que sur un
noble du joueur (`dignity_hidden_own_only`). Les bénéfices vont au propriétaire
du porteur. Inchangé. Le commentaire de `dignityOrder` (« any dignity can be
played on any noble, secret ones included ») est périmé et sera corrigé.

### Conflit Sorcière / Enchanteresse

La Sorcière l'emporte. Même région, même kind de calamité, calamité mise de
côté : le rituel de la Sorcière réussit, celui de l'Enchanteresse échoue. Les
deux reçoivent un événement privé : la Sorcière apprend que « des forces
bénéfiques sont à l'œuvre », l'Enchanteresse que « des forces maléfiques sont
à l'œuvre ». La calamité de remplacement tirée de la pioche par l'Astrologue
compte comme mise de côté : l'Enchanteresse et la Sorcière peuvent la viser.

Les issues (réussite, échec, conflit) ne sont rapportées qu'à leur
propriétaire ; les autres joueurs voient, comme aujourd'hui, de curieux
présages quand une calamité est détournée.

## Projection privée / publique

- Calamités mises de côté (kind seul) : privées pendant l'année (pas dans la
  vue d'état) ; l'Astrologue en voit une partie. Une fois leur saison et leur
  région tirées à l'hiver, elles restent privées jusqu'au début de leur saison,
  où elles deviennent publiques (kind et région).
- Public : les rumeurs (palier de remplissage), l'augure imprécis éventuel, les
  compteurs de pioche (`specialDeckSize`).
- Rapport d'hiver : plus aucune pioche ni défausse ; l'issue des rituels est
  privée. `calamity_scheduled` est émis en privé à l'hiver, à l'attribution de
  la saison et de la région.

## Impacts analysés

**Équilibre économique.** Le nombre moyen de calamités par an est de 1,2 à 2
fois l'actuel (1,0 à 5,4 selon la table et le stade, contre ≈ `0,4 N`),
et le plafond monte à `3 s` : la variance augmente, avec des saisons où
jusqu'à la moitié des régions est touchée. À mesurer avec la ligue de bots
(`specs/bots.md`) : les probabilités ci-dessus reposent sur des hypothèses de
comportement des joueurs.

**Lisibilité.** Les rumeurs donnent l'ambiance de l'année à venir sans la
détailler ; les calamités d'une saison sont publiques dès le début de ce tour,
pour être annulées par des cartes. Piocher chaque tour rend le
flux de cartes plus régulier (rythme de Fief).

**Rapport d'hiver.** L'hiver ne contient plus de pioche ; les rituels et le
rapport se simplifient. Les défausses (`D C`) et la pioche de nobles (`T N`) quittent la feuille
d'hiver pour les tours d'action : `hiver.md`, `succession.md` (deck de nobles)
et `gdd.md` § Cartes bonus sont à réécrire en conséquence.

**Main de 3 et deck de nobles.** La limite est partagée avec les cartes de noble,
de dignité, de prétention et de cardinal : un joueur qui garde ces cartes en
main pioche moins d'événements, donc rencontre moins de calamités et de cartes
bonus. C'est un arbitrage voulu entre recruter/titrer et se préparer aux
calamités ; il faut relire les tailles et usages du deck de nobles
(`succession.md`, `titres.md`) et le vérifier en ligue de bots.

**Parties en cours.** Les calamités déjà programmées sont conservées telles
quelles. Les mains qui dépassent la nouvelle limite (4 à 6 cartes) sont
**conservées intactes** : le joueur ne pioche plus tant que sa main n'est pas
repassée sous 3 cartes (jouées ou défaussées), sans défausse forcée. La pioche
est reconstruite à la nouvelle taille à la migration (`target:develop`).

## Fichiers à adapter

- `assets/balance.yaml`, `internal/db/assetgen/balance.go`,
  `internal/db/assetgen/special_balance.go` (+ tests) : slots par régions,
  tailles, invariants.
- `assets/balance.yaml` : `hand_limit` 6 → 3.
- `internal/engine/winter_deck.go` : pioche et défausse déplacées vers les tours
  d'action ; `programCalamity` scindé en mise de côté (kind seul, pendant
  l'année) et attribution de la saison et de la région à l'hiver après les
  rituels (calcul sur le nombre de régions, kind distinct par région) ;
  suppression de l'augure du printemps (`Auguries`, `Revealed`) au profit de la
  publication des calamités de la saison en début de tour ; `winter.go`.
- Ordres : parsing et validation de `D S NNN CAL`, `D E NNN CAL`, `D A NNN CAL`
  (suppression de `S R NNN CAL` / `S R NNN N` et de `V C NNN I`, dans
  `winter_ritual_order.go` et l'ordre de l'Astrologue) ; déplacement de `T N` et
  `D C` de la feuille d'hiver vers le champ `special` des tours d'action ;
  validation de la feuille à la soumission (`ritual_duplicate_noble`, erreur
  renvoyée par l'API et affichée dans l'interface).
- Nouvelle dignité Enchanteresse (`models/dignity.go`, deck de nobles, assets
  FR/EN) ; commentaire périmé de `dignityOrder`.
- `internal/api/state.go`, front (rapport, rumeur, feuille d'action avec
  défausse et pioche de nobles) ; assets de contenu FR/EN pour les rumeurs.
- **À l'implémentation**, la règle finale (sans comparaison avec l'état actuel)
  est reportée dans `gdd.md` § Cartes bonus et calamités, `ordres-speciaux.md`,
  `dames.md` (Astrologue, Sorcière, Enchanteresse, liste des ordres),
  `hiver.md` (étapes et ordres d'hiver), `succession.md` (pioche de nobles),
  `architecture.md` et les règles joueurs FR/EN (relues en vis-à-vis) ;
  `specs/roadmap.md` si le périmètre produit change. Ce fichier-ci est alors
  supprimé ou réduit à un renvoi.
