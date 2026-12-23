# Plafond de troupes

**Issue :** [#928](https://github.com/fogfactory/crown-and-borough/issues/928)
(cible `develop` : changement cassant pour les parties en cours). Extrait de
[#787](https://github.com/fogfactory/crown-and-borough/issues/787) (idée n° 13).

**Statut :** livré. Ce fichier décrit la règle telle qu'elle est implémentée ;
`gdd.md` et les règles joueurs (FR/EN) en donnent la version destinée aux
joueurs. Tous les paramètres sont dans la section `troop_cap` de
`assets/balance.yaml`.

## Principe

Le nombre de troupes d'un joueur est borné par un plafond structurel, qui
s'ajoute au coût d'une troupe, aux rations et au ravitaillement : on ne peut pas
entretenir plus de troupes que sa puissance politique n'en autorise.

```text
plafond = nobles × per_noble
        + territoires de fiefs ou de capitale × per_territory
        + bonus de rang de chacun de ses fiefs
        + gardes du roi, de la reine et du pape
```

Valeurs : `per_noble` = 2, `per_territory` = 1, `king_guard` = 2,
`queen_guard` = 1, `papal_guard` = 1 ; bonus de rang par fief (`fief_rank`) :
baronnie 0, comté 1, marquisat 2, duché 3. `per_noble` reste ≥ 1 (voir « Choix des
troupes marquées »). Une maison qui débute avec deux nobles et sa capitale
plafonne à 5 troupes.

Le plafond encourage à fonder et annexer des territoires (chacun rapporte
`per_territory`) et donne une valeur militaire aux nobles. Il est recalculé à la
demande depuis l'état, jamais stocké.

## Comptage

- **Nobles** : libres et otages, chez leur maison comme chez le détenteur (un
  otage reste compté pour sa maison), bâtards compris. Les nobles **au cachot**
  ne sont comptés pour personne, ni leur maison ni le détenteur : emprisonner un
  noble abaisse le plafond de sa maison de `per_noble`.
- **Territoires** : ceux des fiefs du joueur et celui de son château capitale,
  occupés ou non. Une case tenue seulement par une armée ne compte pas : fonder
  un fief (`T F`) relève le plafond de la taille du fief, en annexer un
  territoire (`T X`) de un par territoire annexé, et licencier une armée ne
  l'abaisse pas.
- **Rang des fiefs** : chaque fief du joueur ajoute le bonus de son titre
  (`fief_rank`), en plus de ses territoires : monter un fief d'un rang (`T R`)
  relève donc le plafond.
- **Gardes** : le roi (`king_guard`), la reine (`queen_guard`) et le pape
  (`papal_guard`) ajoutent leur garde à la maison qui les possède, en plus de
  leur part de noble, tant qu'ils ne sont pas au cachot (un otage la conserve).
  Une reine régente exerce le pouvoir royal et cumule la garde de la reine et
  celle du roi ; une reine douairière sans régence n'a pas de garde. La garde
  passe au successeur dès que le titre est attribué.

Le plafond varie donc quand un noble apparaît, meurt, entre au cachot ou en
sort, quand un fief est fondé, annexé ou change de main, et quand un titre
change de porteur. Une prise d'otage ou une occupation ne le modifie pas. Un
joueur sans noble a un plafond de `per_territory` × territoires.

## Application

### Recrutement

`R T XXX` est rejeté sans prélèvement quand le total de troupes du joueur (toutes
armées, toutes cases) atteint le plafond, avec le motif `troop_cap_reached`. Le
test porte sur le total au moment de la résolution de l'ordre, dans l'ordre de la
feuille : plusieurs recrutements d'un même hiver sont acceptés jusqu'au plafond
puis rejetés. Les troupes recrutées par d'autres moyens (cartes, neutres)
comptent dans le total.

### Licenciement `D T XXX`

Ordre d'hiver gratuit : retire une troupe de l'armée du joueur sur `XXX` (une
ligne par troupe), sans remboursement ; l'armée disparaît quand sa dernière
troupe part, sauf si un noble libre la commande : sa dernière troupe ne se
licencie pas (`noble_army_last_troop`). Il est rejeté sans armée du joueur sur `XXX`
(`no_army_to_demobilize`). Les ordres se résolvent dans l'ordre de la feuille :
`D T` avant `R T` permet de redéployer (démobiliser d'un côté, recruter de
l'autre).

### Plafond dépassé

Le total peut devenir supérieur au plafond (mort d'un noble, fief perdu). Le
recrutement est alors bloqué et l'hiver sert de délai de réajustement :

1. **Début de l'hiver** : pour chaque troupe en excès, une marque
   « démobilisée » est calculée (voir ci-dessous). Les marques sont publiques
   comme les armées, projetées dans l'état de chaque maison et jamais stockées.
   Une armée peut n'être marquée qu'en partie.
2. **Pendant l'hiver**, le plafond est recalculé à chaque ordre. Le joueur peut
   le relever (`R N` avec une carte en main, fonder un fief, annexer un
   territoire, jouer une dignité royale ou papale), réduire l'excès avec
   `D T XXX`, ou redéployer.
3. **Fin de l'hiver**, après les procès et les morts de la saison : l'excès est
   recalculé, et autant de troupes disparaissent, sans passage en neutre, selon
   la liste ordonnée **figée à l'ouverture de l'hiver**. Prendre un préfixe de
   cette liste revient à épargner les dernières marquées d'abord : construire un
   dépôt ne change pas l'ordre, et fonder un fief ou relever le plafond
   raccourcit le préfixe sans jamais le réordonner.

Un plafond qui baisse pendant l'hiver (noble mis au cachot, mort) n'a pas de
marque de début d'hiver : seul le recalcul de fin d'hiver en tient compte.

### Choix des troupes marquées

Règle unique et déterministe, fondée sur l'éloignement du ravitaillement : on
sacrifie d'abord les troupes les plus difficiles à entretenir.

1. Chaque armée du joueur reçoit trois distances, en nombre d'étapes sur le
   graphe de soutien :
   - à la **grille de ravitaillement** du joueur (0 sur un nœud de la grille,
     sans traverser une case tenue par l'armée d'un autre joueur ; `∞` si aucune
     grille n'est atteignable) ;
   - à la **capitale du fief** qui contient son territoire (`∞` hors fief) ;
   - à la **capitale de la maison** (`∞` sans capitale).
2. Les armées sont classées en deux groupes : d'abord celles **sans noble libre**
   sur leur territoire, puis celles **commandées par un noble**. Dans chaque
   groupe, par distance à la grille décroissante ; à égalité, par distance à la
   capitale de fief décroissante, puis à la capitale de la maison décroissante ;
   en dernier recours par **trigramme du territoire** (une armée par territoire :
   le classement est total).
3. Les troupes d'une armée étant interchangeables, marquer `k` troupes revient à
   retirer `k` de l'effectif.
4. On parcourt les armées dans cet ordre en marquant toutes les troupes de
   chacune jusqu'à couvrir l'excès : la dernière peut n'être marquée qu'en
   partie. Une armée commandée par un noble n'est marquée que jusqu'à **une
   troupe restante**.

**Garantie.** Un noble libre n'est jamais laissé sans armée : chaque armée
commandée par un noble garde au moins une troupe. C'est toujours possible, car
chaque noble libre rapporte `per_noble` ≥ 1 au plafond et ne commande qu'une
armée. Plusieurs nobles sur une même armée ne lui garantissent qu'une troupe.
Une armée sans noble dont toutes les troupes disparaissent est supprimée.

## Décisions de conception

- **Total par joueur, pas de rattachement.** Les troupes ne sont pas rattachées
  à un noble ou à un fief : `Army.Size` reste un entier et toutes les troupes
  d'une armée partagent la même chaîne. Le rattachement (défections, levées
  féodales, coalitions) est reporté à une évolution ultérieure.
- **Toutes les questions de plafond se ramènent à sa baisse** : fief qui change
  de main, noble mort ou prisonnier, abandon d'un territoire. Elles passent par
  le mécanisme de plafond dépassé.
- **La carte Renfort respecte le plafond**, sinon elle contournerait la règle.
- **Valeurs** : celles du fichier d'équilibrage ; elles se calibrent par
  simulation (parties de 2 à 4 joueurs, ligue de bots) sans toucher au moteur.

## Interface

- Compteur `troupes / plafond` dans la barre de trésorerie (saisons d'action) et
  sur la feuille d'hiver, où il suit la saisie (recrutements, licenciements,
  relèvements du plafond) et indique les troupes qui disparaîtraient.
- Carte repliable sous le compteur de la feuille d'hiver (fermée au départ,
  bouton « ? » vers la règle), alimentée par l'aperçu d'ordres (`troopCap` :
  `breakdown` et `armies`, calculés sur l'état simulé après la feuille) :
  - le **calcul du plafond** terme à terme, dont le total est le plafond du
    compteur : nobles comptés (libres et otages, `per_noble` chacun) et nobles
    au cachot non comptés, territoires ancrés (`per_territory` chacun), bonus de
    rang de chaque fief (fief et titre), gardes du roi, de la reine (ou de la
    régente) et du pape (noble porteur et montant) ;
  - la **liste ordonnée des armées démobilisées**, dans l'ordre de la liste
    figée à l'ouverture de l'hiver : territoire, troupes marquées sur la taille
    de l'armée, commandée par un noble ou non, distances à la grille, à la
    capitale du fief et à la capitale de la maison (`∞` quand rien n'atteint
    l'armée), armée marquée en partie ; une armée levée pendant l'hiver (absente de la liste figée,
    classée en dernier) est signalée comme telle, sans distances ; un état vide explicite quand aucune
    troupe ne dépasse ; survoler une armée l'éclaire sur la carte ;
  - un rappel de l'ordre figé de la liste et des leviers (`D T`, fondation ou annexion,
    rang, carte de noble, dignité).
  Territoires et nobles s'écrivent « libellé puis code ».
- Badge « −n » sur les armées marquées, sur la carte : pendant la saisie il
  reflète ce que la feuille en cours démobiliserait encore (un `D T` ailleurs ou
  un relèvement du plafond le fait baisser). Les recrutements et licenciements
  d'un même territoire se résument en une seule pastille « +X » ou « −X » : la
  variation nette de troupes.
- Rapport d'hiver : les licenciements `D T` et les troupes disparues en fin
  d'hiver, avec leur armée et leur territoire.
- Rejets `troop_cap_reached`, `no_army_to_demobilize` et `noble_army_last_troop` expliqués dans les
  messages d'ordre.
- Scénario de démo `troop-cap` (`scripts/demo.sh troop-cap`) : un hiver où P1 est
  bien au-dessus du plafond.
