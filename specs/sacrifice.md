# Sacrifice d'armées

**Issue :** [#917](https://github.com/fogfactory/crown-and-borough/issues/917)
(cible `develop` : nouvelle syntaxe d'ordre et première attrition de combat,
donc changement cassant pour les parties en cours). Extrait de
[#787](https://github.com/fogfactory/crown-and-borough/issues/787) (idée n° 2).

**Statut :** implémenté (`internal/engine/sacrifice.go`). Ce fichier décrit la
règle telle qu'elle est implémentée ; `gdd.md` et les règles joueurs (FR/EN) en
donnent la version destinée aux joueurs.

## Principe

Un combat ne détruit aucune troupe par lui-même : le perdant recule. Le
sacrifice est la seule attrition de combat : une armée commandée par un noble
libre de sa couleur peut parier des troupes sur une attaque pour la renforcer,
au risque de les perdre.

## Syntaxe

```text
XXX A YYY n
```

`n` est un entier optionnel (≥ 1, absent = 0) : la **mise**. Si elle dépasse la
taille de l'armée au moment de l'exécution, elle est ramenée à cette taille et
l'événement `sacrifice` du rapport porte la raison `capped` : l'ordre reste valide,
ce qui simplifie les ordres en boucle dont l'armée rétrécit.

Rejets :

- `sacrifice_no_noble` : l'armée n'est pas commandée par un noble libre de sa
  couleur présent sur `XXX` ;
- `invalid_stake` : mise négative, possible seulement par une chaîne envoyée
  telle quelle à l'API ; la syntaxe texte refuse déjà `0` et les valeurs non
  numériques (`invalid_amount`) ;
- la mise ne s'applique qu'à l'ordre `A` (ni manœuvre, ni soutien, ni pillage) ;
  une armée affamée ne peut pas attaquer, donc ne mise pas.

## Résolution

- La force d'attaque devient `taille + 1 (noble) + n`. La mise ne renforce que
  l'armée qui attaque, jamais ses soutiens (un soutien ne mise pas) ; elle
  compte dans un face-à-face.
- **Échec** (l'attaque ne l'emporte pas, y compris statu quo) : l'armée perd
  `n` troupes.
- **Victoire** : l'armée ne perd que le nécessaire, soit
  `min(n, max(0, F + 1 − B))`, où `F` est la force du plus fort challenger
  (défense comprise, soutiens et bonus compris) et `B` la force d'attaque sans
  la mise (soutiens offensifs compris). Au-delà du nécessaire, rien n'est perdu.
- Les pertes sont appliquées avant la retraite éventuelle et avant la mise à
  jour du contrôle ; une armée qui se retire (délogée en cours de tour) a déjà
  payé sa mise.
- Un noble ne compte pas dans les pertes.
- Le rapport porte un événement `sacrifice` (pertes, taille avant et après),
  absent quand la victoire n'a rien coûté ; une armée anéantie ajoute un
  événement `army_destroyed` de raison `sacrifice`.

Exemple : armée de 3 avec noble, `xxx A YYY 2` → force `3 + 1 + 2 = 6`.
Échec : l'armée est réduite à 1. Victoire contre une force de 5 : réduite à 1.
Victoire contre une force de 4 : une seule troupe perdue.

## Armée réduite à zéro

Si la mise réduit l'armée à zéro :

- si l'armée attaquée portait un noble et n'a pas été délogée, le noble de
  l'attaquant est **capturé** : il devient `hostage` de cette armée, comme par
  un transfert (`H N`, voir « Réception et capacité des nobles » du GDD) ; la
  condition du GDD (armée détruite sur une case ennemie) ne s'applique pas ici,
  l'armée sacrifiée ayant disparu de sa propre case ;
- sinon le noble **meurt** (règles de mort de `succession.md`).

Une victoire qui coûte toutes les troupes (`n` égal à la taille de l'armée et
nécessaire) laisse l'armée à zéro : elle est supprimée, le noble meurt (l'armée
attaquée est délogée, donc jamais capturé), et la case visée reste vide sous
réserve de ses fortifications.

## Information

La mise suit les mêmes règles de divulgation que les soutiens et les autres
détails de combat (`information.md`) : un joueur impliqué dans le combat la
voit dans son rapport, les autres non.
