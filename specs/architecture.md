# Architecture : Crown & Borough v1 et MVP online

Cette architecture décrit le cœur v1 et le MVP online livrés : un serveur Go
avec un moteur pur, une API HTTP et un front React servi par le même binaire.
Le MVP hébergé gère plusieurs parties, Firebase Authentication, les vues
privées et la restauration via Firestore, sans que le moteur dépende de
l'hébergement. La session hotseat en mémoire reste disponible pour le
développement local.

## 1. Vue d'ensemble

Le jeu est résolu par saisons. Les joueurs préparent leurs ordres, les
soumettent au serveur, puis le moteur résout un tour complet de manière
déterministe. Le protocole HTTP suffit aux commandes du mode online ; le MVP
hébergé ajoute des listeners Firestore côté front, sans canal permanent entre
le navigateur et le serveur Go.

```text
┌──────────────────────────────────────────────────────────┐
│ Frontend Vite / React / TypeScript                        │
│ Carte SVG, poste de commandement, ordres, rapport         │
└───────────────────────────┬──────────────────────────────┘
                            │ HTTP + JSON · Firebase snapshots
┌───────────────────────────▼──────────────────────────────┐
│ Serveur Go                                                │
│ net/http ServeMux · Auth · store multi-parties             │
│                                                            │
│ ┌─────────────────────┐  ┌─────────────────────────────┐ │
│ │ Projection API       │  │ Moteur pur                   │ │
│ │ map/state/orders     │  │ résolution, carte, rapports  │ │
│ └─────────────────────┘  └─────────────────────────────┘ │
└───────────────────────────┬──────────────────────────────┘
                            │
┌───────────────────────────▼──────────────────────────────┐
│ Firestore Native mode                                     │
│ état canonique · projections · memberships · rapports     │
└──────────────────────────────────────────────────────────┘
```

Les assets `communes.csv`, `prenoms.csv` et `balance.yaml` restent locaux au
conteneur et sont chargés par le serveur ; ils ne constituent pas la
persistance de l'état d'une partie.

Le hotseat local utilise la même API de parties que le mode en ligne, servie
par le store mémoire en mode de développement : chaque joueur soumet ses
ordres sous son identité de développement et la résolution intervient quand
tous les joueurs attendus ont soumis, ou lorsque l'hôte la force (section 5).

## 2. Stack technique

### Backend

- Go 1.26 ;
- `net/http` et `http.ServeMux` avec les patterns de routes du standard ;
- dépendance runtime `gopkg.in/yaml.v3` limitée au chargement strict de la balance ;
- SDK Cloud Firestore et Firebase Admin SDK pour la persistance et la validation
  des ID tokens ;
- moteur sans dépendance web dans `internal/engine` ;
- JSON pour les contrats HTTP et YAML pour l'asset de balance ;
- mutex local par partie pour le cache et la résolution, avec Firestore comme
  autorité de persistance et de coordination inter-instance.

La résolution est organisée autour des fonctions pures du moteur, notamment
`Resolve`, `ResolveWinter`, `ResolveTurn`, `CreateGame` et `GenerateMap`. Les
tests couvrent les invariants du modèle, la génération déterministe, les
scénarios de combat, la logistique, l'hiver, les rapports et les handlers HTTP.

### Frontend

- Vite ;
- React et TypeScript strict ;
- Tailwind CSS et composants shadcn/ui ;
- carte SVG interactive ;
- appels HTTP vers le serveur Go ;
- Firebase Web SDK pour le lien de connexion par email et les listeners
  `onSnapshot` des projections autorisées.

Le bundle Vite est embarqué dans le binaire Go (`web/embed.go`) et servi sur
la même origine que l'API, en hotseat comme en ligne. `make web-dev` reste
disponible pour itérer sur le front seul, avec le proxy Vite vers un serveur Go
lancé séparément. Le déploiement public passe par Cloud Run et Firebase
Hosting, déclenché par un tag `v*` (voir `docs/deploy-cloudrun.md`).

Toutes les réponses portent des en-têtes de sécurité : `nosniff`,
`Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options: SAMEORIGIN`, HSTS
(production uniquement) et une `Content-Security-Policy` appliquée. Le serveur
Go les pose via `api.WithSecurityHeaders` sur toutes ses réponses, erreurs et
préflights CORS compris, et `firebase.json` les reproduit pour Hosting ; un
test garantit que les deux copies sont identiques.

La CSP n'autorise que l'application elle-même, Firebase (Auth, Firestore, et
l'iframe d'authentification sur `*.firebaseapp.com`) et l'API GitHub des release
notes. Une seule image externe est permise dans `img-src` :
`https://www.google.com/images/cleardot.gif`, la sonde de connectivité que le SDK
Firestore charge quand un canal tombe en erreur. Elle n'a ni source `*` ni `unsafe-eval`. `style-src` garde
`'unsafe-inline'` : les attributs `style` de React et la carte SVG en ont
besoin, et il ne peut disparaître qu'avec un passage aux nonces ou aux feuilles
de style. Hors production (`ONLINE_DEV_MODE` ou émulateur Firebase dans
l'environnement), le serveur n'envoie pas HSTS et la CSP autorise aussi les
émulateurs sur `localhost` et `127.0.0.1`.

CORS n'autorise qu'une seule origine, `PUBLIC_WEB_ORIGIN` ou à défaut
`PUBLIC_APP_URL` : le front est servi par le binaire Go, et Firebase Hosting
relaie `/api/**` vers Cloud Run, donc le navigateur appelle toujours l'API en
même origine et une liste d'origines n'est pas nécessaire. Une origine inconnue
ou absente ne reçoit aucun en-tête `Access-Control-*` ; l'origine Vite
(`http://localhost:5173`) n'est un repli qu'en mode développement. CORS n'est
pas un mécanisme d'authentification : chaque route protégée vérifie le jeton et
l'appartenance au jeu.

## 3. Organisation du dépôt

```text
.
├── assets/
│   ├── balance.yaml       # paramètres numériques v1
│   ├── communes.csv       # communes et affinités de terrain
│   └── prenoms.csv        # prénoms de nobles
├── cmd/server/
│   └── main.go            # démarrage HTTP et session par défaut
├── internal/
│   ├── api/               # handlers, DTO, auth et CORS de développement
│   ├── db/assetgen/       # chargement et validation des assets
│   ├── engine/            # résolution, rapports, logistique et carte
│   │   ├── demo/           # état de démonstration pour les outils de dev
│   │   ├── mapgen/         # génération géométrique et graphe
│   │   └── orders/         # parsing et validation des ordres
│   ├── models/            # modèles et invariants métier
│   ├── notify/            # notifications par email (Mailer SMTP) et webhook Discord par partie (Sender par canal, décision d'envoi, notifier), sans dépendance à Firestore
│   ├── store/             # interfaces mémoire et adaptateur Firestore online
│   └── turn/              # cycle d'un tour partagé par le hotseat et les stores
├── web/
│   ├── embed.go            # embarque dist/ dans le binaire Go
│   ├── handler.go          # sert la SPA sur la même origine que l'API
│   ├── src/                # application React et tests front
│   └── dist/               # sortie Vite, générée par `make web-build`
├── Dockerfile
└── Makefile
```

Le contrat online ne conserve qu'une identité territoriale publique : `id`, qui
contient le trigramme de la commune (`ROS`). Le domaine utilise cette même
identité pour les clés, les adjacences, les positions et les références métier.
Aucun contrat, fixture ou format de persistance ne dépend d'un matricule
séquentiel ni n'expose un champ territorial `code` en doublon.

## 4. Contrats JSON

### `map.json`

La carte est statique pour une partie et commune à tous les clients :

```json
{
  "territories": [
    {
      "id": "ROS",
      "name": "Rosemont",
      "terrain": "plain",
      "village": true,
      "points": [[0, 0], [100, 0], [100, 80]],
      "borders": [
        { "id": "BOI", "kind": "none" },
        { "id": "FOU", "kind": "marsh" }
      ]
    }
  ],
  "regions": [
    {
      "id": "ROS",
      "name": "Rosemont",
      "seed": "ROS",
      "territories": ["ROS", "BOI"]
    }
  ],
  "referenceMeanTerritoryArea": 13472.5,
  "cornerContacts": [
    { "point": [100, 80], "between": ["BOI", "FOU"], "kind": "lake" }
  ]
}
```

- `regions[].name` est le nom de l'évêché : la commune de son chef-lieu ;
- `cornerContacts` liste les sommets où deux territoires se touchent sans
  arête commune. Chaque paire est aussi une entrée de `borders` des deux
  territoires, de `kind` `lake` (manœuvre possible, un raccourci) ou
  `mountains` (rien ne passe) ; `kind` du contact est le plus restrictif des
  paires du sommet, et la carte y pose un petit lac ou une montagne ;
- `referenceMeanTerritoryArea` est la surface moyenne d'un territoire (en px²
  de carte) pour laquelle sont dessinés les marqueurs, étiquettes et icônes :
  le front en déduit leur échelle sur une carte plus ou moins dense. Absent
  des cartes antérieures au champ (le front suppose alors 1000 x 700 px,
  52 territoires) ;
- `points` décrit le polygone SVG ;
- `borders` contient la frontière géométrique avec chaque voisin, étiquetée
  par son `kind` (voir [frontieres.md](frontieres.md)) : `none` autorise
  l'attaque, le soutien et la manœuvre ; `marsh` le soutien et la manœuvre ;
  `lake` la manœuvre seule ; `mountains` rien. Le serveur fixe l'étiquette une
  fois ; le front dessine d'après elle et le moteur en déduit les voisins par
  ordre ;
- la liste est triée par code et symétrique (la même étiquette des deux
  côtés) ;
- `village` décrit le point de génération, aussi bien pour un chef-lieu que
  pour le village dédié d'un territoire de départ : les deux sont des
  infrastructures identiques dans `map.json` et `state.json` ; seul
  `regions[].seed` identifie le chef-lieu qui seed une région. L'état courant
  des infrastructures est porté par `state.json`.

