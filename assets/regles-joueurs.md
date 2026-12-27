# Règles du jeu — Crown & Borough

> Des familles ambitieuses, un territoire à conquérir, l'histoire à écrire.
> On négocie, on trahit, on complote pour obtenir titres et honneurs, en se
> méfiant des poignards cachés dans les fourrés et des alliances de
> circonstance : la politique est parfois plus hasardeuse que la force des
> armes.

Crown & Borough est un jeu de stratégie médiévale au tour par tour, sur une
carte de territoires. À chaque tour, les joueurs négocient si besoin dans le
chat de la partie — promesses, menaces, alliances —, puis écrivent leurs ordres
en secret, pour aider ou frapper alliés et ennemis. Tout est ensuite résolu
**en même temps**, saison après saison.

---

<a id="rules-essentials"></a>

## L'essentiel pour gagner

![La carte et le poste de commandement au printemps](/rules/fr/overview.webp)

- **On gagne avec des titres.** Chaque fief, la couronne et la papauté
  rapportent 1 point d'influence ; territoires, armées et or ne servent qu'à
  les fonder et les tenir.
- **Fin de partie.** Elle s'arrête quand un joueur ou un couple allié remplit
  les conditions de victoire, sinon au terme du nombre d'années fixé à la
  création de la partie.
- **Les nobles donnent les ordres.** Chaque noble communique ses ordres à une
  armée par saison : plus de nobles, plus de possibilités.
- **Les troupes sont limitées, la diplomatie n'est pas optionnelle.** Le coût
  en vivres double à chaque troupe supplémentaire, une armée coupée de son
  ravitaillement s'affame, et le nombre de troupes qu'une maison peut entretenir
  est plafonné : la force seule ne suffit pas.
- **Trois saisons de mouvement, une de gestion.** Printemps, été et automne :
  on déplace et on combat. Hiver : on bâtit, on fonde, on marie et on élit.
- **Le mariage ouvre une victoire à deux.** Un mariage de tête unit deux
  maisons, qui gagnent ensemble.

---

## 1. Le monde et les saisons

<a id="rules-map"></a>

### Lire la carte

![Terrains et frontières de la carte](/rules/fr/map-reading.webp)

*Plaine (TPR, VLP), forêt (ORM), colline (VAV, RVN), montagne (MDL, MOT), marécage (LSA). Les pointillés sont des frontières simples. Roseaux serrés entre PRA et VLP : marais dense ; lac entre TPR et CIR ; chaîne de pics entre CIR et GPM : montagnes.*

- **Un territoire** porte le nom d'une commune et un code de trois lettres, son
  trigramme (`ROS`, `BOI`…), que les ordres utilisent.
- **Le terrain** se lit aux symboles dessinés sur la case : touffes d'herbe
  pour la **plaine**, arbres pour la **forêt**, arcs pour la **colline**, pics
  pour la **montagne**, roseaux pour le **marécage**. Il nourrit l'armée qui
  s'y trouve (section 4).
- **Une frontière en pointillé** est une **frontière simple** : l'attaque, le
  soutien et la manœuvre la traversent, d'une case au plus par saison, quel que
  soit le terrain.
