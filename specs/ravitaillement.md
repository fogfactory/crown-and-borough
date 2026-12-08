# Ravitaillement et famine

**Milestone lié :** [v1](https://github.com/fogfactory/crown-and-borough/milestone/1)
et [Économie & Fiefs](https://github.com/fogfactory/crown-and-borough/milestone/19)
pour le timing de fin de tour ([#208](https://github.com/fogfactory/crown-and-borough/issues/208)).

Cette page indexe les règles de logistique du socle actuel. La règle complète
reste dans [`gdd.md`](gdd.md), sections 3 et 5 ; l'architecture d'exécution est
décrite dans [`architecture.md`](architecture.md).

## Règles de référence

- Le ravitaillement est résolu en **fin de tour d'action**, après la
  résolution des ordres (intentions, combats, déplacements, retraites,
  manœuvres, transferts) et la mise à jour du contrôle
  territorial : rente seigneuriale, revenu d'occupation, production des villages et des moulins,
  rations de terrain, puis famine se calculent tous sur les positions et le contrôle
  définitifs du tour, territoires tout juste capturés compris.
- Une armée de `N` troupes demande `2^(N - 1)` rations.
- Seul le terrain produit des rations locales (plaine 2, forêt 1, colline 1,
  montagne 0, marécage 1) ; un château ou un village n'en ajoute pas. La
  famine supprime les rations de terrain de sa région ; la Récolte abondante
  les double.
- La production locale est consommée sur place par l'armée présente jusqu'à
  hauteur de sa demande ; le surplus est perdu.
- La **grille** d'un joueur est l'ensemble des territoires de ses fiefs, des
  villages et dépôts de vivres qu'il contrôle et de sa capitale hors fief, reliés entre eux par
  l'adjacence de soutien (voir
  [economie.md](economie.md#grille-de-ravitaillement)). Une armée à portée d'une
  case de la grille tire sur tous les stocks de la grille, du plus proche au
  plus lointain. Un village n'est pas une source autonome : ses ressources
  passent par la grille.
- L'armée présente sur une case qu'elle contrôle consomme d'abord le stock
  local de cette case.
- Hors fief et hors capitale, un château ou un dépôt sans armée dessus est
  **inerte** ([#215](https://github.com/fogfactory/crown-and-borough/issues/215)) :
  il n'est plus ni source ni dépôt utilisable pour personne, exactement comme
  s'il était occupé contre son contrôleur — sauf qu'il n'a alors même plus de
  contrôleur du tout. Un village ou un moulin garde en revanche sa production
  neutre même abandonné, dans son propre stock (voir
  [economie.md](economie.md#moulins)).
- Le flux traverse les cases alliées, neutres ou contrôlées par un autre joueur
  et ne s'arrête que devant une case occupée par une armée adverse. Un château,
  un village ou un dépôt adverse sans armée ne bloque pas le flux.
- Une armée adverse sur une case de la grille la **coupe** en deux. Les stocks
  d'une case **occupée contre son contrôleur** (titres.md, notamment dans un
  fief) restent sur place : le contrôleur n'y a plus accès, et l'occupant les
  consomme « au plus proche » pour ses propres armées ; ils ne migrent pas en
  hiver.
- La portée est de trois cases (`supply_range`) depuis chaque nœud de la
  grille ; un dépôt de vivres contrôlé, non occupé et relié à la grille en est
  un nœud.
- La **valeur ravitaillée** `s` d'une armée est la plus grande taille dont le
  coût `2^(s - 1)` tient dans les rations qu'elle atteint (`s = 0` si aucune ne
  l'atteint).
- En déficit, la production et les stocks des sources du joueur forment une
  réserve commune, servie dans l'ordre inverse de la famine (distance, taille
  et trigramme territorial) : une armée prend sa demande entière si la réserve
  la couvre ; sinon elle passe en famine et ne prend que ce qui nourrit sa
  valeur `s`, et le reliquat passe aux armées suivantes. Ce qu'aucune armée ne
  prend reste en stock.
- Une armée qui termine ainsi le tour en déficit est marquée **affamée**, un
  statut qui persiste pendant tout le tour suivant : elle se défend à la
  force `s - 1`, sans bonus de noble ; elle ne peut ni attaquer (ordre
  invalide), ni soutenir, ni émettre de transfert de ressources (elle peut
  toujours en recevoir). Ce premier tour de déficit
  ne lui coûte ni pillage de l'infrastructure de sa case, ni perte de troupe,
  ce qui laisse au joueur tout le tour suivant pour la déplacer ou lui envoyer
  des ressources.
- Son statut est recalculé à la prochaine résolution de ravitaillement, sur
  les mêmes règles : elle redevient valide dès qu'elle atteint une source
  suffisante. Si elle est encore en déficit à ce moment alors qu'elle est déjà
  affamée, elle pille automatiquement une infrastructure située sur sa case ;
  si le pillage est insuffisant ou impossible, elle perd autant de troupes
  qu'il en faut pour revenir à `s` et n'est plus affamée. Si `s = 0`, elle
  disparaît ; ses nobles meurent avec elle (personne ne peut les capturer) et sa case garde son contrôleur.
- La projection affiche pour chaque armée à risque sa valeur ravitaillée, la
  perte attendue et, pour une armée déjà affamée, l'infrastructure qu'elle
  pillera et si ce pillage la nourrit.

La projection de ravitaillement affichée au joueur (`/supply`) applique les
calamités de la saison en cours et les cartes bonus de son brouillon sur les
positions et le contrôle actuels, comme si les armées ne bougeaient pas d'ici
la résolution ; les cartes des autres joueurs, inconnues, n'y figurent pas.

Les stocks peuvent exister sur toute case pendant les tours d'action, notamment
après un transfert. En hiver, chaque village et chaque château hors capitale
conserve 1 R et rapatrie le reste vers la capitale de son fief ; le stock de
la capitale est ensuite distribué, 1 R à la fois, aux châteaux, villages et
dépôts vides de la grille, du plus proche au plus éloigné ; les stocks d'un
château, d'un village, d'un moulin ou d'un dépôt de vivres sont alors conservés
à `ceil(stock / 2)`, et les autres sont perdus. Les stocks hors château et village ne paient pas les investissements
d'hiver.

## Périmètre

Les changements de règles qui touchent les stocks, les rations, la famine ou la
production doivent être rattachés au milestone v1 ou au thème
[`economie.md`](economie.md), sans réintroduire une notion de délai de
transmission.
