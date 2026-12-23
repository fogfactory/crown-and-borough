# Charte graphique

**Suivi :** milestone [Refonte graphique](https://github.com/fogfactory/crown-and-borough/milestone/27),
une issue par phase (voir [Phasage](#phasage)).

**Dépend de :** [architecture.md](architecture.md) pour la stack front et les
contrats `map.json` / `state.json` ; [titres.md](titres.md#contrôle-et-occupation)
pour les notions de territoire contrôlé et occupé ;
[politique.md](politique.md) et [succession.md](succession.md) pour la
couronne, la lignée et les prétentions.

Les décisions 1 à 20 ont été actées lors de l'audit graphique du
27 septembre 2026, les décisions 21 à 32 lors de l'audit du 12 octobre 2026
qui a suivi le milestone Royauté (fiefs, couronne, ordres royaux, cartes de
fief). Les sept phases du [Phasage](#phasage) sont livrées. Les paragraphes
marqués **Précision** traduisent une décision en règle applicable ; ils
peuvent être amendés en revue sans remettre en cause le choix qu'ils servent.

## Objectifs

- Améliorer l'ergonomie : une carte lisible d'un coup d'œil, des actions
  toujours accessibles, un écran de téléphone utilisable dès l'ouverture.
- Donner au jeu une saveur médiévale de carte ancienne, cohérente de la carte
  aux panneaux et jusqu'à l'emblème.

## Principes

1. **La couleur vive appartient aux joueurs.** Les teintures héraldiques ne
   disent qu'une chose : « à qui ». Elles colorent les blasons, les figurines
   et leurs fanions, les pions, les bâtiments et les intentions. L'interface n'en emprunte aucune.
2. **L'encre décrit le monde, le laiton désigne l'action.** Le terrain, les
   frontières et le texte sont à l'encre sépia. Le bouton principal, l'onglet
   actif, le focus et la sélection sont en laiton.
3. **Une information, un canal visuel.** Contrôle : blason. Fief : couronne
   sur le blason et trigramme de la capitale dessous. Occupation : armée
   présente, que le blason grisé du contrôleur rappelle. Évêché : cadre et
   liseré. Terrain : symboles d'encre. Saison : voile de la carte.
   Deux informations ne partagent jamais un canal.
4. **Jamais la couleur seule.** Toute information portée par une couleur a un
   second repère : pièce héraldique, symbole de terrain, trait de frontière,
   forme ou texte.
5. **Des tokens, pas de valeurs en dur.** Couleurs, polices, tailles et rayons
   passent par les tokens du thème (`web/src/index.css`). Les composants
   n'écrivent aucune valeur hexadécimale ; les données de rendu de la carte
   (teintures, symboles) sont centralisées dans un module dédié.
6. **Le nom d'abord, le code ensuite.** Un trigramme ou un code seul n'a sa
   place que dans une feuille d'ordres ou, sur la carte, pour un territoire
   sans particularité. Partout ailleurs, on écrit le libellé complet suivi du
   code entre parenthèses, et ce libellé mène à la carte (voir
   [Identifiants et liens vers la carte](#identifiants-et-liens-vers-la-carte)).

## Décisions

| # | Sujet | Retenu | Écarté |
|---|---|---|---|
| 1 | Direction artistique | Carte de cartographe : gravure, encre sépia, noms de lieux en italique | Plateau imprimé et parchemin, manuscrit enluminé, plateau physique |
| 2 | Matière | Parchemin clair rationalisé | Table de bois, salle du conseil sombre, double thème |
| 3 | Typographie | Cinzel, Alegreya, IBM Plex Mono | Garamond et humaniste, gothique, imprimé ancien |
| 4 | Couleur d'action | Laiton ; vermillon réservé aux erreurs ; aucun joueur en or | Encre seule, vert-de-gris, rouge sceau |
| 5 | Contrôle | Blason sur chaque territoire contrôlé, grisé quand une armée d'un autre joueur ou rebelle l'occupe ; l'occupation se lit à l'armée présente | Lavis, liseré intérieur, vues à bascule, bannière |
| 6 | Terrain | Carte gravée : symboles d'encre sur un papier commun | Aquarelle, aplats pastel, tuiles de plateau |
| 7 | Frontières infranchissables | Série d'icônes choisie selon les terrains adjacents : montagnes, marais dense ; lac en plan d'eau | Lignes stylisées (crête hachurée, rempart, fleuve dessiné en trait) |
| 8 | Évêchés | Cadre, liseré et calque | Tiret-point et blason |
| 9 | Armées | Paquet de figurines casquées (six au plus, des ombres au-delà) et fanion chiffré | Écu chiffré, bloc de régiment, meeple, pile de jetons |
| 10 | Nobles | Pion simple, enrichi d'attributs cumulatifs selon les titres | Sceau de cire, blason personnel, pastille |
| 11 | Identité des joueurs | Teinture et blason générés, puis blason choisi par le joueur (deuxième étape) | Hachures héraldiques, couleur seule |
| 12 | Bâtiments | Silhouettes game-icons.net recolorées | Tampons à l'encre, maquettes, jetons |
| 13 | Disposition sur ordinateur | Carte maximale et tiroir à signets | Disposition actuelle améliorée, trois colonnes, table de jeu |
| 14 | Saisie des ordres | Texte assisté ; cartes d'ordres possibles plus tard, le texte assisté restant disponible | Constructeur seul, texte seul |
| 15 | Saison | Ambiance seule : la teinte de la carte et de l'interface annonce la saison | Roue des saisons, piste du temps |
| 16 | Téléphone | Onglets plein écran ; l'onglet Ordres partage l'écran avec la carte, synchronisée avec la saisie | Panneau glissant corrigé, carte pivotée, paysage |
| 17 | Rapport de tour | Cartes d'événements ; la carte ne montre un événement qu'au clic | Liste nettoyée, chronique, rejeu animé |
| 18 | Emblème | Sceau de cire | Cartouche, blason écartelé, emblème actuel |
| 19 | Mouvement | Aucune animation | Micro-animations, sons, résolution animée |
| 20 | Phasage | Fondations d'abord | Carte, ergonomie ou écran complet d'abord |
| 21 | Fiefs sur la carte | Blason couronné sur la capitale ; trigramme de la capitale sous le blason de chaque territoire du fief | Cartouche gravé, contour du fief, capitale seule |
| 22 | Couronne et Église | Marque-page « Royaume » du tiroir | Médaillons sur la carte, boutons de la barre du haut, section de la lignée |
| 23 | Titres d'un noble dans les fiches | Pion et attributs, puis titres en texte | Étiquettes unifiées, texte seul, pictogrammes seuls |
| 24 | Scores et victoire | Popover des scores | Piste de score, tableau compact, scores dans la barre |
| 25 | Textes d'aide | Une ligne de résumé et un « ? » qui ouvre le texte complet | Mode apprenti, ligne d'aide unique, renvoi aux règles |
| 26 | Ordres de titres | Groupés par titulaire | Menu « Ajouter un ordre », depuis la carte, autocomplétion seule |
| 27 | Réglage d'un ordre de titre | Formulaire déplié dans le tiroir, carte cliquable | Ciblage sur la carte, modale restylée, modèle de ligne |
| 28 | Main de cartes | Éventail de cartes à jouer | Liste compacte, jetons restylés, main repliée |
| 29 | Trésor | Bandeau d'une ligne, dépliable | Barre du haut, blocs repliés, livre de comptes |
| 30 | Fiche de territoire | Cartouche posé sur la carte | Sections repliables, marque-page Territoire, infobulle et tiroir |
| 31 | Lignée et alliances | Arbre généalogique | Maisons compactes, page dédiée, restyle de l'actuel |
| 32 | Résultats répétitifs du rapport | Carte de synthèse et encadré des rumeurs | Filtrage seul, tableau |
| 33 | Identifiants hors des ordres | Libellé complet suivi du code entre parenthèses ; code seul uniquement dans les feuilles d'ordres et pour les territoires ordinaires de la carte | Codes seuls partout |
| 34 | Liens vers la carte | Un clic sur un territoire ou un noble cité dans le rapport, le poste de commandement ou un message de la messagerie cadre la carte sur lui | Aucun lien |

## Couleurs

### Papiers, encres et filets

Cinq papiers et trois encres fournissent toutes les nuances de l'interface,
exposées en tokens Tailwind plutôt qu'écrites en dur dans les classes.

| Token | Valeur | Usage |
|---|---|---|
| `paper-50` | `#fbf7ee` | Surfaces : panneaux, cartes, menus, champs |
| `paper-100` | `#f3ead9` | Creux : piste d'onglets, lignes de liste, blocs de code |
| `paper-200` | `#efe7d8` | Fond de page |
| `paper-300` | `#e6d8bb` | Pourtour de la carte, séparateurs pleins |
| `paper-map` | `#f1e6cb` | Papier de la carte gravée |
| `ink-900` | `#30291f` | Texte principal, traits et symboles de la carte |
| `ink-700` | `#594b3c` | Texte secondaire |
| `ink-500` | `#74644d` | Texte atténué (au moins AA sur `paper-100`) |
| `line-strong` | `#8f7d5c` | Bordure des champs et des boutons secondaires |
| `line` | `#b7a786` | Bordure des panneaux |
| `line-soft` | `#d9cfba` | Séparateurs discrets |

### Laiton et couleurs d'état

| Token | Valeur | Usage |
|---|---|---|
| `brass-300` | `#e2c47a` | Filets décoratifs : cadre de la carte, cartouches |
| `brass-400` | `#c9a24a` | Fond du bouton principal, halo de sélection, couronnes des nobles titrés et des fiefs |
| `brass-500` | `#b8923f` | Survol du bouton principal |
| `brass-700` | `#7d5a1c` | Texte en laiton (onglet actif, liens), anneau de focus, trait de sélection |
| `vermilion-700` | `#a4301c` | Texte et icône d'erreur |
| `vermilion-100` | `#f6e1d6` | Fond d'une alerte d'erreur |
| `warning-700` | `#8a5216` | Diagnostic non bloquant (hiver) |
| `warning-100` | `#fbeedd` | Fond d'un diagnostic |
| `success-700` | `#376341` | Validation, statut « libre » |
| `winter-700` | `#2c5b7d` | Titre et texte du panneau d'hiver |
| `winter-100` | `#eaf1f7` | Fond du panneau d'hiver |

Le vermillon n'apparaît jamais sur la carte : il reste dans les panneaux, là
où il ne peut pas être confondu avec le gueules d'un joueur.

### Correspondance avec shadcn/ui

Les composants shadcn lisent ces variables ; aucune classe ne réécrit leurs
couleurs au cas par cas.

| Variable | Token |
|---|---|
| `--background` | `paper-200` |
| `--foreground` | `ink-900` |
| `--card`, `--popover` | `paper-50` |
| `--card-foreground`, `--popover-foreground` | `ink-900` |
| `--primary` | `brass-400` |
| `--primary-foreground` | `ink-900` |
| `--secondary`, `--muted`, `--accent` | `paper-100` |
| `--secondary-foreground`, `--accent-foreground` | `ink-900` |
| `--muted-foreground` | `ink-500` |
| `--destructive` | `vermilion-700` |
| `--border` | `line` |
| `--input` | `line-strong` |
| `--ring` | `brass-700` |
| `--radius` | `0.25rem` |

Le thème sombre n'est pas retenu : `web/src/index.css` ne définit aucun bloc
`.dark`.

### Joueurs

Chaque maison porte des armoiries : un **champ** (une teinture), une **pièce**
géométrique en métal et, facultativement, un **meuble** (une figure). Le champ
donne la couleur de la maison sur la carte ; la pièce la distingue en niveaux
de gris et pour un daltonien ; le meuble est une parure de l'écu.

#### Teintures

Le catalogue compte douze teintures, ordonnées. Les huit premières sont celles
des sièges d'une partie hotseat, dans l'ordre des sièges ; les quatre
suivantes complètent le catalogue des parties online (douze maisons au plus,
une teinture par maison). L'or n'est jamais une teinture : il n'apparaît
qu'en métal.

| N° | Id | Teinture | Valeur | Métal (online) | Siège hotseat |
|---|---|---|---|---|---|
| 1 | `gules` | Gueules | `#b3322b` | Argent | P1 |
| 2 | `azure` | Azur | `#2b5c9e` | Or | P2 |
| 3 | `vert` | Sinople | `#3f7d3c` | Argent | P3 |
| 4 | `purpure` | Pourpre | `#6e3f8f` | Or | P4 |
| 5 | `sable` | Sable | `#2f2b27` | Or | P5 |
| 6 | `tenne` | Tenné | `#c8651b` | Argent | P6 |
| 7 | `celeste` | Céleste | `#4fa3c7` | Argent | P7 |
| 8 | `murrey` | Mûre | `#8c2f5a` | Or | P8 |
| 9 | `pers` | Pers | `#14285a` | Or | |
| 10 | `rose` | Rose | `#c24a86` | Argent | |
| 11 | `sanguine` | Sanguine | `#6e1a1a` | Or | |
| 12 | `turquoise` | Turquoise | `#0e5f66` | Or | |

- **Métaux.** Or `#d8ab35`, argent `#f1ede3`. Le **métal par
  défaut** d'une maison (`arms.metal`) se déduit de son champ : d'or quand le rapport de
  contraste WCAG entre l'or et la couleur du champ atteint 3 (luminance
  relative, `(L₁ + 0,05) / (L₂ + 0,05)`), d'argent sinon ; la colonne « Métal
  (online) » du tableau en donne le résultat. `engine.MetalFor` implémente la
  règle ; le front ne la recalcule pas : il lit `arms.metal`. La pièce porte ce
  métal, sauf si la maison a choisi une autre couleur de pièce (voir plus bas).
- **Choix des quatre teintures ajoutées.** Elles évitent les jaunes (qui se
  confondent avec l'or), les gris (le cendré des rebelles, `#7d766a`, est
  réservé) et gardent assez de contraste avec l'argent (au moins 3,8 : pers
  12,1 ; rose 3,9 ; sanguine 9,8 ; turquoise 6,3) pour qu'une pièce
  reste lisible. La distance minimale en CIELAB (ΔE76) entre chacune d'elles
  et les huit teintures d'origine, le cendré compris, est mesurée en vision
  normale et simulée en deutéranopie et en protanopie (matrices de Machado,
  2009) : pers 23,6 / 19,8 / 18,1 ; rose 18,6 / 11,2 / 13,1 ; sanguine
  25,9 / 19,1 / 11,2 ; turquoise 30,3 / 13,1 / 10,3. Le couple le plus proche
  du catalogue d'origine, azur et pourpre, est à 8,2 (deutéranopie) et 6,7
  (protanopie) : les nouvelles teintures ne dégradent pas la lisibilité du
  catalogue. Une bascule « mode daltonien » n'existe pas ; c'est un suivi
  possible (voir [roadmap.md](roadmap.md)).
- Les rebelles (`NEUTRAL`) sont cendrés (`#7d766a`), sur un blason, un surcot
  et un fanion pleins, sans pièce ni meuble.

#### Pièces

Douze pièces, ordonnées (les huit premières sont celles des sièges hotseat),
plus l'absence de pièce. La pièce est **unique par partie** et c'est le canal
d'accessibilité : elle est dessinée sur le blason de fief, la tunique du noble,
le surcot de l'armée et le fanion. Les géométries sont données dans le
rectangle de l'écu (`x, y, largeur w, hauteur h`, origine en haut à gauche) ;
`bande` = 0,3 × min(`w`, `h`), `milieu` = centre du rectangle.

| Id | Pièce | Géométrie | Blasonnement |
|---|---|---|---|
| `bend` | Bande | Trait de (`x`, `y`) à (`x + w`, `y + h`), épaisseur `bande` | à la bande |
| `fess` | Fasce | Trait horizontal à `y + h/2`, épaisseur `bande` | à la fasce |
| `chevron` | Chevron | Ligne brisée (`x`, `y + 0,9h`), (`x + w/2`, `y + 0,38h`), (`x + w`, `y + 0,9h`), épaisseur 0,9 `bande` | au chevron |
| `cross` | Croix | Trait vertical au milieu et trait horizontal à `y + 0,42h`, épaisseur 0,85 `bande` | à la croix |
| `saltire` | Sautoir | Les deux diagonales, épaisseur 0,8 `bande` | au sautoir |
| `pale` | Pal | Trait vertical à `x + w/2`, épaisseur `bande` | au pal |
| `chief` | Chef | Rectangle plein de (`x`, `y`) à (`x + w`, `y + 0,32h`) | au chef |
| `bordure` | Bordure | Contour de l'écu en trait d'épaisseur 0,9 `bande`, la moitié intérieure seule visible (découpe) | à la bordure |
| `canton` | Canton | Rectangle plein de (`x`, `y`) à (`x + 0,42w`, `y + 0,36h`) : le coin supérieur gauche | au canton |
| `pile` | Pile | Triangle plein (`x + 0,18w`, `y`), (`x + 0,82w`, `y`), (`x + w/2`, `y + 0,82h`) : un coin pointe en bas | à la pile |
| `lozenge` | Losange | Losange plein (`x + w/2`, `y + 0,14h`), (`x + 0,86w`, `y + h/2`), (`x + w/2`, `y + 0,86h`), (`x + 0,14w`, `y + h/2`) | au losange |
| `pall` | Pairle | Trois traits d'épaisseur 0,85 `bande`, bouts droits, réunis au point (`x + w/2`, `y + 0,45h`) : vers (`x`, `y`), vers (`x + w`, `y`) et vers (`x + w/2`, `y + h`) : un Y | au pairle |

L'absence de pièce (`charge` absent de `arms`) est un champ plein ; elle
n'est donnée qu'à une seule maison par partie. Les rebelles n'ont pas de
pièce non plus, mais ils portent un blason cendré qui ne se confond avec
aucune maison.

#### Meubles

Vingt-deux meubles, plus l'absence de meuble. Un meuble **n'est pas unique** :
plusieurs maisons peuvent porter le même, ou n'en avoir aucun. Il se dessine
**sur l'écu seulement** (blasons de fief et de capitale, fiche de territoire,
aperçu du salon), jamais sur une tunique, un surcot ou un fanion : seule la
pièce y porte l'identité d'accessibilité.

| Famille | Ids |
|---|---|
| Oiseaux et ailes | `eagle`, `hawk`, `steelwing`, `dove`, `bat` |
| Emblèmes | `fleur_de_lis`, `bowen_knot`, `triquetra`, `gothic_cross`, `scales`, `horseshoe`, `cornucopia`, `barbed_sun`, `tower` |
| Bêtes | `ermine`, `lion`, `dragon`, `stag`, `wolf`, `bear`, `boar`, `unicorn` |

Les dessins sont les glyphes de [game-icons.net](https://game-icons.net)
(licence CC BY 3.0 : l'attribution de leurs auteurs figure dans la page
publique `/credits`, qui recense toutes les icônes game-icons.net du jeu
(marqueurs de carte, cartes et calamités, meubles) ; son inventaire est
`web/src/lib/credits.ts`). Le front les tire en silhouette pleine, d'une seule couleur, dans
une boîte carrée ; il ne les redessine pas.

- **Placement.** Le meuble est toujours **centré sur l'écu**, que la maison
  porte une pièce ou non. Sa boîte est un carré de côté 0,56 × la largeur de
  l'écu, centré en (`x + w/2`, `y + 0,46h`).
- **Couleur et liseré.** Le meuble est rempli de `arms.meubleColor` (`or`,
  `argent` ou une teinture ; repli sur `arms.metal` s'il manque) et cerné d'un
  **liseré** d'encre (`ink-900`). Il fait 4 % de la boîte du glyphe (environ 0,022 × la
  largeur de l'écu) et suit le contour du glyphe. Le liseré, et non l'écart avec le champ ou avec la pièce, garde le meuble
  lisible, y compris quand il est d'une teinture, sur le champ comme sur la
  pièce : le meuble peut se poser sur la pièce sans autre contrainte.
- Tout écu de l'interface porte le meuble de sa maison : la carte, la fiche d'un
  territoire, la légende, le tableau des scores, le chat, les rapports et l'arbre
  des lignées, quelle que soit sa taille d'affichage. Le meuble n'est dessiné
  que si la boîte de l'écu fait au moins 8 unités de large (ce que fait toujours
  l'écu, de 12 unités) ; chaque glyphe est défini une seule fois par page et les
  écus le référencent. Les tenues et les
  drapeaux n'en portent jamais. Dans la version grisée de l'écu, le meuble et
  son liseré sont grisés de même.
- **Couleur du meuble.** `arms.meubleColor` est `or`, `argent` ou un id de
  teinture ; il n'est présent que pour une maison qui a un meuble dessiné d'une
  autre couleur que `arms.metal`, et n'est jamais la teinture du champ. Sans
  souhait, le meuble prend le métal déduit du champ (même règle que pour la
  pièce). La couleur du meuble n'est pas contrainte par celle de la pièce.

#### Préférences et attribution

- **Sièges hotseat.** Une partie hotseat garde les armoiries de ses sièges : le
  siège `P(n)` porte la teinture n du catalogue, sa pièce de même rang, et
  alterne l'or et l'argent d'un siège à l'autre (P1 d'or, P2 d'argent...). Il n'y
  a pas de meuble. Au-delà de huit joueurs (le hotseat va jusqu'à seize), le
  siège `P(n)` reprend la teinture de `P(n − 8)`, inverse le métal et décale la
  pièce de quatre rangs : P9 porte de gueules au sautoir d'argent, P10 d'azur au
  pal d'or, et ainsi de suite (blasonnements : *De gueules à la bande d'or*,
  *D'azur à la fasce d'argent*, *De sinople au chevron d'or*, *De pourpre à la
  croix d'argent*, *De sable au sautoir d'or*, *De tenné au pal d'argent*, *De
  céleste au chef d'or*, *De mûre à la bordure d'argent*).
- **Parties online.** Chaque membre du salon indique, en privé, ses
  préférences :
  - pour les **teintures** de champ et pour les **pièces** (« aucune pièce » en
    est une valeur), un **ordre du catalogue entier en trois zones** : une
    liste **classée**, de la plus à la moins souhaitée (de toute longueur) ;
    les valeurs **indifférentes**, c'est-à-dire toutes celles que le membre ne
    nomme pas (des préférences vides signifient donc « tout m'est égal »,
    sans ordre) ; et une liste de **dernier recours**, les valeurs qu'il
    préfère éviter, qui ne lui sont données que si rien d'autre n'est libre ;
  - une **couleur de pièce** : `or`, `argent` ou l'une des douze teintures ;
  - un **meuble** : l'un des vingt-deux, ou « aucun meuble » ;
  - une **couleur de meuble** : `or`, `argent` ou l'une des douze teintures.

  Une valeur ne figure qu'une fois par axe (liste classée et liste de dernier
  recours confondues). Une teinture de champ n'est donnée qu'à une maison, une
  pièce aussi (l'absence de pièce compte comme une valeur : une seule maison
  par partie n'en a pas). La couleur de pièce, le meuble et la couleur du
  meuble ne se disputent pas : plusieurs maisons peuvent faire le même choix.
  Rien ne se décide premier arrivé, premier servi : les préférences se
  modifient jusqu'à la fermeture du salon, aucune disponibilité n'est
  affichée, et chacun ne voit que les siennes.
- **Attribution.** À la fermeture du salon, `store.ResolveArms` donne à chaque
  maison ses armoiries, de façon déterministe et indépendante de l'ordre
  d'arrivée. Les teintures d'une part, les pièces d'autre part (« aucune
  pièce » étant une valeur unique parmi les autres), forment chacune un
  **appariement stable** entre les maisons et les valeurs, obtenu par
  acceptation différée, les maisons proposant :
  - une maison parcourt sa **liste de priorité** : ses valeurs classées dans
    l'ordre, puis ses valeurs indifférentes dans l'ordre du hachage SHA-256 de
    `partie | axe | maison | valeur`, puis ses valeurs de dernier recours dans
    le même ordre de hachage, enfin « aucune pièce » si elle ne l'a pas nommée
    (elle ne se donne qu'à qui l'accepte) ;
  - une valeur préfère les maisons qui l'ont classée à celles pour qui elle est
    indifférente, puis à celles qui l'ont mise en dernier recours ; entre
    maisons qui l'ont classée, elle préfère celle qui l'a classée le plus haut ;
    le reste est départagé par le hachage SHA-256 de
    `partie | axe | valeur | maison`, un tirage fixé par la partie.

  Une valeur va donc à la maison qui l'a classée le mieux, et nul ne peut
  prendre une valeur à une maison qui l'avait classée plus haut : une maison
  indifférente ne prend jamais une valeur qu'une autre a classée tant qu'une
  autre valeur est libre. Aucune maison et aucune valeur ne préféreraient être
  ensemble plutôt qu'avec ce qu'elles ont reçu, et chaque maison obtient le
  meilleur résultat possible parmi les appariements de cette sorte. Douze
  maisons au plus, donc douze teintures et douze pièces suffisent toujours :
  chaque maison est servie.
  - **Meuble.** Choisi, il est donné tel quel (« aucun meuble » donne un écu
    sans meuble). Indifférent, il est tiré au sort (hachage de la partie et de
    la maison) parmi les vingt-deux meubles : « aucun meuble » n'est donné qu'à
    qui le choisit.
  - **Couleur du meuble.** Comme la couleur de la pièce : donnée telle quelle,
    sauf si elle est la teinture du champ obtenu (le meuble prend alors le métal
    déduit) ; indifférente, c'est le métal déduit. Elle ne dépend pas de la
    couleur de la pièce.
  - **Couleur de la pièce.** Le champ n'est connu qu'après l'attribution. Une
    couleur choisie qui est la teinture du champ obtenu par la maison ne peut
    pas servir (une pièce se distingue toujours de son champ) : la pièce prend
    alors le métal déduit. Indifférente, la couleur est le métal déduit ; l'or et
    l'argent ne sont pas des teintures et ne peuvent donc jamais égaler un champ.
    Sans pièce, la couleur de pièce est sans objet.
  - Le métal déduit du champ (`arms.metal`) est toujours renseigné.
- Le moteur publie la couleur dans `players[].color` et les armoiries
  complètes (champ, métal, pièce, couleur de pièce éventuelle, meuble, métal du
  meuble) dans `players[].arms` dès la
  création de la partie ([architecture.md](architecture.md#statejson)) ; le front ne les
  recalcule pas. Une partie sans armoiries montre un champ plein de la
  couleur du joueur ; une maison sans pièce montre un champ plein, sans
  pièce ; une maison sans meuble n'en dessine pas. La pièce se remplit de
  `arms.chargeColor` quand il est présent (`or`, `argent` ou un id de
  teinture, rempli de la couleur de cette teinture), sinon de `arms.metal`.
- `players[].color` est toujours la couleur de la teinture du champ de
  `players[].arms` ; elle n'a pas d'autre source. Avant le démarrage, aucune
  couleur de maison n'est décidée : le salon n'en publie pas.

### Évêchés

Six teintes terreuses, hors de la palette des joueurs, sont définies dans
`web/src/lib/region-color.ts`. Au-delà de six évêchés, les motifs
existants (`REGION_PATTERNS`) s'ajoutent, dessinés à l'encre à 30 %.

| | Ocre | Ardoise | Olive | Brique | Lavande | Sauge |
|---|---|---|---|---|---|---|
| Teinte | `#a9803a` | `#5f7d8c` | `#7b7d47` | `#9a5f4b` | `#7f7496` | `#6b8a74` |
| Texte du chef-lieu (4,6:1 sur `paper-map`) | `#80612c` | `#516a77` | `#67693c` | `#8f5846` | `#6b617e` | `#536c5a` |

Un évêché ne remplit jamais l'intérieur d'un territoire, et un joueur ne
dessine jamais de liseré : c'est ce qui évite de confondre les deux.

### Saisons

| Saison | Teinte d'interface | Voile de la carte |
|---|---|---|
| Printemps | `#9cc36b` | `#9cc36b` à 14 % |
| Été | `#e3b341` | `#e3b341` à 14 % |
| Automne | `#c0703a` | `#c0703a` à 17 % |
| Hiver | `#bcd3e6` | `#e3edf7` à 42 %, avec la neige |

La teinte d'interface est décorative : elle n'est jamais le fond d'un texte
et ne remplace pas le laiton des actions.

### Contrastes

Le texte vise au moins 4,5:1 (WCAG AA) ; les contours de composants et les
objets graphiques de la carte au moins 3:1. Paires vérifiées :

| Paire | Rapport |
|---|---:|
| `ink-900` sur `paper-50` | 13,4:1 |
| `ink-900` sur `paper-map` | 11,6:1 |
| `ink-700` sur `paper-300` | 6,0:1 |
| `ink-500` sur `paper-50` | 5,4:1 |
| `ink-500` sur `paper-100` | 4,8:1 |
| `ink-500` sur `paper-200` | 4,7:1 |
| `ink-900` sur `brass-400` (bouton principal) | 6,0:1 |
| `ink-900` sur `brass-500` (survol) | 4,9:1 |
| `brass-700` sur `paper-50` | 5,9:1 |
| `brass-700` sur `paper-100` | 5,3:1 |
| `brass-700` sur `paper-map` (trait de sélection) | 5,1:1 |
| `line-strong` sur `paper-50` (bordure de champ) | 3,7:1 |
| `vermilion-700` sur `vermilion-100` | 5,5:1 |
| `success-700` sur `paper-100` | 5,8:1 |
| `warning-700` sur `warning-100` | 5,6:1 |
| `winter-700` sur `winter-100` | 6,4:1 |

`ink-500` ne s'emploie pas sur `paper-300` (4,1:1) : on y écrit en `ink-700`.
`brass-400` n'atteint que 1,9:1 sur `paper-map` ; c'est pourquoi la sélection
double son halo d'un trait `brass-700`. `line` (2,2:1) reste réservé aux
panneaux, jamais aux champs.

## Typographie

### Familles

| Rôle | Police | Graisses | Paquet |
|---|---|---|---|
| Titres, étiquettes en capitales, codes de territoire, noms d'évêché | Cinzel | 500, 700 | `@fontsource-variable/cinzel` |
| Texte, interface, noms de lieux (italique), chiffres | Alegreya | 400, 400 italique, 500, 700 | `@fontsource-variable/alegreya` |
| Ordres : saisie, cartes d'ordres, extraits cités | IBM Plex Mono | 400, 500 | `@fontsource/ibm-plex-mono` |

Les polices sont embarquées avec Fontsource, sans requête vers Google Fonts ;
toutes trois sont sous licence SIL Open Font License. Le token
`font-display` désigne Cinzel.

### Échelle

| Token | Taille et interligne | Usage |
|---|---|---|
| `text-2xs` | 11 / 14 px | Étiquettes en capitales Cinzel ; jamais plus petit pour Cinzel |
| `text-xs` | 12 / 16 px | Métadonnées, légende |
| `text-sm` | 14 / 20 px | Interface : boutons, onglets, listes, champs |
| `text-base` | 16 / 24 px | Texte courant : règles, FAQ, rapport |
| `text-lg` | 18 / 24 px | Titres de section du panneau (Cinzel 500) |
| `text-xl` | 22 / 28 px | Nom du territoire sélectionné (Cinzel 700) |
| `text-2xl` | 28 / 34 px | Titres de page |
| `text-3xl` | 36 / 42 px | Accueil et connexion |

Ces tokens constituent l'échelle de Tailwind du projet et en reprennent les
noms.

### Règles

- Cinzel s'emploie en capitales espacées de 0,08 em pour les étiquettes.
- Scores, compteurs et coûts utilisent des chiffres alignés
  (`font-variant-numeric: lining-nums tabular-nums`).
- Tout texte d'ordre est en IBM Plex Mono : zone de saisie, carte d'ordre,
  ligne citée dans une erreur.
- Les libellés d'interface sont en casse de phrase ; seules les étiquettes
  Cinzel sont en capitales.

## Carte

Les dimensions ci-dessous sont en unités de carte, multipliées par
`annotationScale`, comme les annotations ; les épaisseurs de trait
notées en px ne varient pas avec le zoom (`vector-effect: non-scaling-stroke`).

### Ordre des calques

De bas en haut :

1. Papier (`paper-map`), commun à tous les terrains ; la légende
   (`web/src/components/MapLegend.tsx`) le montre.
2. Terrain gravé (`MapDecorations.tsx`).
3. Évêchés : cadre et liseré (`MapRegionLayers.tsx`).
4. Voile de saison, et neige en hiver, puis voile des calamités (encre,
   sous les frontières et les pièces).
5. Couleurs des joueurs (calque optionnel, voir « Couleurs des joueurs »).
6. Zone de ravitaillement.
7. Frontières franchissables, frontières infranchissables, contour extérieur.
8. Sélection, au-dessus des frontières pour ne jamais être masquée.
9. Ligne de ravitaillement du tracé de l'armée sélectionnée, puis, quand elles
   sont activées, les lignes de ravitaillement **secondaires** (tours d'action),
   la couche « Grille » (tours d'action et hiver), puis les lignes de
   ravitaillement **principales** (tours d'action) avec
   leurs pastilles ; les lignes secondaires sont donc masquées quand la grille
   est affichée, les principales restent visibles au-dessus d'elle. Viennent
   ensuite les calamités et les cartes jouées.
10. Pièces : bâtiments, blasons, armées, nobles, puis, au-dessus d'elles pour
    ne jamais être masquées, les pastilles de la couche « Lignes de
    ravitaillement » (reçu sous chaque armée, prélevé sous chaque nœud).
11. Étiquettes : noms, codes, chefs-lieux.
12. Intentions, ordres d'hiver et événement du rapport sélectionné.

Les couches « Grille » et « Lignes de ravitaillement » se règlent chacune depuis
la légende. « Grille » existe à tous les tours, hiver compris (la grille est
calculée sur l'état de l'hiver : c'est elle que suivent le rapatriement et la
répartition) ; « Lignes de ravitaillement » n'existe qu'aux tours d'action, car
rien n'est ravitaillé en hiver. En hiver la grille se lit sous la couche des
ordres d'hiver (étiquettes `-X (Y)` et estimations, couche 12), qui reste
au-dessus ; la grille n'y montre ni destination de moulin ni quantité. Leur légende (bloc « Grille et
lignes de ravitaillement », dans sa propre section « Ravitaillement », distincte
d'Affichage) montre une miniature de chaque motif tant que la couche est active.

**Règle : la couleur ne distingue que les joueurs.** Sur la carte, la teinture
dit à quelle maison appartient un tracé ; jamais un état de jeu. Les états se
lisent au motif (plein, creux, points), à l'épaisseur du trait et à des
marqueurs (pastilles, icônes) à la teinture du joueur ou en `ink-900` neutre. Ni
rouge ni ambre ne signale un danger, une coupure ou une famine.
**Exception explicite, demandée pour ce seul cas : le texte « X/Y » de la
pastille d'une armée qui reçoit moins qu'elle ne demande (X < Y) et le liseré de
cette pastille sont en rouge** (`SUPPLY_SHORTAGE_RED`). Ce rouge ne sert à rien
d'autre dans les couches de ravitaillement.

« Grille » montre la grille de **tous** les joueurs :

- **Lien actif** (deux nœuds du même joueur, joints par une chaîne d'au plus
  `supply_range` territoires, quel que soit leur contrôleur) : **courbe** lisse qui passe
  par chaque territoire de la chaîne (le centre du territoire, ou l'icône du
  nœud), trait **plein** à la teinture du
  joueur, cerné d'`ink-900`.
- **Lien inactif** (entre le nœud d'un joueur et celui d'un autre, ou une place
  neutre, à au plus `supply_range` territoires) : courbe **creuse**, double filet `ink-900` ouvert sur `paper-map`, un peu plus
  large que les frontières, aux extrémités arrondies.
- **Lien coupé** par un territoire qu'occupe une armée d'un autre joueur ou une
  armée neutre (le contrôle seul ne coupe jamais) : le lien est interrompu de part et d'autre de ce territoire, avec une
  **barre perpendiculaire** à chaque extrémité, à la teinture du joueur qui coupe
  (gris `ink-500` pour une armée neutre).
- **Pas de doublon** : un lien dont les segments sont déjà tracés par des liens
  plus courts (chaîne qui passe par un autre nœud, tracé qui longe une chaîne
  plus courte) n'est pas dessiné ; les lignes ne s'empilent pas. Les chaînes de
  même longueur entre les mêmes nœuds sont toutes dessinées. Un lien
  inactif vers une place neutre se dessine même s'il est le seul lien entre deux
  nœuds.
- **Nœud** (château, village, dépôt de vivres, capitale hors fief ; jamais un
  territoire nu ni un moulin seul) : point plein à la teinture du joueur sur
  l'icône du bâtiment, sans quantité (la carte montre déjà les stocks) ; un nœud
  occupé par une armée adverse garde son point, sans lien qui le traverse ; le
  château, village ou dépôt qu'une armée du joueur occupe contre son contrôleur
  porte aussi le point du joueur (deux points se superposent alors sur la case) ;
  **destination d'un moulin** : flèche en tirets à la teinture du joueur.

« Lignes de ravitaillement » trace **toujours** la ligne de chaque armée, **en
points** (aucun tiret) le long d'une **courbe** lisse qui passe par chaque
territoire de la route (l'icône du nœud à la source, le centre des territoires
traversés, l'icône de l'armée au bout), comme les liens de la grille, à la teinture de son joueur, qu'elle ait besoin de
ravitaillement ou non ; le remplissage des points (pleins, creux, fins gris) dit son état,
d'après `need` et `missing` de la projection. La **ligne principale** va du
stock le plus proche de ceux où l'armée puise jusqu'à l'**icône de l'armée** (et
non au centre du territoire) :

- **Ravitaillée** : points **pleins**, cernés d'`ink-900`, pastille « X/Y » en
  `ink-900` (X rations reçues, Y demandées) sous l'icône de l'armée, liserée à
  la teinture du joueur.
- **Rations manquantes** (X < Y, famine possible) : les **mêmes** points, mais
  **creux** (anneaux à la teinture du joueur, centre `paper-map`), et sous
  l'icône une pastille « X/Y » **en rouge** (texte et liseré), précédée du pain
  barré : une miche vue de trois quarts en plongée, ovale, entaillée de
  quelques coups de lame et montrant un peu de sa tranche, barrée d'un trait.
- **Sans besoin** (la ration locale suffit) : points très fins, **gris**
  (`ink-500`, sans cerne) et pastille creuse grise ; c'est la seule ligne
  principale qui ne porte pas la teinture du joueur, puisque l'armée ne demande
  rien à la grille.
- **Lignes secondaires** : quand l'armée puise aussi dans d'autres stocks, une
  ligne de points plus fins et plus clairs, à la teinture du joueur, va de
  chacun d'eux à l'armée ; elles se dessinent **sous** la grille.
- **Prélèvement** : chaque stock où des armées puisent porte, juste **sous**
  l'icône du nœud (entre l'icône et le nom du territoire), une pastille signée
  « -N » de ce que les armées prélèvent sur **ce** nœud (la somme de leurs
  prélèvements sur lui, jamais un total sur plusieurs nœuds) ; c'est la seule
  pastille de nœud (la couche « Grille » seule n'en montre aucune).
- **Ligne coupée** : la ligne est interrompue de part et d'autre du territoire
  que tient l'armée adverse, avec une petite barre perpendiculaire à chaque
  extrémité, à la teinture du joueur qui coupe (gris `ink-500` pour une armée
  neutre).

Les liens de la grille et les lignes de ravitaillement relient les **icônes**
des nœuds (château, village, dépôt, moulin) quand le territoire en porte une, et
le centre du territoire sinon. Un point de ligne est cerné d'`ink-900` de points
comme lui : le cerne ne comble pas les vides. Le pain barré (pastille « X/Y » d'une armée en manque, fanion d'une armée
affamée) est tracé en `ink-900` sur `paper-map`. Le
chemin d'un ordre de transfert (calculé à la saisie) apparaît dans la surcouche
d'intentions ; sa croix d'interception est en `ink-900`.

### Terrain gravé

Tous les territoires partagent le même papier ; le terrain se lit à ses
symboles, dessinés à l'encre `ink-900` et éclairés en haut à gauche comme sur
une gravure.

| Terrain | Symbole | Pas de dispersion |
|---|---|---:|
| Forêt | Arbre rond sur un fût, moitié droite ombrée à 35 % | 12,5 |
| Colline | Taupinière : arc et deux hachures | 17 |
| Montagne | Profil triangulaire, versant droit ombré à 40 % | 16 |
| Marécage | Trois traits d'eau et une touffe de roseaux | 15 |
| Plaine | Touffe d'herbe clairsemée, à 70 % d'opacité | 23 |

**Précision.** La dispersion est déterministe, semée par le trigramme du
territoire avec le même générateur que `web/src/lib/chaotic-icons.ts`. Les
symboles, posés sur une grille en quinconce au pas du terrain et décalés au
hasard, restent à 6,5 unités des frontières et hors d'une ellipse de demi-axes
30 × 27 unités autour du centroïde, réservée aux étiquettes et aux pièces.
Chaque symbole est défini une fois (`<symbol>`) et instancié par `<use>` pour
limiter la taille du DOM.

### Frontières

- **Franchissable :** pointillé rond `ink-900` à 75 %, 1,7 px.
- **Infranchissable :** une série d'icônes posées le long de la frontière,
  en chaîne de pics, jamais une ligne stylisée, sauf le lac. La variante est
  l'étiquette que le serveur pose sur la frontière (voir
  [frontieres.md](frontieres.md)) :
  1. `mountains`, **montagnes** : la chaîne de pics (glyphe `peaks`), dessinée
     à l'encre `ink-900` ;
  2. `marsh`, **marais dense** : touffes de roseaux serrées sur des traits
     d'eau ;
  3. `lake`, **lac** : un plan d'eau d'un seul tenant le long de la suite de
     frontières de lac qui se touchent. Rives à l'encre `ink-900` (1,1 px)
     irrégulières, eau de la teinte du papier de la carte, et trois contours
     concentriques visibles à l'intérieur des rives, remplis de teintes de
     papier de plus en plus sombres vers le milieu pour suggérer la
     profondeur. La forme se calcule dans `web/src/lib/lake-shapes.ts`
     (contour d'un champ signé : corps qui se dilate et s'étrangle le long des
     frontières, extrémités larges et arrondies, bruit lissé, quelques
     bourgeons — des lobes larges fondus en douceur — qui s'avancent dans les
     territoires) et ne change pas d'un rendu à l'autre. Un contact par un
     point (coin) se dessine d'après le `kind` du serveur : un petit lac
     irrégulier, fondu dans les lacs qui s'y terminent, ou une montagne ; jamais
     un marais. Les
     extrémités des lacs et les lacs ponctuels ont le plus souvent des coins
     (losange, carré incliné, octogone), jamais des pics ; l'eau est dessinée
     sous les voiles, régions et sélections, au-dessus des terrains, et masque
     les pointillés des frontières franchissables qu'elle recouvre. Les
     montagnes sont toujours dessinées par-dessus les marais. À un sommet où des
     montagnes rencontrent un marais, un lac ou un contact par un point, la frontière la plus
     contraignante est celle qui se voit : aucun lac n'entre dans un rayon de 13 px
     autour du sommet (à l'échelle 1), les icônes de marais s'écartent et une montagne se dresse
     sur le sommet, pour ne pas laisser croire qu'on peut attaquer par la
     frontière la moins contraignante.
- **Contour extérieur :** `ink-900`, 2,2 px.

**Précision.** Les icônes gardent l'espacement, la taille et la rotation de
`ImpassableBorderChain` (`web/src/components/MapIconLayers.tsx`),
avec un halo `paper-map` pour rester lisibles sur les symboles de terrain.
Montagnes et marais sont monochromes à l'encre ; le lac seul est coloré.

### Évêchés

L'évêché se lit par trois éléments :

- **Cadre :** les bandes autour de la carte (géométrie de
  `useRegionLayout`) prennent la teinte de leur évêché, bordées d'un filet
  `ink-900` et d'un filet intérieur `brass-300`. Le nom figure dans un
  cartouche `paper-50` à filet `ink-900`, en Cinzel 700 et capitales espacées ;
  la bande n'écrit pas de libellé « Évêché de … (XXX) ».
- **Liseré :** une bande de 10 unités longe l'intérieur de la limite de
  l'évêché, dans sa teinte à 50 %, découpée par l'évêché, sans halo
  lumineux.
- **Chef-lieu :** son nom s'écrit dans la teinte de l'évêché assombrie, avec
  un contraste d'au moins 4,5:1 sur `paper-map`.
- **Calque :** activable depuis la légende
  (`cb.regionsOverlay`), affiché par défaut.

### Contrôle : blasons

- Tout territoire contrôlé (champ `owner` de `state.json`, qu'il appartienne
  ou non à un fief) porte un blason aux armes de son joueur : champ de la
  teinture, pièce du métal.
- Un territoire occupé par une armée d'un autre joueur (allié ou ennemi) ou
  par des rebelles garde le blason de son contrôleur, **grisé** : le champ et
  le métal sont désaturés à luminance égale, le trait d'encre et la pièce
  restent, si bien que les armes se reconnaissent sans la couleur. L'armée du
  contrôleur lui-même ne grise rien.
- Un territoire que ne tient que l'armée qui s'y trouve (hors fief, hors
  capitale de joueur : son contrôle dure autant que l'armée) n'a pas de
  blason : le blason marque le contrôle durable, l'armée marque l'occupation.
  Il en va de même d'un territoire occupé qu'aucun joueur ne contrôle. Une
  case d'un fief ou une capitale de joueur garde son blason, même quand son
  contrôleur y a une armée.
- Un territoire neutre n'a pas de blason.
- Les blasons sont toujours affichés : aucun calque ne les masque.

### Couleurs des joueurs (calque)

- **Calque :** activable depuis la légende (« Couleurs des joueurs »,
  `cb.territoryColorsOverlay`), masqué par défaut. Il se pose sous les
  frontières, la sélection et les pièces, pour ne jamais les masquer.
- **Blobs :** la couleur ne remplit jamais un territoire jusqu'à ses limites.
  Elle prend la forme d'un **blob** : une forme organique arrondie, posée sur
  l'emprise des territoires concernés, avec un fin liseré à la couleur du
  joueur (à 60 % d'opacité) autour de l'aplat. Des territoires voisins qui
  partagent la même couleur (membres d'un même fief, armées d'un même
  occupant) forment un seul blob sur toute leur emprise, rentré de 9 unités
  par rapport à leur contour ; un territoire seul a un blob autour de son
  centroïde, déterministe (semé par le trigramme) et contenu dans le
  territoire. Le calcul vit dans `web/src/lib/territory-blob.ts`.
- **Territoire contrôlé** (case d'un fief ou capitale de joueur) : blob plein
  de la couleur du contrôleur, à 35 % d'opacité. Les territoires d'un même
  fief se fondent en un blob ; la capitale d'un joueur sans fief a le sien.
  Les fiefs n'ont pas d'autre contour : on lit leur étendue à ce blob.
- **Territoire occupé** par une armée qui n'est pas celle de son contrôleur :
  blob de larges bandes diagonales (45°) de la couleur de l'occupant, à 60 %
  d'opacité, par-dessus le blob du contrôleur, qui reste visible entre les
  bandes. Un territoire que personne ne contrôle (tenu par la seule armée)
  laisse le papier de la carte. Les armées d'un même joueur sur des
  territoires voisins forment un seul blob.
- Un territoire neutre n'a pas de blob de contrôle ; une armée de rebelles y
  hachure à la couleur neutre.

**Précision.** Le blason est l'écu de 15 × 19 unités réduit à 80 %, soit
12 × 15 unités ; il se plante à gauche du nom, sa pointe sur la ligne de
base. Chaque joueur a un blason défini une
fois (`<symbol>`), instancié par `<use>` sur chaque pièce ; le blason grisé
est un second symbole, dérivé du premier.

### Fiefs : blason couronné

- La capitale d'un fief porte le blason de son joueur surmonté de la
  couronne du rang du fief (baronnie, comté, marquisat, duché ; mêmes dessins
  que les couronnes des nobles), en `brass-400` cernée d'encre.
- Chaque territoire du fief, capitale comprise, porte sous son blason le
  trigramme de la capitale en petites capitales Cinzel : on lit d'un coup
  d'œil à quel fief appartient une case.
- Un fief de la couronne ([politique.md](politique.md)) porte la couronne
  fermée du roi sur sa capitale.
- Le nom du fief (« Baronnie de Rochevent ») ne s'écrit pas sur la carte :
  il figure dans l'infobulle du blason et dans la fiche du territoire.
  `MapFiefLayer.tsx` ne dessine ni étiquette ovale ni mini-écu.

**Précision.** La couronne de fief mesure 10 × 6 unités, posée sur le haut
du blason ; le trigramme de rattachement fait 6 unités. Un fief vacant garde
sa couronne au-dessus d'un blason `neutral`.

### Armées : figurines et fanion chiffré

- L'armée est un paquet de figurines de face, une par troupe, **six au plus**.
  Chaque figurine, de 5 × 11 unités, porte un casque gris, un visage, un
  surcot aux armes de son joueur (champ de la teinture, pièce du métal) et
  une lance dans la main droite, donc du côté gauche de l'image.
- Les figurines sont toutes droites et de même taille, mais posées sans
  alignement : décalages irréguliers, chevauchements, rangée du fond cachée
  en partie par celle du devant. Le désordre est déterministe (graine
  dérivée de l'identifiant du territoire) : le paquet ne bouge pas d'un rendu
  à l'autre.
- Au-delà de six troupes, des silhouettes grises à 40 % d'opacité, sans
  détail, font masse derrière les six figurines : deux de 7 à 9 troupes,
  trois de 10 à 19, quatre à partir de 20.
- Le fanion est porté par la figurine la plus à gauche du paquet : son mât
  prolonge sa lance, avec la même épaisseur, et s'arrête sur le bord gauche
  du fanion. Le fanion flotte à deux unités au-dessus de la tête de son
  porteur, devant le reste du paquet et des ombres, si bien qu'il reste
  visible quand l'armée est grosse. C'est la bannière à queue d'aronde de
  12 × 8 unités aux armes du joueur ; elle porte l'effectif exact en Alegreya
  700 blanc cerné d'encre (`paint-order: stroke`).
- Une armée rebelle porte des figurines, un surcot et un fanion cendrés, sans
  pièce.
- En vue d'ensemble, le paquet se réduit à la seule figurine porte-fanion ;
  le paquet complet apparaît dès le premier cran de zoom.
- L'armée est dessinée par `LiveLayer`
  (`web/src/components/MapTerritoryLayers.tsx`) à droite de l'étiquette du
  territoire, ses pieds sur la ligne de base du nom ; le blason, à gauche de
  l'étiquette, ne la gêne jamais.

### Nobles : pion et attributs de titre

- Chaque noble est un pion de 11 × 17 unités (socle, corps, tête) à la
  teinture de son joueur, quel que soit son statut : la teinture reste
  visible sur le socle et la tête.
- Les titres s'habillent comme des attributs **cumulatifs** posés sur le pion :

  | Titre | Attribut |
  |---|---|
  | Baron | Surcot aux armes du joueur ; couronne en simple anneau |
  | Comte | Surcot aux armes ; couronne à sept pics |
  | Marquis | Surcot aux armes ; couronne à cinq fleurons |
  | Duc | Surcot aux armes ; couronne à trois fleurons |
  | Roi | Surcot aux armes ; couronne fermée (arceaux, arceau central, croix) ; sceptre tenu à droite |
  | Évêque | Chasuble, mitre et voile de crosse à la couleur de son évêché ; crosse dorée tenue à gauche |
  | Cardinal | Mozzetta écarlate pourpré à liseré or, chapeau à glands ; crosse dorée dont le voile est à la teinte de son évêché |
  | Pape | Robe blanche à croix d'or, tiare, férule dorée sans voile |

  Plus le rang est haut, moins la couronne a de pics : un anneau (baron), sept
  pics (comte), cinq (marquis), trois (duc), puis la couronne fermée du roi.
  Les couronnes sont en `brass-400` cernées d'encre ; sur un pion elles
  reposent à 7 unités au-dessus du socle, à l'échelle 0,62, sans halo de
  papier : le bandeau se détache directement de la tête.
  Le surcot est le même que celui des soldats : champ à la teinture du joueur
  et pièce du métal de ses armes, cerné d'encre, avec une ceinture or.
  Un noble porte la couronne de son plus haut titre séculier et y ajoute ses
  attributs religieux. Toute couronne, de titre ou de courtoisie, remplace la
  mitre de l'évêque et le chapeau du cardinal, dont la chasuble ou la mozzetta se raccourcit pour laisser voir
  le bas du surcot ; chez le pape, elle ceint la base de la tiare et la robe
  blanche se raccourcit de même. La couleur d'un évêché est celle de sa région
  sur la carte (ordre alphabétique des identifiants de région).
- Otage : le pion garde sa teinture et ses attributs, et porte une
  bandoulière aux couleurs de son geôlier (le propriétaire de l'armée qui le
  retient ; cendrée quand il n'est pas connu). Au cachot : le pion garde sa
  teinture et ses attributs, se tient dans une niche voûtée sombre (`ink-900`
  à 38 %, aussi haute que sa coiffe) et traîne un boulet à la cheville.
- **Précision.** Un titre de courtoisie (baronne, comtesse, duchesse, reine ;
  [titres.md](titres.md#titres-de-courtoisie)) se montre par la couronne du
  titre en simple filet `brass-700`, sans remplissage ni surcot : il se lit
  sans se confondre avec un titre réel. Un noble excommunié porte un socle
  cerné d'un pointillé `ink-900`. Les dignités (bâtard, sorcière, astrologue,
  espion…) ne figurent pas sur la carte : publiques, elles sont écrites dans
  les fiches ; secrètes, seul leur propriétaire les voit.
- Plusieurs nobles sur une case se placent côte à côte, espacés de 12 unités.
- **Précision.** La crosse et la férule se tiennent à gauche du pion, le
  sceptre à droite : les pions voisins se peignent de gauche à droite et
  couvriraient une crosse tenue à droite. Le chapeau du cardinal, la mitre de
  l'évêque et la tiare du pape coiffent la tête ; seule la tiare garde sa
  place sous une couronne de courtoisie, qui se pose alors au-dessus.
- Le pion est dessiné par `NobleMarker`.

Les titres de fief ([titres.md](titres.md)), religieux
([religieux.md](religieux.md)) et royaux ([politique.md](politique.md)) sont
livrés, marquisat compris : tous les attributs existent. Partout où un noble
est représenté (`NobleHolder.tsx`, fiches de nobles), la fiche montre le pion
puis les titres en texte, sans pastille de titre. L'arbre de la lignée ne
montre pas le pion : la
captivité d'un noble y est écrite en texte, avec ses titres.

### Bâtiments

- Les silhouettes game-icons.net (`web/src/components/MapMarkers.tsx`)
  sont remplies de la teinture du joueur qui contrôle la case, ou de
  `paper-50` si la case est neutre ; cerne `ink-900`, sans halo.
- La couronne de la capitale est en `brass-700` ; le niveau reste un chiffre
  en haut à droite, en Alegreya 700. Il est omis au niveau 1
  pour un moulin ; un village l'affiche dès le niveau 1. Un village en ruine
  (niveau 0) n'affiche pas de chiffre : sa silhouette est amputée de ses toits
  par une cassure irrégulière, avec des gravats à son pied, et sa description indique « En ruine ». La légende de
  la carte distingue le village en ruine du village intact.

**Précision.** Le stock d'un château ou d'un village s'affiche « 10 R » à côté
du bâtiment, et la légende rappelle que R désigne les ressources ; aucun
« ×10 » isolé n'est affiché.

### Sélection, ravitaillement, intentions et calamités

- **Sélection :** halo `brass-400` de 8 unités à 30 % et trait `brass-700`
  de 2,5 px.
- **Ordres possibles :** à la sélection d'un territoire qui porte une armée
  (hors hiver), une pastille de lettres encre `ink-900` sur papier, posée entre
  ce territoire et chaque voisin, liste les ordres que la frontière laisse
  passer : `A` attaque, `S` soutien, `M` manœuvre (`ASM` frontière
  franchissable, `SM` marais, `M` lac) ; une frontière de montagnes n'a pas de
  pastille. Aucune couleur d'état : la couleur ne distingue que les joueurs.
  Les lettres se lisent à la sélection, sans survol, donc au tactile.
- **Ravitaillement :** emprise de la grille du château ou village sélectionné
  (nœuds + `supply_range`, coupures respectées) : teinte du joueur à 14 % sur
  les territoires couverts, cernée d'un seul contour fusionné (filet du joueur
  de 2,6 px sur liseré `paper-map` de 5,2 px, sans bordures internes) ; la **portée potentielle** (même grille et même portée, armées ennemies ignorées, pour préparer les conquêtes) ajoute les territoires que seule une armée ennemie prive de ravitaillement : hachures du joueur à 14 %, de période 18 et inclinées à l'inverse des bandes d'occupation, cernées d'un filet pointillé du joueur de 1,8 px ; ligne en tirets
  à la teinture du joueur (motifs ci-dessous, « Ordre des calques »).
- **Intentions :** glyphes à la teinture du joueur, dessinés à la plume : la
  forme en teinture, un liseré d'encre `ink-900` de 0,7 unité autour, et une
  seconde copie de la forme en encre, à 55 % d'opacité, glissée de 0,55 unité
  vers le bas et la droite : une ombre discrète qui se lit comme le délié d'un
  trait de plume. Rien ne tremble : les
  formes sont identiques à chaque rendu. Le glyphe dit le type d'ordre ; la
  pastille ronde ne porte que le **tour attendu** (« ? » quand il est
  incertain), sans lettre. Le rendu dit l'état des ordres : des ordres
  **scellés** sont dessinés en teinture pleine, avec le délié d'encre ; des
  ordres **en brouillon** gardent les mêmes glyphes, pleins eux aussi mais
  translucides (60 % d'opacité) et sans le délié d'encre, qu'ils soient
  enregistrés sur le serveur (« Esquissé ») ou seulement saisis (modifications
  non enregistrées, y compris par-dessus des ordres scellés) : le calque ne
  distingue pas ces deux cas. Les marqueurs de la feuille d'hiver (bâtiments
  fantômes, badges, flèches de transfert) suivent la même règle de brouillon.
  L'absence du délié d'encre s'ajoute à la transparence, de sorte que l'état
  ne repose pas sur l'opacité seule. Les glyphes sont définis une fois (`<g>` dans les
  définitions de la carte, `web/src/components/MapIntentGlyphs.tsx`) et
  instanciés par `<use>`.
  - **Manœuvre : empreintes.** Une série d'empreintes de pas alignées sur le
    trajet de la jambe, alternativement gauche et droite, tournées dans le sens
    de la marche (espacement de 8 unités à l'échelle 1, empreintes de 10 unités de long : des pieds nus vus de dessous, avec orteils, plante, voûte et talon, un pied gauche puis un pied droit (symétriques), au liseré d'encre plus fin que les autres glyphes : elles se chevauchent presque). Elles s'arrêtent à
    14 unités de l'armée et à 28 unités du territoire d'arrivée, où se tient la
    pastille. Là où la jambe franchit une frontière de **lac** (une arête
    commune ou, pour deux territoires qui ne se touchent que par un coin, ce
    coin), les empreintes cèdent la place à une **barque** vue de dessus (coque
    en amande, plat-bord, deux bancs, deux rames), centrée sur le franchissement
    et tournée dans le sens du trajet, sur une quinzaine d'unités ; une barque
    tous les 26 unités si l'eau s'étend plus. Une jambe qui reste sur place
    garde son petit arc, terminé par une pointe de flèche cernée.
  - **Attaque : file d'épées.** Une ligne **légèrement courbe** relie l'armée
    attaquante à l'armée qui occupe le territoire attaqué (au centre du
    territoire quand il est vide) en passant par le **milieu de la frontière**
    qu'elle franchit ; elle est faite de petites épées alignées, la pointe vers
    la cible, comme les empreintes d'une manœuvre mais plus petites (une épée
    tous les 20 unités à l'échelle 1, de 14 unités de l'armée à 20 unités de la
    cible). La courbure vient du milieu de la frontière, plafonnée au quart de
    la distance. La pastille du tour se tient à l'arrivée, l'étiquette des
    cartes jouées collée à elle ; le pion et la feuille d'ordres se posent à
    côté de la ligne, vers 40 % de sa longueur.
  - **Pillage : torche.** Une torche inclinée de 38° à côté du pion de l'armée,
    avec la pastille du tour à sa droite.
  - **Transfert : charrettes.** Une série de charrettes vues de dessus (caisse,
    quatre roues, timon) alignées sur le chemin de soutien que le moteur a
    calculé, tournées dans le sens du convoi (espacement de 42 unités). Les
    croix d'interception restent sur les cases concernées.
  - **Nobles et feuille d'ordres.** Le noble qui voyage avec un groupe est un
    petit pion à la teinture, son code écrit à côté (`*` pour « tous les
    restants »). La feuille d'ordres est un rouleau de parchemin déroulé (une feuille
    couleur parchemin, enroulée en haut et en bas) aux lignes de la teinture,
    posée derrière le pion. Ces deux marques se tiennent à côté
    du trajet (à 15 unités), vers 70 % de la jambe.
  - **Pastilles de tour superposées.** Une pastille par ordre. Quand deux
    pastilles se touchent (moins de 17 unités entre leurs centres), la
    suivante glisse perpendiculairement à son trajet jusqu'à trouver une place
    libre.
  - **Écus de soutien.** Le soutien défensif porte son « +N » (N : force du
    soutien, taille de l'armée, +1 si un noble libre du joueur se tient avec
    elle) sur un **écu** à la teinture du soutien, avec le liseré et le délié
    d'encre ; le tour attendu est une petite pastille accrochée à son coin
    supérieur droit. L'écu blanc liseré de la teinture de son propriétaire, à
    côté du fanion de l'armée soutenue, porte « +X », la somme des soutiens
    reçus (`SupportTotalsLayer`). Une armée qui attaque ne peut pas être
    défendue : quand l'armée soutenue attaque le tour même du soutien, cet
    écu est barré d'une croix d'encre.
  - **Soutien défensif : écu sur la frontière.** Un trait de plume effilé (fin
    aux deux bouts, plein au milieu), à la teinture du soutien, relie l'armée
    soutenante à la frontière qu'elle partage avec la case soutenue et se
    termine, à l'intérieur de la case soutenue, par l'écu « +N ». Un écu par
    soutien.
  - **Soutien offensif : file de flèches.** Même principe que l'attaque, avec
    de petites flèches d'arc plus espacées (une tous les 20 unités, sans jamais
    se chevaucher) : la courbe part de l'armée soutenante, ne passe pas par le
    milieu d'une frontière, et vient se ranger **à côté de la ligne d'épées**
    de l'attaque soutenue (côté du soutien, vers la moitié de la ligne).
    Elle l'aborde par un crochet : sa dernière flèche est posée dans l'axe des
    épées, orientée comme elles. Le « +N » (même valeur que ci-dessus) est
    écrit sur cette courbure finale, avec le tour attendu sur une petite
    pastille ; il n'y a ni arc ni écu.
  - La légende de la carte reprend la règle sous l'entrée « Calque
    d'intentions » : « Translucide = esquisse, pas encore scellée ».
- **Calamités et cartes :** pictogrammes à l'encre et au papier ; une
  calamité annulée est barrée d'un trait `ink-900`, pas de rouge. Les trois
  calamités (peste, mauvais temps, famine) partagent le même rendu : glyphe
  `paper-50` cerné d'un liséré `ink-900` de 14/512 du glyphe, opacité 95 %.
  Seul le glyphe les distingue.
- **Voile des calamités :** chaque région frappée reçoit un voile `ink-900`
  à 30 %, plein au cœur de la région et fondu sur 45 unités vers **sa
  frontière** (flou, sans trace des limites de territoires). Le voile est
  neutre, sans teinte de gameplay, et se place sous les frontières et les
  pièces, qui restent lisibles. Une région frappée par plusieurs calamités
  n'a qu'un voile ; deux régions voisines frappées se fondent chacune vers
  leur frontière commune. Il suit le calque « Calamités » de la légende et
  disparaît quand les cartes annulent toutes les calamités de la région.

### Étiquettes

- **Nom :** Alegreya italique 500, 12 unités, `ink-900`, halo `paper-map` de
  3 unités. Les noms de plus de 14 caractères se coupent au trait d'union
  (un seul parmi les 465 communes : Fougères-du-Marais).
- **Code :** Cinzel 700, 8 unités, espacé de 0,08 em, sous le nom. Le
  trigramme reste visible, puisque les ordres s'écrivent avec lui.
- **Territoire ordinaire et territoire particulier :** un territoire sans
  particularité peut ne montrer que son trigramme, en vue synthétique. Un
  territoire particulier (capitale d'un joueur, capitale de fief, chef-lieu
  d'évêché, fief de la couronne) montre toujours son nom complet au-dessus de
  son code, à tous les niveaux de zoom.
- Les autres pièces de la carte (blasons, armées, pions, bâtiments) ne
  s'étiquettent pas d'un code : leur infobulle donne le libellé complet et le
  code entre parenthèses (« Baron Rainaud de Rochevent (RAI) »). Seul le
  trigramme de rattachement d'un fief reste écrit sous le blason, en vue
  synthétique.

**Précision.** Quand le nom d'un territoire ordinaire rendu fait moins de
10 px à l'écran, seul le code s'affiche ; le seuil suit le zoom. Sur la carte
à 4 joueurs (52 territoires), la vue d'ensemble montre les seuls territoires
particuliers et le premier cran de zoom tous les noms. Un nom coupé l'est au
trait d'union le plus proche de son milieu. Le blason se plante à gauche
de la ligne la plus large de l'étiquette (nom ou code), sur la dernière ligne
de base du nom, ou sur celle du code quand le nom est masqué.

### Légende

La légende montre des échantillons de symboles, non des pastilles de couleur :
les cinq terrains, les icônes de frontière infranchissable et le pointillé
franchissable, le blason, le blason grisé, le blason couronné d'un fief,
l'armée (figurines et fanion), le pion
de noble (libre, otage, au cachot, excommunié, et ses attributs de titre) et
les bâtiments. Les boutons des calques (intentions, grille, lignes de ravitaillement,
couleurs des joueurs, évêchés, calamités, cartes) accompagnent la légende.

## Écrans et composants

### Identifiants et liens vers la carte

Les trigrammes de territoire et de noble, les codes de carte (`BT`, `TX`),
de dignité (`BAS`) et d'ordre (`W X`) sont la langue des feuilles d'ordres.
Ailleurs, ils accompagnent un nom, ils ne le remplacent pas.

- **Feuilles d'ordres :** les codes s'écrivent seuls. Toute ligne produite
  par une aide (formulaire d'ordre de titre, carte jouée depuis la main,
  modèle de saisie) porte un commentaire en libellés complets :
  `W X ZRK RVE RVN # Sieur Robert (ZRK) accorde à la baronnie de Rochevent
  (RVE) l'annexion de Ravinval (RVN)`.
- **Carte :** code seul admis pour un territoire ordinaire (voir
  [Étiquettes](#étiquettes)) ; libellé complet et code pour un territoire
  particulier et dans toutes les infobulles.
- **Partout ailleurs** (rapport, poste de commandement, fiche de territoire,
  marque-page Royaume, lignée, scores, menus et listes déroulantes des
  formulaires, messages d'erreur) : libellé complet, puis le code entre
  parenthèses en IBM Plex Mono `ink-500` : « Rochevent (RVE) »,
  « Baron Rainaud de Rochevent (RAI) », « Beau temps (BT) ». Un libellé
  long peut se réduire au nom propre (« Rainaud (RAI) ») dans une cellule
  étroite, jamais au code seul.
- **Lien vers la carte :** dans le rapport et dans le poste de commandement
  (hors zone de saisie), un territoire ou un noble cité est un lien. Le clic
  cadre la carte sur le territoire, ou sur le territoire où se trouve le
  noble, le sélectionne et ouvre sa fiche ; le pion du noble cliqué reçoit
  le halo de sélection. Sur téléphone, le toucher bascule sur l'onglet
  Carte.
- **Style du lien :** le texte garde sa couleur, souligné d'un pointillé
  `brass-700` ; au survol, le soulignement devient plein et le territoire
  visé s'éclaire sur la carte.
- **Messagerie :** dans les messages des joueurs, un nom de commune de la
  carte ou un nom de noble vivant (prénom seul, nom porté avec ou sans
  forme d'adresse : « Hugon », « Hugon de Rochevent », « Baron Hugon de
  Rochevent »), ainsi que le trigramme d'un territoire ou d'un noble vivant
  (« RVE », « HUO »), devient un lien, écrit tel que le joueur l'a tapé, sans
  code ajouté. Un trigramme ne se reconnaît qu'en capitales. Un trigramme
  partagé par un territoire et un noble (les codes ne sont uniques que dans
  leur catégorie) les cite tous deux. La correspondance est exacte, majuscules comprises (seul l'article
  initial d'une commune, « les Saules », s'écrit aussi en minuscule) et ne
  porte que sur des mots entiers : « Saint-Rochevent » ou « Rocheventais »
  ne citent pas Rochevent, « d'Hautebourg » cite Hautebourg. Le nom le plus
  long l'emporte. Un nom porté par plusieurs (nobles homonymes, noble et
  commune) éclaire au survol tous leurs territoires et, au clic, cadre la
  carte sur l'ensemble sans rien sélectionner. Seule l'identité publique
  d'un noble est reconnue, jamais une identité secrète ; les nobles morts
  ne sont pas liés.

**Précision.** Un noble dont la position n'est pas connue du joueur (vue
privée, [information.md](information.md)) ou mort n'a pas de lien : son nom
s'écrit en texte simple, avec une infobulle « position inconnue » ou
« décédé ». Dans la zone de saisie, le comportement reste celui de
[Saisie des ordres](#saisie-des-ordres) : un trigramme complet et valide
recentre la carte, sans clic.

**Précision.** Sur ordinateur, suivre un lien laisse le tiroir sur son
marque-page : la carte se cadre sur le territoire et ses voisins, le
sélectionne, et la fiche reste au poste de commandement jusqu'au cartouche
([Fiche de territoire](#fiche-de-territoire)). Le territoire survolé par un
lien prend un liseré `brass-700` en tirets sur un voile `brass-400`. Une région citée (calamités annoncées, effets régionaux du
rapport) est un lien vers son chef-lieu ; le survol éclaire toute la région.
Survoler ou focaliser une carte d'événement du rapport éclaire de la même
façon tous les territoires qu'elle cite et trace ses flèches : une région
entière pour un effet régional, la source et le territoire ravitaillé reliés
par une flèche pour un ravitaillement, les attaquants et les soutiens d'un
combat chacun sur son territoire d'origine avec une flèche vers le combat,
l'origine et la cible pour un mouvement ou une attaque. Sur téléphone, « Voir »
tient lieu de survol. Dans
les listes déroulantes des formulaires, une région s'écrit comme un
territoire (« Alpilles (ALP) ») et un fief comme dans le marque-page Royaume
(« Baronnie de Rochevent (RVE) »). Les commentaires en libellés complets des
lignes produites par une aide arrivent avec les formulaires dans le tiroir
([Poste de commandement](#poste-de-commandement)).

### Disposition sur ordinateur

La carte occupe toute la largeur ; les panneaux passent dans un tiroir :

- **Barre du haut, fine et sur une ligne :** sceau et « Crown & Borough » en
  Cinzel ; saison, année et tour en texte (« Automne 1002 · tour 7 sur 40 ») ;
  scores (voir [Scores et victoire](#scores-et-victoire)) ; lignée ; pastilles de statut des ordres (« En attente » : cercle en tirets ; « Esquissé » : cercle à moitié plein ; « Scellé » : cercle plein, à la teinture de la maison ; « Rien à sceller » : cercle plein estompé, pour une maison qui n'a rien à sceller (sceller reste possible) ; la même information, en toutes lettres, dans l'infobulle et la liste des joueurs) ; joueur actif en hotseat ; navigation
  Règles et FAQ ; un menu « Partie » qui regroupe la création d'une partie
  (joueurs, graine, années), la résolution forcée et la langue, et porte en
  pied la version et l'icône du dépôt GitHub (`GithubLink`, lien externe). En
  ligne, le bandeau du site porte aussi cette icône, à côté de la langue :
  un joueur sans menu « Partie » la trouve là.
- **Tiroir à droite :** posé sur la carte, avec des onglets en marque-pages
  (Ordres, Rapport, Royaume, Règles) qui dépassent de son bord gauche. Il se replie
  pour rendre toute la carte ; le marque-page actif est en `brass-400`. Les
  onglets tiennent lieu de titre : aucun titre ne répète l'onglet actif
  (`GamePanelCard.tsx`).
- **Action principale :** les boutons d'ordres vivent dans un pied de tiroir
  collant, toujours visible. Le vocabulaire est médiéval, jamais « soumettre » ni
  « envoyer » : statuts « En attente », « Esquissé » (brouillon enregistré sur le
  serveur) et « Scellé » ; boutons « Enregistrer l'esquisse » (secondaire, actif
  seulement si les ordres locaux diffèrent de la version du serveur), « Sceller
  les ordres » (principal ; « Sceller à nouveau » quand des ordres scellés
  diffèrent de ceux affichés, inactif sinon) et « Rompre le sceau » (secondaire,
  seulement sous des ordres scellés). Le pied écrit le statut de la maison et,
  dès que les ordres locaux diffèrent de la version du serveur (« En attente »
  comprise, comparée à « vide »), l'indicateur « Modifications non
  enregistrées » en `brass-700` ; chaque feuille modifiée porte en outre la note
  « Différent de la version du serveur » et son lien « Restaurer depuis le
  serveur » dès que le serveur détient quelque chose. Quitter la page, ou suivre
  un lien vers une autre partie, avec des modifications non enregistrées
  demande confirmation.
- **Échéance du tour :** dans une partie qui a un rythme, la barre du haut (sous
  la barre, sur une ligne à part, au téléphone) écrit pour tous les joueurs et
  observateurs « Prochaine échéance : » suivie de la date et de l'heure locales
  absolues puis du temps restant (« encore 2 j 3 h », « encore 1 h 5 min », puis
  « encore 4 min 10 s » dans la dernière heure ; le compte à rebours se
  rafraîchit à la minute puis à la seconde, sans requête), avec une icône
  d'horloge, en `ink-700`. Une fois l'échéance passée, la ligne devient
  « Résolution automatique engagée » en `brass-700`, le pied du tiroir ajoute
  « L'échéance est passée : les ordres ne peuvent plus changer, et le tour se
  résout seul. » et les boutons « Enregistrer l'esquisse », « Sceller les
  ordres » et « Rompre le sceau » sont inactifs. Sans rythme, rien n'est
  affiché. Le rythme s'écrit en clair dans le salon, sur l'écran d'invitation
  et dans le formulaire de création (aucune échéance, quotidienne à heure fixe
  avec son fuseau horaire, ou durée maximale par tour en heures ou en jours). Le
  fuseau horaire se choisit dans une liste déroulante à recherche (combobox ARIA,
  fuseaux IANA, navigable au clavier) qui propose d'abord celui du navigateur ;
  taper filtre la liste et seul un fuseau de la liste est accepté.

**Précision.** Le tiroir mesure 384 à 416 px ; la
carte se recadre quand il s'ouvre ou se replie. Un bouton sous les
marque-pages le replie ; un marque-page le rouvre. Aucun bandeau « Carte
publique · vue commune » n'est posé sur la carte ; l'aide aux gestes
est dans la légende, dont le bouton se trouve en haut à gauche de la carte pour
laisser le bord droit aux marque-pages. Le bouton de navigation qui ramène à
la partie depuis les Règles ou la FAQ s'appelle « Carte », pour ne pas se
confondre avec le menu « Partie ». Une erreur d'enregistrement ou de scellement s'affiche dans le pied
collant, au-dessus du statut. En ligne, la résolution forcée
figure aussi dans le menu « Partie », avec sa confirmation.

### Téléphone

- Navigation d'application par une barre d'onglets en bas : Carte, Ordres,
  Rapport, Royaume, Règles. Chaque vue a tout l'écran ; aucun panneau glissant
  (`web/src/components/ui/panel-sheet.tsx`) ne recouvre la carte.
- **Carte :** plein écran, ouverte sur les territoires du joueur. La fiche
  d'un territoire touché s'ouvre en bas de l'écran, sur la même largeur que
  le cartouche de l'ordinateur (voir [Fiche de territoire](#fiche-de-territoire)).
- **Ordres :** écran partagé, la carte en haut et la saisie en bas. La carte
  suit la saisie : taper ou compléter un trigramme la recentre sur ce
  territoire et le sélectionne ; toucher un territoire sur la carte insère
  son trigramme à la position du curseur.
- **Rapport :** toucher un événement bascule sur la carte, cadrée sur
  l'événement.
- L'en-tête tient sur une ligne : sceau, saison et tour, scores et un menu
  pour la langue et les réglages. Rien ne déborde.
- Toute cible tactile mesure au moins 44 × 44 px.

**Précision.** Dans l'onglet Ordres, la carte prend environ 40 % de la hauteur,
au-dessus du clavier virtuel ; la synchronisation ne se déclenche que sur un
trigramme complet et valide, pour ne pas faire sauter la carte à chaque
frappe.

**Précision.** Le téléphone s'ouvre sur l'onglet Carte. Le cadrage sur les
territoires du joueur garde la carte pleine : il ne montre jamais de papier
vide au-delà de son bord. La barre du haut écrit la saison et le tour en
abrégé (« Automne 1002 · 7/40 ») ; le joueur actif du hotseat, la navigation,
la langue et l'icône du dépôt GitHub passent dans le menu « Partie » (cible
de 44 px sous 1024 px, 32 px au-delà), la lignée s'ouvre depuis le
marque-page Royaume. En ligne, la partie ne garde que sa propre barre :
retour, saison et tour, scores, salon et menu ; l'état du réseau n'y apparaît
que hors ligne. Le pied « Sceller les ordres » n'accompagne que l'onglet
Ordres.

### Saisie des ordres

La saisie reste textuelle, assistée :

- **Coloration :** trigrammes, verbes et quantités ont chacun leur style
  (IBM Plex Mono ; verbe en `brass-700`, trigramme sur fond `paper-100`).
- **Numéros de ligne :** chaque ligne du texte porte à gauche son numéro, en
  petit et en `ink-500`, sur la première rangée de la ligne (une ligne
  repliée ne le montre qu'une fois) ; ce sont les numéros de ligne du texte,
  à partir de 1, que reprennent les étiquettes `-X (Y)`, l'estimation et le
  détail « Ligne N » de la feuille d'hiver. Les numéros sont dessinés dans le
  miroir de coloration, dans une gouttière de même largeur sur le champ et sur
  le miroir : ils ne décalent jamais le texte, ne se sélectionnent ni ne se
  copient, et sont masqués aux lecteurs d'écran.
- **Autocomplétion :** les trigrammes proposés sont ceux que la position
  rend plausibles (territoires adjacents d'abord), avec le nom de la commune.
- **Lien avec la carte :** cliquer un territoire insère son trigramme à la
  position du curseur ; un trigramme saisi recentre et sélectionne la carte
  (voir [Téléphone](#téléphone)).
- **Validation en direct :** les erreurs de
  `POST /api/games/{id}/orders/preview` s'affichent sur la ligne fautive, en
  soulignement `vermilion-700` et en message sous la zone. Le client ne
  réimplémente aucune règle d'ordre (voir [architecture.md](architecture.md)) ;
  l'autocomplétion ne fait que suggérer.
- Le même principe s'applique aux investissements d'hiver et aux cartes
  spéciales.

**Précision.** La coloration est lexicale : mot de deux ou trois lettres (code
d'une carte, d'un territoire ou d'un noble), verbe d'une lettre, nombre,
commentaire. Elle ne juge jamais un ordre, qu'il
soit valide ou non. Une erreur de la prévisualisation est soulignée en vague
`vermilion-700` sur la ligne fautive de la zone qui la contient (chaîne d'un
noble, ordres d'hiver ou cartes spéciales), avec son message sous cette zone ;
une erreur sans ligne n'apparaît que comme message. Une zone modifiée depuis
la dernière prévisualisation garde ses messages, sans numéro de ligne ni
soulignement, jusqu'à la prévisualisation suivante.

**Précision.** L'autocomplétion s'ouvre sous la zone dès deux lettres tapées
hors d'un commentaire, une seule lettre restant un verbe, ou à la demande,
même sans lettre : Ctrl+Espace, Alt+↓ (Ctrl+Espace est pris par macOS) ou le
bouton loupe en haut à droite de la zone, seul moyen sur téléphone. Elle cherche par code ou par nom, sans tenir compte des
accents (« reve » trouve « Révelin (REV) »), parmi les territoires de la carte,
les nobles connus et les cartes de la main. Les codes que la place attend
viennent d'abord, puis ceux du joueur, puis les autres, douze au plus ; sans
lettre, seuls les premiers s'affichent. Dans une chaîne, la place se lit d'après
les lignes précédentes : en tête de ligne, la position de l'armée (au premier
ordre, chaque armée, celles du joueur d'abord) et ses voisins ; après un
déplacement ou un soutien, les voisins franchissables ; dans une
manœuvre, la position et ses voisins. Dans la feuille d'hiver et les cartes
spéciales, chaque ordre a ses places : une carte de noble puis un château ou un
village du joueur pour `R N`, un noble d'un autre joueur pour `O N`, les cartes
de la main après `P`, puis la cible de chaque carte (le village seed d'une
région pour Beau temps, un territoire en révolte possible pour Révolte…). Les
ordres de titres lisent leurs places dans les aides d'hiver du serveur
(nobles excommuniables, enquêteurs, juges, Sorcières…). Les flèches
choisissent ; Entrée ou Tab insèrent le code d'une liste demandée ou parcourue
aux flèches, et gardent sinon leur rôle (aller à la ligne, quitter la zone),
pour qu'un mot de deux lettres ne soit jamais remplacé à l'insu du joueur.
Échap ferme la liste jusqu'à la lettre suivante ; un code déjà complet n'ouvre
rien. Seule l'option choisie défile dans la liste : le panneau ne défile que
vers une liste demandée.

**Précision.** Une zone de saisie qui prend le focus devient la seule cible
de la carte : un anneau `brass-700` l'entoure et la ligne d'aide des
formulaires l'annonce, à une place réservée pour que rien ne bouge en
dessous. Un Ctrl/Cmd+clic sur un territoire, ou le bouton « Utiliser pour
l'ordre » de sa fiche, y écrit son code à la position du curseur, espacé de ses
voisins, à la place du code en cours de frappe (un verbe d'une lettre reste) ;
il ne change pas la sélection de la carte. Un simple clic sélectionne seulement
le territoire et ouvre sa fiche ; au toucher, le bouton de la fiche est le seul
geste. Avec une souris, le
curseur revient dans la zone ; au toucher, le clavier du téléphone reste fermé
au-dessus de la carte. Un formulaire déplié dans le tiroir passe avant la
zone de saisie. Tout focus ou clic ailleurs que sur la carte et dans cette
zone, ou Échap sans liste ouverte, rend ses clics à la carte. À l'inverse, un
code de territoire de trois lettres cadre la carte sur ce territoire et le
sélectionne quand il est fini (suivi d'une espace, d'un retour à la ligne ou
d'une parenthèse) ou choisi dans la liste, jamais pendant la frappe d'un nom ;
un code qui désigne aussi un noble ne bouge pas la carte. Sur téléphone,
l'onglet Ordres reste affiché.

**Évolution possible.** Des cartes d'ordres (choisir un verbe, puis la cible
sur la carte, et réordonner les cartes) pourront s'ajouter plus tard, comme
une seconde vue de la même chaîne, sans retirer le texte assisté. Elles
s'appuieraient sur les ordres parsés que renvoie la prévisualisation, déjà
utilisés par la surcouche d'intentions (`web/src/lib/intent-overlay.ts`).

### Saison

- Aucun widget dédié : l'ambiance annonce la saison. La carte prend le voile
  de la saison (tableau [Saisons](#saisons)) ; l'interface en reprend la
  teinte d'interface sur un filet sous la barre du haut et sur le marque-page
  actif du tiroir.
- En hiver s'ajoutent la neige et le panneau d'ordres d'hiver en
  `winter-100` et `winter-700`.
- Sous la feuille d'ordres d'hiver, deux sections repliables, fermées au départ
  avec un résumé d'une ligne : « Qui paie chaque ligne » dit pour chaque ligne
  qui dépense ou demande un stock quelles cases la paient, par ordre de
  proximité (case, quantité prélevée, ce qui reste) ou, quand le moteur la
  refuse, quelles cases auraient pu la payer et la raison (par exemple « cible
  hors de toutes vos grilles ») ; « Conservation de fin d'hiver » suit chaque
  stock à travers le rapatriement, la répartition et la division
  (`⌈avant/2⌉ = conservé`) et donne les totaux, avec la raison pour laquelle le
  total conservé peut dépasser la moitié du reste (arrondi à l'unité supérieure
  par stock, 1 R minimum par nœud). Survoler ou focaliser une ligne de « Qui paie
  chaque ligne » ne surligne aucune zone de la grille : la couche des ordres
  d'hiver de la carte (couche 12) dessine seulement, tant que la ligne est
  survolée, les lignes de paiement (points fins, courbes `ink-900` de chaque case
  qui paie vers la cible) et agrandit en `ink-900` les étiquettes `-X (Y)` de
  cette ligne ; aucune couleur ne porte cet état.
- Sous la ligne « Troupes : X/Y » de la même feuille, une troisième section
  repliable (même gabarit, fermée au départ) détaille le plafond Y terme à
  terme, la liste ordonnée des armées démobilisées avec leur classement (grille,
  capitale du fief, capitale de la maison, `∞` si inatteignable) et les leviers
  pour l'éviter ; survoler ou focaliser une armée de la liste éclaire son
  territoire sur la carte. Territoires et nobles y suivent la règle « libellé
  puis code ».
- La saison, l'année et le tour restent écrits en toutes lettres dans la
  barre du haut, pour ne jamais dépendre de la couleur seule.

### Textes d'aide

Les explications du poste de commandement (ordres d'hiver, cartes
spéciales, ordres de titres, main, chaînes d'ordres, en-têtes des fenêtres
d'ordre) sont réduites à un résumé et à un texte complet à la demande.

- Chaque section porte **une seule ligne** de résumé sous son titre, en
  `ink-500`.
- Un bouton « ? » (cercle `line-strong`, 24 px, cible de 44 px sur téléphone)
  à droite du titre ouvre un popover avec le texte complet et un lien
  « Voir la règle » vers la section correspondante du marque-page Règles.
- Les syntaxes d'ordre (`D C KIND`, `R N CCC XXX`…) ne s'écrivent pas dans
  les phrases : elles apparaissent dans les modèles de saisie et dans
  l'autocomplétion.
- Une information d'état (calamités prévues par l'astrologue, deck restant,
  limite de main) n'est pas une aide : elle reste visible, sous forme de
  donnée courte (« Deck : 43 · Main : 5/6 »).

**Précision.** Le résumé tient en 80 caractères au plus. Le popover se ferme
par Échap ou un clic à l'extérieur ; il n'est jamais ouvert par défaut.

### Poste de commandement

De haut en bas, sous les marque-pages : trésor, ordres de titres, main de
cartes, saisie des ordres, pied collant d'envoi.

- **Trésor :** un bandeau d'une ligne donne stock, revenu par tour d'action,
  consommation et, s'il y en a un, le risque de famine en `warning-700`
  (« ⚖ 20 R · +10 R / tour · −1 R · famine : aucune »). Un clic le déplie
  sur le détail (hors fief, fiefs, moulins, rente royale, taxes…),
  où chaque fief et territoire s'écrit en toutes lettres
  (« Baronnie de Rochevent (RVE) : +3 R »).
- **Ordres de titres :** groupés par titulaire. Chaque noble qui peut émettre
  un ordre de titre a une ligne : son pion avec ses attributs, son nom et ses
  titres en texte court, puis ses actions en boutons secondaires au libellé
  court (« Excommunier », « Accorder une annexion »). Les ordres de fief vont
  sous le titulaire du fief, ceux de la couronne sous le roi ou le régent,
  ceux des dames sous la dame. Le code de l'ordre (`X E`, `W X`) reste dans
  l'infobulle du bouton.
- **Réglage d'un ordre :** le bouton déplie un formulaire dans le tiroir,
  sous la ligne du titulaire (`OrderDialog.tsx`), sans fenêtre modale. La carte reste visible : un Ctrl/Cmd+clic sur un territoire
  ou un noble (ou le bouton « Utiliser pour l'ordre » de la fiche du
  territoire) remplit le champ actif, signalé par un anneau `brass-700` ; un
  simple clic sélectionne sans remplir. Le
  formulaire montre la ligne d'ordre produite en IBM Plex Mono, avec son
  commentaire en libellés complets, puis « Annuler » et « Ajouter l'ordre ».
  Ses listes déroulantes proposent « Ravinval (RVN) », pas « RVN ».
  Un seul formulaire est ouvert à la fois.
- **Main de cartes :** un éventail de petites cartes à jouer (56 × 80 px) :
  pictogramme à l'encre, nom, code en pied. Trois familles se distinguent
  par le filet et la pièce d'angle, pas par une couleur vive : cartes
  spéciales (filet `brass-700`), cartes de noble et de prétention (filet
  `ink-900`, pion en angle), dignités (double filet). Un clic sur une carte
  ouvre « Jouer » et « Défausser », qui insèrent la ligne dans la saisie ;
  aucune croix permanente n'est affichée. Une carte défaussée ce tour est
  grisée et barrée. Le deck et la limite de main s'écrivent sous l'éventail :
  « Nobles : 5 · Événements : 12 · Main : 2/6 ». Les deux compteurs de deck
  sont des boutons qui ouvrent un popover montrant tout le contenu du deck en
  petites cartes identiques à celles de la main (sans actions), avec leur
  « ? » ; le popover se ferme quand ce « ? » envoie vers les règles.
  Chaque carte jouable porte en angle un petit « ? » (20 px) qui ouvre le même
  popover que les titres de section : une phrase d'explication et un lien
  « Voir la règle » vers la sous-section des règles qui décrit la carte
  (deck de nobles, prétentions, dignités, cartes bonus, calamités ; les
  calamités ne se jouent pas et n'apparaissent que dans le popover d'un deck).
- **Calamités à venir :** l'encadré est en `warning-100` et
  `warning-700`, non en rouge : une prévision n'est pas une erreur.
- **Saisie :** une zone par noble au printemps, en été et en automne, la zone
  des cartes de noble au-dessus ; une seule zone en hiver (voir
  [Saisie des ordres](#saisie-des-ordres)).

**Précision.** Sur téléphone, l'éventail défile horizontalement et chaque
carte mesure au moins 64 × 88 px.

**Précision.** Les ordres qui engagent toute la maison (mariage, dissolution,
procès, fondation ou attribution d'un fief) ferment la liste sous « Ordres de
la maison » ; les ordres de fief vont sous le titulaire quand ils ne
concernent que ses fiefs. Le formulaire déplié prend pour champ actif le
premier champ qui accepte un territoire ou un noble, ou le dernier que le
joueur a touché ; un Ctrl/Cmd+clic sur un territoire (ou le bouton « Utiliser
pour l'ordre » de sa fiche) y met ce territoire, ou le noble qui s'y trouve, et
ne change pas la sélection de la carte. Le commentaire
d'une ligne écrit chaque territoire « Rochevent (RVE) ». Le formulaire garde
le texte d'aide de l'ordre derrière son « ? ».

**Précision.** En hiver, le bandeau de trésor n'écrit que le stock et le
revenu : il n'y a ni ravitaillement ni famine à prévoir. Le risque de famine
compte les armées menacées (« famine : 2 armées »). La main réunit cartes
spéciales et cartes de noble dans un seul éventail, en toute saison ; les
commandes de la carte choisie (« Jouer », « Défausser », ou les ordres d'une
carte spéciale en saison d'action) s'affichent sous l'éventail. Une carte
spéciale en plusieurs exemplaires porte un « ×2 » en coin.

**Dépenses d'hiver.** Sur la carte, chaque stock débité par la feuille d'hiver
porte une étiquette de parchemin `-X (Y)` : `X` R dépensées, `Y` numéro de la
ligne d'ordre (une étiquette par ligne si plusieurs), et le stock restant du
village. Le titre de l'étiquette détaille la ligne. La feuille d'ordres écrit,
une ligne d'estimation `X/Y R dépensées · reste Y-X R en stock` (`Y` le stock
payeur avant ordres), avec « dont N données » quand un don `G` y est prélevé ;
elle se met à jour à chaque ordre saisi. Le détail de la conservation (arrondi
à l'unité supérieure, 1 R minimum par nœud) n'est pas dans cette ligne : il est
dans la section repliable « Conservation de fin d'hiver ».

### Marque-page Royaume

Le marque-page « Royaume » regroupe ce qui concerne tout le royaume
(`CrownPanel.tsx`, `ReligiousHierarchyPanel.tsx`) :

- **Couronne :** roi, reine (ou reine douairière), régent, fiefs de la
  couronne avec leur nombre de territoires.
- **Église :** pape, cardinaux, puis un évêque par évêché, « vacant » en
  italique `ink-500`.
- Chaque titulaire s'écrit avec son pion à attributs, son nom complet suivi
  de son code entre parenthèses, et la teinture de son joueur en pastille ;
  un fief de la couronne s'écrit « Baronnie de Rochevent (RVE) · 4
  territoires ». Noms et fiefs sont des liens vers la carte.
- En pied : un bouton « Ouvrir la lignée et les alliances ».

Rien d'autre ne se pose sur la carte en dehors de la légende et des contrôles de
zoom.

### Fiche de territoire

Sélectionner un territoire ouvre un **cartouche** posé sur la carte, relié au
territoire par un trait d'encre ; le tiroir reste consacré aux ordres.

- **En-tête :** nom en Alegreya italique suivi du code entre parenthèses,
  blason, terrain.
- **Une ligne par sujet,** absente quand elle est vide : fief et rang (avec la
  couronne), titulaire, capitale ou cité et sa défense, ressources et revenu
  du territoire, armée (figurines, effectif, ordre), nobles présents (une rangée de
  pions à attributs, leurs noms au survol ou au toucher), bâtiments.
- Le revenu s'écrit une seule fois, sous la forme « 40 R · +3 R / tour ».
- Le cartouche se ferme par Échap, par la croix ou en sélectionnant ailleurs.
- Une barre de poignée en tête permet de le **déplacer** par glisser-déposer ;
  il reste dans les limites de la carte, et la barre reste visible quand la
  fiche défile. Tant qu'il n'a pas été déplacé, il suit son territoire au zoom
  et au pan ; une fois déplacé, il garde sa place à l'écran, et le trait d'encre
  le relie au territoire tant que celui-ci est à l'écran.
- Le bouton « réduire » de la barre le replie en **pastille** (poignée, nom et
  code du territoire, bouton « Utiliser pour l'ordre » quand un champ attend un
  territoire, bouton pour rouvrir, croix) : le territoire reste
  sélectionné, avec sa zone et sa ligne de ravitaillement. Choisir un autre
  territoire ramène la fiche à sa position par défaut ; elle reste réduite ou
  ouverte comme elle l'était, à l'image du « Détails ».
- Sur téléphone, la fiche s'ouvre en bas de l'onglet Carte, sans poignée ni
  réduction.

**Précision.** Le cartouche mesure 280 px de large au plus (200 px réduit en
pastille). À sa position par défaut, il se place du côté du territoire le plus
éloigné du tiroir et ne cache jamais le territoire sélectionné ; déplacé, il
peut le recouvrir. Le détail d'un noble (statut, propriétaire, dignités) s'ouvre
en popover depuis son pion.

**Précision.** Un « Détails » replié en pied du cartouche porte ce qui sert à
préparer les ordres sans tenir dans une ligne : la région et son chef-lieu,
le revenu du fief, les effets actifs, la pile d'ordres de l'armée, le
ravitaillement (source, distance, besoins) et l'aperçu de transfert. Le tiroir
ne montre pas la fiche : il reste consacré aux ordres.

### Scores et victoire

Le popover des scores (`Scoreboard.tsx`) montre une
carte par joueur, avec ses armoiries, son score de titres en Alegreya 700,
l'objectif, le mode (seul ou allié) et, en fin de partie, la victoire. Le mode
s'écrit en texte (« seul »), jamais en étiquette « SOLO » ; le score du joueur actif
est en `brass-700`.

Le résultat de chaque maison (victoire majeure, mineure, échec, « objectif
atteint » en cours de partie) et le classement de fin de partie viennent d'un
même module, `lib/victory-outcome.ts` (`outcomeOf`, `rankHouses`) : le popover
des scores et la chronique ne recalculent jamais ce résultat chacun de leur
côté. Une maison est couverte par une victoire majeure directement ou par son
conjoint d'une victoire conjointe ; le classement range les maisons par
résultat (majeure, mineure, échec), puis par score total décroissant, puis par
nom.

### Fin de partie (chronique)

Une partie terminée s'ouvre sur la chronique du royaume
(`ChronicleDialog.tsx`), une modale plein écran du même gabarit que la
lignée (`inset-2`, `sm:inset-6`, fond `paper-50`, voile `ink-900/50`), à chaque
arrivée du joueur sur la partie : une seule fois par chargement de page, et
elle reste fermée une fois refusée, y compris quand la partie se termine en
direct.

- **En-tête :** le titre « Chronique du royaume » et un bouton de fermeture.
  Une piste d'onglets en dessous porte les sections de la chronique :
  « Classement », « Chronique », « Courbes », « Maisons » et « Lignée ». La chronique
  (`GET /api/games/{id}/chronicle`) est lue à chaque ouverture de la modale et
  gardée tant qu'elle reste ouverte ; « Chronique », « Courbes » et « Maisons »
  n'existent que si la partie fournit cette lecture, et affichent un message d'attente,
  puis un message d'erreur avec « Réessayer ».
- **Onglet Classement :** un cartouche en `brass-300/30` à filet `brass-700`
  désigne la maison couronnée (écu, nom en Alegreya, une ligne par maison
  d'une victoire conjointe) ou écrit « Aucune maison ne remporte la couronne. ».
  Dessous, une carte par maison dans l'ordre du classement : rang, écu, nom,
  résultat (`brass-700` pour la victoire majeure, `ink-700` pour la mineure,
  `vermilion-700` pour l'échec), total en Alegreya 700, puis le détail des
  titres, des mariages, des otages et la part de l'allié.
- **Onglet Chronique :** les distinctions de la chronique puis la frise des
  faits marquants, sur le registre du parchemin (`paper-100`, filet double
  `brass-700/60` et fleurons d'angle en SVG). Quatre tableaux, masqués quand
  aucune de leurs distinctions n'existe : « Gestes d'armes » (Épée d'honneur,
  Champ de Mars, Rempart Inviolé), « Faits de cour » (Étoile montante, Dernier
  Souffle, Le Galant, Dame au masque), « Terres du royaume » (Terre
  d'Abondance, Bannière Errante, Fief maudit) et « Fortunes des maisons » (Le
  Phénix, Roue de Fortune, Faiseuse de rois). Une carte par distinction : un
  sceau (anneau de laurier en SVG autour d'un pictogramme à l'encre), le nom
  sur un phylactère `brass-300`, le lauréat (écu de sa maison ; pour un
  territoire, un écu portant son trigramme et son nom, avec l'écu de la maison
  quand un fief a un seigneur), une phrase de citation en Alegreya italique
  qui dit les faits exacts (qui, quoi, où, quand, combien), et le bouton
  « Relire la chronique de l'an X » qui ferme la modale et ouvre le rapport de
  ce tour. La citation de l'Épée d'honneur nomme la dernière victoire (lieu,
  adversaires) ; celle de l'Étoile montante, le premier fait d'éclat (le titre
  obtenu, ou la bataille gagnée, avec son lieu et ses adversaires) ; celle de
  Dernier Souffle, la cause de la mort, le lieu et la maison dont la carte l'a
  causée quand ils sont connus ; celle de la Dame au masque, la dignité cachée
  qu'elle a portée et la fin du secret ; celle du Phénix et de la Roue de
  Fortune, l'influence au point bas ou haut puis à la fin de la partie. Le nom
  et la citation du Galant s'accordent au sexe du noble (« La Galante », « a été
  mariée »). Les distinctions qui comptent des faits (Épée d'honneur, Champ de
  Mars, Rempart Inviolé, Bannière Errante, Fief maudit, Faiseuse de rois, Le
  Galant) ajoutent sous la citation une liste
  repliable (`<details>`, repliée par défaut, ouvrable au clavier) intitulée
  « Voir les N hauts faits » (« Voir les N unions » pour le Galant, « Voir les N
  changements de mains » pour la Bannière, « Voir les N infortunes » pour le
  Fief maudit, « Voir les N élections » pour la Faiseuse de rois) : une ligne
  par fait, datée, avec son bouton « Relire la chronique » (victoire : lieu,
  adversaires, assaut ou défense ; combat : maisons et vainqueur ; assaut repoussé :
  assaillants et issue ; union : conjoint, maison, date et fin, dissoute, rompue
  par un décès ou toujours en vigueur ; changement de mains : qui perd, qui prend,
  comment ; infortunes du fief : calamités, changements de seigneur et tours
  d'occupation, autant que les trois comptes de la citation ; élection : charge,
  élu et sa maison, voix données). La citation de la Bannière nomme son détenteur
  final, celle de la Faiseuse de rois compte les élections décidées. Seules les distinctions de personnage ajoutent « Ceux que la chronique cite
  aussi » (jusqu'à deux accessits, chacun avec son écu et sa valeur). Avant la
  fin de la partie, aucune distinction n'existe et seule la frise s'affiche.
  Les maisons concernées se montrent en écus (`ShieldIcon`, 20 px de haut, nommés
  par `aria-label` et `title`, le texte disant toujours les maisons) : la carte
  du Champ de Mars montre en tête les maisons qui s'y sont battues, la plus
  fréquente d'abord ; chaque ligne de liste porte les écus de ses maisons (les
  belligérants d'un combat, le vainqueur d'abord et cerclé de `brass-700` ; la
  maison qui perd puis celle qui prend, reliées par une flèche, pour un
  changement de mains, de seigneur ou une occupation, un côté libre ou abandonné
  étant un écu en pointillé « Aucune maison » ; la maison de l'élu ; celle du
  conjoint). La liste de la Bannière Errante s'ouvre sur la chaîne de ses
  détenteurs successifs, en écus reliés par des flèches. Au-delà de six écus, un
  « +N » suit. La frise place devant chaque fait les écus des maisons qu'il
  concerne (belligérants d'une bataille avec le vainqueur marqué, perdant puis
  conquérant d'un fief, geôlier puis otage, maisons des noces, de l'élu, de la
  calamité, du défunt...). La frise groupe les faits par année et saison, avec un pictogramme à l'encre
  par genre (bataille, fief, mariage, élection, décès avec sa cause, calamité
  avec les maisons touchées, fondation de fief, annexion, village né, otage,
  prétention, bâtard, dignité, perte de troupes, impôt...), un
  filtre par genre (puces à bascule, « Tous » par défaut) et un bouton
  « Relire la chronique » par fait. Les citations de l'Épée d'honneur, de
  l'Étoile montante, de la Dame au masque et de la Faiseuse de rois ont une
  forme au singulier (« 1 victoire »).
- **Onglet Courbes :** un graphique en SVG d'une mesure au choix (influence,
  territoires, mariages, troupes, ressources, nobles ; puces à bascule) avec
  une ligne par maison dans sa couleur, sans marqueur de point : la couleur
  seule distingue les maisons (la palette héraldique, au moins 3:1 sur le
  papier sauf le céleste, à 2,7:1) et le tableau masqué à l'écran porte les
  valeurs. Les alliances ne se lisent que sur l'**influence** : les autres
  mesures (territoires, mariages, troupes, ressources, nobles) ne montrent que
  des courbes pleines, une par maison, sans bande, sans somme, sans pointillé
  d'alliance, sans écu d'alliance ni entrée de légende ou d'infobulle sur les
  alliances, et leur échelle verticale s'ajuste aux seules courbes des maisons.
  Sur l'influence, des bandes verticales `brass-300` à 28 % couvrent les tours où deux
  maisons sont alliées (les deux écus en tête de bande). Sur ces bandes, la
  courbe propre de chacune des deux alliées passe en **pointillé rond** court
  (points de 2,4 px espacés de 4 px, dans sa couleur), pleine partout ailleurs :
  chaque ligne est coupée aux bords de la bande, sans rupture aux jonctions. La
  somme de la mesure des alliées est une courbe en **tirets longs** (8 px, 8 px)
  qui **alterne les couleurs des deux maisons** : le même tracé dessiné deux fois,
  un tiret dans la couleur de la première, le suivant dans celle de la seconde.
  À l'extrémité droite du tracé, dans une marge réservée, l'**écu** de chaque
  maison marque la fin de sa courbe (au dernier tour), relié à la valeur exacte
  par un petit trait de rappel coudé ; quand plusieurs courbes finissent à la
  même valeur ou plus près qu'une hauteur d'écu, les écus s'empilent en
  colonne, dans l'ordre des valeurs, centrés sur leur valeur moyenne et sans
  jamais se recouvrir. La somme d'une alliance qui dure jusqu'au dernier tour
  ajoute ses deux écus (trait de rappel en pointillé) à cette colonne. La
  légende donne, par maison, un trait de sa couleur et son écu, le pointillé de
  « Courbe propre pendant l'alliance » et, par alliance, un échantillon de la
  courbe alternée. Le survol (ou le focus clavier) d'un tour ouvre
  une infobulle avec la valeur de chaque maison, suivie des faits du tour ; un
  tableau masqué à l'écran porte les mêmes valeurs pour les lecteurs d'écran.
  L'application n'a pas de thème sombre. Les faits datés de la
  mesure choisie se marquent par des **barres verticales** : chaque tour qui en
  compte a une fine barre `brass-700` semi-transparente sur toute la hauteur du
  tracé, posée sous les courbes, avec un **cartouche** par fait posé sur le
  tracé lui-même, sans zone dédiée. Un cartouche est un petit phylactère de
  l'art des distinctions (`paper-100` voilé de `brass-300`, bords échancrés,
  filet `brass-700` doublé d'un pointillé intérieur) relié à la barre par un
  trait de rappel ; il porte l'écu de la ou des maisons concernées (les deux
  époux d'un mariage, le geôlier puis l'otage, les maisons touchées pour une
  calamité, aucun si le rapport n'en nomme pas ; au-delà de deux écus, un « +N »
  les suit, et l'infobulle nomme les maisons) puis un
  texte court en `ink-900` (18 caractères au plus, le texte entier dans
  l'infobulle). Les cartouches d'un même tour s'empilent sur un seul côté de
  leur barre, à une hauteur choisie par calcul : pour chaque position candidate
  (à gauche ou à droite de la barre, tous les 4 px de hauteur, dans le tracé),
  on mesure la longueur des courbes qu'elle recouvrirait, avec un coût
  rédhibitoire pour le recouvrement d'un autre cartouche et un coût modéré pour
  une autre barre, et la moins coûteuse l'emporte. Les piles se placent des plus
  hautes aux plus basses et ne sortent jamais du tracé ni ne se recouvrent ;
  un tour qui n'a plus de place libre dessine moins de cartouches, jusqu'au
  seul « +N », puis aucun (ses faits restent dans l'infobulle du tour). Survoler une barre ou
  donner le focus à un cartouche le passe au-dessus des autres et épaissit la
  barre. Mesures et faits : influence (fondation de fief, otage, noces),
  territoires (annexion, conquête d'un fief, village né de la prospérité), mariages (noces avec les
  prénoms des époux, prétentions, bâtards), troupes (sacrifice, boucherie,
  peste : « -N » troupes perdues, seulement quand des troupes sont perdues),
  ressources (mauvais temps et mauvaise récolte, les deux calamités qui font
  varier les ressources ; impôts : impôt seigneurial d'un seigneur sur son fief,
  impôt royal du roi sur un fief qu'il ne tient pas, dîme d'un évêché, avec
  l'écu de la maison qui prélève et la commune du fief ou de l'évêché ; la peste
  n'y figure pas, elle est une perte de troupes), nobles (évêque, cardinal, pape, roi
  par élection, cardinal et dignités par carte ; une dignité cachée n'est dite
  qu'à sa révélation tant que la partie court, à sa remise une fois finie).
  **Taille réelle :** le tracé est dessiné à sa taille réelle en pixels, pas
  mis à l'échelle : polices, épaisseurs de trait, écus de fin de courbe et
  cartouches gardent la même taille quelle que soit la place, et une zone plus
  grande montre plus d'espace (axe plus aéré, davantage de cartouches posés),
  pas des glyphes plus gros. Le placement des cartouches et des écus est
  recalculé sur la taille mesurée.
  **Zoom et plein écran :** une rangée compacte de boutons-icônes (28 px,
  filet `line`, infobulle et nom accessible : « Zoomer », « Dézoomer »,
  « Tours précédents », « Tours suivants », « Réinitialiser le zoom ») se pose
  **sous** le tracé, juste sous l'axe des tours, avec l'étendue affichée en
  petit (« Tours 2 à 4 ») et, à droite, le bouton « Plein écran » (« Quitter le
  plein écran » une fois actif). Le zoom borne l'axe à une fenêtre de tours
  (trois au moins) : l'axe, l'échelle verticale, les courbes, les bandes
  d'alliance (tronquées à la fenêtre), les écus de fin de courbe, les barres et
  les cartouches sont recalculés sur les seuls tours visibles, et le placement
  des cartouches libère de la place pour davantage de faits. On zoome en
  glissant un rectangle sur le tracé (la sélection s'affiche en `brass-700`
  pointillé), avec Ctrl (ou ⌘) et la molette ou un pincement, et au clavier
  (touches `+` et `-`, flèches pour déplacer, `0` pour tout voir) ; Maj et la
  molette déplacent la fenêtre. Une annonce masquée à l'écran dit les tours
  affichés. Le plein écran donne à la section du graphique (puces de mesure, de
  catégorie, interrupteur, tracé, barre d'outils et légende) toute la fenêtre,
  par l'API Fullscreen quand le navigateur l'offre, sinon par un calque sur la
  modale : le tracé occupe tout l'espace restant, aux mêmes tailles de glyphes ;
  Échap le quitte sans fermer la modale, et le zoom est gardé.
  Au-delà de trois cartouches par tour, le reste se replie en un cartouche
  « +N » (focus clavier ou clic) dont l'infobulle liste tous les faits du tour.
  Sous les puces de mesure, une rangée de puces à bascule (une par catégorie
  présente, toutes actives au départ : « Noces », « Otages », « Sacrifices »,
  « Ravages de la peste », et sur les ressources « Mauvais temps », « Mauvaise
  récolte » et « Impôts »...) et un interrupteur « Masquer les étiquettes »
  règlent l'affichage ; ces choix restent gardés tant que la modale est
  ouverte, d'un onglet à l'autre. Une liste masquée à l'écran porte les mêmes
  faits pour les lecteurs d'écran.
- **Onglet Maisons :** une carte par maison, dans l'ordre des maisons de la
  partie : écu, nom, fiefs gagnés et perdus, mariages, élections gagnées, pic
  d'influence et de territoires (avec leur saison), batailles livrées et
  gagnées (« — » quand le joueur ne peut pas les connaître).
- **Onglet Lignée :** la tapisserie de la lignée (voir « Lignée et
  alliances »), en lecture seule, posée directement dans l'onglet sans seconde
  modale, sur l'état final de la partie : arbre, encart des alliances, état des
  victoires et légende, sans simulation. Le sélecteur de focus part sur la
  maison du joueur (aucun focus pour un observateur ou en hotseat sans maison
  active).
- **Pied :** « Voir la carte finale » ferme la modale, retire la sélection
  et le panneau ouvert pour laisser la carte entière ; « Rapports de tour »
  ferme la modale et ouvre le dernier rapport dans l'onglet Rapport (absent
  quand la partie n'a aucun rapport).
- **Rouvrir :** le bouton « Chronique » de la barre du haut sur ordinateur,
  l'entrée « Chronique » du menu « Partie » sur téléphone, et en hotseat le
  bouton du bandeau de fin de partie, rouvrent la modale à tout moment.

### Notes de version

À la première connexion suivant un déploiement, une fenêtre modale centrée
(`ReleaseNotesDialog.tsx`, Radix `Dialog`, `paper-50`, bordure `line`) liste les
notes de toutes les versions publiées depuis la dernière vue du joueur, de la
plus récente à la plus ancienne : une section par version (titre Alegreya,
date en `text-ink-500`), puis les rubriques du CHANGELOG en `label-caps` et leurs
entrées en liste à puces. Le pied de la fenêtre porte le lien vers les
versions GitHub, la case « ne plus afficher les notes des versions futures »
et le bouton « Fermer ». Fermer, par le bouton, la croix ou Échap, enregistre
la version courante sur le compte ; la case enregistre aussi le refus.
L'ouverture se décide localement (version déployée SemVer plus récente que la
dernière vue) ; les notes sont ensuite lues depuis l'API publique des releases
GitHub (`api.github.com/repos/fogfactory/crown-and-borough/releases`, sans
jeton), avec un message d'attente pendant le chargement et, en cas d'échec,
un renvoi vers le lien GitHub. Un joueur qui n'a jamais rien vu ne reçoit que
la version courante, et la version `dev` n'ouvre jamais la fenêtre. La
préférence se modifie aussi dans la page profil.

### Lignée et alliances

Le bouton « Signaler un bug » (icône bug, à côté du lien GitHub de l'en-tête ;
dans la barre d'une partie sur téléphone) ouvre une fenêtre modale
(`BugReportDialog.tsx`, même habillage que les notes de version) : résumé,
description, aperçu repliable du contexte capturé (vue de partie du joueur,
lue via `GET /api/games/{id}/state`, derniers appels API sans identifiants,
version, navigateur ; à l'envoi, le serveur reconstruit lui-même la vue et la
conserve en privé) et un avis rappelant que l'envoi publie une issue publique
où seule la référence de la vue de partie figure. « Envoyer » demande une
confirmation explicite avant de publier et est grisé quand le serveur n'a pas
de jeton ; « Remplir sur GitHub » ouvre le formulaire d'issue pré-rempli et
copie le contexte, sans la vue de partie, dans le presse-papiers pour que le
joueur le colle.

La fenêtre « Lignée et alliances » (`LineageDialog.tsx`) est un **arbre
généalogique** tissé en tapisserie : de l'encre sur parchemin, une barre d'or feuillue pour
le mariage de tête, la couleur vive réservée aux joueurs. Aucune boîte à bordure ni
ombre portée n'y figure. Le corps de la fenêtre est un composant à part,
`LineageTapestry`, que l'onglet « Lignée » de la chronique de fin de partie
réutilise en lecture seule ; seule la fenêtre porte la simulation.

- **Toile.** L'arbre est tendu sur une toile `paper-100` au tissage discret
  (fils `line-soft`), encadrée d'une bordure à double filet : filet d'encre
  `ink-900` à l'extérieur, bande `paper-300` piquée de points, filet `brass-700`
  à l'intérieur, rosace de laiton à chaque coin. Les couleurs de ce dessin
  sont les constantes `LINEAGE_*` de `map-palette.ts`.
- **Noble.** Un cartouche en parchemin déroulé entre deux rouleaux aux bords
  enroulés (SVG) : feuille `paper-50`, rouleaux `paper-300` à la face ombrée
  `paper-200`, contour d'encre `ink-900`, et un filet de la teinture du joueur
  (le canal « à qui ») le long du bord haut et du bord bas. Le blason de la
maison (`ShieldIcon`, le même blason que celui du contrôle sur la carte, aux
armes du joueur) se tient à gauche du nom : c'est lui qui dit à quelle maison
appartient un noble, l'arbre ne regroupant pas les maisons. Le nom (avec ♂ ou
♀ en `ink-700`), puis les titres, la captivité et les décès s'écrivent en
texte sous l'écu, rangés dans l'ordre de succession, jamais coupés ; le rang
  de succession est un sceau de la couleur du joueur (celle du filet), sur le
  bord haut, portant un chiffre Cinzel blanc cerné d'encre `ink-900`, lisible
  sur toute couleur de joueur. Un noble mort a un
  contour d'encre en pointillés, un nom barré et pas de rang. En simulation,
  la sélection double le cartouche d'un halo `brass-400` et d'un filet
  `brass-700`, et un noble en attente de second clic est cerclé de tirets
  `ink-700`.
- **Mariage.** Un trait horizontal relie deux cartouches voisins, noué en son
  milieu par un anneau ; l'écart entre deux conjoints (88 px) laisse la place
  au lierre. Le mariage de tête est un **lierre** posé sur une barre d'or : un
  trait brun large (`LINEAGE_HEAD_BROWN`, `#4a3417`) fait le contour d'un trait
  `brass-400` plus fin (`LINEAGE_BRASS_LIGHT`), comme un lingot cerné ; l'anneau
  est brun, au cœur d'or. De petites feuilles olive pointues (`LINEAGE_IVY`,
  `#4a5526`, 6 px de long) poussent sur les deux bords de la barre, en dessus et
  en dessous, une paire tous les 8 px environ (au moins deux paires), penchées
  vers l'avant avec une légère variation d'angle fixe (aucun tirage aléatoire) ;
  il n'y en a ni près de l'anneau ni dans les angles, et elles suivent aussi bien
  un lien droit qu'un lien arqué. Le mariage secondaire est un double trait
  `ink-700` nu, le mariage terminé des hachures `ink-500` avec un anneau brisé
  barré d'un trait. La tête se distingue donc par la forme (barre d'or et
  feuilles), pas par la seule couleur (principe 4). L'olive est plus jaune et
  plus sombre que le vert des joueurs (`#3f7d3c`) et que `success-700` ;
  réservé à ce lierre, il ne sert à aucune teinture. La même barre feuillue orne
  la pastille « Mariage de tête (actif) » de la légende et le lien de tête du
  graphe d'alliances.
- **Prétention.** Une prétention est une vigne : un trait pointillé `ink-700`
  aux angles arrondis, qui part de l'anneau du couple, descend dans l'espace
  entre les rangées et s'achève sur une feuille au bord haut du cartouche de
  l'héritier. Une prétention éteinte est plus pâle et sa feuille est vide.
- Les titres s'écrivent en texte sous le nom (décision 23) ; aucune
  étiquette n'est coupée.
- **Focus.** Le seul réglage de la fenêtre est le sélecteur « Focus », qui
  propose « Toutes les maisons » ou une maison. Les mariages terminés et les
  prétentions éteintes sont toujours dessinés. Sans focus, tous les nobles
  figurent dans l'arbre. Avec un focus, l'arbre ne montre que les nobles de la
  maison choisie et ceux qui leur sont directement liés : leurs conjoints
  (mariage terminé ou non) et les nobles liés par une prétention, dans les deux
  sens (les héritiers d'un couple dont l'un des époux est de la maison, et le
  couple visé par la prétention d'un noble de la maison). Toute prétention
  dessinée montre aussi le conjoint de son couple. Les autres nobles
  sont absents et la disposition ne porte que sur les nobles visibles. Un noble
  lié d'une autre maison garde l'écu de sa maison et son rang de succession
  dans celle-ci. La maison choisie est centrée, et sert de repère de
  départage dans l'ordre des maisons. En simulation, le focus s'applique à
  l'état simulé.
- Le score et le statut de victoire de chaque maison restent en pied de
  fenêtre, sur une ligne par joueur, quel que soit le focus ; l'encart des
  alliances garde aussi toutes les maisons.
- Le graphe d'alliances est un encart de l'arbre (les maisons et leurs
  alliances en vue d'ensemble).
- **Simulation :** le mode « Simuler » garde son bandeau
  (annuler, rétablir, réinitialiser, quitter) en `warning-100` ; l'arbre
  simulé porte un filigrane « Hypothèse » en Cinzel `ink-500` à 15 %, pour
  qu'aucune capture ne se confonde avec l'état réel.

**Précision.** Le modèle ne connaît pas de filiation au-delà des prétentions
([succession.md](succession.md)) : l'arbre ne dessine que les mariages et les
prétentions, et les générations ne se déduisent que d'elles. Il défile dans
les deux sens.

**Disposition.** Un **arbre de mariage** est un couple et les héritiers qui
pendent sous son anneau, génération après génération ; les nobles sans
mariage ni prétention n'en font pas partie et se rangent en **lignes de
maison**.

- *Arbre.* Les générations sont des rangées horizontales. Les époux d'un
  mariage, terminé ou non, se tiennent côte à côte sur une même rangée ; un
  noble qui a deux conjoints se tient entre eux, et un mariage de plus s'arque
  au-dessus des cartouches qui séparent ses époux. Une prétention va du couple
  (le noble visé et son conjoint) à l'héritier, qui se range sur la rangée
  suivante, centré sous l'anneau du couple ; l'héritier qui se marie ou qui
  porte à son tour une prétention fonde une génération de plus, et un couple se
  range sous le plus profond de ses ancêtres. Chaque arbre est ordonné par
  barycentre (vers les parents en descendant, vers les héritiers en remontant)
  pour croiser le moins de tiges possible, à égalité selon l'ordre des maisons
  puis l'ordre de succession.
- *Lignes de maison.* Les nobles d'une maison qui n'ont ni mariage ni
  prétention forment une ligne, dans l'ordre de succession vivant, à l'écart
  d'une fratrie (20 px). Ceux qui précèdent, dans cet ordre, le premier noble
  de la maison pris dans un arbre se rangent dans une ligne **au-dessus** de
  tous les arbres ; ceux qui suivent le dernier, dans une ligne **au-dessous**.
  Un noble qui se trouve entre deux nobles de sa maison pris dans des arbres
  se range dans l'arbre, en frère ou sœur du plus proche qui le précède : sur
  la même rangée, à côté de lui, du côté extérieur s'il est marié (jamais entre
  les époux). Les morts d'une maison qui a un arbre se rangent au-dessous ; une
  maison sans arbre n'a qu'une ligne, au-dessus. Les lignes de plusieurs
  maisons partagent une rangée quand elles y tiennent, séparées d'un écart de
  maison (44 px) ; une ligne plus large que la largeur visée passe à la rangée
  suivante.
- *Mise en page.* Les arbres se rangent par étagères de largeur au plus égale
  à la largeur visée, de 1 280 px (la place que laisse la fenêtre plein écran
  sur un écran de 1 440 px) ; un arbre plus large occupe une étagère à lui
  seul. De haut en bas : les lignes du dessus, les étagères d'arbres, les
  lignes du dessous ; chaque ligne et chaque étagère est centrée. Sur la
  lignée de démonstration (quatre maisons, cinq mariages, quatre
  prétentions), l'arbre mesure 1 084 px de large ; il ne défile horizontalement que sur une
  fenêtre plus étroite ou devant un arbre plus large que la fenêtre, et
  verticalement dès que les rangées dépassent sa hauteur.

Les tiges d'un même couple partent de son anneau et se partagent une barre
dans l'espace entre rangées, les couples dont les barres se chevauchent ayant
chacun sa voie de 8 px ; un héritier plus bas que la rangée suivante y traverse
les rangées intermédiaires par un emplacement laissé vide. Une prétention
sans mariage reliant ses deux époux part du noble visé seul. Une prétention
qui ferait descendre un couple de lui-même (l'héritier est le couple, ou
l'ancêtre de ses propres ancêtres) ne détermine aucune rangée : sa tige
contourne les cartouches : elle descend de l'anneau du couple (ou du noble
visé) jusqu'à une barre sous sa rangée, longe cette barre jusqu'à une ligne
verticale tracée dans la marge, à gauche ou à droite des cartouches selon le
côté le plus proche, suit cette ligne jusqu'à l'espace voisin de la rangée de
l'héritier, puis le rejoint par une barre. Chaque tige de ce genre a sa propre
ligne de marge, à 8 px de la suivante ; la marge n'élargit l'arbre que s'il y
en a une. Les arbres et les lignes suivent l'ordre des maisons,
celles que des mariages unissent étant voisines ; le résultat ne dépend pas
de l'ordre des données. La place d'un cartouche se calcule à partir de
ses lignes de texte (largeur des caractères estimée, lignes comptées par
excès), jamais du rendu ; si le texte dépasse malgré tout cette estimation, le
parchemin s'allonge à la hauteur réelle du texte sans changer la disposition.
À l'ouverture et à chaque changement de « Focus », la fenêtre se cadre sur
la maison choisie : horizontalement, et verticalement si sa première rangée
n'est pas visible d'emblée ; les actions de la simulation ne la déplacent pas. Le rang de chaque noble vivant est aussi écrit en
texte masqué (« Rang de succession N ») ; en simulation, les cartouches et les
traits de mariage sont des boutons que le clavier atteint (Tab) et active
(Entrée ou Espace). Un couple remarié a un trait par mariage, décalés de 13 px.
Il n'y a ni déplacement manuel
des cartouches, ni étiquette de mariage ou de prétention : les lignes et les
tiges disent tout. Le graphe d'alliances est un encart replié par défaut.

### Rapport de tour

- Chaque événement devient une carte (pictogramme à l'encre, titre, détail),
  regroupée par catégorie ; les catégories vides sont masquées. Les rumeurs,
  les cartes jouées et les faits publics (effets de saison, famines, fiefs,
  mariages, élections) ouvrent le rapport.
- Par défaut, rien n'est dessiné sur la carte. Le bouton « Voir » d'un
  événement le sélectionne, cadre la carte sur les territoires concernés et y
  dessine l'événement (déplacement, combat, retraite…) jusqu'à la sélection
  suivante.
- **Mouvements :** la catégorie « Mouvements » regroupe les armées qui se
  sont déplacées, une carte par armée (« L'armée de P1 s'empare de Bruyères »),
  en trois blocs : les *conquêtes* (territoire contesté dont l'armée sort
  vainqueur), les *déplacements* (destination que personne ne disputait,
  par attaque ou manœuvre) et les *échecs* (attaque repoussée, manœuvre
  impossible, avec la raison). Une attaque sur un territoire vide sans
  fortification n'est pas un combat. Seules les armées que le joueur peut
  voir y figurent : un ordre qu'il ne connaît pas n'est jamais classé par son
  type, et un combat qu'il ne connaît qu'en gros s'écrit sans armée ni
  détail. Le texte d'une conquête ou d'un échec disputé se déplie d'un clic
  sur son texte ou sur son chevron : attaquants (joueur, territoire d'origine,
  force), défenseur (force, bonus de fortification), soutiens à l'attaque et
  à la défense (un soutien coupé est signalé) et résultat (vainqueur, armée
  délogée).
- **Résultats répétitifs :** les résultats d'une même nature (économie…)
  forment une seule carte de synthèse, dépliable sur la liste. Les
  lignes sans effet (« 0 → 0 ») ne s'affichent pas.
- **Hiver :** la catégorie « Hiver » compte un bloc par maison. Celui du
  joueur courant vient en premier et s'ouvre ; les autres restent repliés sur
  un bilan d'une ligne (« 3 ordres · 1 en échec · coût : 12 R · stocks divisés
  par deux : 2 »). Un bloc range les ordres de sa maison par nature (domaine
  et armées, fiefs et titres, cour et famille, autres ordres), chacun en carte
  avec le code de l'ordre, une phrase qui dit ce qu'il fait (dans la langue du
  joueur), son résultat, son coût et son bouton « Voir ». Il se clôt sur la
  conservation d'hiver des stocks de la maison, une ligne par stock
  (« Rochevent (RVE) : 40 → 20 R ») puis le bilan : stocks − coûts = solde →
  conservé (« Stocks 40 R − coûts 12 R = 28 R → conservé 14 R »), avec les
  transferts reçus d'une autre maison quand il y en a (« Stocks 40 R − coûts
  7 R + reçu 5 R = 38 R → conservé 19 R » ; l'envoi compte parmi les coûts de
  l'expéditeur). Les
  événements qu'aucune maison n'a ordonnés (villages fondés sur terre libre)
  forment un dernier bloc « Royaume », toujours ouvert.
- **Rumeurs :** un encadré « On dit au marché… » en Alegreya italique, sur
  `paper-100` avec un filet `line` ; les cartes jouées et calamités à venir
  forment un encadré voisin, en texte droit.
- **Ordres écartés :** quand la résolution forcée a écarté des lignes de
  l'esquisse du joueur, un encadré d'erreur (`Alert` ton `error`,
  `role="alert"`, vermillon) ouvre le rapport, avant toute catégorie : titre
  « Ordres écartés », une phrase d'explication, puis une ligne par chaîne ou
  ligne écartée (noble ou feuille, numéro de ligne, message du moteur) ou
  « Ton esquisse entière n'a pas été lue ». Pour l'observateur (et en
  hotseat), chaque entrée est préfixée de la pastille et du nom de la maison
  (« L'esquisse entière de X n'a pas été lue » pour l'esquisse) et « Ton » n'est
  jamais employé. Sans entrée, l'encadré est absent.
- **Sans ordres :** sous l'encadré des ordres écartés, un bandeau neutre (bord
  `ink`, fond `parchment`, pas de ton erreur) « Sans ordres ce tour : » suivi
  des maisons (pastille et nom), puis « Aucun ordre de leur part n'a été lu. » ;
  quand la maison du lecteur en fait partie, une ligne en gras « Tu n'as scellé
  aucun ordre ce tour. » le précède. Sans maison concernée, le bandeau est absent.
- `ReportPanel.tsx` affiche ces cartes.

**Précision.** Le rapport se range en catégories : rumeurs et cartes,
événements (effets de saison, famines, fiefs, mariages, élections),
mouvements (conquêtes, déplacements, échecs), hiver ou cartes de noble,
économie, puis un bloc par maison pour les réceptions et les ordres exécutés.
Le bloc d'une maison liste ses réceptions (noble en nom complet suivi de son
trigramme entre parenthèses) puis les ordres du joueur seul, chacun dit en une
phrase dans sa langue, avec son code, son résultat et son bouton « Voir » ; les
ordres des autres maisons ne s'y lisent pas. L'économie tient en une carte de
synthèse repliée, « Économie », qui s'ouvre sur un bloc par maison : celle du
joueur d'abord et ouverte, les autres repliées sur leur bilan (gain ou perte
du tour, armées nourries, en famine ou ayant subi des pertes). Un bloc se lit
comme un bilan : les entrées, une ligne encadrée par fief, du duché au baron,
et par région hors fief, chacune détaillant ses territoires, ses villages puis
ses moulins (par ordre alphabétique) avec leur gain en vert à droite ; le
ravitaillement, armée par armée, en blocs encadrés par région, avec en rouge la
consommation réellement distribuée (famine comprise) et la demande entre
parenthèses, le rabais du terrain à côté du nom ; enfin le bilan de la maison,
revenu moins consommation. Les conservations d'hiver vivent dans le bloc d'hiver de leur maison.
Une famine reste un événement à part entière.
« Voir » cadre la carte sur les territoires de l'événement, les entoure et
trace les ordres d'une flèche ; le dessin disparaît à la sélection suivante.
Un tour sans rien de tout cela écrit « Rien à signaler ce tour. ».

### Composants de base

- **Boutons :** principal sur `brass-400`, texte `ink-900`, filet `brass-700`,
  survol `brass-500` ; secondaire sur `paper-50`, bordure `line-strong`, texte
  `ink-700` ; discret sans fond ; destructif en `vermilion-700`.
- **Champs :** fond `paper-50`, bordure `line-strong`, anneau de focus
  `brass-700`.
- **Alertes :** fond `vermilion-100` ou `warning-100`, texte et filet dans la
  teinture `-700` correspondante.
- **Composants :** `Alert` (erreur, succès, information) et `Input`
  portent ces styles ; les pages ne les reproduisent pas à la main.
- **Rayons :** 4 px pour les contrôles, 6 px pour les panneaux.
- **Ombres :** une seule ombre douce, réservée aux éléments flottants (menus,
  popovers, tiroir).

### Pages annexes

Accueil, connexion, invitation, profil, règles et FAQ forment les pages
hors partie. Elles partagent un seul gabarit, posé sur le papier de la page.

- **En-tête de page :** étiquette Cinzel en capitales (« Crown & Borough »,
  `brass-700`, `text-2xs`), titre Cinzel 700 (`text-2xl` ; `text-3xl` sur
  l'accueil), phrase d'introduction en `text-sm` `ink-500`,
  puis un double filet (`line-strong`) qui sépare l'en-tête du contenu
  (composant `PageHeader`, utilisé par l'accueil, les règles et la FAQ). Les
  pages en carte centrée (connexion, invitation, profil) n'ont ni étiquette
  ni filet, pour rester serrées : le sceau (sauf au profil) puis le titre
  Cinzel 700 `text-3xl` dans l'en-tête de la carte. Le titre est l'unique
  `h1` de la page.
- **Feuilles :** les panneaux (liste de parties, formulaires, règles, entrées
  de FAQ) sont en `paper-50` ou `paper-100`, bordure `line`, rayon de 6 px,
  sans ombre : l'ombre est réservée aux éléments flottants.
- **Sceau :** variante `full` (128 px) sur l'accueil, la connexion et
  l'invitation ; aucune sur le profil, la FAQ et les règles, que l'en-tête
  de l'application orne déjà.
- **Titres de section :** Cinzel 500, `text-lg` ; sous-titres en Alegreya 700.
  Le texte courant des règles et de la FAQ est en `text-base`.
- **Étiquettes et pastilles :** Cinzel 700 en capitales espacées de 0,08 em
  (`label-caps`, `text-2xs`), jamais d'autre espacement ni d'autre taille.
- **Champs et alertes :** composants `Input`, `Select` natif aligné et
  `Alert` (voir [Composants de base](#composants-de-base)).
- **Règles et FAQ :** le rendu Markdown suit l'échelle typographique ; les
  tableaux, citations et blocs de code ont une bordure `line` et un rayon de
  4 px ; une entrée de FAQ est une feuille dépliable (chevron `brass-700`).

### Emblème

- Un sceau de cire : cire rouge (dégradé `#c8433a` vers `#6d1210`), anneau
  intérieur, monogramme « C&B » en Cinzel 700 et légende circulaire : « Crown and
  Borough » sur l'arc du haut, centré sur « and », et la version déployée
  (`v1.2.3`, ou `dev` hors déploiement ; sans numéro de build ni suffixe) sur l'arc du bas, centrée.
- Déclinaisons : favicon (sceau et monogramme sans légende, lisible à 16 px),
  en-tête (36 à 44 px), accueil et connexion (128 px et plus, avec la légende).
- Le rouge du sceau n'est pas une couleur d'interface.
- Le sceau est le composant `web/src/components/Seal.tsx` (variantes `full` et
  `compact`) et `web/public/favicon.svg` ; le monogramme est dessiné en
  chemins, sans `<text>`. `theme-color` (`web/index.html`) vaut `paper-200`.

### Mouvement

- Aucune animation décorative : ni apparition animée des menus et popovers
  (`tw-animate-css`), ni déplacement animé des pièces, ni son.
- **Précision.** Seules restent les transitions fonctionnelles qui évitent un
  saut brutal, comme l'ouverture du tiroir (150 ms au plus). Elles sont
  désactivées quand le système demande de réduire les animations (`prefers-reduced-motion`).

## Accessibilité

- Les contrastes suivent le tableau [Contrastes](#contrastes).
- Le focus est visible partout : anneau `brass-700` de 2 px, décalé de 2 px.
- La carte reste utilisable au clavier : territoires focalisables et
  sélection par Entrée ou Espace.
- Chaque pièce garde un libellé accessible (joueur, effectif, statut du
  noble, niveau du bâtiment).
- La couleur n'est jamais le seul repère (principe 4).

## Phasage

Les sept phases sont livrées (issues fermées) ; la liste garde la trace de
leur découpage.

1. **Charte graphique** ([#443](https://github.com/fogfactory/crown-and-borough/issues/443)) **:** ce document.
2. **Tokens sans changement visible** ([#444](https://github.com/fogfactory/crown-and-borough/issues/444)) **:** créer les tokens avec les valeurs
   actuelles, remplacer les quelque 700 couleurs écrites en dur, puis refuser
   toute nouvelle valeur hexadécimale dans `web/src` hors du module des données
   de carte. Sortie : captures identiques et tests verts.
   **Précision :** chaque usage reçoit le token de son rôle dans la charte ;
   quand un rôle couvre aujourd'hui plusieurs nuances, des paliers
   intermédiaires (`paper-60`, `vermilion-150`…) et des familles d'attente
   (`gold`, `claim`, `steel`) les conservent, à fusionner en phase 3. Les
   couleurs des dessins SVG (carte, lignée, emblème) vivent dans
   `web/src/lib/map-palette.ts` ; une règle ESLint refuse tout littéral
   hexadécimal ailleurs dans `web/src`, hors tests et fixtures.
3. **Nouvelle identité** ([#445](https://github.com/fogfactory/crown-and-borough/issues/445)) **:** basculer les tokens sur cette charte, charger
   Cinzel, Alegreya et IBM Plex Mono, recolorer les composants shadcn, retirer
   Geist et le bloc `.dark`. Sortie : contrastes AA vérifiés.
4. **Carte gravée** ([#446](https://github.com/fogfactory/crown-and-borough/issues/446)) **:** terrain, icônes de frontière, évêchés, blasons de contrôle,
   armées, pions de nobles et attributs de titre, blasons couronnés des fiefs,
   bâtiments, sélection, saisons, légende, teintures et
   armoiries générées des joueurs.
5. **Ergonomie** ([#447](https://github.com/fogfactory/crown-and-borough/issues/447)) **:** libellés complets et liens vers la carte, barre du haut
   et menu « Partie », tiroir à signets et action collante, marque-page
   Royaume, ambiance de saison, onglets du téléphone avec l'écran partagé Ordres, textes d'aide réduits, poste de
   commandement (trésor, ordres de titres groupés et formulaires dans le
   tiroir, main en éventail), cartouche de territoire, rapport en cartes
   d'événements, scores restylés.
6. **Saisie assistée des ordres** ([#448](https://github.com/fogfactory/crown-and-borough/issues/448)) **:** coloration, autocomplétion, lien avec la
   carte, validation en direct.
7. **Emblème, lignée et pages annexes** ([#449](https://github.com/fogfactory/crown-and-borough/issues/449)) **:** sceau, favicon, arbre
   généalogique de la lignée, accueil, connexion, invitation, profil, règles
   et FAQ.

Viennent ensuite : le choix du blason par le joueur, puis, éventuellement,
les cartes d'ordres.

## Questions ouvertes

- **Pages annexes :** accueil, invitation, profil, règles et FAQ ne sont
  couverts que par les tests ; à contrôler à l'œil avec une session connectée
  (l'accueil et les règles sont hors de la démo hotseat).
- **Niveau de détail des étiquettes :** le seuil de 10 px convient à la carte
  à 4 joueurs ; il reste à vérifier sur une carte à 12 joueurs (près
  de 150 territoires, voir [Étiquettes](#étiquettes)).
