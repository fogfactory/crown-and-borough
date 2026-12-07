# Test live — Hotseat (session 1)

Notes prises pendant une partie en hotseat, au fil des observations.

> **Traçabilité :** ce test live a été réalisé après la finalisation de la
> boucle hotseat et du rapport de tour. Ces notes recensent les écarts et
> améliorations observés pendant cette étape.

## Interaction

- Clic gauche sur un territoire : le sélectionne.
- Re-clic sur le territoire sélectionné : le désélectionne.
- Clic gauche en dehors de la carte : supprime la sélection.
- Déplacement de la carte : clic gauche maintenu puis glissé au-delà du seuil
  anti-drag, sans sélection du territoire sous le pointeur.

## Rendu

- Le cadre de sélection d'un territoire ne devrait pas masquer les frontières : cela empêche de voir si elles sont franchissables ou non.
- Rendu du contrôle territorial actuel (remplissage teinté de la couleur du joueur à 13 % d'opacité, `MapViewer.tsx` couche « Contrôle territorial ») : **pas satisfaisant** — cela modifie la couleur du terrain.
  - Solution retenue : **contour coloré** — le contour du territoire est dessiné avec la couleur du joueur (trait épais), le remplissage du terrain reste intact.
    - Le contour doit être un **liséré à l'intérieur du territoire** : il ne doit pas masquer la frontière (qui porte l'information franchissable/non franchissable), ni produire un effet bizarre à la frontière entre deux joueurs.

## Chaînes d'ordres

- Une chaîne d'ordres invalide **pour cause de non-adjacence** ne devrait pas invalider toute la chaîne : seul l'ordre invalide et les ordres **postérieurs** à celui-ci devraient être invalidés (les ordres antérieurs restent valides).
- Quand on sélectionne un territoire contenant une armée, on devrait pouvoir voir **l'ensemble des ordres empilés** (pas seulement l'ordre courant, aussi les suivants).
- En sélectionnant un territoire, on devrait voir également les **noms des nobles présents**.

## Panneau latéral

- Le **poste de commandement** et le **rapport de tour** devraient être dans **deux onglets partageant la même zone** (pas l'un au-dessus de l'autre en colonne).

## Phase hivernale

- Les ordres d'hiver sont très différents par nature (investissements, pas de chaînes, pas de combat) : il faut que la phase soit évidente **au premier coup d'œil** dans l'interface.
  - Solutions retenues :
    - **Panneau d'ordres distinctif** : thème hivernal propre (fond bleu glace, icône flocon, bouton « Soumettre les ordres d'hiver »…).
    - **Teinte de la carte** : voile neige (blanc/bleu très léger) ou palette saisonnière sur la carte entière en hiver.

## Économie

- Les **villages neutres** doivent produire des ressources et les **stocker** : prendre un village neutre revient donc à **récupérer ses ressources stockées**.

## Rapports

- Le **rapport d'hiver** doit préciser les **consommations de ressources pour chaque ordre réussi**.
- Chaque ligne d'ordre doit avoir une **pastille ou un marqueur coloré à la couleur du joueur**.
- La liste des **ordres exécutés** doit afficher :
  - le **label complet de l'ordre** (par exemple `XXX A YYY`) ;
  - une **pastille colorée** indiquant le noble (son trigramme, à la couleur du joueur) ;
  - son **résultat**.

## Panneau latéral

- La couleur du **joueur courant** doit aussi être affichée en **pastille sur le poste de commandement**.

## Identification des territoires

- Les messages d'erreur (ex. `A target "FOU" is not next to "ROS" across a border this order can cross`) réutilisent les **trigrammes** affichés sur la carte. Depuis P1.9, la non-adjacence statique n'est plus rejetée à la réception : elle est reportée dans le rapport d'ordre à l'exécution (`non_adjacent_destination`, chaîne brisée) ; la réception affiche `Reçue`, pas `Perdue`.
- Le trigramme territorial est l'identité unique de la case dans le domaine, les contrats et les messages ; aucun matricule séquentiel ni champ `code` territorial supplémentaire ne doit apparaître.
