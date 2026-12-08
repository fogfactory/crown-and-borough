# Frontières infranchissables : variantes tactiques

**Issue :** [#923](https://github.com/fogfactory/crown-and-borough/issues/923)
(cible `develop` : changement cassant pour les parties en cours).

**Statut :** proposition. Ce fichier compare à l'état actuel ; la comparaison
disparaît à l'implémentation, seule la règle finale passe dans `gdd.md` et les
règles joueurs (FR/EN).

## Principe

Aujourd'hui une frontière infranchissable n'est qu'un dessin : elle interdit
tout, quelle que soit sa variante visuelle. Chaque variante reçoit un effet
tactique propre.

Les ordres sont emboîtés, du plus facile au plus exigeant :

- la **manœuvre** n'implique rien ;
- le **soutien** est une projection de force : il suppose de pouvoir manœuvrer
  à travers la frontière ;
- l'**attaque** est un déplacement avec force : elle suppose le soutien et la
  manœuvre.

Une frontière qui autorise l'attaque est une frontière franchissable
ordinaire. Il reste donc trois niveaux de frontière infranchissable.

## Variantes

Les noms de variante désignent des frontières, pas des terrains : une frontière
« montagnes » ne sépare pas forcément deux territoires de terrain montagne.

| Variante | Manœuvre | Soutien | Attaque | Sens diégétique |
|---|---|---|---|---|
| Montagnes | non | non | non | Une chaîne sans col praticable : un mur. |
| Lac | oui | non | non | On longe ou on contourne les rives par des passes, en colonne légère. On ne projette pas de force au travers de l'eau et on n'y livre pas bataille. |
| Marais | oui | oui | non | Le terrain est ouvert : on voit, on tire et on couvre à travers les roseaux. On n'y donne pas l'assaut dans la vase. |

## Attribution de la variante

Le générateur de carte choisit la variante de chaque frontière restrictive et
la publie comme étiquette `kind` (`marsh`, `lake` ou `mountains` ; `none` pour
une frontière franchissable). Le moteur et le front lisent l'étiquette sans la
recalculer.

Le choix est pondéré par les terrains séparés : la variante qu'ils suggèrent
l'emporte, les autres restent possibles.

| Terrains séparés | Variante suggérée |
|---|---|
| l'un est un marécage | marais |
| sinon, l'un est une montagne | montagnes |
| sinon | lac |

La variante suggérée est tirée avec le poids 0,6 (marais et montagnes) ou 0,5
(lac, suggéré moins fermement) ; les autres avec les poids 0,35 pour un marais,
0,15 pour un lac et 0,05 pour des montagnes, normalisés à leur somme. Si la variante tirée casserait la carte (voir « Génération de
carte »), le générateur essaie les autres, de la moins restrictive à la plus
restrictive. Le lac remplace l'escarpement comme variante par défaut ;
l'escarpement disparaît.

## Contacts par un point

Deux territoires qui se touchent seulement par un sommet, sans arête commune
(voir `cartographie.md`), sont reliés par un **contact** étiqueté par le
générateur, comme une frontière :

- **lac** : une armée peut manœuvrer de l'un à l'autre à travers le sommet
  (`M` seulement). C'est un raccourci voulu. Aucune autre règle ne le traverse ;
- **montagnes** : rien ne passe.

Jamais un marais : un raccourci en diagonale demanderait d'expliquer un soutien
croisé.

Le générateur donne des montagnes à un contact dans trois cas : l'un des
deux territoires est une montagne ; une frontière de montagnes aboutit au même
sommet ; un lac ferait dépasser à un territoire son plafond de manœuvre. Sinon
c'est un lac. Les contacts
sont posés après le placement, qui se mesure sur le graphe de soutien, où un lac
n'entre pas. Un sommet où plusieurs paires se touchent montre le type le plus restrictif.

Les contacts entrent dans le graphe de manœuvre : ils comptent pour le plafond
de manœuvre de leurs deux territoires, qu'ils peuvent dépasser d'un voisin (le
plafond façonne les frontières ; un raccourci en diagonale peut en ajouter un),
mais pas pour ceux de soutien et d'attaque.

## Adjacence par ordre

Le GDD parle d'« adjacent » pour une case reliée par une frontière
franchissable. Chaque relation de voisinage se précise ainsi :

| Relation | Frontières qu'elle traverse | Règles concernées |
|---|---|---|
| Attaque | franchissables | `A` vers une case, qu'elle soit vide ou occupée (le déplacement simple est une attaque sans opposant) |
| Soutien | franchissables, marais | tout ce qui n'est pas la manœuvre : soutiens offensifs et défensifs, `J`, `D`, retraites, chaînes de ravitaillement, distances d'hiver, moulins, règle de prospérité, recrutement d'une troupe depuis un noble voisin, protection contre la peste, contrôle, contiguïté, constitution et annexion d'un fief |
| Manœuvre | franchissables, marais, lacs | l'ordre `M` seul |

Montagnes : jamais traversées. Seul l'ordre `M` traverse un lac, y compris par
un contact par un point. Conséquences :

- `A` reste réservé aux frontières franchissables : un lac ou un marais ne se
  traverse qu'en manœuvre (et en soutien pour un marais) ;
- une attaque ne coupe un soutien que si elle est possible : un ennemi séparé
  du soutien par un lac ou un marais ne le coupe pas ;
- la retraite, le ravitaillement, le recrutement et les fiefs suivent le
  soutien : un lac les bloque comme les montagnes, et un fief ne s'étend pas à
  travers un lac.

## Génération de carte

- Deux niveaux de connectivité, évalués sur deux graphes :
  - **minimale**, sur le graphe d'attaque (frontières `none`) : connexe, pour
    que toute la carte reste atteignable par attaque ;
  - **étendue**, sur le graphe de soutien (`none` et `marsh`) : connexe,
    aucun cul-de-sac, au plus deux points d'articulation, et hors d'eux deux
    chemins sans territoire intermédiaire commun entre toute paire de
    territoires livrés. Les lacs n'y comptent pas : ils ne sont qu'un raccourci
    de manœuvre.
- Les règles de départ (voisins viables d'un territoire de départ, écarts en
  étapes entre territoires de départ, villages et chefs-lieux, avant-postes)
  se calculent sur le graphe de soutien.
- Le lac est une suite continue : les frontières de variante lac qui se
  touchent par une extrémité forment un seul plan d'eau, dessiné d'un tenant.
  Il n'a ni pont ni gué aménagé.
- **Plafonds de degré** : un plafond par niveau de frontière. Le plafond de
  manœuvre est le plafond actuel ; ceux de soutien et d'attaque lui sont
  inférieurs ou égaux :

  | Terrain | Voisins de manœuvre au plus | Voisins de soutien au plus | Voisins d'attaque au plus |
  |---|---|---|---|
  | Montagne | 4 | 3 | 3 |
  | Marécage | 4 | 3 | 3 |
  | Colline | 4 | 4 | 3 |
  | Forêt | 5 | 4 | 4 |
  | Plaine | 5 | 5 | 4 |

  Chaque niveau compte les frontières qui l'autorisent : une frontière
  franchissable compte aux trois plafonds, un marais aux deux premiers, un lac
  au seul plafond de manœuvre.

  Le générateur commence avec toutes les frontières `none`, puis rétrograde
  des frontières, une par une, tant que la carte garde ses invariants. Deux
  étapes :
  1. **tirage** : chaque frontière devient restrictive avec la probabilité de
     suppression de ses terrains (0 entre deux plaines, 0,40 pour montagne/
     montagne et montagne/marécage, 0,10 sinon), avec la variante pondérée
     ci-dessus ; la rétrogradation n'est gardée que si la carte reste valide ;
  2. **plafonds** : tant qu'un territoire dépasse un plafond, une de ses
     frontières comptée à ce niveau est rétrogradée (les terrains difficiles
     d'abord, puis la plus longue distance entre centres) vers la variante la
     moins restrictive qui soulage le plafond, sans tenir compte des terrains :
     un `marsh` pour le plafond d'attaque, un `lake` pour le soutien, des
     `mountains` pour la manœuvre (son seul recours). Un dernier passage
     transforme un lac en marais, avec une chance sur deux, quand les deux
     territoires ont encore de la place sous leur plafond de soutien. Si les plafonds ne
     peuvent pas être tenus après le tirage, le générateur repart du graphe
     entièrement `none` et applique les plafonds seuls.

## Lisibilité

- Montagnes et marais dense gardent leur série d'icônes (voir
  [charte-graphique.md](charte-graphique.md)). Le lac est un plan d'eau continu
  le long de la suite de frontières, de la teinte du papier, plus sombre au centre : la charte pose « jamais
  une ligne stylisée » pour les séries d'icônes, et le retravail ci-dessous
  tranche si le lac s'y conforme (chaîne d'icônes d'eau) ou en fait
  l'exception.
- Phase de retravail de [charte-graphique.md](charte-graphique.md) pour le lac
  (glyphe, couleur, rendu, légende) à l'implémentation : la charte garde
  l'escarpement jusque-là.
- La légende et l'infobulle de frontière indiquent les ordres permis.
- La saisie des ordres refuse manœuvre, soutien ou attaque non permis, avec un
  message qui nomme la variante.

## Impact

- `internal/engine` : validation et résolution des ordres, retraites, chaînes
  de ravitaillement, contrôle ; audit des règles (#922).
- `internal/engine/mapgen` : attribution de la variante, publiée dans
  `map.json` comme étiquette `kind` de chaque frontière (`none`, `marsh`, `lake` ou
  `mountains`) (voir
  [architecture.md](architecture.md)) ; moteur et front la lisent sans la
  recalculer.
- `web` : rendu des frontières, légende, suggestions d'ordres, intentions.
- Règles : `specs/gdd.md` (adjacence, génération, retraites, recrutement,
  moulins), `assets/regles-joueurs.md` et `.en.md`.
- Specs à aligner : `cartographie.md` (invariants de la carte élargie),
  `architecture.md` (contrat `map.json`), `ravitaillement.md`, `titres.md`
  (contrôle), `economie.md` (moulins), `charte-graphique.md` (lac).
- Bots : `cmd/botleague` (prompt et client).
- Conventions : la décision actée « aucun cul-de-sac sur aucune cellule (degré
  ≥ 2 partout) » de `AGENTS.md` et `.opencode/AGENTS.md` s'entend sur le graphe
  de soutien.
