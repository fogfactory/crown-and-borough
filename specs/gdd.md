# Game Design Document : Crown & Borough v1

Ce document fixe le cœur de règles de la v1. Les futures politiques, les
ordres spéciaux et les autres compléments seront ajoutés séparément. Ils
devront préserver les invariants décrits ici plutôt que redéfinir les
mécaniques de base.

## 1. Vision et principes

`Crown & Borough` est un jeu de stratégie médiévale par tours, sur une carte
de territoires reliés par un graphe. Les joueurs programment des chaînes
d'ordres pour leurs armées ; toutes les chaînes sont résolues simultanément.

La tension de la v1 repose sur deux piliers :

- la résolution simultanée des intentions, des soutiens et des combats ;
- la logistique exponentielle, qui rend les grandes concentrations de troupes
  coûteuses et vulnérables.

La géographie est une connaissance commune. Les données chiffrées de la carte
(propriétaires, tailles d'armées, stocks, infrastructures et nobles) sont
visibles par tous dans la v1 actuelle. Une politique de divulgation plus
restrictive pourra être ajoutée plus tard sans modifier les combats ni le
ravitaillement.

<a id="gdd-cycle-seasons"></a>

## 2. Cycle du jeu et saisons

Une année comprend quatre tours : printemps, été, automne et hiver. Le compteur
`turn` progresse d'une unité à chaque saison, hiver compris.

**Appel aux candidatures.** Avant l'hiver, quand au moins une élection (évêché,
conclave ou trône) est ouverte et qu'au moins un noble peut s'y présenter, un
tour supplémentaire est inséré après l'automne. C'est un vrai tour pour
l'échéance et le rythme (il se résout automatiquement à l'échéance), mais le
calendrier ne le compte pas : il n'entre ni dans le nombre de tours de la
partie, ni dans ses années ou ses saisons, et il porte la saison et l'année de
l'hiver qu'il précède. Sa feuille ne contient que des candidatures `K E`,
`K P` et `K R` : ni chaîne, ni carte, ni autre ordre. Le chat reste ouvert. Les
candidatures sont publiques et définitives. Les maisons sans noble éligible
n'ont pas à sceller. Le détail est dans [hiver.md](hiver.md#appel-aux-candidatures).

### Statuts des ordres d'un tour

Les ordres d'une maison pour le tour courant ont un statut, visible de tous
les participants maison par maison (le contenu d'une esquisse n'est visible que
de son auteur ; celui d'ordres scellés suit les règles de visibilité des
ordres) :

| Statut | Libellé FR | Sens |
|---|---|---|
| `pending` | En attente | rien d'enregistré ni de scellé |
| `draft` | Esquissé | une esquisse est enregistrée sur le serveur, non scellée |
| `submitted` | Scellé | les ordres sont scellés et lus par la résolution |

- Seuls les ordres scellés sont lus par `Resolve` et comptent pour savoir si
  une maison a joué ; le tour se résout automatiquement quand toutes les
  maisons attendues ont scellé.
- Une esquisse est enregistrée telle quelle, sans validation : elle peut être
  incomplète ou invalide. La validation a lieu au scellement.
