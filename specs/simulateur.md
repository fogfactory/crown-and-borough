# Simulateur de combats

**Statut :** proposition, issue #935 (extrait de #787, idée n° 20). Rien n'est
livré : ce document sert à trancher avant implémentation. Les comparaisons avec
l'existant y sont voulues ; elles disparaîtront quand la règle finale sera
reportée dans `architecture.md` et les règles joueurs.

## But

Une vue qui lance des ordres sur l'état du jeu, **indépendamment des joueurs**,
et montre ce qu'ils produiraient : le rapport de tour au minimum, une carte
simulée au maximum. Le joueur teste une attaque, un soutien ou une retraite
avant de sceller ses ordres, sans rien enregistrer.

## Ce qui existe déjà

| Brique | Rôle | Réutilisable pour le simulateur |
|--------|------|---------------------------------|
| `engine.ResolveTurn(game, balance, input)` | Résout une saison complète sans modifier `game` (`internal/engine/game.go`) | Oui, cœur du simulateur |
| `POST …/orders/preview` | Résolution « à blanc » du brouillon du joueur : erreurs, avertissements, issue des lignes d'hiver | Non : ne résout pas les combats, ne lit que l'état de début de tour et les ordres du joueur |
| `POST …/victory/simulate` | Simulation d'un état hypothétique, `state` servi comme `state.json` | Modèle d'API : corps = liste d'hypothèses, réponse = état projeté |
| `projectReport` / `projectStateForPlayer` | Projection privée du rapport et de l'état par joueur | Oui, pour ne rien révéler |
| Composant de rapport de tour (front) | Affiche un `TurnReportView` | Oui, tel quel |
| Limiteur de débit (`orders/preview`, `victory/simulate`) | Jetons par client et par classe de route | Oui, nouvelle route dans la même classe |

Conséquence : le moteur n'a rien à apprendre. Le travail est une route, une
règle de confidentialité et deux vues.

## Confidentialité (décision actée)

Périmètre retenu : **vue privée du joueur + ordres adverses saisis à la main**.

- L'état de départ de la simulation est l'état public (voir `information.md`),
  complété de ce que le joueur est en droit de lire : ses propres nobles, mains
  et ordres.
- Les ordres des autres maisons ne sont **jamais** lus depuis la partie. Le
  joueur les saisit (même syntaxe que ses chaînes) ou laisse les armées
  adverses sans ordre.
