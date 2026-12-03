# Règles du jeu — Crown & Borough

> Des familles ambitieuses, un territoire à conquérir, l'histoire à écrire.
> Négocie, trahis, complote pour obtenir titres et honneurs. Méfie-toi des
> poignards cachés dans les fourrés et des alliances de circonstance : la
> politique est parfois plus hasardeuse que la force des armes.

Crown & Borough est un jeu de stratégie médiévale au tour par tour, sur une
carte de territoires. À chaque tour, les joueurs négocient si besoin dans le
chat de la partie — promesses, menaces, alliances —, puis écrivent leurs ordres
en secret, pour aider ou frapper alliés et ennemis. Tout est ensuite résolu
**en même temps**, saison après saison.

---

## L'essentiel pour gagner

![La carte et le poste de commandement au printemps](/rules/fr/overview.webp)

- **On gagne avec des titres.** Chaque fief, la couronne et la papauté
  rapportent 1 point d'influence ; territoires, armées et or ne servent qu'à
  les fonder et les tenir.
- **Fin de partie.** Elle s'arrête quand un joueur ou un couple allié remplit
  les conditions de victoire, sinon au terme du nombre d'années fixé à la
  création de la partie.
- **Tes nobles donnent les ordres.** Chaque noble communique ses ordres à une
  armée par saison : plus de nobles, plus de possibilités.
- **Une grosse armée coûte très cher.** Le coût en vivres double à chaque
  troupe supplémentaire, et une armée coupée de son ravitaillement s'affame.
- **Trois saisons de mouvement, une de gestion.** Printemps, été et automne :
  on déplace et on combat. Hiver : on bâtit, on fonde, on marie et on élit.
- **Le mariage ouvre une victoire à deux.** Un mariage de tête unit deux
  maisons, qui gagnent ensemble.

---

## 1. Une année en quatre saisons

