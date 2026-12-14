# Boucherie

**Issue :** [#930](https://github.com/fogfactory/crown-and-borough/issues/930)
(cible `develop` : la composition du deck change pour les parties en cours).
Extrait de [#787](https://github.com/fogfactory/crown-and-borough/issues/787)
(idée n° 15). La carte « percée » de l'issue est abandonnée.

**Statut :** livré. S'appuie sur le sacrifice
([`sacrifice.md`](sacrifice.md), livré) et sur le modèle de l'Embuscade
([`ordres-speciaux.md`](ordres-speciaux.md#embuscade)).

## Principe

Le sacrifice est la seule attrition de combat, et elle ne frappe que celui qui
la choisit. La Boucherie est une carte bonus qui la rend mutuelle : elle fait
perdre des troupes aux challengers d'une attaque, en proportion de
ce que l'attaque coûte à l'attaquant, avec un minimum d'une troupe, que
l'attaque réussisse ou non.

## Carte

Carte `butchery`, code `BO`, cartes bonus du deck partagé, mêmes règles de pose
que l'Embuscade :

- `P BO AAA BBB` désigne l'attaque de l'origine `AAA` vers la cible `BBB`,
  contrôlée à la soumission (`butchery_no_attack`) selon la règle des
  [cartes jouées sur une attaque](ordres-speciaux.md#cartes-jouées-sur-une-attaque) ;
- jouable au printemps, en été et en automne ; gratuite ; consommée à la pose,
  donc défaussée même si l'effet est nul ;
- l'armée de `AAA` peut appartenir à un autre joueur : l'effet profite alors à
  l'attaquant, et la carte est sans effet si l'armée n'attaque pas ;
- aucune mise ni aucun noble n'est exigé sur l'armée attaquante : la carte vaut
  aussi sur une attaque sans sacrifice.

Rareté : le poids de tirage est l'entrée `butchery` de
`special_orders.bonus_weights`, de même valeur que `ambush`. La taille `B` du
deck de cartes bonus ne dépend pas des poids
([`ordres-speciaux.md`](ordres-speciaux.md#taille-de-la-pioche)) : la Boucherie
partage `B` avec les autres cartes, sans agrandir la pioche, et le nombre de
cartes par taille de partie se lit dans le tableau de ce fichier (l'arrondi
peut donner une carte de moins que l'Embuscade, comme à 2 joueurs).

## Résolution

Soit `L` les pertes de l'armée attaquante au titre de son sacrifice, telles que
les règle [`sacrifice.md`](sacrifice.md#résolution) (0 sans mise). Ce fichier ne
les redéfinit pas.

Les **adversaires** sont tous les autres challengers de la case visée : le
défenseur et les autres armées qui l'attaquent, soutiens exclus, hors armées
du joueur de l'attaquant (une Boucherie ne frappe jamais ses propres troupes).
Le défenseur est toujours un adversaire, y compris dans un face-à-face où il
l'emporte en entrant sur l'origine de l'attaque.
Chacun subit les pertes ci-dessous.

Soit `k` le nombre de Boucheries jouées sur la même attaque (au moins 1).
Chaque carte au-delà de la première ajoute une troupe aux pertes.

- **Victoire** de l'attaque : chaque adversaire perd `max(1, L) + (k − 1)`
  troupes.
- **Échec** de l'attaque, statu quo compris : chaque adversaire perd
  `max(1, ⌊L / 2⌋) + (k − 1)` troupes (moitié arrondie à l'inférieur).

Les pertes de chaque adversaire sont bornées à sa taille et appliquées au
moment des pertes du sacrifice, donc avant la retraite éventuelle et avant la mise à jour
du contrôle : une armée battue qui se retire le fait avec les troupes qui lui
restent. Les nobles ne comptent pas dans les pertes.

### Adversaire réduit à zéro

L'armée d'un adversaire réduit à zéro est détruite (`army_destroyed`, raison
`butchery`) et ne bat pas en retraite. Si elle portait des nobles libres, ceux-ci sont capturés comme à la destruction
d'une armée ([gdd.md](gdd.md), nobles `hostage` par défaut, bâtard au
`dungeon`) et détenus par l'armée attaquante, donc par son propriétaire. Si
l'attaquant a lui-même disparu dans la même résolution (sacrifice total), aucune
armée ne les capture : ils meurent ([succession.md](succession.md)).

### Ordre avec les autres cartes

La Boucherie se règle avec les pertes du sacrifice, avant les retraites, donc
avant l'Embuscade, qui se règle avec les retraites : un adversaire détruit par
la Boucherie ne bat pas en retraite, et l'Embuscade jouée sur la même attaque
n'a alors rien à capturer.

## Rapport et information

Un événement `butchery` porte la carte, les armées et les joueurs des
adversaires, les pertes de chacun et leur taille avant et après ; il est visible
des joueurs impliqués dans le combat, selon les mêmes règles de divulgation que le sacrifice
([`information.md`](information.md)). La carte jouée est elle-même publique
comme les autres cartes jouées sur une attaque.

## Documents à mettre à jour à l'implémentation

`gdd.md` (cartes bonus), `ordres-speciaux.md` (tableau de pioche, section
Boucherie), `assets/balance.yaml`, `assets/regles-joueurs.md` et
`assets/regles-joueurs.en.md` en vis-à-vis, `README.md` des specs.