- **Une frontière ornée d'icônes** limite ce qui la traverse : **marais dense**
  (roseaux serrés), **lac** ou **montagnes** (chaîne de pics). Le tableau de
  [« Les frontières »](#rules-borders) (section 3) donne le détail.

<a id="rules-regions"></a>

### Les régions

La carte est divisée en **régions** de taille comparable, une de plus que de
joueurs. Chaque région a un **chef-lieu**, un village neutre éloigné des
capitales de départ, dont elle prend le nom : c'est aussi un **évêché**. Un
territoire appartient à une seule région, qu'il soit en fief ou non.

- Les calamités et les cartes bonus touchent une région entière
  ([section 10](#rules-calamities)).
- Les évêques sont élus région par région ([section 9](#rules-church)).

![Les cinq régions de la carte et leurs chefs-lieux](/rules/fr/regions.webp)

*Calque des frontières régionales, qui trace les limites des régions et nomme chacune au bord de la carte. Le nom d'un chef-lieu est écrit en couleur : Montpierre (`MPI`), Mont-Rouge (`MRB`), Bléfort (`BFL`), Prégrand (`PGR`) et Montperdu (`MPD`). La région de Montpierre compte trois villages, Châteaubois (`CBO`), Sylveverte (`SVT`) et son chef-lieu Montpierre, ainsi que le château de Préchamp (`PCH`).*

<a id="rules-infrastructures"></a>

### Les infrastructures

Une case porte au plus une infrastructure :

| Icône | Infrastructure |
|---|---|
| <img src="/rules/icons/castle.webp" width="44" alt=""> | **Château** : il défend (+{{castle_defense_bonus}}) et sert de point de ravitaillement. Le château de la capitale d'un fief devient une **cité**. |
| <img src="/rules/icons/castle-capital.webp" width="44" alt=""> | **Capitale** : le château de départ d'un joueur, surmonté d'une couronne. |
| <img src="/rules/icons/castle-ruin.webp" width="44" alt=""> | **Château en ruine** : il ne défend plus et ne peut plus être pillé. |
| <img src="/rules/icons/village.webp" width="44" alt=""> <img src="/rules/icons/village-3.webp" width="44" alt=""> | **Village** : niveau de 1 à {{village_max_level}} (le chiffre), il produit {{village_production}} R par niveau. |
| <img src="/rules/icons/village-ruin.webp" width="44" alt=""> | **Village en ruine** (niveau 0) : il ne produit rien. |
| <img src="/rules/icons/village-fortified.webp" width="44" alt=""> | **Village fortifié** : il défend comme un château. |
| <img src="/rules/icons/mill.webp" width="44" alt=""> <img src="/rules/icons/mill-3.webp" width="44" alt=""> | **Moulin** : niveau de 1 à 3 (le chiffre), il produit `N` R par saison d'action. |
| <img src="/rules/icons/depot.webp" width="44" alt=""> | **Dépôt de vivres** : point de ravitaillement qui étend la grille. |

Un château, un village fortifié et un dépôt de vivres ne fonctionnent que s'ils
sont **actifs** : membres d'un fief, capitale d'un joueur, ou tenus par une
armée. Sinon ils sont **inertes**. Une **ruine** ne produit rien. Les
infrastructures se bâtissent en hiver ([section 5](#rules-winter)) et se pillent
([section 4](#rules-pillage)).

<a id="rules-houses"></a>

### Les joueurs et leurs maisons

Chaque joueur dirige une **maison**, reconnaissable à sa couleur et à son
blason, et qui porte un nom de famille (section 13).

**Mise en place.** Chaque maison démarre avec :

- une **capitale** : un château sur un territoire non montagneux, avec
  {{starting_resources}} R de stock et une armée de {{starting_troops}}
  troupes ;
- {{starting_nobles}} nobles libres ;
- {{starting_outposts}} avant-postes d'une troupe sur des territoires voisins.

![Fiefs et occupations de quatre maisons, avec le calque des couleurs de joueur](/rules/fr/houses.webp)

*Calque des couleurs de joueur. Un aplat marque un territoire contrôlé : les fiefs de Préchamp (violet : `PCH`, `PRA`, `CBO`) et de Moulinpré (vert : `MOU`, `MAR`, `RVN`), et les capitales de Bléclair (rouge) et d'Étangrond (bleu). Les hachures marquent l'occupation par une armée : Terrelongue et Vergers par les rouges, Joncvaux et Saulaie par les bleus, et Châteaubois, qui appartient au fief violet, par une armée bleue (hachures bleues sur fond violet).*

Une maison compte des **nobles**, qui donnent les ordres
([section 2](#rules-orders)), et des **armées** ([section 3](#rules-combat)),
dont le nombre de troupes est [plafonné](#rules-troop-cap).
Elle possède des fiefs ([section 7](#rules-fiefs)), garde des cartes en main
([section 10](#rules-bonus-cards)) et cumule un **score d'influence**
([section 11](#rules-victory)). Elle est **éliminée** quand elle n'a plus ni fief,
ni capitale, ni armée.

| Icône | Signification |
|---|---|
| <img src="/rules/icons/shield.webp" width="44" alt=""> | **Blason** de la maison : le territoire est contrôlé. |
| <img src="/rules/icons/shield-fief.webp" width="44" alt=""> | **Blason couronné** : capitale d'un fief, avec son trigramme. |
| <img src="/rules/icons/shield-grey.webp" width="44" alt=""> | **Blason grisé** : le territoire est occupé par l'armée d'un autre joueur. |
| <img src="/rules/icons/noble.webp" width="44" alt=""> | **Noble** libre, aux couleurs de la maison. |
| <img src="/rules/icons/noble-fief.webp" width="44" alt=""> | **Noble titulaire d'un fief** : couronne et surcotte aux armes de la maison. |
| <img src="/rules/icons/bishop.webp" width="44" alt=""> <img src="/rules/icons/cardinal.webp" width="44" alt=""> <img src="/rules/icons/pope.webp" width="44" alt=""> | **Évêque** (mitre et crosse), **cardinal** (chapeau et mozzetta écarlates) et **pape** (tiare). |
| <img src="/rules/icons/army.webp" width="44" alt=""> | **Armée** : une bannière indique son nombre de troupes. |

<a id="rules-hand"></a>

### Les cartes

Chaque maison garde des **cartes en main**, au plus {{special_orders.hand_limit}}
tous decks confondus. Elles viennent de deux decks communs à tous les joueurs :

- le **deck de nobles** : des nobles à recruter et des cartes de dignité
  ([section 6](#rules-noble-deck)) ;
- le **deck d'événements** : des cartes bonus que l'on joue pour son profit ou
  contre un rival, et des calamités qui frappent une région
  ([section 10](#rules-bonus-cards)).

**Piocher.** À la fin de chaque tour d'action, la main se complète d'elle-même :
on pioche jusqu'à {{special_orders.draw_orders_limit}} cartes, tant qu'il reste de la place. Ces
cartes viennent du deck d'événements ; une carte de noble ne se pioche qu'avec
l'ordre `T N` ([section 6](#rules-noble-deck)), qui compte alors pour l'une des
{{special_orders.draw_orders_limit}} cartes du tour. Les calamités étant mêlées aux cartes bonus, plus on
pioche dans le deck d'événements, plus on risque d'en rencontrer une
([section 10](#rules-calamities)).

**Donner une carte.** Une maison peut donner une carte de sa main à une autre avec
l'ordre spécial `G CARTE Pn` (`Pn` est l'identifiant de la maison, affiché à côté de
son nom). Chaque don coûte un **jeton d'ambassade** : chaque maison en a
{{special_orders.embassy_tokens_per_year}} au départ, en gagne
{{special_orders.embassy_tokens_per_year}} chaque hiver et n'en garde pas plus de
{{special_orders.embassy_token_cap}} ; le nombre de jetons de chaque maison est public.
Une maison donne et reçoit au plus une carte par tour. Le don se règle après la pioche,
et la carte ne se joue qu'au tour suivant. Le receveur n'a rien à accepter ; seules les deux
maisons concernées le savent.

**Au-dessus de la limite.** Un don peut porter une main au-delà de
{{special_orders.hand_limit}} cartes. Avant la pioche, les cartes en excès — après
les défausses et les cartes jouées — sont défaussées au hasard : jouez ou défaussez
vous-même l'excédent pour choisir ce que vous gardez.

![La main d'une maison dans la feuille d'ordres](/rules/fr/hand.webp)

*La main d'une maison (2 cartes sur {{special_orders.hand_limit}}), sous l'encadré des calamités à
venir. Les cartes de noble, de prétention et de bâtard se distinguent des cartes
bonus. Le « ? » de chaque carte ouvre la règle associée ; on les joue en les saisissant
avec les ordres spéciaux.*

> **À noter.** Les compteurs sous la main (**Nobles**, **Événements**) donnent la
> taille des decks. Un clic sur l'un d'eux déroule toutes les cartes qu'il contient,
> avec leur nombre d'exemplaires : ce contenu est public, seul l'ordre de la pioche
> est aléatoire.
>
> ![Le contenu du deck de nobles et celui du deck d'événements](/rules/fr/decks.webp)

### Les calamités

Une **calamité** est une carte du deck d'événements qui frappe une **région**
entière pour une saison : **peste**, **mauvais temps** ou **mauvaise récolte**
(effets en [section 10](#rules-calamities)). Elles sont annoncées avant de
frapper : la liste figure dans l'encadré « Calamités à venir » de la main, et
l'on peut agir avec ses cartes pour les détourner ou les annuler.

Le calque des calamités les montre sur la carte : les icônes de la calamité
survolent la région touchée.

![Une mauvaise récolte sur la région de Bléfort, avec le calque des régions et celui des calamités](/rules/fr/calamity.webp)

*Calques des régions et des calamités. La mauvaise récolte (`MR`) du printemps
frappe la région de Bléfort : des crânes de bétail couvrent ses territoires et
une pastille `MR` marque son chef-lieu.*

<a id="rules-seasons"></a>

### Une année en quatre saisons

Le nombre d'années d'une partie est fixé à sa création. Chaque année compte
quatre tours : **printemps, été, automne** (les saisons d'action) et **hiver**.

> **À noter.** Quand une élection est ouverte à l'hiver, un tour s'intercale
> avant l'hiver pour porter les nobles candidats (section 9).

**Une saison d'action**, c'est :

1. les joueurs donnent leurs ordres par l'intermédiaire de leurs nobles, jouent
   leurs cartes, puis **scellent** leurs ordres ([annexe C](#rules-sealing)) ;
2. manœuvres et combats sont résolus pour tout le monde en même temps, coups
   fourrés compris ;
3. le contrôle des territoires est mis à jour ;
4. les revenus et l'approvisionnement des armées sont calculés sur ces
   positions finales ;
5. le rapport de tour est disponible au début de la saison suivante.

**L'hiver** est une saison de gestion : pas de mouvement ni de combat. On y
investit, on fait divers achats, on tire des cartes, on marie ses nobles, et
c'est là que se tiennent les élections (évêques, pape, roi). Voir la
[section 5](#rules-winter).

<a id="rules-visibility"></a>**Ce qui est public, ce qui est secret.** La carte, les armées, les stocks, les
infrastructures et la position des nobles sont visibles par tous. Les
**intentions** de chacun restent secrètes : les autres ne voient que le
résultat. Mais certains jeux de pouvoir — otages, espions… — peuvent livrer à
d'autres ce que l'on croyait être le seul à savoir. Ce secret tient jusqu'à la
fin de la partie : la chronique du royaume, qui dresse le bilan à la fin,
révèle alors à tous les combats et les ordres de tous les tours (qui a
affronté qui, avec quelles forces, quel noble menait quelle armée). Pendant la
partie, la chronique ne contient que ce qui est public et les combats auxquels
vous avez pris part.

> [L'annexe D](#rules-worked-example) déroule un tour complet sur un exemple.

---

<a id="rules-orders"></a>

## 2. Commander : nobles et chaînes

<a id="rules-chain"></a>

### La chaîne d'ordres

Chaque saison d'action (printemps, été, automne), chaque noble libre ou otage
peut envoyer des ordres à **une armée** de son joueur, même éloignée. Ces
ordres forment une **chaîne**, ou feuille d'ordres, écrite à l'avance : une
ligne par ordre, sous la forme `POSITION SYMBOLE [cibles]` (où est l'armée,
ce qu'elle fait, vers où).

![Deux chaînes en saisie, une attaque et une manœuvre, et leurs tracés sur la carte](/rules/fr/chain.webp)

*Deux chaînes en saisie : une attaque (une file d'épées vers l'armée attaquée) et une manœuvre (une série d'empreintes), tracées sur la carte.*

L'armée applique **une ligne par saison**, dans l'ordre. Chaque ligne part de
la position où l'armée doit se trouver à ce moment-là. Dès qu'une ligne
devient invalide (l'armée n'est pas à la position attendue), la chaîne est
abandonnée et l'armée reste sur place, « Sans Ordre ».

> **Exemple.** Une armée en ROS reçoit cette chaîne :
>
> ```orders
> ROS A BOI   # ROS attaque BOI
> BOI A ATL   # puis BOI attaque ATL
> P ATL       # puis pille ATL
> ```
>
> | Saison | Exécution réussie | Exécution interrompue |
> |---|---|---|
> | Printemps | `ROS A BOI` : l'armée attaque BOI, une case vide, et s'y installe. | `ROS A BOI` : <span style="color:#b3261e">l'attaque échoue</span> (défenseur trop fort, égalité), ou l'armée est délogée. Elle n'est pas en BOI. |
> | Été | `BOI A ATL` : elle attaque ATL et y entre. | <span style="color:#b3261e">`BOI A ATL` : invalide, l'armée n'est pas en BOI. La chaîne est abandonnée.</span> |
> | Automne | `P ATL` : elle pille ATL. | *Sans ordre : l'armée reste sur place.* |

<a id="rules-chain-replace"></a>**Remplacer une chaîne.** Une nouvelle chaîne reçue par une armée remplace
aussitôt la précédente. Chaque noble n'émet qu'une chaîne par saison. Si deux
chaînes visent la même armée la même saison, les deux sont refusées et l'armée
garde son ancienne chaîne.

<a id="rules-loops"></a>**Boucles.** Une ligne entre parenthèses, `(…)`, est retentée chaque saison
au lieu de casser la chaîne, jusqu'à ce que la boucle prenne fin ; la chaîne
passe alors à l'ordre suivant. La fin dépend de l'ordre (dernière colonne du
tableau ci-dessous).

```orders
(ROS A BOI)   # retente BOI chaque saison jusqu'à réussir
BOI A ATL     # puis attaque ATL
```

Si l'attaque échoue au printemps puis à l'été, elle est retentée ; elle
réussit à l'automne, et `BOI A ATL` est joué au printemps suivant.

<a id="rules-orders-table"></a>

### Les ordres

| Ordre | Effet | Fin de la boucle `(…)` |
|---|---|---|
| `XXX A YYY`<br>`XXX A YYY n` | **Attaque.** Entre sur `YYY`, de l'autre côté d'une [frontière simple](#rules-borders), en combattant si besoin. Une armée qui attaque ne reçoit aucun soutien défensif, même si son attaque échoue. Avec un noble libre à la tête de l'armée, `n` troupes peuvent être [sacrifiées](#rules-sacrifice) pour renforcer l'attaque. | À la première réussite. |
| <a id="rules-support"></a>`XXX S YYY` | **Soutien défensif.** Renforce l'armée qui reste sur `YYY`, à condition qu'elle n'attaque pas, quel que soit son joueur. <a id="rules-support-cut"></a>Annulé si `XXX` subit une attaque d'un autre joueur (même ratée, sauf depuis `YYY`), est délogée ou affamée. | Quand l'armée soutenue quitte `YYY` (déplacée ou délogée). Un soutien annulé ne met pas fin à la boucle : il est retenté la saison suivante. |
| `XXX S YYY - ZZZ` | **Soutien offensif.** Renforce l'attaque de `YYY` vers `ZZZ`, quel que soit son joueur. `XXX` doit être adjacente à `ZZZ`. Annulé si `XXX` subit une attaque d'un autre joueur (sauf depuis `ZZZ`), est délogée ou affamée. | Quand l'attaque soutenue réussit, ou qu'il n'y a plus d'armée sur `YYY`. Un soutien annulé est retenté la saison suivante. |
| `XXX M DEST1 DEST2 …` | **Manœuvre.** Déplace pacifiquement l'armée, la répartit entre des destinations (`TER/N` : N troupes, `TER+` : toutes les troupes restantes, `TER` : une troupe) ou la garde sur place, sans combattre, par une frontière simple, un marais ou un lac. Les groupes partent en fin de tour ; la chaîne suit celui de la dernière destination ([détail en annexe C](#rules-maneuver)). | Quand tous ses groupes sont livrés. |
| `P XXX` | **Pillage.** Dégrade l'infrastructure de la case et rapporte {{pillage_bonus}} R. Sans infrastructure pillable, l'ordre est invalide. | Quand la case n'a plus d'infrastructure pillable. |
| `XXX T YYY N` | **Transfert.** Envoie `N` R pris sur le stock de la case de l'armée vers un château ou un village actif, un dépôt de vivres, ou une armée d'un autre propriétaire, à {{supply_range}} cases ou moins de la [grille de ravitaillement](#rules-supply-network) de l'émetteur. Exécuté après les combats et les manœuvres ; l'armée ne fait rien d'autre ce tour-là ([détail en annexe C](#rules-edge-cases)). | Quand le stock ne suffit plus (il envoie alors ce qui reste). |

Les détails (manœuvres, nobles, plafonds de transfert, cas limites) sont en
[annexe C](#rules-edge-cases).

---

<a id="rules-combat"></a>

## 3. Combattre

### Ce qui déclenche un combat

Une case ne porte jamais qu'une seule armée. Une armée qui **attaque** une case
voisine (par une frontière simple, voir « Les frontières ») occupée par une autre armée déclenche un combat ; vers une case libre,
elle ne fait qu'avancer.

Les armées des cases voisines de la case attaquée peuvent **soutenir** l'une
des deux : l'attaquant (soutien offensif) ou le défenseur (soutien défensif).
Leur force s'ajoute à celle de l'armée soutenue.

![Une attaque soutenue contre une défense soutenue, tracées sur la carte par trois maisons](/rules/fr/combat.webp)

> **Exemple.** Rouge ordonne `GFO A TPR` : l'armée de 2 troupes de
> Grangefort attaque Terrepierre, tenue par 2 troupes bleues. Rouge la soutient
> avec l'armée de 2 troupes de Bléfort (`BFL S GFO - TPR`) ; vert, un autre
> joueur, soutient la défense bleue avec l'armée de 2 troupes de Préal
> (`PRA S TPR`). Un noble accompagne chacune des armées de Grangefort, Bléfort
> et Préal ; Terrepierre n'en a pas. Chaque soutien vaut
> la taille de son armée, soit `+2` : le noble d'une armée soutenante n'ajoute rien.

![Deux attaques à égalité sur Terrepierre, tracées sur la carte](/rules/fr/combat-tie.webp)

> **Exemple (deux attaques à égalité).** Terrepierre est vide. Rouge ordonne `GFO A TPR` (1 troupe de
> Grangefort) avec le soutien `BFL S GFO - TPR` (1 troupe de Bléfort) :
> l'attaque pèse 1 + 1 = **2**. Bleu ordonne `VLP A TPR` (2 troupes de
> Vergerlong) : **2** aussi. Aucun noble n'est présent. Égalité : personne
> n'entre à Terrepierre, les armées restent sur place.


<a id="rules-borders"></a>

### Les frontières

Chaque frontière entre deux territoires a un type, visible sur la carte, qui
décide ce qui la traverse :

| Frontière | Attaque | Soutien | Manœuvre |
|---|---|---|---|
| Simple | oui | oui | oui |
| Marais | non | oui | oui |
| Lac | non | non | oui |
| Montagnes | non | non | non |

- **L'attaque** (`A`) ne passe que par une frontière simple.
- **Le soutien** passe aussi par un marais : c'est l'adjacence par défaut, qui
  vaut aussi pour la retraite, le ravitaillement, le recrutement d'une troupe,
  la protection contre la peste, les moulins et les fiefs (un fief ne s'étend ni
  à travers un lac ni à travers des montagnes).
- **La manœuvre** (`M`) est la seule à traverser un lac.
- Deux territoires qui ne se touchent que par un point sont reliés par un lac
  (seule la manœuvre le traverse : ils sont voisins pour elle, un raccourci) ou
  par des montagnes (rien ne passe). Une icône isolée marque ce point.

Dans la suite, « voisin » désigne un territoire joint par le soutien (frontière
simple ou marais) ; l'attaque et la manœuvre précisent leur propre voisinage.

<a id="rules-army-strength"></a>

### Qui l'emporte

La **force** d'une armée, en attaque comme en défense, est la somme de :

- sa taille en troupes ;
- **+{{noble_command_bonus}}** si un noble libre de la maison l'accompagne ;
- la taille de chaque armée qui la soutient (sans son bonus de noble : le noble d'une armée soutenante n'ajoute rien) ;
- en attaque seulement, les troupes [sacrifiées](#rules-sacrifice) ;
- en défense seulement, **+{{castle_defense_bonus}}** avec un château ou un
  village fortifié actif, **+{{city_defense_bonus}}** avec une cité (le
  château d'une capitale de fief).

<a id="rules-stalemate"></a>La plus forte l'emporte si elle est seule en tête. En cas d'égalité, **avantage
à la défense** : l'armée attaquante reste sur place. L'armée vaincue est
**délogée** : elle bat en retraite (voir ci-dessous) et l'attaquante entre sur
sa case.

> **Exemple (victoire de l'attaque).** À Grangefort, l'attaque pèse 2 troupes,
> plus 1 de noble, plus 2 de soutien : **5**. À Terrepierre, la défense pèse
> 2 troupes, plus 2 de soutien : **4**. L'attaque l'emporte : l'armée de
> Terrepierre est délogée et l'armée de Grangefort y entre.

> **Exemple (égalité).** Si le noble de Grangefort est absent, l'attaque
> ne pèse plus que 4, comme la défense : avantage à la
> défense, l'armée de Grangefort reste sur place.


- Plusieurs attaques à égalité sur une même case : aucune n'y entre.
- <a id="rules-head-on"></a>Deux armées qui s'attaquent mutuellement : la plus forte déloge l'autre.
- Des attaques en cercle (A→B, B→C, C→A) réussissent toutes si rien ne s'y
  oppose.
- Attaquer sa propre armée est un combat comme un autre.
- Une armée qui entre sur une case l'**occupe** : voir [Contrôle et
  occupation](#rules-control).

<a id="rules-sacrifice"></a>

### Sacrifier des troupes

Une armée commandée par un noble libre peut **parier** `n` troupes de plus sur
son attaque (`GFO A TPR 2`), au plus la taille de l'armée.

- La mise s'ajoute à la force de l'attaque, mais pas à celle de ses soutiens.
- Si l'attaque échoue (égalité comprise), les `n` troupes sont perdues.
- Si elle l'emporte, on ne perd que les troupes qu'il fallait pour vaincre, au
  plus `n` : aucune si l'attaque l'aurait emporté sans la mise.
- Une armée réduite à zéro troupe disparaît. Son noble est capturé par l'armée
  attaquée si elle tient sa case et porte un noble ; sinon il meurt.

> **Exemple.** Sans le soutien de Bléfort, l'attaque de Grangefort ne pèse que
> 2 troupes + 1 de noble = 3, contre 4. Avec `GFO A TPR 1`, elle pèse 4, à
> égalité avec la défense : elle échoue et la troupe sacrifiée est perdue.
> Avec `GFO A TPR 2`, elle pèse 5 et l'emporte, mais elle perd les 2 troupes
> sacrifiées, car il les lui fallait : l'armée disparaît.

<a id="rules-retreat"></a>

### Battre en retraite

Une armée **délogée**, chassée de sa case par une attaque victorieuse, recule
en entier vers une case voisine. Une attaque qui échoue ne bouge pas. Le choix
du territoire de retraite suit la logique suivante :

1. une case vide contrôlée par le joueur (membre de l'un de ses fiefs, ou sa
   capitale), même si elle est attaquée ce tour ;
2. une autre case vide, sans château actif, non attaquée ce tour ;
3. une armée voisine du même joueur, qui absorbe l'armée délogée. On choisit
   d'abord parmi les armées non affamées, puis la plus petite. La taille des armées 
   s'aditionne, moins une troupe qui se perds dans la fusion.

Sans destination possible, l'armée est **détruite**. Les départages sont en
[annexe C](#rules-retreats).

> **À noter.** Tous les combats du tour sont résolus en même temps, retraites
> comprises. Deux armées délogées dont la seule issue est la même case vide sont
> donc détruites si elles appartiennent à des joueurs différents.

### Les nobles et les armées

Un noble accompagne toujours une armée, qui lui sert d'escorte et qu'il suit
dans tous ses mouvements. Un noble libre apporte à l'armée qui l'accompagne :

- **+{{noble_command_bonus}}** de force ;
- la possibilité de [sacrifier des troupes](#rules-sacrifice) à l'attaque ;
- la possibilité de conquérir la capitale d'un fief (voir
  [« Les fiefs »](#rules-fiefs)).

Ces avantages ne se cumulent pas : plusieurs nobles sur une même armée ne les
donnent qu'une fois. Certains nobles en offrent d'autres par leurs dignités
(voir [« Les dignités »](#rules-dignities)). Les nobles ne comptent ni dans les
pertes ni dans le ravitaillement.

Quand une armée est **détruite**, ses nobles sont capturés et deviennent les
otages de l'armée d'un autre joueur qui tient la case ; sinon, ils meurent.

Un noble peut envoyer des ordres à n'importe quelle armée de son joueur
(section 2), mais seul celui qui l'accompagne lui donne le bonus.

---

## 4. Nourrir ses armées

<a id="rules-army-cost"></a>

### Le coût d'une armée

Le ravitaillement est calculé **à la fin de chaque saison d'action**, jamais
en hiver. Une troupe seule demande une ration, et chaque troupe supplémentaire
double le besoin :

| Taille | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

### D'où vient la nourriture

<a id="rules-supply-network"></a>

1. **Le terrain de la case** nourrit l'armée qui s'y trouve : plaine
   {{ration_terrain.plain}}, forêt {{ration_terrain.forest}}, colline
   {{ration_terrain.hill}}, montagne {{ration_terrain.mountain}}, marécage
   {{ration_terrain.swamp}}.
2. **Le reste vient de la grille de ravitaillement.** Elle relie les points de
   ravitaillement d'un joueur (châteaux et villages actifs, dépôts de vivres,
   capitale hors fief) distants d'au plus **{{supply_range}} cases**. Une armée
   située à **{{supply_range}} cases** ou moins de l'un d'eux puise dans **tous
   les stocks de la grille**, du plus proche au plus lointain. Une armée
   adverse ou neutre coupe la liaison et arrête la portée ; un point occupé par
   l'ennemi sort de la grille, alors qu'un château, un village ou un dépôt
   qu'une armée occupe en terre ennemie rejoint celle de son occupant. Une armée
   mange d'abord le stock de la case qu'elle occupe.

![Un fief dont la grille est coupée par une armée ennemie : une armée est ravitaillée, l'autre s'affame](/rules/fr/territory.webp)

*Calques « Grille » et « Lignes de ravitaillement ». Le fief rouge (BLA, FGR,
SVT) a 12 R en stock à Sylveverte, de quoi nourrir l'armée de Vergers. Mais une
armée bleue à Fougères coupe la grille (lien interrompu, avec une barre à chaque
bout) : ces stocks sont hors de portée. Le château de Bléclair nourrit seul
l'armée de Terrelongue (points pleins, `2/2`), mais pas celle de Vergers (points
creux, pastille rouge au pain barré : 6 rations sur 14).*

Un trait épais de la couleur d'une maison relie deux points de sa grille. Le
résumé du trésor affiche le risque de famine prévu. C'est une estimation : elle
rejoue le ravitaillement de fin de tour avec les ordres tels qu'ils sont
rédigés, en tenant compte de la calamité annoncée et des cartes bonus déjà
écrites, mais ne prévoit ni les cartes à venir ni un transfert ou une manœuvre
de dernière minute. Elle n'est jamais affichée en hiver.

<a id="rules-income"></a>

### Revenus et production

- **Rente seigneuriale** (territoires de fief) :
  - Chaque saison d'action, un territoire de fief rapporte
    {{seigneurial_rent}} R, +1 R avec un village, +1 R pour la capitale du fief.
  - Elle est versée directement sur la capitale du fief : on ne peut pas
    l'intercepter.
  - Un territoire occupé par l'ennemi ne verse rien ; si la capitale du fief
    est occupée, la rente de tout le fief est perdue.
  - La [taxe seigneuriale](#rules-bonus-cards) la double pour un fief.
  - Une carte [Récolte abondante](#rules-bonus-cards) double les revenus des
    territoires du fief sur la région concernée.
  - La calamité [Mauvaise récolte](#rules-calamities) supprime les revenus des
    territoires du fief sur la région concernée.
- **Revenu d'occupation** (territoires occupés) :
  - Un territoire occupé par une armée rapporte {{seigneurial_rent}} R (+1 R
    avec un village) à la capitale de son occupant, si un noble de celui-ci est
    présent sur la case.
  - Il vaut aussi pour un territoire de fief adverse ou une capitale ennemie,
    mais ne s'ajoute pas à la rente d'un fief du même joueur.
  - La capitale d'un joueur hors fief rapporte sans noble tant qu'aucune armée
    ennemie ne l'occupe.
  - Il est doublé par la [Récolte abondante](#rules-bonus-cards) et supprimé par
    la [Mauvaise récolte](#rules-calamities), mais la taxe ne le double pas.
- **Production** (villages et moulins) :
  - Chacun produit chaque saison d'action dans son propre stock, sans rejoindre
    aucune capitale. La production est doublée par le [Beau temps](#rules-bonus-cards)
    et supprimée par le [Mauvais temps](#rules-calamities).
  - Les stocks ne bougent que pour nourrir une armée : par un transfert (`T`)
    ou en hiver.
  - Une armée qui occupe un territoire peut consommer ou expédier le stock qui
    s'y trouve, quel qu'en soit le propriétaire, qui n'y a pas accès.
  - **Village** : niveau de 0 (ruine) à {{village_max_level}}, il produit
    {{village_production}} R par niveau.
  - **Moulin** de niveau `N` : il produit `N` R, versés au village ou
    château le plus proche (à distance égale, le village ; hors ruines, à moins
    de {{supply_range}} cases, de même allégeance : au même joueur, ou neutre
    pour un moulin neutre), sinon gardés sur place. La dîme les détourne.

<a id="rules-famine"></a>

### La famine

Une armée qui manque de rations est **affamée** jusqu'au ravitaillement
suivant. Sa **valeur ravitaillée** `s` est la plus grande taille qu'elle
aurait pu nourrir. Une armée affamée :

- se défend à la force `s − 1`, sans bonus de noble ;
- **ne peut ni attaquer, ni soutenir, ni transférer** (elle peut recevoir un
  transfert) ;
- peut être visée par une carte Révolte (section 10).

Si elle a encore faim au ravitaillement suivant, elle pille d'abord
l'infrastructure de sa case. Si ce n'est pas assez, elle **perd des troupes**
jusqu'à revenir à `s`. À `s = 0`, elle disparaît et ses nobles meurent avec
elle.

> **Bon à savoir.** On a toujours une saison complète pour réagir :
> rapprocher l'armée d'une source, la diviser, ou lui envoyer des vivres. Les
> groupes nés d'une manœuvre restent affamés jusqu'au ravitaillement
> suivant, mais chacun, plus petit, se nourrit plus facilement.

<a id="rules-pillage"></a>

### Infrastructures et pillage

Une case porte une seule infrastructure, active ou inerte (voir
[Les infrastructures](#rules-infrastructures)).

| Infrastructure | Rôle | Si elle est pillée |
|---|---|---|
| Château | Défense +{{castle_defense_bonus}}, source, reçoit la rente de son fief s'il en est la capitale | Il tombe en ruine |
| Village | Produit {{village_production}} R par niveau dans son stock, +1 R à la rente de son territoire | Il perd 1 niveau (0 = ruine) |
| Village fortifié | Comme un village, plus la défense d'un château | Sa muraille tombe |
| Moulin | `N` R par saison | Il perd 1 niveau, et disparaît au niveau 1 |
| Dépôt de vivres | Case de la grille, paie les investissements d'hiver, rapatrie son surplus vers la capitale et reçoit une ressource à la répartition d'hiver | Il disparaît |

Une ruine ne peut pas être pillée et ne produit rien. Le stock d'une
infrastructure pillée s'ajoute au butin du pilleur.

---

<a id="rules-winter"></a>

## 5. L'hiver : bâtir et investir

<a id="rules-winter-sheet"></a>

### Les ordres d'hiver

L'hiver, chaque joueur remplit une feuille d'ordres directs, sans chaîne.
L'interface propose des aides pour la plupart des ordres, mais on peut aussi les
écrire à la main. Les principaux investissements (la liste complète est en
[annexe B](#rules-winter-orders)) :

| Ordre | Description | Coût |
|---|---|---|
| `R T XXX` | **Recruter une troupe.** | {{costs.troop}} R |
| `D T XXX` | **Licencier une troupe.** | gratuit |
| `C M XXX` | **Moulin.** Construit ou améliore un moulin. | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| `C C XXX` | **Château.** Construit un château, ou fortifie un village. | {{costs.castle}} R |
| `C D XXX` | **Dépôt de vivres.** | {{costs.supply_depot}} R |
| `T F NNN XXX YYY ZZZ…` | **Fonder un fief**, ou le **scinder** sur des territoires d'un de ses fiefs. | {{costs.fief_per_territory}} R par territoire (scission : {{costs.split_per_territory}} R par territoire détaché) |
| `T X NNN XXX YYY` | **Annexer** un territoire à un fief. | {{costs.annex_per_territory}} R |
| `T R NNN XXX` | **Monter un fief d'un rang.** | {{costs.rank_per_territory}} R par territoire |
| `T C HHH` | **Renoncer** à une prétention. | gratuit |
| `T D NNN XXX` | **Renoncer** à un titre exilé ou usurpé. | gratuit |
| `E C XXX` | **Désigner sa capitale.** | gratuit |
| `G XXX YYY N` | **Donner** des R à un autre joueur. | gratuit |

- **Le paiement** se prend sur le stock de la case visée, puis sur les stocks de
  la grille de ravitaillement qui atteint la cible (châteaux, villages et dépôts
  de vivres), du plus proche au plus lointain ; la dernière ressource d'un
  village, d'un château ou d'un dépôt n'est prise qu'en dernier recours. Si le total ne suffit pas, ou si la cible est hors de
  toute grille du joueur, l'ordre est refusé sans rien prélever.
- **On ne bâtit que chez soi** : le territoire doit être contrôlé ou occupé par le joueur
  et non occupé par l'ennemi.
- **Les dons passent en premier.** Les R donnés n'arrivent qu'une fois tous les
  dons payés : ils financent les dépenses de leur destinataire, mais ne peuvent
  pas être redonnés le même hiver.

![Quatre ordres d'hiver et leurs dépenses sur la carte](/rules/fr/winter.webp)

*Calque des ordres d'hiver : deux recrutements (`R T BLA`, `R T TLP`), un moulin
(`C M VER`) et un dépôt de vivres (`C D TLP`). Les étiquettes `-X (Y)` sur le
stock de Bléclair indiquent ce que la ligne `Y` y prélève (`X` R). La feuille
totalise la dépense, 8 R sur 40, et ce qu'il restera en stock. Avec plusieurs
grilles de ravitaillement, le total disponible est donné par grille : une
grille ne paie que les lignes qui la concernent.*

<a id="rules-troop-cap"></a>

### Plafond de troupes et démobilisation

Le nombre de troupes qu'une maison peut entretenir est plafonné. Le plafond est
la somme de :

- {{troop_cap.per_noble}} troupes par noble de la maison (les otages comptent
  pour leur maison, les nobles au cachot pour personne) ;
- {{troop_cap.per_territory}} troupes par territoire de ses fiefs ou de sa
  capitale, occupé ou non ;
- un bonus par fief selon son rang : {{troop_cap.fief_rank.barony}} pour une
  baronnie, {{troop_cap.fief_rank.county}} pour un comté,
  {{troop_cap.fief_rank.marquisate}} pour un marquisat,
  {{troop_cap.fief_rank.duchy}} pour un duché ;
- la garde du roi ({{troop_cap.king_guard}}), de la reine
  ({{troop_cap.queen_guard}}) et du pape ({{troop_cap.papal_guard}}), quand la
  maison les possède et qu'ils ne sont pas au cachot (une régente cumule la garde
  de la reine et celle du roi).

Une troupe au-delà du plafond ne se recrute pas. Celles qui le dépassent au
début de l'hiver disparaissent à la fin, sauf si la maison relève le plafond ou
licencie elle-même (`D T XXX`). Sous le compteur de la feuille d'hiver, un bloc
repliable détaille le calcul du plafond et la liste ordonnée des armées qui
disparaîtraient.

![La feuille d'hiver et la carte face à un plafond de troupes dépassé](/rules/fr/troop-cap.webp)

*La feuille d'hiver affiche `troupes/plafond` : ici 15/10, avec un licenciement
déjà écrit (`D T VER`, pastille « −1 » sur Vergers), donc 5 troupes
disparaîtraient encore à la fin de l'hiver. La pastille « −n » d'une armée
(« −4 » à Vergers, « −1 » à Terrelongue) montre ce qui serait démobilisé : les
armées sans noble d'abord, les plus éloignées de la grille de ravitaillement en
premier. Une armée commandée par un noble garde toujours une troupe.*

### Les élections

L'hiver sert aussi à voter dans les élections lorsque des candidats se sont
déclarés : voir la [section 9](#rules-church).

<a id="rules-winter-resolution"></a>

### La résolution de l'hiver

Les ordres d'hiver se résolvent par étapes, dans un ordre fixe : sanctions du
pape, ordres royaux, gestion, enquêtes et procès déposés, dissolutions,
mariages, élections, investiture, fin d'hiver, puis les jugements et les
assassinats. Le détail est en [annexe B](#rules-winter-orders).

<a id="rules-winter-stocks"></a>

### La conservation des stocks

La fin d'hiver réduit les stocks en trois temps :

1. **Rapatriement.** Chaque village, chaque château hors capitale et chaque
   dépôt garde 1 R ;
   le reste rejoint la capitale de son fief (ou la capitale de la maison hors
   fief) s'il est relié par la grille. Un point que la grille ne relie pas à sa
   capitale, et un village en ruine, gardent leur stock.
2. **Répartition.** Le stock de la capitale est distribué, 1 R à la fois, aux
   châteaux, villages et dépôts vides de la grille, du plus proche au plus
   éloigné, jusqu'à ce que chacun garde une ressource ou que la capitale n'ait
   plus que 1 R.
3. **Conservation.** Chaque château, village, moulin et dépôt ne garde que son
   stock divisé par {{winter_stock_divisor}}, arrondi au supérieur (5 R
   deviennent 3 R). Ce qui est perdu nourrit la [prospérité](#rules-prosperity).

Un territoire occupé par l'ennemi ne reçoit ni ne rapatrie rien, pas plus qu'un
point de ravitaillement hors de la grille de la capitale.

<a id="rules-prosperity"></a>

### La prospérité

Chaque tranche de {{prosperity_loss_threshold}} R perdue pendant l'hiver, sur
toute la carte, fait naître ou grandir un village près de là où le stock a été
perdu.

---

## 6. Nobles, mariages et dignités

<a id="rules-noble-deck"></a>

### Le deck de nobles

Les nobles se piochent dans un **deck commun** à tous les joueurs, qui mêle
des cartes de noble (un prénom, un sexe) et des cartes de dignité (voir
[Les cartes](#rules-hand)).

| Ordre | Description | Coût |
|---|---|---|
| `T N` | **Piocher** une carte de noble, une fois par tour, tant que la main n'est pas pleine. | gratuit |
| `R N CCC XXX` | **Recruter** le noble de la carte `CCC` sur `XXX`, un château ou un village du joueur où se trouve l'une de ses armées. Il donne des ordres dès la saison suivante. Il arrive avec l'armée : si elle reçoit un ordre de déplacement (manœuvre comprise) la même saison, il la suit, selon ses marqueurs de noble s'il en a, sinon jusqu'au dernier territoire de la manœuvre. | gratuit |
| `R N CCC XXX EON` | **Recruter une dame sous identité masculine**, en jouant en même temps la carte D'Éon : `CCC` doit être une dame (voir [Les dignités](#rules-dignities)). | gratuit |
| `D C CCC` | **Défausser** une carte de la main. | gratuit |

Un joueur possède au plus {{noble_limit}} nobles vivants ; chaque bâtard relève
ce plafond de 1, jusqu'à {{noble_limit_max}}.

Les cartes de noble (`R N`), de prétention (`C N`) et de dignité (`D N`) se
jouent en toute saison : au printemps, en été et en automne, on les écrit dans
la zone des ordres spéciaux ; en hiver, sur la feuille d'hiver. Elles prennent
effet au début du tour, avant les mouvements.

<a id="rules-hostages"></a>

### Otages et prisonniers

Un noble capturé est détenu par le joueur dont l'armée l'a pris, soit comme
**otage**, soit au **donjon**. Le geôlier choisit, et peut changer d'avis chaque hiver.

- Un **otage** peut toujours émettre une chaîne pour son joueur, mais son
  geôlier la lit.
- Au **donjon**, rien n'est commandé : les dignités et les titres religieux du
  prisonnier sont suspendus.

Un noble capturé devient otage par défaut ; seul le **bâtard** va directement au
donjon.

Ces ordres d'hiver gèrent les prisonniers, et un noble libre peut aussi être
confié à un autre joueur :

| Ordre | Description | Coût |
|---|---|---|
| `O N NNN` | **Otage** : place le prisonnier `NNN` en otage. | gratuit |
| `P N NNN` | **Donjon** : place le prisonnier `NNN` au donjon. | gratuit |
| `H N NNN XXX [O\|P]` | **Remettre** le noble `NNN` à l'armée d'un autre joueur présente sur `XXX`, sans que celui-ci ait à l'accepter. Un prisonnier garde son statut, et est libéré si l'armée est celle de son propriétaire : c'est ainsi qu'on le rend. L'un de ses nobles libres devient otage de cet autre joueur, un gage utile pour négocier, un mariage par exemple. L'option `O` ou `P` impose le statut otage ou donjon ; sans elle, le statut est conservé. | gratuit |

<a id="rules-marriages"></a>

### Mariages et alliances

Deux nobles libres et célibataires, de sexe différent et de deux joueurs
différents, se marient l'hiver si **chaque joueur** écrit l'ordre réciproque. Sans
réciproque, le mariage est refusé.

| Ordre | Description | Coût |
|---|---|---|
| `M N NNN MMM` | **Marier** son noble `NNN` au noble `MMM` d'un autre joueur. Il faut que l'autre joueur écrive `M N MMM NNN` le même hiver. | gratuit |

Un évêque, un cardinal ou le pape ne peut pas se marier tant qu'il garde son
titre. Les mariages se concluent avant les élections : un homme à la fois
fiancé (ordre réciproque) et candidat est marié d'abord, sa candidature est
écartée et les voix qui le soutenaient sont perdues.

Chaque mariage a un **poids** : celui de l'époux le plus faible, plus
{{alliance.density_bonus}} pour chaque autre mariage entre les deux mêmes
maisons. Le poids d'un noble additionne :

- son **rang de succession** dans sa maison : {{alliance.succession_rank.first}}
  pour le premier, {{alliance.succession_rank.second}} pour le deuxième,
  {{alliance.succession_rank.other}} pour les suivants ;
- le rang de son **plus haut titre** : baron {{alliance.title_rank.barony}},
  comte {{alliance.title_rank.county}}, marquis {{alliance.title_rank.marquisate}},
  duc {{alliance.title_rank.duchy}}, roi {{alliance.crown_rank}}.

Les mariages se classent par poids, le plus ancien d'abord à égalité :

- **Le mariage de tête** est le mieux classé pour ses deux maisons. Il sert à
  **gagner ensemble** : il forme une **alliance complète**, dont les deux scores
  s'additionnent pour une **victoire commune**. Aucune des deux maisons ne peut
  gagner seule.
- **Les autres mariages** sont des **mariages d'influence**. Entre alliés, ils
  **renforcent l'alliance** : chaque mariage de plus entre les deux mêmes
  maisons ajoute {{alliance.density_bonus}} au poids, si bien qu'un mariage avec
  une autre famille a moins de chances de prendre la place du mariage de tête.
  Avec une autre maison, ils **rapportent des points** : chaque maison gagne
  autant de points que les titres détenus par le conjoint de l'autre maison
  (1 par fief dont il est titulaire, +1 s'il est roi).
- Le mariage d'un bâtard rapporte des points comme tout mariage d'influence, mais ne devient jamais un mariage de tête.

> **Exemple.** La maison bleue et la maison rouge sont unies par deux mariages :
> Comte Baudouin (3<sup>e</sup> de sa maison) avec Comtesse Alix (5<sup>e</sup>), et Baron
> Bertrand (4<sup>e</sup>) avec Baronne Aliénor (6<sup>e</sup>).
>
> - Baudouin et Alix pèsent chacun {{alliance.succession_rank.other}} +
>   {{alliance.title_rank.county}} (rang de succession + comté) =
>   {{alliance.weight_county}}. Le couple pèse {{alliance.weight_county}} +
>   {{alliance.density_bonus}} (l'autre mariage) = **{{alliance.weight_head}}**.
> - Bertrand et Aliénor pèsent chacun {{alliance.succession_rank.other}} +
>   {{alliance.title_rank.barony}} (rang de succession + baronnie) =
>   {{alliance.weight_barony}}. Le couple pèse {{alliance.weight_barony}} +
>   {{alliance.density_bonus}} = **{{alliance.weight_second}}**.
>
> Le premier mariage est le mariage de tête des deux maisons ; le second est un
> mariage d'influence. C'est l'époux le plus faible qui compte : sans titre,
> Alix ne pèserait que {{alliance.succession_rank.other}}, le premier mariage
> {{alliance.weight_untitled}} et le second deviendrait le mariage de tête.
>
> ![Deux mariages entre la maison bleue et la maison rouge, avec des titres simulés](/rules/fr/marriages.webp)
>
> *Simulation dans la vue « Lignée et alliances » : le mariage de tête porte
> l'ornement doré, l'autre un simple cercle. Les titres (comtés et baronnies)
> sont fondés en hypothèse.*

La vue **Lignée et alliances** montre les familles, les mariages, les
prétentions, et propose un simulateur de victoire.

<a id="rules-claims"></a>

### Prétentions (Claims)

Un noble recruté pendant un mariage entre l'un des nobles d'un joueur et un noble
fieffé ou roi d'un autre joueur peut réclamer les titres de ce dernier, avec une
carte de prétention (`CLM`). À la mort du noble visé, ses fiefs passent au
premier héritier vivant, du Claim le plus ancien au plus récent. Un Claim est
public.

- Si la capitale du fief porte, à ce moment, une armée avec un noble
  libre (garnison de l'ancien propriétaire comprise), ce noble usurpe le fief et
  l'héritier reçoit le titre **exilé** ; sinon l'héritier devient titulaire.

| Ordre | Description | Coût |
|---|---|---|
| `C N HHH CCC` | **Réclamer** les titres du noble `CCC` d'un autre joueur pour l'héritier `HHH`, avec une carte `CLM`. | gratuit |
| `T C HHH` | **Renoncer** au Claim de l'héritier `HHH` : la carte retourne à la défausse. | gratuit |

Détails en [annexe C](#rules-claims-details).

<a id="rules-dignities"></a>

### Les dignités

Une carte de dignité se joue sur n'importe quel noble, le sien ou celui d'un
autre joueur ; la carte D'Éon fait exception : elle se joue avec la carte de
noble de la dame, au recrutement. Une dignité ne rapporte aucun point
d'influence : elle vaut par ses effets, de deux sortes :

- **les effets permanents** : un bonus, une protection ou une information qui
  tient tant que la dignité est portée (D'Arc, Châtelaine, Abbesse, Herboriste,
  D'Éon, Correspondante, Espionne, Empoisonneuse) ;
- **les ordres spéciaux** : un rituel par noble et par hiver (Astrologue,
  Sorcière, Enchanteresse).

| Ordre | Description | Coût |
|---|---|---|
| `D N NNN CCC` | **Conférer** la dignité de la carte `CCC` au noble `NNN` (`ABB` précise en plus une région). | gratuit |
| `R N CCC XXX EON` | **Recruter** la dame de la carte `CCC` sous identité masculine, avec la dignité D'Éon (même ordre que le recrutement, voir [Le deck de nobles](#rules-noble-deck)). | gratuit |
| `D A NNN CAL` · `D S NNN CAL` · `D E NNN CAL` | **Rituel** de l'Astrologue (raye une calamité annoncée), de la Sorcière (l'oriente vers sa région) ou de l'Enchanteresse (l'écarte de sa région) ; `CAL` est le type de la calamité. Un rituel par noble et par hiver. | gratuit |

- **Le bâtard** (`BAS`) se joue sur tout noble. Il relève le plafond de
  nobles, ferme la ligne de succession, ne peut pas être roi, et son mariage
  n'est pas une alliance.
- **Les dignités de dame** ne se jouent que sur une dame, qui en porte au plus
  une visible et une cachée. Une dignité **bloquée** interdit le mariage ; une
  dignité **libre** le permet.
- **Dignités visibles** (connues de tous) : D'Arc, Châtelaine, Abbesse,
  Herboriste, Astrologue.
- **Dignités cachées** (connues de leur seul joueur) : D'Éon, Correspondante,
  Espionne, Empoisonneuse, Sorcière, Enchanteresse. Une dignité cachée ne se
  joue que sur une dame de son propre joueur.

| Dignité | Code | Mariage | Effet |
|---|---|---|---|
| D'Arc | `ARC` | Bloquée | +1 de force à l'armée qu'elle commande, en attaque ou en défense (pas en soutien). |
| Châtelaine | `CTL` | Libre | Dans un château, après chaque résolution, révèle la chaîne en cours de chaque armée sur les fiefs du propriétaire du château ; la chaîne reste connue et est rafraîchie chaque tour jusqu'à ce qu'elle soit obsolète ; une chaîne qui se termine pendant la résolution est connue pour ce tour. |
| Abbesse | `ABB` | Bloquée | Liée à une région (son évêché), choisie à la pose : à la résolution du tour, si elle se trouve sur un territoire de cette région, elle connaît toutes les chaînes dont la première armée y est stationnée, même si elles se poursuivent ailleurs. Hors de sa région, elle ne voit rien. Son évêché est affiché dans l'onglet « Royaume ». |
| Herboriste | `HRB` | Bloquée | Protège de la peste sa case et ses voisines ; son armée mange 2 rations de moins. |
| Astrologue | `AST` | Libre | Montre 4 calamités à venir ; `D A NNN CAL` en raye une par hiver. |
| D'Éon | `EON` | Libre (avec une femme) | Cachée : jouée avec la carte de la dame (`R N CCC XXX EON`), elle apparaît comme un homme ; seul son joueur connaît son identité. Dans un château ou un village, révèle après chaque résolution la chaîne en cours de chaque armée de sa région (même mécanisme que la Châtelaine). |
| Correspondante | `COR` | Libre | Cachée : otage d'un joueur, révèle les ordres qu'il donne ce tour. |
| Espionne | `ESP` | Libre | Cachée : otage d'un joueur, elle révèle toute sa main à son joueur dans le rapport de tour (section « Mains vues par votre espionne »). |
| Empoisonneuse | `EMP` | Libre | Cachée : les armées adverses de sa région mangent 1 ration de plus. |
| Sorcière | `SOR` | Libre | Cachée : `D S NNN CAL` oriente une calamité vers sa région. |
| Enchanteresse | `ENC` | Libre | Cachée : `D E NNN CAL` écarte une calamité de sa région. |

Les dignités cachées ne sont connues que de leur joueur, jusqu'à ce qu'une
enquête, une capture ou un procès les révèle. La révélation de l'Éon, de la
Sorcière ou de l'Enchanteresse entraîne leur excommunication d'office. Les règles fines de chaque
dignité sont en annexe C.

---

## 7. Fiefs, contrôle et occupation

<a id="rules-fiefs"></a>

### Les fiefs

Un **fief** est un groupe de territoires du joueur, détenu par un noble
titulaire.

- Son titre suit sa taille : **baronnie** (3 territoires), **comté** (4),
  **marquisat** (5), **duché** (6 et plus).
- Le château de sa capitale devient une **cité**.
- Il vaut **1 point d'influence**, quel que soit son rang.

**Fonder un fief** se fait l'hiver avec `T F`, de deux façons :

- **sur des territoires libres** : au moins 3 territoires contigus, contrôlés par
  le joueur mais hors de tout fief, sans armée adverse ; le premier, la
  **capitale**, porte un château, qui n'a pas été construit ni reconstruit
  le même hiver ;
- **en scindant un fief** que le joueur possède : on détache d'un même fief un
  groupe d'au moins 3 territoires contigus, sans la capitale du fief d'origine,
  dont la nouvelle capitale porte un château (construit ou reconstruit lors
  d'un hiver précédent). Conditions :
  - le nouveau fief a un titre strictement inférieur à celui du fief d'origine
    (un comté donne un fief de 3 territoires, un marquisat de 3 ou 4, un duché
    de 3 à 5) ;
  - le fief d'origine garde au moins 3 territoires d'un seul tenant ;
  - son titre ne change pas.

Si son titulaire meurt, le fief passe à l'héritier d'une prétention s'il y en a
un ([Prétentions](#rules-claims)). En l'absence d'héritier, il devient
**vacant** et reste à son joueur : il produit et compte toujours. Un nouveau
titulaire se désigne avec `T A`, sinon le premier noble de la lignée le reçoit
en fin d'hiver.

![Simulation : la mort de Dame Alix transmet son fief à Dame Mathilde](/rules/fr/succession-death.webp)

*Simulation dans la vue « Lignée et alliances » (« hypothèse » : rien n'est
engagé). Dames Zoé (n° 3), Astrid (n° 4) et Alix (n° 5) fondent chacune une
baronnie, dans l'ordre de la ligne de succession. Dame Alix meurt : sa
baronnie passe à Dame Mathilde, qui avait une prétention sur ses titres (trait
pointillé du couple vers son héritière). Sans cette prétention, la baronnie
serait devenue vacante.*

**Occuper, puis conquérir un fief.** Une armée adverse qui occupe la capitale
d'un fief **l'occupe** seulement : ses territoires restent à son joueur
([Contrôle et occupation](#rules-control)). Le fief n'est **conquis** que si cette
armée porte un **noble libre** (ni otage ni prisonnier) : il passe alors tout
entier au conquérant, le noble devient **usurpateur** et l'ancien titulaire
**exilé**, dont le titre est sans effet. Un fief vacant conquis passe au
conquérant sans usurpateur ni exilé, et reste vacant. Reprendre la capitale avec
une armée, noble ou non, restaure l'exilé. Détails en [annexe C](#rules-usurpation).

<a id="rules-succession-line"></a>**La ligne de succession** est l'ordre de recrutement des nobles d'un joueur, les
bâtards toujours en dernier. Un noble ne reçoit un titre que si les nobles
**du même sexe** placés avant lui détiennent déjà un titre au moins
équivalent. Le clergé ne bloque personne.

![Les nobles d'une maison et leur rang de succession](/rules/fr/succession.webp)

*Le numéro dans la pastille est le rang de succession. Ici, Dame Alix (n° 5) ne
peut recevoir un titre que si Dame Zoé (n° 3) et Dame Astrid (n° 4), les dames
qui la précèdent, en détiennent déjà un au moins équivalent ; les nobles n° 1 et
n° 2 ne comptent pas, puisqu'ils sont des hommes. Le n° 1 est pape et le n° 2
évêque : le clergé ne bloque personne, donc ces deux nobles peuvent recevoir un
titre sans distinction.*

| Ordre | Description | Coût |
|---|---|---|
| `T F NNN XXX YYY ZZZ…` | **Fonder** un fief de titulaire `NNN`, de capitale `XXX` (un château), sur des territoires libres du joueur ou, pour le **scinder**, sur des territoires d'un même de ses fiefs. | {{costs.fief_per_territory}} R par territoire (scission : {{costs.split_per_territory}} R par territoire détaché) |
| `T X NNN XXX YYY` | **Annexer** le territoire voisin `YYY` au fief de capitale `XXX` ; l'accord du roi est requis s'il est dans un autre fief. | {{costs.annex_per_territory}} R |
| `T R NNN XXX` | **Monter** le fief d'un rang, une fois par hiver, pas au-delà du duché. | {{costs.rank_per_territory}} R par territoire |
| `T A NNN XXX` | **Attribuer** un fief vacant au noble `NNN`. | gratuit |
| `T D NNN XXX` | **Renoncer** au titre exilé ou usurpé de `NNN` sur le fief `XXX`. | gratuit |

<a id="rules-control"></a>

### Contrôle et occupation

Le **contrôle** d'un territoire appartient au joueur qui dirige le fief dont il
fait partie. L'**occupation** est la présence d'une armée sur le territoire,
qu'il soit neutre ou contrôlé.

- **Hors fief**, une case est à un joueur tant qu'une de ses armées y stationne ;
  elle redevient neutre dès qu'elle part.
- **Un fief est solide.** Ses membres restent à leur propriétaire même occupés par l'ennemi.
  Seule la conquête de la **capitale du fief** le fait tomber, et il y faut
  une armée accompagnée d'un noble libre (voir « Les fiefs » ci-dessus). Sans noble,
  l'armée occupe la capitale sans la prendre.
- **Une case occupée par l'ennemi** coupe la grille de ravitaillement de son
  propriétaire et n'accepte aucun investissement d'hiver. Ses stocks restent sur
  place : le propriétaire n'y a pas accès, et l'occupant peut les consommer. Dans un fief, elle ne verse
  pas de rente. Un château, un village ou un dépôt ainsi occupé rejoint la
  grille de l'occupant ([ravitaillement](#rules-supply-network)).
- **Une armée neutre de révolte** ne fait qu'occuper une case : elle n'en
  prend jamais le contrôle.
- **La capitale** d'un joueur reste à lui, même vide.

---

## 8. La royauté

<a id="rules-crown"></a>

### <img src="/rules/icons/king.webp" width="28" alt=""> La couronne

Le **roi** est un homme, non bâtard, qui ne peut pas être pape. Il règne à vie.
La couronne vaut **1 point d'influence** à sa maison, en plus de ses fiefs. Son
épouse est la **reine**.

<a id="rules-royal-election"></a>

### L'élection royale

Une élection s'ouvre au début de l'hiver quand le trône est vacant et que :

- **3 nobles titrés au moins** peuvent voter (voir « Voix ») ;
- le clergé peut donner l'**onction** : il compte au moins **deux évêques, ou un
  cardinal ou le pape**, en titre et pas au donjon.

Elle est réévaluée à chaque hiver tant que ces conditions tiennent. Elle suit
l'[appel aux candidatures](#rules-candidacies).

- **Candidature** : un homme, libre ou otage (pas au donjon), non bâtard, non
  excommunié, qui détient au moins un fief, et qui n'est ni évêque, ni cardinal,
  ni pape, ni élu évêque ou pape cet hiver. Son état civil est indifférent. Une
  candidature par joueur. Sans candidat déclaré, l'élection n'a pas lieu et le
  trône reste vacant.
- **Voix** : chaque noble titré donne **une voix** à son joueur, qui la porte sur
  un candidat déclaré. Sont titrés les détenteurs d'un fief (hors fief vacant),
  d'un évêché, du cardinalat ou de la papauté, dames comprises pour les fiefs ;
  un noble qui cumule plusieurs titres ne vote qu'une fois. Un titre gagné cet
  hiver ne vote pas, un excommunié a perdu ses titres religieux, un noble au
  donjon ne vote pas, et la voix d'un otage revient à sa maison.
- **Élu** : il est seul en tête, avec **3 voix au moins**, dont l'**onction** :
  deux voix d'évêques, ou une voix de cardinal ou du pape. Sans onction, personne
  n'est élu (le deuxième ne prend pas sa place) et le trône reste vacant jusqu'à
  l'hiver suivant. L'élu est couronné à l'investiture, en fin d'hiver : sa
  couronne ne donne ni voix ni pouvoir avant l'hiver suivant.

| Ordre | Description | Coût |
|---|---|---|
| `K R NNN` | **Candidature** du noble `NNN` au trône, pendant l'appel aux candidatures. | gratuit |
| `V R NNN` | **Voter** pour le candidat déclaré `NNN`, en hiver. | gratuit |

**À la mort du roi**, son premier héritier de Claim éligible reçoit la couronne,
sans élection. Sinon, la reine assure la régence et le trône est vacant.

<a id="rules-royal-powers"></a>

### Le roi, la reine et la régente

Le roi garde ses pouvoirs s'il est otage. S'il est au donjon, la reine exerce la
**régence** à sa place, avec ses pouvoirs.

- **Rente royale** : 1 R par fief de la carte (vacants compris) à chaque saison
  d'action, versé à la capitale de la maison du roi, même capturé. La reine en
  touche la moitié ; trône vacant, la régente touche la rente du roi en plus de
  la sienne.
- **Garde** : en plus du [plafond de troupes](#rules-troop-cap), la maison garde
  {{troop_cap.king_guard}} troupes pour le roi et {{troop_cap.queen_guard}} pour
  la reine, tant qu'ils ne sont pas au donjon (une régente cumule les deux).
- **Taxe royale** : la carte Impôts jouée par le roi sur un fief qui n'est pas
  le sien ([section 10](#rules-bonus-cards)).
- **Ordres royaux** : le roi ou la régente en émet au plus
  {{royal.orders_per_winter}} de chaque type par hiver, gratuits, résolus avant
  les ordres de gestion. `KKK` est le noble du roi ou de la régente. Un ordre
  qui n'a pas l'ordre qu'il autorise cet hiver est consommé sans effet.

| Ordre | Description | Coût |
|---|---|---|
| `W X KKK XXX YYY` | **Autoriser l'annexion** : le fief de capitale `XXX` peut annexer le territoire `YYY` d'un autre fief. Accompagne le `T X` de son propriétaire, le même hiver. | gratuit |
| `W R KKK XXX` | **Rendre gratuite** la montée d'un rang (`T R`) du fief de capitale `XXX`, demandée le même hiver par son titulaire. | gratuit |
| `W F KKK XXX` | **Rendre gratuite** la fondation (`T F`) du fief de capitale `XXX`, demandée le même hiver. | gratuit |
| `W G KKK XXX NNN` | **Octroyer** le fief de la couronne de capitale `XXX` au noble `NNN`, de n'importe quelle maison (le roi peut se servir). Un fief de la couronne est un fief dont la maison n'a plus aucun noble vivant : il revient à la couronne, n'est jamais attribué par défaut, et reste vacant jusqu'à cet ordre. `NNN` doit respecter la ligne de succession. | gratuit |

---

<a id="rules-church"></a>

## 9. L'Église

La carte est divisée en **évêchés**, les mêmes [régions](#rules-regions) que
celles des calamités. La **papauté** vaut **1 point d'influence** ; les évêques et les
cardinaux ne rapportent aucun point, mais ils donnent des voix et des
pouvoirs.

<a id="rules-candidacies"></a>

### L'appel aux candidatures

Les candidats se déclarent pendant l'**appel aux candidatures**, le tour
supplémentaire inséré avant l'hiver ([section 1](#rules-seasons)), dont la
feuille ne contient que des lignes `K`.

Les conditions dépendent de l'élection :

- **Évêque** : un évêché sans évêque ouvre une élection dès que **chacun de ses
  villages et châteaux** (ruines comprises) est contrôlé ou occupé par un
  joueur. Le candidat est un homme célibataire, non excommunié, libre ou otage
  (pas au donjon), qui n'est pas déjà évêque.
- **Pape** : un **conclave** s'ouvre quand le trône pontifical est vide et que
  **2 cardinaux au moins** sont en jeu. Le candidat est un évêque ou un
  cardinal, dans les mêmes conditions de célibat, de liberté et de communion
  que pour un évêque, et ne peut pas être roi.

| Ordre | Description | Coût |
|---|---|---|
| `K E NNN BBB` | **Candidature** du noble `NNN` à l'évêché dont le chef-lieu est `BBB`. | gratuit |
| `K P NNN` | **Candidature** du noble `NNN`, évêque ou cardinal, au conclave. | gratuit |

Une seule candidature par joueur et par élection. Les candidatures sont
publiques et définitives.

<a id="rules-vote"></a>

### Le vote

Toutes les voix d'une maison vont au **même candidat**, déclaré à la même
élection, de sa maison ou non.

- **Évêque** : un joueur pèse 1 voix par village ou château qu'il contrôle ou
  occupe dans l'évêché (2 pour le chef-lieu), plus 1 par évêque, 2 par
  cardinal, 3 pour le pape (le titre le plus haut de chaque noble compte seul)
  et 1 par abbesse de cet évêché. Le mieux placé l'emporte, s'il est seul en
  tête. Sinon, ou si personne ne s'est déclaré, le siège reste vacant jusqu'à
  l'hiver suivant.
- **Pape** : seuls les cardinaux votent, à raison d'**une voix chacun**. L'élu
  doit obtenir **plus de la moitié** de tous les cardinaux, y compris ceux dont
  la voix est suspendue au donjon. Sinon le trône pontifical reste vacant et le
  conclave est réévalué à chaque hiver.

| Ordre | Description | Coût |
|---|---|---|
| `V E NNN BBB` | **Voter** pour le candidat `NNN` à l'évêché dont le chef-lieu est `BBB`. | gratuit |
| `V P NNN` | **Voter** pour le candidat `NNN` au conclave. Un cardinal du joueur porte la voix de chacun de ses cardinaux. | gratuit |

Les votes sont publics : le rapport d'hiver donne, pour chaque élection, les
voix de chaque candidat et, pour chaque maison qui détient des voix, le candidat
qu'elle a choisi (ou l'absence de vote).

Un titre religieux se perd à la mort ou par excommunication, jamais par
capture : un évêque ou un cardinal otage garde ses voix et ses pouvoirs, au
donjon il les garde suspendus.

<a id="rules-bishops"></a>

### <img src="/rules/icons/bishop.webp" width="28" alt=""> Les évêques

- **Avantages** : 1 voix aux élections, y compris royale (deux évêques donnent
  l'onction). La dîme sur son évêché, et l'apaisement des révoltes.
- **Contraintes** : un évêque ne peut pas se marier tant qu'il garde son titre.
  Il ne rapporte aucun point d'influence.

| Ordre | Description | Coût |
|---|---|---|
| `P DI HHH XXX` | **Dîme** : la carte Impôts jouée par l'évêque `HHH` sur son évêché (`XXX` est son chef-lieu) détourne la production des moulins de l'évêché vers la capitale du joueur ([section 10](#rules-bonus-cards)). | une carte Impôts |
| `P AG HHH TER` · `P AP HHH TER` | **Apaiser une révolte** : retire l'armée rebelle de `TER`, par un rite gratuit (au dé, avec un risque de mort) ou payant et sans risque ([section 10](#rules-bonus-cards)). | gratuit · {{religion.appeasement_cost_base}} R pour une troupe rebelle, le double par troupe de plus |

<a id="rules-cardinals"></a>

### <img src="/rules/icons/cardinal.webp" width="28" alt=""> Les cardinaux

Un **cardinal** est un évêque promu : par une carte ou par un achat (voir les
ordres ci-dessous). Les deux voies ont chacune leur plafond, fixé selon le nombre
de joueurs.

- **Avantages** : 2 voix aux élections épiscopales, et son seul suffrage donne l'onction
  du roi. Il vote au conclave. Il enquête, juge, et pose la dîme sur n'importe quel
  évêché constitué (qui a un évêque).
- **Contraintes** : même célibat que l'évêque, et aucun point d'influence.

| Ordre | Description | Coût |
|---|---|---|
| `D N NNN CAR` | **Promouvoir par la carte** : la carte `CAR` se joue sur un évêque `NNN`, le sien ou celui d'un adversaire, qui est cardinal aussitôt (ses voix comptent dès cet hiver). Le deck n'en contient qu'un petit nombre. | gratuit |
| `N C NNN [R]` | **Promouvoir par l'enchère**, en hiver : `NNN` est un évêque, le sien ou celui d'un adversaire. La mise `R` ne peut pas être inférieure au prix minimum (qui vaut par défaut). Une mise par joueur et par hiver, et un nombre limité de places : les mises les plus hautes les prennent (plusieurs joueurs peuvent viser le même évêque : la mise la plus haute l'emporte et les autres échouent sans rien coûter ; deux mises égales sur le même évêque échouent) et chaque gagnant paie sa propre mise ; si des mises égales se disputent la dernière place, toutes échouent sans rien coûter. Le titre est conféré en fin d'hiver. | {{religion.cardinal_cost}} R min. |
| `Q HHH NNN` | **Enquêter** : la dignité cachée de `NNN` est révélée à tous les joueurs. L'enquête révèle aussi, à vous seul, le commanditaire d'un assassinat. Une enquête par cardinal et par hiver. | 1 à 5 R selon le rang de la cible |
| `J HHH NNN` | **Procès** : deux cardinaux distincts écrivent le même ordre sur la même cible (un seul ne suffit pas, même avec le pape) et l'exécutent. Un cardinal ne porte qu'un procès par hiver. Cibles possibles : une dame non mariée qui porte une dignité, publique ou cachée (hors Abbesse) ; un commanditaire d'assassinat ; tout autre noble, mais excommunié au préalable par le pape. Le roi y échappe. | gratuit |
| `P DI HHH XXX` | **Dîme** sur n'importe quel évêché constitué. | une carte Impôts |

<a id="rules-pope"></a>

### <img src="/rules/icons/pope.webp" width="28" alt=""> Le pape

- **Avantages** : la papauté vaut **1 point d'influence**, et 3 voix aux
  élections épiscopales. Le pape excommunie, dissout les mariages, enquête, et sa
  dîme s'applique à tous les évêchés constitués (celle de l'évêque, puis celle
  d'un cardinal, passent avant la sienne).
- **Contraintes** : il ne peut pas se marier ni être roi. Il ne peut pas
  s'excommunier lui-même, et sa mort met fin à toutes ses excommunications.

| Ordre | Description | Coût |
|---|---|---|
| `X E NNN` · `X L NNN` | **Excommunier** le noble `NNN`, ou **lever** son excommunication. L'excommunié ne vote pas et n'est pas candidat ; un évêque ou un cardinal perd son titre. Une par hiver, et un excommunié à la fois par joueur adverse. | gratuit |
| `X D NNN` | **Dissoudre** un mariage, à la demande d'un époux : les deux joueurs écrivent l'ordre, et les époux redeviennent célibataires. | gratuit |
| `Q HHH NNN` | **Enquêter** (voir le cardinal). | 1 à 5 R |
| `P DI HHH` | **Dîme** de tous les évêchés constitués, sans cible. | une carte Impôts |

---

## 10. Cartes spéciales et calamités

Les cartes de la main se jouent dans le champ **cartes spéciales**, sans noble,
au printemps, en été et en automne, et sont résolues avant les ordres d'armée.
La pioche est décrite en [section 1](#rules-hand).

Le deck grandit avec la table. Une saison frappe au plus une région sur
{{special_orders.slot_region_ratio}} (la carte compte une région de plus que de
joueurs, arrondi au supérieur).

| Joueurs | Cartes bonus | Calamités | Deck | Calamités max par saison |
|---|---|---|---|---|
{{special_orders.deck_rows}}

<a id="rules-calamities"></a>

### Les calamités

| | Calamité | Effet sur sa région |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Peste | Divise les armées par {{special_orders.effects.plague_army_divisor}} (une troupe au moins), et chaque noble présent a {{special_orders.effects.plague_noble_mortality_percentage}} % de chances de mourir. |
| <img src="/icons/raining.svg" width="22" alt=""> | Mauvais temps | Bloque les mouvements qui partent de la région ou y entrent (soutiens compris, sauf un ordre autorisé par un Souterrain) ; les moulins et les villages ne produisent rien. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Mauvaise récolte | Supprime les rations de terrain, la rente seigneuriale et le revenu d'occupation. |

**Le cycle d'une calamité.**

- **Mise de côté** : une calamité rencontrée en piochant est gardée pour l'année
  suivante, dans la limite des places de l'année (trois fois les places d'une
  saison) ; au-delà, elle est défaussée. La première année ne subit donc aucune
  calamité.
- **Programmation** : à l'hiver, chaque calamité mise de côté reçoit au hasard
  une saison de l'année suivante qui a encore une place, et une région (jamais
  deux calamités du même type sur la même région la même saison). Une région
  peut subir plusieurs calamités différentes la même saison. Les dignités
  d'Astrologue, de Sorcière et d'Enchanteresse agissent à ce moment (section 6).
- **Annonce** : au début de chaque tour d'action, les calamités qui frappent la
  saison sont publiques (type et région), pour qu'on puisse les annuler avec les
  cartes bonus. Celles des saisons suivantes restent inconnues.

<a id="rules-bonus-cards"></a>

### Les cartes bonus

| | Carte | Ordre | Effet |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Beau temps | `P BT XXX` | Annule le mauvais temps ; sinon, double la production des moulins et des villages de la région. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Bonne récolte | `P RA XXX` | Annule la mauvaise récolte ; sinon, double les rations, la rente seigneuriale et le revenu d'occupation de la région. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Révolte | `P RE TER` | Lève des rebelles, ou retourne une armée affamée (voir ci-dessous). |
| | Impôts | `P TX …` / `P DI …` | Taxe seigneuriale, taxe royale ou dîme. |
| | Souterrain | `P SO …` | Fait évader un noble, ou permet à une attaque, un soutien ou une manœuvre de passer par mauvais temps (une attaque ignore aussi les murailles). |
| | Embuscade | `P EM AAA BBB` | Si l'attaque gagne, capture un noble de l'armée vaincue. |
| | Boucherie | `P BO AAA BBB` | Les adversaires de l'attaque perdent des troupes, qu'elle réussisse ou non. |
| | Renfort | `P RF TER` | Ajoute {{special_orders.effects.reinforcement_troops}} troupe(s) à l'armée de `TER`, la sienne, celle d'un adversaire ou une armée neutre. Gratuit, avant la résolution des ordres ; ignore le plafond de troupes. |
| | Assassinat | `P AS HHH NNN` | Tue `NNN`, en secret. Jouable aussi en hiver. |
| | Justice | `P JU HHH` | Exécute `HHH` s'il a commandité un assassinat. Jouable aussi en hiver. |

Pour Beau temps et Bonne récolte, `XXX` est le chef-lieu de la région. Le
bonus ne s'applique qu'une fois par région et par saison.

**Révolte.** Elle se joue sur un territoire :

- dont la région subit une mauvaise récolte ;
- ou dont le fief (ou l'évêché) a été taxé cette saison ou la précédente ;
- ou dont la région a vu une dame exécutée par procès à la saison
  précédente.

Chaque carte lève de {{special_orders.effects.revolt_army_min_size}} à
{{special_orders.effects.revolt_army_max_size}} troupes rebelles neutres, qui
attaquent l'occupant, sans soutien, en même temps que les autres attaques du
tour : l'occupant se défend avec sa force et ses soutiens défensifs, et cette
attaque coupe les soutiens qu'il apporte depuis sa case. Un occupant qui quitte
la case en attaquant n'est pas rattrapé : les rebelles s'y installent. Si les
rebelles l'emportent, l'occupant est délogé et bat en retraite comme
n'importe quelle armée vaincue ; s'ils échouent, ils battent eux-mêmes en
retraite, ou sont détruits sans destination possible.
Jouée sur une **armée affamée**, la carte ne lève
aucun rebelle : si le total des jets atteint la taille de l'armée, celle-ci
devient neutre et ses nobles libres meurent.

**Impôts.** La même carte a trois usages :

- **Taxe seigneuriale** (`P TX XXX`, ou `P TX HHH XXX` par le titulaire) :
  double la rente seigneuriale d'un de ses fiefs pendant la saison.
- **Taxe royale** (`P TX KKK XXX`, par le roi) : crée pour le roi le même
  montant que la rente d'un fief qui n'est pas le sien.
- **Dîme** (`P DI HHH XXX`, ou `P DI HHH` pour le pape sur tous les
  évêchés constitués) : détourne vers la capitale du joueur la production des moulins de
  l'évêché. Un évêque ne la lève que sur son propre évêché ; un cardinal
  peut la lever sur n'importe quel évêché constitué, même celui d'un autre joueur, sans
  que le suzerain du fief qui le contient puisse s'y opposer. En revanche,
  si l'évêque de l'évêché lève lui-même la dîme, il passe avant les
  cardinaux. Une dîme s'écrit toujours `DI`, jamais `TX`. Un évêché sans évêque ne peut pas être dîmé.

Toute taxe rend le fief ou l'évêché éligible à la Révolte pendant deux
saisons.

**Apaisement.** Un ecclésiastique retire une armée rebelle, sans carte, une
fois par saison :

- `P AG HHH TER`, le rite gratuit, dans sa région : un d6 réussit sur 1 à 3,
  échoue sur 4 ou 5, et tue l'ecclésiastique sur 6 ;
- `P AP HHH TER`, l'apaisement payant et sans risque :
  {{religion.appeasement_cost_base}}^taille R, prélevés sur tes stocks en début de
  tour, avant les autres ordres : ce qui reste alors est ce dont le tour dispose.

**Boucherie.** `P BO AAA BBB` désigne l'attaque de `AAA` vers `BBB`, celle du joueur
ou celle d'une armée d'un autre joueur ; elle ne demande ni mise ni noble.
Chaque adversaire de l'attaque, c'est-à-dire le défenseur et les autres armées
qui attaquent `BBB` (soutiens et armées de la maison de l'attaquant exclus),
perd des troupes avant sa retraite éventuelle. Soit `L` les troupes que
l'armée attaquante perd par son sacrifice (0 sans mise) : si l'attaque l'emporte, chaque
adversaire perd `max(1, L)` troupes ; si elle échoue, statu quo compris, il en
perd `max(1, ⌊L / 2⌋)`. Chaque Boucherie jouée en plus sur la même attaque ajoute une troupe
aux pertes, qui sont bornées à la taille de l'armée. Une armée réduite à zéro est
détruite sans retraite et ses nobles libres sont capturés par l'armée
attaquante, ou meurent si elle a disparu dans la même résolution ;
l'Embuscade jouée sur la même attaque n'a alors rien à capturer.

**Assassinat et Justice.** L'assassinat n'est pas signé : seuls le
commanditaire et ceux qui enquêtent sur la victime ou le commanditaire
connaissent le coupable. Justice ne frappe que juste : jouée sur un innocent,
elle est perdue.

**Rumeurs.** Le rapport signale, sans nommer personne, quelques-unes des cartes
(ordres spéciaux, nobles, dignités) qui circulent dans les mains : autant de
rumeurs que de joueurs, à une près, tirées au hasard pour chaque joueur à chaque
tour, auxquelles s'ajoute toujours celle sur les
calamités.

---

<a id="rules-victory"></a>

## 11. Fin de partie et victoire

![Le panneau des scores et l'objectif de chacun](/rules/fr/scores.webp)

**Influence.** Le score d'influence d'un joueur est la somme :

- de ses **titres** : 1 point par fief (vacant compris), 1 pour la couronne
  et 1 pour la papauté ;
- de ses **mariages d'influence** : les titres détenus par le conjoint de chaque maison
  alliée par un mariage secondaire ;
- de ses **otages** : les titres détenus par chaque noble qu'il retient en
  otage. Un noble ne compte qu'une fois pour une même maison : le conjoint
  d'une maison retenu en otage ne rapporte ses titres qu'une fois. Un noble mis
  au cachot ne rapporte plus rien : le prestige exige de bien
  traiter ses otages ;
- de l'influence de son **allié de tête**, s'il en a un : ils comptent
  alors comme un seul joueur, et un noble ne rapporte ses titres qu'une fois
  au couple.

Les dignités, les évêchés, les cardinalats, les territoires, les armées et
les ressources ne rapportent rien.

**Objectif.** Il dépend du nombre de joueurs, et s'affiche dans le panneau des
scores.

| Joueurs | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Seul | 4 | 6 | 8 | 10 | 12 | 14 | 16 |
| En alliance de tête | — | 8 | 10 | 12 | 15 | 17 | 20 |

**Fin de partie.** Les objectifs ne sont vérifiés qu'au début de l'hiver,
avant tout événement d'hiver (mariages, élections…) : les maisons peuvent
ainsi réagir à un score suffisant (assassinat, mariage, bâtardise, conquête…)
pendant les saisons qui précèdent. La partie s'arrête quand, au début de
l'hiver :

- un joueur sans alliance de tête atteint l'objectif solo ;
- ou un couple allié atteint ensemble l'objectif d'alliance ;

Elle s'arrête aussi, après le tour où :

- un seul joueur reste en lice ;
- ou la dernière année est jouée. Le meilleur score l'emporte alors.

**Victoire.** Le gagnant, ou le couple gagnant, obtient une **victoire
majeure**. Parmi les maisons liées au vainqueur par des mariages (hors mariage
avec un bâtard), celle du
lien le plus fort obtient une **victoire mineure**, sauf égalité. Les autres
échouent. Les
égalités se départagent par la victoire solo, puis le score, la couronne et
le nombre de territoires. Les ex æquo restants gagnent ensemble.
Une partie où personne ne détient de titre n'a aucun vainqueur.

**Élimination.** Un joueur qui n'a plus ni fief, ni capitale, ni armée est
éliminé. Ses nobles seuls ne le maintiennent pas en jeu.

---

## 12. Messages entre maisons

Le chat de la partie permet aux maisons de s'écrire sans passer par les
ordres. Il n'existe qu'en partie online : il est absent en hotseat.

- **Les canaux.** Le **salon public** réunit toutes les maisons. Une
  **conversation privée** relie deux maisons, et chaque paire de maisons n'en
  a qu'une ; il n'y a pas de groupe. On peut ouvrir une nouvelle conversation
  avec toute maison encore en jeu, et continuer celles qui existent même si
  l'interlocutrice est éliminée. Un joueur éliminé peut toujours écrire.
- **L'appel aux candidatures.** C'est un tour comme un autre pour le chat, qui
  reste ouvert.
- **La signature.** Chaque message est signé du nom de la maison, avec son
  blason et sa couleur. Le compte du joueur n'apparaît jamais.
- **Qui lit quoi.** Tout le monde lit le salon public. Une conversation privée
  n'est lue que par ses deux maisons. L'**hôte qui ne joue aucune maison**,
  l'observateur, lit le salon et toutes les conversations privées, et peut
  voir la partie comme n'importe quelle maison, telle qu'elle la voit. Il peut
  aussi décider d'agir au nom d'une maison : ses ordres et ses messages
  apparaissent alors comme ceux de la maison. Dans une partie avec un tel hôte,
  ce que l'on écrit en privé peut être lu par lui. Un hôte qui joue une maison lit comme les autres.
- **Historique et non-lus.** L'historique est conservé ; les 50 derniers
  messages s'affichent, et on peut charger les plus anciens. Dans la liste des
  canaux, chaque canal qui contient des messages non lus porte une pastille
  aux couleurs de la maison qui les a écrits, une par maison quand ils
  viennent de plusieurs ; le canal affiché signale aussi les non-lus des
  autres canaux. Un canal dont le dernier message vient d'une autre maison,
  sans réponse de la maison, est marqué « en attente de réponse » d'un
  indicateur distinct ; le bouton « Pris en compte » retire ce marqueur sans
  répondre, et un nouveau message d'une autre maison le fait revenir. À
  l'ouverture du chat, les canaux non lus passent d'abord, puis les canaux en
  attente de réponse : si un seul canal (salon public compris) est concerné au
  premier niveau non vide, il s'affiche directement ; sinon, c'est le salon
  public. Des séparateurs (« Printemps 1011 ») marquent les
  tours.
- **Limites.** Un message compte 500 caractères au plus, et on peut en
  envoyer un par seconde. Un texte plus long, jusqu'à 4 000 caractères, est
  découpé et envoyé morceau par morceau ; on peut l'annuler en cours d'envoi.
- **Indépendance vis-à-vis des ordres.** Envoyer un message ne scelle rien et
  ne change pas l'état des ordres : ils restent à sceller séparément.
- **Notifications par email.** Dans son profil, un joueur peut demander un
  email à chaque nouveau tour, pour les messages privés et pour le salon public.
  Ces emails ne contiennent jamais le message : ils renvoient vers la partie, et
  un seul est envoyé par partie tant que les messages n'ont pas été relus.
- **Annonces Discord.** L'hôte de la partie peut brancher un webhook Discord :
  le jeu y annonce alors chaque nouveau tour et, au plus toutes les 5 minutes,
  un message du salon public. Quand c'est le cas, un avis le signale à tous les
  joueurs : le nom de la partie et le numéro du tour sont envoyés à Discord,
  jamais un message, un auteur ni un ordre, et les messages privés ne sont
  jamais annoncés.

---

## 13. Salon d'attente, vote de la carte et noms de maison

Une partie online commence dans un **salon d'attente**. Elle n'a ni carte ni
maisons tant qu'une place reste libre : le salon affiche le nombre de joueurs
arrivés (« 2/4 joueurs ont rejoint »), et la partie commence quand la
dernière place est prise et que le créateur a confirmé. Le créateur occupe une
place dès la création et confirme, par un bouton, le nom de sa maison et son
vote.

- **Le vote de la carte.** Chaque joueur voit des cartes candidates (trois),
  dessinées pour le nombre de joueurs de la partie, et peut les **classer** par
  préférence. Au début de la partie, les votes sont comptés : la carte la mieux
  classée rapporte le plus de points (le dernier rang n'en rapporte aucun), et
  celle qui totalise le plus de points devient la carte de la partie. Une
  égalité est tranchée par un tirage fixé par l'identifiant de la partie ;
  personne n'ayant voté, la première candidate l'emporte. Un joueur qui ne
  classe rien ne vote pas. Le classement d'un joueur reste privé, et il peut le modifier
  jusqu'au début de la partie. Si le créateur impose une graine, il n'y a pas
  de vote.
- **Le rythme.** S'il y en a un, le salon et l'écran d'invitation l'indiquent
  en clair (par exemple « Chaque jour à 18:00 (Europe/Paris) »). La première
  échéance ne court qu'une fois la partie commencée.
- **Avant de rejoindre.** Sur l'écran d'invitation, on voit les cartes candidates et on peut déjà les classer et choisir le nom de sa maison : ces choix comptent même pour le dernier arrivé. On ne vote pas si l'on laisse les cartes dans l'ordre proposé.
- **Le nom de la maison.** Chaque joueur choisit le nom de famille de sa
  maison dans le salon. Il est libre jusqu'au premier scellement d'ordres de la
  maison dans la partie, y compris après le début de la partie, puis il est
  verrouillé. Sans nom choisi, la maison prend le nom du profil du joueur (ou son
  nom provisoire `P1`, `P2`, etc. dans une partie incognito). Il doit
  différer de celui de toute autre maison, et tous les joueurs le voient : un
  changement fait une fois la partie commencée est annoncé dans le salon
  public du chat.
- **Le compte.** Le nom du profil est distinct du nom de la maison : le
  modifier ne renomme aucune maison. Il s'affiche à côté du nom de la maison
  dans la liste des joueurs.
- **Les armoiries de la maison.** Chaque maison porte un champ de couleur
  (la teinture), une pièce géométrique (bande, fasce, croix, losange...) et,
  si elle le souhaite, un meuble (lion, aigle, tour...) dessiné sur son écu.
  Dans le salon, le joueur indique ses préférences : pour les teintures et pour
  les pièces, une liste classée du plus au moins souhaité, une liste de dernier
  recours (ce qu'il préfère éviter) et, pour tout le reste, l'indifférence ;
  puis une couleur de pièce (or, argent ou l'une des teintures), un seul meuble
  parmi vingt-deux et la couleur de ce meuble (or, argent ou l'une des
  teintures). « Aucune pièce » et « aucun meuble » sont des choix possibles, et
  ne rien indiquer veut dire « peu importe ». Une teinture et une pièce
  n'appartiennent qu'à une seule maison, et une seule maison peut n'avoir aucune
  pièce ; plusieurs maisons peuvent en revanche porter le même meuble, la même
  couleur de pièce ou la même couleur de meuble. Rien ne se décide premier
  arrivé, premier servi : à l'ouverture de la partie, les préférences de tous
  sont comparées. Une teinture ou une pièce va à la maison qui l'a classée le
  mieux ; si plusieurs l'ont classée au même rang, un tirage fixé par
  l'identifiant de la partie les départage. Personne ne peut prendre une valeur
  à une maison qui l'a classée plus haut : une maison indifférente n'obtient
  jamais une valeur qu'une autre a classée tant qu'une autre valeur est libre.
  Si les valeurs classées par un joueur sont prises, il reçoit une valeur
  indifférente (tirée au sort parmi les libres) et, seulement si rien d'autre
  n'est libre, une valeur de dernier recours ; « aucune pièce » ne lui est
  donnée que s'il l'a nommée. Le meuble choisi est toujours donné, et sans choix
  le tirage en donne un (jamais « aucun meuble » : il faut le choisir). Les
  couleurs de pièce et de meuble choisies sont données, sauf si l'une est celle
  du champ que la maison reçoit : elle prend alors le métal qui contraste avec
  le champ. Les préférences restent privées et se modifient jusqu'au début de la
  partie. Sans choix, le métal de la pièce et du meuble (or ou argent) se déduit
  de la couleur du champ. La pièce distingue aussi la maison pour un joueur
  daltonien : elle figure sur les armées et les nobles, alors que le meuble
  n'orne que l'écu.
- **Les maisons.** Quand la partie commence, la carte est générée à partir de
  la graine retenue et chaque maison reçoit son territoire de départ et ses
  armoiries.

### Parties incognito

Le créateur d'une partie online peut la déclarer **incognito**.

- **Aucun nom de compte.** Le nom du profil n'apparaît jamais dans la
  partie : seuls les noms de maison sont visibles.
- **Les maisons sont tirées au sort.** Au début de la partie, les joueurs sont
  répartis au hasard sur les maisons ; l'ordre d'arrivée n'influe pas sur le
  tirage. Une maison sans nom choisi porte son nom provisoire (`P1`, `P2`,
  etc.).

---

<a id="rules-action-orders"></a>

## Annexe A — Aide-mémoire des ordres

`XXX`, `YYY`, `ZZZ` désignent des territoires ; `NNN`, `HHH` des nobles ;
`CCC` une carte. Les ordres d'armée sont gratuits.

**Chaînes d'armée** (printemps, été, automne)

| Syntaxe | Ordre |
|---|---|
| `XXX A YYY` | Attaque ou déplacement vers une case voisine par une frontière simple |
| `XXX A YYY n` | Attaque avec sacrifice de `n` troupes |
| `XXX S YYY` | Soutien défensif de l'armée sur `YYY` |
| `XXX S YYY - ZZZ` | Soutien offensif de l'attaque `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Manœuvre : `DEST` = `TER`, `TER/N` ou `TER+`, suivi de `*` ou `*NNN` pour y envoyer des nobles |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfert de `N` R |
| `( … )` | Ligne en boucle : reste sur son ordre jusqu'à ce qu'il soit accompli |

**Cartes de noble** (toute saison)

| Syntaxe | Ordre |
|---|---|
| `R N CCC XXX [EON]` | Recruter le noble de la carte `CCC` sur `XXX` (avec `EON` : la dame `CCC` apparaît sous une identité masculine) |
| `C N HHH CCC` | Prétention de `HHH` sur les titres de `CCC` (carte `CLM`) |
| `D N NNN CCC` | Conférer à `NNN` la dignité `CCC` (`ABB` prend en plus une région) |

**Cartes spéciales** (printemps, été, automne)

| Syntaxe | Carte |
|---|---|
| `T N` | Piocher une carte de noble (une fois par tour, main non pleine) |
| `D C KIND` · `D C CCC` | Défausser une carte spéciale · une carte de noble ou de dignité de la main |
| `P BT XXX` · `P RA XXX` | Beau temps · Bonne récolte, sur le chef-lieu d'une région |
| `P RE TER` | Révolte |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Taxe seigneuriale · par le titulaire · taxe royale |
| `P DI HHH XXX` · `P DI HHH` | Dîme d'un évêché · dîme du pape |
| `P AG HHH TER` · `P AP HHH TER` | Apaisement : rite gratuit · payant |
| `P SO NNN` · `P SO AAA - BBB` | Souterrain : évasion · ordre qui passe par mauvais temps |
| `P EM AAA BBB` | Embuscade |
| `P BO AAA BBB` | Boucherie |
| `P RF TER` | Renfort |
| `P AS HHH NNN` | Assassinat (aussi en hiver) |
| `P JU HHH` | Justice (aussi en hiver) |

---

<a id="rules-winter-orders"></a>

## Annexe B — Ordres d'hiver

| Syntaxe | Ordre | Condition principale | Coût |
|---|---|---|---|
| `R N CCC XXX [EON]` | Recruter un noble | château ou village du joueur, avec l'une de ses armées ; `EON` : une dame et la carte `EON` en main | 0 |
| `C N HHH CCC` | Prétention | carte `CLM` ; `HHH` né d'un mariage avec `CCC` | 0 |
| `D N NNN CCC` | Conférer une dignité | carte en main | 0 |
| `R T XXX` | Recruter une troupe | un noble libre du joueur sur `XXX` ou à côté | {{costs.troop}} |
| `D T XXX` | Licencier une troupe de l'armée de `XXX` | une armée du joueur sur `XXX`, qui garde une troupe si un noble libre la commande | 0 |
| `C M XXX` | Moulin : construire ou améliorer | nouveau : case vide voisine d'un château ou d'un village ; niveau 3 au plus | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
| `C C XXX` | Château, ou fortifier un village | — | {{costs.castle}} |
| `C D XXX` | Dépôt de vivres | — | {{costs.supply_depot}} |
| `E C XXX` | Désigner sa capitale | un de ses châteaux | 0 |
| `G XXX YYY N` | Envoyer des R à un autre joueur | de son château ou village vers celui du destinataire | 0 |
| `O N NNN` · `P N NNN` | Prisonnier en otage · au donjon | un prisonnier détenu | 0 |
| `H N NNN XXX [O\|P]` | Remettre un noble à l'armée d'un autre joueur | un de ses nobles, ou un prisonnier détenu | 0 |
| `T F NNN XXX YYY ZZZ…` | Fonder un fief | 3 territoires contigus ou plus, au joueur, capitale avec château | {{costs.fief_per_territory}} / territoire |
| `T A NNN XXX` | Attribuer un fief vacant | — | 0 |
| `T X NNN XXX YYY` | Annexer `YYY` au fief `XXX` | `YYY` voisin, tenu par une armée du joueur ; accord du roi s'il est dans un autre fief | {{costs.annex_per_territory}} |
| `T R NNN XXX` | Monter le fief d'un rang | une fois par hiver, pas au-delà du duché | {{costs.rank_per_territory}} / territoire |
| `T C HHH` | Renoncer au Claim de l'héritier `HHH` | `HHH` porte un Claim du joueur | 0 |
| `T D NNN XXX` | Renoncer au titre exilé ou usurpé de `NNN` sur le fief `XXX` | `NNN` porte ce titre | 0 |
| `M N NNN MMM` | Mariage | ordre réciproque de l'autre joueur | 0 |
| `W X` · `W R` · `W F` · `W G` | Ordres royaux | roi ou régente | 0 |
| `K R NNN` | Candidature au trône (appel aux candidatures) | trône vacant | 0 |
| `K E NNN BBB` | Candidature à un évêché (appel aux candidatures) | évêché vacant | 0 |
| `K P NNN` | Candidature au conclave (appel aux candidatures) | 2 cardinaux au moins | 0 |
| `V R NNN` · `V E NNN BBB` · `V P NNN` | Vote pour un candidat déclaré (trône, évêché, conclave) | élection ouverte | 0 |
| `N C NNN [R]` | Miser pour promouvoir un évêque cardinal | mise `R` (facultative) | {{religion.cardinal_cost}} min. |
| `X E NNN` · `X L NNN` | Excommunier · lever l'excommunication | pape | 0 |
| `X D NNN` | Dissoudre un mariage | pape et demande d'un époux | 0 |
| `Q HHH NNN` | Enquête | cardinal ou pape, une par hiver | 1 à 5 |
| `J HHH NNN` | Procès | deux cardinaux sur la même cible | 0 |
| `D A NNN CAL` | Rayer une calamité annoncée | Astrologue, un rituel par noble et par hiver | 0 |
| `D S NNN CAL` | Rituel de la Sorcière | un rituel par noble et par hiver | 0 |
| `D E NNN CAL` | Rituel de l'Enchanteresse | un rituel par noble et par hiver | 0 |

**Ordre de résolution.** Chaque étape voit le résultat des précédentes :

1. l'état est figé : un siège libéré cet hiver ne s'élit qu'au suivant ; le
   registre des élections l'est dès l'appel aux candidatures, quand il y en a un ;
2. excommunications et levées ;
3. ordres royaux, puis gestion (investissements, achats de cardinal, cartes
   de noble) ;
4. enquêtes et dépôt des procès ;
5. dissolutions de mariage ;
6. mariages ;
7. élections : les candidatures de l'appel sont revérifiées, puis votes pour
   les évêchés, le conclave et le trône, dans cet ordre ;
8. investiture des élus ;
9. fin d'hiver : mains, fiefs vacants, rapatriement, répartition et conservation
   des stocks, prospérité ;
10. jugement des procès, puis Assassinat et Justice.

Dans une étape, les joueurs passent dans l'ordre de leur numéro, et les
ordres d'un joueur dans l'ordre de sa feuille.

---

<a id="rules-edge-cases"></a>

## Annexe C — Cas particuliers

<a id="rules-sealing"></a>

### Sceller ses ordres

Les ordres d'une maison ont trois états, visibles de tous les joueurs maison
par maison :

| État | Sens |
|---|---|
| **En attente** | rien n'est enregistré ni scellé ce tour-ci |
| **Esquissé** | une esquisse est enregistrée sur le serveur ; on la retrouve après un rafraîchissement ou depuis un autre appareil |
| **Scellé** | les ordres sont scellés : seuls des ordres scellés sont lus par la résolution et comptent pour dire que la maison a joué |

- **Enregistrer l'esquisse** garde les ordres tels quels, même incomplets ou
  invalides, sans rien vérifier. Rien n'est enregistré automatiquement.
- **Sceller les ordres** les vérifie : une erreur les fait refuser en entier
  (voir section 2). On peut resceller par-dessus des ordres déjà scellés.
- **Rompre le sceau** rend les ordres scellés à l'état d'esquisse, intacts, tant
  que le tour n'est pas résolu et, si la partie a un rythme, que son échéance
  n'est pas passée : ils ne sont plus lus par la résolution tant qu'on ne les
  a pas rescellés.
- Seul son auteur lit le contenu d'une esquisse ; les autres joueurs voient
  uniquement l'état de la maison.
- Quand le tour est résolu, les esquisses non scellées sont écartées. Si
  l'hôte déclenche la résolution avant que tout le monde ait scellé, ou si
  l'échéance du tour arrive, l'esquisse est scellée à la place de son auteur, mais
  seulement avec ses lignes valides : une chaîne invalide est écartée tout
  entière, une ligne invalide de la feuille d'hiver ou des ordres spéciaux
  est écartée seule. Si rien de valide ne reste, ou si rien n'a été enregistré
  (En attente), la maison joue sans ordres ce tour-ci. Ce qui est écarté
  apparaît dans le rapport du tour, en erreur, dans un bloc « Ordres écartés »
  que seule la maison concernée lit : chaque chaîne ou ligne écartée avec la
  raison, ou l'esquisse entière si rien n'a pu être lu. Le rapport nomme aussi, pour
  tous les joueurs, les maisons qui n'avaient aucun ordre scellé à la
  résolution (« Sans ordres ce tour ») ; leurs ordres n'ont pas été lus.

**Le rythme de la partie.** Le créateur peut donner un rythme à la partie, que
tous les joueurs connaissent dès l'invitation. Dans tous les cas, un tour se
résout dès que toutes les maisons ont scellé, et l'hôte peut forcer la
résolution à tout moment. Sans rythme, la partie n'a pas d'échéance. Avec un
rythme, chaque tour a une **échéance**, affichée à tous avec le temps restant :

- **Quotidien** : une heure fixe (par exemple 18:00, dans le fuseau horaire du
  créateur), tous les 1 à 7 jours. L'échéance est la prochaine occurrence de
  cette heure. Si un tour est résolu avant son échéance (tout le monde a scellé,
  ou l'hôte a résolu), et pour le premier tour de la partie, la prochaine
  occurrence est sautée : l'échéance du tour suivant est celle d'après.
- **Glissant** : une durée maximale par tour, de 1 heure à 30 jours, comptée
  depuis le début du tour.

À l'échéance, la résolution est forcée : les esquisses sont scellées à la place
de leurs auteurs, les maisons En attente jouent sans ordres, puis le tour est
résolu par le serveur, sans que personne ait besoin d'être connecté. Si toutes
les maisons scellent avant l'échéance, le tour est résolu aussitôt. Une fois
l'échéance passée, la résolution automatique est engagée (l'interface
l'indique) : on ne peut plus enregistrer l'esquisse, sceller les ordres ni
rompre le sceau.

### Chaînes et ordres

- **Soutien offensif d'une armée du même joueur.** S'il ouvre la chaîne,
  l'armée soutenue doit avoir pour ordre en cours l'attaque annoncée.
- **Soutien d'une armée adverse.** Soutenir l'armée d'un autre joueur n'est
  rappelé que par une note, sauf si l'on lit sa chaîne parce qu'un de ses nobles
  est un otage : le soutien est alors jugé comme pour ses propres armées.
- <a id="rules-support-cut-details"></a>**Soutien coupé.** Une attaque coupe un soutien dès qu'elle vise l'armée qui
  soutient, même si elle échoue, sauf si elle vient de la case soutenue (`YYY`
  pour un soutien défensif, `ZZZ` pour un soutien offensif). Seule l'attaque
  d'un autre joueur coupe : celle d'une armée du même joueur ne coupe pas le soutien,
  sauf si elle déloge l'armée qui soutient.
- **Soutiens en boucle.** `(XXX S YYY)` ne s'arrête pas sur un échec. Un
  soutien défensif reste actif tant que l'armée soutenue est sur `YYY`, même
  s'il est coupé, sans effet ou si le temps est mauvais, et la chaîne passe à
  l'ordre suivant dès que l'armée soutenue a quitté `YYY` (partie, délogée ou
  détruite). Un soutien offensif en boucle attend l'attaque soutenue jusqu'à
  ce qu'elle réussisse, ou qu'il n'y ait plus d'armée sur `YYY`. Si `YYY` est
  vide dès le début, la chaîne passe aussitôt à l'ordre suivant.
- **Soutien défensif.** Toute armée qui ne quitte pas sa case le reçoit, y
  compris une armée en manœuvre sur place, en soutien, en pillage ou Sans Ordre. Une
  armée qui attaque y renonce, même si son attaque échoue.
- <a id="rules-self-capture"></a>**Auto-capture.** Une armée peut attaquer le château vide de son propre joueur pour s'y
  installer, sans que la défense du château la repousse.
- <a id="rules-transfers"></a>**Transfert.** Le destinataire est un château ou un village actif, un dépôt
  de vivres, ou une armée d'un autre propriétaire (joueur ou neutre) ; les
  armées et territoires de l'émetteur sont refusés. Hors de portée, l'ordre est
  invalide. Une armée qui n'est ni celle de l'émetteur ni celle du destinataire
  et qui tient une case du chemin intercepte le convoi : les R sont posés sur la
  première case ainsi tenue. Le montant est plafonné au coût
  de ravitaillement d'une armée de cette taille (section 4). En boucle, un stock
  insuffisant envoie ce qui reste et termine l'ordre.
- <a id="rules-weather-chains"></a>**Mauvais temps.** Un mouvement bloqué par le mauvais temps ne casse pas la
  chaîne : la ligne attend la saison suivante. Un Souterrain
  (`P SO AAA - BBB`) fait passer l'attaque, le soutien ou la manœuvre de `AAA`
  vers `BBB`, quel que soit le temps.

<a id="rules-maneuver"></a>

### Manœuvres

`XXX M DEST [DEST …]`, où `DEST` s'écrit `TER`, `TER/N` ou
`TER+`, puis éventuellement `*NNN` (un noble) ou `*` (tous les nobles
restants). `TER` est voisin de `XXX` par une frontière simple, un marais ou un lac, ou égal à `XXX`. `TER` seul vaut
`TER/1`, `TER/N` envoie `N` troupes (`N ≥ 1`), `TER+` envoie toutes les
troupes non affectées aux autres destinations. Un seul `+` est permis, sur la
dernière destination. Les troupes non affectées sans `+` restent sur place ;
une destination répétée additionne ses troupes (`YYY/2 YYY` = `YYY/3`).
Exemples :

| Ordre | Effet |
|---|---|
| `BRI M ATL+` | Toute l'armée part pour ATL. |
| `BRI M ATL/2` | Deux troupes partent pour ATL, le reste demeure. |
| `BRI M ATL/2 BRI+` | Idem, et la chaîne reste avec le reste. |
| `BRI M ATL/2*HUG NOR+` | HUG part avec les deux troupes d'ATL ; le reste, avec la chaîne, va à NOR. |

- <a id="rules-maneuver-combat"></a>*Force pendant le tour.* L'ordre est planifié au début du tour : les
  troupes qui restent forment la force de l'armée pour tout le tour
  (défense, soutiens défensifs reçus, bonus de commandement de `+1` seulement
  si un noble reste). Les troupes qui partent n'ont aucun effet sur le
  combat. Une armée qui part en entier n'a plus de troupe pour se défendre,
  mais les soutiens défensifs qu'elle reçoit s'appliquent quand même : des
  soutiens peuvent couvrir la case pendant qu'elle se redéploie ; sans
  soutien, seul le bonus fixe d'un château la défend, et garder une troupe
  (`BRI M BRI/1 ATL+`) lui donne aussi un défenseur. Elle n'attaque ni ne
  soutient. Une armée délogée bat en retraite en entier et ne manœuvre pas.
  Une attaque sur la case de départ n'annule pas la manœuvre.
- *Arrivée.* À la fin du tour, après les retraites, les groupes arrivent en
  même temps. Une case vide et non disputée accueille le groupe, qui s'y
  installe. Une case tenue par une armée alliée (y compris celle qui vient de
  se défendre ou l'attaquant allié vainqueur) le fusionne avec elle. Une case
  tenue par l'ennemi, prise par un attaquant adverse ou vide mais disputée
  renvoie le groupe sur la case de départ. Des groupes de propriétaires
  différents vers une même case vide n'arrivent pas ; du même propriétaire,
  ils s'empilent. Les renforts arrivés sur une armée qui manœuvre ne partent
  pas avec elle.
- *Nobles.* Les nobles non affectés suivent le groupe qui porte la chaîne ;
  `*NNN` et `*` les envoient ailleurs. Un noble affecté à un groupe qui
  n'arrive pas reste avec les troupes de l'origine ; si aucune troupe n'y
  reste, il suit le groupe qui porte la chaîne (à défaut, le dernier groupe
  arrivé) : un noble ne reste jamais seul sur une case vide.
- *Sur la carte.* Chaque groupe est une série d'empreintes, remplacées par une
  barque là où le trajet franchit un lac ; le tour attendu est dans une pastille. Deux marques
  disent ce qui l'accompagne :
  <img src="/icons/intent-nobles.svg" width="22" alt="pion"> les nobles qui voyagent avec ce groupe (leur code est écrit à côté, `*` pour « tous les restants ») et
  <img src="/icons/intent-chain.svg" width="22" alt="feuille"> la feuille d'ordres de la chaîne, qui suit le groupe de la dernière destination listée.
  Les nobles que l'on ne nomme pas voyagent avec cette feuille, sauf si un `*` les prend tous.

  ![XXX M YYY/2*HUG ZZZ+ : 2 troupes et HUG vers YYY, le reste et la feuille d'ordres vers ZZZ](/rules/maneuver-example.svg)

  Ici `XXX M YYY/2*HUG ZZZ+` envoie 2 troupes et HUG vers YYY ; les 4 autres
  troupes et la feuille d'ordres vont vers ZZZ.
- *Chaîne.* Elle suit le groupe de la dernière destination listée (pas
  forcément le dernier arrivé) ; si ce groupe n'arrive pas ou ne reçoit
  aucune troupe, la chaîne est abandonnée. `M` n'est pas obligatoirement le
  dernier ordre de la chaîne. Quand une chaîne de manœuvre rencontre une autre
  chaîne (armée alliée hôte, groupes qui convergent) et qu'au moins l'une a
  encore des ordres pour le tour suivant, seule la chaîne émise le plus
  récemment continue ; émises le même tour, les deux sont annulées. Le rapport
  signale l'abandon d'une chaîne qui avait encore des ordres.
- *Boucle.* `(XXX M …)` réécrit l'ordre à chaque saison : les destinations
  déjà servies disparaissent, `+` est recalculé sur la taille courante, et la
  chaîne reste sur l'armée d'origine jusqu'à ce que tous les groupes soient
  livrés (un `+` sans troupe disponible compte pour fait), puis suit le
  dernier groupe. Si `YYY/2` est livré et pas `ZZZ+`, la saison suivante
  l'ordre devient `XXX M ZZZ+`.
- *Mauvais temps.* Une armée de départ dans une région touchée rend l'ordre
  invalide (la chaîne attend) ; les groupes dont la destination est touchée
  sont retirés ; s'il n'en reste aucun, l'ordre est invalide. Un Souterrain
  `P SO XXX - YYY` fait passer la destination `YYY`, même si `XXX` ou `YYY`
  est touchée.

### Combat

- Une attaque sur une case tenue par une armée du même joueur est un combat comme un autre.
- <a id="rules-failed-attack"></a>Une attaque repoussée bloque encore sa destination, sauf si elle a perdu un
  face-à-face.
- Un château en ruine n'apporte aucune défense, même comme capitale de fief.
- **Sacrifice.** Une mise supérieure à la taille de l'armée est ramenée à cette
  taille, avec un avertissement.

<a id="rules-retreats"></a>

### Retraites

- À égalité dans une catégorie, la case la plus proche d'un des châteaux
  ou villages du joueur l'emporte, puis le trigramme le plus petit.
- Une armée hôte doit appartenir au même joueur et ne pas avoir été délogée. Elle gagne
  `N − 1` troupes (ou 1 si `N = 1`).
- La case d'où vient l'attaquant est toujours exclue. Un château de fief ou
  de capitale, quel qu'en soit le joueur, bloque une retraite ; un château
  inerte (hors fief et hors capitale) ne la bloque pas.
- Deux armées sans autre issue que la même case vide sont détruites si elles
  n'ont pas le même propriétaire. Sinon, la première (case d'origine au
  trigramme le plus petit) occupe la case et les autres la fusionnent, avec la
  règle de fusion amie : `N − 1` troupes (ou 1 si `N = 1`).

<a id="rules-supply-details"></a>

### Ravitaillement

- La réserve des sources d'un joueur sert d'abord les armées les plus proches, puis
  les plus petites. Une armée que la réserve ne couvre pas prend juste de quoi
  nourrir sa valeur `s`, et laisse le reste aux suivantes.
- Sans capitale, chaque territoire verse son revenu d'occupation au château le plus
  proche, sinon au village le plus proche.
- Un moulin neutre alimente l'infrastructure neutre la plus proche (village ou château, le
  village à distance égale), sinon produit sur sa propre case. L'armée qui prend
  un moulin ou un village trouve ce stock.
- La distance « la plus proche » d'un moulin se compte en étapes sur les
  chemins franchissables, jusqu'à {{supply_range}} cases ; une armée adverse bloque le passage, sauf sur la
  case d'arrivée. Un village passe
  toujours avant un château ; à égalité de type, le trigramme le plus petit
  l'emporte.
- L'amélioration d'un moulin se paie d'abord sur son propre stock, puis avec
  les stocks les plus proches.
- Les stocks hors château, village, moulin et dépôt sont perdus en fin
  d'hiver.
- **Prospérité** : chaque fondation rénove un village en ruine, sinon fonde
  un village sur la case libre la plus proche, sinon transforme un dépôt,
  sinon fait monter un village d'un niveau. Les fondations partent des
  territoires qui ont le plus perdu ; la recherche se fait d'abord dans un fief
  du contrôleur du territoire d'origine, puis sur ses terres, puis n'importe où.
  Le village appartient au contrôleur de sa case, pas forcément au joueur dont
  la perte l'a fait naître.

<a id="rules-ruins"></a>

### Ruines et capitales

- `C C` sur un château en ruine le reconstruit. Sur une autre ruine, toute
  construction la remplace.
- Le château en ruine d'une capitale de fief reste la capitale : le fief
  tient, sans défense, et seul `C C` peut y être construit.
- Une armée affamée qui pille sa case peut faire tomber en ruine la capitale
  d'un fief.

### Nobles, titres et dignités

<a id="rules-claims-details"></a>

- **Prétentions** : un héritier ne porte qu'une seule prétention, et un bâtard
  ne peut pas être héritier. Les prétentions s'empilent, classées par
  ancienneté. Une prétention sur un usurpateur est sans effet sur ce fief ;
  une prétention sur l'exilé s'applique à sa mort : l'héritier devient le
  nouvel exilé. Sans fief ou sans héritier vivant, les prétentions s'éteignent.
  Si le titulaire d'un fief ordinaire meurt, l'héritier devient titulaire
  lorsque la capitale n'a pas d'armée, porte une armée sans noble libre ou porte
  une armée de la maison de l'héritier.
<a id="rules-usurpation"></a>

- **Usurpation** : elle ne dure que tant que l'usurpateur et l'exilé vivent.
  Si l'usurpateur meurt, l'exilé retrouve le titre et le fief revient à son
  propriétaire. Si l'exilé meurt, l'usurpateur devient le titulaire officiel,
  sauf si une prétention vise l'exilé. Si les deux appartiennent au même joueur,
  reprendre la capitale ne change rien : seule la mort de l'un, ou `T D`, résout
  la situation. Si un troisième joueur conquiert un fief usurpé, l'usurpateur
  perd tout et l'exilé d'origine reste exilé. Si les deux meurent ensemble, le
  fief est vacant et garde son propriétaire, sans qu'aucune prétention soit
  servie ; des morts réglées à des moments différents s'appliquent l'une après
  l'autre.
- <a id="rules-bastard-details"></a>**Bâtard** : il ne reçoit un nouveau fief que s'il est le dernier de la
  lignée. Une carte de bâtard jouée sur un héritier annule son Claim.
- **Dignités** : leurs bonus sont suspendus au donjon. Une dame otage les
  garde, et son geôlier profite aussi des bonus passifs.
- <a id="rules-masks"></a>**D'Éon** : recrutée avec la carte de la dame, elle apparaît comme
  un homme. Démasquée (par capture, enquête, ou Claim visant son
  mariage), elle est excommuniée d'office.
- <a id="rules-sorceress"></a>**Sorcière** : `D S NNN CAL` fait frapper sa région par la première
  calamité du type `CAL` (`PE`, `MT` ou `FA`) tirée cet hiver ; elle agit même
  au donjon. Démasquée, elle est excommuniée.
- <a id="rules-enchantress"></a>**Enchanteresse** : `D E NNN CAL` écarte de sa région la première calamité du
  type `CAL` tirée cet hiver ; elle agit même au donjon. Si la Sorcière
  vise la même région et le même type, la Sorcière l'emporte. Démasquée, elle
  est excommuniée.
- <a id="rules-queen"></a>**Reine et régente** : la reine est l'épouse du roi. Elle garde son titre
  veuve, et le perd si elle se remarie. Régente, elle exerce les ordres
  royaux et la taxe royale.
- <a id="rules-crown-fief"></a>**Fief de la couronne** : un fief dont le joueur n'a plus de noble passe à
  la couronne, s'il y a un roi. Seul `W G` l'octroie.
- **Mariage et élections** : un noble marié ne peut pas devenir évêque ni
  pape. Il peut devenir roi.
- **Enquête sur un mort** : elle coûte le prix du titre qu'il portait à sa
  mort.

<a id="rules-card-details"></a>

### Cartes

- Deux cartes identiques sur la même région : la première annule la
  calamité, la seconde applique le bonus. Les suivantes sont perdues.
- Deux taxes sur un même fief ne se cumulent pas ; la taxe du seigneur passe
  avant la taxe royale. Si la capitale taxée tombe pendant la saison, la taxe
  est annulée.
- Dîmes concurrentes : l'évêque passe avant les cardinaux, qui passent avant
  le pape. Plusieurs cardinaux se partagent la production.
- Révolte annulée : si une Bonne récolte annule la mauvaise récolte, les
  révoltes en attente sont annulées et la carte revient.
- Les armées neutres perdent une troupe chaque saison où leur case ne les
  nourrit pas.
- Souterrain (évasion) : le noble réapparaît libre sur la capitale de son joueur, sinon
  sur son plus petit château.
- Souterrain (`P SO AAA - BBB`) : l'attaque `AAA A BBB`, le soutien `AAA S BBB`
  ou `AAA S ZZZ - BBB`, ou la manœuvre `AAA M BBB …` passent par mauvais temps,
  quel que soit le temps sur `AAA` et `BBB`. Les autres éléments de l'ordre
  gardent leurs conditions : une origine `ZZZ` de soutien sous mauvais temps
  l'empêche sans souterrain sur `ZZZ A BBB`, et une autre destination de
  manœuvre sous mauvais temps ne reçoit aucune troupe.
- Embuscade : le noble capturé est le premier de la ligne de succession
  parmi ceux de l'armée vaincue.
- Renfort : refusé, carte conservée, si `TER` n'a pas d'armée. Les
  troupes au-delà du plafond sont démobilisées au prochain hiver.
- Ordre de résolution des cartes : Souterrain, puis Assassinat, puis Justice.

---

<a id="rules-worked-example"></a>

## Annexe D — Un tour joué, de bout en bout

**La situation.** Hugues tient ROS, sa capitale, avec 2 troupes et son noble
HUG, et FOU, avec 1 troupe et son noble ODA. Brune tient ATL avec 2 troupes et
son noble MIA. NOR est vide.

<svg viewBox="0 0 540 280" width="100%" role="img" aria-label="ROS et FOU (Hugues) sont adjacents à ATL (Brune), elle-même adjacente à NOR (sans contrôleur, vide)" style="max-width:480px;margin:16px auto;display:block;font-family:system-ui,sans-serif">
  <line x1="90" y1="70" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="90" y1="190" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="300" y1="130" x2="460" y2="130" stroke="#b7a786" stroke-width="2"/>
  <circle cx="90" cy="70" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="76" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ROS</text>
  <text x="90" y="114" text-anchor="middle" font-size="11" fill="#3f6b52">capitale de Hugues</text>
  <text x="90" y="128" text-anchor="middle" font-size="11" fill="#594b3c">2 troupes · HUG</text>
  <circle cx="90" cy="190" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="196" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">FOU</text>
  <text x="90" y="234" text-anchor="middle" font-size="11" fill="#3f6b52">garnison de Hugues</text>
  <text x="90" y="248" text-anchor="middle" font-size="11" fill="#594b3c">1 troupe · ODA</text>
  <circle cx="300" cy="130" r="30" fill="#f3ead9" stroke="#3a5a8c" stroke-width="3"/>
  <text x="300" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ATL</text>
  <text x="300" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">tenu par Brune</text>
  <text x="300" y="188" text-anchor="middle" font-size="11" fill="#594b3c">2 troupes · MIA</text>
  <circle cx="460" cy="130" r="30" fill="#f8f0e2" stroke="#3a5a8c" stroke-width="2" stroke-dasharray="4 3"/>
  <text x="460" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">NOR</text>
  <text x="460" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">sans contrôleur</text>
  <text x="460" y="188" text-anchor="middle" font-size="11" fill="#594b3c">vide</text>
</svg>

**Ce que Hugues écrit.** Ses deux nobles émettent chacun une chaîne :

```text
HUG
ROS A ATL        # attaque ATL depuis ROS
```

```text
ODA
FOU S ROS - ATL  # soutient l'attaque ROS -> ATL
```

**Ce que Brune écrit.** Rien : son armée est Sans Ordre, mais elle se défend
normalement.

**La résolution.** L'attaque pèse 2 troupes + 1 de noble = 3, plus 1 pour le soutien de FOU
(le noble d'une armée soutenante n'ajoute rien), soit 4, contre 2 + 1 = 3 en
défense. Hugues
entre dans ATL. L'armée de Brune recule vers NOR, case vide et non attaquée,
et MIA la suit.

**Le rapport.** Brune, qui a combattu, voit le détail : 4 contre 3, avec le
soutien de FOU. Un joueur extérieur voit seulement qu'ATL a changé de mains.

---

*Crown & Borough s'inspire de [Fief](https://boardgamegeek.com/boardgame/107704/fief)
pour son cadre féodal et de [Diplomacy](https://boardgamegeek.com/boardgame/483/diplomacy)
pour ses ordres simultanés et ses soutiens.*