- Les éléments privés qui pèsent sur la résolution (mains de cartes des autres,
  dignités cachées non révélées, position d'un noble inconnu du joueur) ne
  doivent pas fuir par l'issue d'un combat. Deux options, à trancher :
  - **A. Simulation sur la vue du joueur** : on construit un `GameState`
    expurgé (mains adverses vides, dignités cachées neutralisées, nobles
    inconnus placés comme le joueur les voit) et on appelle `ResolveTurn`
    dessus. Simple, sûr, mais un combat peut différer du réel quand l'élément
    caché compte ; la réponse l'indique par un avertissement.
  - **B. Simulation sur l'état canonique, rapport projeté** : exact, mais
    l'issue d'un combat trahit un noble ou une carte cachés (canal auxiliaire).
    À écarter.

  Décision : **A** (état expurgé).
- Le rapport est projeté pour le joueur avec `ProjectReport`, comme un rapport
  de tour réel, puis réduit à ce qui touche au combat.

## Entrées

- Ordres du joueur, au format de `orders/preview` (`chains`, `special`). Le
  simulateur ne couvre que les saisons de combat, pas l'hiver.
- **Point d'entrée** : le bouton « Simuler » de l'infobulle d'un territoire
  ouvre le simulateur en fenêtre modale, carte zoomée sur la zone, avec une
  zone de texte préremplie.
- **Chargement des ordres connus** : la zone de texte reçoit tous les ordres
  que le joueur connaît, actifs dans le tour et impliquant ce territoire (ses
  propres chaînes, soumises ou en cours, via `my-submission` ; les chaînes
  d'autres maisons qu'il est déjà en droit de lire, comme celle d'un noble
  otage). Le simulateur ne joue qu'une saison : seul l'ordre que chaque chaîne
  joue ce tour est chargé, sans le code de son noble, une ligne par armée, et une
  soumission d'un tour précédent est ignorée. Le joueur les édite à sa guise ; rien n'est chargé qu'il ne puisse
  déjà lire.
- **Aucun noble requis** : une armée reçoit un ordre sans noble ; le simulateur
  ne se soucie pas de qui donne les ordres. Chaque ligne du texte saisi
  est l'ordre de l'armée qui se trouve sur son origine, sans notion de suite ;
  une ligne portant seulement le code d'un noble reste acceptée et est
  ignorée. Les
  nobles ne comptent que par le bonus de commandement, la mise d'un sacrifice
  et comme cible d'embuscade. Le front reporte les lignes d'erreur du serveur
  sur celles du texte tapé.
- **Cartes jouées** : les lignes de carte (`P BO BLA FGR`, `P EM A B`,
  `P SO A - B`, `P RF TER`…) se tapent dans la même zone de texte que les
  chaînes, sans préciser de maison : la maison est celle de l'armée sur
  l'origine de l'attaque visée (ou, à défaut, de la cible ou du commanditaire).
  Une ligne de carte jouable ajoute la carte à la main de cette maison dans
  l'état simulé, une carte par ligne ; les cartes d'attaque (boucherie, embuscade, souterrain) disposent de la complétion des attaques saisies et d'une pastille sur la file d'épées de l'attaque visée ; il n'y a aucune carte à supposer à part.
- **Ordres adverses hypothétiques** : le joueur peut saisir d'autres ordres,
  y compris ceux dont la cible est une armée adverse, même format ; seuls les
  nobles que le joueur voit sont adressables. Une armée adverse sans ordre
  saisi reste immobile.
- **Hypothèses d'état**, par armée visible, appliquées à l'état expurgé avant
  la résolution. Elles modélisent ce que les cartes ou les événements
  produiraient (armée ajoutée par une carte, noble qui surgit) et les bonus
  cachés :
  - ajouter ou retirer un noble (+1 / −1, sans dire lequel : « ajouter »
    déplace un noble libre de la maison de l'armée sur le territoire,
    « retirer » déplace un noble qui s'y trouve sur une case voisine sans
    armée) ;
  - ajouter ou retirer des troupes d'une armée ;
  - ajouter un bonus ou un malus d'attaque (appliqué à la force de l'armée
    quand elle attaque) ou de soutien (appliqué à sa contribution quand elle
    soutient), sur une armée : une
    valeur signée par armée, sans préciser pourquoi ni lequel. Cela représente
    un bonus caché sans le nommer.

  Les hypothèses apparaissent sur la carte dès qu'elles sont posées (état de l'aperçu en direct), avant « Simuler » ; aucune fiche n'existe au départ. Dans la modale, un bouton « Ajouter un territoire » (code à trois lettres,
  avec complétion) ajoute une fiche par territoire modifié, avec des boutons
  − / + pour le noble, les troupes, le bonus d'attaque et le bonus de soutien.

  Ces hypothèses sont saisies par le joueur : elles ne lisent jamais l'état
  caché. Elles servent aussi l'audit des règles (#922). Le moteur doit
  accepter ces écarts (troupes, noble, modificateurs) comme une surcouche sur
  l'état expurgé ; la surcouche n'est jamais stockée.

## Sortie

Un seul jalon. La modale propose un bouton « Simuler » : un clic envoie la
saisie, la carte de la modale affiche l'état résolu et le rapport s'ouvre dans
son propre onglet (ordres, hypothèses, rapport), pour laisser toute la place aux
autres. Un bouton « Recommencer » remet la carte à l'état de
départ et recharge les ordres connus.

- `report` : `TurnReportView` projeté puis réduit au combat (`combatOnlyReport`) :
  batailles, ordres des armées (hors transferts), mouvements, retraites et
  destructions, nobles capturés ou déplacés, sacrifices et cartes de combat.
  Économie, rumeurs, calamités, titres, élections et le reste de la saison sont
  vides. Le composant de rapport existant l'affiche ; sans rien de tout cela,
  la modale affiche seulement « Aucun combat ».
- `state` : état projeté après résolution (`state.json`, comme
  `victory/simulate`), rendu par la carte SVG existante, zoomée sur la zone.
- Erreurs et avertissements : même principe que la saisie habituelle. Un ordre
  invalide (syntaxe, adjacence, réception, noble inconnu) produit une erreur
  ou un avertissement avec ses `code`, `level` et sa ligne dans le texte, mêmes
  codes que `orders/preview`, affichés sur la ligne fautive de la zone de
  texte. Les ordres en erreur ne s'exécutent pas ; la simulation continue avec
  les autres si aucune erreur ne l'interdit.

## API proposée

`POST /api/games/{id}/combat/simulate`