- Transitions : En attente → Esquissé (enregistrer l'esquisse) ; En attente ou
  Esquissé → Scellé (sceller, avec validation, y compris par-dessus des ordres
  déjà scellés) ; Scellé → Esquissé (rompre le sceau : mêmes ordres, plus lus
  par la résolution tant qu'ils ne sont pas rescellés), jusqu'à la résolution
  du tour ou, dans une partie qui a un rythme, jusqu'à son échéance.
- Les esquisses sont écartées à la fin du tour.
- Le scellement automatique d'une maison Esquissé ne retient que les lignes
  valides de son esquisse : une chaîne invalide est écartée tout entière, une
  ligne invalide de la feuille d'hiver ou de la feuille `special` est écartée
  seule. Une maison dont l'esquisse n'a plus aucune ligne valide, et une maison
  En attente, jouent sans ordres. Tout ce que ce scellement écarte figure dans
  le rapport de tour de la maison concernée, en erreur : une entrée par chaîne
  ou ligne écartée (avec l'erreur du moteur), et une entrée pour l'esquisse
  entière quand aucune ligne valide ne reste ou qu'une erreur ne se rattache à
  aucune ligne. Seule la maison concernée (et l'observateur) lit ces entrées.
  Le rapport de tour liste aussi, pour tous, les maisons qui n'avaient aucun
  ordre scellé à la résolution (« Sans ordres ce tour »).
- Un tour se résout de lui-même dès que toutes les maisons attendues ont
  scellé, avec ou sans rythme. L'hôte peut aussi forcer la résolution à tout
  moment, quel que soit le rythme (c'est le recours quand une partie est
  bloquée), et le tour se résout de force à l'échéance quand la partie a un
  rythme (voir « Rythme de la partie ») ; dans ces deux cas l'esquisse de
  chaque maison qui n'a pas scellé est scellée à sa place, puis le tour est
  résolu.

### Rythme de la partie

À la création, le créateur peut donner un rythme à la partie ; sans rythme, la
partie n'a aucune échéance. Un rythme fixe l'**échéance** de chaque tour,
visible de tous les joueurs et observateurs avec le temps restant : l'atteindre
force la résolution du tour, par le même chemin que la résolution forcée de
l'hôte. Avec ou sans rythme, le tour se résout dès que toutes les maisons
attendues ont scellé, et l'hôte peut forcer la résolution à tout moment. Deux
modes :

| Mode | Réglage | Échéance du tour |
|---|---|---|
| Quotidien | une heure du jour (`HH:MM`), un intervalle de 1 à 7 jours, le fuseau horaire du créateur | la prochaine occurrence de cette heure, les occurrences tombant le jour civil du début de la partie puis tous les N jours |
| Glissant | une durée maximale de 1 à 720 heures (30 jours) | le début du tour plus cette durée |

- Le premier tour commence à la fermeture du salon d'attente, quand la partie
  démarre ; un salon n'a pas d'échéance.
- En mode quotidien, quand le tour précédent a été résolu avant son échéance
  (toutes les maisons ont scellé, ou l'hôte a résolu), et pour le premier tour,
  la prochaine occurrence est sautée : l'échéance est la suivante, pour ne pas
  presser les joueurs. Un tour résolu à son échéance ne saute rien. Le mode
  glissant ne saute rien.
- À l'échéance, l'esquisse de chaque maison Esquissé est scellée
  automatiquement (lignes valides seulement), les maisons En attente jouent sans
  ordres, puis le tour est résolu et le suivant reçoit son échéance.
- Si toutes les maisons attendues scellent avant l'échéance, le tour est résolu
  aussitôt ; l'hôte peut aussi le résoudre avant l'échéance.
- Dès l'échéance passée, la résolution automatique est engagée : plus aucun
  ordre ne peut être enregistré, scellé ni repris (rompre le sceau compris), et
  le serveur refuse ces demandes. Tant que le tour n'est pas résolu, les
  joueurs voient « résolution automatique engagée ».
- La résolution à l'échéance est faite par le serveur, sans client ouvert, et
  ne se produit qu'une fois par tour.
- Une partie terminée n'a plus d'échéance.

### Tours d'action

Au printemps, en été et en automne :

1. Chaque joueur prépare ses chaînes d'ordres pour ses nobles libres et ses
   armées, ainsi que sa feuille `special` indépendante, puis les scelle (voir
   « Statuts des ordres d'un tour »).
2. Le moteur vérifie les ordres au scellement. Une erreur de syntaxe ou de
   réception empêche le scellement des ordres concernés sans modifier l'état.
3. Le moteur consomme et agrège les cartes valides, puis applique leurs effets
   avant l'énumération des intentions d'armée.
4. Le moteur résout simultanément les intentions, les soutiens, les combats,
   les déplacements, les retraites, les manœuvres, les
   transferts de ressources et la progression des chaînes.
5. Le contrôle territorial et les déplacements de nobles sont mis à jour à
   partir des positions et des résultats de cette résolution.
6. Le moteur résout le ravitaillement de fin de tour sur ces positions et ce
   contrôle définitifs, territoires tout juste capturés compris : rente
   seigneuriale, revenu d'occupation, production des villages et des moulins, rations, puis famine
   (section 5).
7. Le serveur construit un rapport de tour typé à partir des événements de la
   résolution.

La chaîne soumise est attachée immédiatement à l'armée présente sur la
position de son premier ordre. Elle remplace la chaîne précédente de cette
armée. Il n'y a pas de délai entre la soumission et la réception.

### Phase d'hiver

L'hiver est une trêve de gestion : aucune chaîne d'action, aucun mouvement,
aucun combat et aucun ravitaillement ne sont résolus. Le joueur soumet une
liste d'investissements directs, traités dans l'ordre saisi :

- les cartes du deck de nobles se piochent (`T N`) et se défaussent (`D C CCC`) pendant les saisons d'action, dans le champ `special` ; les ordres qui les jouent (`R N`, `C N`, `D N`) se soumettent en toute saison. La feuille d'hiver, champ `winter`, n'existe qu'en hiver ;
- `R N CCC XXX [EON]` — jouer la carte de noble `CCC` de la main pour recruter ce noble sur `XXX` ; avec `EON`, `CCC` est une dame et la carte D'Éon est jouée avec elle : le noble apparaît sous une identité masculine (voir `specs/dames.md`) ;
- `C N HHH CCC` — consomme une carte de prétention : l'héritier `HHH` (noble du joueur posé pendant un mariage de `CCC`) réclame les titres de fief du noble `CCC` d'un autre joueur ([succession.md](succession.md#prétentions-claims)) ;
- `D N NNN CCC` — jouer la carte de dignité `CCC` (`BAS` : bâtard ; `ARC`, `CTL`, `ABB`, `HRB`, `AST`, `COR`, `ESP`, `EMP`, `SOR`, `ENC` : dignités des dames ; `D N NNN ABB TER` pour l'Abbesse, voir `specs/dames.md`) de la main sur le noble `NNN` ;
- `D S NNN CAL` / `D E NNN CAL` / `D A NNN CAL` — rituels de la Sorcière, de l'Enchanteresse et de l'Astrologue `NNN` : fixer sur la région de la Sorcière, écarter de la région de l'Enchanteresse, ou rayer une calamité de kind `CAL` (`PE`, `MT`, `FA`) mise de côté pour l'année suivante ([dames.md](dames.md#rituels-et-calamités)) ;
- `A N XXX` — annoblir gratuitement une armée sur `XXX` lorsque le joueur n'a plus aucun noble ;
- `R T XXX` — recruter une troupe sur `XXX` (refusé au plafond de troupes, `troop_cap_reached`) ;
- `D T XXX` — licencier une troupe de l'armée de `XXX`, sans remboursement (`no_army_to_demobilize` sans armée du joueur ; `noble_army_last_troop` pour la dernière troupe d'une armée commandée par un noble libre) ;
- `C M XXX` — construire ou améliorer un moulin sur `XXX` ;
- `C C XXX` — construire un château sur `XXX` vide, ou fortifier le village
  de `XXX` ([economie.md](economie.md#village-fortifié)) ;
- `C D XXX` — construire un dépôt de vivres sur `XXX` ;
- `E C XXX` — désigner le château de `XXX` comme capitale ;
- `O N NNN` — placer le noble prisonnier `NNN` en statut `hostage` ;
- `P N NNN` — placer le noble prisonnier `NNN` en statut `dungeon` ;
- `H N NNN XXX [O|P]` — remettre le noble `NNN` que le joueur contrôle (l'un de ses nobles libres, ou un otage ou prisonnier qu'il détient) à l'armée d'un autre joueur présente sur `XXX` ; le noble y garde son statut (un noble libre devient `hostage`), que `O` (`hostage`) ou `P` (`dungeon`) peut fixer ; il est libéré, gratuitement, si cette armée appartient à son propriétaire ([succession.md](succession.md#transfert-de-noble-et-otage-volontaire)) ;
- `G XXX YYY N` — transférer `N` ressources du château ou village `XXX` vers
  le château ou village `YYY` d'un autre joueur ;
- `T F NNN XXX YYY ZZZ …` — constituer un fief : `NNN` est le noble titulaire,
  `XXX` la capitale (premier territoire, qui doit porter un château), suivi
  du reste du groupe (voir [titres.md](titres.md#constitution-dun-fief)) ; si
  le groupe est tiré d'un fief existant du joueur, `T F` le scinde
  ([titres.md](titres.md#scission-dun-fief)) ;
- `T A NNN XXX` — attribuer le fief vacant de capitale `XXX` au noble
  `NNN` du joueur qui le détient ;
- `T X NNN XXX YYY` — annexer le territoire `YYY` au fief de capitale `XXX`,
  dont `NNN` est le titulaire ; le titre du fief ne change pas
  ([politique.md](politique.md#seigneurie-et-annexion)) ;
- `T R NNN XXX` — monter d'un rang le titre du fief de capitale `XXX`, une
  fois par hiver et par fief ([politique.md](politique.md#seigneurie-et-annexion)) ;
- `T C HHH` — renoncer gratuitement au Claim porté par l'héritier `HHH` du
  joueur : la prétention est éteinte et la carte de prétention retourne à la
  défausse ([succession.md](succession.md#prétentions-claims)) ;
- `T D NNN XXX` — renoncer gratuitement, pour le noble `NNN` du joueur, au
  titre exilé ou usurpé qu'il porte sur le fief de capitale `XXX`
  ([titres.md](titres.md#conquête-dun-fief-par-un-noble)).
- `K R NNN` — présenter la candidature du noble `NNN` au trône ; elle se
  déclare pendant l'appel aux candidatures, avant l'hiver
  ([hiver.md](hiver.md#appel-aux-candidatures)) ;
- `V R NNN` — voter, en hiver, pour un candidat déclaré
  ([politique.md](politique.md#élection)) ;
- `W X KKK XXX YYY`, `W R KKK XXX`, `W F KKK XXX`, `W G KKK XXX NNN` — ordres
  royaux gratuits du roi ou de la régente : accord d'annexion, de rang,
  octroi gratuit de fief, octroi d'un fief de la couronne
  ([politique.md](politique.md#pouvoirs-royaux)) ;
- `M N XXX YYY` — marier le noble `XXX` du joueur au noble `YYY` d'un autre
  joueur ; l'ordre n'est conclu que si l'autre joueur soumet `M N YYY XXX`
  le même hiver (voir [succession.md](succession.md#conclusion-dun-mariage)).

`XXX` est le trigramme du territoire ciblé, sauf pour `O N`, `P N` et
`M N`, qui ciblent des nobles. Le champ `special` des saisons d'action contient aussi `D C KIND` pour
défausser une carte bonus (voir « Cartes bonus et calamités » ci-dessous).

Les investissements territoriaux exigent le contrôle du territoire ciblé et
qu'il ne soit pas **occupé contre son contrôleur** (titres.md) : une armée
adverse ou une révolte y stationnant rejette l'ordre sans prélèvement
(`territory_occupied_by_other_player`). Le recrutement d'une troupe exige en
outre un noble libre du joueur, situé sur la cible ou sur un territoire
adjacent à celle-ci au sens du soutien (voir « Génération et graphe »).
**Plafond de troupes.** Un joueur entretient au plus
`troop_cap.per_noble` troupes par noble (les nobles au cachot ne comptent pas,
les otages comptent pour leur maison), plus `troop_cap.per_territory` par
territoire de ses fiefs ou de sa capitale (occupé ou non), plus un bonus par
fief selon son rang (`troop_cap.fief_rank` : baronnie, comté, marquisat,
duché), plus la garde du roi, de la reine et du pape quand sa maison
les possède hors du cachot (`troop_cap.king_guard`, `queen_guard`, `papal_guard` ;
une régente cumule les gardes de la reine et du roi, une reine douairière sans
régence n'en a pas). Le plafond est recalculé à chaque lecture, jamais stocké. Au
début de l'hiver, les troupes en excès sont marquées (état projeté, publiques
comme les armées) ; les ordres de la feuille d'hiver (`R N`, fief, dignité,
`D T XXX`) recalculent le plafond à chaque ordre ; à la fin de l'hiver, après les
procès et les morts, les troupes encore en excès disparaissent sans devenir
neutres. Ordre de démobilisation : armées sans noble avant armées commandées par
un noble ; dans chaque groupe, distance décroissante à la grille de
ravitaillement (`∞` hors de portée), à la capitale du fief, à la capitale de la
maison, puis trigramme du territoire ; une armée commandée par un noble garde au
moins une troupe, donc ne disparaît jamais.
Les nobles se recrutent depuis un deck de nobles partagé par tous les
joueurs et généré de façon déterministe à partir de la seed de partie : des
cartes de noble (nom, trigramme et sexe, à parts égales entre hommes et
femmes) et des cartes de dignité (le bâtard et, en plus de la taille de base, une carte par dignité des dames). `T N` ajoute la carte du dessus
à la main du joueur, une fois par joueur et par tour d'action (`noble_draw_already_used`
au-delà ; `hand_limit_reached` quand la main partagée — ordres spéciaux, cartes
de noble et de dignité — atteint `special_orders.hand_limit` ; `noble_deck_empty` quand la pioche et la défausse sont vides ; une
pioche vide est reconstituée en mélangeant la défausse). `D C CCC` défausse une carte
de la main de nobles sans la jouer : elle rejoint la défausse du deck telle quelle,
libère une place de main et n'est pas nommée dans le rapport public
(`card_not_in_hand` si elle n'est pas en main). `R N CCC XXX [EON]` joue une
carte de noble de la main : le noble apparaît sur `XXX`, qui exige une
infrastructure de peuplement (château ou village) et une armée du joueur, et
le joueur ne doit pas déjà posséder 4 nobles vivants (libres, otages ou au
cachot). Le recrutement ne coûte aucune ressource. Une carte absente de la
main est rejetée (`card_not_in_hand`). Le noble recruté suit l'armée sur laquelle il apparaît : si elle se déplace la
même saison (manœuvre comprise), il l'accompagne selon ses marqueurs de noble,
sinon jusqu'au dernier territoire de la feuille d'ordres. Il ne peut donner
ses propres ordres qu'à partir de la saison suivante. Les ordres suivants de la même feuille
(`D N`, `C N`, `M N`) peuvent viser le noble que `R N` vient de recruter, sauf D'Éon, dont le code masculin n'est connu qu'à la résolution. Chaque noble porteur de la dignité de
**bâtard** relève ce plafond de 1 (6 au plus), quel que soit son statut ;
ce noble est toujours le dernier de la ligne de succession, ne reçoit un
nouveau titre que s'il est le dernier de sa lignée, garde celui qu'il détient, ne peut pas être roi, est placé
directement au cachot quand il est capturé en combat, et son mariage n'est
pas une alliance. `D N NNN CCC` joue une carte de dignité sur n'importe quel noble, à soi
ou à un adversaire (`noble_already_<dignité>`, `dignity_female_only`, `noble_married` pour une dignité Bloquée, `dignity_region_required`). Un ordre rejeté est
signalé dans le rapport avec son motif ; toutes les conditions sont
vérifiées avant de consommer la carte, donc un ordre rejeté ne la consomme
pas. Une dignité ne rapporte aucun point de score. Une carte
jouée reste suivie tant que son noble vit ; à la mort de ce noble, sa carte de
noble sort du jeu et une nouvelle carte de noble du même sexe (prénom encore
libre, aucune s'il n'en reste pas) rejoint la défausse, tandis qu'une carte de
dignité y retourne, de même que lorsque la dignité est retirée par un effet.

| Investissement | Coût en R |
|---|---:|
| Château | 10 |
| Moulin | 3 (construction niveau 1), 5 (niveau 2), 7 (niveau 3) |
| Troupe | 1 |
| Noble | 2 |
| Dépôt de vivres | 3 |
| Changement de statut d'un noble | 0 |
| Libération d'un noble | 0 |
| Fief (par territoire du groupe) | 2 |
| Attribution d'un fief vacant | 0 |

Un moulin peut atteindre le niveau 3 inclus. Une construction coûte 3 R et les
passages aux niveaux 2 et 3 coûtent respectivement 5 R et 7 R. Un ordre `C M`
sur un moulin déjà au niveau 3 est rejeté avec le motif
`mill_max_level_reached`, sans prélèvement. Les moulins de niveau supérieur à 3
déjà présents dans une partie restent valides et productifs ; cette limite ne
bloque que les nouvelles améliorations.

Les coûts sont prélevés avec les stocks **les plus proches de la cible** : le
stock de la case ciblée, puis les sources contrôlées de la grille qui porte ou
atteint la cible, par distance croissante (départage par trigramme), qu'elle
contienne ou non une capitale ; un ordre de construction ou de recrutement hors
de toutes les grilles du joueur est refusé (`target_outside_grids`). La dernière ressource d'un village, d'un château ou d'un dépôt de vivres
n'est consommée qu'en dernier recours. Si la réserve totale est insuffisante,
aucun prélèvement partiel n'est effectué.

Seuls les stocks de châteaux et villages contrôlés et des dépôts de vivres
nœuds d'une grille du joueur, **non occupés contre leur contrôleur**, sont des
réserves de paiement en hiver ; les caches ordinaires ne paient pas les
investissements. Un moulin fait exception à
cette règle pour sa propre amélioration (`C M`) : il puise d'abord sur son
propre stock, avant de recourir au paiement d'hiver habituel (voir
[economie.md](economie.md#amélioration-dun-moulin)).

À la fin de l'hiver, dans cet ordre :

- chaque village, chaque château hors capitale et chaque dépôt de vivres
  conserve 1 R ; le reste est
  rapatrié vers la capitale de son fief (vers la capitale du joueur pour un
  village ou un dépôt hors fief) lorsque cette capitale est dans la même grille ; un
  village, un château ou un dépôt que la grille ne relie pas à sa capitale, ou un village en ruine (qui n'est pas
  un nœud), garde son stock.
  Un territoire occupé contre son contrôleur ne rapatrie rien ; une capitale remplacée par `E C` ce même hiver rapatrie encore son
  surplus en tant qu'ancienne capitale avant de perdre son ancrage (voir
  [titres.md](titres.md#contrôle-et-occupation)) ;
- le stock qui reste dans la capitale est ensuite distribué, 1 R à la fois, aux
  châteaux, villages et dépôts de vivres vides de sa grille, du plus proche au
  plus éloigné de la capitale le long des liens de la grille, jusqu'à ce qu'aucun ne soit vide ou que la
  capitale n'ait plus que 1 R (voir [economie.md](economie.md#hiver)) ;
- chaque stock d'un château, d'un village, d'un moulin ou d'un dépôt de vivres
  est conservé à hauteur de `ceil(stock / 2)` ;
- tout stock situé hors château, village, moulin ou dépôt est perdu ;
- sans capitale, les stocks restent sur place ;
- un territoire contrôlé hors fief qui ne porte plus d'ancre (ni la capitale
  du joueur, ni une armée du joueur) redevient neutre à la fin de l'hiver,
  après ce rapatriement (voir [titres.md](titres.md#contrôle-et-occupation)) ;
- tout fief encore vacant (sans titulaire) est **attribué par défaut** au
  premier noble de la ligne de succession du joueur qui le détient, quel que
  soit son statut, avec un avertissement dans le rapport ; sans aucun noble
  vivant à ce moment, le fief reste simplement vacant
  (il n'est jamais dissous faute d'attribution, voir
  [titres.md](titres.md#perte-et-vacance-dun-fief)) ;
- la saison suivante est le printemps.

Les stocks hors château et village ne peuvent pas payer les investissements
hivernaux, à l'exception du stock d'un moulin pour sa propre amélioration (voir
ci-dessus). Un transfert d'hiver débite un château ou village contrôlé par le
donneur, mais peut viser directement le château ou village contrôlé par un autre
joueur ; la destination n'a pas besoin d'appartenir au donneur.

### Ordre de résolution de l'hiver

L'hiver se résout en étapes fixes. Dans une étape, les ordres sont traités par
identifiant de joueur croissant, puis dans l'ordre de la feuille. Un ordre lit
l'état courant : il voit ce que les étapes précédentes ont changé, jamais ce que
les suivantes changeront. Contrôle, occupation et appartenance régionale sont
ceux du début de l'hiver pendant toutes les étapes.

0. **Instantané** — fige le contrôle, l'occupation, les statuts, les mariages et
   les titres. Le registre des élections ouvertes (un siège vacant dont la
   condition de déclenchement est vraie) est figé au début de l'appel aux
   candidatures quand il y en a un, sinon au début de l'hiver. Un siège rendu
   vacant pendant l'hiver n'est électable qu'à l'hiver suivant.
1. **Sanctions pontificales** — `X E NNN` (excommunier) et `X L NNN` (lever),
   dans l'ordre de la feuille du pape.
2. **Ordres de gestion** — les ordres listés ci-dessus, ainsi que l'achat de
   cardinal `N C NNN` et la carte de cardinal `D N NNN CAR`, précédés des ordres
   royaux `W …` (étape 2a de [hiver.md](hiver.md#ordre-de-résolution)) que ces
   ordres lisent. Les coûts en R sont
   prélevés à cette étape, sans prélèvement partiel ; un ordre rejeté pour une
   condition ne prélève jamais. Les transferts `G` sont résolus d'abord, en une
   passe : chaque `G` est débité du stock du donneur, et les dons ne sont
   crédités qu'une fois tous les `G` débités. Un don finance donc les dépenses
   du destinataire, mais ne peut pas être redonné le même hiver.
3. **Actions des cardinaux** — enquêtes `Q HHH NNN`, puis dépôt des ordres de
   procès `J HHH NNN` (jugés à l'étape 9).
4. **Dissolutions de mariage** — `X D NNN`, par couple.
5. **Mariages** — ordres `M N` réciproques.
6. **Élections** — les candidatures `K E` / `K P` / `K R` déclarées à l'appel
   sont revérifiées (un candidat devenu inéligible est écarté), puis les votes
   `V E` / `V P` / `V R` portent sur les seuls candidats déclarés ; une
   élection sans candidat déclaré se termine sans vainqueur, ce que le rapport
   note : les évêchés par identifiant de région croissant, puis le conclave,
   puis l'élection royale. Les voix se
   lisent toutes sur l'instantané des titres ; seule l'éligibilité dépend de
   l'ordre (un noble élu à un évêché n'est plus éligible aux évêchés suivants du
   même hiver).
7. **Investiture** — les élus deviennent évêque, pape ou roi ; les achats de cardinal
   prennent effet.
8. **Fin d'hiver** — saisons et régions des calamités mises de côté, fiefs vacants attribués
   par défaut, rapatriement, répartition et conservation des stocks, prospérité, territoires
   sans ancre redevenus neutres, rapports (voir ci-dessous).
9. **Jugement des procès** — les procès `J` déposés à l'étape 3 sont jugés dans
    l'ordre croissant du code de la cible. Avec les cartes Assassinat et Justice
    (jouées ensuite, dans cet ordre), ce sont les seuls ordres d'hiver qui
    tuent ; la mort suit les règles ordinaires (lignée, fiefs, prétentions).

Un titre religieux perdu (excommunication, démasquage) cesse aussitôt de
produire voix, pouvoirs et candidature. Un titre *gagné* par élection ou par
achat de cardinal n'est conféré qu'à l'investiture et ne sert qu'à l'hiver
suivant : un titre ne franchit jamais plus d'un échelon par hiver. La carte de
cardinal fait exception : elle prend effet à l'étape 2 et ses voix comptent dès
les élections du même hiver.

Conséquences : une excommunication précède l'achat de cardinal, qui est alors
rejeté sans prélèvement ; un noble marié à l'étape 5 n'est plus candidat
(`candidate_not_eligible`) ; une dame mariée cet hiver n'est plus jugeable en
procès direct ; un noble excommunié ou démasqué cet hiver peut être jugé le même
hiver. Le détail de chaque ordre est dans [religieux.md](religieux.md),
[dames.md](dames.md) et [succession.md](succession.md), le détail de l'ordre dans
[hiver.md](hiver.md).

### Royauté

Le **roi** est un noble masculin, non bâtard, qui détient la couronne ; il n'y
en a jamais plus d'un et il ne peut pas être pape. La couronne est un titre
comme un autre pour le score (1 point) et le poids d'alliance (rang 5), et se
cumule avec les fiefs et les titres religieux du même noble. Le détail complet
est dans [politique.md](politique.md).

- **Élection.** Quand le trône est vacant au début de l'hiver, qu'au moins 3
  nobles titrés peuvent voter et que le clergé peut oindre, l'élection est
  ouverte (réévaluée chaque hiver tant que ces conditions tiennent). Un
  candidat `K R NNN` (déclaré à l'appel aux candidatures) est un homme (libre ou otage), non excommunié, non bâtard, ni
  évêque, ni cardinal, ni pape, ni élu évêque ou pape cet hiver, qui détient au moins un fief. Chaque noble titré donne
  une voix (`V R NNN`), une seule quel que soit son nombre de titres ; les
  voix se lisent sur l'instantané des titres. Pour être élu, un candidat doit
  arriver seul en tête, avec au moins 3 voix dont l'**onction** (deux voix
  d'évêques ou plus, ou une d'un cardinal ou du pape). Sans élu, le trône reste
  vacant jusqu'à l'hiver suivant. L'élu est couronné à l'investiture et ne
  règne qu'à partir de l'hiver suivant.
- **Mandat.** Le roi règne à vie. Aucune destitution, aucune perte de la
  couronne par excommunication. Un roi `hostage` garde ses pouvoirs ; un roi au
  `dungeon` ne peut émettre aucun ordre royal ni jouer de taxe royale, mais
  garde la couronne, son score et sa rente, et la reine libre ou otage exerce
  la régence.
- **Mort et héritage.** Un Claim sur le roi ou sur sa reine cible aussi la
  couronne : le premier héritier éligible (homme, non bâtard, pas pape) est
  couronné sans élection ni onction. Sans héritier éligible, la reine devient
  régente et le trône est vacant.
- **Pouvoirs.** Le roi ou la régente joue la **taxe royale** (`P TX`, carte
  Impôts sur la capitale de n'importe quel fief constitué non taxé par son
  seigneur) et émet les ordres royaux `W` d'hiver, au plus
  `royal.orders_per_winter` de chaque type par hiver ; un accord `W X`, `W R`
  ou `W F` dont l'ordre autorisé est absent est consommé sans effet.
- **Rente.** À la fin de chaque tour, le roi gagne 1 R par fief constitué sur la
  carte (vacants et siens compris), créé et livré à la capitale de son joueur,
  même capturé. La reine gagne la moitié de cette rente, arrondie au supérieur,
  tant qu'elle est reine, douairière et trône vacant compris. Quand le trône
  est vacant, la régente perçoit aussi la rente du roi.
- **Reine et régente.** La reine est la conjointe du roi ; elle appartient à un
  autre joueur, n'a aucun pouvoir d'ordre, et garde son titre veuve (reine
  douairière). Elle exerce la régence tant que le roi est au cachot, ou jusqu'au
  couronnement quand le roi meurt sans héritier éligible ; elle la perd si elle
  meurt, est mise au cachot ou se remarie.
- **Fief de la couronne.** Quand un fief perd son titulaire et que son joueur
  n'a plus aucun noble vivant ni héritier de Claim, il revient immédiatement au
  joueur de la couronne (roi ou régente), vacant. Il produit et compte son point
  jusqu'à son octroi (`W G` du roi), et n'est jamais attribué par défaut. Sans roi ni
  régente, il reste vacant chez son joueur et fait retour à la couronne au
  couronnement d'un roi.
- **Seigneurie.** L'annexion `T X` et la montée de rang `T R` sont décrites dans
  [politique.md](politique.md#seigneurie-et-annexion) : le titre d'un fief ne
  change jamais par annexion ; le fief cédant par accord royal garde au moins 3
  territoires.

### Cartes bonus et calamités

Chaque joueur détient une main de cartes. À chaque tour d'action, les défausses
(`D C KIND` pour une carte bonus) et les cartes jouées sont appliquées avant le
tirage ; si la main dépasse encore la limite (suite à un don), les cartes en excès
sont défaussées au hasard ; le joueur pioche ensuite au plus `special_orders.draw_orders_limit`
cartes, tous decks confondus, dont au plus une du deck de nobles, sans dépasser
les places libres de la main partagée (`special_orders.hand_limit` = 3, cartes
de noble et de dignité comprises). Il n'y a aucun tirage en hiver et il
n'existe pas d'ordre de pioche d'événements (`T C`). Les cartes jouables passent
par une soumission `special` distincte des chaînes : `P KIND TER` est autorisé au
printemps, en été et en automne.

`G KIND Pn` (champ `special`) donne une carte de la main à la maison `Pn`, pour
un jeton d'ambassade (1 au départ, 1 de plus chaque hiver, au plus 2). Les dons
se résolvent après la pioche, à raison d'un don émis et d'un don reçu par maison
et par tour ; la carte est jouable au tour suivant. Détail :
[ordres-speciaux.md](ordres-speciaux.md#dons-de-cartes-et-jetons-dambassade).

La limite de main, la taille et la composition du deck, ainsi que les places de
calamité, sont chargées depuis `assets/balance.yaml`. La génération initiale du
deck est déterministe à partir de la seed de partie.

Les calamités sont mélangées aux cartes bonus. Une calamité rencontrée pendant
une pioche est mise de côté pour l'année suivante ; à l'hiver, après les
rituels des dignités, sa saison puis sa région sont tirées au hasard. La carte
compte `N + 1` régions et une saison frappe au plus une région sur
`calamity_slot_region_ratio` (2), arrondi au supérieur. Les tailles du deck
(18 calamités et 24 cartes bonus à 2 joueurs, 45 et 69 à 8, 63 et 99 à 12),
leur calibrage, les rumeurs d'augure et la publication des calamités de chaque
saison sont détaillés dans [`ordres-speciaux.md`](ordres-speciaux.md#calamités).
La vue d'état expose `specialDeckSize`, le nombre de cartes (bonus et
calamités) qui restent dans la pioche, affiché dans le compteur de main du
panneau d'ordres avec celui du deck de nobles.

Les calamités et les cartes bonus sont appliquées avant la résolution
simultanée des ordres d'armée :

- la peste frappe toute armée et tout noble qui commence ou termine le tour dans
  sa région : les occupants de départ avant la résolution, les arrivées (y
  compris par retraite) une fois mouvements et retraites réglés ; une armée ou
  un noble n'est frappé qu'une fois par tour ;
- le mauvais temps bloque les déplacements provenant de sa région et arrête
  ses moulins et ses villages, sauf pour un ordre autorisé par un Souterrain
  (`P SO XXX - YYY`, [ordres-speciaux.md](ordres-speciaux.md#souterrain)) ; le Beau temps double leur production ;
- la famine supprime les rations de terrain de sa région, sa rente
  seigneuriale et son revenu d'occupation ; la Récolte abondante les double ;
- le Renfort (`P RF TER`) ajoute `special_orders.effects.reinforcement_troops`
  troupe(s) à n'importe quelle armée, y compris neutre, sur `TER`, sans coût
  en ressources et sans égard au plafond de troupes
  ([`ordres-speciaux.md`](ordres-speciaux.md#renfort)) ;
- la révolte est une carte bonus conditionnelle qui crée des armées `NEUTRAL`
  sur un territoire, ou qui rend `NEUTRAL` une armée affamée (section 5).

La boucherie (`P BO AAA BBB`) est une carte bonus jouée sur une attaque, sans
mise ni noble exigés : avec les pertes du sacrifice et avant les retraites,
chaque adversaire de l'attaque (le défenseur et les autres armées qui attaquent
la case, hors soutiens et armées de l'attaquant) perd au moins une troupe, plus
une par boucherie supplémentaire sur la même attaque. Les pertes valent celles
du sacrifice de l'attaquant s'il l'emporte, la moitié arrondie à l'inférieur
sinon. Une armée réduite à zéro est détruite sans retraite ; ses nobles libres
sont capturés par l'armée attaquante, ou meurent si elle a disparu dans la même
résolution. Détail dans [`boucherie.md`](boucherie.md).

Le détail des cartes est suivi dans [`ordres-speciaux.md`](ordres-speciaux.md).

### Joueurs, départ et élimination

Une partie accepte de 2 à 12 joueurs, en ligne comme en local. Chaque joueur commence sur un territoire distinct qui
n'est ni un village ni une montagne, et qui compte au moins deux voisins
de soutien eux-mêmes non montagneux : cette réserve garantit à la fois que
la garnison de départ ne meurt jamais de faim et qu'il existe assez de
territoires voisins viables pour y placer les avant-postes de départ. Les
territoires de départ sont séparés d'au moins quatre étapes dans le graphe de
soutien. Parmi les placements valides, la génération retient
le plus équitable : celui qui laisse au joueur le moins bien servi la plus
grande part de la carte, mesurée en territoires au moins aussi proches de son
départ que de tout autre (une égalité de distance partage le territoire). Aucun
joueur n'est ainsi enclavé entre deux rivaux ni relégué dans un coin. Un
château y est construit gratuitement et devient
la capitale par défaut. Le joueur y reçoit sa garnison, ses nobles et ses
ressources de départ selon `assets/balance.yaml` ; il reçoit en outre
`starting_outposts` armées d'une troupe chacune, placées dès le début de la
partie sur autant de territoires voisins non montagneux distincts de sa
capitale, retenus en priorité pour leur ration de terrain la plus élevée.

Chaque territoire de départ possède un village dédié, situé à exactement deux
étapes de lui dans le graphe de soutien, à au moins trois étapes de tout
autre territoire de départ, et à au moins deux étapes de tout autre village :
aucun village n'est adjacent à un territoire de départ. La carte porte en
outre `N + 1` chefs-lieux neutres, séparés d'au moins trois étapes de tout
territoire de départ et d'au moins deux étapes de tout village dédié. Un
chef-lieu et un village dédié sont des infrastructures identiques en jeu (même
revenu, même possibilité de fortification) ; seul le chef-lieu sert de seed à
la partition régionale statique, calculée par BFS multi-source sur le
graphe de soutien et publiée avec la carte via `regions[].seed`. Les
chefs-lieux sont placés pour que les évêchés soient disputés : parmi les
placements admissibles, la génération retient celui où le moins de joueurs
occupent seuls leur évêché, chaque évêché touchant le bord de la carte sur une
longueur suffisante.

Un joueur est éliminé lorsqu'il ne contrôle plus aucun territoire et ne possède
plus aucune armée. Les nobles seuls ne maintiennent pas un joueur en lice. Le
dernier joueur vivant gagne la partie.

## 3. Carte, terrains et villages

### Génération et graphe

La carte est générée de manière déterministe à partir d'une seed. En partie
online, la seed est celle que les joueurs ont choisie par un vote dans le salon
d'attente (compte de Borda sur trois candidates, voir `architecture.md`), et la
carte n'est générée qu'une fois tous les joueurs arrivés. Elle contient
`8 x joueurs` territoires de jeu et `(joueurs + 1) x 4` territoires
supplémentaires, et porte `2 x joueurs + 1` villages neutres au total :
`joueurs + 1` chefs-lieux et un village dédié par territoire de départ (voir
« Joueurs, départ et élimination » ci-dessus). Les territoires sont des
polygones nommés par une commune de `communes.csv` ; le trigramme de la
commune est l'identifiant unique du territoire, exactement trois lettres
majuscules, unique et stable pour une seed donnée.

Chaque frontière géométrique commune à deux territoires est conservée et porte
un type, fixé par le générateur de carte :

| Type | Attaque | Soutien | Manœuvre |
|---|---|---|---|
| Simple | oui | oui | oui |
| Marais | non | oui | oui |
| Lac | non | non | oui |
| Montagnes | non | non | non |

Chaque ordre ou règle qui regarde un voisin utilise l'une de ces trois portées.
L'attaque (`A`) ne traverse que les frontières simples. Le soutien traverse
aussi les marais : c'est la portée des soutiens, mais aussi des
retraites, du ravitaillement, des distances d'hiver, des moulins, de la règle de
prospérité, du recrutement d'une troupe, de la protection contre la peste, du
contrôle et des fiefs. Seule la manœuvre (`M`) traverse aussi les lacs.
« Adjacent », sans précision, désigne l'adjacence de soutien ; l'attaque et la
manœuvre précisent la leur. Le détail est dans [frontieres.md](frontieres.md).

La carte respecte ces invariants :

- il n'existe pas de liaison artificielle sans frontière commune, hormis les
  contacts par un point ci-dessous ;
- une frontière visible mesure au moins 24 px sur la carte de référence
  (quatre joueurs, carte carrée de 837 x 837 px), seuil proportionnel à la
  taille moyenne des territoires sur les autres cartes : deux territoires qui ne
  se touchent que par un point ou par un contact plus court n'ont aucune
  frontière commune. Ce contact est un lac (seule la manœuvre le traverse, ce
  qui crée un raccourci) ou des montagnes (rien ne passe) ; les montagnes
  s'imposent si l'un des territoires est une montagne, si une frontière de
  montagnes aboutit au même sommet ou si un lac dépasserait le plafond de
  manœuvre ;
- le graphe d'attaque est connexe ;
- le graphe de soutien est connexe, sans territoire à moins de deux voisins de
  soutien, et compte au plus deux points d'articulation (des verrous) : hors
  d'eux, toute paire de territoires est reliée par au moins deux chemins sans
  territoire intermédiaire commun ;
- chaque territoire respecte, selon son terrain, un nombre maximal de voisins
  pour chaque portée :

  | Terrain | Manœuvre | Soutien | Attaque |
  |---|---|---|---|
  | Montagne | 4 | 3 | 3 |
  | Marécage | 4 | 3 | 3 |
  | Colline | 4 | 4 | 3 |
  | Forêt | 5 | 4 | 4 |
  | Plaine | 5 | 5 | 4 |

  (un contact par un point peut ajouter un voisin de manœuvre).

Le générateur tire le type de chaque frontière selon les terrains qu'elle
sépare (marais près des marécages, montagnes près des montagnes, lacs sinon),
sans jamais rompre ces invariants.

Les armées se déplacent d'une case adjacente au plus par résolution, quelle que
soit la nature du terrain. Le terrain influence la production de rations et les
contraintes de génération, pas une vitesse de déplacement cachée.

### Production

Les territoires sauvages ne produisent pas de ressource `R` stockable. La
production vivrière instantanée, consommée sur place et perdue si elle n'est
pas utilisée, vaut :

- 2 rations en plaine ;
- 1 ration en forêt ;
- 1 ration en colline ;
- 0 ration en montagne ;
- 1 ration en marécage.

Un château ou un village n'ajoute aucune ration : seul le terrain nourrit une
armée sur place. La famine supprime les rations de terrain de sa région ; la
Récolte abondante les double. La table est dans `assets/balance.yaml`
(`ration_terrain`).

Une case ne porte qu'une seule infrastructure.

Deux flux distincts alimentent la ressource `R`, détaillés dans
[economie.md](economie.md#rente-seigneuriale-et-revenu-doccupation) :

- **les revenus directs**, versés directement à une capitale à chaque saison
  d'action (jamais en hiver), en fin de tour (section 5), sans pouvoir être
  interceptés :
  - la **rente seigneuriale** : un territoire d'un fief rapporte
    `seigneurial_rent` R à la **capitale du fief**, plus un bonus à plat de
    `village_bonus` R s'il porte un village de niveau 1 ou plus et de
    `fief_capital_bonus` R s'il est la capitale du fief. Un territoire de fief
    occupé contre son détenteur ne verse aucune rente tant que l'occupation
    dure, et la rente de tout le fief est perdue tant qu'une armée adverse
    occupe sa capitale ;
  - le **revenu d'occupation** : un territoire occupé par une armée rapporte
    `occupation_income` R, plus le bonus de village, à la capitale du joueur
    occupant, seulement si un de ses nobles est présent ; il ne s'applique pas
    aux territoires d'un fief du joueur occupant. La capitale du joueur hors
    fief rapporte à sa propre capitale sans noble tant qu'aucune armée adverse
    ne l'occupe. Sans capitale, le revenu de chaque territoire va au château
    contrôlé le plus proche, sinon au village contrôlé le plus proche, sinon il
    est perdu.
  La famine supprime ces revenus dans la région du territoire qui les produit ;
  la Récolte abondante les double ;
- **la production physique** : un village de niveau `L` produit `L` R
  (`village_production` par niveau) dans son propre stock ; un moulin de niveau
  `N` produit `N` R (`mill_production` par niveau) versés au village ou
  château le plus proche à portée de ravitaillement (à distance égale, le
  village), hors ruines, de même allégeance, sinon sur sa propre case. Cette production reste en stock sur
  place : elle ne se déplace que par le ravitaillement des armées, un ordre de
  transfert ou l'hiver. Le mauvais temps l'arrête, le Beau temps la double.

Un village est une infrastructure rare et neutre à la génération ; il ne
peut pas être construit. Il a un niveau de 0 à `village_max_level` (3) ; les
villages générés sont de niveau 1, et un village de niveau 0 est en ruine :
il ne produit rien. Un château construit sur un village le remplace et
conserve le stock de la case.

## 4. Information et divulgation par joueur

La géographie de `map.json` est commune. Dans la v1, les éléments de la couche
dynamique restent également visibles : contrôle, ressources, taille des
armées, infrastructures et localisation des nobles. Le brouillard de guerre
qui pourrait réduire ces informations est une extension séparée.

La divulgation des ordres et des combats suit cependant une règle distincte.
Elle limite les chiffres qui décrivent les intentions et les affrontements :

- **Chaînes connues :** un joueur connaît les chaînes qu'il a lancées. Le
  détenteur d'un noble otage connaît également les chaînes émises par ce noble,
  même lorsqu'elles sont lancées par son propriétaire. Cette connaissance reste
  valable tant que la chaîne reste compatible avec la progression de l'armée.
  Si une chaîne différente, lancée par un noble adverse, remplace celle-ci, le
  propriétaire de l'armée connaît le remplacement et la nouvelle chaîne n'est
  pas révélée aux tiers par cette seule réception. Un tiers qui connaissait la
  chaîne précédente conserve cette information tant que les actions publiques
  de l'armée restent compatibles avec sa trajectoire connue ; une action
  contradictoire invalide alors cette connaissance.
- **Combats impliqués :** un joueur reçoit le résultat exact d'une attaque dans
  laquelle il intervient comme attaquant, défenseur ou soutien. Cela comprend
  les forces pertinentes et le résultat du combat.
- **Combats non impliqués :** le joueur voit que les ordres ont été traités et
  leur résultat général, mais pas le détail des puissances engagées.
- **Fin de partie :** le secret des chaînes et des combats s'arrête avec la
  partie. Une fois la partie finie, la chronique du royaume (bilan de la
  partie : courbes, faits marquants, statistiques et prix) lit tous les combats
  et tous les ordres de tous les tours et les révèle à chaque membre, joueur ou
  observateur : qui s'est battu contre qui, avec quelles forces, et quel noble
  menait quelle armée. Tant que la partie dure, la chronique ne contient que
  les faits publics et les combats auxquels le lecteur a pris part. Les
  rapports de tour gardent, eux, leur filtrage par joueur.

Cette règle concerne les chaînes et les combats. Elle ne constitue pas encore
un brouillard de guerre général sur les tailles d'armées ou les ressources.
En ligne, le serveur applique cette règle et ne renvoie à chaque joueur que
sa projection filtrée ; un hôte observateur reçoit la projection complète. La
session hotseat locale renvoie la projection globale, sauf lorsqu'un joueur
est demandé explicitement.

## 5. Armées, combats et logistique

<a id="gdd-armies-force"></a>

### Armées et force

Une armée est l'unique entité de force d'un territoire. Elle porte un
propriétaire et une taille abstraite en troupes. Toutes les troupes d'une armée
partagent la même chaîne ; il n'existe pas d'ordres mixtes au sein d'une armée.

Une attaque est un déplacement vers une case de l'autre côté d'une frontière simple. Deux attaques qui
convergent vers une même case restent des contendantes distinctes, même si
elles appartiennent au même joueur. Pour cumuler des forces, il faut un soutien
explicite.

Les règles de combat sont les suivantes :

- la force d'attaque est la taille de l'armée attaquante, augmentée de `+1` si
  elle est commandée par un noble ;
- une attaque d'une armée commandée par un noble libre de sa couleur peut
  porter une **mise** (`XXX A YYY n`) : `n` troupes sacrifiées, plafonnées à la
  taille de l'armée (le rapport le signale), qui
  s'ajoutent à la force d'attaque de cette armée seule, pas à ses soutiens. Si
  l'attaque n'aboutit pas, l'armée perd les `n` troupes ; si elle l'emporte,
  elle ne perd que celles qui étaient nécessaires, soit
  `min(n, max(0, F + 1 − B))` où `F` est la force du plus fort adversaire et `B`
  la force d'attaque sans la mise (zéro si la victoire n'en avait pas besoin).
  Une armée réduite à zéro disparaît : son noble est capturé par l'armée
  attaquée si elle tient sa case et porte un noble, et meurt sinon. Sans noble
  libre, la mise est refusée (`sacrifice_no_noble`) ;
- la force d'un soutien est la taille de l'armée soutenante, sans aucun bonus
  de noble (ni commandement `+1` ni dignité D'Arc) : le bonus ne vaut qu'en
  attaque ou en défense de l'armée commandée ;
- la défense d'une armée inclut le même bonus de commandement de `+1`, en plus
  du bonus fixe d'un château le cas échéant ;
- une attaque coupe un soutien si elle vise l'armée soutenante, vient d'un
  autre joueur et d'une case différente de la cible soutenue (la destination
  d'un soutien offensif, la case tenue d'un soutien défensif), même si
  l'attaque échoue ; un soutien est aussi coupé lorsque l'armée soutenante est
  délogée ;
- un soutien exige que l'armée soutenante soit adjacente (soutien) à l'armée
  soutenue ; un soutien offensif exige de plus que l'attaque soutenue soit
  possible, donc que `YYY` et `ZZZ` soient séparés par une frontière simple ;
- une attaque ne coupe un soutien que si elle est possible : un ennemi séparé de
  l'armée soutenante par un marais, un lac ou des montagnes ne le coupe pas ;
- toutes les intentions sont calculées ensemble avant les déplacements ;
- la plus haute force strictement unique gagne ;
- une égalité au sommet produit un statu quo, y compris sur une case vide ;
- une attaque contre une armée du même joueur qui reste sur place se résout
  comme toute autre : elle déloge l'armée si sa force dépasse la défense et
  chaque autre attaque sur cette case, et l'armée délogée bat en retraite selon
  les règles habituelles ;
- lorsque deux armées s'attaquent mutuellement (face-à-face), la plus forte
  l'emporte et déloge l'autre si elle bat aussi les autres attaques sur sa
  destination ; à égalité, ou entre armées du même joueur, les deux échouent ;
- une attaque qui échoue continue d'empêcher les autres attaques d'entrer sur
  sa destination, même si son armée est délogée, sauf si elle a perdu un
  face-à-face ;
- des attaques en cercle (A vers B, B vers C, C vers A) réussissent toutes
  lorsque rien d'autre ne s'y oppose ;
- une révolte jouée sur un territoire tenu par une armée est une attaque de ce
  territoire sur lui-même, par une armée `NEUTRAL` de la somme des jets et sans
  soutien (ordres-speciaux.md) : elle se résout avec les autres attaques du
  tour, face à la défense de l'occupant, soutiens défensifs compris. Comme toute
  attaque, elle coupe les soutiens que l'armée attaquée apporte depuis sa case,
  et l'occupant qui quitte la case par une attaque réussie n'est pas rattrapé :
  les rebelles s'installent alors sur la case vide, sous réserve de ses
  fortifications ;
- une armée délogée perd son déplacement et doit battre en retraite ; les
  rebelles qui échouent battent en retraite de la même façon, et leurs retraites
  se résolvent avec celles de tous les autres combats du tour ;
- une manœuvre (`M`, section 6) est planifiée au début du tour et appliquée à
  la fin. Les troupes qui restent sur l'origine forment la force de l'armée pour
  tout le tour : défense, soutiens défensifs reçus, bonus de commandement de
  `+1` seulement si un noble reste. Les troupes qui partent n'ont aucun effet
  sur le combat. Une armée qui part en entier n'a plus de troupe pour se
  défendre, mais les soutiens défensifs qu'elle reçoit s'appliquent quand même
  (ils ne dépendent que de sa présence et de son ordre, qui n'est pas une
  attaque) ; sans soutien, seul le bonus fixe d'un château la défend. Le bonus
  de commandement exige qu'au moins une troupe reste. Elle n'attaque ni ne
  soutient. Une armée délogée bat en retraite en entier et ne manœuvre pas ;
  une attaque sur l'origine n'annule pas la manœuvre. À la fin du tour, après
  les retraites, les groupes des armées non délogées arrivent simultanément,
  groupe par groupe dans l'ordre d'apparition : une destination vide et non
  contestée reçoit le groupe, qui s'y installe ; une destination occupée par une
  armée alliée (y compris le défenseur qui vient de tenir ou l'attaquant allié
  qui vient de l'emporter) le fusionne avec elle ; une destination tenue par
  l'ennemi, prise par un attaquant adverse ou vide mais contestée renvoie le
  groupe sur l'origine ; des groupes de propriétaires différents vers une même
  case vide n'arrivent pas, ceux d'un même propriétaire s'empilent. Les arrivées
  s'ajoutent à l'armée présente après ses propres départs ;
- un groupe de manœuvre n'attaque pas et est repoussé par une destination
  contestée. Il peut toutefois fusionner avec l'attaquant allié qui remporte le
  combat sur sa destination ; les attaques adverses qui perdent ce combat ne
  l'empêchent pas d'arriver. Si aucun attaquant n'atteint la case, la
  destination reste contestée et le groupe est repoussé. Une destination est contestée
  lorsqu'au moins une attaque, quel qu'en soit l'auteur, y participe et qu'aucune armée
  attaquante ne remporte le combat (statu quo ou défense conservée) ;
- un château, ou un village fortifié ([economie.md](economie.md#village-fortifié)),
  apporte son bonus défensif fixe, même sans armée, tant qu'il reste
  **ancré** — membre d'un fief ou capitale d'un joueur (voir
  [titres.md](titres.md#contrôle-et-occupation)) — sauf si tous les attaquants
  appartiennent à son propriétaire (auto-capture d'une place amie vide) ; un
  château ou un village fortifié vide qui n'est ni membre d'un fief ni la
  capitale d'un joueur est **inerte** et n'apporte aucun bonus ; le château de
  la capitale d'un fief est une cité et apporte à la place un bonus fixe
  supérieur, sans cumul avec le bonus de château (voir
  [titres.md](titres.md#constitution-dun-fief)) — un village fortifié ne peut
  jamais être la capitale d'un fief, qui exige un château ;
- lorsque des ordres dépendent les uns des autres en cycle, les mouvements
  réussissent dès qu'une résolution cohérente avec ces règles le permet
  (mouvement circulaire).

### Ravitaillement et famine

Le ravitaillement est résolu en fin de tour d'action (voir section 2), sur les
positions et le contrôle territorial définitifs du tour, territoires tout
juste capturés compris : rente seigneuriale, revenu d'occupation, production des villages et des
moulins, rations de terrain, puis famine. Une armée de `N` troupes sur une case demande :

`coût = 2^(N - 1)`

La production vivrière de la case est consommée par l'armée qui l'occupe,
jusqu'à hauteur de sa demande. Le surplus est perdu ; le reste constitue la
demande à ravitailler.

La **grille** d'un joueur est l'ensemble de ses nœuds (châteaux et villages
actifs, dépôts de vivres, capitale hors fief ; jamais une armée) reliés entre eux
par des chaînes d'au plus `supply_range` territoires adjacents, quel que soit
leur contrôleur ; seule une case occupée par une armée qui n'est pas la sienne
coupe la chaîne (voir [economie.md](economie.md#grille-de-ravitaillement)).
Les stocks de ses châteaux, villages et moulins forment les sources de
ravitaillement ; une armée à portée d'une case de la grille tire sur **tous les
stocks de la grille**, du plus proche au plus lointain. Un château ou un
village en ruine (section 7) n'est pas une source, sauf le château capitale
d'un fief. Une armée consomme en priorité le stock de sa case lorsqu'elle la
contrôle. Le flux traverse les cases quel que soit leur contrôleur et
n'est arrêté que par une armée qui n'est pas celle du joueur : la case qu'elle
occupe n'est ni atteinte ni traversée, et elle **coupe** en deux une grille dont
elle tient une case. Un château, un village ou un dépôt qu'une armée du joueur
occupe contre son contrôleur est un nœud du joueur. Les stocks
d'une case **occupée contre son contrôleur** (titres.md) restent sur place :
le contrôleur n'y a plus accès, et ils servent de source à l'occupant, au plus
proche. La portée de ravitaillement est de 3 cases (`supply_range`) depuis
chaque nœud de la grille ; un dépôt de vivres contrôlé, non occupé et relié à la
grille en est un nœud, alors qu'un territoire nu ou qui ne porte qu'un moulin
n'en est pas un.

La **valeur ravitaillée** `s` d'une armée est la plus grande taille dont le coût
`2^(s - 1)` tient dans les rations qu'elle atteint (`s = 0` si elle n'en
atteint aucune).

En cas de déficit, la production et les stocks des sources d'un joueur forment
une réserve commune, servie armée par armée dans l'ordre inverse de la famine :
les armées passent en famine en commençant par les plus éloignées de leur
source, puis les plus grosses, puis le trigramme décroissant, et sont donc
servies en commençant par les plus proches, puis les plus petites.

1. une armée dont la demande tient dans ce qui reste de la réserve la prend en
   entier ;
2. sinon, elle passe en famine et ne prend que les rations qui nourrissent sa
   valeur ravitaillée `s`, calculée sur ce qui reste ; le reliquat passe aux
   armées servies après elle ;
3. ce qu'aucune armée ne prend reste en stock ; les stocks des châteaux,
   villages et caches contrôlés sont entamés du plus petit au plus grand, avec
   le trigramme territorial comme départage.

Exemple : une réserve de 7 rations sert une armée de 4 troupes sur la source
(8 rations) puis une armée de 2 troupes plus éloignée (2 rations). La première
passe en famine avec `s = 3` et prend 4 rations ; la seconde prend ses 2
rations ; la dernière ration reste en stock.

Une armée dont la demande n'est pas couverte à la fin du tour
est marquée **affamée**, un statut qui persiste jusqu'à la résolution de
ravitaillement suivante. Pendant tout le tour suivant, une armée affamée
se défend à la force `s - 1` (au plus sa taille), même si elle est commandée
par un noble : le bonus de noble ne s'applique alors pas. Elle ne peut ni
attaquer (son ordre d'attaque est invalide), ni soutenir, ni émettre de
transfert de ressources (`T`, section 6). Ce premier tour
de famine ne lui inflige aucune perte de troupe ni pillage de l'infrastructure
de sa case, ce qui laisse au joueur tout le tour suivant pour réagir en
déplaçant l'armée ou en lui envoyant des ressources par transfert.

À la résolution de ravitaillement du tour suivant, son statut est recalculé
exactement comme celui de n'importe quelle armée : si elle a atteint une
source suffisante entre-temps, elle redevient valide dès ce tour. Si elle est
encore en déficit alors qu'elle est déjà affamée, elle pille automatiquement
l'infrastructure de sa case si elle en occupe une qui n'est pas déjà en ruine
(section 7) : le bonus de pillage, diminué de sa demande résiduelle, peut la
sortir de famine. Si le pillage est
insuffisant ou impossible, elle perd autant de troupes qu'il en faut pour
revenir à sa valeur ravitaillée `s`, et n'est alors plus affamée. Si `s = 0`,
elle disparaît : personne ne pouvant capturer ses nobles, ils meurent avec
elle, et sa case garde son contrôleur.

Tant qu'elle est affamée, une armée de joueur est aussi exposée à la carte
**Révolte** : tout joueur qui la détient, propriétaire de l'armée compris,
peut la jouer sur le territoire de l'armée (`P RE TER`) sans autre condition.
La carte vise alors l'armée, et non le territoire, même si celui-ci remplit
aussi une condition territoriale de révolte : elle ne lève aucune armée
rebelle et ne livre aucun combat. Les cartes jouées sur une même armée sont
résolues ensemble, avant les mouvements : leurs jets, bornés par la balance
comme pour toute révolte, s'additionnent. Si le total est **supérieur ou
égal** à la taille de l'armée, elle devient `NEUTRAL` avec toutes ses troupes
sur sa case : sa chaîne est annulée et les nobles libres de son ancien
propriétaire présents sur la case meurent. Sinon, l'armée reste à son
propriétaire et les cartes sont dépensées sans effet. L'armée neutre suit
ensuite la règle de famine des armées neutres : elle perd une troupe par tour
tant que la production locale de sa case ne la nourrit pas.

## 6. Ordres et chaînes de commandement

<a id="gdd-chain-syntax"></a>

### Syntaxe

Une chaîne commence par le trigramme du noble émetteur, suivi d'une ligne par
ordre. Les commentaires commençant par `#`, les lignes vides et la casse sont
normalisés par le parser.

```text
JEA # noble émetteur
BRI A ATL
BRI S ATL - NOR
(BRI S ATL)
(ATL A NOR)
BRI M BRI+
BRI M ATL/2 NOR+
P BRI
BRI M ROS/2 ATL+
```

Une ligne entre parenthèses est une transition `loop`. Une ligne sans
parenthèses est `single`.

Les ordres sont :

| Symbole | Syntaxe | Effet |
|---|---|---|
| `A` | `XXX A YYY [n]` | Déplacement ou attaque vers `YYY`, de l'autre côté d'une frontière simple ; `n` est la mise de troupes sacrifiées d'une armée commandée par un noble (voir section 5). |
| `S` | `XXX S YYY` ou `XXX S YYY - ZZZ` | Soutien défensif de `YYY`, ou soutien offensif de l'attaque `YYY` vers `ZZZ`. |
| `M` | `XXX M DEST [DEST …]` | Manœuvre : déplace pacifiquement l'armée, la répartit en groupes envoyés vers des destinations voisines (frontière simple, marais ou lac) ou la maintient sur `XXX`, sans combattre (voir ci-dessous). |
| `P` | `P XXX` | Pille l'infrastructure de la case occupée (la dégrade ou la détruit, voir section 7) et crédite le bonus de pillage à la source alliée la plus proche. En boucle, `(P XXX)` pille à chaque saison tant que la case porte une infrastructure pillable. |
| `T` | `XXX T YYY N` | Transfert d'action vers un nœud (château ou village actif, dépôt de vivres) ou une armée d'un autre propriétaire, à portée de la grille de ravitaillement (voir [economie.md](economie.md#transfert-de-ressources)). `N` est plafonné à `2^(taille - 1)`. |

**Manœuvre.**

Syntaxe : `XXX M DEST [DEST …]`, avec `DEST = TER[/N|+][*NOB…|*]`.

- `TER` est voisin de `XXX` par une frontière simple, un marais ou un lac, ou égal à `XXX`. `TER` seul vaut `TER/1`.
- `TER/N` envoie `N` troupes (`N ≥ 1`) ; `TER+` envoie toutes les troupes non
  affectées aux autres destinations (le reste peut être nul). Un seul `+` est
  permis, sur la dernière destination.
- Les troupes non affectées, sans `+`, restent sur l'origine. Une destination
  répétée additionne ses troupes (`YYY/2 YYY` = `YYY/3`). L'origine peut être
  une destination (`XXX+`, `XXX/N` : troupes qui restent).
- Les groupes `/N` sont servis dans l'ordre d'apparition, `+` reçoit le reste ;
  si la somme des `/N` dépasse la taille, les dernières destinations ne
  reçoivent rien.
- Suffixes dans cet ordre : `TER`, puis `/N` ou `+`, puis `*NOB` (un noble) ou
  `*` (tous les nobles restants).
- Les nobles non affectés suivent le groupe qui porte la chaîne (le dernier
  groupe listé) ; `*NOB` et `*` les affectent à un autre groupe. Un noble
  affecté à un groupe qui n'arrive pas reste avec les troupes de l'origine ;
  si aucune troupe n'y reste, il suit le groupe qui porte la chaîne, ou à
  défaut le dernier groupe arrivé (un noble ne reste jamais seul sur une case
  vide), sans invalider l'ordre.
- `M` est une lettre d'hiver pour d'autres ordres (`M N` mariage, `C M` moulin) :
  le parser distingue par la position dans la ligne.

Les exemples `XXX M YYY+` (toute l'armée), `XXX M YYY/2` (deux troupes, le reste
demeure), `XXX M YYY/2 XXX+` (la chaîne reste avec le reste) et `XXX M XXX+`
(armée qui reste sur place) n'appellent aucun cas particulier. Les règles de
combat et d'arrivée sont en section 5.

Chaque groupe est traité au mieux : un groupe qui n'arrive pas n'empêche pas
les autres d'arriver ni la chaîne de continuer. La chaîne suit le groupe de la
dernière destination listée (pas forcément le dernier arrivé) ; seul ce groupe
porteur compte : s'il n'arrive pas ou ne reçoit aucune troupe, la chaîne est
abandonnée. `M` n'est pas nécessairement le dernier ordre de la chaîne.

En mode `loop`, l'ordre est réécrit à chaque saison : les destinations déjà
servies sont retirées, `+` est recalculé sur la taille courante, et la chaîne
reste sur l'armée d'origine jusqu'à ce que tous les groupes soient livrés (un
`+` sans troupe disponible compte pour fait), puis suit le dernier groupe.
Exemple : `YYY/2` livré, `ZZZ+` non livré, l'ordre de la saison suivante est
`XXX M ZZZ+`. Une manœuvre en boucle menée à son terme fait avancer la chaîne :
`(XXX M XXX+)` ne met pas l'armée en veille. Pour attendre plusieurs tours
sur place avant d'agir, la chaîne enchaîne des maintiens :
`XXX M XXX+`, `XXX M XXX+`, `XXX A YYY` attaque YYY au troisième tour.

`M` est soumis au mauvais temps comme les autres ordres de mouvement : armée
source dans une région touchée, ordre invalide (la chaîne attend) ; groupes dont
la destination est touchée, retirés ; plus aucun groupe, ordre invalide. Aucune
exemption pour le groupe `XXX`. Un Souterrain `P SO XXX - YYY` fait exception pour
la destination `YYY`, quel que soit le temps sur `XXX` et `YYY` ; les autres
destinations touchées ne reçoivent aucune troupe.

Collision de chaînes : lorsqu'une armée issue d'une manœuvre fusionne avec une
armée qui porte une chaîne, ou que des groupes de chaînes différentes se
retrouvent sur la même case (armée alliée en place, attaquant allié vainqueur,
case libérée par un reste nul, convergence de groupes du même propriétaire), une
seule chaîne continue, à condition qu'au moins l'une ait encore des ordres pour
le tour suivant (index courant avant le dernier ordre, ou chaîne en boucle). Une
chaîne qui se termine avec la manœuvre n'est pas concernée. Entre deux chaînes
qui ont des ordres restants, la plus récemment émise continue et l'autre est
abandonnée ; émises le même tour, les deux sont annulées. Le tour d'émission est
le champ `emittedTurn` de la chaîne ou, pour une chaîne qui n'en porte pas, le
tour courant moins son index courant. L'abandon d'une chaîne qui avait des
ordres restants est signalé au rapport (`maneuver_chain_discarded`). Cette règle
ne concerne que `M`.

Raisons de rapport propres à `M` : `maneuver_complete`, `maneuver_partial`,
`maneuver_failed`, `maneuver_chain_discarded`, `maneuver_friendly_fusion`,
`invalid_maneuver_noble_assignment`.

Un soutien peut viser toute nationalité. Un soutien défensif renforce l'armée
présente sur sa case au début du tour tant qu'elle y reste, quel que soit son
ordre (manœuvre, soutien, pillage, transfert, ou Sans Ordre), sauf une attaque : comme dans Diplomacy, une armée qui attaque renonce
à tout soutien défensif, même si son attaque échoue. Le soutien défensif est
aussi sans effet si la case est vide au début du tour ou si l'armée la quitte
par une manœuvre qui emmène toute l'armée ; il n'empêche alors pas une armée
adverse d'entrer sur la case libérée. Un soutien offensif renforce une attaque
précise et ne produit aucun effet si l'armée soutenue n'effectue pas cette
attaque. Un soutien offensif en boucle attend sur le même ordre tant que cette
attaque n'a pas lieu ou n'aboutit pas, et la chaîne n'avance qu'une fois
l'attaque soutenue réussie, ou dès que la case soutenue est sans armée.
Toutefois, un soutien offensif qui ouvre une chaîne reçue ce tour est rejeté à la
soumission lorsque l'armée soutenue est au joueur lui-même et que son ordre en
cours n'est pas l'attaque soutenue (`support_no_attack`).
Un soutien défensif est toujours un succès (`support_applied`, `support_cut` ou
`support_void`) : en boucle, la chaîne reste sur le même ordre tant que l'armée
soutenue occupe la case soutenue, et avance dès qu'elle ne l'occupe plus (armée
partie par une manœuvre complète ou une attaque
réussie, armée délogée ou détruite, case vide au début du tour), même si une
autre armée y entre. Si aucun ordre ne suit, la chaîne est consommée. Un soutien
défensif coupé ou sans effet n'interrompt pas la boucle. Le mauvais temps, lui,
le bloque comme les autres ordres (région de l'armée ou de la case soutenue
touchée, sauf Souterrain) : l'ordre est invalide et la chaîne attend.

Une chaîne `single` se casse au premier échec. Une chaîne `loop` reste sur
son ordre tant qu'il n'est pas accompli, puis passe à l'ordre suivant. Chaque
ordre a sa condition : un ordre qui échoue est retenté ; un soutien dépend de
l'attaque soutenue ou de la présence de l'armée soutenue (voir ci-dessus) ; un
transfert continue tant qu'il reste du stock à livrer ; un pillage continue
tant que la case porte une infrastructure pillable et se termine sans erreur
quand il n'y a plus rien à piller (ruine ou case sans infrastructure). Une
chaîne prend
aussi fin sur un ordre invalide à l'exécution (hors mauvais temps), la
destruction de l'armée qui porte la chaîne, son remplacement par une nouvelle
chaîne ou son abandon lors d'une fusion de chaînes.

Un transfert est résolu après les combats et les manœuvres, le long d'un chemin
calculé à la saisie de l'ordre ; une armée tierce (ni l'émetteur ni le
receveur) postée sur ce chemin l'intercepte : les ressources sont posées sur la
première case ainsi tenue. Une destination hors de portée rend l'ordre
invalide. Un transfert qui manque de ressources n'a aucun effet et n'interrompt
pas la chaîne. En boucle, un transfert vide le reliquat du stock par une livraison
partielle avant de progresser. Une armée affamée (section 5) ne peut pas
émettre de transfert. Les stocks présents sur les cases
ordinaires sont des sources de ravitaillement pendant les tours d'action ;
l'armée locale les consomme en priorité.

Une armée sans chaîne est Sans Ordre : elle n'exécute aucune action
automatique et tient sa case.
Toute erreur statique d'une chaîne est contrôlée au scellement : syntaxe,
forme d'un ordre, codes inconnus, non-adjacence, soutien défensif de sa propre case, transfert vers une armée ou un territoire de l'émetteur, manœuvre mal
formée (plusieurs `+`, `+` hors de la dernière destination, `N = 0`, noble
inconnu). Le scellement
est alors refusé avec la ligne fautive à corriger, et aucune partie de la
chaîne n'est reçue. À l'exécution, seules les conditions du monde (position de
l'armée, infrastructure, contrôle, route, nobles présents) peuvent casser une
chaîne, quel que soit son mode de liaison.

### Réception et capacité des nobles

Une chaîne est une émission complète. Un noble libre ou otage ne peut en émettre
qu'une par tour ; une nouvelle chaîne remplace celle portée par l'armée ciblée. La
chaîne s'applique à l'armée entière et son premier ordre indique explicitement
la position de réception.

Si plusieurs chaînes ciblent la même armée au même tour, leur réception
concurrente est invalidée : aucune de ces chaînes n'est reçue et l'armée ne
reçoit aucune nouvelle chaîne pour ce tour. Une chaîne déjà portée reste
inchangée.

Un noble `hostage` est détenu mais peut encore émettre une chaîne. Un noble
`dungeon` est au cachot et ne peut plus émettre. Les ordres d'hiver `O N NNN` et
`P N NNN` ne ciblent qu'un noble adverse détenu sur la case d'une armée du
joueur ; ils peuvent faire passer le statut de `hostage` à `dungeon` et
inversement. `hostage` est l'état par défaut après capture, sauf pour un noble
porteur de la dignité de bâtard, qui est placé directement au `dungeon`.

Les nobles chevauchent les armées : ils suivent les déplacements et les
retraites. Une manœuvre peut affecter explicitement les nobles présents, avec
`*` pour tous les nobles restants ou `*NNN` pour un noble précis.

- Manœuvre : les nobles qu'aucune destination ne réclame suivent le groupe qui
  porte la chaîne (la dernière destination listée), même si des troupes
  demeurent sur l'origine. Un noble affecté à un groupe qui ne reçoit aucune
  troupe, que le mauvais temps retire ou qui n'arrive pas reste avec les
  troupes de l'origine ; si aucune troupe n'y reste, il suit le groupe qui porte
  la chaîne, ou à défaut le dernier groupe arrivé. La manœuvre n'est jamais
  invalidée pour ce motif.
Un noble ne compte ni dans le ravitaillement
ni dans les pertes d'un combat ; un noble libre commandant fournit uniquement le
bonus fixe de `+1` décrit à la section 5.

Lorsqu'une armée est détruite sur une case occupée par une armée ennemie, les
nobles qu'elle portait sont capturés et deviennent `hostage`. Ils peuvent encore
émettre des chaînes, dont le détail sera connu du détenteur dans les parties en
ligne. Le détenteur peut les rendre à leur propriétaire en hiver avec `H N NNN XXX`, `XXX` portant une armée de celui-ci : ils réapparaissent libres sur `XXX`. Un joueur sans noble libre ou otage apte à émettre n'a pas
à soumettre de chaînes pendant une saison d'action.

### Retraites

Une armée défaite bat en retraite en bloc vers une destination adjacente
déterminée par ordre de priorité décroissant :

1. Case vide **ancrée** au retraité : membre d'un fief du retraité, ou sa
   propre capitale (voir [titres.md](titres.md#contrôle-et-occupation)), même
   si elle a été combattue ce tour.
2. Toute autre case vide non ancrée au retraité, sans château **ancré** (à
   quiconque) et non combattue ce tour ; une case que le retraité contrôlait
   simplement de façon positionnelle, y compris celle qu'il vient de quitter
   ce même tour, relève de cette deuxième priorité comme n'importe quelle
   autre case vide — seul l'ancrage donne la première priorité.
3. Armée amie adjacente non délogée (priorité aux armées non affamées, puis à
   la plus petite en troupes), avec fusion : la taille de l'hôte augmente de
   `N − 1` si la retraitante a `N ≥ 2` troupes, sinon de `1` (`N = 1` sans
   perte). Plusieurs armées retraitantes fusionnent séquentiellement sur un même
   hôte ami sans collision destructive.

À égalité dans un bucket, la destination la plus proche d'un château ou village
contrôlé par le propriétaire du retraité l'emporte, puis l'ordre lexicographique
(trigramme croissant). Pour les armées amies, le tri s'effectue par armée non
affamée d'abord, puis par taille croissante, puis distance à la source contrôlée
la plus proche, puis trigramme croissant.

La case d'origine de l'attaquant est toujours exclue. Un château **ancré** — 
membre d'un fief ou capitale d'un joueur, y compris neutre ou ennemi pour le
retraité — défend contre une retraite et n'est jamais une destination valide ;
un château vide **inerte** (ni fief, ni capitale, ni armée) redevient en
revanche une destination valide de deuxième priorité, comme l'absence de
château. Un château en ruine ne défend contre une retraite que s'il est la
capitale d'un fief ; sinon il est inerte. Deux armées qui doivent reculer sur
la même case vide, faute d'alternative, sont détruites si elles appartiennent à
des propriétaires différents ; si elles appartiennent au même propriétaire, la
première (trigramme de la case d'origine le plus petit) occupe la case et les
suivantes la fusionnent comme avec une armée amie (`N − 1` troupes ajoutées si
`N ≥ 2`, sinon `1`). L'ordre de traitement des armées en retraite suit le
trigramme croissant de leur case d'origine.

## 7. Infrastructures et contrôle

Les infrastructures appartiennent à leur case. Le joueur qui contrôle la case
en bénéficie ; il n'y a pas de propriétaire stocké sur l'infrastructure.

La prise de contrôle reste positionnelle hors fief : une armée qui s'arrête sur
une case en prend le contrôle. Ce contrôle est cependant **éphémère** hors
fief : un territoire ne reste « à quelqu'un » que tant qu'il est
**ancré** — membre d'un fief, capitale du joueur (une exception permanente,
même sans armée), ou actuellement occupé par une armée de ce joueur. Dès
qu'aucune de ces trois conditions n'est plus vraie, le territoire redevient
neutre (sans propriétaire), jusqu'à ce qu'une armée, quelle qu'elle soit,
s'y arrête à nouveau et le reprenne positionnellement. Une révolte `NEUTRAL`
qui s'arrête sur une case ne prend jamais le contrôle : elle l'occupe, ce qui
libère la case si son ancien contrôleur n'y a plus d'armée et ne l'ancre
autrement (voir [titres.md](titres.md#contrôle-et-occupation)).

Dans un fief, le contrôle est **transitif** (titres.md) : un membre
non-capitale reste contrôlé par le propriétaire du fief même lorsqu'une armée
adverse, ou une révolte `NEUTRAL`, s'y arrête (elle l'**occupe** sans le
contrôler) ; seule la conquête de la **capitale** du fief transfère le
contrôle de tous ses membres au conquérant en une seule fois.

**Conquête d'un fief.** La capitale d'un fief n'est conquise que par une armée
portant un **noble libre** de son propriétaire ; une armée sans noble
l'occupe sans la prendre. Le noble conquérant devient titulaire
**usurpateur** et l'ancien titulaire vivant devient **exilé** : un titre exilé
n'a aucun effet de jeu (ni rang, ni vote, ni bonus). Un fief
vacant conquis passe au conquérant sans usurpateur ni exilé. Le propriétaire de
l'exilé qui reprend la capitale avec une armée, noble ou non, restaure le titre
sans condition de rang. La mort de l'usurpateur rend le titre à l'exilé ; la
mort de l'exilé fait de l'usurpateur le titulaire officiel ; si les deux
meurent, le fief est vacant. Un fief conquis alors qu'il est déjà usurpé
dépossède l'usurpateur de tout, l'exilé d'origine restant exilé. Les ordres
`T D` (titre exilé ou usurpé) et `T C` (Claim) permettent d'y renoncer. Le
détail figure dans [titres.md](titres.md#conquête-dun-fief-par-un-noble).

| Infrastructure | Condition | Effet v1 | Coût |
|---|---|---|---:|
| Moulin | Construction sur case vide contrôlée, adjacente à un château ou village (voisinage requis pour la construction seulement, pas pour l'amélioration) | `N` R par niveau, versés à une seule infrastructure : le village ou château le plus proche, de même allégeance, sinon la case du moulin elle-même (voir [economie.md](economie.md#moulin)) | 3 / 5 / 7 |
| Dépôt de vivres | Aucune condition structurelle | Nœud de la grille de ravitaillement, seulement lorsqu'il est ancré ou occupé (voir ci-dessus) ; inerte sinon ; paie les investissements d'hiver, rapatrie son surplus vers la capitale et reçoit une ressource à la répartition d'hiver | 3 |
| Château | Aucune | +1 défense tant qu'il reste ancré ou occupé (voir ci-dessus), sinon inerte ; reçoit la rente seigneuriale de son fief lorsqu'il en est la capitale (§3) ; devient une cité (+2 défense au lieu de +1) lorsqu'il est la capitale d'un fief ([titres.md](titres.md#constitution-dun-fief)) ; en ruine, il n'apporte plus aucune défense (voir « Pillage et ruines ») | 10 |
| Village | Généré neutre, non constructible ; niveau de 0 à `village_max_level` (3), niveau 1 à la génération | Produit `village_production` R par niveau et par tour dans son propre stock (comme le moulin, il ne devient jamais inerte) ; ajoute le bonus de village à la rente ou au revenu d'occupation de son territoire ; un village de niveau 0 est en ruine et ne produit rien | — |

### Pillage et ruines

Une case ne porte qu'une infrastructure, et un pillage (`P`, section 6) ne
l'élimine pas toujours : il la dégrade selon son type.

| Infrastructure pillée | Effet |
|---|---|
| Moulin | Perd 1 niveau ; un moulin de niveau 1 disparaît. |
| Village fortifié | Sa muraille est détruite ; il garde son niveau. |
| Village non fortifié | Perd 1 niveau ; à 0, il est **en ruine**. |
| Château | Il est mis **en ruine**. |
| Dépôt de vivres | Il disparaît. |

Une ruine (château en ruine, village de niveau 0 sans muraille) ne peut pas
être pillée. Un château en ruine n'apporte aucune valeur défensive et ne
peut pas devenir la capitale d'un nouveau fief ni la capitale d'un joueur.
La case d'une ruine se construit comme une case vide : toute construction
d'hiver y remplace la ruine (son stock reste sur la case), sauf `C C` sur un
château en ruine, qui le reconstruit sur place au coût d'un château ; comme
un château neuf, ce château reconstruit devient la capitale de son joueur
s'il n'en a pas. Sur le château en ruine capitale d'un fief, seul `C C` est
accepté : toute autre construction y est refusée. Un
château ou un village en ruine n'est pas une source de ravitaillement et ne
reçoit ni rente, ni revenu d'occupation, ni la production d'un moulin, sauf si c'est le château capitale d'un fief : celui-ci reste capitale,
le fief n'est pas dissous, la capitale du joueur est conservée si c'était
elle, et il reste source de ravitaillement et point d'ancrage pour les
retraites, mais sans valeur défensive.

Le stock d'un château ou d'un village qui cesse ainsi d'être une source
s'ajoute au butin du pillage : il est crédité, avec le bonus de pillage
(`pillage_bonus`), à la source alliée la plus proche. Un château capitale de
fief mis en ruine garde son stock. Un château en ruine qui n'est la capitale
d'aucun fief cesse d'être la capitale de son joueur.

Un moulin dont l'infrastructure la plus proche est d'une autre allégeance (ou
qui n'a aucune infrastructure) produit sur sa propre case ; cette case devient
alors elle-même une source pour l'armée qui la tient. Un moulin sans contrôleur
(hors fief et hors capitale, sans armée d'un joueur) alimente l'infrastructure
neutre la plus proche, sinon produit sur sa propre case, et y accumule son
stock d'un tour à l'autre. L'armée qui en prend ensuite le contrôle trouve ce
stock sur place : il la ravitaille comme toute source et elle peut l'expédier
par un ordre de transfert (`T`). La contrainte de voisinage
productif ne s'applique qu'à la construction d'un nouveau moulin : un moulin déjà bâti peut
toujours être amélioré, même isolé, en payant sur son propre stock (voir
[economie.md](economie.md#moulin)). Une construction remplace la structure
existante uniquement lorsque la règle de l'ordre le prévoit : un château
construit sur un village remplace le village et conserve le stock de la case.

## 8. Évolution du document

Le cœur décrit dans les sections 1 à 7 constitue la base v1. Les ajouts futurs
doivent être introduits sous forme de règles complémentaires : politiques,
ordres spéciaux, diplomatie enrichie ou brouillard de guerre. Ils seront
proposés et suivis dans GitHub avant d'être intégrés au document.

## 9. Durée de partie et score final

Une partie est créée avec une durée comprise entre 1 et 50 années, avec une
valeur par défaut de 10 années. Une année conserve exactement quatre tours :
printemps, été, automne et hiver. Le compteur interne `year` commence à 1 ;
l'interface affiche l'année historique `1000 + year`, soit « Année 1001 » au premier
tour joué.

La partie se termine dans l'un de ces trois cas :

- un seul joueur reste en lice ;
- un joueur ou une alliance détient son seuil de suprématie (voir ci-dessous)
  au début de l'hiver, avant tout événement d'hiver (mariages, élections,
  etc.) ;
- le dernier tour de la durée choisie vient d'être résolu.

Les scores sont recalculés après chaque tour et sont visibles par tous les
joueurs.

### Score de titres

Le score d'un joueur est son score de titres : chaque titre détenu rapporte
1 point, quel que soit son rang (baronnie, comté, marquisat, duché, couronne,
papauté), y compris un fief vacant tant qu'il n'est pas dissolu. Les dignités, ni
l'évêché ni le cardinalat ne rapportent de point.
Territoire, infrastructure, armée, noble et ressource ne rapportent rien par
eux-mêmes.

Les mariages ajustent ce score (voir
[succession.md § Mariages et alliances](succession.md#mariages-et-alliances)) :

- le mariage retenu comme **tête active** des deux maisons est une alliance
  complète : aucun bonus individuel, les deux scores s'additionnent pour la
  victoire commune ;
- tout autre mariage entre deux maisons est un mariage d'influence : chaque
  maison gagne les titres détenus par le conjoint de l'autre maison (un par
  fief dont il est titulaire, +1 s'il est roi ; jamais son
  score bonifié). Le bonus est affiché à part (`alliance`).

Voir [titres.md § Score de titres](titres.md#score-de-titres) pour le détail.

### Seuils de suprématie

Deux seuils sont fixés dans `assets/balance.yaml` (bloc `victory`) en fonction
du nombre de joueurs : une part des territoires de jeu (8 par joueur) que le
joueur ou l'alliance doit tenir au travers de fiefs, divisée par la taille
d'un fief de référence (3 territoires, la taille vers laquelle pousse la scission des fiefs) et arrondie au supérieur.

- **Seuil solo** (75 % des territoires) : score requis pour un joueur sans tête
  active.
- **Seuil d'alliance** (90 %) : score combiné requis pour les deux époux d'une
  tête active. Il est toujours strictement supérieur au seuil solo.

| Joueurs | 2 | 3 | 4 | 6 |
|---|---:|---:|---:|---:|
| Seuil solo (titres) | 4 | 6 | 8 | 12 |
| Seuil d'alliance (titres) | — | 8 | 10 | 15 |

À deux joueurs, une alliance réunirait tous les joueurs : seul le seuil solo a
un sens.

Un joueur qui a une tête active ne peut jamais gagner seul, même si son score
atteint le seuil solo : seul le score combiné contre le seuil d'alliance est
évalué pour lui.

### Victoire majeure, victoire mineure, échec

À la fin de la partie, chaque joueur obtient l'un de ces trois résultats :

- **Victoire majeure** : un joueur sans tête active qui franchit le seuil solo
  gagne seul ; deux époux dont le score combiné franchit le seuil d'alliance
  gagnent ensemble, à égalité. Un unique survivant gagne toujours. Si aucun
  seuil n'est atteint à la durée choisie, le score le plus élevé l'emporte,
  avec les mêmes règles de tête active.
- **Victoire mineure** : parmi les joueurs reliés au vainqueur majeur par une
  chaîne de mariages d'alliance (hors mariage avec un bâtard), un seul obtient une victoire mineure : celui
  dont le lien a le poids d'alliance le plus élevé. Une égalité sur ce poids
  n'en désigne aucun.
- **Échec** : tout autre joueur, éliminé ou non.

Si plusieurs joueurs ou alliances remplissent la condition au même tour, ils
sont départagés dans cet ordre : victoire solo avant victoire d'alliance, score
le plus élevé, détention du titre de roi, plus grand nombre de territoires
contrôlés (les deux époux additionnés pour une alliance). Les ex æquo restants
sont tous vainqueurs majeurs. Une partie où personne ne détient de titre n'a
aucun vainqueur.

Voir [titres.md § Victoire majeure, victoire mineure, échec](titres.md#victoire-majeure-victoire-mineure-échec)
pour le détail.
