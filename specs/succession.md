# Succession et mariages

**Milestone lié :** [Succession & Couronnement](https://github.com/fogfactory/crown-and-borough/milestone/24)

**Dépend de :** [Titres & Victoire](titres.md), [Religieux](religieux.md),
[Politique royale](politique.md) et les cartes du deck d'ordres spéciaux.

## Lignée

L'arbre généalogique doit permettre de représenter les filiations, les décès,
les exécutions, les assassinats, les mariages et les Claims. Tous les nobles
d'un joueur, quel que soit leur sexe, appartiennent à la ligne de succession
dans leur ordre d'achat.

Pour l'octroi d'un titre de seigneur, la ligne de succession se lit
séparément pour chaque sexe : un noble ne reçoit un titre que si tous les
nobles **de son sexe** placés au-dessus de lui dans la ligne possèdent déjà un
titre de niveau supérieur ou équivalent. Hors [bâtard](#bâtard), un homme et
une femme ne se bloquent donc pas : avec Jeanne en tête et Hugo en second, ou
l'inverse, une nouvelle baronnie peut aller à l'un comme à l'autre ; avec
Jeanne puis Agnès, Agnès attend que Jeanne soit titrée.

Un évêque, un cardinal ou le pape compte comme détenant déjà un titre plus
haut que tout fief : il ne bloque personne. Il peut lui-même recevoir un fief,
aux mêmes conditions que les autres hommes de la ligne.

Un [bâtard](#bâtard) est toujours placé en dernier de la ligne et ne reçoit un
titre que s'il est le dernier de sa lignée, hommes et femmes confondus.

Le contrôle s'applique à la constitution (`T F`), à l'attribution (`T A`), au
changement de rang (`T R`) et à l'octroi royal (`W G`) ; un ordre qui ne le
respecte pas est rejeté (`succession_rank_blocked`). L'attribution automatique
d'un fief vacant en fin d'hiver, au premier noble de la ligne, et l'héritage
d'un fief par Claim, à l'héritier du Claim, se font sans ce contrôle ; il
ne s'applique pas non plus à un usurpateur ni à la restauration d'un exilé.

## Sexe des nobles

Chaque noble a un sexe, masculin ou féminin, déterminé à son recrutement.
Seul un noble masculin peut devenir évêque, cardinal, pape ou roi ; les titres
séculiers (baron, comte, duc) et la ligne de succession restent ouverts aux
deux sexes, dans leur ordre d'achat commun. Les mécaniques additionnelles
propres aux seigneurs femmes — au-delà du rôle de pièce de mariage — sont
définies dans [dames.md](dames.md).

## Recrutement des nobles

**Dépend aussi de :** [Ordres spéciaux](ordres-speciaux.md) pour la structure
de deck réutilisée, [Religieux](religieux.md) pour les cardinaux et
[dames.md](dames.md) pour les cartes de dot.

### Plafond de nobles

Chaque joueur ne peut détenir plus d'un nombre fixe de nobles vivants et
libres, otages ou au cachot à la fois : `noble_limit` (4) dans
`assets/balance.yaml`. Certains effets de jeu peuvent relever ce plafond,
sans jamais dépasser `noble_limit_max` (6) ; le premier est la dignité de
[bâtard](#bâtard), dont chaque porteur relève le plafond de 1 (deux bâtards :
+2), quels que soient son statut (libre, otage ou au cachot) et son état
civil. Un
noble au cachot compte dans ce plafond ; un noble mort ou définitivement
retiré (bâtard placé en bas de ligne après annulation papale d'un Claim, voir
« Claims ») libère une place. `R N CCC XXX` est rejeté avec le motif
`noble_limit_reached` si le plafond est déjà atteint. Si le plafond baisse
(mort du porteur d'une dignité de bâtard), un joueur peut se retrouver
au-dessus : aucun noble n'est expulsé, le recrutement est seulement bloqué
jusqu'à repasser sous le plafond.

### Deck de nobles

Chaque joueur pioche dans un **deck de nobles unique**, partagé par
tous les joueurs, généré déterministiquement à partir de la seed de partie
comme le deck d'ordres spéciaux. Il contient trois sortes de cartes :

- des **cartes de noble**, chacune portant un nom, un trigramme et un sexe
  tirés de `assets/prenoms.csv`, sans trait de départ. Elles sont réparties
  à parts égales entre hommes et femmes (la seed tranche la carte restante
  quand leur nombre est impair) ;
- des **cartes de prétention** (code `CLM`), qui ne recrutent personne : elles
  se jouent avec `C N HHH CCC` pour qu'un noble du joueur réclame les titres
  d'un noble d'une autre famille, voir [Prétentions](#prétentions-claims) ;
- des **cartes de dignité**, qui ne recrutent personne : elles se jouent sur
  un noble déjà en jeu pour lui conférer une [dignité](dames.md#dignités).
  Le deck compte le [bâtard](#bâtard), les dignités des dames et la
  [carte de cardinal](religieux.md#nomination-et-achat-dun-cardinal) (`CAR`,
  à jouer sur n'importe quel évêque).

**Taille.** Le deck compte `joueurs × (noble_limit_max + 1)` cartes de noble
(28 à 4 joueurs), réduit au besoin pour que chacune puisse recevoir un nom
encore libre (les nobles de départ en consomment aussi), et `2 × joueurs`
cartes de bâtard (8 à 4 joueurs), soit 36 cartes à 4 joueurs. Les cartes de
prétention s'ajoutent à cette taille sans remplacer de carte de noble : une
carte sur `2 × max(joueurs − 1, 4)` cartes de noble, au moins une (3 à
4 joueurs). Les cartes de cardinal, au nombre de `1 + ⌊joueurs / 3⌋`, s'y
ajoutent de la même manière.

**Pas de pénurie.** Quel que soit le nombre de cartes que les autres joueurs
gardent en main (`special_orders.hand_limit` chacun) ou posées sur leurs nobles
(au plus `noble_limit_max − starting_nobles` nobles issus de cartes, plus les
cartes de bâtard qui relèvent le plafond), le deck garde au moins une carte à
piocher pour un joueur qui a une place libre : il compte 9 cartes de noble et de
bâtard par joueur, contre `(joueurs − 1) × hand_limit + 6 × joueurs` au pire. Cela
tient avec une main de 3 ; une main de 4 cartes ou plus le romprait dès 4
joueurs.

**Carte de réserve.** Une carte de noble homme de plus, tirée au sort parmi les
cartes d'hommes, est **mise de côté** dans la réserve du deck : elle n'est
jamais distribuée, pas même quand la défausse est remélangée dans la pioche
(elle manque seulement quand aucun prénom d'homme n'est libre). Elle compte
dans le contenu du deck montré aux joueurs, comme toute autre carte. Le
[D'Éon](dames.md#déon-cachée) y prend l'identité masculine
de la dame recrutée avec lui : la carte passe de la réserve aux cartes jouées
sur ce noble, et sa remplaçante, à la mort du noble, retourne dans la réserve.

La **pioche** (`T N`) et la **défausse** (`D C CCC`) sont des ordres des
saisons d'action, dans le champ `special` ; il n'y a aucun tirage en hiver. Les
ordres qui **jouent** une carte (`R N`, `C N`, `D N`) se soumettent à
n'importe quelle saison, d'action ou d'hiver : ils s'appliquent au début de la
résolution, avant les ordres d'armée, et un noble recruté ne participe au tour
qu'à partir du suivant. Le recrutement se déroule en deux temps, chacun une
entrée d'ordre distincte :

- **pioche** (`T N`, un ordre gratuit) : ajoute la carte du dessus du deck à
  la main de cartes de noble du joueur, au plus une fois par joueur et par
  tour d'action (`noble_draw_already_used` au-delà). La limite de main est
  partagée avec la main d'ordres spéciaux, et la pioche se joue après les
  cartes défaussées ou jouées du tour (cartes de noble et d'ordres spéciaux), qui libèrent
  leur place : la main de cartes de noble
  (nobles et dignités) et la main d'ordres spéciaux ne peuvent ensemble
  dépasser `special_orders.hand_limit` cartes, sinon l'ordre est rejeté
  (`hand_limit_reached`). Un joueur pioche au plus `special_orders.draw_orders_limit`
  cartes par tour d'action, tous decks confondus, dont au plus une dans le deck de
  personnages (nobles et dignités) : une pioche de noble réduit d'une carte
  le tirage d'une carte d'événement du même tour. Quand la pioche est vide,
  la défausse est mélangée pour la reconstituer ; si la pioche et la défausse
  sont toutes deux vides, l'ordre est rejeté (`noble_deck_empty`) ;
- **jeu d'une carte de noble** (`R N CCC XXX [EON]`, gratuit, sans coût en R) :
  joue la carte `CCC` de la main — son trigramme — pour faire apparaître le noble
  correspondant sur le château ou village `XXX`, sous réserve des conditions
  de contrôle, d'armée présente et de plafond. Avec `EON`, `CCC` est une carte
  de dame et la carte de dignité D'Éon, aussi en main, est jouée en
  même temps : le noble apparaît directement sous une identité masculine
  prise dans la réserve du deck (ou, à défaut, dans les prénoms d'hommes
  libres), et seul son propriétaire connaît la dame cachée
  ([dames.md](dames.md#déon-cachée)) ;
- **jeu d'une carte de dignité** (`D N XXX CCC`, gratuit) : joue la carte de
  dignité `CCC` de la main (son code, `BAS` pour le bâtard) sur le noble
  `XXX` : une dignité publique se joue sur n'importe quel noble, y compris d'un
  adversaire, une dignité cachée seulement sur un noble du joueur
  (`dignity_hidden_own_only`, pour qu'un ordre ne sonde pas les dignités cachées
  d'autrui). La carte D'Éon fait exception : elle ne se joue qu'avec
  une carte de noble, au recrutement (`eon_only_at_recruitment`). Deux cartes de même dignité sont interchangeables ;
- **défausse d'une carte de la main** (`D C CCC`, gratuit, sans limite par
  tour) : retire de la main la carte `CCC` (trigramme d'un noble ou code d'une
  dignité) sans la jouer ; elle va à la défausse du deck de nobles telle
  quelle et y reste jusqu'au mélange de la défausse. La place libérée sert au
  tirage du même tour. Une carte absente de la main est rejetée
  (`card_not_in_hand`). Le rapport public ne nomme pas la carte défaussée.
  `D C` suivi d'un code à deux lettres reste la défausse d'une carte d'ordre
  spécial.

Cette limite, combinée au plafond de nobles, fait du recrutement une
ressource rare plutôt qu'une action économique libre.

**Défausse et remélange.** Une carte jouée reste suivie, liée au noble sur
lequel elle agit, tant que ce noble vit.

- Quand un noble recruté par une carte meurt ou quitte définitivement le jeu,
  sa carte de noble sort du deck et une **nouvelle carte de noble du même
  sexe**, portant un nom et un trigramme encore inutilisés (ni sur une carte,
  ni sur un noble, ni sur un noble mort), rejoint la défausse ; s'il n'en reste
  aucun, rien n'est ajouté. Le trigramme du défunt reste réservé. Un noble de
  départ, qui n'a pas de carte, ne laisse rien.
- Une carte de dignité retourne à la défausse quand son porteur meurt ou quand
  la dignité est retirée par un effet de jeu (point d'entrée unique du moteur,
  `removeDignity`).
- Quand une pioche trouve la pile vide, la défausse est mélangée de façon
  déterministe (graine dérivée de la seed de partie et d'un compteur de
  remélanges stocké dans l'état) pour former la nouvelle pioche.

### Bâtard

Le bâtard est une dignité permanente, attribuable à tout noble du joueur par
une carte de dignité (ou par l'annulation papale d'un Claim, voir
« Claims »). Elle se cumule avec toute autre dignité, quel que soit le sexe,
l'état civil ou le statut du noble ; elle ne s'attribue qu'une fois au même
noble (`noble_already_bastard`) et ne rapporte aucun point de score.

- **Plafond.** Chaque noble du joueur qui est bâtard relève `noble_limit` de 1
  (deux bâtards : +2), sans jamais dépasser `noble_limit_max`, même si le
  porteur est marié, otage ou au cachot. Le bonus disparaît à sa mort.
- **Succession.** Un bâtard est toujours dernier de la ligne de succession,
  quel que soit son ordre d'achat. Il ne peut recevoir un nouveau titre que s'il
  est le dernier membre de sa lignée (tous les autres nobles du joueur étant
  déjà morts ou bâtards, ou le joueur n'ayant aucun noble non bâtard). Un
  noble qui devient bâtard conserve les titres qu'il détient. Un bâtard ne
  peut pas être roi.
- **Mariage.** Un bâtard peut se marier, mais son mariage n'est jamais une
  alliance de tête : il reste un mariage d'influence (secondaire), qui rapporte
  les titres du conjoint à la maison du bâtard et ceux du bâtard à l'autre
  maison, sans partage de score ni victoire commune, et sans compter dans le
  bonus de densité des autres mariages.
- **Capture.** Un bâtard capturé en combat est placé directement au cachot,
  jamais en otage. Il reste susceptible d'être otage s'il est remis à un
  autre joueur par un effet autre que la capture (otage volontaire) ou si son
  propriétaire change son statut.
- **Claims.** Un bâtard ne peut pas être l'héritier d'un Claim ; jouer une
  carte de bâtard sur l'héritier — y compris celui d'un adversaire, comme
  toute carte de dignité — annule son Claim (voir « Prétentions »). Sans
  condition d'autorité (ce n'est pas une prérogative royale), c'est ce qui
  rend inutile un ordre séparé d'annulation de Claim par le roi ou le pape.
- **Deck d'ordres spéciaux.** Les cartes du deck d'ordres spéciaux peuvent
  cibler ou reconnaître un bâtard (prédicat de ciblage `is_bastard`).

Les effets d'une dignité sont déclarés en un seul endroit du moteur (table de
dignités) que chaque règle concernée interroge (plafond, succession, titres,
mariage, capture, ciblage) : une nouvelle dignité ajoute une entrée plutôt
qu'un test dispersé.

## Mariages et alliances

Il n'existe pas de limite au nombre de mariages d'un joueur : chaque noble en
âge de se marier peut contracter le sien, indépendamment des autres nobles du
même joueur. Un joueur peut ainsi être simultanément allié, à des degrés
différents, avec plusieurs autres joueurs.

### Conclusion d'un mariage

Un mariage se conclut en hiver par un ordre **symétrique**, gratuit et sans
noble émetteur (il n'est pas une chaîne) :

- le joueur qui possède le noble `XXX` soumet `M N XXX YYY` ;
- le joueur qui possède le noble `YYY` soumet `M N YYY XXX`.

Le consentement est **simultané** : le mariage n'existe que si les deux ordres
sont soumis le même hiver, chacun nommant l'autre noble. Il n'y a ni
proposition en attente ni acceptation différée : une demande sans
réciproque est rejetée (`marriage_not_reciprocated`) et doit être soumise à
nouveau l'hiver suivant.

Le refus est visible des deux côtés. Le rapport du joueur qui a soumis l'ordre
porte le rejet ; celui de l'autre joueur, qui n'a pas donné l'ordre
réciproque, signale le mariage refusé. Les autres joueurs reçoivent une
**rumeur** (section `marriages` du rapport, résultat `failure`) : « la
négociation de mariage entre XXX et YYY a échoué ». La rumeur est systématique
et nomme les deux nobles, sans préciser qui avait fait la demande.

Conditions, vérifiées pour chacun des deux nobles ; un ordre qui n'en
respecte pas une est rejeté avec le motif indiqué :

- `XXX` appartient au joueur qui soumet l'ordre (`noble_not_owned`) ;
- `XXX` et `YYY` appartiennent à deux joueurs distincts
  (`marriage_same_owner`) ;
- `XXX` et `YYY` sont de sexe différent, un homme et une dame
  (`marriage_same_sex`) ;
- les deux nobles sont libres : ni otage ni au cachot (`noble_not_free`) ;
- aucun des deux n'est déjà marié (`noble_already_married`).
- aucun des deux ne porte une dignité qui interdit le mariage, et aucun
  n'est évêque, cardinal ou pape (`marriage_forbidden`). Une dame titulaire
  d'une dignité « Bloqué » ne peut pas se marier tant qu'elle la détient
  ([dames.md](dames.md#dignités)) ; un noble titulaire d'un titre religieux ne
  peut pas se marier tant qu'il le détient ([religieux.md](religieux.md)).
  Un noble qui perd son titre (mort exclue) redevient libre de se marier.

Un noble n'a qu'un seul mariage à la fois. Le mariage prend fin à la mort de
l'un des époux (il reste enregistré dans la lignée) et le survivant peut se
remarier. Il perd alors, le cas échéant, le titre obtenu par alliance, et
ses bonus de score s'éteignent avec le mariage (voir les sections
suivantes). Si un
même noble figure dans plusieurs couples d'ordres réciproques, seul le
premier dans l'ordre de résolution (joueurs par identifiant, puis ordre de la
feuille) est conclu ; les autres sont rejetés `noble_already_married`.

Les ordres de mariage sont résolus après tous les autres ordres d'hiver
individuels du tour : un noble libéré (`H N`) le même hiver peut donc être
marié. Ils précèdent les élections et le jugement des procès, et suivent les
enquêtes et les dissolutions de mariage du pape ([hiver.md](hiver.md#ordre-de-résolution)).
La conclusion enregistre le mariage sans en calculer les effets : le
poids, la catégorie et les bonus relèvent des sections suivantes.

**Annonce.** Un mariage conclu est public : le rapport de tous les joueurs
(et des spectateurs) mentionne les deux nobles et leurs maisons dans la
section `marriages` du rapport (résultat `success`) et l'état de partie les
expose à tous.

### Poids d'alliance

Chaque mariage reçoit un poids d'alliance, qui détermine sa catégorie et sert
de départage quand un joueur a plusieurs mariages tête :

```
poids(noble)   = rang_succession(noble) + rang_titre(noble)
poids(couple)  = min(poids(épouxA), poids(épouxB)) + bonus_densité

rang_succession : tête de ligne = 3, second = 2, troisième et suivants = 1
rang_titre      : sans titre = 0, baron = 1, comte = 2, marquis = 3, duc = 4,
                  roi = 5 (la couronne remplace le rang du fief quand il est
                  plus haut ; elle ne s'y ajoute pas)
bonus_densité   : +1 par mariage supplémentaire déjà existant entre les deux
                  mêmes maisons, non plafonné
```

Les rangs de succession, les rangs de titre et le bonus de densité sont
configurés dans `assets/balance.yaml` (section `alliance`).

`min(...)` retient le maillon le plus faible du couple : un duc qui épouse une
cadette obscure n'obtient pas une tête au même titre qu'un double mariage de
premiers héritiers. Le bonus de densité récompense à l'inverse la
concentration de plusieurs mariages entre les deux mêmes maisons plutôt que
leur dispersion.

Un mariage dont l'un des époux est [bâtard](#bâtard) est toujours secondaire :
il ne peut jamais être retenu comme tête active et ne compte pas dans le bonus
de densité des autres mariages.

Le poids du couple sert à classer les alliances entre elles ; il ne fixe aucun
seuil. Chaque alliance est soit **tête**, soit **secondaire** :

| Catégorie | Définition | Effet |
|---|---|---|
| Tête | Alliance retenue comme tête active de ses deux maisons (voir [Tête active](#tête-active)) | Alliance complète : score additionné, victoire commune possible (voir [titres.md § Victoire majeure, victoire mineure, échec](titres.md#victoire-majeure-victoire-mineure-échec)) |
| Secondaire | Toute autre alliance | Mariage d'influence : les titres détenus par le conjoint s'ajoutent au score, sans victoire commune |

### Tête active

La catégorie d'une alliance est la même pour les deux maisons. Une maison n'a
au plus qu'une tête active, et une tête l'est pour ses deux maisons ou pour
aucune. Les alliances sont examinées par poids d'alliance décroissant (à
égalité, la plus ancienne d'abord) : une alliance est retenue comme tête si
aucune de ses deux maisons n'a déjà une tête. Une alliance est donc tête
lorsqu'elle est la mieux valorisée pour ses deux maisons, quel que soit son
poids : le mariage de deux premiers héritiers sans titre est une tête tant
qu'aucune de leurs deux maisons ne dispose d'une alliance mieux valorisée.
Toutes les autres alliances sont secondaires pour les deux maisons (titres de
la famille du conjoint, sans victoire commune).

La tête active change dynamiquement, sans jamais nécessiter de déclaration du
joueur :

- au décès, à l'exécution ou à l'assassinat du noble qui la porte, la tête
  passe à l'alliance suivante dans l'ordre de poids, celle qui devient la
  mieux valorisée pour ses deux maisons ;
- un Claim, une annulation par le pape, ou un changement de titre (élection,
  succession) peut modifier le poids d'une alliance et donc la reclasser en
  tête ou en secondaire.

Tant qu'un joueur a une tête active, il ne peut plus gagner seul : sa
victoire majeure ne peut être que commune avec son conjoint de tête, contre
un seuil plus élevé que le seuil solo (voir [titres.md § Seuil de victoire et fin de partie](titres.md#seuil-de-victoire-et-fin-de-partie)).
Épouser une tête est donc un engagement stratégique, pas seulement un bonus
de score.

### Droits, exécutions et joueurs éliminés

La règle devra encore préciser (issue de milestone) :

- les droits transférés par un mariage tête sur les décisions de l'autre
  maison (annexion, taxation, élections) ;
- les conséquences d'une exécution du conjoint sur le poids et la catégorie
  du mariage restant ;
- le traitement d'un mariage entre deux joueurs éliminés, ou entre un joueur
  éliminé et un joueur actif — notamment si le score du joueur éliminé
  continue de compter pour son ex-conjoint.

## Transfert de noble et otage volontaire

**Dépend aussi de :** la réception des nobles et le statut `hostage` du GDD
§6.

L'ordre d'hiver `H N NNN XXX` remet le noble `NNN` à l'armée qui se trouve sur
le territoire `XXX`. Il porte sur tout noble que le joueur **contrôle** :

- un de ses nobles libres ;
- un noble `hostage` ou `dungeon` détenu par l'une de ses armées.

`XXX` doit porter l'armée d'un autre joueur (pas une armée neutre, pas une
armée du donneur). L'envoi est unilatéral et ne demande pas le consentement du
destinataire, comme le transfert de ressources `G XXX YYY N` du GDD §2. Le
noble reste chez le destinataire sans combat ni capture, et son propriétaire
d'origine ne change pas. Son statut est conservé (un noble libre devient
`hostage`) ; un argument optionnel `O` (`hostage`) ou `P` (`dungeon`) le fixe
explicitement lorsque le destinataire n'est pas son propriétaire. L'ordre est
alors gratuit dans tous les cas. Trois usages découlent de la même règle :

- **otage volontaire** : un joueur envoie un de ses nobles libres chez un
  autre joueur ;
- **libération** : un détenteur renvoie son prisonnier à l'armée de son
  propriétaire. Le noble est alors libre sur `XXX`, sans coût ;
- **cession** : un détenteur remet son otage à un tiers, allié ou non.

Les rejets sont `noble_not_controlled`, `no_army_at_destination`,
`transfer_to_self` et `transfer_status_to_owner` (un statut est donné alors
que le destinataire est le propriétaire). Aucun droit de rappel
n'existe : seul le détenteur d'un otage peut le renvoyer ou le céder.

Cet ordre combine deux mécaniques déjà en place :

- **connaissance de chaîne** : comme tout détenteur d'otage, le joueur
  receveur connaît les chaînes émises par le noble reçu tant qu'il reste
  hostage (GDD §4) — envoyer un noble volontairement, c'est donc aussi
  choisir de rendre son activité visible à un tiers, un geste diplomatique
  lisible plutôt qu'un pur repli défensif. Le noble ne peut pas refuser
  d'émettre des chaînes ;
- **effets passifs des dames** : lorsque le noble envoyé est une dame
  porteuse d'un effet de cour ou d'une carte de dot (voir
  [dames.md](dames.md)), l'effet passif s'applique aussi au **joueur qui
  la détient**. Envoyer une dame savante en gage est un instrument
  diplomatique à part entière — prêter un savoir plutôt qu'un simple otage
  de valeur.

## Prétentions (Claims)

Un **Claim** (prétention) permet à un noble « héritier », né d'une alliance,
de réclamer les titres d'un seigneur de l'autre famille. Quand ce seigneur
meurt, les titres de fief qu'il détient reviennent à l'héritier. Il n'existe
pas d'ordre dédié d'annulation du Claim par le roi ou le pape : jouer une
carte de bâtard sur l'héritier, y compris celui d'un adversaire, annule sa
prétention (voir « Bâtard » ci-dessus et « Bâtard » plus bas) ; le pape
dispose par ailleurs de l'excommunication (voir
[religieux.md § Excommunication](religieux.md#excommunication)) pour les cas que le bâtard ne couvre pas.

**Ordre.** `C N HHH CCC` (gratuit) consomme une **carte de prétention** de la main de
cartes de noble du joueur (`card_not_in_hand` sinon ; la carte reste sur
l'héritier tant que sa prétention vit et retourne à la défausse quand elle
s'éteint) : `HHH` est un noble du
joueur, l'héritier, et `CCC` un noble d'un autre joueur dont il réclame les
titres. Conditions, un ordre qui n'en respecte pas une est rejeté avec le
motif indiqué :

- `HHH` appartient au joueur (`noble_not_owned`) et `CCC` à un autre joueur
  (`claim_on_own_noble`) ;
- `HHH` a été posé (recruté) pendant un mariage entre `CCC` et l'un des
  nobles du joueur : le mariage était conclu au tour de la pose et n'avait pas
  pris fin avant elle par la mort d'un époux (`claim_requires_marriage`). Le
  mariage peut avoir pris fin depuis. Un noble de départ n'a jamais été posé
  pendant un mariage. Le moteur retient, pour cela, le tour de pose de chaque
  noble et les tours de conclusion des mariages et de décès ;
- `HHH` n'est pas bâtard (`claim_by_bastard`) et ne porte pas déjà une
  prétention (`claim_already_staked`) : un héritier ne réclame qu'un seul
  noble.

**Empilement.** Les Claims s'empilent : plusieurs héritiers, de la même
famille ou de l'autre, peuvent réclamer les titres d'un même noble, sur un
même couple ou non. Ils sont classés par ancienneté (le Claim joué le plus
tôt d'abord) ; parmi les Claims du même hiver, celui de la famille de
l'épouse passe en premier, puis l'ordre de jeu départage.

**Effet.** Quand `CCC` meurt, chaque fief dont il est titulaire passe tout
entier, avec ses territoires, selon la capitale du fief :

- sans armée sur la capitale, avec une armée sans noble libre, ou avec une
  armée de la maison de l'héritier, le fief passe au propriétaire du premier
  héritier vivant dans le classement, et cet héritier en devient le titulaire
  officiel, sans condition de rang de succession (événement public de fief
  changeant de main, motif `claim`) ;
- avec une armée portant un noble libre (garnison de l'ancien propriétaire
  comprise), ce noble devient titulaire **usurpateur** et le fief passe à son
  propriétaire ; l'héritier reçoit le titre **exilé**, restaurable par la
  reprise de la capitale (voir
  [titres.md](titres.md#conquête-dun-fief-par-un-noble)). Une garnison avec
  noble de l'ancien propriétaire empêche donc l'héritier de prendre le titre.

Sans fief à `CCC` ou sans héritier vivant, les prétentions s'éteignent sans
effet ; une fois le fief transmis, les autres prétentions sur `CCC` s'éteignent
aussi. La couronne suit une règle propre au couple royal, décrite dans
[politique.md](politique.md#claim-sur-le-couple-royal).

**Fief usurpé.** Un fief dont le titre est usurpé a un titulaire usurpateur et
un noble exilé :

- à la mort de l'usurpateur, l'exilé retrouve le titre et le fief revient à son
  propriétaire ;
- à la mort de l'exilé, l'usurpateur devient titulaire officiel, sauf si un
  Claim vise l'exilé : l'héritier du premier Claim vivant devient alors le
  nouvel exilé, quel que soit son joueur, et l'usurpateur reste usurpateur ;
- si les deux meurent dans le même règlement, le fief est vacant, reste à son
  propriétaire du moment et aucun Claim n'est honoré (les morts réglées à des
  moments différents s'appliquent l'une après l'autre : l'exilé restauré suit
  ensuite la règle d'un titulaire ordinaire) ;
- un Claim sur l'usurpateur est sans effet sur ce fief ; il reste valable pour
  les autres fiefs du noble visé.

**Renonciation.** `T C HHH` (gratuit) permet au joueur qui détient le Claim de
son héritier `HHH` d'y renoncer en hiver : la prétention s'éteint (issue
« renoncée »), la carte de prétention retourne à la défausse et l'héritier peut
réclamer à nouveau avec une autre carte, y compris par un `C N` plus bas sur la
même feuille. Un ordre sur un héritier qui ne porte aucun Claim est rejeté. Le
renoncement à un titre exilé ou usurpé relève de `T D NNN XXX` (voir
[titres.md](titres.md#conquête-dun-fief-par-un-noble)).

**Bâtard.** Jouer une carte de bâtard sur l'héritier annule sa prétention.
Une carte de bâtard jouée sur un noble « parent » (le noble visé ou son
conjoint) n'annule pas la prétention.

**Visibilité.** Une prétention est publique : elle figure dans le rapport de
tous les joueurs dès qu'elle est jouée. Une prétention éteinte reste visible
dans la lignée, comme un mariage terminé : « honorée » si l'héritier a reçu un
fief (titre officiel ou exilé) ou la couronne, « renoncée » s'il y a eu `T C`, « éteinte » sinon (bâtard, mort de l'héritier ou de la
cible, autre héritier servi en premier).
