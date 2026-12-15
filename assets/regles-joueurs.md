# Règles du jeu — Crown & Borough

Crown & Borough est un jeu de stratégie médiévale au tour par tour, sur une
carte de territoires. Chacun écrit ses ordres en secret, puis tout le monde
est résolu **en même temps**, saison après saison. Les nombres cités viennent
de la configuration du serveur ; en cas de doute, c'est le moteur qui fait
foi.

---

## L'essentiel pour gagner

![La carte et le poste de commandement au printemps](/rules/fr/overview.webp)

- **On gagne avec des titres.** Chaque fief, la couronne et la papauté
  rapportent 1 point d'influence. Les territoires, les armées et l'or ne
  rapportent rien par eux-mêmes : ils servent à fonder et à tenir des fiefs.
- **Atteins l'objectif avant la fin.** La partie s'arrête dès qu'un joueur, ou
  un couple allié, atteint son objectif d'influence. Sinon, c'est le meilleur
  score à la dernière année qui l'emporte.
- **Tes nobles donnent les ordres.** Chaque noble écrit une seule chaîne
  d'ordres par saison pour l'une de tes armées. Plus tu as de nobles, plus tu
  peux agir.
- **Une grosse armée coûte très cher.** Le coût en vivres double à chaque
  troupe supplémentaire, et une armée coupée de son ravitaillement s'affame.
- **L'hiver, on bâtit.** Pas de combat en hiver : on y construit, on fonde des
  fiefs, on marie ses nobles et on élit évêques, pape et roi.
- **Le mariage est une arme.** Un mariage de tête unit deux maisons pour une
  victoire commune ; les autres mariages t'apportent l'influence des titres de ton
  conjoint.

---

## 1. Une année en quatre saisons

Une partie dure de 1 à 50 années (10 par défaut). Chaque année compte quatre
tours : **printemps, été, automne** (les saisons d'action) et **hiver**.
L'interface affiche l'année historique `1000 + année`.

**L'appel aux candidatures.** Quand, au début de l'hiver, une élection (évêché,
conclave ou trône) est ouverte et qu'au moins un noble peut s'y présenter, un
tour supplémentaire s'insère entre l'automne et l'hiver. C'est un vrai tour :
il a son échéance et se résout tout seul à l'échéance. Mais il ne compte ni
parmi les tours, ni parmi les années ou les saisons de la partie ; il porte la
saison et l'année de l'hiver qu'il précède. Sa feuille ne contient que des
lignes de candidature `K E`, `K P` et `K R` : ni chaîne, ni carte, ni autre
ordre. Les candidatures sont publiques à tous et définitives : elles ne se
retirent pas. Le chat reste ouvert pour négocier les voix. Une maison sans noble
éligible n'a pas besoin de sceller, mais elle est prévenue du tour (avec son
nombre de voix dans les élections convoquées si tu as activé les
notifications). Voir la section 7 pour les élections.

**Mise en place.** Une partie réunit de 2 à 12 joueurs. Chacun démarre avec :

- une **capitale** : un château sur un territoire non montagneux, avec
  {{starting_resources}} R de stock et une armée de {{starting_troops}}
  troupes ;
- {{starting_nobles}} nobles libres ;
- {{starting_outposts}} avant-postes d'une troupe sur des territoires voisins.

**Une saison d'action**, c'est :

1. tu écris une chaîne d'ordres par noble, et tu joues tes cartes ;
2. le moteur résout tout le monde ensemble : soutiens, combats, mouvements,
   retraites et transferts ;
3. le contrôle des territoires est mis à jour ;
4. le ravitaillement est calculé sur ces positions finales : revenus,
   production, rations et famine ;
5. chacun reçoit son rapport de tour.

**Les ordres de ta maison** ont trois états, visibles de tous les joueurs
maison par maison :

| État | Sens |
|---|---|
| **En attente** | tu n'as rien enregistré ni scellé ce tour-ci |
| **Esquissé** | une esquisse est enregistrée sur le serveur ; tu la retrouves après un rafraîchissement ou depuis un autre appareil |
| **Scellé** | tes ordres sont scellés : seuls des ordres scellés sont lus par la résolution et comptent pour dire que ta maison a joué |

- **Enregistrer l'esquisse** garde tes ordres tels quels, même incomplets ou
  invalides, sans rien vérifier. Rien n'est enregistré automatiquement.
- **Sceller les ordres** les vérifie : une erreur les fait refuser en entier
  (voir plus bas). Tu peux resceller par-dessus des ordres déjà scellés.
- **Rompre le sceau** rend tes ordres scellés à l'état d'esquisse, intacts, tant
  que le tour n'est pas résolu et, si la partie a un rythme, que son échéance
  n'est pas passée : ils ne sont plus lus par la résolution tant que tu ne les
  as pas rescellés.
- Seul toi lis le contenu de ton esquisse ; les autres joueurs voient
  uniquement l'état de ta maison.
- Quand le tour est résolu, les esquisses non scellées sont écartées. Si
  l'hôte déclenche la résolution avant que tout le monde ait scellé, ou si
  l'échéance du tour arrive, ton esquisse est scellée à ta place, mais
  seulement avec ses lignes valides : une chaîne invalide est écartée tout
  entière, une ligne invalide de ta feuille d'hiver ou de tes ordres spéciaux
  est écartée seule. Si rien de valide ne reste, ou si tu n'as rien enregistré
  (En attente), ta maison joue sans ordres ce tour-ci. Ce qui est écarté
  apparaît dans le rapport du tour, en erreur, dans un bloc « Ordres écartés »
  que seule ta maison lit : chaque chaîne ou ligne écartée avec la raison, ou
  ton esquisse entière si rien n'a pu être lu. Le rapport nomme aussi, pour
  tous les joueurs, les maisons qui n'avaient aucun ordre scellé à la
  résolution (« Sans ordres ce tour ») ; leurs ordres n'ont pas été lus.

**Le rythme de la partie.** Le créateur peut donner un rythme à la partie, que
tous les joueurs connaissent dès l'invitation. Dans tous les cas, un tour se
résout dès que toutes les maisons ont scellé, et l'hôte peut forcer la
résolution à tout moment. Sans rythme, la partie n'a pas d'échéance. Avec un
rythme, chaque tour a une **échéance**, affichée à tous avec le temps restant :

- **Quotidien** : une heure fixe (par exemple 18:00, dans le fuseau horaire du
  créateur), tous les 1 à 7 jours. L'échéance est la prochaine occurrence de
  cette heure. Si un tour est résolu avant son échéance (tout le monde a scellé,
  ou l'hôte a résolu), et pour le premier tour de la partie, la prochaine
  occurrence est sautée : l'échéance du tour suivant est celle d'après.
- **Glissant** : une durée maximale par tour, de 1 heure à 30 jours, comptée
  depuis le début du tour.

À l'échéance, la résolution est forcée : les esquisses sont scellées à la place de leurs auteurs, les
maisons En attente jouent sans ordres, puis le tour est résolu par le serveur,
sans que personne ait besoin d'être connecté. Si toutes les maisons scellent
avant l'échéance, le tour est résolu aussitôt. Une fois l'échéance passée, la
résolution automatique est engagée (l'interface l'indique) : tu ne peux plus
enregistrer l'esquisse, sceller les ordres ni rompre le sceau.

**L'hiver** est une trêve : pas de chaîne, pas de mouvement, pas de combat.
Tu y investis, tu y gères tes nobles et tes titres (section 5).

**Ce qui est public, ce qui est secret.** La carte, les armées, les stocks,
les infrastructures et la position des nobles sont visibles par tous. Tes
**intentions** restent secrètes : en ligne, seuls les participants d'une
chaîne ou d'un combat en voient le détail. Les autres ne voient que le
résultat.

> L'annexe D déroule un tour complet sur un exemple.

---

## 2. Commander : nobles et chaînes

### La chaîne d'ordres

Une **chaîne** est une suite d'ordres écrite à l'avance pour **une armée
entière**. Chaque noble libre ou otage en émet **une par saison**, pour
n'importe quelle armée de son joueur, même éloignée. L'interface ajoute
d'elle-même le nom du noble en tête : tu n'écris que les lignes d'ordres, une
par ligne, sous la forme `POSITION SYMBOLE [cibles]`.

![Deux chaînes en saisie, et leurs flèches sur la carte](/rules/fr/chain.webp)

- **Une ligne par saison.** Une armée exécute une seule ligne à chaque saison
  d'action : avec `ROS A BOI` puis `BOI A ATL`, elle atteint BOI cette saison
  et ATL la suivante. La chaîne reste attachée à l'armée jusqu'à son terme.
- **single ou loop.** Une ligne simple casse la chaîne si elle échoue. Une
  ligne entre parenthèses, `(…)`, reste sur son ordre jusqu'à ce qu'il soit
  accompli, puis la chaîne passe à la ligne suivante. Un ordre qui échoue est
  retenté ; un pillage se répète tant que la case porte une infrastructure
  pillable.
- **Une nouvelle chaîne remplace l'ancienne.** Si deux de tes nobles visent la
  même armée la même saison, aucune des deux chaînes n'est reçue.
- **Sans chaîne, l'armée est « Sans Ordre ».** Elle reste sur place et se
  défend normalement.
- **Les erreurs sont refusées d'emblée.** Des ordres erronés (syntaxe,
  cases non adjacentes, etc.) ne peuvent pas être scellés : ils sont rejetés
  en entier, avec la ligne à corriger. L'interface les signale pendant la
  saisie.
- **Les avertissements ne bloquent rien.** L'interface signale aussi un ordre
  accepté qui ne s'exécutera pas comme écrit : armée affamée qui attaque,
  soutient ou transfère, pillage sans cible, transfert sans destinataire,
  manœuvre invalide, attaque d'une de tes armées qui reste en place, soutien qui n'apporte rien à l'une de tes armées, ou
  chaîne qui en remplace une en cours. Une chaîne en cours dont l'ordre ne peut
  plus s'exécuter ce tour-ci est signalée de la même façon : envoie un nouvel
  ordre à l'armée, sinon elle risque de perdre sa chaîne. Un soutien à l'armée
  d'un autre joueur n'est rappelé que par une note, sauf si tu lis sa chaîne parce qu'un de ses nobles est ton otage : le soutien est alors jugé comme pour tes propres armées.

### Les ordres

| Ordre | Syntaxe | Effet |
|---|---|---|
| Attaque | `XXX A YYY` ou `XXX A YYY n` | Entre sur `YYY`, de l'autre côté d'une frontière simple, en combattant si besoin. Avec un noble libre à la tête de l'armée, `n` troupes peuvent être sacrifiées pour renforcer l'attaque (voir ci-dessous). |
| Soutien défensif | `XXX S YYY` | Renforce l'armée qui reste sur `YYY`. |
| Soutien offensif | `XXX S YYY - ZZZ` | Renforce l'attaque de `YYY` vers `ZZZ`. |
| Manœuvre | `XXX M DEST1 DEST2 …` | Déplace pacifiquement l'armée, la répartit entre des destinations ou la garde sur place, sans combattre (voir ci-dessous). |
| Pillage | `P XXX` | Dégrade l'infrastructure de la case et rapporte {{pillage_bonus}} R. En boucle, `(P XXX)` pille chaque saison tant que la case porte une infrastructure pillable, puis la chaîne passe à l'ordre suivant. |
| Transfert | `XXX T YYY N` | Envoie `N` R à un nœud ou à une armée à portée de ta grille. |

