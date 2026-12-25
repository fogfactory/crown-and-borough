# Ordres spéciaux et calamités

**Milestone lié :** [Ordres spéciaux & Calamités](https://github.com/fogfactory/crown-and-borough/milestone/4)

**Dépend de :** la boucle hiver, la résolution simultanée et les rapports du socle actuel.

## Pioche et main

- à chaque tour d'action (jamais en hiver), un joueur pioche au plus `special_orders.draw_orders_limit`
  cartes (2), tous decks confondus : le remplissage automatique des ordres
  spéciaux et la pioche `T N` du deck de personnages (au plus une carte, voir
  `succession.md`) partagent ce plafond ;
- les cartes peuvent être conservées pour une résolution ultérieure ;
- le joueur peut abandonner des cartes existantes (`D C KIND` pour une carte
  d'ordre spécial ; `D C CCC` pour une carte de la main de nobles, voir
  `succession.md`) ;
- la main est limitée à `special_orders.hand_limit` cartes (3), quel que soit
  le deck d'origine : ordres spéciaux, cartes de noble et cartes de dignité
  comptent ensemble. `T N` est rejeté (`hand_limit_reached`) quand la main est
  pleine. Seul un don de carte ([Dons de cartes](#dons-de-cartes-et-jetons-dambassade))
  peut faire dépasser la limite : les cartes en excès sont défaussées au hasard à la
  résolution suivante, après les défausses et les cartes jouées.

Chaque carte devra déclarer son coût, ses conditions, son moment d'utilisation,
son effet et les informations visibles par les autres joueurs.

## Calamités

### Pioche et mise de côté

Les cartes se piochent à **chaque tour d'action** (printemps, été, automne),
jamais en hiver. Les défausses (`D C`) et les cartes jouées du champ `special`
sont appliquées **avant** le tirage. Chaque joueur pioche ensuite jusqu'à
`special_orders.draw_orders_limit` (2) cartes, dans la limite des places libres
de sa main (`special_orders.hand_limit` = 3, partagée avec le deck de nobles) :
défausser 1 carte fait piocher 1 carte, en défausser 2 en fait piocher 2, en
défausser 3 en fait encore piocher 2. Au plus une des cartes piochées vient du
deck de nobles (ordre `T N`) ; les autres viennent de la pioche d'événements.

Les calamités sont mélangées aux cartes bonus dans cette pioche. Un joueur
qui pioche une carte bonus rencontre donc des calamités : chacune est **mise de
côté** pour l'année suivante, sans saison ni région (seul son kind est connu),
puis la pioche continue. Si les `3 s` places de l'année (voir ci-dessous) sont
prises, la calamité est défaussée. Les calamités tirées pendant l'année `A`
frappent l'année `A+1` ; la première année ne subit aucune calamité.

À l'**hiver**, dans cet ordre : (1) les calamités qui ont frappé l'année écoulée
vont à la défausse (elles ne reviennent dans la pioche qu'au remélange, quand la
pioche est vide) ; (2) les rituels des dignités
([dames.md](dames.md#rituels-et-calamités)) ; (3) la saison de chaque calamité
mise de côté est tirée au hasard parmi les saisons de l'année suivante qui ont
encore une place libre, puis sa région au hasard, sans qu'une région reçoive deux
calamités de même kind la même saison (une calamité fixée par la Sorcière garde
sa région). Graine : seed de partie, tour, carte. Les calamités se résolvent au
printemps, en été et en automne ; aucune ne se résout en hiver.

### Places de calamité

La carte compte `R = N + 1` régions. Une saison frappe au plus une région sur
`special_orders.calamity_slot_region_ratio` (2), arrondi au supérieur :
`s = ⌈(N + 1) / 2⌉` places par saison, soit `3 s` calamités par an au plus.

| `N` | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Régions `R` | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13 |
| Places par saison `s` | 2 | 2 | 3 | 3 | 4 | 4 | 5 | 5 | 6 | 6 | 7 |
| Calamités max par an | 6 | 6 | 9 | 9 | 12 | 12 | 15 | 15 | 18 | 18 | 21 |

Une région peut subir plusieurs calamités la même saison (la peste et la famine
se cumulent), comme dans *Fief: France 1429*.

### Taille de la pioche

Les tailles sont calculées à partir de `assets/balance.yaml` :

- calamités : `C = calamity_cards_per_slot × s` (9 × `s`), arrondi au plus
  proche ;
- cartes bonus : la plus grande taille `B` telle que, quand toutes les mains
  sont pleines de cartes bonus (`hand_limit` cartes chacune), un joueur qui
  pioche 2 cartes rencontre au moins une calamité `calamity_odds_percent` %
  (75 %) du temps, et qu'il reste au moins `bonus_cards_reserve` (6) cartes
  bonus à piocher.

Changer la main ou le ratio recalcule donc la pioche, et le chargeur refuse un
équilibrage où aucune taille ne convient. Chaque famille est répartie selon
`calamity_weights` et `bonus_weights`, chaque kind de poids positif figurant au
moins une fois (la peste existe même à 2 joueurs ; le kind le plus fourni cède
la carte).

| `N` | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|
| **Calamités `C`** | 18 | 18 | 27 | 27 | 36 | 36 | 45 |
| plague | 2 | 2 | 2 | 2 | 3 | 3 | 3 |
| bad_weather | 8 | 8 | 13 | 13 | 17 | 17 | 21 |
| famine | 8 | 8 | 12 | 12 | 16 | 16 | 21 |
| **Cartes bonus `B`** | 24 | 27 | 39 | 42 | 54 | 57 | 69 |
| fair_weather | 5 | 5 | 8 | 8 | 11 | 11 | 14 |
| abundant_harvest | 5 | 5 | 8 | 8 | 11 | 11 | 14 |
| revolt | 2 | 2 | 3 | 3 | 4 | 4 | 5 |
| seigneurial_tax | 3 | 3 | 5 | 5 | 7 | 7 | 9 |
| tunnel | 2 | 2 | 3 | 3 | 4 | 4 | 5 |
| ambush | 1 | 2 | 2 | 3 | 3 | 4 | 4 |
| slaughter | 1 | 2 | 2 | 3 | 3 | 4 | 4 |
| assassination | 2 | 2 | 3 | 3 | 4 | 4 | 5 |
| justice | 2 | 2 | 3 | 3 | 4 | 4 | 5 |
| reinforcement | 1 | 2 | 2 | 3 | 3 | 4 | 4 |
| **Total de la pioche** | 42 | 45 | 66 | 69 | 90 | 93 | 114 |
| Part de calamités | 43 % | 40 % | 41 % | 39 % | 40 % | 39 % | 39 % |

De 9 à 12 joueurs : 72, 84, 87 et 99 cartes bonus pour 45, 54, 54 et 63
calamités.

Les calamités tirées ne reviennent dans la pioche qu'au remélange de la
défausse : quand toutes ont été tirées dans un cycle de pioche, les tirages
suivants ne rencontrent que des cartes bonus jusqu'au remélange.

#### Fréquence des calamités

Estimation par simulation (1 000 parties par taille de table, 10 ans) : les
joueurs piochent 1 carte bonus par tour au début (ans 1–2, mains vides au
départ), 2 au milieu (ans 3–6), 1 ou moins en fin de partie (ans 7–10) ; une
main contient au plus 3 cartes bonus ; un joueur joue ou défausse une carte avec
une probabilité de 25 %, 60 % puis 40 % par tour, avant son tirage. Ces
comportements sont des hypothèses, à confirmer en ligue de bots.

| `N` | ≥ 1 calamité mise de côté par tour d'action (début / milieu / fin) | Calamités mises de côté par an (début / milieu / fin) | Capacité `3 s` | Remplissage des places (début / milieu / fin) |
|---|---|---|---|---|
| 2 | 50 / 45 / 33 % | 2,9 / 2,5 / 1,8 | 6 | 48 / 42 / 30 % |
| 3 | 60 / 58 / 42 % | 3,6 / 3,4 / 2,4 | 6 | 60 / 56 / 40 % |
| 4 | 70 / 68 / 52 % | 5,3 / 4,8 / 3,3 | 9 | 59 / 54 / 37 % |
| 5 | 75 / 75 / 60 % | 5,9 / 5,6 / 4,1 | 9 | 65 / 62 / 45 % |
| 6 | 80 / 82 / 66 % | 7,6 / 7,1 / 5,0 | 12 | 63 / 59 / 42 % |
| 7 | 83 / 86 / 72 % | 8,2 / 7,8 / 5,8 | 12 | 68 / 65 / 48 % |
| 8 | 87 / 89 / 77 % | 10,0 / 9,3 / 6,8 | 15 | 66 / 62 / 45 % |

#### Comparaison avec Fief

*Fief: France 1429* (édition 2015) a un deck de 35 cartes « fortune et
désastre » (25 fortunes, 10 désastres : 4 mauvais temps, 4 famines, 2 pestes),
5 évêchés, 2 cartes de fortune piochées par manche, une main de 3 cartes, la
possibilité de défausser avant de piocher et au plus 3 désastres par manche.
Fief fixe le nombre d'évêchés, ce jeu les fait suivre `N + 1` : la bonne mesure
est la part des régions touchées par tour, de l'ordre de 25 à 30 % de 3 à 6
joueurs, au niveau de Fief à 5 joueurs (1,6 désastre par manche pour 5
évêchés, 32 %). `calamity_cards_per_slot` et `calamity_odds_percent` sont
calibrés pour cette dureté.

### Connaissance et rumeurs

Il n'y a pas d'augure annuel. Au **début de chaque tour d'action**, les
calamités qui frappent la saison (kind et région) sont **publiques**, pour que
les joueurs puissent les annuler avec leurs cartes (Beau temps, Récolte
abondante) pendant le tour. Les calamités mises de côté restent privées jusque-là
(seule l'Astrologue en voit une partie).

À la fin de chaque tour d'action, une phrase publique des rapports décrit le
remplissage des places de l'année suivante (`mises de côté / 3 s`), sans kind,
saison ni région. Six paliers :

| Remplissage | Ton | Exemple (contenu de jeu) |
|---|---|---|
| 0 | calme | « Le ciel est clair, les paysans ne parlent que des foires. » |
| ≤ 25 % | inquiétude légère | « On parle de corbeaux sur les clochers. » |
| ≤ 50 % | présages | « Les vieilles disent que l'année qui vient sera dure. » |
| ≤ 75 % | alarme | « Des prêcheurs annoncent des fléaux ; les granges se vident. » |
| < 100 % | apocalypse proche | « Les cloches sonnent sans sonneur : on creuse déjà des fosses. » |
| 100 % (places pleines) | apocalypse | « Les cavaliers sont en route : nulle terre ne sera épargnée. » |

Les phrases vivent dans les assets de contenu (FR/EN). « De curieux présages »
est réservé aux rituels des dignités.

### Main partagée

La limite de main est partagée avec les cartes de noble, de dignité, de
prétention et de cardinal : un joueur qui garde ces cartes en main pioche moins
d'événements, donc rencontre moins de calamités et de cartes bonus. C'est un
arbitrage entre recruter ou titrer et se préparer aux calamités.

## Syntaxe des ordres

Les ordres jouables du deck sont soumis dans un champ `special`, distinct des
chaînes de nobles.
Aucun noble n'est requis :

- `D C BT` ou `D C RA` abandonne une carte bonus, à chaque tour d'action, avant le tirage ;
- `P BT TER` joue Beau temps au printemps, en été ou en automne ;
- `P RA TER` joue Récolte abondante au printemps, en été ou en automne ;
- `P RE TER` joue Révolte sur le territoire pendant ces saisons, si une mauvaise récolte affecte la région du territoire, si un impôt (taxe ou dîme) a été joué sur la capitale du fief ou l'évêché auquel appartient le territoire la saison courante ou la saison précédente, ou si un procès a exécuté une dame dans la région du territoire à la saison d'action précédente ; chaque carte ajoute un jet borné à l'armée neutre commune du territoire ; si une armée tient le territoire, cette armée neutre l'attaque (attaque du territoire sur lui-même, sans soutien), résolue avec les autres attaques du tour (gdd.md section 6). Si une armée de joueur affamée occupe le territoire, la carte est jouable sans autre condition et vise cette armée : les jets des cartes jouées sur elle s'additionnent et, s'ils atteignent sa taille, elle devient `NEUTRAL` et ses nobles meurent (gdd.md section 5) ;
- `P AG HHH TER` (rite gratuit, risqué) et `P AP HHH TER` (payant, sûr) font jouer
  à un ecclésiastique l'apaisement de révolte, sans carte : voir
  [religieux.md § Apaisement de révolte](religieux.md#apaisement-de-révolte) ;
- `P TX HHH XXX` joue la carte Impôts (titres.md, religieux.md) au printemps, en
  été ou en automne ; HHH est le **noble émetteur** et XXX la cible, par
  exception à la règle « `TER` est le village seed d'une région » ci-dessous :
  la **capitale d'un fief** (taxe seigneuriale ou royale, vacant compris) ou le
  **village seed d'un évêché** (dîme). L'émetteur détermine ce qui est permis :
  seigneur titré sur ses fiefs, roi (ou régente) sur tout fief constitué, évêque sur son
  évêché, cardinal sur tout évêché constitué, pape sur tous les évêchés constitués (priorité évêque, puis cardinaux, puis
  pape). Pour la taxe seigneuriale, `HHH` est le titulaire du fief (il peut être omis pour un fief vacant : `P TX XXX`). `P DI HHH XXX` joue explicitement une dîme ; la dîme du pape s'écrit `P DI HHH`, sans cible, et vise tous les évêchés constitués. La taxe double le revenu
  territorial du fief pour le tour, village inclus, sans jamais toucher la
  production des moulins ; la dîme détourne la production des moulins de
  l'évêché. Deux cartes jouées sur le même fief le même tour ne se cumulent pas,
  la seconde est consommée sans effet.

- `P SO NNN`, `P SO XXX`, `P AS HHH NNN`, `P JU HHH`, `P EM AAA BBB` et
  `P BO AAA BBB` jouent les cartes d'événement Souterrain, Assassinat,
  Justice, Embuscade et Boucherie, par
  exception à la règle « `TER` est le village seed d'une région » : voir
  [Cartes d'événement](#cartes-dévénement).

La main est reconstituée automatiquement à chaque tour d'action, après les
défausses et les cartes jouées (qui libèrent leur place) et après `T N`.
Le joueur reçoit `draw_orders_limit` cartes, moins une s'il a pioché une carte
de personnage ce tour, et sans dépasser les places libres de la main partagée
(`hand_limit` moins les cartes d'ordres spéciaux, de noble et de dignité
détenues). Les joueurs sont traités par identifiant croissant. Aucun ordre de
pioche d'événements n'est nécessaire.

L'ordre des ordres d'hiver entre eux (excommunication, gestion, enquête, mariage,
élection, procès) est fixé par [hiver.md](hiver.md).

Les cartes jouées sont consommées puis leurs effets sont appliqués avant le
ravitaillement et la résolution simultanée des ordres d'armée.

Les aliases français et anglais sont acceptés quelle que soit la langue de
l’interface. `TER` est obligatoirement le village seed d’une région. Les kinds
de calamité ne peuvent pas être joués comme ordres de joueur. Lorsqu’un ordre
`P` est appliqué, il consomme la première carte du kind demandé dans la
main du joueur et la place dans la défausse ; l’effet est ensuite enregistré pour
une résolution simultanée par région.

## Visibilité des ordres dans le rapport

Un ordre refusé d'un joueur apparaît aux autres joueurs comme un simple refus
motivé : l'ordre, le noble, la dignité et la cible d'une prétention n'y figurent
pas, car ils trahiraient une carte de sa main privée. Le joueur et le
spectateur voient le refus complet. La section des cartes ne montre aux autres
joueurs ni la pose d'un Assassinat ni celle d'un Souterrain ; l'auteur lit, pour
l'Assassinat, la victime `NNN` et le commanditaire `HHH`.

## Rumeurs publiques

Les rumeurs publiques sont recalculées dans chaque rapport à partir des mains
bonus actuelles de tous les joueurs. Elles apparaissent lorsqu'au moins deux
joueurs ont une carte en main. Les rumeurs sont regroupées par kind : plusieurs
cartes du même kind ne sont jamais répétées dans le rapport, mais augmentent le
niveau sémantique de la phrase (niveau 1, 2 ou 3). Les niveaux sont recalés sur
la capacité de main de la partie, soit le nombre de joueurs multiplié par la
limite de main. Une rumeur ne révèle ni le joueur concerné ni l'identifiant
interne de la carte.

Les cartes de noble et de dignité en main alimentent aussi des rumeurs (kinds
`noble_card` et `dignity_<dignité>`, mêmes niveaux que les cartes bonus). Les
dignités des dames n'ont qu'une carte : leur rumeur est une phrase unique, sans
niveau ; le bâtard et le cardinal, présents en plusieurs cartes, ont trois niveaux.

Chaque joueur n'entend qu'une partie de ces rumeurs : à chaque rapport, autant
de rumeurs de mains que de joueurs, plus ou moins `special_orders.rumors_spread`
(`balance.yaml`), sont tirées au hasard parmi celles qui circulent (tirage
propre au joueur et au tour, identique à chaque lecture du rapport).
La rumeur sur les calamités et celle d'un assassinat sont toujours entendues ;
l'observateur entend tout.

## Effets des calamités et de la révolte

- La peste frappe toute armée et tout noble qui commence ou termine le tour
  dans la région, qu'il y reste, en sorte ou y entre (retraite comprise) : les
  occupants de départ sont frappés avant la résolution des ordres, les arrivées
  une fois mouvements et retraites réglés. Une armée ou un noble n'est frappé
  qu'une fois par tour. La peste réduit l'armée à `ceil(taille / divisor)`, avec au
  moins une troupe, et peut tuer un noble selon la balance ; un noble tué reçoit
  supprimé de l'état et ne rapporte plus de points. Une chaîne émise pendant le
  tour est supprimée ; une chaîne historique déjà en cours continue.
- Le mauvais temps bloque les attaques, manœuvres, pillages et soutiens
  (offensifs ou défensifs) provenant de sa région ou visant une case de sa
  région ; une manœuvre dont l'armée source
  est dans une région touchée est invalide, et ses groupes dont la destination
  est touchée sont retirés. Un [Souterrain](#souterrain) joué de `AAA` vers `BBB` fait passer
  l'attaque, le soutien ou la manœuvre correspondants, quel que soit le temps
  sur `AAA` et `BBB`. Les moulins et les villages de la région ne produisent rien.
- La famine supprime les rations de terrain de chaque territoire de sa région
  la rente seigneuriale et le revenu d'occupation de la région ; la production des moulins et des
  villages n'est pas touchée.
- La révolte est une carte bonus, jouable sur un territoire si une famine
  active affecte sa région, ou si un impôt (taxe ou dîme) a été joué sur la
  capitale du fief ou l'évêché auquel appartient ce territoire, la saison courante ou la
  saison précédente — tout territoire du fief est alors éligible, pas
  seulement sa capitale taxée —, ou si un procès a exécuté une dame dans la
  région à la saison d'action précédente. Elle crée des armées `NEUTRAL` sur les cases
  vides, selon la balance. Sur un territoire tenu par une armée, elle est une
  attaque de ce territoire sur lui-même, sans soutien, résolue avec les autres
  attaques du tour : l'attaque coupe les soutiens que l'armée attaquée apporte
  depuis cette case, l'occupant qui la quitte par une attaque réussie n'est pas
  rattrapé, et l'occupant délogé comme les rebelles qui échouent battent en
  retraite selon les règles de retraite, collisions comprises (gdd.md
  section 6). Elle est aussi jouable sur le territoire d'une
  armée de joueur affamée, qu'elle vise alors à la place du territoire : ses
  jets cumulés, s'ils atteignent la taille de l'armée, la rendent `NEUTRAL`
  et tuent ses nobles (gdd.md section 5).

## Bonus régionaux

La météo agit sur la production des moulins et des villages, la récolte sur la terre, la rente seigneuriale et le revenu d'occupation. Une carte bonus annule
d'abord la calamité de même famille ; sinon, ou pour une seconde carte, elle
applique son bonus, au plus une fois par kind et par région :

- Beau temps **double** la production des moulins et des villages de la région ;
- Récolte abondante **double** les rations de terrain de chaque territoire de
  la région, sa rente seigneuriale et son revenu d'occupation.

Ces effets, tout comme ceux des calamités, sont pris en compte par la
projection de ravitaillement (`/supply`) avec les cartes du brouillon du
joueur.

## Cartes d'événement

**Milestone lié :** [Royauté](https://github.com/fogfactory/crown-and-borough/milestone/25).

Quatre cartes tirées du jeu de plateau *Fief*, auxquelles s'ajoutent la
Boucherie puis le Renfort (voir [Renfort](#renfort)), rejoignent le deck
d'ordres spéciaux, au même titre que Beau temps ou Impôts. Chacune se joue au
printemps, en été ou en automne par un ordre `P` (l'Assassinat et la Justice se
jouent en toute saison, hiver compris, voir ci-dessous), est gratuite, est consommée à
la pose (donc défaussée même si l'effet s'avère nul) et a son effet appliqué
avant le ravitaillement et la résolution des ordres d'armée, sauf l'Embuscade
et la Boucherie dont l'effet est appliqué à la résolution du combat visé. Leurs poids de
tirage sont des entrées de `special_orders.bonus_weights` (`tunnel`,
`assassination`, `justice`, `ambush`, `slaughter`, `reinforcement`), à calibrer. Un ordre dont une condition
n'est pas remplie est rejeté avec le motif indiqué et ne consomme pas la
carte. Les cartes jouées le même tour se résolvent dans l'ordre : Souterrain,
Assassinat, Justice, puis (pendant la résolution des mouvements) Boucherie, qui se règle avec les
pertes du sacrifice, et Embuscade, qui se règle avec les retraites.
Le Renfort, comme les cartes qui ne figurent pas dans cette liste, se résout
dans l'ordre de soumission, avant tout ordre d'armée.

### Cartes jouées sur une attaque

Souterrain (`P SO AAA - BBB`), Embuscade (`P EM AAA BBB`) et Boucherie
(`P BO AAA BBB`) désignent une attaque de `AAA` vers `BBB`, contrôlée à la soumission :

- si l'armée sur `AAA` appartient au joueur, son ordre en cours doit être une
  attaque vers `BBB` ;
- si elle appartient à un autre joueur, aucun ordre n'est exigé (celui de
  l'autre joueur est inconnu) mais l'attaque doit être possible : `AAA` et
  `BBB` sont adjacents et l'armée n'est pas neutre. La carte est un conseil
  tactique : l'effet profite à l'attaquant s'il attaque effectivement, sinon la
  carte est consommée sans effet.

La même règle s'applique aux soutiens offensifs `XXX S YYY - ZZZ` qui ouvrent
une chaîne reçue ce tour : si l'armée sur `YYY` appartient au joueur, elle doit
avoir pour ordre en cours une attaque vers `ZZZ` (`support_no_attack`) ; le
soutien d'une armée d'un autre joueur reste libre.

### Souterrain

Carte `tunnel`, code `SO`. Elle a deux usages, distingués par la forme de
l'ordre.

- **Évasion** `P SO NNN` : `NNN` est un noble du joueur détenu (`hostage` ou
  `dungeon`) par l'armée d'un autre joueur (`noble_not_held` sinon). Il
  s'échappe et réapparaît libre sur la capitale du joueur ; si elle n'est plus
  contrôlée, sur son château contrôlé de plus petit code (`tunnel_no_refuge`
  s'il n'en a aucun). Un refuge tenu par l'armée d'un autre joueur est écarté,
  pour que le noble ne se retrouve jamais avec une armée étrangère. Le détenteur
  voit l'évasion dans son rapport ; les autres joueurs ne voient aucune rumeur
  nominative.
- **Souterrain d'un ordre** `P SO AAA - BBB` : désigne un ordre de l'armée
  d'`AAA` qui nomme `BBB` : une attaque `AAA A BBB`, un soutien `AAA S BBB`
  (défensif) ou `AAA S ZZZ - BBB` (offensif, `BBB` étant le territoire attaqué),
  une manœuvre `AAA M BBB …` qui compte `BBB` parmi ses destinations. Elle est
  vérifiée à la soumission (`tunnel_no_order`) : un ordre de l'armée du joueur
  doit nommer `BBB` ; pour l'armée d'un autre joueur, dont les ordres sont
  inconnus, il suffit que `BBB` soit à portée d'une attaque, d'un soutien ou
  d'une manœuvre. Cet ordre, et lui seul, **passe par mauvais temps** : le
  mauvais temps sur `AAA` ou sur `BBB` ne le bloque plus. Les autres éléments
  de l'ordre gardent leurs conditions : dans `AAA S ZZZ - BBB`, une `ZZZ` sous
  mauvais temps empêche le soutien si aucun souterrain `P SO ZZZ - BBB` n'autorise
  l'attaque `ZZZ A BBB` ; dans `AAA M BBB CCC`, une destination `CCC` sous
  mauvais temps ne reçoit aucune troupe. Une attaque par souterrain ignore en
  outre les fortifications de `BBB` (bonus du château, de la cité ou du village
  fortifié) : les autres attaquants sur `BBB` les affrontent normalement. Si
  l'ordre n'a finalement pas lieu (ordre annulé ou invalide à la résolution),
  la carte est consommée sans effet. Le rapport de combat signale l'attaque
  menée par souterrain et indique, pour le défenseur, la force affrontée sans
  le bonus de fortification en plus de sa force totale.

### Assassinat

Carte `assassination`, code `AS`. `P AS HHH NNN` : `HHH` est le **commanditaire**,
un noble libre du joueur (ni `hostage` ni `dungeon`), et `NNN` un noble d'un
autre joueur, où qu'il soit et quel que soit son statut. `NNN` meurt sans jet
de dé : mort normale ([succession.md](succession.md)) avec fiefs, prétentions,
chaîne émise ce tour supprimée, et couronne si c'est le roi. La mort est
enregistrée avec la cause `assassination`. Les motifs de rejet sont
`assassination_commissioner_invalid` (`HHH` inconnu, d'un autre joueur ou non
libre), `assassination_unknown_noble` (`NNN` inconnu ou déjà mort) et
`assassination_own_noble` (`NNN` appartient au joueur) ; la carte n'est alors
pas consommée. La carte se joue en **toute saison**. Au printemps, en été et en
automne, l'ordre `P AS HHH NNN` est écrit dans les ordres spéciaux et la mort
s'applique à la pose, avant le ravitaillement et les ordres d'armée. En hiver
il est écrit sur la feuille d'hiver et s'applique à l'étape 9 de
[hiver.md](hiver.md#ordre-de-résolution), après les verdicts des procès : la
carte est consommée au début de l'étape 8, avant le remplissage des mains, et
la mort est appliquée à l'étape 9 (joueurs par identifiant, puis ordre de la
feuille). Un ordre dont la victime ou le commanditaire a quitté le jeu entre
temps (exécuté par un procès du même hiver, par exemple) est rejeté à l'étape 9
et la carte, déjà consommée, est perdue sans effet. Une carte rejetée à l'étape 8 (motifs ci-dessus ou `no_card_for_kind`)
n'est pas consommée et ne fait pas échouer l'hiver. Les ordres sont vérifiés à la soumission ; une seconde carte
visant un noble déjà tué ce tour est rejetée à la résolution.

Le commanditaire et le joueur qui a posé la carte sont enregistrés avec
l'assassinat, dans l'entrée de lignée du noble tué (`RemovedNoble.Commissioner`,
l'identifiant de `HHH`, et `RemovedNoble.Author`) ; la carte Justice lit le
commanditaire. Le rapport public annonce la mort de `NNN` sans nommer de
coupable (ni le joueur qui a joué la carte), y compris au propriétaire de `NNN`,
qui apprend la mort mais pas le commanditaire ; seul le joueur qui a posé la
carte lit le nom de `HHH` dans le rapport. Une
rumeur publique signale qu'un assassinat a eu lieu.

**Rapport de l'enquêteur.** Lorsqu'une enquête (`Q`) apprend à un joueur le lien
commanditaire ↔ victime (enquête sur la victime ou le commanditaire, vivant ou
mort), son rapport — et lui seul, avec la vue spectateur — porte un événement
`assassination_revealed` : « votre enquête révèle que HHH a commandité
l'assassinat de NNN ». Il est émis une seule fois par lien et par joueur, y
compris quand le lien est appris à la pose d'un assassinat par une enquête
antérieure sur la future victime ou son commanditaire , y compris pour le
propriétaire de la victime ; le joueur qui a posé la carte, déjà informé par
l'événement d'assassinat, n'en reçoit pas. Aucune rumeur pour les autres joueurs.

**Qui connaît le lien commanditaire ↔ victime.** Le lien est connu de :
1. le joueur qui a posé la carte ;
2. tout joueur ayant mené une [enquête](religieux.md#enquête) (`Q HHH NNN`) sur
   la victime **ou** sur le commanditaire, que l'enquête ait eu lieu avant ou
   après l'assassinat.

Modèle : chaque enquête réussie est consignée côté serveur dans un registre
(`GameState.Inquiries`, un couple joueur / noble par cible, sans doublon) ; la
connaissance n'est pas stockée par assassinat mais déduite à la lecture
(`GameState.KnowsAssassination`) de l'auteur de l'entrée de
lignée et de ce registre. Le propriétaire de la victime n'est pas informé
d'office : il doit enquêter comme tout autre joueur. Une enquête antérieure sur `HHH` ou `NNN` donne donc
le lien dès que l'assassinat a lieu, et une enquête postérieure le révèle.

**Dans l'état (`state.json`).** Pour un joueur qui connaît le lien, la
projection (`internal/api`) renseigne `deceased[].commissioner` (code de `HHH`
sur la victime) et `commissioned` (codes des victimes) sur le commanditaire,
vivant (`nobles[]`) ou mort (`deceased[]`). Aucun autre joueur ne voit ces
champs ; la projection publique (sans joueur) non plus ; un spectateur voit
tous les liens. Le web affiche le lien sur l'entrée de la victime et sur celle
du commanditaire dans la vue Lignée, et sur le commanditaire présent dans le
poste de commandement du territoire.

### Justice

Carte `justice`, code `JU`. `P JU HHH` cible n'importe quel noble `HHH`, de
n'importe quel joueur (le sien compris), où qu'il soit et quel que soit son
statut (libre, otage, cachot), à l'exception du Roi, toujours protégé. Si `HHH`
a été le commanditaire d'au moins un assassinat, quelle qu'en soit la victime,
il est exécuté : mort normale (fiefs, prétentions, cartes), enregistrée avec la
cause `execution`. Sinon la carte est consommée sans effet. Les motifs de rejet
sont `justice_unknown_noble` (`HHH` déjà mort) et `justice_king` (`HHH` est le
Roi) ; la carte n'est alors pas consommée.

La carte se joue en **toute saison**. Au printemps, en été et en automne, l'ordre
`P JU HHH` est écrit dans les ordres spéciaux et l'exécution s'applique à la
pose, après les assassinats du tour. En hiver il est écrit sur la feuille
d'hiver et s'applique à l'étape 9 de [hiver.md](hiver.md#ordre-de-résolution),
après les verdicts des procès puis les assassinats : la carte est consommée au
début de l'étape 8, et un ordre dont la cible est morte entre temps est rejeté,
carte perdue.

Seuls les joueurs qui connaissent le lien (voir « Assassinat ») savent qui est
un commanditaire : les autres jouent Justice à l'aveugle, sur un soupçon. Ni
l'aperçu de la feuille d'hiver ni la projection du ravitaillement ne révèlent
l'issue d'une Justice avant sa résolution. Le rapport public nomme le joueur qui
a joué la carte et le noble exécuté (« justice rendue pour un assassinat ») ; un
échec n'est visible que du joueur qui a joué la carte (« aucun effet »), sans
rumeur publique.

Le commanditaire d'un assassinat peut aussi être exécuté par un procès à deux
cardinaux ([dames.md § Procès](dames.md#procès)), sans excommunication
préalable et sans fenêtre de révolte. Le Roi échappe toujours au procès.

### Embuscade

Carte `ambush`, code `EM`. `P EM AAA BBB` désigne l'attaque de l'origine `AAA`
vers la cible `BBB`, vérifiée à la soumission (`ambush_no_attack`) selon la règle
des [cartes jouées sur une attaque](#cartes-jouées-sur-une-attaque) et relue à
la résolution. Si cette attaque est **victorieuse** et que
l'armée défenseuse bat en retraite avec au moins un noble libre, un noble libre
adverse de cette armée est capturé : celui qui arrive en tête de la ligne de
succession de son propriétaire. Il est capturé comme à la destruction d'une
armée ([gdd.md](gdd.md), nobles `hostage` par défaut, bâtard au `dungeon`) et
détenu par l'armée attaquante, donc par son propriétaire (le joueur de la carte
lorsque l'attaque est la sienne). Sans victoire, sans retraite ou sans noble
dans l'armée en retraite, la carte est consommée sans effet.

### Boucherie

Carte `slaughter`, code `BO`. `P BO AAA BBB` désigne l'attaque de l'origine `AAA`
vers la cible `BBB`, vérifiée à la soumission (`slaughter_no_attack`) selon la
règle des [cartes jouées sur une attaque](#cartes-jouées-sur-une-attaque). Elle
ne demande ni mise ni noble sur l'armée attaquante. Avec les pertes du
sacrifice, avant les retraites et la mise à jour du contrôle, chaque
**adversaire** de l'attaque (le défenseur et les autres armées qui attaquent
`BBB`, soutiens et armées du joueur de l'attaquant exclus) perd, borné à sa
taille : `max(1, L) + (k − 1)` troupes si l'attaque est victorieuse,
`max(1, ⌊L / 2⌋) + (k − 1)` sinon, statu quo compris, où `L` est la perte réelle de
l'armée attaquante au titre de son sacrifice (0 sans mise) et `k` le nombre de
Boucheries jouées sur cette attaque. Une armée réduite à zéro est détruite
(`army_destroyed`, raison `slaughter`) sans retraite, et ses nobles libres sont
capturés comme à la destruction d'une armée et détenus par l'armée attaquante
(ils meurent si elle a disparu dans la même résolution). Un événement
`slaughter` par adversaire est public, comme le sacrifice. Les règles complètes
sont dans [`boucherie.md`](boucherie.md).

### Renfort

**Issue :** [#932](https://github.com/fogfactory/crown-and-borough/issues/932)
(cible `develop`).

Carte `reinforcement`, code `RF` (alias `RI`). `P RF TER` ajoute
`special_orders.effects.reinforcement_troops` (1) troupe à l'armée qui se
trouve sur `TER`, au printemps, en été ou en automne (pas en hiver,
`deck_order_out_of_season`). La carte est gratuite : aucun stock n'est
prélevé, sa rareté (poids 1 dans `bonus_weights`) est la seule limite.

- **Cible.** N'importe quelle armée, la sienne, celle d'un adversaire ou une
  armée neutre, sans condition d'alliance, de distance ni de ravitaillement. Une
  case sans armée est refusée (`reinforcement_no_army`) ; l'ordre refusé ne
  consomme pas la carte.
- **Moment.** L'effet est appliqué avant la résolution des ordres d'armée,
  comme les cartes bonus : la troupe ajoutée compte dans les combats, les
  soutiens et les mouvements du tour, et dans les rations du ravitaillement.
- **Plafond.** Le [plafond de troupes](plafond-troupes.md) est ignoré : si le
  total du propriétaire de l'armée le dépasse, les troupes en excès sont
  marquées et démobilisées au prochain hiver.
- **Rapport.** Un évènement `reinforcement` (armée, case, taille avant et
  après) est publié dans le rapport du tour.

## Dons de cartes et jetons d'ambassade

Une maison peut donner une carte de sa main à une autre maison. Le don coûte un
**jeton d'ambassade** ; sans jeton, aucune carte ne change de main. Il n'y a ni
ordre de réception ni acceptation : le receveur subit le don.

### Jetons

- Chaque maison démarre avec `special_orders.embassy_tokens_per_year` (1) jeton.
- À chaque hiver, elle en gagne `embassy_tokens_per_year`, sans dépasser
  `special_orders.embassy_token_cap` (2).
- Le nombre de jetons de chaque maison est **public**, jamais l'usage qu'elle en
  fait.
- Un jeton n'est consommé que si le don est effectivement réalisé ; un ordre
  refusé ou sans effet le laisse intact.

### Ordre

`G KIND Pn` (champ `special`, grammaire distincte de l'ordre de chaîne `G XXX YYY N`, aux tours de printemps, d'été et d'automne) donne
à la maison `Pn` une carte de la main de l'émetteur : `KIND` est le code d'une
carte bonus (`BT`, `RA`…) ou le code `CCC` d'une carte de noble, de dignité, de
prétention ou de cardinal. `Pn` est l'identifiant de la maison, affiché dans
l'interface. Si la main contient deux exemplaires, l'un d'eux est donné.

Refus à la soumission (type d'ordre `give_card`) : `no_embassy_token`,
`card_not_in_hand`, `gift_self`, `unknown_player`, `gift_limit_sent` (déjà un don
ce tour). Un seul don émis par maison et par tour.

### Résolution

Dans l'ordre d'un tour d'action :
1. défausses (`D C`) et cartes jouées ;
2. si la main d'une maison dépasse encore `hand_limit` (suite à un don du tour
   précédent), défausse au hasard (graine : partie, tour, maison) des cartes en
   excès ;
3. pioche : `T N` et pioche d'événements, dans la place libre ;
4. dons, par identifiant de maison croissant. Un don est réalisé si l'émetteur
   détient toujours la carte (non jouée, défaussée ni purgée), a un jeton, si le
   receveur existe et n'a pas déjà reçu de don ce tour (`gift_limit_received` :
   le premier émetteur par identifiant l'emporte). Les dons sont indépendants :
   des dons circulaires entre trois mains pleines ne demandent aucun traitement
   particulier.

La carte donnée n'est jouable qu'au tour suivant. Le receveur peut se retrouver
au-dessus de la limite ; il peut jouer ou défausser des cartes avant la
résolution, sinon la purge aléatoire (2) frappe l'excédent. L'hiver ne
connaît ni défausse ni purge et ne résout aucun don : l'excédent attend le
premier tour d'action suivant.

### Rapports

Événements `card_given` (émetteur) et `card_received` (receveur, avec le nom de
la carte), visibles par ces deux maisons seulement ; refus `card_gift_rejected`
côté émetteur. La purge produit `hand_overflow_discard` privé (cartes perdues
connues du seul joueur concerné). Aucune autre maison n'apprend le don ; les
rumeurs de main reposent sur le contenu des mains au moment du rapport.

## Cartes prévues

Le deck pourra encore accueillir des mariages. Les cartes de Claim et de
cardinal appartiennent au deck de nobles. Les règles propres aux cartes de
succession, politique et religion restent dans leurs spécifications thématiques.
