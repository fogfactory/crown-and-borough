# Économie et prospérité

**Milestone lié :** [Économie & Fiefs](https://github.com/fogfactory/crown-and-borough/milestone/19)
(le transfert de ressources a été livré dans
[Économie & Prospérité](https://github.com/fogfactory/crown-and-borough/milestone/8))

**Dépend de :** [Ravitaillement](ravitaillement.md) et
[Titres](titres.md) pour le modèle de contrôle et les fiefs ; la dîme
religieuse dépend de [Religieux](religieux.md).

Les règles ci-dessous sont celles du moteur : rations de terrain, rente
seigneuriale, revenu d'occupation, production physique, grille de
ravitaillement, transferts, hiver (rapatriement, répartition, conservation) et
prospérité sont implémentés, ainsi que leurs couches de carte et leur rapport
de tour. Chaque section renvoie à l'issue qui la porte.

## Vocabulaire

- **Contrôlé** : le statut de la case, dérivé de son ancrage ou de l'armée présente. Hors fief, la prise
  est positionnelle (dernier joueur dont une armée s'est arrêtée sur la case),
  mais son maintien est **éphémère** : la case ne reste au joueur que tant
  qu'elle est ancrée (fief, capitale du joueur) ou qu'une de ses armées y
  stationne encore ([#215](https://github.com/fogfactory/crown-and-borough/issues/215)).
  Dans un fief, il est transitif (joueur qui détient le fief). Voir
  [titres.md](titres.md#contrôle-et-occupation).
- **Occupé** : une armée est présente sur la case. Information dérivée, jamais
  stockée.

## Objectif

Le territoire contrôlé est la source de revenu principale, et une case isolée
ne peut pas nourrir une grosse armée sur place : la rente et le revenu
d'occupation dépendent du territoire tenu, la production des infrastructures
reste en stock sur leur case, et les rations de terrain sont faibles.

## Rations de terrain

Issue : [#191](https://github.com/fogfactory/crown-and-borough/issues/191).

Cette table fait foi, avec `gdd.md` §3 et §5. Objectif : borner le plafond
d'armée soutenable sans logistique, et faire du siège un vrai levier
d'affamement.

| Terrain | Rations |
|---|---:|
| Plaine | 2 |
| Forêt | 1 |
| Colline | 1 |
| Montagne | 0 |
| Marécage | 1 |

Un château ou un village n'ajoute aucun bonus à la production locale de sa
case : un siège en montagne (0 ration locale, aucun bonus) affame une armée qui ne
dispose d'aucune autre source de ravitaillement.

### Cartes météo et récolte

Les cartes se répartissent en deux familles, sans effet croisé :

| Carte | Effet économique dans sa région |
|---|---|
| Mauvais temps | Moulins et villages à l'arrêt (0 R), en plus du blocage des mouvements. |
| Beau temps | Annule le mauvais temps ; sinon, production des moulins et des villages doublée. |
| Mauvaise récolte | Rations de terrain, rente seigneuriale et revenu d'occupation supprimés. |
| Récolte abondante | Annule la mauvaise récolte ; sinon, rations de terrain, rente seigneuriale et revenu d'occupation doublés. |

La balance ne porte aucun bonus additif de météo. La récolte s'applique à la rente seigneuriale et au revenu d'occupation
(voir ci-dessous) exactement de la même façon, dans la région du territoire qui
produit ce revenu ; la météo s'applique à la production physique des villages
et des moulins.

## Position de départ

Issue : [#203](https://github.com/fogfactory/crown-and-borough/issues/203).

Cette section détaille et complète `gdd.md` §2. Objectif :
garantir que chaque position de départ reste viable sous la table de rations
ci-dessus, et donner à chaque joueur de quoi étendre son territoire dès le
premier tour.

Le territoire de départ n'est jamais une montagne et compte toujours au moins
deux voisins de soutien eux-mêmes non montagneux ; son terrain naturel
(plaine, forêt, colline ou marécage) n'est en revanche jamais réécrit. Cette
seule contrainte de filtrage suffit à garantir la viabilité économique du
premier tour : une garnison de deux troupes (`starting_troops`) coûte 2 R par
tour, couverts par la ration locale (au moins 1 R hors plaine) complétée par
le revenu territorial de la capitale et son stock de départ
(`starting_resources`), quel que soit le terrain retenu.

En plus de sa garnison, chaque joueur reçoit `starting_outposts` armées d'une
troupe chacune, placées dès la création de la partie sur autant de
territoires voisins non montagneux distincts de sa capitale — retenus par
ration de terrain décroissante, puis par trigramme croissant en cas d'égalité.
Une armée d'une troupe coûte 1 R par tour, toujours couvert par la seule
ration locale d'un terrain non montagneux : un avant-poste ne dépend donc
d'aucun stock ni d'aucun ravitaillement pour se nourrir. Un avant-poste ne
porte aucune infrastructure ni aucune ressource propre à la création, mais
étant adjacent à la capitale (un château), il satisfait la condition de
voisinage productif requise pour y construire un moulin dès le premier hiver.

## Rente seigneuriale et revenu d'occupation

Issues : [#192](https://github.com/fogfactory/crown-and-borough/issues/192)
(hors fief), [#196](https://github.com/fogfactory/crown-and-borough/issues/196)
(fiefs), [#927](https://github.com/fogfactory/crown-and-borough/issues/927)
(noble, bonus, occupation).

L'économie repose sur deux flux distincts :

- les **revenus directs** : la **rente seigneuriale** (territoires d'un
  fief) et le **revenu d'occupation** (territoires occupés par une armée) sont
  versés directement à une capitale ; ils sont décrits dans cette section ;
- la **production physique** : villages et moulins sont des infrastructures
  dont la production reste en stock sur place et ne se déplace que par le
  ravitaillement des armées, un ordre de transfert ou l'hiver (voir
  « Production physique » ci-dessous).

Les deux flux se distinguent par leur destination, par la façon dont ils sont
comptés et par les cartes qui les touchent : la récolte agit sur les revenus
directs, la météo sur la production physique.

Hors fief, un territoire n'est tenu que par la présence d'une armée : il n'y a
donc pas de territoire « contrôlé » distinct de « occupé », seulement des
territoires occupés.

### Rente seigneuriale

Un territoire membre d'un fief rapporte `seigneurial_rent` R (1) à chaque tour
d'action (printemps, été, automne ; jamais en hiver), versés à la **capitale du
fief**. Deux bonus à plat s'y ajoutent, sans dépendre d'un niveau :

- **bonus de village** (`village_bonus`, 1 R) : sur tout territoire portant un
  village de niveau 1 ou plus ;
- **bonus de capitale de fief** (`fief_capital_bonus`, 1 R) : sur la capitale
  d'un fief.

La rente est versée **sur la capitale du fief**. Si une armée adverse occupe la
capitale du fief, la rente de **tout le fief** est perdue tant que l'occupation
dure. Un territoire d'un fief **occupé contre son détenteur** ne verse pas non
plus de rente (bonus compris) tant que l'occupation dure : le détenteur la perd, et
l'occupant ne la touche pas non plus au titre de la rente (il relève du revenu
d'occupation ci-dessous). Fonder ou étendre un fief rapporte ainsi une rente
sans qu'une armée ni un noble ait à tenir chaque case.

La taxe seigneuriale double la rente d'un fief (voir « Taxes »).

### Revenu d'occupation

Un territoire occupé par une armée rapporte à la **capitale du joueur
occupant** `occupation_income` R (1) plus le bonus de village, **seulement si
un noble du joueur est présent sur la case**. Ce revenu s'applique :

- à un territoire hors fief tenu par une armée du joueur ;
- à un territoire d'un fief adverse, ou la capitale d'un joueur, occupé contre
  son détenteur par une armée du joueur.

Il ne s'applique pas à un territoire membre d'un fief du joueur occupant, dont
la rente suffit. La capitale du joueur hors fief rapporte `occupation_income` R
à sa propre capitale sans exiger de noble tant qu'elle n'est pas occupée par
une armée adverse ; occupée contre son contrôleur, elle ne rapporte rien à
celui-ci, et l'occupant touche le revenu d'occupation selon la règle ci-dessus.
La taxe seigneuriale ne double jamais un revenu d'occupation.

### Versement, calamités et rapport

Les revenus directs sont crédités en **fin de tour**, avec le reste du
ravitaillement ([#208](https://github.com/fogfactory/crown-and-borough/issues/208)),
sur l'occupation et le contrôle définitifs du tour. Ils ne sont pas acheminés
par le réseau et ne peuvent pas être interceptés.

- Sans capitale (ou si elle vient de tomber), le revenu d'occupation de
  **chaque territoire** est calculé indépendamment : il va au château contrôlé
  le plus proche (distance dans le graphe de soutien, départage par
  trigramme), sinon au village contrôlé le plus proche, sinon il est perdu.
- La famine supprime la rente seigneuriale et le revenu d'occupation des
  territoires de sa région ; la Récolte abondante les double.
- Le rapport de revenu compte une ligne par fief (rente) et, hors fief, une
  ligne par région et par destination (revenu d'occupation). Une ligne de fief
  liste ses territoires et les villages qu'ils portent ; un moulin se compte
  sur la ligne de son fief, ou de sa région hors fief. Le rapport signale en
  outre les **rentes perdues** (territoire de fief occupé, avec le montant
  perdu et 0 R perçu), les **revenus d'occupation** perçus et les lignes de
  ravitaillement coupées ; une occupation sans noble n'est pas rapportée.

### Taxes

La taxe seigneuriale ([#189](https://github.com/fogfactory/crown-and-borough/issues/189))
double la rente seigneuriale d'un fief, bonus compris, pour le tour. Elle ne
double jamais un revenu d'occupation ni la production physique d'une
infrastructure. Lorsque la capitale d'un fief taxé est capturée pendant le tour
même où la taxe s'applique, la taxe est annulée pour ce tour de transition :
personne ne touche le doublement, ni l'ancien ni le nouveau détenteur du fief.

La taxe royale ([politique.md](politique.md#pouvoirs-royaux)) crée, pour la
capitale du joueur du roi, un supplément égal à la rente du fief, lorsque le
seigneur ne taxe pas ce fief le même tour ; le fief garde sa rente.

La dîme ([religieux.md](religieux.md#dîme)) ne touche que les moulins d'un
évêché, jamais la rente. Les deux mécaniques portent sur des flux disjoints et
ne peuvent pas entrer en conflit sur le même territoire le même tour.

## Flux de la ressource R

| Source | Bénéficiaire par défaut | Avec taxe |
|---|---|---|
| Territoire d'un fief (rente seigneuriale) | `1` R, plus bonus de village et, pour la capitale, bonus de capitale de fief → capitale du fief. Rien tant que le territoire est occupé contre son détenteur | Seigneur : le total est doublé → capitale du fief. Roi (si le seigneur ne taxe pas ce tour) : supplément égal → capitale du roi, la rente de base reste au fief |
| Territoire occupé (revenu d'occupation) avec un noble de l'occupant, hors fief de l'occupant | `1` R, plus bonus de village → capitale de l'occupant | — |
| Capitale du joueur hors fief, non occupée par l'adversaire | `1` R → capitale du joueur, sans noble | — |
| Village de niveau `L` | `L` R (`village_production` par niveau) → son propre stock | — |
| Moulin (niveau `N`) | `N` R (`mill_production` par niveau) → stock du village ou château le plus proche à portée, de même allégeance ; sinon son propre stock | Dîme (carte Impôts jouée par un évêque ou un cardinal sur l'évêché, par le pape sur tous les évêchés constitués) : `N` R → capitale du joueur qui a joué la dîme, au lieu du village ou château |
| Rente royale | 1 R par fief constitué, créé (non prélevé), → capitale du joueur du roi ; la reine reçoit la moitié arrondie au supérieur → capitale de son joueur | — ([politique.md](politique.md#rente)) |

## Production physique

Issues : [#195](https://github.com/fogfactory/crown-and-borough/issues/195),
[#927](https://github.com/fogfactory/crown-and-borough/issues/927).

Un village et un moulin produisent à chaque tour d'action, en fin de tour, sur
le contrôle et l'occupation définitifs du tour, avec la météo de leur région
(Mauvais temps : 0 R ; Beau temps : production doublée). Un moulin pillé par un ordre de pillage (`P`) pendant
la résolution des mouvements produit dès ce tour-là selon son niveau après
pillage (rien s'il a disparu).

Cette production est un **stock posé sur une case**. Il ne rejoint une capitale
que par l'hiver ; pendant les tours d'action, il ne se déplace que pour
nourrir une armée (voir « Grille de ravitaillement ») ou par un ordre de
transfert (`T`, voir « Transfert de ressources »).

### Village

Un village de niveau `L` produit `L` R (`village_production` par niveau) dans son
propre stock. Le Mauvais temps l'arrête et le Beau temps la double, dans la
région du village. Un village de niveau 0 est en ruine et ne produit rien. Le
stock d'un village reste sur sa case, qu'il soit neutre, tenu ou occupé : il
revient à l'armée qui occupe la case (voir « Territoire occupé contre son
contrôleur » ci-dessous), même après avoir été abandonné faute d'ancrage
([#215](https://github.com/fogfactory/crown-and-borough/issues/215)).

### Moulin

Un moulin de niveau `N` produit `N` R (`mill_production` par niveau ; `2N` sous le Beau temps, 0 sous le
mauvais temps). Il verse sa production à **une seule** infrastructure, sans
exigence d'adjacence, à une distance d'au plus `supply_range` cases (la portée
de ravitaillement) : le **village ou château le plus proche** (à distance égale,
le village, puis le trigramme le plus bas), **à condition de même allégeance** :

- un moulin contrôlé par un joueur alimente une infrastructure contrôlée par
  le même joueur ;
- un moulin neutre alimente une infrastructure neutre.

Si l'infrastructure la plus proche est d'une autre allégeance, ou s'il n'existe
ni village ni château à portée, le moulin produit sur sa propre case. Une ruine n'est jamais une destination, sauf le château capitale
d'un fief. Seuls les moulins sont captés par la dîme.

La distance « la plus proche » se mesure en nombre d'étapes dans le graphe de
soutien (chemin franchissable, voir [frontieres.md](frontieres.md)). Le chemin
ne traverse aucune case occupée par une armée adverse du moulin (toute armée
d'un joueur, pour un moulin neutre) ; il peut en revanche s'arrêter sur la case
de destination, même occupée : le stock y est alors soumis à
« Territoire occupé contre son contrôleur ». Un moulin qu'aucun chemin
n'atteint produit sur sa propre case. Les égalités se départagent par
trigramme croissant. Un village l'emporte toujours sur un château, quelle que
soit la distance.

Un moulin sans contrôleur — hors fief et hors capitale, sans armée d'un
joueur dessus, qu'il n'ait jamais été tenu ou qu'il vienne d'être abandonné
([#470](https://github.com/fogfactory/crown-and-borough/issues/470)) —
alimente donc une infrastructure neutre, sinon produit sur sa propre case. Sa
production suit les mêmes cartes météo et la même dîme que celle de tout moulin
de l'évêché.

Une production restée sur la case d'un moulin rend cette case éligible comme
source de ravitaillement pour l'armée qui la tient : l'armée qui prend le
contrôle d'un moulin neutre s'y ravitaille dès la fin de ce tour. Son
contrôleur peut aussi l'expédier par un ordre de transfert (`T`) porté par une
armée stationnée sur le moulin.

### Territoire occupé contre son contrôleur

Lorsqu'une armée occupe un territoire contrôlé contre son contrôleur, les
stocks de la case (village, château, moulin, cache) restent sur place :

- le contrôleur n'y a plus accès tant que l'occupation dure ;
- l'occupant peut les consommer pour nourrir ses armées (ravitaillement « au
  plus proche ») ou les expédier par un ordre de transfert ;
- ils ne migrent pas en hiver et ne servent à aucun paiement d'hiver.

La production d'un village ou d'un moulin de la case continue d'y être versée
selon les règles ci-dessus, et reste soumise à ces mêmes accès.

En hiver, le stock d'un moulin est conservé à `ceil(stock / 2)`, comme celui
d'un château ou d'un village, et reste sur la case du moulin.

### Construction contre amélioration

La contrainte de voisinage productif (`mill_requires_productive_neighbor` :
un moulin ne peut être bâti que sur une case contrôlée elle-même porteuse d'un
château ou d'un village, ou adjacente à une telle case) ne s'applique qu'à la
**construction** initiale d'un moulin. Elle ne s'applique pas à son
**amélioration** : un moulin dont la production reste sur sa propre case
peut toujours être amélioré, en payant sur son propre stock.

### Amélioration d'un moulin

Le paiement d'une amélioration de moulin (`C M` sur un moulin existant) puise
d'abord sur le stock présent sur le moulin lui-même, puis suit le paiement
d'hiver habituel (stocks les plus proches de la cible, voir « Transfert de
ressources » ci-dessous).

Le stock d'un moulin fait ainsi exception à la règle selon laquelle seuls les
châteaux et villages paient les investissements d'hiver.

## Niveaux de village

Un village a un niveau de 0 à `village_max_level` (3). Il produit
`village_production` R par niveau dans son propre stock : un village de niveau 3
produit trois fois ce que produit un village de niveau 1, comme un moulin de
niveau `N` produit `N` R. Les villages générés à la création de la partie,
comme ceux fondés par la prospérité, sont de niveau 1. Un village de niveau 0
est en ruine : il ne produit rien, ni stock ni bonus de village, mais reste un
village pour le reste des règles (stock plafonné en fin d'hiver, ancrage,
fortification). Le niveau du village ne change pas ce plafond de stock.

## Village fortifié

Issue : [#193](https://github.com/fogfactory/crown-and-borough/issues/193).

`C C XXX` sur un village contrôlé le **fortifie** pour le coût d'un château
(10 R). Le village fortifié est un village porteur d'un simple indicateur, pas
un nouveau type d'infrastructure : il conserve son stock, sa production et son
bonus de revenu comme n'importe quel village, et gagne en plus le bonus
défensif d'un château (`castle_defense_bonus`), avec la même exception
d'auto-capture. Il ne rapporte par lui-même aucun point de score (GDD §9,
[titres.md § Score de titres](titres.md#score-de-titres)) : seul le titre du
fief dont il deviendrait capitale en rapporterait, et il ne peut justement
pas être désigné capitale par `E C` (qui exige un château) ni être la
capitale d'un fief (`T F`, qui exige également un château). Un `C C` sur un
village déjà fortifié est rejeté sans prélèvement.

Un pillage (`P`) d'un village fortifié détruit sa muraille sans lui faire
perdre de niveau ; le village redevient un village ordinaire, qu'un nouveau
`C C` peut fortifier de nouveau. Un pillage d'un village non fortifié lui
fait perdre un niveau, et un village de niveau 0 est en ruine et ne peut pas
être pillé (GDD §7, « Pillage et ruines »).

## Densité des villages

Issue : [#202](https://github.com/fogfactory/crown-and-borough/issues/202).

La carte porte `2 x N + 1` villages : chaque territoire de
départ reçoit son propre village dédié, en plus des `N + 1` chefs-lieux qui
seedent le découpage régional (voir [`gdd.md`](gdd.md#3-carte-terrains-et-villages)
et [`cartographie.md`](cartographie.md#villages-neutres-du-socle) pour les
contraintes de placement). L'objectif est de rapprocher une source de revenu
territorial et de ravitaillement de chaque joueur dès le début de partie, avec
un nombre de territoires fixé par territoire de départ
(`TerritoriesPerPlayer = 8`) et par chef-lieu (`TerritoriesPerSeat = 4`) : la
densité de villages se règle dans cette enveloppe.

Un village dédié et un chef-lieu sont des infrastructures identiques en jeu :
même revenu territorial, même production neutre tant qu'ils ne sont pas tenus,
même possibilité de fortification (`C C`, voir ci-dessus). Aucun des deux ne
peut être désigné capitale ni devenir la capitale d'un fief. La seule
différence est fonctionnelle et hors économie : le chef-lieu identifie la seed
d'une région dans `regions[].seed` ; le village dédié n'en identifie aucune.

Les constantes de placement (distance exacte de deux étapes entre un
territoire de départ et son village dédié, séparation minimale de trois étapes
avec tout autre territoire de départ, séparation minimale de deux étapes entre
villages) sont des constantes de génération de carte
(`internal/engine/mapgen`), pas des valeurs de `assets/balance.yaml` : elles
façonnent la topologie de la carte, pas l'équilibrage économique.

## Grille de ravitaillement

Issue : [#927](https://github.com/fogfactory/crown-and-borough/issues/927).

Les **nœuds** d'un joueur sont ses châteaux et ses villages actifs, ses dépôts
de vivres et sa capitale hors fief ; une case de fief nue, ou qui ne porte qu'un
moulin, n'est pas un nœud. Un château, un village actif ou un dépôt de vivres
qu'une armée du joueur **occupe** contre son contrôleur est aussi un nœud de ce
joueur (une grille d'un seul nœud, ou reliée à ses grilles par des chaînes de
territoires, selon la règle ci-dessous) : son stock n'est accessible qu'à l'occupant et n'est
ni rapatrié ni réparti en hiver. Pour son contrôleur, ce nœud reste un nœud
sans appartenir à aucune grille (il se dessine avec son point, sans lien qui le
traverse) : le contrôleur n'a plus accès à son stock (voir « Territoire occupé
contre son contrôleur » dans « Production physique »).

Une armée n'est jamais un nœud : seule l'infrastructure l'est, que l'armée s'y
tienne ou non.

La **grille** d'un joueur est un ensemble de nœuds reliés entre eux. Deux nœuds
sont reliés lorsqu'une chaîne de territoires adjacents (adjacence de soutien)
d'**au plus `supply_range` cases** les joint. Le contrôle d'un territoire ne
coupe jamais la chaîne : elle traverse les territoires du joueur, les
territoires neutres (liaison à travers des territoires neutres) et ceux qu'un
autre joueur contrôle. Seule l'**occupation** la coupe : une case occupée par
une armée qui n'est pas celle du joueur (armée d'un autre joueur ou armée
neutre) n'est pas franchie. Deux nœuds séparés de plus de `supply_range` cases,
même par des territoires du joueur, appartiennent à deux grilles. Chaque
ensemble de nœuds reliés forme une grille ; un village isolé forme une grille
d'un seul nœud. Les cases d'une grille que la carte met en avant sont ses
nœuds et les territoires du joueur sur ses chaînes.

- La portée de ravitaillement `supply_range` (3 cases) est la même depuis
  chaque nœud de la grille. Un dépôt de vivres contrôlé, non occupé et relié à
  la grille en est un nœud : il étend la zone couverte sans règle de portée
  particulière, et plusieurs chemins peuvent relier une armée à la grille. Un
  château ou un dépôt hors fief et hors capitale perd sa valeur dès que sa case
  n'est contrôlée par personne ([#215](https://github.com/fogfactory/crown-and-borough/issues/215)).
- Le **flux** d'une grille, qui mesure la portée depuis chacun de ses nœuds,
  traverse les cases quel que soit leur contrôleur : seule une **armée qui n'est
  pas celle du joueur** (armée d'un autre joueur ou armée neutre) l'arrête, et la
  case qu'elle occupe n'est ni atteinte ni traversée. Une armée qui a pris le
  premier village d'un fief peut donc viser l'objectif suivant, à portée au-delà
  de territoires que l'ennemi contrôle, sans avoir à sécuriser le flux. Les
  liens entre nœuds, eux, sont coupés par une case contrôlée par un autre
  joueur. Le transfert de ressources mesure sa portée sans tenir compte des
  armées (voir « Transfert de ressources »).
- Une armée à portée d'une case d'une grille tire sur **tous les stocks de
  cette grille** (châteaux, villages, moulins et caches), du plus proche au
  plus lointain. Une armée à portée de plusieurs grilles tire sur toutes.
- Un village n'est pas une source autonome : ses ressources passent par la
  grille. L'armée présente sur une case consomme d'abord le stock local de
  cette case, lorsqu'elle la contrôle.
- Une armée adverse sur une case de la grille la **coupe** : la grille se
  divise en autant de grilles que de morceaux reliés, et la case occupée n'en
  fait plus partie. Le stock de cette case est inaccessible au contrôleur et
  suit « Territoire occupé contre son contrôleur » (voir « Production
  physique »).
  Les grilles ainsi séparées ne s'échangent rien : une armée tire sur chaque
  grille dont elle est à portée.
- Un château ou un village en ruine n'est pas une source, sauf le château
  capitale d'un fief.
- Un stock situé sur une case occupée contre son contrôleur est une source
  pour l'occupant : les armées de l'occupant à portée de cette case le
  consomment « au plus proche », comme un stock de leur propre grille.

La grille et les lignes de ravitaillement sont rendues sur la carte
(« Couches de carte » ci-dessous).

## Couches de carte

La carte rend ces règles lisibles par les couches suivantes ; leur rendu est
décrit dans la [charte graphique](charte-graphique.md).

- **Grille** (tours d'action et hiver ; l'hiver la lit pour le rapatriement et la répartition, sans destination de moulin) : les
  nœuds (châteaux, villages, dépôts de vivres, capitale hors fief) reliés par
  des liens actifs pleins (à travers les territoires nus du joueur ou neutres),
  liens inactifs creux entre deux joueurs ou vers une place neutre, destination
  de chaque moulin (tours d'action) et liens coupés par les armées adverses ;
  la couche n'affiche aucune quantité.
- **Lignes de ravitaillement** (tours d'action) : lignes depuis les capitales
  et les fiefs jusqu'aux armées, par les villages en priorité ; une armée peut
  avoir plusieurs lignes. La couche trace toujours la ligne de chaque armée, en points ; leur
  remplissage (pleins ou creux) dit si l'armée est ravitaillée, manque de rations ou n'a pas besoin du
  ravitaillement, des lignes secondaires joignent les autres stocks où elle
  puise, et une ligne coupée est interrompue de part et d'autre de l'armée
  adverse, qui doit se trouver à portée de ravitaillement de l'armée (une
  coupure plus lointaine divise la grille, visible dans sa couche, sans être une
  ligne de l'armée). La
  couleur ne distingue que les joueurs.
- **Dépenses d'hiver** : sur chaque stock, une icône `-X (Y)` (`X` R
  dépensées, `Y` numéro de la ligne d'ordre) et le stock restant par village.
- **Feuille d'ordres d'hiver** : sous la zone de saisie, le bilan des
  dépenses (voir la fin de ce fichier), mis à jour à chaque ordre. Le
  disponible ne compte que les stocks qui peuvent payer : une grille de
  ravitaillement ne paie que les lignes dont la cible est un de ses nœuds ou
  à portée, jamais celles d'une autre grille. Deux sections repliables
  détaillent la feuille : « Qui paie chaque ligne » (quels stocks paient chaque
  ligne) et « Conservation de fin d'hiver » (chaque stock à travers le
  rapatriement, la répartition et la division, avec les totaux).
- **Panneau d'un territoire occupé** : il indique qui peut consommer son stock.
- **Rapport de tour** : revenus perdus, revenus d'occupation et lignes
  coupées ; section « Transferts » du bloc de chaque maison (voir
  « Rapport des transferts »).

## Transfert de ressources

Deux ordres dédiés permettent de transférer des ressources entre joueurs.

### Tours d'action

`XXX T YYY N` transfère `N` ressources depuis le stock de la case occupée par
l'armée émettrice vers `YYY`.

- `XXX` est la position de l'armée au tour d'exécution ; la chaîne peut contenir
  plusieurs transferts comme n'importe quels autres ordres.
- `YYY` est un **nœud** (château ou village actif, dépôt de vivres) ou la case
  d'une **armée** d'un autre propriétaire (joueur vivant ou neutre) ; les
  armées et territoires de l'émetteur sont invalides
  (`invalid_transfer_destination`). Les positions et le contrôle sont ceux du
  début du tour.
- *Portée* : `YYY` doit être à moins de `supply_range` cases d'un nœud de la
  grille de l'émetteur. Lorsque la destination appartient à un autre joueur
  (nœud contrôlé ou armée), elle peut aussi être atteinte par la grille du
  receveur, à condition que les deux grilles aient des nœuds à moins de
  `supply_range` cases l'un de l'autre. Lorsque la destination est neutre
  (armée neutre, nœud non contrôlé), seule la grille de l'émetteur compte.
  Hors de portée, l'ordre est invalide (`transfer_out_of_range`).
- Le stock source ne nécessite pas de château ni de village. Toute case
  portant une armée émettrice peut conserver un cache pendant un tour
  d'action. Une armée qui occupe un territoire contre son contrôleur peut
  expédier le stock qui s'y trouve, comme elle peut le consommer ; le
  contrôleur, lui, n'y a plus accès.
- *Chemin* : à la saisie de l'ordre, avant la résolution des combats, on
  calcule le plus court chemin entre l'émetteur et la destination dans le
  graphe de soutien de toute la carte, armées ignorées. À longueur égale, il
  préfère les villages, puis les châteaux, puis les autres nœuds, puis le plus
  petit identifiant. Ce chemin apparaît dans l'overlay d'intention dès la
  saisie.
- *Interception* : le transfert est résolu **après** les combats, les
  retraites et les manœuvres : une armée délogée ne peut pas avoir transféré.
  Si une armée qui n'appartient ni à l'émetteur ni au receveur tient une case
  du chemin située après la case de départ (la case destination comprise), les
  ressources sont interceptées : elles sont **posées sur la première de ces
  cases** rencontrée depuis l'émetteur, où elles forment un stock ordinaire,
  accessible à qui occupe ou contrôle la case (issue `transferred_intercepted`).
  Elles ne sont ni perdues ni empochées par l'armée qui intercepte.
- *Avertissement à la saisie* : lorsque le chemin d'un transfert saisi traverse,
  sur les positions du moment, une case tenue par une armée qui n'est ni
  l'émetteur ni le receveur, l'aperçu des ordres affiche un avertissement non
  bloquant (`transfer_interceptable`) nommant la case et la maison de l'armée.
  Cette armée peut avoir bougé à la résolution : l'ordre n'est jamais refusé.
- Une armée affamée ([#208](https://github.com/fogfactory/crown-and-borough/issues/208))
  ne peut pas émettre de transfert. Elle ne transporte pas plus que sa
  consommation brute : `2^(N - 1)` ressources pour une armée
  de `N` troupes, sans déduire les rations locales.
- L'ordre est traité pendant la résolution des ordres d'armée, avant le
  ravitaillement de fin de tour. L'armée qui le porte ne réalise aucun autre
  ordre pendant ce tour.
- Un manque de ressources n'a aucun effet et ne casse pas une chaîne `single` ;
  elle avance alors vers l'ordre suivant. En mode `loop`, elle retente le
  transfert.
- En mode `loop`, si le stock restant est inférieur au montant demandé, tout le
  stock restant est transféré et l'ordre est terminé. Cette dernière livraison
  peut donc être partielle.

Exemple :

```text
XXX A YYY
YYY T AAA 1
YYY T BBB 1
(YYY T CCC 2)
YYY A ZZZ
```

Les stocks sont consommés comme sources de ravitaillement. Une armée mange en
priorité le stock de sa case, puis le réseau de sources contrôlées.

### Rapport des transferts

Chaque ordre de transfert apparaît dans la liste des ordres du rapport (avec
son issue et sa raison) et dans la section « Transferts » de l'économie, en
lignes de grand livre :

- **Livré** : débit de `N` R sur la case d'origine, crédit sur la destination ;
  une livraison partielle indique le montant demandé.
- **Intercepté** : débit sur la case d'origine, crédit sur la case
  d'interception, avec la maison de l'armée qui la tient.
- **Échec ou ordre invalide** : aucune ressource ne bouge ; la raison est
  indiquée (`insufficient_resources`, `famished_sender`, `army_destroyed`,
  `dislodged`, `transfer_out_of_range`, etc.).

L'émetteur lit tout. Le receveur désigné et la maison qui tient la case
d'interception lisent l'arrivée (montant, case créditée, maison émettrice),
sans la case d'origine ni le montant ordonné. L'observateur lit tout ; les
autres maisons ne voient rien.

### Hiver

`G XXX YYY N` est un ordre de gestion hivernal. Il ne dépend d'aucune armée,
n'est pas interceptable et n'utilise pas le plafond de transport.

- `XXX` doit être un château ou un village contrôlé par le donneur, non
  occupé contre son contrôleur ; le débit suit les règles habituelles des
  paiements d'hiver, qui excluent elles aussi toute colonie ou tout moulin
  occupé (`territory_occupied_by_other_player`).
- `YYY` doit être un château ou un village contrôlé par un autre joueur vivant.
  Il n'est donc pas nécessaire que la destination appartienne au donneur : le
  transfert peut alimenter directement le château ou le village du joueur
  destinataire.
- Les armées, dépôts et caches nus ne peuvent pas être la destination d'un
  transfert hivernal.
- Tous les transferts de l'hiver sont appliqués en une seule passe, avant les
  autres ordres de gestion : un don finance donc les dépenses du destinataire,
  quel que soit l'identifiant des joueurs. Chaque `G` est débité du stock du
  donneur tel qu'il était au début de la passe ; les dons sont crédités une
  fois tous les `G` débités. Un donneur ne peut donc pas retransmettre ce qu'il
  reçoit le même hiver (pas de relais A → B → C), et le résultat ne dépend pas
  de l'ordre des `G`.

Les achats se paient avec les stocks **les plus proches de la cible** : le
stock de la case visée, puis ceux des châteaux et villages contrôlés non
occupés et des dépôts de vivres **de la grille qui porte ou atteint la cible**, par distance croissante
(départage par trigramme), qu'elle contienne ou non une capitale. Le stock d'un
nœud ne paie jamais un ordre dont la cible est dans une autre grille (au-delà de
`supply_range`, ou coupée par une armée adverse). Cela vaut pour la
construction, la fortification, l'amélioration de moulin et le recrutement de
troupe. Un ordre de ce genre dont la cible n'est portée ni atteinte par aucune
grille du joueur est refusé (`target_outside_grids`) et rien n'est prélevé. Les
ordres de fief, de rang et d'annexion, l'enquête et l'achat de cardinal, dont la
cible peut ne pas encore être un nœud, paient avec tous les châteaux et villages
contrôlés du joueur et avec les dépôts de vivres de la grille de sa capitale. Le rapatriement et la répartition de fin d'hiver, eux,
suivent la grille de la capitale. La dernière ressource d'un village, d'un
château ou d'un dépôt de vivres n'est consommée qu'en dernier recours.
Les stocks hors château, village et dépôt de vivres de la grille ne peuvent pas
payer les investissements hivernaux, à l'exception du stock d'un moulin pour sa
propre amélioration.

En fin d'hiver, dans cet ordre :

1. **rapatriement** : chaque village, chaque château hors capitale et chaque
   dépôt de vivres conserve 1 R ; le reste part vers la capitale de son fief (vers la capitale du joueur
   pour un village ou un dépôt hors fief), **à condition que cette capitale soit dans la même
   grille** : un village ou un château que la grille ne relie pas à sa capitale
   (au-delà de `supply_range`, ou coupé par une armée adverse) ne rapatrie rien et
   garde son stock sur place, comme un village en ruine (qui n'est pas un nœud). Un territoire occupé contre son contrôleur ne
   rapatrie rien ;
2. **répartition** : le stock qui reste dans la capitale est distribué, 1 R à la
   fois, aux châteaux, villages et dépôts de vivres de sa grille qui n'ont aucun
   stock, du plus proche au plus éloigné de la capitale le long des liens de la grille
   (départage par trigramme), jusqu'à ce qu'aucun ne soit vide ou que la capitale n'ait plus que
   1 R. Chaque nœud dispose ainsi d'une ressource que la conservation ne
   réduit pas (`ceil(1 / 2) = 1`). Un territoire occupé contre son contrôleur et
   les nœuds hors de la grille de la capitale (autre grille, ou coupés par une
   armée adverse) ne reçoivent rien ;
3. **conservation** : les stocks de châteaux, villages, moulins et dépôts de
   vivres sont conservés à `ceil(stock / 2)` ; tout stock hors château,
   village, moulin et dépôt est perdu.

Sans capitale, les stocks restent sur place. Un moulin dont la production est
restée sur sa case y garde son stock.

## Prospérité

Issue : [#197](https://github.com/fogfactory/crown-and-borough/issues/197).

Objectif : faire apparaître de nouveaux villages sans action directe d'un
joueur, comme la marque d'une prospérité générale que la guerre et la
politique des nobles n'absorbent pas entièrement. Le déclencheur est donc un
surplus, mesuré à l'échelle du monde plutôt que d'un seul joueur : plus les
seigneurs laissent de vivres se perdre à la conservation hivernale faute de
les avoir dépensés, plus de nouvelles fondations ont des chances de naître,
chez l'un ou l'autre selon qui a le plus laissé perdre. La règle est évaluée
en hiver, après la conservation des stocks.

Règle — **fondation par surplus** :

1. La perte à la conservation hivernale suit la règle de conservation déjà en
   vigueur (voir Hiver ci-dessus) : un château, un village, un moulin ou un
   dépôt de ravitaillement conserve la moitié arrondie vers le haut de son
   stock et perd l'autre moitié arrondie vers le bas (`floor(stock / 2)`) ;
   toute autre case — une case sans infrastructure, où du stock a pu être
   déposé par un ordre de transfert — perd la totalité de son stock, faute
   d'être un château, un village, un moulin ou un dépôt, et ce même stock n'est pas
   rapatriable à l'hiver.
2. La perte de toutes les cases de la carte, tous joueurs confondus, est
   sommée en un total unique pour l'hiver. Chaque tranche du seuil
   `prosperity_loss_threshold` (balance, `N` ci-dessous) franchie par ce
   total déclenche une fondation : un total inférieur à `N` n'en déclenche
   aucune, un total dans `[N, 2N[` en déclenche une, un total dans
   `[2N, 3N[` en déclenche deux, etc.
3. Les cases ayant subi une perte sont classées par perte décroissante cette
   année, départagées par trigramme croissant en cas d'égalité. La
   `k`-ième fondation déclenchée part du `k`-ième territoire de ce
   classement. Un même territoire n'est jamais l'origine de plus d'une
   fondation le même hiver.
4. Chaque fondation applique la première issue possible de la liste
   suivante :
   1. **rénovation** : un village de niveau 0 (en ruine) passe au niveau 1 ;
   2. **fondation** : un nouveau village est créé sur la case libre (sans
      infrastructure) la plus proche, **non adjacente à un village ou un
      château existant** ;
   3. **dégradation en cascade** : un dépôt de vivres est amélioré en village
      (niveau 1), à défaut un moulin est amélioré en village ;
   4. **montée de niveau** : un village de niveau inférieur à
      `village_max_level` gagne un niveau.

   Chaque issue cible le candidat le plus proche du territoire d'origine
   (distance dans le graphe de soutien), selon l'ordre de priorité
   suivant : dans un fief du joueur qui contrôle le territoire d'origine,
   sinon contrôlé par ce joueur, sinon n'importe quel candidat restant, y
   compris neutre ou contrôlé par un autre joueur. Seule la fondation (2)
   est soumise à la contrainte de non-adjacence ; les égalités de distance
   sont départagées par trigramme croissant ; le territoire d'origine lui-même
   est un candidat à distance 0. Si aucune issue n'est possible, rien ne se passe.

La contrainte de non-adjacence évite qu'un nouveau village apparaisse collé à
une infrastructure existante ; elle s'applique à tous les niveaux de priorité
de la fondation, pas seulement au dernier. Les fondations sont résolues dans
l'ordre du classement de l'étape 3 : un village fondé, rénové ou amélioré par
l'une est visible des suivantes, aussi bien pour la contrainte de
non-adjacence que pour la recherche de case libre ou de village à rénover.

Le territoire d'origine n'est jamais dégradé par la fondation, ni privé de
son stock au-delà de la conservation normale ; son propre village peut en
revanche être rénové ou gagner un niveau, à distance 0.

Le village fondé appartient au **contrôleur de la case** d'arrivée : le
détenteur du fief, le contrôleur positionnel, ou personne si la case est
neutre. Ce contrôleur n'a aucun rapport nécessaire avec le joueur dont le
territoire d'origine a déclenché la fondation.

Le seuil `N` est le réglage `prosperity_loss_threshold` de `assets/balance.yaml`,
calibré sur une perte de conservation sommée sur toute la carte plutôt que sur
un seul lieu-dit.

## Bilan des dépenses d'hiver sous la feuille (#956)

Pendant l'hiver (hors appel aux candidatures, #924), le bandeau de
trésorerie est masqué ; le bilan des dépenses prévues s'affiche directement
sous la zone de saisie de la feuille, là où l'on tape les ordres, au-dessus de
« Qui paie chaque ligne » et de « Conservation de fin d'hiver ».

- **Dépenses retenues** : les lignes de la feuille qui débitent un stock :
  investissements (construction, recrutement, fief, rang, annexion…), achats
  de titres et de cartes, et dons `G` (comptés à part : ils quittent le stock
  sans être une dépense). L'entretien, prélevé à la résolution hors des ordres,
  n'en fait pas partie.
- **Une ligne** : sous la zone de saisie, une ligne verte (rouge si la feuille
  dépense plus qu'elle ne dispose ou si des troupes seraient démobilisées),
  sans encadré : `Troupes : X/Y   Ressources : X/Y`, avec `(−N)` après les
  troupes si N seraient démobilisées, et, avec plusieurs grilles,
  `(Capitale : X/Y) (?)` après les ressources (dépensé sur disponible de la
  grille de la capitale ; le `(?)` renvoie aux règles de la grille de
  ravitaillement). Les ressources sont le total de
  toutes les grilles du joueur : dépensé sur disponible, toutes grilles
  confondues. La ligne s'affiche avec ou sans troupes, avec ou sans dépenses.
- **Les grilles dans les sections repliables** : quand le joueur a plusieurs
  grilles, « Qui paie chaque ligne » et « Conservation de fin d'hiver »
  regroupent leurs lignes par grille (toutes les grilles du joueur y figurent,
  même sans ligne ; les sections s'affichent aussi sans dépense), sous un titre `Grille de ABC : X/Y R`
  (dépensé sur disponible de la grille seule, `ABC` nommant la grille : son nœud le mieux classé, dans l'ordre capitale du
  joueur, capitale de fief, château, village fortifié, village, dépôt de vivres,
  l'identifiant le plus petit départageant) pour
  la première et `Grille de ABC : N R conservées` pour la seconde. Les lignes
  qu'aucune grille ne porte (refusées, hors des grilles) suivent les groupes,
  sans titre.
- **Survol** : survoler la ligne verte met en surbrillance sur la carte les
  dépenses de toutes les lignes ; un titre de grille, celles de ses lignes
  (« Qui paie chaque ligne ») ou ses stocks (« Conservation de fin d'hiver »).
  Survoler une ligne ou un stock les met en surbrillance seuls.
- **Grille de la capitale** : son titre est `Grille capitale de Bléclair (BLA)`, avec un
  `(?)` qui renvoie aux règles de la grille de ravitaillement : c'est la grille
  qui paie les ordres sans grille visée (fief, rang, annexation, enquête,
  cardinal), le total de ressources pouvant compter des dépôts d'autres
  grilles qu'ils ne peuvent pas utiliser.
- **Typographie** : seul le montant dépensé est concerné, scindé selon l'état
  des lignes qui le composent. La part dépensée par des lignes en brouillon
  (absentes de la dernière version enregistrée, ou modifiées depuis) est en
  *italique* ; le reste suit l'état de la feuille : ***gras italique*** si
  elle est enregistrée sans être scellée (esquisse), normal si elle est
  scellée. Exemple pour 9 R dont 3 en brouillon sur une feuille scellée :
  « Ressources : *3* + 6/20 R ». Sans brouillon, le montant n'est pas scindé. La
  scission s'applique au total et aux titres de grille. Dans « Qui paie chaque
  ligne », chaque ligne prend la typographie de son état.
- **Calcul** : le moteur simule la feuille de l'éditeur, comme l'estimation
  actuelle ; il fournit le coût de chaque ligne et le front en déduit l'état (brouillon ou état de la feuille). Les
  dépenses d'une ligne refusée ne comptent pas.

