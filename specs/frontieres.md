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

Dans cet ordre, à partir des deux terrains séparés par la frontière :

1. si l'un est une montagne : **montagnes** ;
2. sinon, si l'un est un marécage : **marais** ;
3. sinon : **lac**.

La variante la plus restrictive l'emporte : une frontière marécage/montagne est
donc une frontière de montagnes. Le lac remplace l'escarpement comme variante
par défaut ; l'escarpement disparaît.

## Adjacence par ordre

Le GDD parle d'« adjacent » pour une case reliée par une frontière
franchissable. Chaque relation de voisinage se précise ainsi :

| Relation | Frontières qu'elle traverse | Règles concernées |
|---|---|---|
| Attaque | franchissables | `A` vers une case, qu'elle soit vide ou occupée (le déplacement simple est une attaque sans opposant) |
| Soutien | franchissables, marais | soutiens offensifs et défensifs |
| Manœuvre | franchissables, marais, lacs | `M`, retraites, chaînes de ravitaillement, recrutement d'une troupe depuis un noble voisin, voisinage des moulins, contrôle |

Montagnes : jamais traversées. Conséquences :

- `A` reste réservé aux frontières franchissables : un lac ou un marais ne se
  traverse qu'en manœuvre (et en soutien pour un marais) ;
- une attaque ne coupe un soutien que si elle est possible : un ennemi séparé
  du soutien par un lac ou un marais ne le coupe pas ;
- la retraite et le ravitaillement suivent la manœuvre : seules les montagnes
  les bloquent.

## Génération de carte

- Deux niveaux de connectivité, évalués sur deux graphes :
  - **minimale**, sur le graphe franchissable strict (celui des attaques) :
    connexe, pour que toute la carte reste atteignable par attaque ;
  - **étendue**, sur le graphe de manœuvre (franchissables, marais et lacs) :
    aucun cul-de-sac, au plus deux points d'articulation, et hors d'eux deux
    chemins sans territoire intermédiaire commun entre toute paire de
    territoires livrés (les invariants actuels du GDD).
- Les règles de départ (voisins viables d'un territoire de départ, écarts en
  étapes entre territoires de départ et villages) se calculent sur le graphe
  de manœuvre, comme la retraite et le ravitaillement.
- Le lac est une suite continue : les frontières de variante lac qui se
  touchent par une extrémité forment un seul plan d'eau, dessiné d'un tenant.
  Il n'a ni pont ni gué aménagé.
- **Plafonds de degré** : un plafond par niveau de frontière. Le plafond de
  manœuvre est le plafond actuel ; ceux de soutien et d'attaque lui sont
  inférieurs ou égaux :

  | Terrain | Voisins de manœuvre au plus | Voisins de soutien au plus | Voisins d'attaque au plus |
  |---|---|---|---|
  | Montagne | 3 | 2 | 2 |
  | Marécage | 4 | 3 | 3 |
  | Colline | 4 | 4 | 3 |
  | Forêt | 5 | 4 | 4 |
  | Plaine | 5 | 5 | 4 |

  Chaque niveau compte les frontières qui l'autorisent : une frontière
  franchissable compte aux trois plafonds, un marais aux deux premiers, un lac
  au seul plafond de manœuvre.

  Le niveau d'une frontière rétrogradée est imposé par les terrains qu'elle
  sépare (voir « Attribution de la variante »), pas choisi par le générateur :
  rétrograder une frontière entre deux terrains non marécageux et non
  montagneux en fait un lac, une frontière touchant un marécage (sans
  montagne) un marais, et une frontière touchant une montagne un mur qui sort
  des trois plafonds. Le générateur choisit la frontière à rétrograder selon ce que
  chaque plafond dépassé exige.
- Les probabilités de suppression des frontières difficiles (voir
  `cartographie.md`) restent définies sur le graphe franchissable strict.
  Elles sont à réétalonner à l'implémentation.

## Lisibilité

- Montagnes et marais dense gardent leur série d'icônes (voir
  [charte-graphique.md](charte-graphique.md)). Le lac est un plan d'eau continu
  le long de la suite de frontières, bleu `#3d76a6` : la charte pose « jamais
  une ligne stylisée » pour les séries d'icônes, et le retravail ci-dessous
  tranche si le lac s'y conforme (chaîne d'icônes d'eau) ou en fait
  l'exception.
- Phase de retravail de [charte-graphique.md](charte-graphique.md) pour le lac
  (glyphe, couleur, rendu, légende) à l'implémentation : la charte garde
  l'escarpement jusque-là, avec la priorité montagnes, marais, lac.
- La légende et l'infobulle de frontière indiquent les ordres permis.
- La saisie des ordres refuse manœuvre, soutien ou attaque non permis, avec un
  message qui nomme la variante.

## Impact

- `internal/engine` : validation et résolution des ordres, retraites, chaînes
  de ravitaillement, contrôle ; audit des règles (#922).
- `internal/engine/mapgen` : attribution de la variante, publication dans
  `map.json` (nouveau champ par frontière infranchissable).
- `web` : rendu des frontières, légende, suggestions d'ordres, intentions.
- Règles : `specs/gdd.md` (adjacence, génération, retraites, recrutement,
  moulins), `assets/regles-joueurs.md` et `.en.md`.
- Specs à aligner : `cartographie.md` (invariants de la carte élargie),
  `architecture.md` (contrat `map.json`), `ravitaillement.md`, `titres.md`
  (contrôle), `economie.md` (moulins), `charte-graphique.md` (lac).
- Bots : `cmd/botleague` (prompt et client).
- Conventions : la décision actée « aucun cul-de-sac sur aucune cellule (degré
  ≥ 2 partout) » de `AGENTS.md` et `.opencode/AGENTS.md` s'entend sur le graphe
  de manœuvre.