L'essentiel à retenir :

- **Une attaque** vise une case voisine par une frontière simple ; **une
  manœuvre** une case voisine par une frontière simple, un marais ou un lac.
  Une manœuvre ne combat jamais : le groupe qui arrive sur une case disputée
  est renvoyé sur la case de départ.
- **Un soutien** renforce une armée de n'importe quel joueur. Le soutien
  défensif ne compte que si l'armée soutenue reste sur sa case et n'attaque
  pas. Une attaque contre l'armée qui soutient, venue d'ailleurs que de la
  cible, **coupe** le soutien. Un soutien en boucle, `(XXX S YYY)`, ne
  s'arrête pas sur un échec : un soutien défensif reste actif tant que l'armée
  soutenue est sur `YYY`, même si le soutien est coupé ou sans effet ou si le
  temps est mauvais, et la chaîne passe à l'ordre suivant dès que l'armée
  soutenue a quitté `YYY` (partie, délogée ou détruite). Un soutien offensif en
  boucle attend l'attaque soutenue jusqu'à ce qu'elle réussisse, ou que l'armée
  soutenue ait quitté `YYY`.
- **Une manœuvre** déplace une armée, ou la répartit en groupes, sans combattre : chaque
  destination est écrite `TER/N` (N troupes) ou `TER+` (toutes les troupes
  restantes), `TER` seul valant `TER/1`. Les troupes non affectées restent sur
  place. Ses groupes ne partent qu'à la fin du tour ; l'armée garde pendant ce
  temps la force de ses seules troupes restantes. La chaîne suit le groupe de la
  dernière destination listée. `BRI M ATL+` envoie toute l'armée à ATL, `BRI M BRI+`
  la garde sur place. Une chaîne démarre son attaque plus tard en gardant
  d'abord l'armée sur place : `BRI M BRI+`, `BRI M BRI+`, `BRI A ATL` attaque
  ATL au troisième tour.
- **Un transfert** envoie des ressources à un château, un village ou un dépôt
  de vivres, ou à une armée d'un autre propriétaire, à {{supply_range}} cases ou
  moins de ta grille (la grille du destinataire compte aussi quand elle est à
  {{supply_range}} cases ou moins de la tienne). Le chemin le plus court est
  calculé dès la saisie et dessiné sur la carte ; le transfert s'exécute après
  les combats et les manœuvres. Une armée qui n'est ni la tienne ni celle du
  destinataire et qui tient une case du chemin intercepte le convoi : les R sont
  posés sur la première case ainsi tenue, où ils forment un stock ordinaire. À
  la saisie, un avertissement (non bloquant : l'armée peut bouger) signale une
  armée tierce qui tient déjà une case du chemin. Le rapport de tour détaille
  chaque transfert : montant débité et crédité, case d'interception et maison
  qui la tient, ou raison de l'échec. Le destinataire et la maison qui tient la
  case d'interception en voient l'arrivée. Une armée qui transfère ne fait
  rien d'autre ce tour-là.
- **Une manœuvre n'est pas annulée par une attaque** sur sa case de départ :
  ses troupes restantes défendent la case, celles qui partent ne comptent pas.

Les détails (nobles dans une manœuvre, plafonds de transfert, cas limites)
sont en annexe C.

---

## 3. Combattre

### Les frontières

Chaque frontière entre deux territoires a un type, visible sur la carte, qui
décide ce qui la traverse :

| Frontière | Attaque | Soutien | Manœuvre |
|---|---|---|---|
| Simple | oui | oui | oui |
| Marais | non | oui | oui |
| Lac | non | non | oui |
| Montagnes | non | non | non |

- **L'attaque** (`A`) ne passe que par une frontière simple.
- **Le soutien** passe aussi par un marais. Il vaut pour les soutiens, mais
  aussi pour la retraite, le ravitaillement, le
  recrutement d'une troupe, la protection contre la peste, les moulins et les
  fiefs : un fief ne s'étend ni à travers un lac ni à travers des montagnes.
- **La manœuvre** (`M`) est la seule à traverser un lac.
- Deux territoires qui ne se touchent que par un point sont reliés par un lac
  (seule la manœuvre le traverse : un raccourci) ou par des montagnes (rien ne
  passe).

Dans la suite, « voisin » désigne un territoire joint par le soutien (frontière
simple ou marais) ; l'attaque et la manœuvre précisent leur propre voisinage.

### Qui l'emporte

Une case ne porte jamais qu'une seule armée. Sa **force** se calcule ainsi :

- sa **taille** en troupes ;
- **+{{noble_command_bonus}}** si un de tes nobles libres est sur sa case ;
- **+ chaque soutien**, qui pèse la taille de l'armée qui soutient (avec le
  même bonus de noble) ;
- en défense seulement, **+{{castle_defense_bonus}}** pour un château ou un
  village fortifié actif, et **+{{city_defense_bonus}}** pour une cité, le
  château d'une capitale de fief.

**La plus forte l'emporte, à condition d'être seule en tête.** Une égalité au
sommet produit un statu quo : personne n'entre.

- Deux armées qui s'attaquent mutuellement : la plus forte déloge l'autre.
- Des attaques en cercle (A→B, B→C, C→A) réussissent toutes si rien ne s'y
  oppose.
- Une attaque contre ta propre armée qui reste en place se résout comme
  n'importe quelle autre : si elle est strictement la plus forte, l'armée
  attaquée est délogée et bat en retraite. Deux de tes armées qui s'attaquent
  mutuellement échouent toutes les deux.

### Battre en retraite

L'armée vaincue recule en entier vers une case voisine, dans cet ordre de
préférence :

1. une case vide **ancrée** chez toi : un membre de l'un de tes fiefs, ou ta
   capitale ;
2. une autre case vide, sans château actif, qui n'a pas été attaquée ce
   tour ;