La génération utilise `8 x joueurs` territoires de jeu et `(joueurs + 1) x 4`
territoires supplémentaires, pour un total de `2 x joueurs + 1` villages
(un village dédié par territoire de départ, plus `joueurs + 1` chefs-lieux).
Les territoires de départ eux-mêmes ne sont pas publiés dans `map.json` ; ils
restent internes au moteur, qui reste la seule source de vérité pour leur
choix (voir [`gdd.md`](gdd.md#joueurs-départ-et-élimination)). Chaque partie
sert sa carte via `GET /api/games/{id}/map`.

### `state.json`

L'état projeté sépare la couche dynamique du `GameState` de stockage :

```json
{
  "turn": 5,
  "season": "spring",
  "players": [
    {
      "id": "P1",
      "name": "Joueur 1",
      "color": "#b3322b",
      "arms": { "field": "gules", "metal": "or", "charge": "bend" },
      "capitalTerritory": "ROS",
      "projectedIncome": 6,
      "projectedMillIncome": 2,
      "projectedRoyalRent": 3,
      "projectedConsumption": 4,
      "consumingArmies": [{ "territoryId": "MOR", "size": 2, "rations": 4 }],
      "armiesAtRisk": [{ "territoryId": "MOR", "size": 2, "deficit": 1 }]
    }
  ],
  "territories": [
    {
      "id": "ROS",
      "owner": "P1",
      "resources": 4,
      "projectedIncome": 6,
      "incomeDestination": "ROS",
      "millProduction": 2,
      "millDestination": "ROS",
      "army": {
        "owner": "P1",
        "size": 2,
        "chain": {
          "visibility": "known",
          "noble": "HUG",
          "currentIndex": 0,
          "orders": [
            {
              "type": "attack",
              "position": "ROS",
              "targets": ["BOI"],
              "liaison": "single"
            }
          ]
        }
      },
      "infrastructures": [{ "type": "castle", "level": 1 }]
    }
  ],
  "nobles": [
    {
      "id": "N1",
      "code": "HUG",
      "name": "Hugues de Rosemont",
      "owner": "P1",
      "location": "ROS",
      "status": "free"
    }
  ],
  "fiefs": [
    {
      "capital": "ROS",
      "title": "barony",
      "territories": ["ROS", "BOI", "BRU"],
      "owner": "P1",
      "holder": "HUG",
      "projectedIncome": 3
    }
  ],
  "bishoprics": [
    { "region": "ROS", "name": "Rosemont", "territories": ["ROS", "BOI"], "bishop": "HUG" }
  ],
  "cardinals": ["HUG"],
  "pope": "HUG",
  "excommunicated": [{ "noble": "ADE", "reason": "papal", "turn": 8 }]
}
```

Les titres religieux sont publics. `bishoprics` liste tous les évêchés (les
régions de la carte) ; `bishop` est absent quand l'évêché est vacant.
`cardinals` et `pope` désignent des nobles par leur code ; `excommunicated`
donne la raison (`ex_officio` ou `papal`). Un noble titré porte aussi `religiousTitle` (`bishop`, `cardinal` ou `pope`,
le plus haut). Un noble au cachot ou excommunié ne vote pas et n'exerce pas
ses titres ; le cachot se lit sur `status`, l'excommunication dans
`excommunicated`.

`projectedIncome` est la rente seigneuriale ou le revenu d'occupation (bonus de
village et de capitale de fief éventuels, noble requis pour l'occupation, voir
[economie.md](economie.md#rente-seigneuriale-et-revenu-doccupation)) que rapporterait ce joueur ou ce territoire au
prochain tour d'action, calamité déjà annoncée pour la saison comprise
(famine, mauvais temps) ; les cartes bonus du brouillon du joueur n'y figurent
que via `GET …/projection` ; il vaut `0` en hiver. Le revenu
réel est crédité en fin de tour, sur le contrôle territorial définitif
([#208](https://github.com/fogfactory/crown-and-borough/issues/208)) ; cette
projection reste délibérément statique : elle porte sur le contrôle actuel,
tel qu'il serait **si aucune armée ne bougeait d'ici la résolution**, sans
anticiper l'effet des ordres en cours de rédaction sur les captures de
territoire.
`incomeDestination` est le territoire qui recevra ce revenu (la capitale du
fief ou du joueur, à défaut le château contrôlé le plus proche, à défaut le village
contrôlé le plus proche) ; il est absent si le revenu est perdu faute de
destination. `projectedMillIncome` est la somme de la production physique que
recevront les propres installations de ce joueur (ses châteaux, villages et
moulins dont la production reste sur place) au même tour ; distincte de
`projectedIncome` car la production physique ne passe pas par la capitale et
ne crédite qu'une seule destination (voir « Moulin » dans
[economie.md](economie.md#moulin)) ; il vaut `0` en hiver.

`forecastEffects` explique les écarts de ces projections : la liste (vide en
hiver) des effets météo qu'elles appliquent, par région et triée par région —
`famine` et `bad_weather` (calamité annoncée pour la saison), `famine_canceled`
et `bad_weather_canceled` (annulée par une carte Récolte abondante ou Beau
temps), `abundant_harvest` et `fair_weather` (bonus). `income` et `rations`
donnent, pour le joueur qui consulte, ce que l'effet lui retire (négatif) ou lui
ajoute (positif) dans la région : rente, revenu d'occupation, production des villages et des
moulins qu'il contrôle, et rations de terrain ; ils sont absents pour une calamité
annulée. `GET /api/games/{id}/projection?special=…` renvoie le même corps avec
les cartes bonus du brouillon.

`projectedRoyalRent` est la rente ([politique.md](politique.md#rente)) que ce
joueur recevrait en fin de tour comme joueur du roi (1 R par fief constitué)
ou de la reine (la moitié, arrondie au supérieur), créditée à sa capitale ; le
champ est absent quand il vaut `0`. Les projections du serveur ignorent les
cartes Impôts en cours de rédaction : l'interface ajoute elle-même l'effet des
taxes (seigneuriale, royale) et des dîmes rédigées au « Revenu prévu » du
joueur.

`millProduction` et `millDestination` ne sont présents que sur la case d'un
moulin : `millProduction` est sa production projetée (harmonisée avec la
météo, calamité annoncée comprise ; cartes bonus du brouillon via `GET …/projection`), et
`millDestination` le territoire qui la recevra (le village actif le plus
proche, sinon le château actif le plus proche, de même allégeance, à au plus
`supply_range` cases sans traverser une armée adverse, le départage se faisant
au trigramme ; une armée adverse peut occuper la case d'arrivée, dont le stock
revient alors à l'occupant ; sinon le moulin lui-même). `millDestination` est donc identique à
`id` lorsque le moulin produit sur sa propre case.

`supplyGrid` alimente les couches de carte « grille » et « lignes de
ravitaillement » ([economie.md](economie.md#couches-de-carte)) ; il porte les
données de **tous** les joueurs, rejoue la production et l'allocation de la
résolution sur les positions actuelles (comme `projectedConsumption`) et est
absent en hiver :

- `grids` : `{ owner, nodes, cells, links }`, une entrée par grille connexe ;
  `nodes` (châteaux, villages, dépôts, capitale) et `cells` (les nœuds et les
  territoires nus qui les relient) sont des trigrammes triés, `links` des liens
  `{ a, b, via? }` entre nœuds (chaque lien une fois, `a < b` ; `via` liste, de
  `a` à `b`, les territoires de la chaîne d'au plus `supply_range` cases qui les
  joint ; un lien dont les segments sont déjà couverts par des liens plus courts
  n'est pas listé ; chaque chaîne de même longueur entre les mêmes nœuds donne un lien) ;
- `inactive` : les liens `{ a, b, via? }` entre le nœud d'un joueur et celui d'un
  autre joueur ou une place neutre à au plus `supply_range` cases, sans autre
  nœud entre eux ; Le stock d'un nœud est `resources` du
  territoire ;
- `cuts` : `{ owner, node, by, isNode, neighbors }`, une case qui appartiendrait
  à la grille de `owner` sans l'armée de `by` qui l'occupe (`isNode` : elle porte
  un nœud, qui reste un nœud de `owner` hors de toute grille ; `neighbors` : les
  territoires voisins sur les chaînes interrompues) ;
- `mills` : `{ mill, destination }`, un par moulin (même valeur que
  `millDestination`) ;
- `lines` : `{ owner, army, need, missing, draws, cuts }`, une entrée par armée
  qui prélève, manque de rations, a une ligne coupée ou a un stock à portée ;
  `army` est la case de l'armée, `need` les rations qu'elle demande à la grille
  (0 si la ration locale suffit : `draws` porte alors un prélèvement nul sur le
  stock le plus proche) et `missing` la part que les stocks à portée ne couvrent
  pas. `draws` liste
  `{ source, amount, path }` (le stock entamé, les rations prises et la route
  de `source` à l'armée) ; `cuts` liste `{ source, at, path }` : un stock qui
  serait atteint si les armées adverses étaient ignorées mais ne l'est pas, `at`
  étant la case adverse qui bloque et `path` la route de `source` jusqu'à `at`.

Un ordre de transfert (`type: "transfer"`) porte `path`, la route de la case
émettrice à la destination ; elle est calculée par le moteur à chaque
projection (ordres d'une chaîne enregistrée ou d'un brouillon), jamais stockée
avec l'ordre.

Une entrée d'`infrastructures` ne porte `fortified: true` que sur un village
fortifié par `C C` (economie.md#village-fortifié) ; le champ est absent
partout ailleurs.

`projectedConsumption` est la somme des rations effectivement tirées du stock
ou du réseau de ravitaillement sur les positions **actuelles** des armées (une
armée pleinement nourrie localement, ou qui finirait affamée, compte pour `0`,
pas pour son coût total), avec les mêmes garanties que `projectedIncome`
(calamité annoncée comprise ; cartes bonus du brouillon via `GET …/projection`) ; il vaut `0` en
hiver, saison sans ravitaillement. `consumingArmies` détaille ce total : une
ligne par armée qui prélève des rations (`rations` > 0), triée par rations
décroissantes puis par code de territoire, dont la somme des `rations` vaut
`projectedConsumption`. `armiesAtRisk` liste les armées qui
seraient effectivement affamées si rien ne change avant la résolution : le
calcul rejoue la même allocation que la résolution réelle
(`assignSupply`/`allocateSupply`) sur un état jetable, y compris le partage contesté d'une même source entre plusieurs
armées du joueur — ce n'est pas une heuristique par armée isolée. `deficit`
est le manque de rations qui reste sans réponse, pas un nombre de troupes qui
mourraient (une famine réelle coûte toujours exactement 1 troupe). Cette
projection reste une estimation statique, explicitement présentée au joueur
comme valable **si les armées ne bougent pas** : elle suppose toujours une
récolte normale (les cartes calamité déjà tirées mais pas encore révélées ne
la modifient jamais), et elle ne rejoue pas les mouvements, combats ni
transferts du brouillon d'ordres en cours de rédaction, alors que le
ravitaillement réel se résout après eux, en fin de tour
([#208](https://github.com/fogfactory/crown-and-borough/issues/208)) — un
calcul hypothétique post-mouvement resterait à la fois plus juste et nettement
plus complexe à produire avant soumission, et n'est pas couvert ici.
`armiesAtRisk` est absent quand aucune armée n'est concernée.

`army` vaut `null` lorsqu'aucune armée n'occupe la case. Dans une armée, `chain`
vaut `null` lorsqu'aucune chaîne n'est active. Une chaîne existante dont le
détail n'est pas révélé est représentée par `{ "visibility": "hidden" }` ; une
chaîne connue contient `{ "visibility": "known", ... }` avec son détail. Les
identifiants d'armée, de chaîne et d'ordre internes ne sont pas exposés dans la
vue d'état. Les positions et les cibles des ordres utilisent les trigrammes
territoriaux.
Un ordre de manœuvre (`type: "maneuver"`) porte, de façon optionnelle,
`counts`, parallèle à `targets` : le nombre de troupes de chaque destination,
`-1` désignant `+` (toutes les troupes restantes). Le champ est omis quand il
est vide. Il porte aussi `legs`, le placement que le moteur calcule
(`engine.PlanManeuver`, la même fonction que celle qui exécute l'ordre) : la
case d'origine en premier quand des troupes y restent ou que l'ordre la nomme,
puis chaque destination, avec `target`, `troops`, `nobles` (les codes des
nobles qui voyagent avec le groupe) et `carriesChain` (la feuille d'ordres suit
ce groupe). Les troupes qui restent sur l'origine forment un tronçon dont `target` est
l'origine ; une destination qui ne reçoit aucune troupe figure avec
`troops: 0` ; les nobles de ce groupe restent avec les troupes de l'origine,
ou, si plus aucune troupe n'y reste, suivent le groupe qui porte la chaîne (à
défaut, le dernier groupe qui reçoit des troupes). `carriesChain` n'est posé
que sur un groupe qui reçoit des troupes. Seul l'ordre en cours place les
nobles que l'ordre ne nomme pas ; pour les ordres suivants, un `*` est signalé
par `anyNobles` et leurs troupes sont indicatives. Le placement ignore le
mauvais temps. La carte se contente de dessiner ces tronçons.
`capitalTerritory` désigne le territoire du château actuellement choisi comme
capitale par le joueur ; le champ est absent lorsqu'il n'a pas de capitale.

`color` est toujours la couleur hexadécimale de la teinture du champ de la maison
(`engine.TinctureColor(arms.field)`, sans autre source : `engine.SeatPlayer` la
en déduit, pour un siège hotseat comme pour des armoiries résolues) et `arms` ses
armoiries, publiées à la création de la partie
([charte-graphique.md](charte-graphique.md#joueurs)) ; le front ne les
recalcule jamais. `field` est l'une des douze teintures : `gules`, `azure`,
`vert`, `purpure`, `sable`, `tenne`, `celeste`, `murrey`, `pers`, `rose`,
`sanguine`, `turquoise` (`store`/`engine` : `models.Tinctures()`,
`engine.TinctureColor`). `metal` vaut `or` ou `argent`. `charge` vaut `bend`,
`fess`, `chevron`, `cross`, `saltire`, `pale`, `chief`, `bordure`, `canton`,
`pile`, `lozenge` ou `pall` ; il est **absent** pour une maison sans pièce
(une seule par partie online). `meuble` vaut `lion`, `eagle`, `stag`,
l'un des vingt-deux ids `eagle`, `hawk`, `steelwing`, `dove`, `ermine`, `bat`,
`fleur_de_lis`, `bowen_knot`, `triquetra`, `gothic_cross`, `scales`,
`horseshoe`, `cornucopia`, `barbed_sun`, `lion`, `dragon`, `stag`, `wolf`,
`bear`, `boar`, `unicorn`, `tower` ; il est absent pour une maison sans meuble,
peut être partagé par plusieurs maisons, et se dessine sur l'écu seulement.
`metal` est toujours présent : le métal déduit du champ, couleur de la pièce
par défaut. `chargeColor` (`or`, `argent` ou un id de teinture) n'est présent
que si la pièce est dessinée d'une autre couleur que `metal` (il n'est jamais
égal au champ) ; absent, la pièce prend `metal`. `meubleColor` (même
domaine que `chargeColor`, jamais égal au champ) n'est présent que pour une
maison qui a un meuble dessiné d'une autre couleur que `metal` ; absent, le
front prend `metal`. Les armoiries d'une partie hotseat n'ont ni l'un ni l'autre. Le champ `arms`
est absent pour une partie créée sans armoiries : l'interface dessine alors un
champ plein de la couleur du joueur. Les catalogues ne sont pas servis par
l'API : les identifiants ci-dessus et leur dessin
(charte graphique) sont le contrat, et les valeurs des préférences du salon
en sont tirées.

`fiefs` liste les fiefs constitués (voir [titres.md](titres.md)). Un fief est
adressé par sa capitale (`capital`) ; **aucun identifiant interne** n'est
exposé — l'ID de fief reste un détail d'implémentation du moteur, utile pour
l'unicité et le corpus de test. `territories` liste le groupe dans l'ordre de
constitution, capitale en premier. `holder` est le code du noble titulaire, ou
absent lorsque le fief est vacant. `crown` vaut `true` pour un fief de la
couronne (vacant, revenu à la couronne, voir [politique.md](politique.md)).
`projectedIncome` somme le revenu
prévisionnel (rente seigneuriale) (`engine.ForecastTerritoryIncome`) de tous les
membres du fief, capitale comprise : la projection du fief lui-même, distincte
de celle de la seule case capitale.

`GET /api/games/{id}/state` renvoie la vue filtrée du joueur connecté ; le
hotseat demande celle du joueur sélectionné avec `?player=P1` en mode de
développement. La politique de divulgation est la suivante :

- la carte et les valeurs dynamiques chiffrées restent communes ;
- `handLimit` est la limite de main partagée (`special_orders.hand_limit`), commune à `specialHand` et `nobleHand` (cartes de noble et de dignité), et publique ;
- chaque entrée de `players` porte son identifiant `id` (`P1`, `P2`... : celui que nomme l'ordre `G KIND Pn`) et `embassyTokens`, son nombre de jetons d'ambassade, publics ; `nobleCount`, `nobleLimit` et `nobleLimitMax` donnent aussi, publics, ses nobles vivants, son plafond actuel (relevé par ses bâtards) et le plafond maximal de la balance ;
- `specialHand` contient uniquement les kinds bonus de la main du joueur courant ; la pioche, la défausse et les IDs internes restent absents ;
- `nobleHand` contient uniquement les cartes du deck de nobles de la main du joueur courant (`id`, `kind` `noble` ou `dignity`, `code`, et selon le kind `name` et `sex` ou `dignity`) ; `nobleDeckSize` est le nombre de cartes restant dans la pioche et `nobleDiscardSize` le nombre de cartes de la défausse, publics ; `specialDeckSize` est le nombre de cartes (bonus et calamités) restant dans la pioche du deck spécial, public lui aussi ; `specialDeckCards` (`kind`, `count`) et `nobleDeckCards` (`kind`, `code`, `name`/`sex`/`dignity`, `count`) listent le contenu complet de chaque deck (pioche, défausse, mains, cartes en jeu et réserve), identique pour tous les joueurs et indépendant de l'emplacement de chaque carte (le deck de nobles change à la mort d'un noble : sa carte sort et une nouvelle la remplace ; l'interface les affiche dans le popover ouvert par les compteurs de deck) ; l'ordre de la pioche et les mains des autres joueurs restent absents. Chaque noble de `nobles` expose ses `dignities` (par exemple `bastard`), publiques ;
- un joueur voit le détail des chaînes qu'il a émises, ainsi que celles émises
  par un noble qu'il détient comme otage, tant que la chaîne reste compatible
  avec la progression de l'armée ;
- un joueur voit les forces et le résultat exact d'un combat s'il intervient
  comme attaquant, défenseur ou soutien ;
- les rapports de combat indiquent séparément le bonus de commandement noble
  inclus dans la force de chaque armée ;
- pour un combat auquel il ne participe pas, il voit le traitement général des
  ordres, mais pas le détail des puissances.

Le filtrage de cette vue est fait côté serveur, avec l'identité du joueur. Le
front ne reçoit jamais les détails masqués et ne fait qu'afficher la variante
retournée par l'API.

### Appel aux candidatures (calendrier et contrat)

Avant un hiver où une élection est ouverte et où un noble au moins peut se
présenter, le moteur insère un tour, l'**appel aux candidatures**
([hiver.md](hiver.md#appel-aux-candidatures)). `GameState` porte :

- `ElectionCall` (`electionCall`) : le registre figé des élections convoquées
  (`turn` de l'appel, puis `elections[]` : `kind`, et pour un évêché `region` et
  `seat`, le village seed que nomment les ordres), conservé jusqu'à la fin de
  l'hiver suivant ;
- `Candidacies` (`candidacies`) : les candidatures déclarées (`kind`, `region`,
  `noble`, `player`), publiques et définitives ; effacées avec `ElectionCall` à
  la fin de l'hiver ;
- `CandidacyTurns` (`candidacyTurns`) : le nombre d'appels commencés. `Turn`
  avance à chaque appel (c'est un vrai tour : échéance, rythme, scellement,
  révision), mais l'**index du calendrier** `CalendarTurn()` = `Turn` −
  `CandidacyTurns`, plus 1 pendant l'appel lui-même, ne le compte pas. `Year()`
  et `SeasonForTurn` se lisent sur `CalendarTurn()` : l'appel porte la saison
  (`winter`) et l'année de l'hiver qu'il précède, et `yearCount` ne compte aucun
  appel.

  La position dans le calendrier est **un seul type**, `models.CalendarPosition`
  (`GameState.Calendar()`) : `turn` (absolu, clé des stockages Firestore),
  `calendarTurn`, `year`, `season` et `phase`. `phase` (`models.TurnPhase`,
  `GameState.Phase()`) vaut `regular` (printemps, été, automne), `candidacy`
  (`ElectionCall.turn == turn` ; la saison reste `winter`) ou `winter` (l'hiver
  réel) : c'est elle, et non `season == winter`, que testent les gardes « vrai
  hiver ». Ajouter un tour inséré ou un champ de calendrier se règle à cet
  endroit. La même structure est reprise telle quelle (aplatie) par l'état
  (`GET /state`), le détail et la liste des parties, le document de partie
  Firestore, l'en-tête d'un rapport et le `turn` d'un message de chat, par les
  notifications et le webhook Discord et par le client `botleague`. Le front
  nomme l'appel « Appel aux candidatures » (`turnLabel`) au lieu de lui
  donner un numéro.

`Resolve` d'un appel (`resolveCandidacyTurn`) ne change que `Candidacies`, `Turn`
et le calendrier ; sa feuille (`winter`) n'accepte que des lignes `K`, les
chaînes et les ordres `special` sont rejetés (`candidacy_turn_only`).
`CandidacyEligibleHouses` donne les maisons attendues ; les autres n'ont pas à
sceller.

Contrat HTTP : la liste des parties, le détail, `GET /state`, les réponses de
`POST /orders` et `POST /resolve` et le document de partie Firestore portent
la position du calendrier (`turn`, `calendarTurn`, `year`, `season`, `phase`) ;
dans le document Firestore, la phase du tour est sous la clé `turnPhase`
(`phase` y désigne le cycle de vie de la partie, `lobby` ou `started`) ;
`year` est l'année du calendrier du tour courant. `state.json` porte `candidacies`
(`kind`, `region`, `noble`, `nobleName`, `owner`), publics ; `openElections`
annonce les élections convoquées pendant l'appel. Le rapport de tour de l'appel
porte `candidacies` (tableau, vide hors appel). Le rapport d'hiver porte `elections[]`, publiques pour tous les lecteurs : `candidates` (le total de voix par candidat) et `ballots` (qui a voté pour qui : `player`, `noble`, `voices`, sans `noble` pour une maison qui détient des voix et ne vote pour personne). Les messages de chat portent
la position du calendrier dans `turn` ; les notifications et le webhook Discord nomment le tour
« appel aux candidatures » (`{season}`).

### Vues privées des rapports

Un combat possède une visibilité explicite :

- `visibility: "exact"` contient les puissances, les identifiants d'armées et
  les autres détails nécessaires au joueur qui intervient comme attaquant,
  défenseur ou soutien ;
- `visibility: "general"` contient le territoire et le résultat général, mais
  aucun `force`, identifiant d'armée, propriétaire, contender ou détail de
  défense permettant de reconstruire le combat.

Les deux formes sont des variantes distinctes du contrat de rapport, pas deux
valeurs partielles que le front pourrait deviner. Une vue générale peut par
exemple être réduite à :

```json
{
  "visibility": "general",
  "territory": "BOI",
  "outcome": "standoff"
}
```

Le rapport porte aussi `discards` (toujours un tableau, vide à défaut ; un
ancien rapport sans le champ se relit `[]`) : ce que la résolution forcée (celle
de l'hôte ou de l'échéance) a écarté en scellant l'esquisse d'une maison, via
`turn.SealDraftsReport`. Chaque entrée est `{ player, scope, source?, noble?,
line?, code, message, messageKey?, messageArgs? }` : `scope: "line"` pour une chaîne ou une ligne écartée
(`source` = `chain`, `winter` ou `special`, avec l'erreur du moteur), `scope:
"draft"` quand l'esquisse entière n'est pas lue (`code: "no_valid_line"` si plus
aucune ligne valide ne reste, ou l'erreur du moteur qu'aucune ligne n'explique) ;
`message` est le texte anglais canonique, et `messageKey` / `messageArgs` la clé
du catalogue `internal/i18n` et ses arguments (absents pour `no_valid_line` et
`invalid_draft`, dont le texte est dit par le front). `GET
/api/games/{id}/reports/{index}` et les réponses de `POST .../orders` et
`POST .../resolve` rendent `message` dans la langue de la requête (`lang`, ou
`Accept-Language`) ; les rapports conservés et les documents par spectateur
gardent le texte anglais. Les entrées suivent l'ordre des
joueurs de l'état, puis la source et la ligne. Elles révèlent le contenu d'une
esquisse : la projection n'en montre à un joueur que les siennes, à l'observateur
toutes, aux autres aucune.

Le rapport porte enfin `noOrders` (toujours un tableau, vide à défaut ; un
ancien rapport sans le champ se relit `[]`) : les maisons attendues
(`turn.Progress`) qui n'avaient aucun ordre scellé à la résolution, donc qui ont
joué sans ordres. Liste publique, sans filtrage par la projection.

Le rapport porte aussi `spiedHands` (toujours un tableau, vide à défaut ; un
ancien rapport sans le champ se relit `[]`) : pour chaque joueur qui détient en
otage une Espionne du lecteur, sa main à la fin du tour (`player`,
`specialHand` : les genres de cartes spéciales, `nobleHand` : les cartes du
deck de nobles, de même forme que `nobleHand` de l'état). Le moteur conserve
les mains de toutes les Espionnes ; la projection ne garde que celles du
lecteur, et l'observateur n'en reçoit aucune. La vue d'état ne les porte pas.

Le rapport porte enfin `gifts` (toujours un tableau, vide à défaut ; un ancien
rapport sans le champ se relit `[]`) : les dons de cartes et les défausses de
l'excédent de main du tour, privés. Chaque entrée porte `eventType`
(`card_given` côté émetteur, `card_received` côté receveur, `card_gift_rejected`
côté émetteur avec `reason`, `hand_overflow_discard` côté propriétaire), `player`
(la maison informée), `other` (le receveur d'un `card_given`, l'émetteur d'un
`card_received`) et la carte : `kind` pour une carte bonus, sinon `cardCode`,
`cardType` (`noble`, `dignity`, `claim`) et `cardName`. La projection ne garde
que les entrées dont `player` est le lecteur ; l'observateur les reçoit toutes.
L'état stocke `embassyTokens` (jetons par maison ; une maison absente ou un état
ancien vaut `special_orders.embassy_tokens_per_year`).

La connaissance privée ne doit pas être déduite uniquement de l'état courant.
Le serveur conserve des métadonnées par partie, joueur, chaîne et combat. Le
schéma de persistance indicatif est :

```json
{
  "chainKnowledge": {
    "P1": {
      "C1": {
        "army": "A1",
        "noble": "N1",
        "currentIndex": 0,
        "orders": [{ "position": "ROS" }]
      }
    }
  },
  "combatParticipation": {
    "P1": ["combat-1"]
  }
}
```

Ce schéma est interne et indicatif. Les snapshots sont persistés avec la
partie : une chaîne émise par le joueur est connue, une chaîne émise par un
noble otage est connue par son détenteur, une progression compatible conserve
la connaissance, et un tiers ne perd pas sa connaissance au simple remplacement
de la chaîne. Elle est purgée lorsque la position publique de l'armée sort de
la trajectoire connue ou lorsque l'armée disparaît.

### Chronique de fin de partie

`GET /api/games/{id}/chronicle` agrège les rapports de la partie (lecture
étroite du store : une première lecture du seul document de la partie donne le
lecteur, le statut, le nombre de rapports et la révision ; la seconde, faite
sans relire la partie, ne lit que les rapports et, une fois la partie finie,
les `nobles` (pour le sexe), `removedNobles` et `regions` de l'état ; ni soumissions, ni carte, ni
projections ; avec `X-View-As`, il se lit comme la maison). Le serveur garde
la chronique construite dans un cache borné (les plus anciennes sortent
d'abord), clé (partie, révision, lecteur), avec un seul calcul pour les
requêtes simultanées d'une même clé : la révision change à chaque tour résolu,
et le lecteur en fait partie tant que la partie n'est pas finie, car la
chronique d'une partie en cours est projetée pour lui. Une fois finie, elle est
calculée sur les rapports complets et identique pour tous : le lecteur n'est
plus dans la clé. Tant que la partie n'est pas finie,
chaque chiffre vient du rapport **projeté** pour le lecteur
(`projectReport`, jamais les combats, ordres ou états bruts) : les faits
publics et ses propres batailles. Une bataille où le lecteur n'est pas
intervenu est un `highlight` `battle` sans maison ni force
(`data.visibility: "general"`), et `battlesFought` / `battlesWon` valent
`null` pour les autres maisons ; l'hôte observateur, qui reçoit la projection
complète, les lit toutes. Une fois la partie finie (`status: finished`), la
chronique est calculée sur les rapports complets : combats et ordres privés
sont révélés à tout membre. Cette levée du secret est propre à la chronique :
`GET …/reports/{index}` garde sa projection.

Les séries viennent des `players` de chaque rapport (`scoreAfter`,
`controlledAfter`, `resourcesAfter`, somme des tailles des `armies`, nombre de
`nobles`). `score` est la part propre de la maison (`titles + alliance +
hostages`, jamais celle de sa partenaire) ; `titles`, `alliance`, `hostages` et
`ally` détaillent le calcul du moteur. Le `scoreAfter.total` du moteur, que la
victoire compare au seuil, vaut `score + ally` : les deux maisons d'une alliance
de tête portent donc chacune le score combiné de la paire, et la courbe de la
paire est la somme de leurs deux `score`. Les mariages actifs se suivent par les rapports de mariage : un
mariage conclu reste actif jusqu'à sa dissolution ou jusqu'à ce qu'un des
époux quitte les listes de nobles des rapports (une mort ne laisse aucun
rapport de mariage). `alliances` donne, à chaque tour, les alliances de tête
exactes : chaque rapport enregistre `headAlliances`, les paires de maisons
reliées par la tête active des deux (le calcul du score et de la victoire,
`engine.HeadAlliances`), avec `marriages`, le nombre d'alliances actives entre
elles. Ces alliances sont publiques, comme le bonus d'alliance des scores : la
projection d'un rapport les expose à tout lecteur. L'historique complet des rapports est conservé (voir *Persistance*).

Les `highlights` portent, en plus des codes, des données lues du même
rapport : `data.names` (noms d'affichage des `nobles`, dans l'ordre) pour les
mariages et les faits de noble, et `data.house`, la maison dont parle le fait,
pour `fief_founded`, `annexation` (ordres d'hiver réussis), `hostage_captured`
(captures d'un noble libre : `house` est le geôlier, `victim` le propriétaire,
`status` `hostage` ou `dungeon`), `claim` (`nobles` : l'héritier puis le noble
visé), `bastard` et `dignity` (`data.dignity` ; `data.revealed` quand une
dignité cachée est dite à sa révélation) et `troop_loss` (`data.cause`
`sacrifice`, `slaughter` ou `plague`, `troops` > 0 ; `house` est la maison qui perd les
troupes, celle de la boucherie et non celle qui a joué les cartes ; une perte de
peste somme les armées d'une maison frappées dans une région, `territory` étant
la graine de cette région). Un `tax` lit les effets de saison `bonus_effect`
de la carte d'impôt (publics, donc visibles de tout lecteur) : `house` est la maison
qui prélève, `data.tax` vaut `seigneurial` (un seigneur sur son fief), `royal`
(le roi sur un fief qu'il ne tient pas) ou `tithe` (la dîme d'un évêché),
`territory` la capitale du fief ou la graine de l'évêché, `data.fief` le titre du
fief taxé (absent pour une dîme) ; une carte annulée ne laisse aucun `tax`. Les
pertes d'un `troop_loss` sont appliquées dans le tour du rapport qui les dit : la
série `troops` de la maison (somme des armées du rapport) baisse du même nombre au
même tour, sauf renfort ou recrutement du même tour. Les
dignités cachées suivent la règle du secret du reste de la chronique et ne
dépendent pas de la projection du rapport : tant que la partie court, une
dignité cachée n'est dite qu'à sa révélation publique (enquête, démasquage),
pour tout lecteur, observateur compris ; une fois finie, elle est dite une
fois, au tour de sa remise. Les nominations de l'évêque, du pape et du roi
sont les `election` à gagnant. Un `calamity` porte dans `players` les maisons
concernées, lues des mêmes rapports (donc, pour un lecteur en cours de partie,
de ce qu'il voit) : propriétaires des armées que les effets nomment, des nobles
tués ou épargnés par la peste, et maisons dont une ligne de revenu de fief ou
de région couvre un territoire touché ; la liste des territoires d'une région
(`state.regions`) n'est connue qu'une fois la partie finie, une partie en cours
ne rapproche que les territoires que les effets nomment. Un `death` dit sa cause
dans `data.cause`. `prosperity` lit les entrées `prosperity_founded` de
`winter.investments` (rapport public) qui font naître un village : `territory`
est le village, `data.reason` la raison du moteur (`prosperity_fief`,
`prosperity_controlled` ou `prosperity_free` ; les villages et bâtiments qui
montent d'un niveau ne sont pas dits), `data.source` le territoire dont la perte l'a appelé, `data.house` la
maison qui tenait le village au début de l'hiver (absente si aucune). Le
rapport ne dit pas le niveau du village. Ne sont pas dans les rapports, donc pas dans la
chronique : la retraite sur une armée amie (la perte n'est pas copiée dans
`moves[]`), le couronnement par prétention (`investiture` n'entre dans aucun
rapport), la régence, et le cardinal acheté (l'ordre figure dans
`winter.investments`, mais l'investiture, qui peut échouer, n'est pas
rapportée ; un cardinal obtenu par carte est une `dignity` de `data.dignity`
`cardinal`).

Les `awards` ne sont rendus que pour une partie finie, chacun étant omis sans
lauréat clair (égalité sur la valeur et le tour, aucun cas, seuil non
atteint ; le tour le plus tôt départage deux valeurs égales). Les personnages
(`sword_of_honor`, `rising_star`, `last_breath`, `gallant`, `masked_lady`)
portent jusqu'à deux `runnersUp` ; les territoires et fiefs
(`field_of_mars`, `land_of_plenty`, `wandering_banner`, `unbreached_rampart`,
`cursed_fief`) et les maisons (`phoenix`, `wheel_of_fortune`, `kingmaker`) un
lauréat unique. Chaque prix porte `kind`, `category`, `laureate`
(`player`, `noble`, `nobleName`, `sex` du noble, `territory`), `value`, `turn`
(indice de rapport) et `data`. Le `sex` vient de `state.nobles` et
`state.removedNobles` (celui d'un D'Éon est son sexe secret) : le client
accorde le nom et la citation du `gallant` (« La Galante »). Les prix de fait
d'armes listent leurs faits exacts dans `data.events` (`turn`, `header`, `kind`
`victory` ou `combat`, `territory`, `houses`, `attackers`, `winner`, `nobles`,
`outcome`), en ordre chronologique : toutes les victoires du lauréat pour
`sword_of_honor`, tous les combats du territoire pour `field_of_mars`, tous les
assauts repoussés (nul ne l'emporte, ou l'armée qui défend gagne) pour
`unbreached_rampart`, dont la valeur est leur nombre. `wandering_banner` liste
dans `data.events` chaque changement de mains du territoire (`kind` `handover`,
`from` la maison qui perd la terre, absente si elle était libre, `to` celle qui
la prend, absente si elle est abandonnée, `reason` : `army`, `conquest`,
`claim`, `crown`, `fief_transferred` ou `abandoned`) ; `laureate.player` est le
détenteur à la fin, absent si la terre est libre. `cursed_fief` liste ses
maux, dans l'ordre, autant que les trois comptes de `data` : une entrée
`calamity` par calamité qui a frappé une région du fief (`calamity` la carte,
`territory` la graine de la région), une `handover` par changement de seigneur
(`from`, `to`, `reason`) et une `occupation` par tour d'occupation (`from` le
seigneur, `to` l'occupant, `territory` le membre occupé). `kingmaker` liste les
élections qu'il a décidées (`kind` `election`, `office` `king`, `pope` ou
`bishop`, `territory` le siège, `nobles` le code et `candidateName` le nom de
l'élu, `winner` sa maison, `voices` les voix données par le lauréat). `rising_star` dit dans `data.feat` le
premier fait qui a fait briller le noble (un événement `victory`, ou `title`
avec `title` et `source` `conquest`, `election`, `assignment` ou `foundation`).
`last_breath` dit `data.cause`, `data.territory` (où le noble se tenait ou
l'effet a frappé) et `data.by` (la maison dont la carte a tué, pour un
assassinat, une boucherie ou une justice). `gallant` liste dans `data.marriages`
chaque union (conjoint, sa maison, `header`, et `end` : `dissolved`, `death` ou
`ongoing`, datée par `endTurn` et `endHeader`). `masked_lady` dit
`data.dignities` (les dignités cachées portées), `data.until` (indice du
rapport où le secret finit) et `data.end` (`revealed`, `death`, `end_of_game`).
Les morts de `last_breath` viennent de `state.removedNobles` (cause, tour,
auteur) ; la région d'une calamité de `cursed_fief`, de `state.regions`.

## 5. API v1 et MVP online

Les réponses de l'API sont JSON, à l'exception du document Markdown de
`/api/rules`. Le serveur de développement est configuré par `ASSETS_DIR`,
`SEED`, `PLAYERS` et `PORT`. Le MVP hébergé utilise Firestore et Firebase
Authentication : le client obtient un ID token par lien email et le serveur le
valide dans le header Bearer. Les tokens ne sont pas stockés par l'application.

| Méthode | Route | Comportement |
|---|---|---|
| `GET` | `/healthz` | Vérifie que le serveur répond. |
| `GET` | `/api/version` | Renvoie la version de l'application. |
| `GET` | `/api/rules?lang=fr` | Renvoie les règles publiques en Markdown. |

En mode de développement (`ONLINE_DEV_MODE=true`), l'identité du joueur n'est
pas authentifiée : l'API de parties accepte `?player=P1` ou l'en-tête
`X-Dev-Player`, et `P1` par défaut. Le store mémoire crée au démarrage une
partie hotseat décrite par `SEED` et `PLAYERS` (2 à 12 joueurs, 4 par défaut),
dont `P1` est l'hôte : il peut forcer la résolution. Le hotseat du navigateur
utilise uniquement cette API ; il n'existe plus de routes hotseat dédiées.

### Variables d'environnement des emails

Les notifications par email ([`online.md`](online.md)) se configurent par
l'environnement du serveur, sans dépendance Go supplémentaire :

| Variable | Rôle |
|---|---|
| `SMTP_HOST` | Serveur SMTP ; vide : aucun email n'est envoyé |
| `SMTP_PORT` | `587` par défaut (STARTTLS) ; `465` : TLS implicite |
| `SMTP_TLS` | `starttls` ou `implicit` ; vide : déduit du port |
| `SMTP_USERNAME`, `SMTP_PASSWORD` | Authentification ; sans identifiant, pas d'authentification ; un identifiant sans mot de passe empêche le démarrage |
| `SMTP_FROM` | Expéditeur (`adresse` ou `Nom <adresse>`) ; vide : aucun email n'est envoyé |
| `PUBLIC_APP_URL` | Origine des liens des emails (`/games/{id}`, `/profile`) |

### Webhook Discord

Le webhook Discord d'une partie ([`online.md`](online.md)) n'a aucune variable
d'environnement propre : il utilise `PUBLIC_APP_URL` pour le lien `{url}` des
annonces. Le service n'est monté qu'en mode online, hors `ONLINE_DEV_MODE`, avec
un store qui garde les webhooks (`store.DiscordWebhookStore`, document
`games/{gameId}/discord_webhook/config`, mémoire ou Firestore).

Les builds de démo (`-tags demo`, `scripts/discord-demo.sh`) peuvent rediriger
les requêtes du client Discord vers un récepteur local (`DISCORD_DEMO_RECEIVER`),
pour essayer la fonctionnalité sans webhook réel ; le client réel (validation de
l'URL, charge utile, nouvelles tentatives) tourne tel quel et l'URL du webhook
n'est jamais transmise au récepteur. Un binaire de production ne contient pas ce
code.

### Interface admin de réparation

Quand un bug fait rater un ordre à un joueur, l'interface admin corrige l'état
d'une partie côté serveur, avec le code existant, au lieu d'une édition manuelle
des documents Firestore (qui peut rendre la partie illisible : `Validate()`,
`revision` et `turn` communs à `games/{id}` et `canonical/current`, vues
dérivées).

- **Activation** : claim Firebase Auth personnalisé `admin: true`, posé à la main
  sur le compte, sur le modèle de `game_creator` (voir `docs/deploy-cloudrun.md`).
  Il est lu dans le jeton vérifié (`auth.Identity.Admin`, `store.Actor.Admin`),
  sans lecture Firestore, et n'est pris en compte qu'après renouvellement du
  jeton. Aucun champ de requête ne peut le positionner.
- **Routes** : `POST /api/admin/games/{id}/add-troops`, `add-mill`,
  `add-resources` et `disable-invitation`. Un appelant authentifié sans le claim reçoit `404`,
  comme pour une route inexistante ; le front ne montre ni le lien ni l'écran
  (`/admin`) sans le claim. `dryRun` vaut `true` si le champ est absent : seul
  `"dryRun": false` écrit.
- **Sélecteurs** : `GET /api/admin/games` liste les parties en cours (nom, tour,
  saison, maisons) et `GET /api/admin/games/{id}/houses` les maisons d'une
  partie (nom de la maison, compte joueur hors partie incognito, capitale).
  L'écran en fait deux listes déroulantes ; choisir une maison propose sa
  capitale comme territoire.
- **Troupes** (`territory`, `player`, `troops` ≥ 1, sans plafond) : sur une
  armée du joueur, `size += troops` ; sans armée, création de `A<nextArmyId>`
  (`chain: null`), `nextArmyId` incrémenté et `territoryStates[…].army`
  renseigné. `player` peut valoir `NEUTRAL` pour poser des troupes neutres (aucune
  maison, jamais de chaîne). Refus si le territoire porte l'armée d'une autre
  maison ou d'un autre camp, si la maison est éliminée (pas de résurrection)
  ou inconnue.
- **Moulin** (`territory`) : refus si le territoire porte déjà une
  infrastructure ou n'est contrôlé par aucune maison ; création d'un moulin de
  niveau `MinLevel` avec l'identifiant suivant de `engine.NextInfrastructureID`.
  Les règles de placement du jeu (terrain, voisinage) ne sont pas appliquées.
- **Ressources** (`territory`, `resources` ≥ 1) : ajoute des R au stock du
  territoire, qui doit être contrôlé par une maison.
- **Code d'invitation** (`disable-invitation`) : désactive tous les codes actifs
  de la partie, en jeu ou en salon d'attente, sans régénération. Un code
  désactivé répond `403 invalid_invitation`, comme un code inconnu.
- **Garde-fous** : partie `playing` (refus sinon, sauf le code d'invitation) ;
  une seule transaction Firestore qui écrit `canonical/current`, `games/{id}`
  (`revision` +1 sur les deux, `scores` et `requiredUids` recalculés), les
  vues de tous les joueurs et l'observateur ; refus si une résolution est en
  cours (bail non expiré), si `Validate()` échoue après modification, ou si
  un ordre déjà scellé du tour ne se résoudrait plus sur l'état modifié. Les
  rapports passés ne sont pas modifiés.
- **Compatibilité** : aucun document existant ne change de forme et le
  `schemaVersion` reste inchangé ; seule s'ajoute la sous-collection
  `games/{id}/adminLog/*`.
- **Journal d'audit** : un document par réparation appliquée (qui, quand,
  action, paramètres, diff, révisions avant et après), illisible par les
  clients (`firestore.rules`). Les joueurs ne sont pas prévenus : le
  changement n'apparaît dans aucun rapport de tour.
- **Code** : `api.AdminHandler` (monté sur `/api/admin/`, hors de l'API des
  parties et de sa vérification de version du client) ; `store.AdminGameStore`
  (interface optionnelle, découverte par assertion de type) ; règle commune
  d'une réparation d'état `store.PlanAdminRepair` ; la désactivation des codes
  a sa propre méthode, `AdminDisableInvitations`, car elle ne touche pas
  l'état ; implémentations `internal/store/memory_admin.go` et
  `internal/store/firestore/admin.go`.

### Limites HTTP

Le serveur impose des timeouts (en-têtes 10 s, requête 30 s, réponse 60 s,
inactivité 120 s) et plafonne la taille des en-têtes à 32 Kio ; les corps JSON
ont chacun leur plafond. Un limiteur en mémoire (jetons par client et par
classe de route) répond `429` avec `Retry-After` sur `/api/auth/*`, sur
`orders/preview`, `victory/simulate` et `combat/simulate`, et sur toute autre requête `/api/*`
qui n'est pas une lecture ; les lectures, `/healthz*` et les fichiers
statiques ne sont jamais limités. Le client est l'entrée de `X-Forwarded-For`
posée par les proxys de confiance (`TRUSTED_PROXY_HOPS`), jamais une valeur
fournie par le navigateur. `RATE_LIMIT_REQUESTS` (120 ; `0` désactive) et
`RATE_LIMIT_WINDOW` (`1m`) règlent le quota ; le détail d'exploitation est dans
[`docs/deploy-cloudrun.md`](../docs/deploy-cloudrun.md).

### Contrat MVP hébergé

Le MVP accepte plusieurs parties, chacune avec deux à douze joueurs.
L'identifiant de partie est conservé dans toutes les routes. La liste des
parties est filtrée par l'appartenance du joueur ; il n'existe plus de conflit
global lorsqu'une autre partie est déjà active.

| Méthode | Route | Contrat |
|---|---|---|
| `GET` | `/api/auth/me` | Valide le JWT Firebase et renvoie le profil Firestore du joueur : `uid`, `email`, `displayName`, `lastSeenVersion` (vide avant la première fermeture de la fenêtre), `hideReleaseNotes` et `notifications` (réglages des emails, voir ci-dessous ; tout à `false` et `language` vide tant que le joueur n'en a pas enregistré). |
| `PUT` | `/api/auth/me` | Crée ou met à jour le nom affiché validé du profil courant. |
| `PUT` | `/api/auth/me/release-notes` | Met à jour les préférences de notes de version du profil courant. Corps : `lastSeenVersion` (SemVer, dernière version dont le joueur a vu les notes) et/ou `hideReleaseNotes` (ne plus afficher la fenêtre) ; au moins un champ, les champs absents sont conservés ; `400` sinon. Renvoie le profil. Le texte des notes ne passe pas par ce serveur : le navigateur le lit dans l'API publique des releases GitHub. |
| `PUT` | `/api/auth/me/notifications` | Met à jour les notifications par email du profil courant. Corps : `newTurn` (nouveau tour dans une partie du joueur), `privateMessage` (message privé reçu par sa maison), `publicMessage` (message d'une autre maison dans le salon public), `reduceWhenActive` (pas d'email si le joueur était actif au moment de l'événement ; sans effet tant qu'aucune des trois notifications n'est activée) — booléens — et `language` (`fr` ou `en`, langue des emails, choisie dans le profil ; le front enregistre celle de l'application avec le premier réglage sauvegardé) ; au moins un champ, les champs absents sont conservés ; `400` sinon. Tout est désactivé par défaut : un profil sans ces champs n'envoie aucun email. Renvoie le profil. Le contenu des emails et leurs règles d'envoi sont décrits dans [`chat.md`](chat.md) et [`online.md`](online.md). |
| `GET` | `/api/bugs` | Authentifié. Renvoie `{ "enabled": bool }` : `false` tant que ni la GitHub App (`GITHUB_BUG_APP_*`) ni `GITHUB_BUG_TOKEN` ne sont configurés. |
| `POST` | `/api/bugs` | Authentifié. Corps (256 Kio max) : `title` (≤ 120 car.), `description` (≤ 4000 car.), `gameId` (optionnel) et `context` (capture du navigateur : version, user agent, page, derniers appels API sans en-têtes ni corps ; aucun état de jeu). Le serveur lit lui-même la projection de `gameId` visible par le joueur (celle de `GET /api/games/{id}/state`) et la range, masquée, dans la collection Firestore privée `bugReports` (hors de `games`, lecture et écriture réservées au backend), sous un identifiant lisible `<partie>-t<tour>-<joueur>-issue-<numéro>` (par ex. `partie-du-mardi-t12-heloise-issue-42`) ; l'issue indique seulement que l'identifiant se termine par son numéro (il nomme la partie et le joueur, jamais cité), ou `Game view: unavailable` si le joueur n'est pas membre de la partie, jamais la vue elle-même. Le document n'est écrit qu'une fois l'issue créée (rien à nettoyer si GitHub la refuse) et sans jamais écraser un rapport existant. Il porte `issueUrl`, `gameId`, `turn`, `playerId`, `uid`, `title` et `createdAt` (`issueUrl` renvoie vers l'issue) ; il est supprimé à la fermeture de l'issue (webhook GitHub `issues`/`closed` signé HMAC vers `POST /api/github/webhook`, actif seulement si `GITHUB_BUG_WEBHOOK_SECRET` est défini) et se supprime librement depuis la console. En développement sans Firestore, la collection est en mémoire. Les clés, jetons et paramètres d'URL sensibles sont masqués à toute profondeur. Crée une issue **publique** GitHub (label `bug`) au nom de la GitHub App installée sur le dépôt (JWT RS256 échangé contre un jeton d'installation d'une heure, mis en cache ; `GITHUB_BUG_TOKEN` sert de repli en local) ; le corps est tronqué sous la limite GitHub. `503 bug_reports_disabled` sans jeton, `429` au-delà de 3 signalements par 10 min et par joueur (30 par heure au total), `502` si GitHub refuse. Renvoie `201 { "url" }`. |
| `POST` | `/api/games` | Crée une partie avec deux à douze slots ; le créateur devient automatiquement membre, sauf avec `spectate: true`, où il devient un hôte observateur sans occuper de slot. Une partie online (membership strict) démarre dans un **salon d'attente**, voir ci-dessous. `incognito: true` (faux par défaut) masque les noms de compte ; `seed` non vide impose la graine (pas de vote). `rhythm` (facultatif) fixe le rythme des tours, voir « Rythme et échéance des tours » : un rythme invalide donne `400 invalid_rhythm`. |
| `GET` | `/api/games` | Liste les parties dont le joueur courant est membre ; chaque élément porte `rhythm` et `turnDeadline` quand la partie en a. |
| `GET` | `/api/games/{id}` | Renvoie le statut, les slots, le tour et la saison ; le code d'invitation est privé au créateur. `discordWebhook` (booléen) dit si la partie annonce sur un webhook Discord, pour que chaque joueur le sache ; l'URL n'est jamais exposée. `rhythm` et `turnDeadline` (UTC, RFC 3339) y figurent quand la partie a un rythme et un tour en cours. |
| `POST` | `/api/games/{id}/house-name` | Corps : `{ "name": "..." }`. Nomme la maison du joueur connecté (même normalisation que le nom affiché, 1 à 32 caractères). Dans le salon (`started: false`) le nom est seulement enregistré, sans message ; une fois la partie commencée il renomme la maison (slot et joueur de l'état, révision incrémentée, vues Firestore rafraîchies) et écrit dans le salon public un message système (`kind: "house_renamed"`, `body` = nouveau nom, `previousName`, auteur = la maison, sans limite de débit ni notification email). Le nom doit différer, sans tenir compte de la casse, de celui des autres maisons (`409 house_name_taken`) ; il se change tant que la maison n'a rien soumis (`PlayerSlot.NameLocked`, exposé en `nameLocked`, posé par la première soumission ; ensuite `409 house_name_locked`) ; `400 invalid_house_name`. Réponse : le détail de la partie et le slot `player` (vide dans le salon). |
| `POST` | `/api/games/{id}/confirm` | Confirmation du créateur (voir « Confirmation du créateur »). Réponse : comme `join` ; la partie démarre si tous les slots sont pris. |
| `PUT` | `/api/games/{id}/arms-preferences` | Corps : `{ "tinctures": ["pers", "rose"], "tincturesLast": ["gules"], "charges": ["none", "bend"], "chargesLast": ["pale"], "chargeColor": "pers", "meuble": "lion", "meubleColor": "or" }`, `tinctures` et `charges` (listes classées), `tincturesLast` et `chargesLast` (dernier recours) facultatives, de toute longueur, sans doublon dans un même axe (`none` admis pour les pièces) ; `chargeColor` (`or`, `argent`, un id de teinture), `meuble` (un id ou `none`) et `meubleColor` (comme `chargeColor`) facultatifs (`400 invalid_arms_preferences` ; `400 invalid_arms_preferences_request` pour un corps mal formé) ; un corps `{}` retire les préférences. Réservé aux membres, tant que le salon est ouvert (`409 game_started` ensuite). Réponse : le détail de la partie, dont `lobby.armsPreferences` (celles du seul appelant : les quatre listes jamais `null`, `chargeColor`, `meuble` et `meubleColor` à `""` si indifférents). |
| `PUT` | `/api/games/{id}/seed-vote` | Corps : `{ "ranking": [2, 0, 1] }`, les indices des graines candidates, de la préférée à la moins aimée ; une permutation des candidates (`400 invalid_seed_ranking`) ou une liste vide qui retire le vote. Réservé aux membres, tant que le salon est ouvert (`409 game_started` ensuite). Réponse : le détail de la partie, dont `lobby.seedRanking` (le classement du seul appelant). |
| `GET` | `/api/games/{id}/seed-candidates/{index}/map[?inviteCode=…]` | Membres, ou porteur d'un code d'invitation actif de la partie (`403 invalid_invitation` sinon). `map.json` de la graine candidate `index`, générée pour le nombre de joueurs de la partie (`engine.GenerateMap`), mis en cache par (partie, indice), déjà sérialisé, avec `ETag` et `Cache-Control: private, no-cache` (l'autorisation est revérifiée à chaque appel, `304` sur `If-None-Match`) ; ne révèle que la carte et, dans `starts`, l'ensemble trié des territoires portant un château de départ (jamais la maison qui en reçoit un). `404` pour un indice inconnu. |
| `GET` | `/api/games/{id}/invite` | Renvoie le lien d'invitation au créateur uniquement. |
| `POST` | `/api/games/{id}/join` | Rejoint un slot avec le code d'invitation ; l'UID Firebase courant est l'identité du membre. Corps : `inviteCode` et, facultatifs, `houseName`, `seedRanking` et `armsPreferences` (mêmes validations que `POST /house-name`, `PUT /seed-vote` et `PUT /arms-preferences` en salon : `409 house_name_taken`, `400 invalid_house_name` / `invalid_seed_ranking` / `invalid_arms_preferences`). Ils sont appliqués dans la même transaction (mémoire : même verrou) **avant** le plan de démarrage : le dernier arrivant vote et nomme sa maison comme les autres. Une entrée invalide fait échouer le join sans prendre le slot. Ignorés si l'appelant est déjà membre. Quand ce join prend le dernier slot (`JoinResult.Started`), la réponse est écrite et vidée puis la notification « nouveau tour » est envoyée (`Notifier.TurnStarted`). `store.InvitationGameStore.Join` porte ces options (`JoinOptions{}` pour un join sans entrée). Les opérations propres au salon (`JoinPreview`, `SetSeedVote`, `SetArmsPreferences`, `SeedCandidateMap`) forment `store.LobbyStore`, que l'API découvre par assertion de type. |
| `GET` | `/api/games/{id}/join-preview?inviteCode=…` | Membre, ou porteur d'un code d'invitation actif de cette partie (sinon `403 invalid_invitation`) : `name`, `players`, `seated`, `incognito`, `started`, `member` et `seedCandidates` (`[{index, seed}]`, vide si la partie a démarré ou si la graine est imposée). De quoi préparer un nom et un vote avant de rejoindre ; rien d'autre de la partie. Porte aussi `rhythm` quand la partie en a un (jamais `turnDeadline` : le salon n'a pas d'échéance). |
| `GET` | `/api/games/{id}/map` | Renvoie le `map.json` commun, dont `territories[].id` est le trigramme. |
| `GET` | `/api/games/{id}/state` | Renvoie la projection privée du joueur connecté ; un hôte observateur reçoit la projection complète ; aucun `?player=` public. Avec `revision`, il porte `rhythm` et `turnDeadline` quand la partie a un rythme. |
| `GET` | `/api/games/{id}/supply?territory=ROS&special=…` | Calcule la ligne ou la zone de ravitaillement demandée, après les calamités de la saison (peste, famine, mauvais temps) et les cartes du brouillon `special` du joueur connecté (Beau temps, Bonne récolte ; la Révolte est ignorée pour ne pas révéler son tirage). La ligne détaille `terrainProduction`, `famineRations` et `bonusRations`. |
| `GET` | `/api/games/{id}/projection?special=…` | Même corps que `GET state`, dont les prévisions de revenu, de moulins et de ravitaillement tiennent compte des cartes bonus (Beau temps, Bonne récolte) du brouillon `special` du joueur connecté : une carte qui annule la calamité annoncée de sa région en retire l'effet. Un brouillon illisible ou une carte absente de la main sont ignorés. |
| `GET` | `/api/games/{id}/supply?territory=ROS&target=BOI` | Estime la route d'un transfert d'action vers `BOI`. |
| `POST` | `/api/games/{id}/orders` | Remplace les ordres du joueur courant (`chains`, `winter`, `special`) avec le statut `status` : `submitted` (défaut, scellement avec validation moteur) ou `draft` (esquisse enregistrée telle quelle, **sans validation moteur** ; seule la révision attendue est contrôlée). Une esquisse enregistrée sur des ordres scellés les descelle (« rompre le sceau » : renvoyer le même contenu avec `status: "draft"` et la `revision` attendue) ; sceller supprime l'esquisse. `status` autre que `draft`/`submitted`, ou `draft` avec `force` : `400 invalid_orders_status`. Réponse : `status` vaut `draft` (esquisse enregistrée), `pending` (scellé, tour ouvert) ou `resolved` ; `submitted` / `remaining` ne comptent que les ordres scellés. Hors hiver, `winter` doit rester vide (`winter_out_of_season`) : les ordres de carte du deck de nobles `R N` / `C N` / `D N` s'écrivent dans `special[].text`, avec les ordres de cartes spéciales, et s'appliquent au début du tour, avant les mouvements ; en hiver, `special` reste vide et `winter[].lines` porte la feuille entière. Seuls les ordres scellés sont lus par la résolution et comptent comme « a joué » ; le tour se résout automatiquement lorsque tous les joueurs attendus ont scellé : un joueur éliminé n'est jamais attendu et, en saison d'action, un joueur sans noble libre ou otage non plus. Un hôte observateur ne peut pas envoyer d'ordres. Le corps ne contient aucun identifiant joueur. Une esquisse ne verrouille pas le nom de maison (`nameLocked`) ; un scellement le verrouille (y compris celui d’un brouillon par la résolution de l’hôte) ; rompre le sceau au premier tour de la partie le déverrouille, plus tard le nom reste verrouillé. Les esquisses sont écartées à la résolution du tour. Une fois l'échéance du tour passée (`now >= turnDeadline`), toute écriture d'ordres (esquisse, scellement, rupture de sceau) est refusée en `409 resolution_engaged`, avant le contrôle de révision ; le client envoie toujours la `revision` qu'il connaît. Les réponses portent `rhythm` et le `turnDeadline` du tour où en est la partie après l'appel. |
| `POST` | `/api/games/{id}/orders/preview` | Résolution à blanc du brouillon du joueur courant, sans rien enregistrer : erreurs (syntaxe, adjacence, réception ; chacune porte sa `source` — `chain`, `winter` ou `special` —, son noble pour une chaîne et sa ligne dans le texte soumis), avertissements (`warnings`, même forme que les erreurs plus un `level` : `warning` pour un ordre qui ne s'exécutera pas comme écrit, `note` pour une situation peut-être voulue, comme un soutien à l'armée d'un autre joueur ; la soumission reste acceptée. Les lignes d'hiver que la simulation rejette y figurent aussi, avec la `source` `winter`, le `code` égal à la raison de rejet du moteur (que le client formule) et le niveau `error` (`warning` pour `insufficient_resources`). Les autres portent sur l'ordre courant des armées du joueur — chaînes soumises et chaînes en cours que la soumission laisse en place, sans ligne pour ces dernières — et ne lisent que l'état de début de tour et ses propres ordres, jamais la chaîne d'un autre joueur, sauf celle qu'émet un noble otage qu'il détient et qu'il peut lire), ordres parsés de chaque chaîne, issue simulée de chaque ligne d'hiver (`winter`), issue simulée de chaque ordre de carte de noble ou ligne mal formée des ordres spéciaux (`special`, hors hiver, avec la `source` `special` pour ses avertissements) et coût d'hiver (`winterCost` : `spent`, `given`, `available` et `conserved`, le stock du joueur à l'issue de l'hiver simulé, conservation comprise ; chaque ligne d'hiver payante porte aussi `debits`, les `{ territory, amount }` prélevés dans l'ordre de paiement, que la carte étiquette `-X (ligne)`). Le client l'appelle pendant la saisie et ne réimplémente aucune règle d'ordre. |
| `POST` | `/api/games/{id}/victory/simulate` | Simulation de victoire sur un état hypothétique, sans rien enregistrer. Corps : `actions`, liste ordonnée appliquée à une copie de l'état — `kill` (`noble`, avec en option `alsoKill` : second noble mort dans le même règlement, `garrison` : noble supposé en garnison sur la capitale des fiefs transmis à un héritier, ou `noGarrison: true` : personne ne garnit, l'un excluant l'autre), `marry` / `divorce` (`noble`, `other` ; `divorce` garde le mariage dans la lignée, marqué terminé), `claim` (`noble` héritier, `other` cible : prétention posée, honorée à la mort de la cible), `rank` (`fief`, capitale du fief : +1 rang comme un ordre `T R`, sans coût, sous réserve de la ligne de succession), `crown` (`noble` couronné, remplace le roi en place), `dethrone` (trône vacant, roi toujours en vie : hypothèse sans équivalent en jeu, puisque le mandat est viager et qu'un roi capturé garde la couronne), `conquer` (`noble` libre d'une autre maison, supposé avec une armée sur la capitale `fief` : conquête, ou restauration si sa maison est celle de l'exilé), `restore` (`fief` : la maison de l'exilé reprend la capitale), `renounce_title` (`noble`, `fief` : `T D`), `renounce_claim` (`noble` héritier : `T C`), `bastard` (`noble` reçoit la dignité de bâtard), `pope` (`noble`, évêque ou cardinal éligible, devient pape et remplace le pape en place), `found_fief` (`noble` titulaire d'un nouveau fief de rang `title`, baronnie par défaut, sur une capitale imaginaire `X1`, `X2`… : ni carte, ni taille, ni coût) et `recruit` (`owner` maison, `sex` `male` par défaut ou `female` : nouveau noble, dernier de sa ligne, codé `S1`, `S2`…). La tête active, le poids d'alliance et le score sont relus sur l'état projeté. Un décès retire le noble (mariage rompu, dignités perdues) et règle ses fiefs comme le moteur : héritier vivant d'une prétention (ou usurpateur de garnison), restauration de l'exilé à la mort de l'usurpateur, usurpateur officiel ou nouvel exilé à la mort de l'exilé, fief vacant sinon ou si les deux titulaires meurent ensemble. Les armées et les positions ne sont pas simulées. Réponse : `warnings` (actions appliquées bien que le jeu les refuserait, par exemple `pope_in_dungeon`), `current` et `projected` (par joueur : score, seuil et mode, statut `major`/`minor`/`failure`/`ongoing`, points manquants) et `state`, l'état projeté servi comme `state.json`, que la vue Lignée affiche telle quelle. Action impossible : `422`. |
| `POST` | `/api/games/{id}/combat/simulate` | Simulation de combats d'une saison, sans rien enregistrer (`specs/simulateur.md`). Corps : `chains` (`player`, `noble`, `text` : les chaînes du joueur et celles, saisies à la main, des autres maisons ; le noble de l'en-tête fixe la maison, aucune chaîne en cours des autres maisons n'est lue dans la partie), `special` (un texte de lignes de carte, sans maison : la maison de chaque ligne `P …` se déduit de l'armée sur l'origine de l'attaque visée, ou de la cible ou du commanditaire, et la carte d'une ligne jouable est ajoutée à la main de cette maison dans la copie expurgée, jamais lue dans une main cachée ; une carte injouable est une erreur `source: special` sur sa ligne, `card_rejected`), `hypotheses` (par armée, désignée par `territory` : `nobles` delta entier (+n amène n nobles libres de la maison de l'armée sur la case, −n en déplace n hors d'elle ; sans dire lesquels), `troops` delta de troupes — une armée créée sur une case vide demande `owner` —, `attackModifier` bonus ou malus plat sur la force de l'armée quand elle attaque, `supportModifier` sur la force qu'elle prête quand elle soutient ; ±99 au plus). Plafonds : 32 chaînes, 32 lignes spéciales, 32 hypothèses, 8 nobles en plus ou en moins par hypothèse, 4096 caractères par texte, corps de 128 Kio. `preview: true` arrête le calcul après l'analyse et la validation des ordres (aucune saison résolue) : la réponse garde `errors`, `warnings` et `chains`, avec `report` à `null` et `state` = l'état de départ avec les hypothèses appliquées (projeté pour le joueur, jamais résolu : la carte montre ainsi les hypothèses dès qu'elles sont posées), et reste `200` même si tous les ordres échouent ; le front l'appelle après 400 ms sans frappe, dans la classe `compute` (120 requêtes par minute et par client, `RATE_LIMIT_REQUESTS`) : l'anti-rebond et l'abandon de l'appel précédent la laissent loin du plafond, et un `429` laisse simplement l'aperçu précédent à l'écran. Le moteur résout la saison sur une copie de l'état expurgé pour le joueur (mains adverses et piles de pioche vides, dignités cachées neutralisées, chaînes en cours des autres maisons retirées) à laquelle les hypothèses sont appliquées, jamais stockée. Un ordre refusé (syntaxe, noble inconnu, adjacence, réception) ne s'exécute pas : la simulation continue avec les autres. Réponse : `errors` et `warnings` (mêmes champs, codes et niveaux que `orders/preview` ; l'avertissement `simulation_approximate` est toujours présent), `chains` (les lignes d'ordres qui s'analysent de chaque chaîne saisie qui s'est exécutée, de toutes les maisons, comme `chains` de `orders/preview` avec en plus `player`, la maison du noble ; lues du seul texte saisi, pour dessiner les intentions), `report` (le rapport de tour projeté pour le joueur, comme `ProjectReport`) et `state` (l'état résolu projeté, servi comme `state.json`). `422` si rien ne peut être résolu (`nothing_to_resolve`, `errors` détaille), si une hypothèse est impossible (`invalid_hypothesis`) ou hors saison de combat (hiver et tour de candidatures : `simulation_unavailable`) ; `403` pour un non-membre ; `409` si la partie est terminée. L'observateur y accède par `X-View-As` comme pour `orders/preview`. |
| `GET` | `/api/games/{id}/my-submission` | Renvoie les ordres enregistrés du joueur connecté pour le tour courant (chaînes, hiver, `special`) pour réhydrater les formulaires après refresh ou depuis un autre appareil : `{ "turn", "season", "status", "chains", "winter?", "special?" }` avec `status` = `pending` (rien d'enregistré, listes vides), `draft` (l'esquisse) ou `submitted` (les ordres scellés). Remplace l'ancien booléen `submitted`. Seul l'auteur lit le contenu de son esquisse. |
| `GET` | `/api/games/{id}/submitted-orders` | Renvoie les ordres déjà soumis du tour courant à l'hôte observateur uniquement, avec leur résolution à blanc (`preview`), afin d'afficher la couche d'intentions ; les joueurs ne peuvent pas lire les ordres des autres. |
| `POST` | `/api/games/{id}/messages` | Écrit un message de chat au nom de la maison du joueur connecté. Corps : `channel` (`"public"` ou l'identifiant de la maison destinataire), `body` (500 caractères au plus, comptés en runes) et, pour un texte long découpé par le client, `batchId`, `part`, `parts` (ensemble cohérent, 8 morceaux au plus). Le serveur renseigne la maison auteur, l'horodatage et le tour courant ; aucune donnée de compte n'est stockée. Réponse `201` : `id`, `channel` (`"public"` ou la clé de conversation, les deux identifiants de maison triés et joints par `_`), `authorHouseId`, `body`, `createdAt`, `turn` (`number`, `season`, `year`) et les champs de lot. `429 rate_limited` au-delà d'un message par seconde et par joueur ; `400` `empty_message`, `message_too_long`, `invalid_batch`, `invalid_channel`, `invalid_recipient` ; `403 no_house` pour l'observateur. Un joueur éliminé écrit toujours ; une maison éliminée n'est destinataire que d'une conversation déjà ouverte. Aucun effet sur les ordres ni sur l'état de la partie. `404 chat_disabled` en hotseat. |
| `POST` | `/api/games/{id}/messages/read` | Corps : `channel`. Avance le curseur de lecture du joueur sur ce canal (jamais en arrière) et renvoie `{channel, lastReadAt}`. |
| `POST` | `/api/games/{id}/messages/acknowledge` | Corps : `channel`. Acquitte le marqueur « non répondu » du canal sans répondre (`acknowledgedAt`, jamais en arrière) et renvoie `{channel, lastReadAt, acknowledgedAt}`. |
| `GET` | `/api/games/{id}/messages?channel=…&before=…&beforeId=…&limit=…` | Page de messages, du plus récent au plus ancien (50 par défaut, 100 au plus). Un joueur lit le salon public et ses propres conversations (`channel` = maison interlocutrice) ; l'observateur (qui ne joue aucune maison) lit aussi toute conversation par sa clé ; le créateur de la partie, s'il joue, n'a pas cet accès. Le curseur de la page suivante, `nextBefore` et `nextBeforeId`, se renvoie tel quel en `before` et `beforeId`. |
| `POST` | `/api/games/{id}/resolve` | Résolution forcée explicite : l'esquisse de chaque maison qui n'a pas scellé est d'abord scellée à sa place, avec la validation du scellement (`turn.SealDrafts`) ; seules les lignes valides de l'esquisse sont retenues (une chaîne invalide est écartée tout entière, une ligne invalide d'une feuille d'hiver ou `special` seule) ; une maison sans ligne valide joue avec des ordres vides, comme une maison En attente. Les ordres vides complètent les joueurs manquants. `submitted` de la réponse inclut les esquisses scellées par l'hôte. Comme `POST /api/games/{id}/orders` quand il résout le tour, la réponse est écrite et vidée (`Content-Length` explicite) avant l'envoi des emails de nouveau tour. |
| `GET` | `/api/games/{id}/discord-webhook` | Hôte seulement (le créateur, `403 not_creator` sinon). Renvoie le statut du webhook Discord de la partie : `configured`, `language` (`fr` ou `en`), `templates` (`newTurn`, `publicMessage` ; vide = modèle par défaut), `disabled`, `disabledReason` (`webhook_gone`) et `defaults` (modèles par défaut par langue). L'URL n'est jamais renvoyée. `404 discord_disabled` hors du mode online (hotseat, `ONLINE_DEV_MODE`). |
| `PUT` | `/api/games/{id}/discord-webhook` | Hôte seulement. Corps : `url` (facultative une fois le webhook configuré : absente, l'URL stockée est conservée ; une nouvelle URL réactive un webhook désactivé), `language` (`fr` par défaut, ou `en`), `templates`. Renvoie le statut. `400 invalid_webhook_url` (motif strict `https://discord.com/api/webhooks/{id}/{token}`, ou `discordapp.com`), `invalid_language`, `invalid_template` (avec `variable`, la variable inconnue), `template_too_long`, `invalid_discord_request` ; `409 webhook_not_configured` sans URL ni webhook stocké. |
| `DELETE` | `/api/games/{id}/discord-webhook` | Hôte seulement. Retire le webhook (sans erreur s'il n'y en a pas) et renvoie le statut. |
| `POST` | `/api/games/{id}/discord-webhook/test` | Hôte seulement. Envoie un message de test qui ne mentionne personne et renvoie le statut. Corps facultatif `{ url, language }` : le test part alors vers l'URL du formulaire, sans rien enregistrer ni modifier le webhook enregistré ; sans corps, il part vers le webhook enregistré, et un test réussi réactive un webhook désactivé. `400 invalid_webhook_url`, `409 webhook_not_configured`, `409 webhook_gone` (Discord a refusé le webhook ; il est désactivé s'il s'agit du webhook enregistré), `429 discord_rate_limited` (test déjà envoyé dans les 10 secondes, ou limite de Discord), `502 discord_unreachable`. |
| `POST` | `/api/games/{id}/discord-webhook/preview` | Hôte seulement. Corps : `event` (`newTurn` ou `publicMessage`), `language`, `template` (vide : le modèle par défaut). Renvoie `{content, length, mentionEveryone, mentionRoles}` : le message rendu avec des valeurs d'exemple. Ne lit ni n'envoie rien. `400 invalid_event`, `invalid_language`, `invalid_template`, `template_too_long`. `500 discord_unavailable` quand le webhook ne peut être lu ou enregistré (toutes les routes). |
| `GET` | `/api/games/{id}/reports` | Liste les rapports (`index` et `header`) du joueur connecté ; une seule lecture, celle du document de la partie, qui porte les en-têtes (`reportHeaders`). |
| `GET` | `/api/games/{id}/reports/{index}` | Renvoie un rapport filtré pour le joueur connecté, ou complet pour l'hôte observateur. Lit le document de la partie (contrôle de l'intervalle sur `reportHeaders`) et le seul document du rapport (celui du tour de l'en-tête d'index `index`) ; `404 report_not_found` hors de l'historique. |
| `GET` | `/api/games/{id}/chronicle` | Lecture seule, réservée aux membres (joueurs et observateur ; `403 not_member`, `404` partie inconnue), à tout moment. Renvoie la chronique de la partie, en codes et en nombres sans texte (le client les traduit) : `finished`, `players`, `turns[]` (un élément par rapport : `index`, `header`, et par maison `score`, `titles`, `territories`, `marriages` actifs, `troops`, `resources`, `nobles`, puis `alliances[]`), `highlights[]` typés (`marriage`, `marriage_dissolved`, `election`, `fief_conquered`, `calamity`, `execution`, `battle`, `death`, `elimination`, `fief_founded`, `hostage_captured`, `annexation`, `claim`, `bastard`, `dignity`, `troop_loss`, `prosperity`, `tax`), `stats[]` par maison et `awards[]` (vide tant que la partie n'est pas finie). Voir « Chronique de fin de partie ». |
| `GET` | `/api/rules?lang=fr` | Renvoie les règles publiques en Markdown. |

L'hôte observateur peut appeler les routes de jeu au nom d'une maison avec les
en-têtes `X-View-As: <maison>` et `X-View-As-Mode: read|write` (lecture par
défaut) : `withActor` substitue l'acteur de la maison, les écritures exigent
`write`, et les routes de salon, d'invitation, de résolution et de webhook
restent refusées (`403 view_as_unavailable`) ; `GET …/chronicle` est une route de lecture de cette liste. Voir « Vue observateur par
maison » dans [`online.md`](online.md).

### Salon d'attente, graine et noms (parties online)

Une partie en membership strict (online) n'a ni état, ni carte, ni graine, ni
vue joueur avant que son dernier slot soit pris ; le mode local (hotseat, slots
non stricts) construit tout à la création. `GameSnapshot.State == nil` marque
le salon (`started: false` dans les vues liste et détail ; `seated` compte les
slots pris ; `turn` vaut 0 et `scores` est absent). Dans le salon, `state`,
`map`, `supply`, `orders`, `resolve`, `my-submission`, `submitted-orders` et le
chat répondent `409 game_not_started`.

- **Phase.** `GameSnapshot.Phase` (`lobby` puis `started`) est le marqueur
  du cycle de vie ; en Firestore, `games/{id}.phase`. `Started()` / `InLobby()`
  s'appuient dessus, jamais sur la présence de l'état.
- **Données du salon.** Le créateur et chaque joueur peuvent préparer une
  entrée (`LobbyEntry` : nom de maison en attente, classement des graines). En
  mémoire elle est dans le jeu. En Firestore, les noms en attente sont sur le
  document de partie (`houseNames`, par uid : leur unicité se vérifie sans lire
  la collection du salon, et ils sont publics une fois la partie lancée) ; les
  classements vivent dans `games/{id}/lobby/{uid}`, collection fermée aux
  clients par les règles (le document de partie est lisible par tous les
  membres, un vote ne doit pas l'être). Les vues exposent `lobby` (`seedCandidates` `[{index, seed}]`,
  `seedRanking`, `houseName`, `armsPreferences`) au seul appelant, tant que le salon est ouvert.
- **Préférences d'armoiries.** `LobbyEntry.Arms` (`store.ArmsPreferences`) :
  pour les teintures et les pièces, un ordre du catalogue entier en trois
  zones : une liste classée (`tinctures`, `charges`, de toute longueur, du plus
  au moins souhaité), les valeurs non nommées (indifférentes : des listes vides
  veulent dire « tout m'est égal ») et une liste de dernier recours
  (`tincturesLast`, `chargesLast`) ; une valeur ne figure qu'une fois par axe,
  listes classée et de dernier recours confondues. Trois choix uniques s'y
  ajoutent :
  `chargeColor` (`or`, `argent` ou un id de teinture), `meuble` (un des
  vingt-deux ids ou `none`) et `meubleColor` (même domaine que `chargeColor`). Listes vides et
  choix vides (`""`) signifient « indifférent ». `charges` et `chargesLast` acceptent en plus
  `none` (« aucune pièce »), `meuble` accepte `none` (« aucun meuble », un vrai
  choix), `tinctures` aucun des deux. Même
  stockage que le classement des graines : en mémoire dans l'entrée du salon ;
  en Firestore dans `games/{id}/lobby/{uid}`, champ imbriqué `arms` (les sept
  valeurs de `store.ArmsPreferences`) à côté de `seedRanking` : le document est
  réécrit en entier à chaque modification, de sorte qu'une liste raccourcie ou
  retirée ne laisse rien derrière elle ; jamais sur le document de partie, donc sous la règle
  `lobby/{uid}` de `firestore.rules` (lecture et écriture fermées aux clients,
  aucun changement des règles). Nul ne voit les préférences des autres et
  aucune disponibilité n'est exposée : rien ne se décide avant le démarrage.
- **Candidates.** `store.SeedCandidates(gameID, n, assets)` : seeds lisibles `prenom-de-commune` (comme celui proposé par défaut à la création), tirés de `mapgen.NewRNG(gameID, "candidate-"+i)` dans les prénoms et communes des assets (`assetgen.ReadableSeed`), distincts entre eux.
  `n` = `seed_candidates` de `balance.yaml` (3 par défaut, 8 au plus).
  Une graine imposée à la création (`seed` non vide) supprime les candidates.
- **Confirmation du créateur.** Le créateur occupe un slot dès la création mais
  la partie attend sa confirmation (`GameSnapshot.AwaitingCreator`, champ
  `awaitingCreator` du document de partie, absent pour une partie créée en
  spectateur) : `PlanJoin` ne déclenche pas le démarrage tant qu'elle manque, et
  `POST /api/games/{id}/confirm` (`store.LobbyStore.ConfirmLobby`, réservé au
  créateur : `403 not_creator`, `409 game_started` ensuite, idempotent) la
  pose puis démarre la partie si tous les slots sont pris (même réponse et
  même notification que le join qui démarre). Le nom et le vote enregistrés
  par `house-name` et `seed-vote` sont ceux utilisés ; `lobby.awaitingCreator`
  de la vue détail l'indique à tous les membres.
- **Démarrage.** Quand le dernier slot est pris et que le créateur a confirmé, `store.PlanStart` (mémoire : sous le
  verrou de la partie ; Firestore : dans la transaction du join) : (1) résout la
  graine par un compte de Borda (rang r sur n : n−1−r points ; abstentions
  ignorées ; égalité départagée par `sha256(gameID|tiebreak|i)` ; aucun vote →
  candidate 0) ; (2) dans une partie incognito, répartit les membres sur les
  slots par un mélange dérivé de la graine (`SeatIncognitoPlayers`, indépendant
  de l'ordre d'arrivée) ; sinon chacun garde son slot ; (3) nomme les maisons ;
  (4) attribue les armoiries (`store.ResolveArms`, voir ci-dessous) ;
  (5) génère la carte et l'état. Firestore écrit alors, dans cette même
  transaction, le document de partie (`phase: started`, `houseNames` retiré), le document canonique, la
  carte, les vues joueur et la vue observateur : rien de tout cela n'existe avant.
- **Armoiries.** `store.ResolveArms(gameID, houses, prefs)` est déterministe et
  ne dépend ni de l'ordre d'arrivée ni de l'ordre des slots (identifiants de
  slot, après le tirage incognito). Teintures et pièces (`none` en pièce est
  une valeur unique comme les autres) forment chacune, indépendamment, un
  appariement stable par acceptation différée, les maisons proposant
  (`stableMatch`). Liste de la maison, sur tout le catalogue : valeurs classées
  dans l'ordre, puis non nommées (classe 1), puis dernier recours (classe 2),
  ces deux zones dans l'ordre de `sha256(gameID|arms|axe|maison|valeur)` (l'axe
  vaut `tincture` ou `charge`), puis, pour les pièces, `none` s'il n'est pas
  nommé (classe 3). Préférence de la valeur sur les maisons : classe (classée
  = 0, indifférente = 1, dernier recours = 2, `none` non nommé = 3), puis,
  pour les maisons qui l'ont classée, la position dans leur liste, puis
  `sha256(gameID|arms|axe|match|maison|valeur)`. Le résultat est stable,
  optimal pour les maisons, sans dépendance à un ordre des maisons ; douze
  maisons au plus : toutes sont servies. Le meuble ne se dispute pas :
  choisi, il est donné tel quel (`none` donne un écu sans meuble) et plusieurs
  maisons peuvent le partager ; indifférent, il est tiré parmi les vingt-deux
  meubles, jamais `none` (un écu sans meuble est un choix explicite), par le
  premier de `sha256(gameID|arms|meuble|maison|valeur)`.
  `chargeColor` et `meubleColor` choisis sont donnés tels quels (partageables,
  indépendants l'un de l'autre), sauf s'ils égalent le
  champ résolu de la maison, s'il égale le métal déduit (rien n'est alors
  publié) ou s'il n'y a pas de pièce (resp. de meuble) : la pièce (le meuble) prend alors `metal`
  (`engine.PlayerArms`). Le métal est déduit du champ (`engine.MetalFor`). `PlanStart` passe le
  résultat à `engine.PlayerInit.Arms` (jamais lu depuis le JSON) ; la couleur en
  découle. Une partie hotseat garde `engine.SeatArms`. `PlayerSlot` n'a pas de
  couleur : `PlayerSlotView.color` (détail de la partie) la lit dans l'état et
  reste vide dans le salon.
- **Nom de maison et nom de compte.** Deux notions distinctes. `PlayerSlot.Name`
  (et `players[].name` de l'état) est le **nom de maison** : celui du lobby si le
  membre en a saisi un, sinon le nom du profil (partie non incognito), sinon le
  nom du slot donné à la création, sinon le provisoire `P1`… ; un nom déjà pris
  est ignoré. `PlayerSlot.AccountName` (`playerDocument.accountName`,
  `PlayerSlotView.accountName`) est le **nom affiché du compte**, enregistré au
  démarrage hors partie incognito uniquement : jamais écrit, ni dans le jeu ni dans
  le document Firestore lisible par les membres, d'une partie incognito.
  `PUT /api/auth/me` ne met à jour que `AccountName` (parties non incognito) et ne
  renomme jamais une maison. `AccountName` vide signifie « compte masqué » : les
  consommateurs (propagation du profil) n'ont pas à tester le mode incognito.
  `NameLocked` reste un champ stocké : il survit à la résolution des tours, alors
  que les ordres soumis sont effacés à chaque résolution.

Les erreurs utilisent au minimum la forme `{ "error": "code", "message":
"..." }`. Les erreurs de validation peuvent ajouter `details` sans changer les
champs de base. Les statuts structurants sont `400` pour une requête invalide,
`401` pour un token absent ou invalide, `403` pour un joueur non membre,
`404` pour une partie ou une ressource inconnue et `409` pour un conflit de
partie, de slot ou d'état.

### Statut des ordres (`pending` / `draft` / `submitted`)

Le statut d'une maison pour le tour courant (`store.OrdersStatus`) vaut
`pending` (« En attente »), `draft` (« Esquissé ») ou `submitted` (« Scellé »).
Contrat HTTP :

- requête `POST /orders` : champ facultatif `status` (`"draft"` | `"submitted"`,
  `submitted` si absent), à côté de `chains`, `winter`, `special`, `force`,
  `revision` ;
- réponse `POST /orders` / `POST /resolve` : `status` = `"draft"` |
  `"pending"` | `"resolved"` ; `submitted`, `remaining` (joueurs scellés /
  attendus), `revision`, `state`, `report?` ;
- `GET /my-submission` : `status` = `"pending"` | `"draft"` | `"submitted"`
  (plus de booléen `submitted`) ;
- projection publique (`GET /api/games/{id}`, `players[]`, `POST /join`…) :
  chaque slot porte `ordersStatus` (`pending` | `draft` | `submitted`), visible
  de tous les participants sans le contenu des esquisses, et conserve
  `submitted` (booléen, vrai seulement pour des ordres scellés) ;
- `GET /submitted-orders` (observateur) ne liste que des ordres scellés.

Stockage : en mémoire, `memoryGame.drafts` à côté de `submissions` (une maison
est dans l'un ou l'autre) ; `GameSnapshot.Submissions` ne contient que les ordres
scellés et `GameSnapshot.Drafted` (sans contenu) les maisons esquissées. En
Firestore, le document `games/{id}/turns/{turn}/submissions/{uid}` porte un
champ `status` (`draft` ; absent = scellé, documents antérieurs) ; le document
de partie ajoute `draftUids` (statut public, sans contenu) à `submittedUids`
(ordres scellés seulement, comme celui du document canonique). La révision est
incrémentée à chaque esquisse et à chaque descellement. Les esquisses sont
supprimées avec les autres documents du tour à la résolution.

Une soumission en attente renvoie `status: "pending"` avec `submitted` et
`remaining`. La dernière soumission renvoie `status: "resolved"` et le rapport
du tour. `POST /resolve` est l'action explicite qui permet à l'hôte de débloquer
une partie ; un rythme (section suivante) la débloque seul à l'échéance.

### Rythme et échéance des tours

Une partie peut avoir un rythme (`internal/rhythm`, module pur : toutes les
heures lui sont injectées). Absent, la partie se résout comme sans échéance.

- Requête `POST /api/games`, champ facultatif `rhythm` :
  - quotidien : `{"mode":"daily","everyDays":1..7,"timeOfDay":"HH:MM","timezone":"Europe/Paris"}`
    (fuseau IANA du créateur) ;
  - glissant : `{"mode":"sliding","maxHours":1..720}`.
  Un champ de l'autre mode, une valeur hors bornes ou un fuseau inconnu :
  `400 invalid_rhythm`.
- Réponses : la liste des parties, le détail, la création, `join`,
  `GET /state` et les réponses de `POST /orders` et `POST /resolve` portent
  `rhythm` et `turnDeadline` (RFC 3339, UTC) quand ils existent ;
  `join-preview` ne porte que `rhythm`. Après une résolution, `turnDeadline` est
  celui du nouveau tour. Il est absent sans rythme, tant que le salon est
  ouvert et une fois la partie terminée.
- Calcul (`rhythm.Next`) : en mode glissant, début du tour plus `maxHours`
  (secondes entières). En mode quotidien, la première occurrence strictement
  postérieure au début du tour parmi les créneaux ancrés sur le jour civil du
  début de la partie (dans le fuseau du rythme) puis tous les `everyDays` jours ;
  avec `Skip`, le créneau suivant. `Skip` vaut vrai pour le premier tour et
  quand le tour précédent a été résolu avant son échéance
  (`rhythm.ShouldSkip`) ; le début de la partie est la fermeture du salon (la
  création pour une partie hotseat). Le client n'en recalcule jamais rien : il
  affiche `turnDeadline`.
- Firestore : le document `games/{id}` porte `rhythm` (map) et `deadlineAt`
  (timestamp, UTC) — le front les écoute avec le reste du résumé public —, ainsi
  que `startedAt`, l'ancre des créneaux quotidiens. `deadlineAt` est absent sans
  rythme, en salon et une fois la partie terminée, ce qui l'exclut de la requête
  des tours échus (`deadlineAt <= now`). `GameSnapshot.Rhythm` et
  `GameSnapshot.TurnDeadline` portent les mêmes données pour les deux stores.
- Résolution à l'échéance : `store.DueResolver.ResolveDue(ctx, now)`, optionnel,
  résout sans acteur chaque partie dont l'échéance est atteinte, par le chemin
  de la résolution forcée de l'hôte (`turn.SealDrafts` : esquisses scellées avec
  leurs seules lignes valides, maisons En attente à vide). Idempotent et sûr
  entre instances : la transaction relit l'échéance et la révision, et une
  partie déjà résolue entre-temps est sautée sans erreur. Chaque tour résolu
  ainsi (`SubmitResult.Auto`) notifie le nouveau tour comme une résolution
  ordinaire. Quand toutes les maisons attendues scellent avant l'échéance, le
  tour est résolu aussitôt, comme sans rythme. La résolution forcée de l'hôte
  (`POST /resolve`) reste possible à tout moment, quel que soit le rythme.
- Balayage (`api.DueSweeper`) : une passe au démarrage du processus, une toutes
  les 30 s tant qu'il vit (`GamesHandler.RunSweeper`), et une passe au plus
  toutes les 30 s déclenchée par une requête `GET` entrante sur une partie
  (jamais par une écriture : un ordre envoyé juste après l'échéance doit être
  refusé, pas atterrir dans le tour suivant). Le serveur n'émet aucune requête
  vers lui-même, pour que Cloud Run puisse redescendre à zéro instance.
  Limite assumée : sans instance en cours d'exécution et sans visiteur, un tour
  échu n'est résolu qu'au prochain démarrage d'instance.
- Contrôle d'écriture : `ErrResolutionEngaged` (`409 resolution_engaged`) dès
  que `now >= turnDeadline`, pour tout `POST /orders`, avant le contrôle de
  révision et du bail de résolution.
- Front : la page de partie affiche l'échéance en date locale absolue avec un
  compte à rebours (horloge locale, aucune requête), et une fois l'échéance
  passée (ou après un `resolution_engaged`) « résolution automatique engagée »,
  les boutons d'enregistrement, de scellement et de rupture de sceau désactivés.
  Elle relit alors la partie par un nombre borné de requêtes de plus en plus
  espacées (1,5 s à 30 s, avec aléa) jusqu'à ce que le tour change ; le
  listener Firestore apporte le résultat sans attendre.

Le front peut écouter directement les projections Firestore suivantes avec le
SDK Firebase Web : `games/{id}` pour le résumé public, `games/{id}/views/{uid}`
pour l'état privé d'un joueur et `games/{id}/observer/{uid}` pour l'état complet
d'un hôte qui ne joue pas. Le document observateur ne contient qu'un pointeur
vers le dernier rapport ; le rapport complet reste servi par REST. Les règles
refusent les documents canoniques, les soumissions, les rapports non filtrés et
les écritures clientes.

Le chat ajoute à ces projections, sous `games/{id}/`, des documents écrits par
le seul backend et lus par `onSnapshot` :

| Document | Forme |
|---|---|
| `chat_public/{messageId}` | `authorHouseId`, `body`, `createdAt`, `turn` (`number`, `season`, `year`) et, pour un texte découpé, `batchId`, `part`, `parts` |
| `chat_private/{clé}/messages/{messageId}` | mêmes champs, plus `participantUids` (les deux joueurs de la conversation) ; la clé est les deux identifiants de maison triés et joints par `_` |
| `chat_reads/{uid}` | `channels.{canal}.lastReadAt`, `acknowledged.{canal}`, lisible par son propriétaire |
| `chat_state/{uid}` | horodatage du dernier message, pour la limite de débit ; inaccessible au client |

Limites : un message compte 500 caractères au plus (runes), un joueur écrit au
plus un message par seconde (`429 rate_limited`, en-tête `Retry-After`), un
texte long compte 8 morceaux au plus et la lecture REST d'un canal rend 50
messages par page par défaut (100 au plus). Les règles Firestore interdisent
toute écriture cliente ; les conversations privées ne sont lisibles que par
leurs deux participants et par l'observateur.
Ces projections étant le contrat lu par le front, l'état projeté et les
rapports ne contiennent jamais de tableau directement imbriqué dans un tableau,
que Firestore refuse : une paire s'écrit en objet, par exemple les frontières
d'un site de fief `winterAids.fiefSites[].edges` en `{ "from": "AAA", "to":
"BBB" }` avec `from` < `to`. L'encodeur du store rejette un tel tableau avant
l'écriture. Seule la carte, stockée en chaîne JSON (`mapJson`) dans le document
canonique, garde ses polygones en tableaux de points.
Les listeners remplacent le polling régulier ; les routes REST restent la
source des commandes, des rapports et le fallback d'initialisation ou de
reconnexion. Seule exception : si le listener de la liste « Vos parties »
échoue, la page interroge `GET /api/games` toutes les 30 secondes tant
qu'elle est visible et affiche une notice d'information discrète. Un hôte
observateur est aussi ajouté à `memberUids` pour pouvoir écouter le résumé
public et le document observateur, mais il n'est jamais compté parmi les deux
à huit joueurs.

## 6. Moteur et résolution

Les modèles métier sont dans `internal/models`. Ils valident notamment :

- l'unicité des joueurs, territoires, trigrammes, armées, nobles et
  infrastructures ;
- la symétrie du graphe et l'existence des références ;
- une seule armée et une seule infrastructure par territoire ;
- la cohérence entre les index de `GameState` et les entités ;
- la saison calculée à partir du tour absolu ;
- que la capitale d'un joueur, lorsqu'elle est désignée, porte bien un
  château et ne se trouve pas dans le fief d'un autre joueur ; en revanche,
  `Validate` n'exige **pas** qu'un territoire hors fief et hors capitale porte
  une armée : le contrôle est dérivé (voir ci-dessous), jamais stocké ni
  imposé au chargement d'une partie existante ;
- pour chaque fief : un identifiant unique, un titre cohérent avec la taille
  du groupe (`FiefTitleForSize`), une capitale en tête du groupe, aucun
  territoire partagé avec un autre fief, un propriétaire connu (qui contrôle
  **tous** les membres du groupe par construction : le contrôle est transitif
  dans un fief, voir [titres.md](titres.md)), et un titulaire
  optionnel qui appartient à ce même propriétaire. Un château sur la capitale
  n'est **pas** exigé structurellement : sa perte dissout le fief immédiatement
  côté moteur plutôt que de laisser un état transitoire invalide.

`ResolveTurn` choisit la résolution d'action ou d'hiver selon la saison, avance
le calendrier et renvoie un `TurnReport`. La soumission `special` est indépendante
des chaînes de nobles et des investissements d'hiver. Les ordres de cartes sont
validés et consommés avant les phases militaires ; leurs effets sont agrégés par
région avant l'énumération des intentions. `Resolve` enchaîne ensuite les
intentions, les soutiens, les combats, les déplacements, les retraites, les
manœuvres (appliquées après les retraites), les transferts de ressources et la progression des
chaînes, met à jour le contrôle territorial, puis résout le ravitaillement de
fin de tour (rente seigneuriale, revenu d'occupation, production des villages et des moulins, rations, famine) sur les positions et
le contrôle ainsi obtenus, territoires tout juste capturés compris
([#208](https://github.com/fogfactory/crown-and-borough/issues/208)). Une
armée en déficit à cette étape est marquée affamée : elle se défend à une force plafonnée à sa valeur ravitaillée moins un,
sans bonus de noble, et ne peut ni attaquer, ni soutenir, ni émettre de transfert pendant
tout le tour suivant, jusqu'à sa prochaine évaluation (voir
[`ravitaillement.md`](ravitaillement.md)). Le rapport contient des sections
typées pour les joueurs, ordres, combats, mouvements, ravitaillement, famine,
nobles, rumeurs publiques et investissements d'hiver.
La constitution et l'attribution d'un fief (`T F`/`T A`), ainsi que
l'attribution par défaut d'un fief encore vacant en fin d'hiver, apparaissent
parmi les investissements d'hiver ; une section `fiefs` dédiée couvre la
conquête, la vacance, la dissolution et l'occupation d'un membre non-capitale
d'un fief, y compris hors hiver (voir [titres.md](titres.md)). Le moteur ne
dépend ni du HTTP ni du rendu front.

Le contrôle territorial n'est pas stocké : `TerritoryState` ne porte aucun
propriétaire. Il est dérivé à la demande, tel que défini par
[titres.md](titres.md#contrôle-et-occupation) : le propriétaire du fief dont le
territoire est membre, sinon le joueur dont la capitale s'y trouve, sinon le
propriétaire de l'armée stationnée. Une armée neutre (révolte) occupe sans
jamais contrôler. Le contrôle hors fief et hors capitale est donc **éphémère**
par construction : il ne survit qu'à la présence continue d'une armée du
contrôleur
([#215](https://github.com/fogfactory/crown-and-borough/issues/215)). Le champ
`owner` de `state.json` est un contrat public : la projection
(`internal/api`) le calcule au vol avec `GameState.TerritoryController`, comme
les scores et les rapports (`GameState.TerritoryControllers`).

Le lien commanditaire ↔ victime d'un assassinat est une donnée privée de
`state.json` : `nobles[].commissioned` et `deceased[].commissioner` /
`deceased[].commissioned` ne sont renseignés que pour les joueurs qui le
connaissent (auteur, enquêteurs ; spectateur : tous ; le propriétaire de la victime ne le connaît pas d'office),
calculés par la projection à partir de `RemovedNoble.Commissioner` / `Author` et
du registre `GameState.Inquiries` (voir `specs/ordres-speciaux.md` § Assassinat).

Dans une résolution, le moteur lit le contrôle à deux moments, qui ne sont pas
interchangeables puisque les armées bougent et que les fiefs peuvent se
dissoudre pendant le tour : `controllerAtStart` est l'instantané du contrôle
laissé par la résolution précédente, figé à la création du contexte, lu par
tout ce qui précède la passe de contrôle de la phase 5 (intentions, combats,
mouvements, retraites, crédit de pillage) et par tout l'hiver ; `controllerNow`
dérive le contrôle des fiefs, capitales et armées courants, et sert au
ravitaillement de fin de tour. La passe de contrôle de la phase 5 part du
contrôle initial, en déduit les prises de contrôle (capitale désignée effacée,
fief transféré) et publie un `control_changed` de raison `abandoned` pour
chaque territoire à infrastructure qui n'a plus de contrôleur à la fin du
tour ou de l'hiver.

La réception des chaînes est immédiate et atomique. La validation est en une
seule couche : `orders.ValidateChain` porte toutes les règles statiques
(forme, références, adjacence, affectations de nobles…)
et `ResolveTurn` refuse la soumission sur la moindre de ces erreurs, avec sa
ligne source. `AssignChain` ne vérifie plus que les conditions de réception
(noble apte, armée présente et possédée), et l'exécution que les conditions
du monde (position, infrastructure, contrôle, route, nobles présents).
`Resolve` revérifie en préalable que les chaînes stockées passent la
validation statique, et refuse un état qui ne la passe pas.

Plusieurs chaînes ciblant la même armée au même tour constituent une réception
concurrente : elles sont toutes rejetées avant la résolution et aucune nouvelle
chaîne n'est attachée à cette armée. Une chaîne déjà portée reste inchangée.

L'adjudication des attaques (`adjudicator.go`) est un graphe de décisions
booléennes : une attaque atteint sa destination, une armée restée en place est
délogée. Chaque décision est une fonction pure des autres ; l'équation de
mouvement et les forces (attaque, maintien, défense, prévention) suivent
« The Math of Adjudication » de Lucas Kruijswijk, référence des Diplomacy
Adjudicator Test Cases, avec les forces de Crown & Borough (§5 du GDD). Une
manœuvre `M` n'entre pas dans ce graphe : elle est planifiée hors du graphe et
appliquée après les retraites. Le graphe statique des dépendances est
découpé en composantes fortement connexes (Tarjan), résolues dans l'ordre
topologique. Un cycle est résolu par recherche en profondeur : chaque ordre,
dans un ordre fixe, réussit dès qu'une résolution cohérente le permet, ce qui
généralise le mouvement circulaire de Diplomacy. Un cycle sans résolution
cohérente ne devrait donc plus survenir, la règle ci-dessus ayant retiré
toute dépendance d'origine ; le statu quo des attaques (`statusQuo`) reste
néanmoins en place comme filet de sécurité bon marché, au cas où un cas
échapperait à la règle. La résolution termine toujours, sans plafond
d'itérations.

Le corpus `internal/engine/testdata/adjudication_corpus.golden` fige le
résultat complet de deux tours consécutifs sur 10 000 plateaux aléatoires ;
les graines où l'adjudicateur actuel diffère volontairement de l'ancien point
fixe itératif sont listées avec leur motif dans
`adjudication_corpus.divergences`.

Les ordres exécutables du moteur sont séparés des DTO parsés et persistés. Les
ordres de cartes sont construits par un registre `CardDefinition` indexé par
`CardKind`. Leur `Apply` consomme la première carte correspondante dans la main,
puis enregistre une intention ; l’agrégation des intentions intervient ensuite
pour préserver la simultanéité.

## 7. Format des ordres

Une chaîne est composée du code du noble émetteur puis d'une ligne par ordre.
Les lignes entre parenthèses sont en boucle ; les autres sont uniques. Les
positions de l'armée sont explicites.

```text
JEA
BRI A ATL
BRI S ATL - NOR
(BRI S ATL)
(ATL A NOR)
BRI M BRI+
BRI M ROS+
P BRI
BRI M ATL/2 NOR+
```

Les ordres d'hiver v1 comprennent `A N`, `R N CCC XXX [EON]` (jouer la carte de noble `CCC` de la main pour recruter sur `XXX` ; `EON` joue aussi la carte D'Éon, champ `eon` de l'ordre, et émet un événement privé `eon_identity` révélant la dame à son propriétaire, `secretCode`/`secretName`), `C N HHH CCC` (consomme une carte de prétention `CLM` ; prétention de l'héritier `HHH` sur `CCC`, type `claim`, événement `claim`, état `claims`, tour de pose `placedTurn` des nobles), `D N NNN CCC` (jouer la carte de dignité `CCC` sur le noble `NNN`), `D S NNN CAL`, `D E NNN CAL` et `D A NNN CAL` (rituels de la Sorcière, de l'Enchanteresse et de l'Astrologue, validés à la soumission : `ritual_duplicate_noble`), `R T`, `C M`, `C C`, `C D`, `E C`,
`O N`, `P N`, `H N`, `G XXX YYY N`, `T F NNN XXX YYY ZZZ …` (constituer un
fief) et `T A NNN XXX` (attribuer un fief vacant), `M N XXX YYY` (marier deux nobles de
deux joueurs, ordre symétrique), les ordres religieux de [religieux.md](religieux.md) (`K E NNN BBB` / `K P NNN` candidature, `V E NNN BBB` / `V P NNN` vote, `X E NNN` excommunication, `X L NNN` levée, `J HHH NNN` procès à deux cardinaux, `Q HHH NNN` enquête ; le premier ordre valide d'un joueur est retenu par élection).
Une soumission `special` séparée contient les ordres jouables du deck, `P KIND TER`,
ainsi que les défausses (`D C KIND` pour une carte bonus, `D C CCC` pour une carte
de noble ou de dignité, type `discard_noble_card`, événement public
`noble_discard` sans nom de carte) et la pioche de nobles `T N`, aux tours
de printemps, d'été et d'automne. La pioche d'événements est automatique : après
les défausses et les cartes jouées, chaque joueur pioche
`special_orders.draw_orders_limit` cartes au plus, moins une s'il a pioché une
carte de noble (`T N`) ce tour, sans dépasser les places libres de la main
partagée (`hand_limit` moins les cartes d'ordres spéciaux, de noble et de dignité
détenues) ; il n'existe pas d'ordre de pioche d'événements. `T N` est rejeté
(`hand_limit_reached`) quand la main partagée est pleine. L'ordre `G KIND Pn` (don de carte, jeton d'ambassade, `embassyTokens` public par joueur dans l'état) est décrit dans [ordres-speciaux.md](ordres-speciaux.md#dons-de-cartes-et-jetons-dambassade). Il n'y a aucun tirage
en hiver. Aucun de ces ordres n'exige de noble et ils ne sont jamais intégrés à la
grammaire des chaînes de nobles. Les infrastructures absentes du modèle v1 ne
possèdent ni symbole de parser ni coût dans `balance.yaml`.

Le deck de nobles est une donnée persistée de l'état de partie, `nobleDeck`
(`cards`, `drawPile`, `discard`, `hands` par joueur, `played`, `reserve`,
`reshuffles`, `namePool`), absente de la vue `state.json` hors `nobleHand`, `nobleDeckSize`
et `nobleDiscardSize` ci-dessus. Il est généré à la
création de la partie à partir de la seed, une fois les nobles de départ
tirés : `joueurs × (noble_limit_max + 1)` cartes de noble, réduit pour que chacune
reçoive un nom libre de `prenoms.csv`, réparties à parts égales entre les
sexes, plus `2 × joueurs` cartes de bâtard (code `BAS`), et une carte de noble
homme de plus mise de côté dans `reserve`, jamais distribuée : le Chevalier
d'Éon y prend l'identité masculine de la dame recrutée avec lui. Une carte jouée passe dans `played`, liée au noble sur lequel elle
agit (`{card, noble}`), tant que celui-ci vit. À la mort du noble, sa carte de
noble sort de `cards` et une nouvelle carte de noble du même sexe, prise dans
`namePool` (les prénoms que ni une carte, ni un noble, ni un noble mort
n'utilisent), rejoint `discard` ; une carte de dignité y retourne, de même que
lorsqu'un effet retire la dignité (helper unique `removeDignity`). Quand la
pioche est vide, `discard` est mélangé dans `drawPile` avec une graine dérivée
de la seed de partie et du compteur `reshuffles`, qu'il incrémente. Les dignités d'un noble sont persistées dans son
champ `dignities`, et leurs effets déclarés dans une seule table du modèle
(`models.dignityEffects`, interrogée par le plafond de nobles, la ligne de
succession, l'éligibilité aux titres, la capture et le ciblage `is_bastard`).

## 8. Assets et balance

Les assets sont chargés au démarrage et validés avant de créer la session :

- `communes.csv` fournit les noms, codes et affinités de terrain ;
- `prenoms.csv` fournit les noms, codes et sexes (`male` ou `female`) de nobles ; les nobles de départ et les cartes de noble du deck de nobles y puisent, et le noble recruté hérite du nom, du trigramme et du sexe de sa carte ;
- `balance.yaml` fournit les coûts, productions, portées, rations, bonus de
  défense, bonus de commandement noble, valeurs de départ et paramètres du
  deck d’ordres spéciaux utilisés par le moteur.

Les paramètres numériques ne doivent pas être recopiés dans les handlers ou
le front. Le moteur reçoit une `assetgen.Balance` déjà chargée.

## 9. Évolutions d'infrastructure

Les fonctionnalités suivies par l'issue online sont livrées : identifiant
territorial fondé sur le trigramme, filtre serveur des vues par joueur,
plusieurs parties avec Firebase Authentication et invitations, persistance
Firestore avec projections publiques et privées, bundle frontend servi par le
serveur et déploiement public.

Un brouillard de guerre général pourra éventuellement réintroduire des
infrastructures de vision dédiées. Cela constituera une extension de règles et
un contrat de vue distinct, pas une modification silencieuse du cœur v1.

## 10. MVP online

Le déploiement online gère plusieurs parties de deux à douze joueurs.
L'identifiant de partie est conservé dans les routes `/api/games/{id}` et la
liste est filtrée par membership.

Le serveur porte l'identité du joueur à partir d'un ID token Firebase porté en
Bearer. Le paramètre `player` peut exister dans un mode de test local, mais il
n'est jamais utilisé par l'API publique authentifiée.

La projection serveur conserve les informations dynamiques publiques mais
filtre les chaînes et les combats selon le joueur. La connaissance des chaînes
et les audiences des rapports sont des métadonnées de serveur, indépendantes du
rendu React et persistées avec la partie.

Le moteur classe lui-même ce que chaque armée a fait (`movements` du rapport :
conquête d'un territoire contesté, déplacement que personne ne disputait,
échec) ; la projection serveur le range par joueur : entrée exacte (armée,
propriétaire, origine si la chaîne est connue) ou simple issue générale d'un
combat contesté. Une attaque sur un territoire vide n'est pas un combat et un
déplacement dont l'ordre est inconnu n'apparaît pas. Le front ne fait que
l'afficher.

Firestore Native mode est la frontière de persistance. Les documents de résumé
public, de vue privée et de rapports filtrés sont séparés des documents
canoniques réservés au backend. Les règles Firestore refusent au navigateur
l'état moteur, les soumissions brutes, les rapports non filtrés et toute
écriture directe.

La mutation d'une partie vérifie la révision dans une transaction. La résolution
utilise une revendication avec lease et un commit conditionnel ; le moteur pur
peut être rejoué sans effet externe. Cette garantie reste valable si Cloud Run
est configuré plus tard avec plusieurs instances.

Firebase Authentication gère l'identité et la session client par lien email.
Le profil `players/{uid}` et les memberships survivent aux redémarrages, mais
les ID tokens ne sont pas copiés dans Firestore. Le frontend utilise
`onSnapshot` uniquement sur `games/{id}`, `games/{id}/views/{uid}` et, pour un
hôte observateur, `games/{id}/observer/{uid}` après authentification ; les
commandes passent par l'API Go.

Cloud Run est la cible unique du MVP, avec `min-instances=0` et une limite
initiale d'instances pour maîtriser le coût. Aucun volume GCS FUSE, Persistent
Disk ou workflow Compute Engine de repli n'est requis. Le free-tier GCP reste
un objectif de coût et non une garantie.
