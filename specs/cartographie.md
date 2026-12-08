# Cartographie

**Milestone lié :** [Cartographie](https://github.com/fogfactory/crown-and-borough/milestone/3)

**Dépend de :** la génération déterministe et le graphe de territoires du socle
actuel. Ce thème peut être développé en parallèle des règles politiques.

## Villages neutres du socle

Le socle porte `2 x N + 1` villages neutres : `N + 1` chefs-lieux et un village
dédié par territoire de départ. Comme une case ne porte qu'une seule
infrastructure, les territoires de départ des joueurs sont choisis hors des
territoires marqués comme villages, séparés d'au moins quatre étapes dans le
graphe de soutien les uns des autres, et associés chacun à un village
dédié à exactement deux étapes de leur territoire de départ, à au moins trois
étapes de tout autre territoire de départ et à au moins deux étapes de tout
autre village. Les chefs-lieux restent séparés d'au moins trois étapes de tout
territoire de départ et d'au moins deux étapes de tout village dédié. Les
territoires de départ et les villages qui satisfont conjointement toutes ces
contraintes sont choisis par une recherche avec retour arrière conjointe sur
les deux ensembles : un territoire de départ n'est retenu que si un village
dédié compatible existe pour lui, et réciproquement.

## Carte élargie

La carte du socle contient `8 x N` territoires de jeu et `(N + 1) x 4`
territoires supplémentaires, et porte `2 x N + 1` villages au total : `N + 1`
chefs-lieux et un village dédié par territoire de départ. Le placement reste
déterministe, connexe et compatible avec les contraintes de degré et de
terrain existantes. Les invariants de connectivité, les plafonds
de degré par niveau de frontière et la suppression de frontières sont décrits
dans [frontieres.md](frontieres.md) : le graphe de soutien compte au plus
deux points d'articulation (des verrous) et, hors d'eux, chaque paire de
territoires livrés, notamment chaque paire de lieux-dits, reste reliée par deux
chemins sans territoire intermédiaire commun.

Une frontière visible mesure au moins 24 px sur la carte de référence ; un
contact plus court est réduit à un point, sans frontière commune, et publié
dans `cornerContacts`. Deux territoires qui se touchent ainsi sont reliés par
un contact étiqueté lac (manœuvre possible, un raccourci) ou montagnes (rien ne
passe) : voir [frontieres.md](frontieres.md).

Un chef-lieu et un village dédié sont des infrastructures identiques en jeu ;
seul le chef-lieu identifie la seed d'une région dans `regions[].seed`. Les
chefs-lieux sont choisis parmi les sites restés éligibles en comparant de
nombreux placements : chaque évêché doit toucher le bord de la carte sur une
longueur suffisante, puis le moins possible de joueurs occupent seuls leur
évêché, puis l'écart minimal entre chefs-lieux est maximal. La croissance des
évêchés utilise un coût de franchissement bruité mais stable, pour que leurs
frontières s'imbriquent.

## Lien religieux

Le découpage en `N + 1` évêchés de taille comparable sera défini dans
[`religieux.md`](religieux.md), en réutilisant les limites et les lieux-dits de
la carte.
