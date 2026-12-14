# Information

**Statut :** décrit l'état actuel de la divulgation d'information. Ce document
n'est pas une cible d'implémentation : le brouillard de guerre qu'il décrivait
(informations détaillées visibles seulement à proximité d'une armée) vient d'un
game design abandonné. Les évolutions, s'il y en a, se feront de façon
incrémentale, par issues, et chacune mettra ce document à jour.

## Ce qui est public

L'état de la carte est lisible par tous les joueurs, sans condition de
proximité : territoires et contrôle, infrastructures et leur niveau, stocks de
ressources, armées (propriétaire, taille, ravitaillement), grilles de
ravitaillement, lignes de ravitaillement et prélèvements de toutes les maisons
(couches « Grille » et « Lignes de ravitaillement », voir
[economie.md](economie.md#couches-de-carte)), fiefs et titres.

Ce choix est voulu : le ravitaillement, les coupures et les menaces doivent
être lisibles par tous pour que la carte se joue d'un coup d'œil.

## Ce qui reste privé

Le filtrage est fait côté serveur, par joueur (et non dans le front) pour :

- les **ordres** : un joueur ne connaît que les chaînes qu'il a envoyées ou
  reçues, et les combats auxquels il a pris part ; la politique détaillée est
  dans [`online.md`](online.md) ;
- le **rapport de tour** : chaque joueur reçoit sa projection (par exemple, un
  transfert n'est lu en entier que par son expéditeur ; le destinataire et le
  propriétaire de l'armée qui l'intercepte ne lisent que son arrivée, voir
  [economie.md](economie.md#rapport-des-transferts)) ;
- les **mains de cartes**, les dignités cachées et la **position** des nobles
  que le joueur ne connaît pas (l'interface écrit alors leur nom en texte
  simple, avec l'infobulle « position inconnue »).

## Évolutions possibles

Aucune n'est planifiée. Si une règle de divulgation partielle (portée de vue
autour des armées, tours de guet, position des nobles) revenait, elle serait
introduite par une issue dédiée, avec sa propre section ici et la mise à jour
des couches de carte concernées.