3. une de tes armées voisines, qui l'absorbe : l'armée hôte gagne `N − 1`
   troupes (1 si l'armée vaincue n'en compte qu'une), donc une troupe se perd
   dans la fusion. Les armées qui ne sont pas affamées passent en premier,
   puis la plus petite.

Sans destination possible, l'armée est **détruite**. Ses nobles sont alors
capturés par l'armée ennemie présente, et deviennent ses otages.

> **Astuce.** Un fief offre toujours un repli sûr, même sur une case
> combattue ce tour-ci. Les tie-breaks complets sont en annexe C.

### Contrôle et occupation

- **Hors fief, le contrôle est éphémère.** Une case est à toi tant qu'une de
  tes armées y stationne. Dès qu'elle part, la case redevient neutre.
- **Un fief est solide.** Ses membres restent à toi même si une armée ennemie
  s'y arrête : elle les **occupe** sans les prendre. Seule la conquête de la
  **capitale du fief** fait tomber tout le fief d'un coup, et seule une armée
  qui porte un **noble libre** la conquiert (voir « Les fiefs »). Une armée
  sans noble occupe la capitale sans la prendre.
- **Une case occupée par l'ennemi** coupe ta grille de ravitaillement et
  n'accepte aucun investissement d'hiver. Ses stocks restent sur place : tu n'y
  as plus accès, l'occupant peut les consommer. Dans un fief, elle ne verse
  plus de rente.
- **Ta capitale** reste à toi, même vide.

### Les nobles au combat

Les nobles suivent leur armée dans tous ses mouvements. Ils ne comptent ni
dans les pertes ni dans le ravitaillement. Le bonus de commandement ne vient
que d'un noble **présent** sur la case : commander à distance n'en donne
aucun.

---

## 4. Nourrir ses armées

### Le coût d'une armée

Le ravitaillement est calculé **à la fin de chaque saison d'action**, jamais
en hiver. Une armée de `N` troupes demande `{{cost_base}}^(N − 1)` rations :

| Taille | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Rations | {{army_cost.1}} | {{army_cost.2}} | {{army_cost.3}} | {{army_cost.4}} | {{army_cost.5}} |

### D'où vient la nourriture

1. **Le terrain de la case** nourrit l'armée qui s'y trouve : plaine
   {{ration_terrain.plain}}, forêt {{ration_terrain.forest}}, colline
   {{ration_terrain.hill}}, montagne {{ration_terrain.mountain}}, marécage
   {{ration_terrain.swamp}}.
2. **Le reste vient de ta grille.** Ta grille est l'ensemble de tes
   **nœuds** (châteaux et villages actifs, dépôts de vivres, capitale hors fief)
   reliés entre eux. Un territoire nu ou qui ne porte qu'un moulin n'est pas un
   nœud. Une armée n'est jamais un nœud. Deux nœuds sont reliés par une chaîne
   d'au plus **{{supply_range}} cases** de territoires adjacents, quel que soit
   leur contrôleur. Seul un territoire occupé par une armée qui n'est pas la
   tienne (armée d'un autre joueur ou armée neutre) coupe la chaîne, et la même
   armée arrête la portée. Une armée située à
   **{{supply_range}} cases** ou moins d'un nœud puise dans **tous les stocks de
   la grille**, du plus proche au plus lointain ; la portée est la même depuis
   chaque nœud. Un nœud que l'ennemi occupe reste ton nœud, mais n'appartient
   plus à aucune grille ; un château, un village ou un dépôt que l'une de tes armées occupe en terre ennemie est aussi un nœud à toi. Une armée mange d'abord le stock de la case
   qu'elle contrôle.

![Fiche d'un territoire : ressources, armée, nobles présents](/rules/fr/territory.webp)

Sélectionne une armée ou une source pour voir sa ligne ou sa zone de
ravitaillement. Les calques « Grille » et « Lignes de ravitaillement » de la
légende montrent la grille de chaque joueur et, pour chaque armée, d'où vient sa
ration ; la ligne, en points, finit sur l'icône de l'armée : les points pleins disent que l'armée est ravitaillée, les points creux qu'elle manque de rations (pastille « reçu/demandé » en rouge et pain barré), des points gris fins qu'elle n'a pas besoin de ravitaillement, et une ligne coupée est interrompue de part et d'autre de l'armée adverse, avec une barre à chaque bout. La couleur ne désigne que la maison. Le résumé du trésor affiche le risque de famine prévu.

### Revenus et production

- **Rente seigneuriale.** Chaque saison d'action, un territoire de ton fief
  rapporte {{seigneurial_rent}} R, +1 R s'il porte un village, +1 R s'il est la
  capitale du fief. Elle est versée directement **sur la capitale du fief** :
  on ne peut pas l'intercepter. Un territoire de fief occupé par l'ennemi ne
  verse aucune rente tant que l'occupation dure ; si un adversaire occupe la
  **capitale du fief**, la rente de tout le fief est perdue. Elle est doublée
  par la taxe seigneuriale et par une Récolte abondante, supprimée par la
  calamité Mauvaise récolte.
- **Revenu d'occupation.** Un territoire occupé par une de tes armées rapporte
  {{seigneurial_rent}} R (+1 R s'il porte un village) à ta capitale, **si un de
  tes nobles** est présent sur la case. Il vaut aussi pour un territoire de
  fief adverse ou une capitale ennemie que tu occupes ; il ne s'ajoute pas à la
  rente d'un territoire de ton propre fief. Ta capitale hors fief rapporte sans
  noble tant qu'aucune armée adverse ne l'occupe. Il n'est pas doublé par la
  taxe ; il est doublé par une Récolte abondante et supprimé par la calamité
  Mauvaise récolte.
- **Production.** Villages et moulins produisent chaque saison d'action, **dans
  leur propre stock**, sans rejoindre aucune capitale. Elle est doublée par
  le Beau temps et supprimée par la calamité Mauvais temps. Les stocks font
  partie de la production : ils ne se déplacent que pour nourrir une armée, par
  un ordre de transfert (`T`) ou en hiver. Quand une armée occupe un territoire,
  elle peut consommer ou expédier le stock qui s'y trouve, quel qu'en soit le
  propriétaire ; il ne migre pas en hiver, et le propriétaire du territoire n'y
  a plus accès tant que l'occupation dure.
  - **Villages.** Un village a un niveau de 0 (ruine) à {{village_max_level}}.
    Il produit {{village_production}} R par niveau.
  - **Moulins.** Un moulin de niveau `N` produit `N` R. Il verse sa production
    au village le plus proche, sinon au château le plus proche, **hors ruines**,
    à moins de {{supply_range}} cases, à condition qu'il soit de même allégeance
    (à toi, ou neutre pour un moulin neutre). Sinon il la garde sur sa propre
    case. La dîme la détourne.

### La famine

Une armée qui manque de rations est **affamée** jusqu'au ravitaillement
suivant. Sa **valeur ravitaillée** `s` est la plus grande taille qu'elle
aurait pu nourrir. Une armée affamée :

- se défend à la force `s − 1`, sans bonus de noble ;
- **ne peut ni attaquer, ni soutenir, ni transférer** (elle peut recevoir un
  transfert) ;
- peut être visée par une carte Révolte (section 8).

Si elle a encore faim au ravitaillement suivant, elle pille d'abord
l'infrastructure de sa case. Si ce n'est pas assez, elle **perd des troupes**
jusqu'à revenir à `s`. À `s = 0`, elle disparaît et ses nobles meurent avec
elle.

> **Bon à savoir.** Tu as toujours une saison complète pour réagir :
> rapproche l'armée d'une source, divise-la, ou envoie-lui des vivres. Les
> groupes nés d'une manœuvre restent affamés jusqu'au ravitaillement
> suivant, mais chacun, plus petit, se nourrit plus facilement.

### Infrastructures et pillage

Une case porte une seule infrastructure. Un château, un village fortifié et un
dépôt de vivres ne fonctionnent que s'ils sont **actifs** : membres d'un fief,
capitale d'un joueur, ou tenus par une armée. Sinon ils sont **inertes**.

| Infrastructure | Rôle | Si elle est pillée |
|---|---|---|
| Château | Défense +{{castle_defense_bonus}}, source, reçoit la rente de son fief s'il en est la capitale | Il tombe en ruine |
| Village | Produit {{village_production}} R par niveau dans son stock, +1 R à la rente de son territoire | Il perd 1 niveau (0 = ruine) |
| Village fortifié | Comme un village, plus la défense d'un château | Sa muraille tombe |
| Moulin | `N` R par saison | Il perd 1 niveau, et disparaît au niveau 1 |
| Dépôt de vivres | Case de la grille, reçoit une ressource à la répartition d'hiver | Il disparaît |

Une ruine ne peut pas être pillée et ne produit rien. Le stock d'une
infrastructure pillée s'ajoute au butin du pilleur.

---

## 5. L'hiver : bâtir et investir

![Le panneau des ordres d'hiver](/rules/fr/winter.webp)

L'hiver, tu remplis une feuille d'ordres directs, sans chaîne. Les principaux
investissements :

| Pour… | Ordre | Coût |
|---|---|---|
| Recruter une troupe | `R T XXX` | {{costs.troop}} R |
| Licencier une troupe | `D T XXX` | gratuit |
| Construire ou améliorer un moulin | `C M XXX` | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} R |
| Construire un château, ou fortifier un village | `C C XXX` | {{costs.castle}} R |
| Construire un dépôt de vivres | `C D XXX` | {{costs.supply_depot}} R |
| Fonder un fief | `T F NNN XXX YYY ZZZ…` | {{costs.fief_per_territory}} R par territoire |
| Scinder un fief | `T F NNN XXX YYY ZZZ…` sur des territoires d'un de tes fiefs | {{costs.split_per_territory}} R par territoire détaché |
| Annexer un territoire à un fief | `T X NNN XXX YYY` | {{costs.annex_per_territory}} R |
| Monter un fief d'un rang | `T R NNN XXX` | {{costs.rank_per_territory}} R par territoire |
| Renoncer à une prétention | `T C HHH` | gratuit |
| Renoncer à un titre exilé ou usurpé | `T D NNN XXX` | gratuit |
| Désigner ta capitale | `E C XXX` | gratuit |
| Envoyer des R à un autre joueur | `G XXX YYY N` | gratuit |

La liste complète est en annexe B. Ce qu'il faut savoir :

- **On paie avec les stocks les plus proches de la cible.** Le coût est pris sur
  le stock de la case visée, puis sur les sources de la grille qui porte
  ou atteint la cible (avec ou sans capitale) par distance croissante ; un nœud
  d'une autre grille ne paie rien, et un ordre de construction ou de recrutement
  dont la cible est hors de toutes tes grilles est refusé. La
  dernière ressource d'un village ou d'un château n'est prise qu'en dernier
  recours. Si le total ne suffit pas, l'ordre est refusé sans rien prélever.
- **On ne bâtit que chez soi.** Le territoire doit être contrôlé par toi, et
  non occupé par l'ennemi.
- **Les dons passent en premier.** Tous les ordres `G` sont payés avant les
  autres ordres de gestion, et les R donnés n'arrivent qu'une fois tous les `G`
  payés : un don finance les dépenses de son destinataire, mais ne peut pas
  être redonné le même hiver.
- **Les stocks rejoignent la capitale, puis fondent.** Chaque village et chaque
  château hors capitale garde 1 R ; le reste part vers la capitale de son fief
  (ou vers ta capitale hors fief) s'il est dans la même grille ; un château ou un
  village que ta grille ne relie pas à sa capitale, ou un village en ruine, garde son stock. Le stock de la capitale est ensuite distribué,
  1 R à la fois, aux châteaux, villages et dépôts vides de ta grille, du plus
  proche au plus éloigné, pour que chacun garde une ressource (jusqu'à ce que la
  capitale n'ait plus que 1 R). Chaque château, village, moulin et dépôt ne garde
  enfin que son stock divisé par {{winter_stock_divisor}}, arrondi au supérieur
  (5 R deviennent 3 R). Un territoire occupé par l'ennemi ne reçoit ni ne
  rapatrie rien, pas plus qu'un nœud hors de la grille de la capitale.
- **La carte montre la dépense.** Chaque stock débité porte une étiquette
  `-X (Y)` (`X` R dépensées, `Y` numéro de la ligne d'ordre), et la feuille
  d'ordres écrit `X/Y R dépensées · reste Y-X R en stock` ; deux sections repliables
  détaillent qui paie chaque ligne et ce que devient chaque stock en fin d'hiver
  (rapatriement, répartition, moitié arrondie au supérieur).
- **La prospérité naît des pertes.** Chaque tranche de
  {{prosperity_loss_threshold}} R perdue pendant l'hiver, sur toute la carte,
  fait naître ou grandir un village près de là où le stock a été perdu.
- **Le plafond de troupes borne ton armée.** Tu entretiens au plus
  {{troop_cap.per_noble}} troupes par noble, plus {{troop_cap.per_territory}} par
  territoire de tes fiefs ou de ta capitale (occupé ou non), plus un bonus par
  fief selon son rang ({{troop_cap.fief_rank.barony}} pour une baronnie,
  {{troop_cap.fief_rank.county}} pour un comté,
  {{troop_cap.fief_rank.marquisate}} pour un marquisat,
  {{troop_cap.fief_rank.duchy}} pour un duché), plus la garde du roi
  ({{troop_cap.king_guard}}), de la reine ({{troop_cap.queen_guard}}) et du pape
  ({{troop_cap.papal_guard}}) quand ta maison les possède et qu'ils ne sont pas
  au cachot. Les otages comptent pour
  leur maison, les nobles au cachot ne comptent pour personne ; une régente
  cumule la garde de la reine et celle du roi. Une troupe de plus que le plafond
  ne se recrute pas (`R T` est refusé, `troop_cap_reached`). Le compteur
  `troupes/plafond` s'affiche dans la barre de trésorerie et sur la feuille
  d'hiver, où il se met à jour pendant la saisie.
- **Les troupes en trop sont marquées, puis disparaissent.** Si ton total
  dépasse le plafond au début de l'hiver (un noble mort ou emprisonné, un fief
  perdu), les troupes en excès sont marquées sur la carte, visibles de tous. Tu
  peux relever le plafond pendant l'hiver (recruter un noble avec `R N`, fonder ou
  annexer un territoire, jouer une dignité royale ou papale) ou licencier toi-même
  avec `D T XXX` (une ligne par troupe, sans remboursement ; la dernière troupe
  d'une armée commandée par un noble libre ne se licencie pas) : tu peux ainsi
  licencier d'un côté puis recruter de l'autre, dans l'ordre de la feuille. Sur
  la carte, la pastille « −n » d'une armée suit ta feuille (ce qui serait encore
  démobilisé), une pastille « +X » ou « −X » résume les recrutements et
  licenciements d'un territoire, et la feuille liste les armées concernées. À la
  fin de l'hiver, les troupes encore en excès disparaissent, sans devenir
  neutres. On les prend dans cet ordre : d'abord les armées sans noble, les plus
  éloignées de ta grille de ravitaillement d'abord, puis les plus éloignées de la
  capitale de leur fief, puis de ta capitale, puis par trigramme du territoire ;
  les armées commandées par un noble ne viennent qu'ensuite et gardent toujours une
  troupe.

Les candidatures aux élections ne se déclarent pas sur la feuille d'hiver mais
pendant l'appel aux candidatures, qui la précède (section 1). L'hiver ne reçoit
que les votes : une ligne `K` y est refusée.

Les ordres d'hiver se résolvent par étapes, dans un ordre fixe : sanctions du
pape, ordres royaux, gestion, enquêtes et procès déposés, dissolutions,
mariages, élections, investiture, fin d'hiver, puis les jugements et les
assassinats. Le détail est en annexe B.

---

## 6. Nobles, fiefs et couronne

<a id="rules-noble-deck"></a>

### Le deck de nobles

Les nobles se piochent dans un **deck commun** à tous les joueurs, qui mêle
des cartes de noble (un prénom, un sexe) et des cartes de dignité.

- **Piocher** : `T N`, une fois par tour d'action (dans le champ des cartes
  spéciales).
- **Recruter** : `R N CCC XXX` fait apparaître le noble de la carte `CCC` sur
  `XXX`, qui doit être un château ou un village à toi, avec une de tes armées.
  Le noble peut donner des ordres à partir de la saison suivante. Il arrive
  avec l'armée : si cette armée reçoit un ordre de déplacement (manœuvre
  comprise) la même saison, le noble la suit, selon ses marqueurs de noble
  s'il en a, sinon jusqu'au dernier territoire de la manœuvre. Avec
  `R N CCC XXX EON`, tu joues en même temps la carte du Chevalier d'Éon :
  `CCC` doit être une dame, qui apparaît sous une identité masculine (voir
  « Les dignités »).
- **Plafond** : tu possèdes au plus {{noble_limit}} nobles vivants. Chaque
  bâtard relève ce plafond de 1, jusqu'à {{noble_limit_max}}.
- **Main** : {{special_orders.hand_limit}} cartes au plus, tous decks
  confondus. `D C CCC` défausse une carte.

Les cartes de noble (`R N`), de prétention (`C N`) et de dignité (`D N`) se
jouent en toute saison : au printemps, en été et en automne, tu les écris dans
la zone des ordres spéciaux ; en hiver, sur la feuille d'hiver. Elles prennent
effet au début du tour, avant les mouvements.

### Otages et prisonniers

Un noble capturé devient **otage** de l'armée qui l'a pris. Un bâtard va
directement au **donjon**. En hiver, le geôlier peut basculer un prisonnier
entre otage et donjon (`O N` / `P N`), le céder ou le rendre (`H N`).

- Un **otage** peut toujours émettre une chaîne pour son joueur, mais son
  geôlier la lit.
- Au **donjon**, il ne commande rien, et ses dignités et ses titres
  religieux sont suspendus.

### Les fiefs

Un **fief** se fonde l'hiver avec `T F` : au moins 3 territoires contrôlés et
contigus, dont le premier, la **capitale**, porte un château. Son titre suit
sa taille : **baronnie** (3), **comté** (4), **marquisat** (5), **duché** (6
et plus). Le château de la capitale devient une **cité**.

- Un fief vaut **1 point d'influence**, quel que soit son rang.
- Ses membres restent à toi même occupés. Seule la conquête de sa capitale le
  fait tomber (section 3).
- Tu l'agrandis avec `T X` et le fais monter d'un rang avec `T R`, une fois
  par hiver.
- Tu peux le **scinder** avec `T F NNN XXX YYY ZZZ…` : le groupe détaché
  (3 territoires connexes ou plus, à l'exclusion de la capitale du fief) forme
  un nouveau fief dont `XXX`, un château, devient la capitale (une cité), pour
  {{costs.split_per_territory}} R par territoire détaché. Le nouveau fief doit
  avoir un titre strictement inférieur à celui du fief d'origine (un comté
  donne un fief de 3 territoires, un marquisat de 3 ou 4, un duché de 3 à 5),
  et le fief d'origine garde au moins 3 territoires connexes. Le titre du fief
  d'origine ne change pas.
- Si son titulaire meurt, le fief devient **vacant** et reste à ton joueur.
  Il produit et compte toujours. Désigne un nouveau titulaire avec `T A`,
  sinon le premier noble de ta lignée le reçoit en fin d'hiver. Un fief vacant
  conquis passe au conquérant, toujours vacant.

**Conquérir un fief.** Seule une armée qui porte un **noble libre** (ni otage ni
prisonnier) prend la capitale d'un fief ; sans noble, elle l'occupe. Le fief
passe tout entier à son joueur : le noble devient **usurpateur** et l'ancien
titulaire **exilé**, dont le titre est sans effet. Reprendre la capitale
avec une armée, noble ou non, restaure l'exilé. `T D NNN XXX` renonce
gratuitement à un titre exilé ou usurpé. Détails dans la FAQ.

**La ligne de succession** est l'ordre de recrutement de tes nobles, les
bâtards toujours en dernier. Un noble ne reçoit un titre que si les nobles
**du même sexe** placés avant lui détiennent déjà un titre au moins
équivalent. Le clergé ne bloque personne.

### Mariages et alliances

![L'arbre de lignée et alliances](/rules/fr/lineage.webp)

Deux nobles libres et célibataires, de sexe différent et de deux joueurs
différents, se marient l'hiver si **chaque joueur** écrit l'ordre :
`M N NNN MMM` d'un côté, `M N MMM NNN` de l'autre. Sans réciproque, le
mariage est refusé.

Un évêque, un cardinal ou le pape ne peut pas se marier tant qu'il garde son
titre. Les mariages se concluent avant les élections : un homme à la fois
fiancé (ordre réciproque) et candidat est marié d'abord, sa candidature est
écartée et les voix qui le soutenaient sont perdues.

Chaque mariage a un **poids** : celui de l'époux le plus faible, d'après son
rang dans la lignée et son titre, plus 1 pour chaque autre mariage entre les
deux mêmes maisons.

- **Le mariage de tête** est celui de plus grand poids pour les deux
  maisons. Il forme une **alliance complète** : les deux scores
  s'additionnent pour une **victoire commune**, mais aucune des deux maisons
  ne peut gagner seule.
- **Les autres mariages** sont des **mariages d'influence** : chaque maison
  gagne autant de points que les titres détenus par le conjoint de l'autre
  maison : 1 par fief dont il est titulaire, +1 s'il est roi.
- Le mariage d'un bâtard n'est pas une alliance.

La vue **Lignée et alliances** montre les familles, les mariages, les
prétentions, et propose un simulateur de victoire.

<a id="rules-claims"></a>

### Prétentions (Claims)

Un de tes nobles recruté pendant un mariage entre l'un des tiens et le noble
`CCC` d'un autre joueur peut réclamer les titres de `CCC` : `C N HHH CCC`, avec une
carte de prétention (`CLM`). À la mort de `CCC`, ses fiefs passent au premier
héritier vivant, du Claim le plus ancien au plus récent. Un Claim est public.

- Si la capitale du fief porte, à la mort de `CCC`, une armée avec un noble
  libre (garnison de l'ancien propriétaire comprise), ce noble usurpe le fief et
  l'héritier reçoit le titre **exilé** ; sinon l'héritier devient titulaire.
- `T C HHH` renonce gratuitement à un Claim : la carte retourne à la défausse.
  Détails dans la FAQ.

<a id="rules-dignities"></a>

### Les dignités

Une carte de dignité se joue avec `D N NNN CCC` sur n'importe quel noble, le
tien ou un autre ; la carte du Chevalier d'Éon fait exception : elle se joue
avec la carte de noble de la dame, au recrutement. Une dignité ne rapporte aucun point d'influence : elle vaut
par ses effets.

- **Le bâtard** (`BAS`) se joue sur tout noble. Il relève ton plafond de
  nobles, ferme la ligne de succession, ne peut pas être roi, et son mariage
  n'est pas une alliance.
- **Les dignités de dame** ne se jouent que sur une dame, qui en porte au plus
  une visible et une cachée. Une dignité **bloquée** interdit le mariage ; une
  dignité **libre** le permet.

| Dignité | Code | Mariage | Effet |
|---|---|---|---|
| D'Arc | `ARC` | Bloquée | +1 de force à l'armée qu'elle commande. |
| Châtelaine | `CTL` | Libre | Dans un château, après chaque résolution, révèle la chaîne en cours de chaque armée sur les fiefs du propriétaire du château ; la chaîne reste connue et est rafraîchie chaque tour jusqu'à ce qu'elle soit obsolète ; une chaîne qui se termine pendant la résolution est connue pour ce tour. |
| Abbesse | `ABB` | Bloquée | Liée à une région : révèle les chaînes émises dans cette région. |
| Herboriste | `HRB` | Bloquée | Protège de la peste sa case et ses voisines ; son armée mange 2 rations de moins. |
| Astrologue | `AST` | Libre | Montre 4 calamités à venir ; `D A NNN CAL` en raye une par hiver. |
| Chevalier d'Éon | `EON` | Libre (avec une femme) | Cachée : jouée avec la carte de la dame (`R N CCC XXX EON`), elle apparaît comme un homme ; toi seul connais son identité. Dans un château ou un village, révèle après chaque résolution la chaîne en cours de chaque armée de sa région (même mécanisme que la Châtelaine). |
| Correspondante | `COR` | Libre | Cachée : otage d'un joueur, révèle les ordres qu'il donne ce tour. |
| Espionne | `ESP` | Libre | Cachée : otage d'un joueur, elle te révèle toute sa main dans le rapport de tour (section « Mains vues par votre espionne »). |
| Empoisonneuse | `EMP` | Libre | Cachée : les armées adverses de sa région mangent 1 ration de plus. |
| Sorcière | `SOR` | Libre | Cachée : `D S NNN CAL` oriente une calamité vers sa région. |
| Enchanteresse | `ENC` | Libre | Cachée : `D E NNN CAL` écarte une calamité de sa région. |

Les dignités cachées ne sont connues que de leur joueur, jusqu'à ce qu'une
enquête, une capture ou un procès les révèle. Les règles fines de chaque
dignité sont en annexe C.

### La couronne

**Le roi** est un homme, non bâtard, qui ne peut pas être pape. La couronne
vaut **1 point d'influence**, en plus de ses fiefs. Le roi règne à vie et
garde ses pouvoirs s'il est otage. S'il est au donjon, la **reine** exerce
la régence à sa place.

- **Ordres royaux** (`W X`, `W R`, `W F`, `W G`) : autoriser l'annexion d'un
  territoire d'un autre fief, rendre gratuite une montée de rang ou une
  fondation de fief, octroyer un fief de la couronne. Chaque type sert au plus
  {{royal.orders_per_winter}} fois par hiver.
- **Rente royale** : 1 R par fief de la carte à chaque saison d'action ; la
  reine en touche la moitié.
- **Taxe royale** : la carte Impôts jouée par le roi sur un fief qui n'est pas
  le sien (section 8).

**Élire un roi.** Si le trône est vacant, que 3 nobles titrés au moins
peuvent voter et que le clergé peut oindre, une élection s'ouvre. Présente un
candidat avec `K R NNN` pendant l'appel aux candidatures (un homme, libre ou otage, détenteur d'un fief, non excommunié, ni évêque, ni cardinal, ni pape),
puis vote en hiver avec `V R NNN`, pour un candidat déclaré. Sans candidat déclaré, l'élection n'a pas lieu et le trône reste vacant. Chaque noble titré donne une voix à son joueur.
L'élu doit être seul en tête, avec **3 voix au moins**, dont l'**onction** :
deux voix d'évêques, ou une voix de cardinal ou de pape.

**À la mort du roi**, son premier héritier de Claim éligible reçoit la
couronne. Sinon, la reine assure la régence et le trône est vacant.

---

## 7. L'Église

![Le marque-page Royaume : pape, cardinaux et évêques](/rules/fr/realm.webp)

La carte est divisée en **évêchés**, les mêmes régions que celles des
calamités. La **papauté** vaut **1 point d'influence** ; les évêques et les
cardinaux ne rapportent aucun point, mais ils donnent des voix et des
pouvoirs.

### Évêques

Un évêché sans évêque ouvre une élection en hiver dès que **chacun de ses
villages et châteaux** est tenu par un joueur.

- **Candidature** : `K E NNN BBB` pendant l'appel aux candidatures, où `BBB` est
  le chef-lieu de l'évêché. Le candidat est un homme célibataire, non
  excommunié, libre ou otage (pas au cachot). Une seule candidature par
  élection et par joueur. Si un candidat se marie, est capturé ou est
  excommunié pendant l'hiver, sa candidature est écartée.
- **Vote** : `V E NNN BBB` en hiver, pour un candidat déclaré. Ton joueur pèse 1 voix par village ou château tenu dans
  l'évêché (2 pour le chef-lieu), plus 1 par évêque, 2 par cardinal, 3 pour
  le pape et 1 par abbesse de cet évêché.
- Le mieux placé l'emporte, s'il est seul en tête. Sinon, ou si personne ne
  s'est déclaré, le siège reste vacant jusqu'à l'hiver suivant ; le rapport le
  note.

### Cardinaux et pape

Un **cardinal** est un évêque promu, de deux façons : par la carte `CAR`
(`D N NNN CAR`), effective aussitôt, ou par l'enchère `N C NNN [R]`, effective
à la fin de l'hiver. Le prix minimum est de {{religion.cardinal_cost}} R, et tu
peux miser plus (`N C NNN 12`), une seule fois par hiver. Le nombre de cardinaux est plafonné selon le
nombre de joueurs : les mises les plus hautes obtiennent les places libres et
chaque gagnant paie sa propre mise. Si des mises égales se disputent la
dernière place, elles échouent toutes, sans rien payer, et la place reste
vacante.

Dès que 2 cardinaux sont en jeu et que le trône pontifical est vide, un
**conclave** s'ouvre. Les candidats sont des évêques ou des cardinaux
(`K P NNN`, déclaré pendant l'appel aux candidatures). Seuls les cardinaux votent
en hiver, avec une voix chacun (`V P NNN`), pour un candidat déclaré.
L'élu doit obtenir **plus de la moitié** de tous les cardinaux.

Les votes sont publics : le rapport d'hiver donne, pour chaque élection, les
voix de chaque candidat et, pour chaque maison qui détient des voix, le candidat
qu'elle a choisi (ou l'absence de vote).

Un titre gagné en hiver ne sert qu'à partir de l'hiver suivant. Un titre
religieux se perd à la mort ou par excommunication, jamais par capture.

### Les pouvoirs de l'Église

| Pouvoir | Qui | Ordre | Effet |
|---|---|---|---|
| Excommunier / lever | Pape | `X E NNN` / `X L NNN` | Prive le noble de vote et de candidature ; un évêque ou un cardinal perd son titre. Une par hiver, un excommunié à la fois par joueur. |
| Enquêter | Cardinal ou pape | `Q HHH NNN` | Révèle à tous la dignité cachée de `NNN`, et à toi seul le commanditaire d'un assassinat. Coûte de 1 à 5 R selon le rang de la cible. |
| Procès | Deux cardinaux | `J HHH NNN` chacun | Exécute une dame non mariée qui porte une dignité (hors Abbesse), un excommunié ou un commanditaire d'assassinat. Le roi y échappe. |
| Dissoudre un mariage | Pape, à la demande d'un époux | `X D NNN` des deux côtés | Les époux redeviennent célibataires. |
| Dîme | Évêque, cardinal ou pape | `P DI HHH XXX` | Carte Impôts : détourne la production des moulins d'un évêché (section 8). |
| Apaiser une révolte | Ecclésiastique ou abbesse | `P AG HHH TER` / `P AP HHH TER` | Retire une armée rebelle (section 8). |

---

## 8. Cartes spéciales et calamités

Les cartes se jouent au printemps, en été ou en automne, dans le champ
**cartes spéciales**, sans noble. Elles sont résolues avant les ordres
d'armée. Ensuite, ta main se complète d'elle-même, jusqu'à
{{special_orders.draw_orders_limit}} cartes par tour d'action tous decks confondus, après
tes défausses (`D C`) et les cartes jouées. Rien ne se pioche en hiver.

Le deck grandit avec la table : ses effectifs sont donnés ci-dessous.

| Joueurs | Cartes bonus | Calamités | Deck | Calamités max par saison |
|---|---|---|---|---|
{{special_orders.deck_rows}}

Les cartes bonus que les joueurs gardent en main ne sont plus dans la pioche :
le deck est calibré pour qu'il reste toujours des cartes bonus à piocher. Le
nombre de calamités programmables par saison est d'au plus une région sur
{{special_orders.slot_region_ratio}}, la carte comptant une région de plus que de
joueurs (arrondi au supérieur). Chaque type de carte figure au
moins une fois dans le deck, même à petite table.

<a id="rules-calamities"></a>

### Les calamités

| | Calamité | Effet sur sa région |
|---|---|---|
| <img src="/icons/reaper-scythe.svg" width="22" alt=""> | Peste | Divise les armées par {{special_orders.effects.plague_army_divisor}} et peut tuer des nobles. |
| <img src="/icons/raining.svg" width="22" alt=""> | Mauvais temps | Bloque les mouvements qui partent de la région ou y entrent (sauf le soutien défensif) ; les moulins et les villages ne produisent rien. |
| <img src="/icons/desert-skull.svg" width="22" alt=""> | Mauvaise récolte | Supprime les rations de terrain, la rente seigneuriale et le revenu d'occupation. |

Une calamité rencontrée en piochant est mise de côté pour l'année suivante, dans la
limite des places de l'année (trois fois les places d'une saison, voir le tableau
ci-dessus) ; au-delà, elle est défaussée. À l'hiver, chaque calamité mise de
côté reçoit sa saison et sa région, que tu ne connais pas à l'avance : au début
de chaque tour d'action, seules les calamités qui frappent la saison sont
annoncées, pour que tu puisses les annuler avec tes cartes.

<a id="rules-bonus-cards"></a>

### Les cartes bonus

| | Carte | Ordre | Effet |
|---|---|---|---|
| <img src="/icons/sun.svg" width="22" alt=""> | Beau temps | `P BT XXX` | Annule le mauvais temps ; sinon, double la production des moulins et des villages de la région. |
| <img src="/icons/wheat.svg" width="22" alt=""> | Bonne récolte | `P RA XXX` | Annule la mauvaise récolte ; sinon, double les rations, la rente seigneuriale et le revenu d'occupation de la région. |
| <img src="/icons/uprising.svg" width="22" alt=""> | Révolte | `P RE TER` | Lève des rebelles, ou retourne une armée affamée (voir ci-dessous). |
| | Impôts | `P TX …` / `P DI …` | Taxe seigneuriale, taxe royale ou dîme. |
| | Souterrain | `P SO …` | Fait évader un noble, ou fait ignorer les murailles à une attaque. |
| | Embuscade | `P EM AAA BBB` | Si l'attaque gagne, capture un noble de l'armée vaincue. |
| | Boucherie | `P BO AAA BBB` | Les adversaires de l'attaque perdent des troupes, qu'elle réussisse ou non. |
| | Renfort | `P RF TER` | Ajoute {{special_orders.effects.reinforcement_troops}} troupe(s) à l'armée de `TER`, la tienne, celle d'un adversaire ou une armée neutre. Gratuit, avant la résolution des ordres ; ignore le plafond de troupes. |
| | Assassinat | `P AS HHH NNN` | Tue `NNN`, en secret. Jouable aussi en hiver. |
| | Justice | `P JU HHH` | Exécute `HHH` s'il a commandité un assassinat. Jouable aussi en hiver. |

Pour Beau temps et Bonne récolte, `XXX` est le chef-lieu de la région. Le
bonus ne s'applique qu'une fois par région et par saison.

**Révolte.** Elle se joue sur un territoire :

- dont la région subit une mauvaise récolte ;
- ou dont le fief (ou l'évêché) a été taxé cette saison ou la précédente ;
- ou dont la région a vu une dame exécutée par procès à la saison
  précédente.

Chaque carte lève de {{special_orders.effects.revolt_army_min_size}} à
{{special_orders.effects.revolt_army_max_size}} troupes rebelles neutres, qui
attaquent l'occupant, sans soutien, en même temps que les autres attaques du
tour : l'occupant se défend avec sa force et ses soutiens défensifs, et cette
attaque coupe les soutiens qu'il apporte depuis sa case. Un occupant qui quitte
la case en attaquant n'est pas rattrapé : les rebelles s'y installent. Si les
rebelles l'emportent, l'occupant est délogé et bat en retraite comme
n'importe quelle armée vaincue ; s'ils échouent, ils battent eux-mêmes en
retraite, ou sont détruits sans destination possible.
Jouée sur une **armée affamée**, la carte ne lève
aucun rebelle : si le total des jets atteint la taille de l'armée, celle-ci
devient neutre et ses nobles libres meurent.

**Impôts.** La même carte a trois usages :

- **Taxe seigneuriale** (`P TX XXX`, ou `P TX HHH XXX` par le titulaire) :
  double la rente seigneuriale d'un de tes fiefs pendant la saison.
- **Taxe royale** (`P TX KKK XXX`, par le roi) : crée pour toi le même
  montant que la rente d'un fief qui n'est pas le tien.
- **Dîme** (`P DI HHH XXX`, ou `P DI HHH` pour le pape sur tous les
  évêchés) : détourne vers ta capitale la production des moulins de
  l'évêché. Un évêque ne la lève que sur son propre évêché ; un cardinal
  peut la lever sur n'importe quel évêché, même celui d'un autre joueur, sans
  que le suzerain du fief qui le contient puisse s'y opposer. En revanche,
  si l'évêque de l'évêché lève lui-même la dîme, il passe avant les
  cardinaux. Une dîme s'écrit toujours `DI`, jamais `TX`.

Toute taxe rend le fief ou l'évêché éligible à la Révolte pendant deux
saisons.

**Apaisement.** Un ecclésiastique retire une armée rebelle, sans carte, une
fois par saison :

- `P AG HHH TER`, le rite gratuit, dans sa région : un d6 réussit sur 1 à 3,
  échoue sur 4 ou 5, et tue l'ecclésiastique sur 6 ;
- `P AP HHH TER`, l'apaisement payant et sans risque :
  {{religion.appeasement_cost_base}}^taille R.

**Boucherie.** `P BO AAA BBB` désigne l'attaque de `AAA` vers `BBB`, la tienne
ou celle d'une armée d'un autre joueur ; elle ne demande ni mise ni noble.
Chaque adversaire de l'attaque, c'est-à-dire le défenseur et les autres armées
qui attaquent `BBB` (soutiens et armées de la maison de l'attaquant exclus),
perd des troupes avant sa retraite éventuelle. Soit `L` les troupes que
l'armée attaquante perd par son sacrifice (0 sans mise) : si l'attaque l'emporte, chaque
adversaire perd `max(1, L)` troupes ; si elle échoue, statu quo compris, il en
perd `max(1, ⌊L / 2⌋)`. Chaque Boucherie jouée en plus sur la même attaque ajoute une troupe
aux pertes, qui sont bornées à la taille de l'armée. Une armée réduite à zéro est
détruite sans retraite et ses nobles libres sont capturés par l'armée
attaquante, ou meurent si elle a disparu dans la même résolution ;
l'Embuscade jouée sur la même attaque n'a alors rien à capturer.

**Assassinat et Justice.** L'assassinat n'est pas signé : seuls le
commanditaire et ceux qui enquêtent sur la victime ou le commanditaire
connaissent le coupable. Justice ne frappe que juste : jouée sur un innocent,
elle est perdue.

**Rumeurs.** Le rapport signale, sans nommer personne, quelques-unes des cartes
(ordres spéciaux, nobles, dignités) qui circulent dans les mains : autant de
rumeurs que de joueurs, à une près, tirées au hasard pour chaque joueur à chaque
tour, auxquelles s'ajoute toujours celle sur les
calamités.

---

## 9. Fin de partie et victoire

![Le panneau des scores et l'objectif de chacun](/rules/fr/scores.webp)

**Influence.** Ton score d'influence est la somme :

- de tes **titres** : 1 point par fief (vacant compris), 1 pour la couronne
  et 1 pour la papauté ;
- de tes **mariages d'influence** : les titres détenus par le conjoint de chaque maison
  alliée par un mariage secondaire ;
- de tes **otages** : les titres détenus par chaque noble que tu retiens en
  otage. Un noble ne compte qu'une fois pour une même maison : le conjoint
  d'une maison que tu retiens en otage ne te rapporte ses titres qu'une fois.
  Un noble mis au cachot ne te rapporte plus rien : le prestige exige de bien
  traiter ses otages ;
- de l'influence de ton **allié de tête**, si tu en as un : vous comptez
  alors comme un seul joueur, et un noble ne rapporte ses titres qu'une fois
  au couple.

Les dignités, les évêchés, les cardinalats, les territoires, les armées et
les ressources ne rapportent rien.

**Objectif.** Il dépend du nombre de joueurs, et s'affiche dans le panneau des
scores.

| Joueurs | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Seul | 4 | 6 | 8 | 10 | 12 | 14 | 16 |
| En alliance de tête | — | 8 | 10 | 12 | 15 | 17 | 20 |

**Fin de partie.** La partie s'arrête après le tour où :

- un joueur sans alliance de tête atteint l'objectif solo ;
- ou un couple allié atteint ensemble l'objectif d'alliance ;
- ou un seul joueur reste en lice ;
- ou la dernière année est jouée. Le meilleur score l'emporte alors.

**Victoire.** Le gagnant, ou le couple gagnant, obtient une **victoire
majeure**. Parmi les maisons liées au vainqueur par des mariages, celle du
lien le plus fort obtient une **victoire mineure**, sauf égalité. Les autres
échouent. Les
égalités se départagent par la victoire solo, puis le score, la couronne et
le nombre de territoires. Les ex æquo restants gagnent ensemble.
Une partie où personne ne détient de titre n'a aucun vainqueur.

**Élimination.** Un joueur qui n'a plus ni fief, ni capitale, ni armée est
éliminé. Ses nobles seuls ne le maintiennent pas en jeu.

---

## 10. Messages entre maisons

Le chat de la partie permet aux maisons de s'écrire sans passer par les
ordres. Il n'existe qu'en partie online : il est absent en hotseat.

- **Les canaux.** Le **salon public** réunit toutes les maisons. Une
  **conversation privée** relie deux maisons, et chaque paire de maisons n'en
  a qu'une ; il n'y a pas de groupe. Tu peux ouvrir une nouvelle conversation
  avec toute maison encore en jeu, et continuer celles qui existent même si
  l'interlocutrice est éliminée. Un joueur éliminé peut toujours écrire.
- **L'appel aux candidatures.** C'est un tour comme un autre pour le chat, qui
  reste ouvert.
- **La signature.** Chaque message est signé du nom de ta maison, avec son
  blason et sa couleur. Ton compte n'apparaît jamais.
- **Qui lit quoi.** Tout le monde lit le salon public. Une conversation privée
  n'est lue que par ses deux maisons. L'**hôte qui ne joue aucune maison**,
  l'observateur, lit le salon et toutes les conversations privées, et peut
  voir la partie comme n'importe quelle maison, telle qu'elle la voit. Il peut
  aussi décider d'agir au nom d'une maison : ses ordres et ses messages
  apparaissent alors comme ceux de la maison. Si tu joues dans une partie, sache
  que ce que tu écris en privé peut être lu par cet hôte. Un hôte qui joue une maison lit comme les autres.
- **Historique et non-lus.** L'historique est conservé ; les 50 derniers
  messages s'affichent, et tu peux charger les plus anciens. Dans la liste des
  canaux, chaque canal qui contient des messages non lus porte une pastille
  aux couleurs de la maison qui les a écrits, une par maison quand ils
  viennent de plusieurs ; le canal affiché signale aussi les non-lus des
  autres canaux. Un canal dont le dernier message vient d'une autre maison,
  sans réponse de la tienne, est marqué « en attente de ta réponse » d'un
  indicateur distinct ; le bouton « Pris en compte » retire ce marqueur sans
  répondre, et un nouveau message d'une autre maison le fait revenir. À
  l'ouverture du chat, les canaux non lus passent d'abord, puis les canaux en
  attente de réponse : si un seul canal (salon public compris) est concerné au
  premier niveau non vide, il s'affiche directement ; sinon, c'est le salon
  public. Des séparateurs (« Printemps 1011 ») marquent les
  tours.
- **Limites.** Un message compte 500 caractères au plus, et tu peux en
  envoyer un par seconde. Un texte plus long, jusqu'à 4 000 caractères, est
  découpé et envoyé morceau par morceau ; tu peux l'annuler en cours d'envoi.
- **Indépendance vis-à-vis des ordres.** Envoyer un message ne scelle rien et
  ne change pas l'état de tes ordres : tes ordres restent à sceller
  séparément.
- **Notifications par email.** Dans ton profil, tu peux demander un email à
  chaque nouveau tour, pour les messages privés et pour le salon public. Ces
  emails ne contiennent jamais le message : ils te renvoient vers la partie, et
  un seul t'est envoyé par partie tant que tu n'as pas relu tes messages.
- **Annonces Discord.** L'hôte de la partie peut brancher un webhook Discord :
  le jeu y annonce alors chaque nouveau tour et, au plus toutes les 5 minutes,
  un message du salon public. Quand c'est le cas, un avis le signale à tous les
  joueurs : le nom de la partie et le numéro du tour sont envoyés à Discord,
  jamais un message, un auteur ni un ordre, et les messages privés ne sont
  jamais annoncés.

---

## 11. Salon d'attente, vote de la carte et noms de maison

Une partie online commence dans un **salon d'attente**. Elle n'a ni carte ni
maisons tant qu'une place reste libre : le salon affiche le nombre de joueurs
arrivés (« 2/4 joueurs ont rejoint »), et la partie commence quand la
dernière place est prise et que le créateur a confirmé. Le créateur occupe une
place dès la création et confirme, par un bouton, le nom de sa maison et son
vote.

- **Le vote de la carte.** Chaque joueur voit des cartes candidates (trois),
  dessinées pour le nombre de joueurs de la partie, et peut les **classer** par
  préférence. Au début de la partie, les votes sont comptés : la carte la mieux
  classée rapporte le plus de points (le dernier rang n'en rapporte aucun), et
  celle qui totalise le plus de points devient la carte de la partie. Une
  égalité est tranchée par un tirage fixé par l'identifiant de la partie ;
  personne n'ayant voté, la première candidate l'emporte. Un joueur qui ne
  classe rien ne vote pas. Ton classement reste privé, et tu peux le modifier
  jusqu'au début de la partie. Si le créateur impose une graine, il n'y a pas
  de vote.
- **Le rythme.** S'il y en a un, le salon et l'écran d'invitation l'indiquent
  en clair (par exemple « Chaque jour à 18:00 (Europe/Paris) »). La première
  échéance ne court qu'une fois la partie commencée.
- **Avant de rejoindre.** Sur l'écran d'invitation, tu vois les cartes candidates et tu peux déjà classer les cartes et choisir le nom de ta maison : ces choix comptent même si tu es le dernier à arriver. Tu ne votes pas si tu laisses les cartes dans l'ordre proposé.
- **Le nom de ta maison.** Tu choisis le nom de famille de ta maison dans le
  salon. Il est libre jusqu'au premier scellement d'ordres de ta maison
  dans la partie, y compris après le début de la partie, puis il est
  verrouillé. Sans nom choisi, ta maison prend le nom de ton profil (ou son
  nom provisoire `P1`, `P2`, etc. dans une partie incognito). Il doit
  différer de celui de toute autre maison, et tous les joueurs le voient : un
  changement fait une fois la partie commencée est annoncé dans le salon
  public du chat.
- **Ton compte.** Le nom de ton profil est distinct du nom de ta maison :
  le modifier ne renomme aucune maison. Il s'affiche à côté du nom de ta
  maison dans la liste des joueurs.
- **Les armoiries de ta maison.** Chaque maison porte un champ de couleur
  (la teinture), une pièce géométrique (bande, fasce, croix, losange...) et,
  si elle le souhaite, un meuble (lion, aigle, tour...) dessiné sur son écu.
  Dans le salon, tu indiques tes préférences : pour les teintures et pour les
  pièces, une liste classée du plus au moins souhaité, une liste de dernier
  recours (ce que tu préfères éviter) et, pour tout le reste, l'indifférence ;
  puis une couleur de pièce (or, argent ou
  l'une des teintures), un seul meuble parmi vingt-deux et la couleur de ce
  meuble (or, argent ou l'une des teintures). « Aucune pièce » et « aucun meuble » sont des choix
  possibles, et ne rien indiquer veut dire « peu importe ». Une teinture et une
  pièce n'appartiennent qu'à une seule maison, et une seule maison peut n'avoir
  aucune pièce ; plusieurs maisons peuvent en revanche porter le même meuble,
  la même couleur de pièce ou la même couleur de meuble. Rien ne
  se décide premier arrivé, premier servi : à l'ouverture de la partie, les
  préférences de tous sont comparées. Une teinture ou une pièce va à la maison
  qui l'a classée le mieux ; si plusieurs l'ont classée au même rang, un tirage
  fixé par l'identifiant de la partie les départage. Personne ne peut prendre
  une valeur à une maison qui l'a classée plus haut : une maison indifférente
  n'obtient jamais une valeur qu'une autre a classée tant qu'une autre valeur
  est libre. Si les valeurs que tu as classées sont prises, tu reçois une
  valeur indifférente (tirée au sort parmi les libres) et, seulement si rien
  d'autre n'est libre, une valeur de dernier recours ; « aucune pièce » ne t'est
  donnée que si tu l'as nommée. Le meuble
  que tu as choisi t'est toujours donné, et si tu n'en as pas choisi, le tirage
  t'en donne un (jamais « aucun meuble » : il faut le choisir). Tes couleurs de pièce et de meuble te sont données, sauf si l'une est
  celle du champ que ta maison reçoit : elle prend alors le métal qui
  contraste avec le champ. Tes
  préférences restent privées et se modifient jusqu'au début de la partie. Sans
  choix de ta part, le métal de la pièce et du meuble (or ou argent) se déduit de la couleur du champ. La pièce
  distingue aussi ta maison pour un joueur daltonien : elle figure sur les
  armées et les nobles, alors que le meuble n'orne que l'écu.
- **Les maisons.** Quand la partie commence, la carte est générée à partir de
  la graine retenue et chaque maison reçoit son territoire de départ et ses
  armoiries.

### Parties incognito

Le créateur d'une partie online peut la déclarer **incognito**.

- **Aucun nom de compte.** Le nom de ton profil n'apparaît jamais dans la
  partie : seuls les noms de maison sont visibles.
- **Les maisons sont tirées au sort.** Au début de la partie, les joueurs sont
  répartis au hasard sur les maisons ; l'ordre d'arrivée n'influe pas sur le
  tirage. Une maison sans nom choisi porte son nom provisoire (`P1`, `P2`,
  etc.).

---

<a id="rules-action-orders"></a>

## Annexe A — Aide-mémoire des ordres

`XXX`, `YYY`, `ZZZ` désignent des territoires ; `NNN`, `HHH` des nobles ;
`CCC` une carte. Les ordres d'armée sont gratuits.

**Chaînes d'armée** (printemps, été, automne)

| Syntaxe | Ordre |
|---|---|
| `XXX A YYY` | Attaque ou déplacement vers une case voisine par une frontière simple |
| `XXX A YYY n` | Attaque avec sacrifice de `n` troupes |
| `XXX S YYY` | Soutien défensif de l'armée sur `YYY` |
| `XXX S YYY - ZZZ` | Soutien offensif de l'attaque `YYY` → `ZZZ` |
| `XXX M DEST1 DEST2 …` | Manœuvre : `DEST` = `TER`, `TER/N` ou `TER+`, suivi de `*` ou `*NNN` pour y envoyer des nobles |
| `P XXX` | Pillage |
| `XXX T YYY N` | Transfert de `N` R |
| `( … )` | Ligne en boucle : reste sur son ordre jusqu'à ce qu'il soit accompli |

**Cartes de noble** (toute saison)

| Syntaxe | Ordre |
|---|---|
| `R N CCC XXX [EON]` | Recruter le noble de la carte `CCC` sur `XXX` (avec `EON` : la dame `CCC` apparaît sous une identité masculine) |
| `C N HHH CCC` | Prétention de `HHH` sur les titres de `CCC` (carte `CLM`) |
| `D N NNN CCC` | Conférer à `NNN` la dignité `CCC` (`ABB` prend en plus une région) |

**Cartes spéciales** (printemps, été, automne)

| Syntaxe | Carte |
|---|---|
| `T N` | Piocher une carte de noble (une fois par tour, main non pleine) |
| `D C KIND` · `D C CCC` | Défausser une carte spéciale · une carte de noble ou de dignité de ta main |
| `P BT XXX` · `P RA XXX` | Beau temps · Bonne récolte, sur le chef-lieu d'une région |
| `P RE TER` | Révolte |
| `P TX XXX` · `P TX HHH XXX` · `P TX KKK XXX` | Taxe seigneuriale · par le titulaire · taxe royale |
| `P DI HHH XXX` · `P DI HHH` | Dîme d'un évêché · dîme du pape |
| `P AG HHH TER` · `P AP HHH TER` | Apaisement : rite gratuit · payant |
| `P SO NNN` · `P SO AAA - BBB` | Souterrain : évasion · attaque sous les murailles |
| `P EM AAA BBB` | Embuscade |
| `P BO AAA BBB` | Boucherie |
| `P RF TER` | Renfort |
| `P AS HHH NNN` | Assassinat (aussi en hiver) |
| `P JU HHH` | Justice (aussi en hiver) |

---

<a id="rules-winter-orders"></a>

## Annexe B — Ordres d'hiver

| Syntaxe | Ordre | Condition principale | Coût |
|---|---|---|---|
| `R N CCC XXX [EON]` | Recruter un noble | château ou village à toi, avec une de tes armées ; `EON` : une dame et la carte `EON` en main | 0 |
| `C N HHH CCC` | Prétention | carte `CLM` ; `HHH` né d'un mariage avec `CCC` | 0 |
| `D N NNN CCC` | Conférer une dignité | carte en main | 0 |
| `R T XXX` | Recruter une troupe | un de tes nobles libres sur `XXX` ou à côté | {{costs.troop}} |
| `D T XXX` | Licencier une troupe de l'armée de `XXX` | une de tes armées sur `XXX`, qui garde une troupe si un noble libre la commande | 0 |
| `C M XXX` | Moulin : construire ou améliorer | nouveau : case vide voisine d'un château ou d'un village ; niveau 3 au plus | {{costs.mill_levels.0}} / {{costs.mill_levels.1}} / {{costs.mill_levels.2}} |
| `C C XXX` | Château, ou fortifier un village | — | {{costs.castle}} |
| `C D XXX` | Dépôt de vivres | — | {{costs.supply_depot}} |
| `E C XXX` | Désigner ta capitale | un de tes châteaux | 0 |
| `G XXX YYY N` | Envoyer des R à un autre joueur | de ton château ou village vers le sien | 0 |
| `O N NNN` · `P N NNN` | Prisonnier en otage · au donjon | un prisonnier que tu détiens | 0 |
| `H N NNN XXX [O\|P]` | Remettre un noble à l'armée d'un autre joueur | ton noble, ou un prisonnier que tu détiens | 0 |
| `T F NNN XXX YYY ZZZ…` | Fonder un fief | 3 territoires contigus ou plus, à toi, capitale avec château | {{costs.fief_per_territory}} / territoire |
| `T A NNN XXX` | Attribuer un fief vacant | — | 0 |
| `T X NNN XXX YYY` | Annexer `YYY` au fief `XXX` | `YYY` voisin, tenu par ton armée ; accord du roi s'il est dans un autre fief | {{costs.annex_per_territory}} |
| `T R NNN XXX` | Monter le fief d'un rang | une fois par hiver, pas au-delà du duché | {{costs.rank_per_territory}} / territoire |
| `T C HHH` | Renoncer au Claim de l'héritier `HHH` | `HHH` porte un Claim à toi | 0 |
| `T D NNN XXX` | Renoncer au titre exilé ou usurpé de `NNN` sur le fief `XXX` | `NNN` porte ce titre | 0 |
| `M N NNN MMM` | Mariage | ordre réciproque de l'autre joueur | 0 |
| `W X` · `W R` · `W F` · `W G` | Ordres royaux | roi ou régente | 0 |
| `K R NNN` | Candidature au trône (appel aux candidatures) | trône vacant | 0 |
| `K E NNN BBB` | Candidature à un évêché (appel aux candidatures) | évêché vacant | 0 |
| `K P NNN` | Candidature au conclave (appel aux candidatures) | 2 cardinaux au moins | 0 |
| `V R NNN` · `V E NNN BBB` · `V P NNN` | Vote pour un candidat déclaré (trône, évêché, conclave) | élection ouverte | 0 |
| `N C NNN [R]` | Miser pour promouvoir ton évêque cardinal | mise `R` (facultative) | {{religion.cardinal_cost}} min. |
| `X E NNN` · `X L NNN` | Excommunier · lever l'excommunication | pape | 0 |
| `X D NNN` | Dissoudre un mariage | pape et demande d'un époux | 0 |
| `Q HHH NNN` | Enquête | cardinal ou pape, une par hiver | 1 à 5 |
| `J HHH NNN` | Procès | deux cardinaux sur la même cible | 0 |
| `D A NNN CAL` | Rayer une calamité annoncée | Astrologue, un rituel par noble et par hiver | 0 |
| `D S NNN CAL` | Rituel de la Sorcière | un rituel par noble et par hiver | 0 |
| `D E NNN CAL` | Rituel de l'Enchanteresse | un rituel par noble et par hiver | 0 |

**Ordre de résolution.** Chaque étape voit le résultat des précédentes :

1. l'état est figé : un siège libéré cet hiver ne s'élit qu'au suivant ; le
   registre des élections l'est dès l'appel aux candidatures, quand il y en a un ;
2. excommunications et levées ;
3. ordres royaux, puis gestion (investissements, achats de cardinal, cartes
   de noble) ;
4. enquêtes et dépôt des procès ;
5. dissolutions de mariage ;
6. mariages ;
7. élections : les candidatures de l'appel sont revérifiées, puis votes pour
   les évêchés, le conclave et le trône, dans cet ordre ;
8. investiture des élus ;
9. fin d'hiver : mains, fiefs vacants, rapatriement, répartition et conservation
   des stocks, prospérité ;
10. jugement des procès, puis Assassinat et Justice.

Dans une étape, les joueurs passent dans l'ordre de leur numéro, et tes
ordres dans l'ordre de ta feuille.

---

## Annexe C — Cas particuliers

### Chaînes et ordres

- **Soutien offensif d'une de tes armées.** S'il ouvre la chaîne, ton armée
  soutenue doit avoir pour ordre en cours l'attaque annoncée.
- **Soutien défensif.** Toute armée qui ne quitte pas sa case le reçoit, y
  compris une armée en manœuvre sur place, en soutien, en pillage ou Sans Ordre. Une
  armée qui attaque y renonce, même si son attaque échoue.
- **Manœuvre.** `XXX M DEST [DEST …]`, où `DEST` s'écrit `TER`, `TER/N` ou
  `TER+`, puis éventuellement `*NNN` (un noble) ou `*` (tous les nobles
  restants). `TER` est voisin de `XXX` par une frontière simple, un marais ou un lac, ou égal à `XXX`. `TER` seul vaut
  `TER/1`, `TER/N` envoie `N` troupes (`N ≥ 1`), `TER+` envoie toutes les
  troupes non affectées aux autres destinations. Un seul `+` est permis, sur la
  dernière destination. Les troupes non affectées sans `+` restent sur place ;
  une destination répétée additionne ses troupes (`YYY/2 YYY` = `YYY/3`).
  Exemples : `BRI M ATL+` (toute l'armée), `BRI M ATL/2` (deux troupes, le
  reste demeure), `BRI M ATL/2 BRI+` (la chaîne reste avec le reste),
  `BRI M ATL/2*HUG NOR+` (HUG part avec les deux troupes d'ATL).
  - *Force pendant le tour.* L'ordre est planifié au début du tour : les
    troupes qui restent forment la force de l'armée pour tout le tour
    (défense, soutiens défensifs reçus, bonus de commandement de `+1` seulement
    si un noble reste). Les troupes qui partent n'ont aucun effet sur le
    combat. Une armée qui part en entier n'a plus de troupe pour se défendre,
    mais les soutiens défensifs qu'elle reçoit s'appliquent quand même : des
    soutiens peuvent couvrir la case pendant qu'elle se redéploie ; sans
    soutien, seul le bonus fixe d'un château la défend, et garder une troupe
    (`BRI M BRI/1 ATL+`) lui donne aussi un défenseur. Elle n'attaque ni ne
    soutient. Une armée délogée bat en retraite en entier et ne manœuvre pas.
    Une attaque sur la case de départ n'annule pas la manœuvre.
  - *Arrivée.* À la fin du tour, après les retraites, les groupes arrivent en
    même temps. Une case vide et non disputée accueille le groupe, qui s'y
    installe. Une case tenue par une armée alliée (y compris celle qui vient de
    se défendre ou l'attaquant allié vainqueur) le fusionne avec elle. Une case
    tenue par l'ennemi, prise par un attaquant adverse ou vide mais disputée
    renvoie le groupe sur la case de départ. Des groupes de propriétaires
    différents vers une même case vide n'arrivent pas ; du même propriétaire,
    ils s'empilent. Les renforts arrivés sur une armée qui manœuvre ne partent
    pas avec elle.
  - *Nobles.* Les nobles non affectés suivent le groupe qui porte la chaîne ;
    `*NNN` et `*` les envoient ailleurs. Un noble affecté à un groupe qui
    n'arrive pas reste avec les troupes de l'origine ; si aucune troupe n'y
    reste, il suit le groupe qui porte la chaîne (à défaut, le dernier groupe
    arrivé) : un noble ne reste jamais seul sur une case vide.
  - *Sur la carte.* Chaque groupe est une flèche marquée `M`. Deux pastilles
    disent ce qui l'accompagne :
    <img src="/icons/intent-nobles.svg" width="22" alt="pion"> les nobles qui voyagent avec ce groupe (leur code est écrit à côté, `*` pour « tous les restants ») et
    <img src="/icons/intent-chain.svg" width="22" alt="feuille"> la feuille d'ordres de la chaîne, qui suit le groupe de la dernière destination listée.
    Les nobles que tu ne nommes pas voyagent avec cette feuille, sauf si un `*` les prend tous.

    ![XXX M YYY/2*HUG ZZZ+ : 2 troupes et HUG vers YYY, le reste et la feuille d'ordres vers ZZZ](/rules/maneuver-example.svg)

    Ici `XXX M YYY/2*HUG ZZZ+` envoie 2 troupes et HUG vers YYY ; les 4 autres
    troupes et la feuille d'ordres vont vers ZZZ.
  - *Chaîne.* Elle suit le groupe de la dernière destination listée (pas
    forcément le dernier arrivé) ; si ce groupe n'arrive pas ou ne reçoit
    aucune troupe, la chaîne est abandonnée. `M` n'est pas obligatoirement le
    dernier ordre de la chaîne. Quand une chaîne de manœuvre rencontre une autre
    chaîne (armée alliée hôte, groupes qui convergent) et qu'au moins l'une a
    encore des ordres pour le tour suivant, seule la chaîne émise le plus
    récemment continue ; émises le même tour, les deux sont annulées. Le rapport
    signale l'abandon d'une chaîne qui avait encore des ordres.
  - *Boucle.* `(XXX M …)` réécrit l'ordre à chaque saison : les destinations
    déjà servies disparaissent, `+` est recalculé sur la taille courante, et la
    chaîne reste sur l'armée d'origine jusqu'à ce que tous les groupes soient
    livrés (un `+` sans troupe disponible compte pour fait), puis suit le
    dernier groupe. Si `YYY/2` est livré et pas `ZZZ+`, la saison suivante
    l'ordre devient `XXX M ZZZ+`.
  - *Mauvais temps.* Une armée de départ dans une région touchée rend l'ordre
    invalide (la chaîne attend) ; les groupes dont la destination est touchée
    sont retirés ; s'il n'en reste aucun, l'ordre est invalide.
- **Auto-capture.** Une armée peut attaquer ton propre château vide pour s'y
  installer, sans que la défense du château la repousse.
- **Transfert.** Le destinataire est un château ou un village actif, un dépôt
  de vivres, ou une armée d'un autre propriétaire (joueur ou neutre) ; tes
  propres armées et territoires sont refusés. Hors de portée, l'ordre est
  invalide. Le montant est plafonné à
  `{{cost_base}}^(N − 1)` pour une armée de `N` troupes. En boucle, un stock
  insuffisant envoie ce qui reste et termine l'ordre.
- **Mauvais temps.** Un mouvement bloqué par le mauvais temps ne casse pas la
  chaîne : la ligne attend la saison suivante.

### Combat

- Une attaque sur une case tenue par ton armée est un combat comme un autre.
- Une attaque repoussée bloque encore sa destination, sauf si elle a perdu un
  face-à-face.
- Un château en ruine n'apporte aucune défense, même comme capitale de fief.
- **Sacrifice** (`XXX A YYY n`) : une armée commandée par un de tes nobles libres
  peut parier `n` troupes (au plus la taille de l'armée, sinon la mise est
  ramenée à cette taille avec un avertissement). Elles s'ajoutent à la force de
  l'attaque, mais pas à celle de ses soutiens. Si l'attaque n'aboutit pas, les
  `n` troupes sont perdues. Si elle l'emporte, tu ne perds que les troupes qu'il
  fallait pour vaincre, au plus `n` : rien si l'attaque l'aurait emporté sans
  mise. Une armée réduite à zéro disparaît ; son noble est capturé par l'armée
  attaquée si elle tient sa case et porte un noble, il meurt sinon.

### Retraites

- À égalité dans une catégorie, la case la plus proche d'un de tes châteaux
  ou villages l'emporte, puis le trigramme le plus petit.
- Une armée hôte doit être à toi et ne pas avoir été délogée. Elle gagne
  `N − 1` troupes (ou 1 si `N = 1`).
- La case d'où vient l'attaquant est toujours exclue. Un château ancré, à
  n'importe quel joueur, bloque une retraite ; un château inerte ne la bloque
  pas.
- Deux armées sans autre issue que la même case vide sont détruites si elles
  n'ont pas le même propriétaire. Sinon, la première (case d'origine au
  trigramme le plus petit) occupe la case et les autres la fusionnent, avec la
  règle de fusion amie : `N − 1` troupes (ou 1 si `N = 1`).

### Ravitaillement

- La réserve de tes sources sert d'abord les armées les plus proches, puis
  les plus petites. Une armée que la réserve ne couvre pas prend juste de quoi
  nourrir sa valeur `s`, et laisse le reste aux suivantes.
- Sans capitale, chaque territoire verse son revenu d'occupation au château le plus
  proche, sinon au village le plus proche.
- Un moulin neutre alimente le village neutre le plus proche, sinon le château
  neutre le plus proche, sinon produit sur sa propre case. L'armée qui prend
  un moulin ou un village trouve ce stock.
- La distance « la plus proche » d'un moulin se compte en étapes sur les
  chemins franchissables, jusqu'à {{supply_range}} cases ; une armée adverse bloque le passage, sauf sur la
  case d'arrivée. Un village passe
  toujours avant un château ; à égalité de type, le trigramme le plus petit
  l'emporte.
- L'amélioration d'un moulin se paie d'abord sur son propre stock, puis avec
  les stocks les plus proches.
- Les stocks hors château, village, moulin et dépôt sont perdus en fin
  d'hiver.
- **Prospérité** : chaque fondation rénove un village en ruine, sinon fonde
  un village sur la case libre la plus proche, sinon transforme un dépôt,
  sinon fait monter un village d'un niveau.

### Ruines et capitales

- `C C` sur un château en ruine le reconstruit. Sur une autre ruine, toute
  construction la remplace.
- Le château en ruine d'une capitale de fief reste la capitale : le fief
  tient, sans défense, et seul `C C` peut y être construit.
- Une armée affamée qui pille sa case peut faire tomber en ruine la capitale
  d'un fief.

### Nobles, titres et dignités

- **Bâtard** : il ne reçoit un nouveau fief que s'il est le dernier de ta
  lignée. Une carte de bâtard jouée sur un héritier annule son Claim.
- **Dignités** : leurs bonus sont suspendus au donjon. Une dame otage les
  garde, et son geôlier profite aussi des bonus passifs.
- **Chevalier d'Éon** : recrutée avec la carte de la dame, elle apparaît comme
  un homme. Démasquée (par capture, enquête, ou Claim visant son
  mariage), elle est excommuniée d'office.
- **Sorcière** : `D S NNN CAL` fait frapper sa région par la première
  calamité du type `CAL` (`PE`, `MT` ou `FA`) tirée cet hiver ; elle agit même
  au donjon. Démasquée, elle est excommuniée.
- **Enchanteresse** : `D E NNN CAL` écarte de sa région la première calamité du
  type `CAL` tirée cet hiver ; elle agit même au donjon. Si la Sorcière
  vise la même région et le même type, la Sorcière l'emporte. Démasquée, elle
  est excommuniée.
- **Reine et régente** : la reine est l'épouse du roi. Elle garde son titre
  veuve, et le perd si elle se remarie. Régente, elle exerce les ordres
  royaux et la taxe royale.
- **Fief de la couronne** : un fief dont le joueur n'a plus de noble passe à
  la couronne, s'il y a un roi. Seul `W G` l'octroie.
- **Mariage et élections** : un noble marié ne peut pas devenir évêque ni
  pape. Il peut devenir roi.
- **Enquête sur un mort** : elle coûte le prix du titre qu'il portait à sa
  mort.

### Cartes

- Deux cartes identiques sur la même région : la première annule la
  calamité, la seconde applique le bonus. Les suivantes sont perdues.
- Deux taxes sur un même fief ne se cumulent pas ; la taxe du seigneur passe
  avant la taxe royale. Si la capitale taxée tombe pendant la saison, la taxe
  est annulée.
- Dîmes concurrentes : l'évêque passe avant les cardinaux, qui passent avant
  le pape. Plusieurs cardinaux se partagent la production.
- Révolte annulée : si une Bonne récolte annule la mauvaise récolte, les
  révoltes en attente sont annulées et la carte revient.
- Les armées neutres perdent une troupe chaque saison où leur case ne les
  nourrit pas.
- Souterrain (évasion) : le noble réapparaît libre sur ta capitale, sinon sur
  ton plus petit château.
- Embuscade : le noble capturé est le premier de la ligne de succession
  parmi ceux de l'armée vaincue.
- Renfort : refusé, carte conservée, si `TER` n'a pas d'armée. Les
  troupes au-delà du plafond sont démobilisées au prochain hiver.
- Ordre de résolution des cartes : Souterrain, puis Assassinat, puis Justice.

---

## Annexe D — Un tour joué, de bout en bout

**La situation.** Hugues tient ROS, sa capitale, avec 2 troupes et son noble
HUG, et FOU, avec 1 troupe et son noble ODA. Brune tient ATL avec 2 troupes et
son noble MIA. NOR est vide.

<svg viewBox="0 0 540 280" width="100%" role="img" aria-label="ROS et FOU (Hugues) sont adjacents à ATL (Brune), elle-même adjacente à NOR (sans contrôleur, vide)" style="max-width:480px;margin:16px auto;display:block;font-family:system-ui,sans-serif">
  <line x1="90" y1="70" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="90" y1="190" x2="300" y2="130" stroke="#b7a786" stroke-width="2"/>
  <line x1="300" y1="130" x2="460" y2="130" stroke="#b7a786" stroke-width="2"/>
  <circle cx="90" cy="70" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="76" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ROS</text>
  <text x="90" y="114" text-anchor="middle" font-size="11" fill="#3f6b52">capitale de Hugues</text>
  <text x="90" y="128" text-anchor="middle" font-size="11" fill="#594b3c">2 troupes · HUG</text>
  <circle cx="90" cy="190" r="30" fill="#f3ead9" stroke="#3f6b52" stroke-width="3"/>
  <text x="90" y="196" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">FOU</text>
  <text x="90" y="234" text-anchor="middle" font-size="11" fill="#3f6b52">garnison de Hugues</text>
  <text x="90" y="248" text-anchor="middle" font-size="11" fill="#594b3c">1 troupe · ODA</text>
  <circle cx="300" cy="130" r="30" fill="#f3ead9" stroke="#3a5a8c" stroke-width="3"/>
  <text x="300" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">ATL</text>
  <text x="300" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">tenu par Brune</text>
  <text x="300" y="188" text-anchor="middle" font-size="11" fill="#594b3c">2 troupes · MIA</text>
  <circle cx="460" cy="130" r="30" fill="#f8f0e2" stroke="#3a5a8c" stroke-width="2" stroke-dasharray="4 3"/>
  <text x="460" y="136" text-anchor="middle" font-size="16" font-weight="700" fill="#30291f">NOR</text>
  <text x="460" y="174" text-anchor="middle" font-size="11" fill="#3a5a8c">sans contrôleur</text>
  <text x="460" y="188" text-anchor="middle" font-size="11" fill="#594b3c">vide</text>
</svg>

**Ce que Hugues écrit.** Ses deux nobles émettent chacun une chaîne :

```text
HUG
ROS A ATL        # attaque ATL depuis ROS
```

```text
ODA
FOU S ROS - ATL  # soutient l'attaque ROS -> ATL
```

**Ce que Brune écrit.** Rien : son armée est Sans Ordre, mais elle se défend
normalement.

**La résolution.** L'attaque pèse 2 + 1 de soutien = 3, contre 2 en défense.
Les bonus de noble s'appliquent des deux côtés et ne changent rien. Hugues
entre dans ATL. L'armée de Brune recule vers NOR, case vide et non attaquée,
et MIA la suit.

**Le rapport.** Brune, qui a combattu, voit le détail : 3 contre 2, avec le
soutien de FOU. Un joueur extérieur voit seulement qu'ATL a changé de mains.

---

*Crown & Borough s'inspire de [Fief](https://boardgamegeek.com/boardgame/107704/fief)
pour son cadre féodal et de [Diplomacy](https://boardgamegeek.com/boardgame/483/diplomacy)
pour ses ordres simultanés et ses soutiens.*