Corps : `chains` (joueur et armées adverses saisies, une chaîne par armée),
`special` (texte des lignes de carte, sans maison), `hypotheses` (par armée : `nobles` en delta, `troops`
delta, `attackModifier`, `supportModifier`). Réponse : `errors`, `warnings`,
`chains` (les lignes d'ordres de chaque chaîne saisie qui s'est exécutée, de
toutes les maisons, avec leur `player` : la carte en dessine les intentions
d'attaque et de soutien, y compris sur l'état résolu), `report`, `state`. `422` si la saisie est invalide au point de ne rien pouvoir
résoudre, `403` pour un non-membre, `409` si la partie est terminée. Même
limiteur de débit que `orders/preview` ; corps plafonné.

Avec `"preview": true`, la route s'arrête une fois les ordres analysés et
validés (réceptions, soutiens, cartes comprises) et avant la résolution de la
saison : la réponse (`200`, y compris quand tous les ordres échouent, `errors`
les détaille) porte `errors`, `warnings` et `chains` identiques à ceux de la
simulation complète pour la même saisie, et `report` et `state` à `null`. La
modale l'appelle après 400 ms sans frappe (l'appel en cours est abandonné à
chaque modification) pour dessiner en direct les intentions de toutes les chaînes
saisies, de toutes les maisons, et afficher en direct les erreurs et
avertissements du serveur sur leur ligne ; « Simuler » ajoute la résolution.
Après une réponse de « Simuler », ses chaînes dessinent les intentions tant que
la saisie ne change pas ; ensuite l'aperçu en direct reprend la main.

L'observateur y accède par « vue en tant que » une maison, sans code propre
(voir plus bas).

## Limites et monétisation

Chaque appel coûte une résolution complète (l’aperçu en direct, `preview`, seulement l’analyse des ordres) : plafond de requêtes par minute
(le limiteur actuel suffit) et plafond du nombre de chaînes et d'hypothèses
par appel. Gratuit et limité par le limiteur ; le simulateur est une
fonctionnalité de confort à évaluer dans #920.

## Interactions avec les mécaniques à venir

Le simulateur appelle `ResolveTurn` : il suit donc automatiquement le moteur.
Il faut seulement vérifier à chaque ajout que l'état expurgé couvre la
nouvelle donnée.

- Sacrifice #917 : le choix de l'enjeu fait partie des ordres, donc de la
  saisie.
- Cartes #926, #930, #932 : leurs mains sont privées, donc absentes des
  simulations adverses ; les cartes du joueur se jouent via `special`, et leurs
  effets cachés se modélisent par les hypothèses.
- Frontières #923 : à couvrir par la projection d'état.

## Découpage proposé

Un seul livrable, en trois couches :

1. **Moteur et API** : route, état expurgé, surcouche d'hypothèses, tests de
   non-fuite (le rapport simulé ne dépend pas d'un élément caché), limiteur.
2. **Modale** : bouton de l'infobulle, zone de texte préremplie, éditeur
   d'hypothèses, erreurs sur la ligne fautive, « Simuler » et « Recommencer ».
3. **Carte et rapport** : carte zoomée rendue depuis l'état résolu, rapport
   compact dessous.

## Décisions

Confidentialité par état expurgé (option A) ; armées adverses sans ordre
immobiles ; tous les ordres connus chargés dans la saisie éditable ; pas
d'hiver ; entrée par l'infobulle d'un territoire, en modale zoomée ; un seul
jalon.

- Observateur : accès par « vue en tant que » une maison (`X-View-As`), comme
  pour `orders/preview`, à condition que la route n'exige aucun code propre à
  l'observateur ; sinon pas d'accès. La maison ne sert qu'à charger les ordres
  connus. Partie terminée : simulateur fermé (le moteur refuse déjà de
  résoudre).
- Monétisation (#920) : gratuit, limité par le limiteur de débit ; à évaluer
  avec les autres fonctionnalités de confort.
- Avertissement `simulation_approximate` toujours présent, pour que sa
  présence ne révèle rien. Les jets de peste et de révolte viennent de la
  graine de la partie : la simulation prédit le jet réel.
- Ordres spéciaux : `special` est un seul texte sans maison. La maison de chaque
  ligne `P …` se déduit de l'armée visée (voir « Cartes jouées ») ; la carte
  d'une ligne jouable est ajoutée à sa main dans la copie expurgée, sans jamais
  lire une main cachée. Une ligne injouable (hors attaque prévue, cible
  invalide) reste une erreur `card_rejected` et ne s'exécute pas, les autres
  ordres continuent. Les lignes spéciales comptent dans le plafond (32 lignes).