Le nombre d'années d'une partie est fixé à sa création. Chaque année compte
quatre tours : **printemps, été, automne** (les saisons d'action) et **hiver**.

**Mise en place.** Chaque joueur démarre avec :

- une **capitale** : un château sur un territoire non montagneux, avec
  {{starting_resources}} R de stock et une armée de {{starting_troops}}
  troupes ;
- {{starting_nobles}} nobles libres ;
- {{starting_outposts}} avant-postes d'une troupe sur des territoires voisins.

**Une saison d'action**, c'est :

1. tu donnes tes ordres par l'intermédiaire de tes nobles, et tu joues tes
   cartes ;
2. manœuvres et combats sont résolus pour tout le monde en même temps, coups
   fourrés compris ;
3. le contrôle des territoires est mis à jour ;
4. les revenus et l'approvisionnement des armées sont calculés sur ces
   positions finales ;
5. tu retrouves le rapport de tour au début de la saison suivante.

Quand tu as fini, tu **scelles** tes ordres. Le tour est résolu dès que tous
les joueurs ont scellé les leurs (l'hôte peut aussi forcer la résolution).
[Détail en annexe C](#rules-sealing).

**L'hiver** est une saison de gestion : pas de mouvement ni de combat. Tu y
investis, tu fais divers achats, tu tires des cartes, tu maries tes nobles, et
c'est là que se tiennent les élections (évêques, pape, roi). Voir la
[section 5](#rules-winter).

**Ce qui est public, ce qui est secret.** La carte, les armées, les stocks, les
infrastructures et la position des nobles sont visibles par tous. Tes
**intentions** restent secrètes : les autres ne voient que le résultat. Mais
certains jeux de pouvoir — otages, espions… — peuvent livrer à d'autres ce que
tu croyais être le seul à savoir.

> [L'annexe D](#rules-worked-example) déroule un tour complet sur un exemple.

### Lire la carte

![Terrains et frontières de la carte](/rules/fr/map-reading.webp)

*Plaine (GPN, PPR), forêt (CHB, BPP), colline (RVN), montagne (CMB), marécage (BRD, MRY). Les pointillés se franchissent ; les chaînes d'icônes (roseaux entre CHB et BRD, crête entre GPN et CLP, pics entre CMB et RSE) ne se franchissent pas.*

- **Un territoire** porte le nom d'une commune et un code de trois lettres, son
  trigramme (`ROS`, `BOI`…), que les ordres utilisent.
- **Le terrain** se lit aux symboles dessinés sur la case : touffes d'herbe
  pour la **plaine**, arbres pour la **forêt**, arcs pour la **colline**, pics
  pour la **montagne**, roseaux pour le **marécage**. Il nourrit l'armée qui
  s'y trouve (section 4).
- **Une frontière en pointillé** est franchissable : une armée peut la
  traverser pour attaquer ou se déplacer vers la case voisine, d'une case au
  plus par saison, quel que soit le terrain.
- **Une frontière ornée d'icônes** (chaîne de pics, crête hachurée, roseaux
  serrés) est **infranchissable** : les deux cases se touchent, mais aucune
  armée ne passe de l'une à l'autre. L'icône dépend du terrain de part et
  d'autre.
- **Deux territoires qui ne se touchent que par un coin** ne sont pas voisins :
  une icône isolée marque ce point.

---

## 2. Commander : nobles et chaînes

### La chaîne d'ordres

Chaque saison d'action (printemps, été, automne), chaque noble libre ou otage
peut envoyer des ordres à **une armée** de son joueur, même éloignée. Ces
ordres forment une **chaîne**, ou feuille d'ordres, écrite à l'avance : une
ligne par ordre, sous la forme `POSITION SYMBOLE [cibles]` (où est l'armée,
ce qu'elle fait, vers où).

![Deux chaînes en saisie, une attaque et une manœuvre, et leurs flèches sur la carte](/rules/fr/chain.webp)

*Deux chaînes en saisie : une attaque (flèches `A`) et une manœuvre (flèches `M`), tracées sur la carte.*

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
> | Printemps | `ROS A BOI` : l'armée attaque BOI, une case vide, et s'y installe. | `ROS A BOI` : <span style="color:#b3261e">l'attaque échoue</span> (défenseur trop fort, égalité), ou l'armée est délogée. Elle n'est pas en BOI. |
> | Été | `BOI A ATL` : elle attaque ATL et y entre. | <span style="color:#b3261e">`BOI A ATL` : invalide, l'armée n'est pas en BOI. La chaîne est abandonnée.</span> |
> | Automne | `P ATL` : elle pille ATL. | *Sans ordre : l'armée reste sur place.* |

**Boucles.** Une ligne entre parenthèses, `(…)`, est retentée chaque saison
au lieu de casser la chaîne, jusqu'à ce que la boucle prenne fin ; la chaîne
passe alors à l'ordre suivant. La fin dépend de l'ordre (dernière colonne du
tableau ci-dessous).

```orders
(ROS A BOI)   # retente BOI chaque saison jusqu'à réussir
BOI A ATL     # puis attaque ATL
```

Si l'attaque échoue au printemps puis à l'été, elle est retentée ; elle
réussit à l'automne, et `BOI A ATL` est joué au printemps suivant.

### Les ordres

| Ordre | Syntaxe | Effet | Fin de la boucle `(…)` |
|---|---|---|---|
| Attaque | `XXX A YYY` | Entre sur `YYY` adjacente, en combattant si besoin. Une armée qui attaque ne reçoit aucun soutien défensif. | À la première réussite. |
| Soutien défensif | `XXX S YYY` | Renforce l'armée qui reste sur `YYY`, à condition qu'elle n'attaque pas. Annulé si `XXX` subit une attaque. | Quand l'armée soutenue quitte `YYY` (déplacée ou délogée). |
| Soutien offensif | `XXX S YYY - ZZZ` | Renforce l'attaque de `YYY` vers `ZZZ`. `XXX` doit être adjacente à `ZZZ`. Annulé si `XXX` subit une attaque (sauf depuis `ZZZ`). | Quand l'attaque soutenue réussit, ou qu'il n'y a plus d'armée sur `YYY`. |
| Manœuvre | `XXX M DEST1 DEST2 …` | Répartit l'armée entre des destinations, sans combattre ([détail en annexe C](#rules-maneuver)). | Quand tous ses groupes sont livrés. |
| Pillage | `P XXX` | Dégrade l'infrastructure de la case et rapporte {{pillage_bonus}} R. Sans infrastructure pillable, l'ordre est invalide. | Dès le premier pillage réussi. |
| Transfert | `XXX T YYY N` | Envoie `N` R pris sur le stock de la case de l'armée, par le [réseau de ravitaillement](#rules-supply-network). | Quand le stock ne suffit plus (il envoie alors ce qui reste). |

L'essentiel à retenir :

- **Une attaque** vise une case voisine par une frontière franchissable. Une
  armée qui attaque ne reçoit aucun soutien défensif, même si son attaque
  échoue.
- **Un soutien** renforce une armée de n'importe quel joueur. Il est annulé si
  l'armée qui soutient subit une attaque (même si elle échoue), est délogée ou
  affamée. Le détail des soutiens en boucle est en annexe C.
- **Une manœuvre** répartit une armée en groupes, sans combattre.
  - Chaque destination s'écrit `TER/N` (N troupes), `TER+` (toutes les troupes
    restantes) ou `TER` seul (une troupe). Les troupes non affectées restent
    sur place.
  - Les groupes partent en fin de tour. Une attaque sur la case de départ
    n'annule pas la manœuvre : les troupes restantes défendent la case.
  - Un groupe reste sur sa case de départ si sa destination est tenue par
    l'ennemi ou disputée. Une armée délogée bat en retraite en entier et ne
    manœuvre pas.
  - La chaîne suit le groupe de la dernière destination listée. Exemples et
    détails en [annexe C](#rules-maneuver).
- **Un transfert** envoie des ressources du stock de la case de l'armée vers
  un château, un village ou une armée, tant qu'un chemin existe dans le
  [réseau de ravitaillement](#rules-supply-network). Une armée adverse sur le
  trajet le bloque. Une armée qui transfère ne fait rien d'autre ce tour-là.

Les détails (manœuvres, nobles, plafonds de transfert, cas limites) sont en
[annexe C](#rules-edge-cases).

---

## 3. Combattre

### Ce qui déclenche un combat

Une case ne porte jamais qu'une seule armée. Une armée qui **attaque** une case
voisine occupée par une autre armée déclenche un combat ; vers une case libre,
elle ne fait qu'avancer.

Les armées des cases voisines de la case attaquée peuvent **soutenir** l'une
des deux : l'attaquant (soutien offensif) ou le défenseur (soutien défensif).
Leur force s'ajoute à celle de l'armée soutenue.

![Une attaque soutenue contre une défense soutenue, tracées sur la carte par deux maisons](/rules/fr/combat.webp)

> **Exemple.** Rouge ordonne `GRA A FRM` : l'armée de 2 troupes de
> Grandval attaque Fromentval, tenue par 2 troupes bleues. Rouge la soutient
> avec l'armée de 2 troupes de Ravincourt (`RVT S GRA - FRM`) ; bleu soutient
> la défense avec l'armée de 2 troupes de Prérond (`PRT S FRM`). Un noble
> accompagne chacune des armées de Grandval, Ravincourt et Prérond ; Fromentval
> n'en a pas. Chaque soutien vaut 2 troupes + 1 de noble = `+3`.

![Deux attaques à égalité sur Fromentval, tracées sur la carte](/rules/fr/combat-tie.webp)

> **Exemple (deux attaques à égalité).** Fromentval est vide. Rouge ordonne `GRA A FRM` (1 troupe de
> Grandval) avec le soutien `RVT S GRA - FRM` (1 troupe de Ravincourt) :
> l'attaque pèse 1 + 1 = **2**. Bleu ordonne `PRT A FRM` (2 troupes de
> Prérond) : **2** aussi. Aucun noble n'est présent. Égalité : personne
> n'entre à Fromentval, les armées restent sur place.


### Qui l'emporte

La **force** d'une armée, en attaque comme en défense, est la somme de :

- sa taille en troupes ;
- **+{{noble_command_bonus}}** si un de tes nobles libres l'accompagne ;
- la taille de chaque armée qui la soutient (bonus de noble compris) ;
- en défense seulement, **+{{castle_defense_bonus}}** avec un château ou un
  village fortifié actif, **+{{city_defense_bonus}}** avec une cité (le
  château d'une capitale de fief).

La plus forte l'emporte si elle est seule en tête. En cas d'égalité, **avantage
à la défense** : l'armée attaquante reste sur place. L'armée vaincue est
**délogée** : elle bat en retraite (voir ci-dessous) et l'attaquante entre sur
sa case.

> **Exemple (victoire de l'attaque).** À Grandval, l'attaque pèse 2 troupes
> + 1 de noble + 3 de soutien = **6**. À Fromentval, la défense pèse 2 troupes
> + 3 de soutien = **5**. L'attaque l'emporte : l'armée de Fromentval est
> délogée et l'armée de Grandval y entre.

> **Exemple (égalité).** Si le noble de Ravincourt est absent, son soutien ne
> vaut plus que `+2` et l'attaque pèse 5, comme la défense : avantage à la
> défense, l'armée de Grandval reste sur place.


- Plusieurs attaques à égalité sur une même case : aucune n'y entre.
- Deux armées qui s'attaquent mutuellement : la plus forte déloge l'autre.
- Des attaques en cercle (A→B, B→C, C→A) réussissent toutes si rien ne s'y
  oppose.
- Attaquer ta propre armée est un combat comme un autre. Deux de tes armées
  qui s'attaquent mutuellement échouent toutes les deux.
- Entrer sur une case en change le contrôle : voir [Contrôle et
  occupation](#rules-control).

### Battre en retraite

Une armée **délogée**, chassée de sa case par une attaque victorieuse, recule
en entier vers une case voisine. Une attaque qui échoue ne bouge pas. Ordre de
préférence :

1. une case vide **ancrée** chez toi (membre de l'un de tes fiefs, ou ta
   capitale), même si elle est attaquée ce tour ;
2. une autre case vide, sans château actif, non attaquée ce tour ;
3. une de tes armées voisines, qui l'absorbe : elle gagne `N − 1` troupes (1 si
   l'armée vaincue n'en a qu'une), donc une troupe se perd dans la fusion
   (d'abord les armées non affamées, puis la plus petite).

Sans destination possible, l'armée est **détruite** (le sort de ses nobles est
décrit plus bas). Les départages sont en annexe C.

> **À noter.** Tous les combats du tour sont résolus en même temps, retraites
> comprises. Deux armées délogées dont la seule issue est la même case vide sont
> donc détruites si elles appartiennent à des joueurs différents.

### Les nobles et les armées

Un noble accompagne toujours une armée, qui lui sert d'escorte et qu'il suit
dans tous ses mouvements. Tant qu'un noble libre l'accompagne, l'armée gagne
**+{{noble_command_bonus}}** de force, une seule fois : plusieurs nobles sur une
même armée ne cumulent pas le bonus. Les nobles ne comptent ni dans les pertes
ni dans le ravitaillement.

Quand une armée est **détruite**, ses nobles sont capturés et deviennent les
otages de l'armée d'un autre joueur qui tient la case ; sinon, ils meurent.

Un noble peut envoyer des ordres à n'importe quelle armée de son joueur
(section 2), mais seul celui qui l'accompagne lui donne le bonus.

---

## 4. Nourrir ses armées

### Le coût d'une armée

Le ravitaillement est calculé **à la fin de chaque saison d'action**, jamais
en hiver. Une armée de `N` troupes demande `{{cost_base}}^(N − 1)` rations :

| Taille | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

### D'où vient la nourriture

1. **Le terrain de la case** nourrit l'armée qui s'y trouve : plaine
   {{ration_terrain.plain}}, forêt {{ration_terrain.forest}}, colline
   {{ration_terrain.hill}}, montagne {{ration_terrain.mountain}}, marécage
   {{ration_terrain.swamp}}.
2. **Le reste vient de tes sources** : tes châteaux, tes villages, tes caches
   (une case qui garde du stock) et tes moulins isolés. Elles nourrissent les
   armées situées à **{{supply_range}} cases** ou moins. Chacun de tes dépôts
   de vivres sur le trajet ajoute {{depot_range_bonus}} cases. Seule une
   armée adverse arrête le flux.

<a id="rules-supply-network"></a>

**Le réseau de ravitaillement** est l'ensemble des cases que le flux de vivres
atteint depuis une source : jusqu'à {{supply_range}} cases, plus
{{depot_range_bonus}} par dépôt de vivres sur le trajet, sans jamais traverser
une armée adverse. Il sert aussi aux transferts : l'ordre `T` expédie des R du
stock de la case de l'armée vers un château, un village ou une armée, tant
qu'un chemin existe dans le réseau.

![Fiche d'un territoire : ressources, armée, nobles présents](/rules/fr/territory.webp)

Sélectionne une armée ou une source pour voir sa ligne ou sa zone de
ravitaillement. Le résumé du trésor affiche le risque de famine prévu.

### Revenus et production

- **Revenu territorial.** Chaque territoire contrôlé rapporte
  {{territory_income}} R par saison d'action, plus {{village_income}} R par
  niveau de village. Ce revenu va à la capitale de son fief, sinon à ta
  capitale. Il n'est jamais intercepté.
- **Moulin.** Un moulin de niveau `N` produit `N` R par saison d'action. Il
  verse sa production à ton château voisin, sinon à ton village voisin, sinon
  la garde sur sa propre case.
- **Village.** Un village a un niveau de 0 (ruine) à {{village_max_level}}.
  Neutre, il remplit son propre stock, que tu récupères en le prenant.

### La famine

Une armée qui manque de rations est **affamée** jusqu'au ravitaillement
suivant. Sa **valeur ravitaillée** `s` est la plus grande taille qu'elle
aurait pu nourrir. Une armée affamée :

- se défend à la force `s − 1`, sans bonus de noble ;
- **ne peut ni attaquer, ni soutenir, ni transférer** (elle peut recevoir un
  transfert) ;
- peut être visée par une carte Révolte (section 8).

Si elle a encore faim au ravitaillement suivant, elle pille d'abord
l'infrastructure de sa case. Si ce n'est pas assez, elle **perd des troupes**
jusqu'à revenir à `s`. À `s = 0`, elle disparaît et ses nobles meurent avec
elle.

> **Bon à savoir.** Tu as toujours une saison complète pour réagir :
> rapproche l'armée d'une source, divise-la, ou envoie-lui des vivres. Les
> groupes nés d'une manœuvre restent affamés jusqu'au ravitaillement
> suivant, mais chacun, plus petit, se nourrit plus facilement.

### Infrastructures et pillage

Une case porte une seule infrastructure. Un château, un village fortifié et un
dépôt de vivres ne fonctionnent que s'ils sont **actifs** : membres d'un fief,
capitale d'un joueur, ou tenus par une armée. Sinon ils sont **inertes**.

| Infrastructure | Rôle | Si elle est pillée |
|---|---|---|
| Château | Défense +{{castle_defense_bonus}}, source, reçoit le revenu | Il tombe en ruine |
| Village | Source, revenu +{{village_income}} R par niveau | Il perd 1 niveau (0 = ruine) |
| Village fortifié | Comme un village, plus la défense d'un château | Sa muraille tombe |
| Moulin | `N` R par saison | Il perd 1 niveau, et disparaît au niveau 1 |
| Dépôt de vivres | Portée +{{depot_range_bonus}} | Il disparaît |

Une ruine ne peut pas être pillée et ne produit rien. Le stock d'une
infrastructure pillée s'ajoute au butin du pilleur.

---

<a id="rules-winter"></a>

## 5. L'hiver : bâtir et investir

![Le panneau des ordres d'hiver](/rules/fr/winter.webp)

L'hiver, tu remplis une feuille d'ordres directs, sans chaîne. Les principaux
investissements :

| Pour… | Ordre | Coût |
|---|---|---|
| Recruter une troupe | `R T XXX` | {{costs.troop}} R |
| Construire ou améliorer un moulin | `C M XXX` | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| Construire un château, ou fortifier un village | `C C XXX` | {{costs.castle}} R |
| Construire un dépôt de vivres | `C D XXX` | {{costs.supply_depot}} R |
| Fonder un fief | `T F NNN XXX YYY ZZZ…` | {{costs.fief_per_territory}} R par territoire |
| Scinder un fief | `T F NNN XXX YYY ZZZ…` sur des territoires d'un de tes fiefs | {{costs.split_per_territory}} R par territoire détaché |
| Annexer un territoire à un fief | `T X NNN XXX YYY` | {{costs.annex_per_territory}} R |
| Monter un fief d'un rang | `T R NNN XXX` | {{costs.rank_per_territory}} R par territoire |
| Renoncer à une prétention | `T C HHH` | gratuit |
| Renoncer à un titre exilé ou usurpé | `T D NNN XXX` | gratuit |
| Désigner ta capitale | `E C XXX` | gratuit |
| Envoyer des R à un autre joueur | `G XXX YYY N` | gratuit |

La liste complète est en annexe B. Ce qu'il faut savoir :

- **On paie sur place, puis au plus proche.** Le coût est pris sur le stock de
  la case visée, puis sur tes sources les plus proches. Si le total ne suffit
  pas, l'ordre est refusé sans rien prélever.
- **On ne bâtit que chez soi.** Le territoire doit être contrôlé par toi, et
  non occupé par l'ennemi.
- **Les dons passent en premier.** Tous les ordres `G` sont payés avant les
  autres ordres de gestion, et les R donnés n'arrivent qu'une fois tous les `G`
  payés : un don finance les dépenses de son destinataire, mais ne peut pas
  être redonné le même hiver.
- **Les stocks fondent en hiver.** Chaque château, village et moulin ne garde
  que son stock divisé par {{winter_stock_divisor}}, arrondi au supérieur
  (5 R deviennent 3 R). Les dépôts gardent tout. Ce qui reste est ensuite
  rapatrié vers ta capitale, en laissant au plus {{village_stock_cap}} R dans
  chaque village et {{castle_stock_cap}} R dans chaque château.
- **La prospérité naît des pertes.** Chaque tranche de
  {{prosperity_loss_threshold}} R perdue pendant l'hiver, sur toute la carte,
  fait naître ou grandir un village près de là où le stock a été perdu.

Les ordres d'hiver se résolvent par étapes, dans un ordre fixe : sanctions du
pape, ordres royaux, gestion, enquêtes et procès déposés, dissolutions,
mariages, élections, investiture, fin d'hiver, puis les jugements et les
assassinats. Le détail est en annexe B.

---

## 6. Nobles, fiefs et couronne

<a id="rules-noble-deck"></a>

### Le deck de nobles

Les nobles se piochent dans un **deck commun** à tous les joueurs, qui mêle
des cartes de noble (un prénom, un sexe) et des cartes de dignité.

- **Piocher** : `T N`, une fois par hiver.
- **Recruter** : `R N CCC XXX` fait apparaître le noble de la carte `CCC` sur
  `XXX`, qui doit être un château ou un village à toi, avec une de tes armées.
  Le noble peut donner des ordres à partir de la saison suivante. Il arrive
  avec l'armée : si cette armée reçoit un ordre de déplacement (manœuvre
  comprise) la même saison, le noble la suit, selon ses marqueurs de noble
  s'il en a, sinon jusqu'au dernier territoire de la manœuvre.
- **Plafond** : tu possèdes au plus {{noble_limit}} nobles vivants. Chaque
  bâtard relève ce plafond de 1, jusqu'à {{noble_limit_max}}.
- **Main** : {{special_orders.hand_limit}} cartes au plus, tous decks
  confondus. `D C CCC` défausse une carte.

Les cartes de noble (`R N`), de prétention (`C N`) et de dignité (`D N`) se
jouent en toute saison : au printemps, en été et en automne, tu les écris dans
la zone des ordres spéciaux ; en hiver, sur la feuille d'hiver. Elles prennent
effet au début du tour, avant les mouvements.

### Otages et prisonniers

Un noble capturé devient **otage** de l'armée qui l'a pris. Un bâtard va
directement au **donjon**. En hiver, le geôlier peut basculer un prisonnier
entre otage et donjon (`O N` / `P N`), le céder ou le rendre (`H N`).

- Un **otage** peut toujours émettre une chaîne pour son joueur, mais son
  geôlier la lit.
- Au **donjon**, il ne commande rien, et ses dignités et ses titres
  religieux sont suspendus.

### Les fiefs

Un **fief** se fonde l'hiver avec `T F` : au moins 3 territoires contrôlés et
contigus, dont le premier, la **capitale**, porte un château. Son titre suit
sa taille : **baronnie** (3), **comté** (4), **marquisat** (5), **duché** (6
et plus). Le château de la capitale devient une **cité**.

- Un fief vaut **1 point d'influence**, quel que soit son rang.
- Ses membres restent à toi même occupés. Seule la conquête de sa capitale le
  fait tomber (section 3).
- Tu l'agrandis avec `T X` et le fais monter d'un rang avec `T R`, une fois
  par hiver.
- Tu peux le **scinder** avec `T F NNN XXX YYY ZZZ…` : le groupe détaché
  (3 territoires connexes ou plus, à l'exclusion de la capitale du fief) forme
  un nouveau fief dont `XXX`, un château, devient la capitale (une cité), pour
  {{costs.split_per_territory}} R par territoire détaché. Le nouveau fief doit
  avoir un titre strictement inférieur à celui du fief d'origine (un comté
  donne un fief de 3 territoires, un marquisat de 3 ou 4, un duché de 3 à 5),
  et le fief d'origine garde au moins 3 territoires connexes. Le titre du fief
  d'origine ne change pas.
- Si son titulaire meurt, le fief devient **vacant** et reste à ton joueur.
  Il produit et compte toujours. Désigne un nouveau titulaire avec `T A`,
  sinon le premier noble de ta lignée le reçoit en fin d'hiver. Un fief vacant
  conquis passe au conquérant, toujours vacant.

**Conquérir un fief.** Seule une armée qui porte un **noble libre** (ni otage ni
prisonnier) prend la capitale d'un fief ; sans noble, elle l'occupe. Le fief
passe tout entier à son joueur : le noble devient **usurpateur** et l'ancien
titulaire **exilé**, dont le titre est sans effet. Reprendre la capitale
avec une armée, noble ou non, restaure l'exilé. `T D NNN XXX` renonce
gratuitement à un titre exilé ou usurpé. Détails dans la FAQ.

**La ligne de succession** est l'ordre de recrutement de tes nobles, les
bâtards toujours en dernier. Un noble ne reçoit un titre que si les nobles
**du même sexe** placés avant lui détiennent déjà un titre au moins
équivalent. Le clergé ne bloque personne.

<a id="rules-control"></a>

### Contrôle et occupation

- **Hors fief**, une case est à toi tant qu'une de tes armées y stationne ;
  elle redevient neutre dès qu'elle part.
- **Un fief est solide.** Ses membres restent à toi même occupés par l'ennemi.
  Seule la conquête de la **capitale du fief** le fait tomber, et il y faut
  une armée accompagnée d'un noble libre (voir « Les fiefs » ci-dessus). Sans noble,
  l'armée occupe la capitale sans la prendre.
- **Une case occupée par l'ennemi** ne sert ni de source ni de dépôt et
  n'accepte aucun investissement d'hiver. Son revenu continue de te revenir.
- **Ta capitale** reste à toi, même vide.

### Mariages et alliances

![L'arbre de lignée et alliances](/rules/fr/lineage.webp)

Deux nobles libres et célibataires, de sexe différent et de deux joueurs
différents, se marient l'hiver si **chaque joueur** écrit l'ordre :
`M N NNN MMM` d'un côté, `M N MMM NNN` de l'autre. Sans réciproque, le
mariage est refusé.

Un évêque, un cardinal ou le pape ne peut pas se marier tant qu'il garde son
titre. Les mariages se concluent avant les élections : un homme à la fois
fiancé (ordre réciproque) et candidat est marié d'abord, sa candidature est
rejetée et les voix qui le soutenaient sont perdues.

Chaque mariage a un **poids** : celui de l'époux le plus faible, d'après son
rang dans la lignée et son titre, plus 1 pour chaque autre mariage entre les
deux mêmes maisons.

- **Le mariage de tête** est celui de plus grand poids pour les deux
  maisons. Il forme une **alliance complète** : les deux scores
  s'additionnent pour une **victoire commune**, mais aucune des deux maisons
  ne peut gagner seule.
- **Les autres mariages** sont des **mariages d'influence** : chaque maison
  gagne autant de points que les titres détenus par le conjoint de l'autre
  maison : 1 par fief dont il est titulaire, +1 s'il est roi.
- Le mariage d'un bâtard n'est pas une alliance.

La vue **Lignée et alliances** montre les familles, les mariages, les
prétentions, et propose un simulateur de victoire.

<a id="rules-claims"></a>

### Prétentions (Claims)

Un de tes nobles recruté pendant un mariage entre l'un des tiens et le noble
`CCC` d'un autre joueur peut réclamer les titres de `CCC` : `C N HHH CCC`, avec une
carte de prétention (`CLM`). À la mort de `CCC`, ses fiefs passent au premier
héritier vivant, du Claim le plus ancien au plus récent. Un Claim est public.

- Si la capitale du fief porte, à la mort de `CCC`, une armée avec un noble
  libre (garnison de l'ancien propriétaire comprise), ce noble usurpe le fief et
  l'héritier reçoit le titre **exilé** ; sinon l'héritier devient titulaire.
- `T C HHH` renonce gratuitement à un Claim : la carte retourne à la défausse.
  Détails dans la FAQ.

<a id="rules-dignities"></a>

### Les dignités

Une carte de dignité se joue avec `D N NNN CCC` sur n'importe quel noble, le
tien ou un autre. Une dignité ne rapporte aucun point d'influence : elle vaut
par ses effets.

- **Le bâtard** (`BAS`) se joue sur tout noble. Il relève ton plafond de
  nobles, ferme la ligne de succession, ne peut pas être roi, et son mariage
  n'est pas une alliance.
- **Les dignités de dame** ne se jouent que sur une dame, qui en porte au plus
  une visible et une cachée. Une dignité **bloquée** interdit le mariage ; une
  dignité **libre** le permet.

| Dignité | Code | Mariage | Effet |
|---|---|---|---|
| D'Arc | `ARC` | Bloquée | +1 de force à l'armée qu'elle commande. |
| Châtelaine | `CTL` | Libre | Dans un château, révèle les ordres émis sur son fief. |
| Abbesse | `ABB` | Bloquée | Liée à une région : révèle les chaînes émises dans cette région. |
| Herboriste | `HRB` | Bloquée | Protège de la peste sa case et ses voisines ; son armée mange 2 rations de moins. |
| Astrologue | `AST` | Libre | Montre les 3 prochaines calamités ; `V C NNN I` en raye une par hiver. |
| Chevalier d'Éon | `EON` | Libre (célibataire) | Cachée : la dame se présente comme un homme. |
| Correspondante | `COR` | Libre | Cachée : otage d'un joueur, révèle tous ses ordres. |
| Espionne | `ESP` | Libre | Cachée : otage d'un joueur, révèle toute sa main. |
| Empoisonneuse | `EMP` | Libre | Cachée : les armées adverses de sa région mangent 1 ration de plus. |
| Sorcière | `SOR` | Libre | Cachée : `S R` oriente une calamité vers sa région. |

Les dignités cachées ne sont connues que de leur joueur, jusqu'à ce qu'une
enquête, une capture ou un procès les révèle. Les règles fines de chaque
dignité sont en annexe C.

### La couronne

**Le roi** est un homme, non bâtard, qui ne peut pas être pape. La couronne
vaut **1 point d'influence**, en plus de ses fiefs. Le roi règne à vie et
garde ses pouvoirs s'il est otage. S'il est au donjon, la **reine** exerce
la régence à sa place.

- **Ordres royaux** (`W X`, `W R`, `W F`, `W G`) : autoriser l'annexion d'un
  territoire d'un autre fief, rendre gratuite une montée de rang ou une
  fondation de fief, octroyer un fief de la couronne. Chaque type sert au plus
  {{royal.orders_per_winter}} fois par hiver.
- **Rente royale** : 1 R par fief de la carte à chaque saison d'action ; la
  reine en touche la moitié.
- **Taxe royale** : la carte Impôts jouée par le roi sur un fief qui n'est pas
  le sien (section 8).

**Élire un roi.** Si le trône est vacant, que 3 nobles titrés au moins
peuvent voter et que le clergé peut oindre, une élection s'ouvre. Présente un
candidat avec `K R NNN` (un homme, libre ou otage, détenteur d'un fief, non excommunié, ni évêque, ni cardinal, ni pape),
puis vote avec `V R NNN`. Chaque noble titré donne une voix à son joueur.
L'élu doit être seul en tête, avec **3 voix au moins**, dont l'**onction** :
deux voix d'évêques, ou une voix de cardinal ou de pape.

**À la mort du roi**, son premier héritier de Claim éligible reçoit la
couronne. Sinon, la reine assure la régence et le trône est vacant.

---

## 7. L'Église

![Le marque-page Royaume : pape, cardinaux et évêques](/rules/fr/realm.webp)

La carte est divisée en **évêchés**, les mêmes régions que celles des
calamités. La **papauté** vaut **1 point d'influence** ; les évêques et les
cardinaux ne rapportent aucun point, mais ils donnent des voix et des
pouvoirs.

### Évêques

Un évêché sans évêque ouvre une élection en hiver dès que **chacun de ses
villages et châteaux** est tenu par un joueur.

- **Candidature** : `K E NNN BBB`, où `BBB` est le chef-lieu de l'évêché. Le
  candidat est un homme célibataire, non excommunié, libre ou otage (pas au cachot).
- **Vote** : `V E NNN BBB`. Ton joueur pèse 1 voix par village ou château tenu dans
  l'évêché (2 pour le chef-lieu), plus 1 par évêque, 2 par cardinal, 3 pour
  le pape et 1 par abbesse de cet évêché.
- Le mieux placé l'emporte, s'il est seul en tête. Sinon, le siège reste
  vacant jusqu'à l'hiver suivant.

### Cardinaux et pape

Un **cardinal** est un évêque promu, de deux façons : par la carte `CAR`
(`D N NNN CAR`), effective aussitôt, ou par l'achat `N C NNN` pour
{{religion.cardinal_cost}} R, effectif à la fin de l'hiver. Le nombre de
cardinaux est plafonné selon le nombre de joueurs.

Dès que 2 cardinaux sont en jeu et que le trône pontifical est vide, un
**conclave** s'ouvre. Les candidats sont des évêques ou des cardinaux
(`K P NNN`). Seuls les cardinaux votent, avec une voix chacun (`V P NNN`).
L'élu doit obtenir **plus de la moitié** de tous les cardinaux.

Un titre gagné en hiver ne sert qu'à partir de l'hiver suivant. Un titre
religieux se perd à la mort ou par excommunication, jamais par capture.

### Les pouvoirs de l'Église

| Pouvoir | Qui | Ordre | Effet |
|---|---|---|---|
| Excommunier / lever | Pape | `X E NNN` / `X L NNN` | Prive le noble de vote et de candidature ; un évêque ou un cardinal perd son titre. Une par hiver, un excommunié à la fois par joueur. |
| Enquêter | Cardinal ou pape | `Q HHH NNN` | Révèle à tous la dignité cachée de `NNN`, et à toi seul le commanditaire d'un assassinat. Coûte de 1 à 5 R selon le rang de la cible. |
| Procès | Deux cardinaux | `J HHH NNN` chacun | Exécute une dame non mariée qui porte une dignité (hors Abbesse), un excommunié ou un commanditaire d'assassinat. Le roi y échappe. |
| Dissoudre un mariage | Pape, à la demande d'un époux | `X D NNN` des deux côtés | Les époux redeviennent célibataires. |
| Dîme | Évêque, cardinal ou pape | `P DI HHH XXX` | Carte Impôts : détourne la production des moulins d'un évêché (section 8). |
| Apaiser une révolte | Ecclésiastique ou abbesse | `P AG HHH TER` / `P AP HHH TER` | Retire une armée rebelle (section 8). |

---

## 8. Cartes spéciales et calamités

Les cartes se jouent au printemps, en été ou en automne, dans le champ
**cartes spéciales**, sans noble. Elles sont résolues avant les ordres
d'armée. En hiver, ta main se complète d'elle-même, jusqu'à
{{special_orders.draw_orders_limit}} cartes par hiver tous decks confondus.

Le deck grandit avec la table : il compte
{{special_orders.bonus_cards_base}} + {{special_orders.bonus_cards_per_player}} × joueurs
cartes bonus et {{special_orders.calamity_cards_base}} +
{{special_orders.calamity_cards_per_player}} × joueurs calamités.

| Joueurs | Cartes bonus | Calamités | Deck | Calamités max par saison |
|---|---|---|---|---|
{{special_orders.deck_rows}}

Les cartes bonus que les joueurs gardent en main ne sont plus dans la pioche :
le deck est calibré pour qu'il reste toujours des cartes bonus à piocher. Le
nombre de calamités programmables par saison augmente d'un tous les
{{special_orders.slot_players_per_extra}} joueurs. Chaque type de carte figure au
moins une fois dans le deck, même à petite table.

<a id="rules-calamities"></a>

### Les calamités

| | Calamité | Effet sur sa région |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Peste | Divise les armées par {{special_orders.effects.plague_army_divisor}} et peut tuer des nobles. |
| <img src="/icons/raining.svg" width="22" alt=""> | Mauvais temps | Bloque les mouvements qui partent de la région ou y entrent (sauf les armées qui restent en place et les soutiens défensifs) ; les moulins ne produisent rien. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Mauvaise récolte | Supprime les rations de terrain et le revenu territorial. |

Une calamité piochée est programmée pour l'année suivante, dans la limite des
places de chaque saison (voir le tableau ci-dessus). Elle est annoncée dès son tirage, et le **présage du printemps**
révèle la saison et la région de toutes les calamités de l'année.

<a id="rules-bonus-cards"></a>

### Les cartes bonus

| | Carte | Ordre | Effet |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Beau temps | `P BT XXX` | Annule le mauvais temps ; sinon, double la production des moulins de la région. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Bonne récolte | `P RA XXX` | Annule la mauvaise récolte ; sinon, double les rations et le revenu de la région. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Révolte | `P RE TER` | Lève des rebelles, ou retourne une armée affamée (voir ci-dessous). |
| | Impôts | `P TX …` / `P DI …` | Taxe seigneuriale, taxe royale ou dîme. |
| | Souterrain | `P SO …` | Fait évader un noble, ou fait ignorer les murailles à une attaque. |
| | Embuscade | `P EM AAA BBB` | Si l'attaque gagne, capture un noble de l'armée vaincue. |
| | Assassinat | `P AS HHH NNN` | Tue `NNN`, en secret. Jouable aussi en hiver. |
| | Justice | `P JU HHH` | Exécute `HHH` s'il a commandité un assassinat. Jouable aussi en hiver. |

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

- **Taxe seigneuriale** (`P TX XXX`, ou `P TX HHH XXX` par le titulaire) :
  double le revenu territorial d'un de tes fiefs pendant la saison.
- **Taxe royale** (`P TX KKK XXX`, par le roi) : crée pour toi le même
  montant que le revenu d'un fief qui n'est pas le tien.
- **Dîme** (`P DI HHH XXX`, ou `P DI HHH` pour le pape sur tous les
  évêchés) : détourne vers ta capitale la production des moulins de
  l'évêché. Un évêque ne la lève que sur son propre évêché ; un cardinal
  peut la lever sur n'importe quel évêché, même celui d'un autre joueur, sans
  que le suzerain du fief qui le contient puisse s'y opposer. En revanche,
  si l'évêque de l'évêché lève lui-même la dîme, il passe avant les
  cardinaux. Une dîme s'écrit toujours `DI`, jamais `TX`.

Toute taxe rend le fief ou l'évêché éligible à la Révolte pendant deux
saisons.

**Apaisement.** Un ecclésiastique retire une armée rebelle, sans carte, une
fois par saison :

- `P AG HHH TER`, le rite gratuit, dans sa région : un d6 réussit sur 1 à 3,
  échoue sur 4 ou 5, et tue l'ecclésiastique sur 6 ;
- `P AP HHH TER`, l'apaisement payant et sans risque :
  {{religion.appeasement_cost_base}}^taille R.

**Assassinat et Justice.** L'assassinat n'est pas signé : seuls le
commanditaire et ceux qui enquêtent sur la victime ou le commanditaire
connaissent le coupable. Justice ne frappe que juste : jouée sur un innocent,
elle est perdue.

**Rumeurs.** Le rapport signale, sans nommer personne, les cartes qui
circulent dans les mains.

---

## 9. Fin de partie et victoire

![Le panneau des scores et l'objectif de chacun](/rules/fr/scores.webp)

**Influence.** Ton score d'influence est la somme :

- de tes **titres** : 1 point par fief (vacant compris), 1 pour la couronne
  et 1 pour la papauté ;
- de tes **mariages d'influence** : les titres détenus par le conjoint de chaque maison
  alliée par un mariage secondaire ;
- de l'influence de ton **allié de tête**, si tu en as un.

Les dignités, les évêchés, les cardinalats, les territoires, les armées et
les ressources ne rapportent rien.

**Objectif.** Il dépend du nombre de joueurs, et s'affiche dans le panneau des
scores.

| Joueurs | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Seul | 3 | 5 | 6 | 8 | 9 | 11 | 12 |
| En alliance de tête | — | 6 | 8 | 9 | 11 | 13 | 15 |

**Fin de partie.** La partie s'arrête après le tour où :

- un joueur sans alliance de tête atteint l'objectif solo ;
- ou un couple allié atteint ensemble l'objectif d'alliance ;
- ou un seul joueur reste en lice ;
- ou la dernière année est jouée. Le meilleur score l'emporte alors.

**Victoire.** Le gagnant, ou le couple gagnant, obtient une **victoire
majeure**. Parmi les maisons liées au vainqueur par des mariages, celle du
lien le plus fort obtient une **victoire mineure**, sauf égalité. Les autres
échouent. Les
égalités se départagent par la victoire solo, puis le score, la couronne et
le nombre de territoires. Les ex æquo restants gagnent ensemble.
Une partie où personne ne détient de titre n'a aucun vainqueur.

**Élimination.** Un joueur qui n'a plus ni fief, ni capitale, ni armée est
éliminé. Ses nobles seuls ne le maintiennent pas en jeu.

---

## 10. Messages entre maisons

Le chat de la partie permet aux maisons de s'écrire sans passer par les
ordres. Il n'existe qu'en partie online : il est absent en hotseat.

- **Les canaux.** Le **salon public** réunit toutes les maisons. Une
  **conversation privée** relie deux maisons, et chaque paire de maisons n'en
  a qu'une ; il n'y a pas de groupe. Tu peux ouvrir une nouvelle conversation
  avec toute maison encore en jeu, et continuer celles qui existent même si
  l'interlocutrice est éliminée. Un joueur éliminé peut toujours écrire.
- **La signature.** Chaque message est signé du nom de ta maison, avec son
  blason et sa couleur. Ton compte n'apparaît jamais.
- **Qui lit quoi.** Tout le monde lit le salon public. Une conversation privée
  n'est lue que par ses deux maisons. L'**hôte qui ne joue aucune maison**,
  l'observateur, lit le salon et toutes les conversations privées, sans y
  écrire : si tu joues dans une partie, sache que ce que tu écris en privé
  peut être lu par cet hôte. Un hôte qui joue une maison lit comme les autres.
- **Historique et non-lus.** L'historique est conservé ; les 50 derniers
  messages s'affichent, et tu peux charger les plus anciens. Dans la liste des
  canaux, chaque canal qui contient des messages non lus porte une pastille
  aux couleurs de la maison qui les a écrits, une par maison quand ils
  viennent de plusieurs ; le canal affiché signale aussi les non-lus des
  autres canaux. Un canal dont le dernier message vient d'une autre maison,
  sans réponse de la tienne, est marqué « en attente de ta réponse » d'un
  indicateur distinct ; le bouton « Pris en compte » retire ce marqueur sans
  répondre, et un nouveau message d'une autre maison le fait revenir. À
  l'ouverture du chat, les canaux non lus passent d'abord, puis les canaux en
  attente de réponse : si un seul canal (salon public compris) est concerné au
  premier niveau non vide, il s'affiche directement ; sinon, c'est le salon
  public. Des séparateurs (« Printemps 1011 ») marquent les
  tours.
- **Limites.** Un message compte 500 caractères au plus, et tu peux en
  envoyer un par seconde. Un texte plus long, jusqu'à 4 000 caractères, est
  découpé et envoyé morceau par morceau ; tu peux l'annuler en cours d'envoi.
- **Indépendance vis-à-vis des ordres.** Envoyer un message ne scelle rien et
  ne change pas l'état de tes ordres : tes ordres restent à sceller
  séparément.
- **Notifications par email.** Dans ton profil, tu peux demander un email à
  chaque nouveau tour, pour les messages privés et pour le salon public. Ces
  emails ne contiennent jamais le message : ils te renvoient vers la partie, et
  un seul t'est envoyé par partie tant que tu n'as pas relu tes messages.
- **Annonces Discord.** L'hôte de la partie peut brancher un webhook Discord :
  le jeu y annonce alors chaque nouveau tour et, au plus toutes les 5 minutes,
  un message du salon public. Quand c'est le cas, un avis le signale à tous les
  joueurs : le nom de la partie et le numéro du tour sont envoyés à Discord,
  jamais un message, un auteur ni un ordre, et les messages privés ne sont
  jamais annoncés.

---

## 11. Salon d'attente, vote de la carte et noms de maison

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
  classe rien ne vote pas. Ton classement reste privé, et tu peux le modifier
  jusqu'au début de la partie. Si le créateur impose une graine, il n'y a pas
  de vote.
- **Avant de rejoindre.** Sur l'écran d'invitation, tu vois les cartes candidates et tu peux déjà classer les cartes et choisir le nom de ta maison : ces choix comptent même si tu es le dernier à arriver. Tu ne votes pas si tu laisses les cartes dans l'ordre proposé.
- **Le nom de ta maison.** Tu choisis le nom de famille de ta maison dans le
  salon. Il est libre jusqu'au premier scellement d'ordres de ta maison
  dans la partie, y compris après le début de la partie, puis il est
  verrouillé. Sans nom choisi, ta maison prend le nom de ton profil (ou son
  nom provisoire `P1`, `P2`, etc. dans une partie incognito). Il doit
  différer de celui de toute autre maison, et tous les joueurs le voient : un
  changement fait une fois la partie commencée est annoncé dans le salon
  public du chat.
- **Ton compte.** Le nom de ton profil est distinct du nom de ta maison :
  le modifier ne renomme aucune maison. Il s'affiche à côté du nom de ta
  maison dans la liste des joueurs.
- **Les maisons.** Quand la partie commence, la carte est générée à partir de
  la graine retenue et chaque maison reçoit son territoire de départ.

### Parties incognito

Le créateur d'une partie online peut la déclarer **incognito**.

- **Aucun nom de compte.** Le nom de ton profil n'apparaît jamais dans la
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
| `XXX A YYY` | Attaque ou déplacement vers une case adjacente |
| `XXX S YYY` | Soutien défensif de l'armée sur `YYY` |
| `XXX S YYY - ZZZ` | Soutien offensif de l'attaque `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Manœuvre : `DEST` = `TER`, `TER/N` ou `TER+`, suivi de `*` ou `*NNN` pour y envoyer des nobles |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfert de `N` R |
| `( … )` | Ligne en boucle, retentée jusqu'à sa réussite |

**Cartes de noble** (toute saison)

| Syntaxe | Ordre |
|---|---|
| `R N CCC XXX` | Recruter le noble de la carte `CCC` sur `XXX` |
| `C N HHH CCC` | Prétention de `HHH` sur les titres de `CCC` (carte `CLM`) |
| `D N NNN CCC` | Conférer à `NNN` la dignité `CCC` (`ABB` prend en plus une région) |

**Cartes spéciales** (printemps, été, automne)

| Syntaxe | Carte |
|---|---|
| `P BT XXX` · `P RA XXX` | Beau temps · Bonne récolte, sur le chef-lieu d'une région |
| `P RE TER` | Révolte |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Taxe seigneuriale · par le titulaire · taxe royale |
| `P DI HHH XXX` · `P DI HHH` | Dîme d'un évêché · dîme du pape |
| `P AG HHH TER` · `P AP HHH TER` | Apaisement : rite gratuit · payant |
| `P SO NNN` · `P SO AAA - BBB` | Souterrain : évasion · attaque sous les murailles |
| `P EM AAA BBB` | Embuscade |
| `P AS HHH NNN` | Assassinat (aussi en hiver) |
| `P JU HHH` | Justice (aussi en hiver) |

---

<a id="rules-winter-orders"></a>

## Annexe B — Ordres d'hiver

| Syntaxe | Ordre | Condition principale | Coût |
|---|---|---|---|
| `T N` | Piocher une carte de noble | une fois par hiver, main non pleine | 0 |
| `D C CCC` | Défausser une carte de ta main | — | 0 |
| `R N CCC XXX` | Recruter un noble | château ou village à toi, avec une de tes armées | 0 |
| `C N HHH CCC` | Prétention | carte `CLM` ; `HHH` né d'un mariage avec `CCC` | 0 |
| `D N NNN CCC` | Conférer une dignité | carte en main | 0 |
| `R T XXX` | Recruter une troupe | un de tes nobles libres sur `XXX` ou à côté | {{costs.troop}} |
| `C M XXX` | Moulin : construire ou améliorer | nouveau : case vide voisine d'un château ou d'un village ; niveau 3 au plus | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
| `C C XXX` | Château, ou fortifier un village | — | {{costs.castle}} |
| `C D XXX` | Dépôt de vivres | — | {{costs.supply_depot}} |
| `E C XXX` | Désigner ta capitale | un de tes châteaux | 0 |
| `G XXX YYY N` | Envoyer des R à un autre joueur | de ton château ou village vers le sien | 0 |
| `O N NNN` · `P N NNN` | Prisonnier en otage · au donjon | un prisonnier que tu détiens | 0 |
| `H N NNN XXX [O\|P]` | Remettre un noble à l'armée d'un autre joueur | ton noble, ou un prisonnier que tu détiens | 0 |
| `T F NNN XXX YYY ZZZ…` | Fonder un fief | 3 territoires contigus ou plus, à toi, capitale avec château | {{costs.fief_per_territory}} / territoire |
| `T A NNN XXX` | Attribuer un fief vacant | — | 0 |
| `T X NNN XXX YYY` | Annexer `YYY` au fief `XXX` | `YYY` voisin, tenu par ton armée ; accord du roi s'il est dans un autre fief | {{costs.annex_per_territory}} |
| `T R NNN XXX` | Monter le fief d'un rang | une fois par hiver, pas au-delà du duché | {{costs.rank_per_territory}} / territoire |
| `T C HHH` | Renoncer au Claim de l'héritier `HHH` | `HHH` porte un Claim à toi | 0 |
| `T D NNN XXX` | Renoncer au titre exilé ou usurpé de `NNN` sur le fief `XXX` | `NNN` porte ce titre | 0 |
| `M N NNN MMM` | Mariage | ordre réciproque de l'autre joueur | 0 |
| `W X` · `W R` · `W F` · `W G` | Ordres royaux | roi ou régente | 0 |
| `K R NNN` · `V R NNN` | Candidature et vote pour le trône | trône vacant | 0 |
| `K E NNN BBB` · `V E NNN BBB` | Candidature et vote à un évêché | évêché vacant | 0 |
| `K P NNN` · `V P NNN` | Candidature et vote au conclave | 2 cardinaux au moins | 0 |
| `N C NNN` | Promouvoir ton évêque cardinal | — | {{religion.cardinal_cost}} |
| `X E NNN` · `X L NNN` | Excommunier · lever l'excommunication | pape | 0 |
| `X D NNN` | Dissoudre un mariage | pape et demande d'un époux | 0 |
| `Q HHH NNN` | Enquête | cardinal ou pape, une par hiver | 1 à 5 |
| `J HHH NNN` | Procès | deux cardinaux sur la même cible | 0 |
| `V C NNN I` | Rayer une calamité annoncée | Astrologue | 0 |
| `S R NNN CAL` · `S R NNN N` | Rituel de la Sorcière | un seul rituel par hiver, tous joueurs confondus | 0 |

**Ordre de résolution.** Chaque étape voit le résultat des précédentes :

1. l'état est figé : un siège libéré cet hiver ne s'élit qu'au suivant ;
2. excommunications et levées ;
3. ordres royaux, puis gestion (investissements, achats de cardinal, cartes
   de noble) ;
4. enquêtes et dépôt des procès ;
5. dissolutions de mariage ;
6. mariages ;
7. élections : évêchés, conclave, puis trône ;
8. investiture des élus ;
9. fin d'hiver : mains, fiefs vacants, conservation et rapatriement des
   stocks, prospérité ;
10. jugement des procès, puis Assassinat et Justice.

Dans une étape, les joueurs passent dans l'ordre de leur numéro, et tes
ordres dans l'ordre de ta feuille.

---

<a id="rules-edge-cases"></a>

## Annexe C — Cas particuliers

<a id="rules-sealing"></a>

### Sceller ses ordres

Les ordres de ta maison ont trois états, visibles de tous les joueurs maison
par maison :

| État | Sens |
|---|---|
| **En attente** | tu n'as rien enregistré ni scellé ce tour-ci |
| **Esquissé** | une esquisse est enregistrée sur le serveur ; tu la retrouves après un rafraîchissement ou depuis un autre appareil |
| **Scellé** | tes ordres sont scellés : seuls des ordres scellés sont lus par la résolution et comptent pour dire que ta maison a joué |

- **Enregistrer l'esquisse** garde tes ordres tels quels, même incomplets ou
  invalides, sans rien vérifier. Rien n'est enregistré automatiquement.
- **Sceller les ordres** les vérifie : une erreur les fait refuser en entier
  (voir section 2). Tu peux resceller par-dessus des ordres déjà scellés.
- **Rompre le sceau** rend tes ordres scellés à l'état d'esquisse, intacts, tant
  que le tour n'est pas résolu : ils ne sont plus lus par la résolution tant
  que tu ne les as pas rescellés.
- Seul toi lis le contenu de ton esquisse ; les autres joueurs voient
  uniquement l'état de ta maison.
- Quand le tour est résolu, les esquisses non scellées sont écartées. Si
  l'hôte déclenche la résolution avant que tout le monde ait scellé, il scelle
  à ta place ton esquisse si elle est valide ; une esquisse invalide est
  écartée et ta maison joue sans ordres ce tour-ci.

### Chaînes et ordres

- **Soutien offensif d'une de tes armées.** S'il ouvre la chaîne, ton armée
  soutenue doit avoir pour ordre en cours l'attaque annoncée.
- **Soutien d'une armée adverse.** Soutenir l'armée d'un autre joueur n'est
  rappelé que par une note, sauf si tu lis sa chaîne parce qu'un de ses nobles
  est ton otage : le soutien est alors jugé comme pour tes propres armées.
- **Soutien coupé.** Une attaque coupe un soutien dès qu'elle vise l'armée qui
  soutient, même si elle échoue, sauf si elle vient de la case soutenue (`YYY`
  pour un soutien défensif, `ZZZ` pour un soutien offensif). Seule l'attaque
  d'un autre joueur coupe : celle de ta propre armée ne coupe pas le soutien,
  sauf si elle déloge l'armée qui soutient.
- **Soutiens en boucle.** `(XXX S YYY)` ne s'arrête pas sur un échec. Un
  soutien défensif reste actif tant que l'armée soutenue est sur `YYY`, même
  s'il est coupé, sans effet ou si le temps est mauvais, et la chaîne passe à
  l'ordre suivant dès que l'armée soutenue a quitté `YYY` (partie, délogée ou
  détruite). Un soutien offensif en boucle attend l'attaque soutenue jusqu'à
  ce qu'elle réussisse, ou qu'il n'y ait plus d'armée sur `YYY`. Si `YYY` est
  vide dès le début, la chaîne passe aussitôt à l'ordre suivant.
- **Soutien défensif.** Toute armée qui ne quitte pas sa case le reçoit, y
  compris une armée en soutien, en pillage ou Sans Ordre. Une
  armée qui attaque y renonce, même si son attaque échoue.
- **Auto-capture.** Une armée peut attaquer ton propre château vide pour s'y
  installer, sans que la défense du château la repousse.
- **Transfert.** Le destinataire est un château, un village, ou une armée
  d'un autre joueur qui contrôle sa propre case. Le montant est plafonné à
  `{{cost_base}}^(N − 1)` pour une armée de `N` troupes. En boucle, un stock
  insuffisant envoie ce qui reste et termine l'ordre.
- **Mauvais temps.** Un mouvement bloqué par le mauvais temps ne casse pas la
  chaîne : la ligne attend la saison suivante.

<a id="rules-maneuver"></a>

### Manœuvres

`XXX M DEST [DEST …]`, où `DEST` s'écrit `TER`, `TER/N` ou
`TER+`, puis éventuellement `*NNN` (un noble) ou `*` (tous les nobles
restants). `TER` est adjacent à `XXX` ou égal à `XXX`. `TER` seul vaut
`TER/1`, `TER/N` envoie `N` troupes (`N ≥ 1`), `TER+` envoie toutes les
troupes non affectées aux autres destinations. Un seul `+` est permis, sur la
dernière destination. Les troupes non affectées sans `+` restent sur place ;
une destination répétée additionne ses troupes (`YYY/2 YYY` = `YYY/3`).
Exemples :

| Ordre | Effet |
|---|---|
| `BRI M ATL+` | Toute l'armée part pour ATL. |
| `BRI M ATL/2` | Deux troupes partent pour ATL, le reste demeure. |
| `BRI M ATL/2 BRI+` | Idem, et la chaîne reste avec le reste. |
| `BRI M ATL/2*HUG NOR+` | HUG part avec les deux troupes d'ATL ; le reste, avec la chaîne, va à NOR. |

- *Force pendant le tour.* L'ordre est planifié au début du tour : les
  troupes qui restent forment la force de l'armée pour tout le tour
  (défense, soutiens défensifs reçus, bonus de commandement de `+1` seulement
  si un noble reste). Les troupes qui partent n'ont aucun effet sur le
  combat. Une armée qui part en entier n'a plus de troupe pour se défendre,
  mais les soutiens défensifs qu'elle reçoit s'appliquent quand même : des
  soutiens peuvent couvrir la case pendant qu'elle se redéploie ; sans
  soutien, seul le bonus fixe d'un château la défend, et garder une troupe
  (`BRI M BRI/1 ATL+`) lui donne aussi un défenseur. Elle n'attaque ni ne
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
- *Sur la carte.* Chaque groupe est une flèche marquée `M`. Deux pastilles
  disent ce qui l'accompagne :
  <img src="/icons/intent-nobles.svg" width="22" alt="pion"> les nobles qui voyagent avec ce groupe (leur code est écrit à côté, `*` pour « tous les restants ») et
  <img src="/icons/intent-chain.svg" width="22" alt="feuille"> la feuille d'ordres de la chaîne, qui suit le groupe de la dernière destination listée.
  Les nobles que tu ne nommes pas voyagent avec cette feuille, sauf si un `*` les prend tous.

  ![XXX M YYY/2*HUG ZZZ+ : 2 troupes et HUG vers YYY, le reste et la feuille d'ordres vers ZZZ](/rules/maneuver-example.svg)

  Ici `XXX M YYY/2*HUG ZZZ+` envoie 2 troupes et HUG vers YYY ; les 4 autres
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
  l'ordre devient `XXX M ZZZ+`.
- *Mauvais temps.* Une armée de départ dans une région touchée rend l'ordre
  invalide (la chaîne attend) ; les groupes dont la destination est touchée
  sont retirés ; s'il n'en reste aucun, l'ordre est invalide.

### Combat

- Une attaque sur une case tenue par ton armée est un combat comme un autre.
- Une attaque repoussée bloque encore sa destination, sauf si elle a perdu un
  face-à-face.
- Un château en ruine n'apporte aucune défense, même comme capitale de fief.

### Retraites

- À égalité dans une catégorie, la case la plus proche d'un de tes châteaux
  ou villages l'emporte, puis le trigramme le plus petit.
- Une armée hôte doit être à toi et ne pas avoir été délogée. Elle gagne
  `N − 1` troupes (ou 1 si `N = 1`).
- La case d'où vient l'attaquant est toujours exclue. Un château ancré, à
  n'importe quel joueur, bloque une retraite ; un château inerte ne la bloque
  pas.
- Deux armées sans autre issue que la même case vide sont détruites si elles
  n'ont pas le même propriétaire. Sinon, la première (case d'origine au
  trigramme le plus petit) occupe la case et les autres la fusionnent, avec la
  règle de fusion amie : `N − 1` troupes (ou 1 si `N = 1`).

### Ravitaillement

- La réserve de tes sources sert d'abord les armées les plus proches, puis
  les plus petites. Une armée que la réserve ne couvre pas prend juste de quoi
  nourrir sa valeur `s`, et laisse le reste aux suivantes.
- Sans capitale, chaque territoire verse son revenu au château le plus
  proche, sinon au village le plus proche.
- Un moulin sans contrôleur produit sur sa propre case. L'armée qui le prend
  trouve ce stock.
- L'amélioration d'un moulin se paie d'abord sur son propre stock, puis sur
  celui de l'infrastructure qu'il alimente.
- En fin d'hiver, le stock d'un moulin rejoint l'infrastructure qu'il
  alimente. Les stocks hors château, village, moulin et dépôt sont perdus.
- **Prospérité** : chaque fondation rénove un village en ruine, sinon fonde
  un village sur la case libre la plus proche, sinon transforme un dépôt,
  sinon fait monter un village d'un niveau.

### Ruines et capitales

- `C C` sur un château en ruine le reconstruit. Sur une autre ruine, toute
  construction la remplace.
- Le château en ruine d'une capitale de fief reste la capitale : le fief
  tient, sans défense, et seul `C C` peut y être construit.
- Une armée affamée qui pille sa case peut faire tomber en ruine la capitale
  d'un fief.

### Nobles, titres et dignités

- **Bâtard** : il ne reçoit un nouveau fief que s'il est le dernier de ta
  lignée. Une carte de bâtard jouée sur un héritier annule son Claim.
- **Dignités** : leurs bonus sont suspendus au donjon. Une dame otage les
  garde, et son geôlier profite aussi des bonus passifs.
- **Chevalier d'Éon** : démasquée (par capture, enquête, ou Claim visant son
  mariage), elle est excommuniée d'office.
- **Sorcière** : `S R NNN CAL` appelle une calamité (`PE`, `MT` ou `FA`) sur
  sa région si elle est tirée ; `S R NNN N` fixe la saison de la première
  calamité tirée (1, 2 ou 3). Démasquée, elle est excommuniée.
- **Reine et régente** : la reine est l'épouse du roi. Elle garde son titre
  veuve, et le perd si elle se remarie. Régente, elle exerce les ordres
  royaux et la taxe royale.
- **Fief de la couronne** : un fief dont le joueur n'a plus de noble passe à
  la couronne, s'il y a un roi. Seul `W G` l'octroie.
- **Mariage et élections** : un noble marié ne peut pas devenir évêque ni
  pape. Il peut devenir roi.
- **Enquête sur un mort** : elle coûte le prix du titre qu'il portait à sa
  mort.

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
- Souterrain (évasion) : le noble réapparaît libre sur ta capitale, sinon sur
  ton plus petit château.
- Embuscade : le noble capturé est le premier de la ligne de succession
  parmi ceux de l'armée vaincue.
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

**La résolution.** L'attaque pèse 2 + 1 de soutien = 3, contre 2 en défense.
Les bonus de noble s'appliquent des deux côtés et ne changent rien. Hugues
entre dans ATL. L'armée de Brune recule vers NOR, case vide et non attaquée,
et MIA la suit.

**Le rapport.** Brune, qui a combattu, voit le détail : 3 contre 2, avec le
soutien de FOU. Un joueur extérieur voit seulement qu'ATL a changé de mains.

---

*Crown & Borough s'inspire de [Fief](https://boardgamegeek.com/boardgame/107704/fief)
pour son cadre féodal et de [Diplomacy](https://boardgamegeek.com/boardgame/483/diplomacy)
pour ses ordres simultanés et ses soutiens.*
