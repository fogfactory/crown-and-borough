# Codex : parcours d'apprentissage (« Narrated Map »)

Spécification d'un système d'onboarding par **decks** courts et **parcours**
guidés, lisible par un joueur humain dans le front et interrogeable par un
agent via un serveur MCP en lecture seule. Statut : proposition, rien n'est
implémenté. Un deck d'exemple complet est fourni dans
[`assets/codex/`](../assets/codex/).

## 1. Principes

- **Sources de vérité.** Seuls comptent [`gdd.md`](gdd.md) et les règles
  joueurs ([`assets/regles-joueurs.md`](../assets/regles-joueurs.md) et
  `.en.md`). Les fichiers thématiques non livrés (`titres.md`, `religieux.md`,
  `economie.md`, etc.) ne sont **jamais** cités par un contenu joueur. Aucun
  symbole de code ni détail d'architecture n'apparaît dans un deck.
- **Le codex n'invente aucune règle.** Il découpe, ordonne et illustre. Toute
  slide est épinglée sur des passages canoniques ; un test échoue si un renvoi
  est mort.
- **Pas de comparaison avec un état antérieur** (« désormais », « no longer »,
  etc.) : règle de rédaction de `AGENTS.md`. Le codex décrit l'état livré.
- **FR et EN pour chaque slide**, identifiants et code en anglais.
- **Les nombres viennent de `balance.yaml`**, via les mêmes placeholders
  `{{…}}` que les règles joueurs, rendus par le même moteur.
- **Ordres dépréciés.** Seul `M` est enseigné pour déplacer pacifiquement ;
  `H`, `J`, `D` ne sont cités que pour dire qu'ils sont dépréciés (`bots.md`).

### Correspondance avec le vocabulaire du brief

Le brief décrit un jeu de type Diplomacy. Crown & Borough n'a ni convois ni
centres de ravitaillement : voici l'équivalent réel de chaque terme.

| Terme du brief | Dans Crown & Borough |
|---|---|
| Supply Center | **Sources de ravitaillement** (château, village, cache, moulin) pour la logistique ; **fiefs** pour la victoire (1 point d'influence chacun) |
| Convoy | N'existe pas. Le plus proche : le **transfert** `T` de vivres par le réseau de ravitaillement |
| Standoff | **Statu quo** : égalité au sommet, personne n'entre |
| Support Cut | **Soutien coupé**, même mécanique |
| Diplomatie | Chat de la partie (online) et **mariages** ; pas de traité programmé |

## 2. Audit : concepts et dépendances

Le jeu se découpe en couches. Chacune suppose les précédentes.

```text
L0  Cadre            saisons · carte · public/secret · objectif de victoire
L1  Commander        noble · chaîne · une ligne par saison · single/loop · Sans Ordre
L2  Combattre        force · attaque · statu quo · face-à-face · soutien · coupure
                     retraite · contrôle éphémère · capitale · place forte
L3  Nourrir          rations · portée · sources · dépôts · famine · pillage
L4  Hiver            investir · construire · fonder un fief · stocks qui fondent
L5  Lignées          deck de nobles · otages · lignée · mariages · alliance de tête
                     prétentions · dignités
L6  Pouvoirs         couronne · élection royale · Église · cartes · calamités
L7  Victoire         influence · objectif · alliance · fin de partie
```

Dépendances qui commandent l'ordre d'apprentissage :

| Il faut d'abord savoir… | …avant d'apprendre |
|---|---|
| Une chaîne = une ligne par saison | Soutien, manœuvre, boucle |
| La force d'une armée | Soutien, retraite, siège d'une capitale |
| Contrôle éphémère hors fief | Pourquoi fonder un fief (L4) |
| Rations et sources | Pourquoi une grosse armée est un piège |
| Fief et capitale de fief | Conquête, exil, usurpation |
| Mariage et lignée | Alliance de tête, prétentions, succession |
| Influence = titres | Tout choix stratégique |

L'objectif de victoire (L7) est annoncé dès le premier parcours, puis
approfondi en dernier : le joueur doit savoir *pourquoi* il joue avant de
savoir *comment* tout fonctionne.

### Cas limites à couvrir (échantillon)

Chaque élément devient une slide dans son deck. Les passages vivent surtout
dans l'annexe C des règles joueurs et dans `gdd.md` §5 et §6.

- Combat : soutien défensif qui profite à toute armée immobile, y compris Sans
  Ordre ; soutien perdu dès que l'armée attaque ; soutien coupé seulement par
  une attaque d'une autre case que la case soutenue ; attaque repoussée qui
  bloque encore sa destination ; manœuvre dont les troupes partantes ne pèsent
  rien ; auto-capture d'un château vide ami.
- Retraite : ordres de préférence (case ancrée, case vide, fusion avec une
  armée amie à `N − 1`), destruction et capture des nobles.
- Ravitaillement : réserve servie par proximité puis par taille ; valeur
  ravitaillée `s` ; groupes nés d'une manœuvre qui restent affamés.
- Titres : seule une armée avec un noble libre prend la capitale d'un fief ;
  exilé et usurpateur ; fief vacant ; ligne de succession par sexe.
- Hiver : dons payés d'abord et non redonnables ; fonte des stocks ; ordre fixe
  des étapes.

### Écarts détectés entre les sources

À corriger dans la PR de l'étape 1 de l'implémentation (les ancres) :

- **Coupure de soutien.** Le GDD et le moteur exigent que l'attaque vienne
  **d'un autre joueur** et d'une case différente de la case soutenue (la case
  tenue pour un soutien défensif, la destination pour un soutien offensif).
  Les règles joueurs le disent désormais dans le tableau des ordres.
- **Égalité.** Les règles joueurs donnent l'avantage à la défense quand
  attaquant et défenseur sont à égalité ; le GDD parle de statu quo. Le résultat
  est le même, mais le GDD doit employer les mêmes termes pour que le deck
  puisse citer les deux.
- **Soutien et bonus de noble.** Un soutien vaut la taille de l'armée
  soutenante, sans bonus de noble. Le deck pilote suit cette règle ; l'annexe D
  est alignée (4 contre 3).

## 3. Curriculum

Le curriculum a deux niveaux :

- des **parcours thématiques** (3.1) : la bibliothèque de decks, rangée par
  sujet, de 4 à 6 decks de 6 à 8 slides (5 à 8 minutes chacun) ;
- des **parcours par persona** (3.2) : ce que lit réellement chaque type de
  joueur, dans quel ordre, en sautant ce qu'il sait déjà. C'est l'entrée
  principale du codex.

### 3.1 Parcours thématiques

Livrés, en français et en anglais (le nombre de slides est celui du parcours
complet) :

| Id | Titre | Decks | Slides |
|---|---|---|---:|
| `first-turn` | Ton premier tour | `goal-and-influence`, `seasons-and-sealing`, `orders-chain`, `move-and-take`, `reading-the-report` | 25 |
| `support-and-standoffs` | Combats, soutiens et statu quo | `combat-support`, `retreats`, `borders`, `sacrifice`, `strongholds` | 19 |
| `feeding-armies` | Nourrir ses armées | `army-cost`, `supply-grid`, `famine`, `income-production`, `transfers` | 15 |
| `winter-building` | L'hiver : bâtir | `winter-sheet`, `build`, `found-fief`, `winter-stocks` | 13 |
| `houses-and-alliances` | Nobles, mariages et alliances | `noble-deck`, `hostages`, `marriages`, `claims-succession`, `dignities` | 16 |
| `crown-church-chance` | Couronne, Église et hasards | `crown`, `church`, `cards`, `endgame` | 16 |
| `strategy` | Stratégie et conseils | `strategy` | 6 |

Decks hors parcours thématique : `bridge-diplomacy`, `bridge-fief`,
`wargame-primer` (ponts, lus en tête des parcours de persona), `edge-cases` et
`edge-cases-houses` (lus en entier par le profil confirmé).

Tous les decks prévus sont écrits. Les cas limites de l'annexe C restent
extensibles : on ajoute une slide au deck concerné quand un cas pose problème
en partie.

### Parcours transverse : stratégie et diplomatie (`strategy`)

Decks de conseils, marqués `kind: tip` pour ne pas être confondus avec la
règle : ouverture, tenir un fief, quand couper un soutien, négocier par le
chat, lire une alliance de tête. Chaque conseil renvoie vers les slides de
règle qui le fondent ; il n'est jamais cité comme une règle.

### 3.2 Parcours par persona

Un persona est un **parcours ordonné** (`kind: track`) qui référence des decks
thématiques, avec un mode par deck : `full` (tout), `skim` (seulement les
slides marquées pour ce persona) ou `skip`. Les decks ne sont donc écrits
qu'une fois ; les slides portent la liste des personas qu'elles servent
(`tracks: [beginner, diplomacy]`, par défaut tous).

| Persona | Id | Sait déjà | À désapprendre ou à découvrir |
|---|---|---|---|
| Joueur de Diplomacy | `diplomacy` | Ordres simultanés, soutien, coupure, statu quo, cercle, négociation | Pas de convois ni de décompte de centres ; forces variables et bonus de noble ; chaînes écrites à l'avance ; ravitaillement ; hiver ; titres et mariages |
| Joueur de Fief | `fief` | Maisons, nobles, mariages, fiefs, Église, élection du roi, cartes | Résolution simultanée et secrète ; combat par force et soutiens ; logistique et famine ; ordres écrits en chaîne |
| Débutant (jeu de plateau, wargame) | `beginner`, `beginner-next` | Rien de spécifique | Tout, dans l'ordre, avec un vocabulaire expliqué et des quiz |
| Confirmé (jeu de plateau, wargame) | `veteran` | Lire des règles, évaluer un rapport de forces, négocier | Les cas limites, les pièges d'ordres, la stratégie |

Les écarts avec Diplomacy et Fief sont des **faux amis**. Ils sont enseignés
dans des decks-ponts dédiés (`kind: bridge`), qui énoncent chaque règle d'ici
sans la définir par rapport à l'autre jeu :

- `bridge-diplomacy` : quatre slides sur ce qui est identique (soutien coupé
  par une attaque venue d'ailleurs, égalité = personne n'entre, cercle qui
  passe) et quatre sur ce qui est différent (force = taille de l'armée + noble ;
  une ligne d'ordre par saison, écrite à l'avance ; les retraites se décident
  seules ; la victoire passe par les titres, pas par les centres) ;
- `bridge-fief` : ce qui est identique (fiefs, mariages, claims, évêques et
  pape, roi) et ce qui est différent (tout est secret et simultané ; l'armée
  est une force de rations, pas un jeton ; la victoire peut être une alliance
  de tête) ;
- `wargame-primer` (débutant) : lire une carte, ce qu'est un tour simultané,
  pourquoi on écrit ses ordres plutôt que de les jouer ;
- `edge-cases` (confirmé) : sept cas limites tirés de l'annexe C, une slide par cas.

Les parcours livrés (le débutant est en deux étapes : `beginner` pour jouer
un premier tour, `beginner-next` pour aller plus loin) :

| Persona | Étapes (`skim` = les slides taguées seulement) | Decks | Slides |
|---|---|---:|---:|
| `diplomacy` | `bridge-diplomacy`, `goal-and-influence` (skim), `seasons-and-sealing` (skim), `orders-chain` (skim), `move-and-take` (skim), `combat-support` (skim), `retreats` (skim), `borders` (skim), `sacrifice` (skim), `strongholds` (skim), `army-cost` (skim), `supply-grid` (skim), `famine` (skim), `transfers` (skim), `winter-sheet` (skim), `build` (skim), `found-fief` (skim), `winter-stocks` (skim), `noble-deck` (skim), `hostages` (skim), `marriages` (skim), `claims-succession` (skim), `dignities` (skim), `crown` (skim), `church` (skim), `cards` (skim), `endgame` (skim), `strategy` (skim) | 28 | 62 |
| `fief` | `bridge-fief`, `goal-and-influence` (skim), `seasons-and-sealing`, `orders-chain`, `move-and-take`, `combat-support`, `retreats` (skim), `borders` (skim), `sacrifice` (skim), `strongholds` (skim), `army-cost` (skim), `supply-grid` (skim), `famine` (skim), `transfers` (skim), `winter-sheet` (skim), `build` (skim), `found-fief` (skim), `noble-deck` (skim), `hostages` (skim), `marriages` (skim), `claims-succession` (skim), `dignities` (skim), `crown` (skim), `church` (skim), `cards` (skim), `endgame` (skim), `strategy` (skim) | 27 | 76 |
| `beginner` | `wargame-primer`, `goal-and-influence`, `seasons-and-sealing`, `orders-chain`, `move-and-take`, `combat-support`, `army-cost`, `supply-grid`, `famine` | 9 | 43 |
| `beginner-next` | `reading-the-report`, `retreats`, `borders`, `sacrifice`, `strongholds`, `transfers`, `income-production`, `winter-sheet`, `build`, `found-fief`, `winter-stocks`, `noble-deck`, `hostages`, `marriages`, `claims-succession`, `dignities`, `crown`, `church`, `cards`, `endgame`, `strategy` | 21 | 71 |
| `veteran` | `orders-chain` (skim), `move-and-take` (skim), `combat-support` (skim), `retreats` (skim), `borders` (skim), `sacrifice` (skim), `strongholds` (skim), `supply-grid` (skim), `famine` (skim), `transfers` (skim), `winter-sheet` (skim), `found-fief` (skim), `winter-stocks` (skim), `hostages` (skim), `marriages` (skim), `claims-succession` (skim), `dignities` (skim), `crown` (skim), `church` (skim), `cards` (skim), `endgame` (skim), `edge-cases`, `edge-cases-houses`, `strategy` | 24 | 68 |

**Chaque parcours doit permettre de remplir sa première chaîne et de lire son
premier rapport avant le dernier tiers.** Les `done_when` de chaque persona :

- `diplomacy` : écrit une chaîne multi-lignes et prévoit un tour sans surprise
  sur le soutien ; sait pourquoi une grosse armée affame ;
- `fief` : écrit une chaîne valide, lit un rapport de combat, nourrit une
  armée ;
- `beginner` : joue un tour entier, fonde un fief, sait ce qu'il faut pour
  gagner ;
- `veteran` : connaît les cas limites listés, choisit une stratégie
  d'ouverture.

**Format.** Les parcours de persona sont dans `assets/codex/<langue>/tracks.md`
(`kind: track`, `id`, `title`, `assumes`, `steps: [{deck, mode}]`, `done_when`).
Un deck en `skim` ne garde que les slides qui portent `tracks: [<persona>, …]` ;
le chargeur refuse un `skim` sans slide taguée, un mode inconnu, un deck ou un
persona inexistant. `GET /api/codex/tracks` liste les profils et
`GET /api/codex/tracks/{id}` renvoie les decks du parcours, déjà filtrés. L'état
des parcours livrés : `diplomacy` (pont `bridge-diplomacy`), `beginner` (pont
`wargame-primer`), `fief` (pont `bridge-fief`, écrit d'après le règlement officiel de
*Fief : France 1429*, v1.10) et `veteran` (deck `edge-cases`).

**Dans le MCP**, `get_journey(id)` accepte aussi un persona (`diplomacy`,
`fief`, `beginner`, `veteran`) et renvoie la liste ordonnée des slides à
lire. Un agent qui connaît ses antécédents (par exemple un modèle qui sait
jouer à Diplomacy) commence par `get_journey("diplomacy")` ; sinon
`beginner`.

## 4. Format de contenu

### Arborescence

```text
assets/codex/
  fr/
    journeys.md      # une entrée par parcours
    concepts.md      # glossaire
    decks/<deck-id>.md
  en/                # même arborescence, mêmes identifiants
```

Les identifiants (`deck`, `slide`, `concept`, `journey`) sont en anglais, en
`kebab-case`, **identiques en FR et EN**. Un test vérifie que les deux arbres
ont les mêmes ids, dans le même ordre.

### Flux Markdown à frontmatters successifs

Un fichier est découpé par ses lignes `---`. Un segment qui commence par
`kind:` est l'en-tête YAML d'un nouveau bloc ; tout autre segment est le corps
Markdown du bloc précédent. Un corps ne contient donc jamais de ligne `---` ni
ne commence par `kind:`. Les champs inconnus d'un en-tête sont refusés. Un deck tient en un fichier :
le premier bloc décrit le deck, les suivants décrivent une slide chacun.
Cela évite 500 petits fichiers et garde un deck relisible d'un trait en revue.

```markdown
---
kind: deck
id: combat-support
title: Combats et soutiens
summary: Comment une saison d'action tranche attaques, soutiens et défenses.
journey: support-and-standoffs
position: 1
minutes: 6
prerequisites: [orders-chain]
concepts: [chain, strength, support, support-cut, stalemate]
balance_assumptions: { noble_command_bonus: 1 }
---
kind: slide
id: cutting-support
title: Couper un soutien
cites: [rules-support-cut]        # ancres de regles-joueurs
gdd: [gdd-armies-force]           # ancres de gdd.md
concepts: [support-cut]
check:                            # optionnel : un mini-quiz
  question: "…"
  options: ["…", "…", "…"]
  answer: 1
  explain: "…"
---

Corps de la slide en Markdown, avec les placeholders `{{noble_command_bonus}}`.
```

Champs :

- **Deck** : `id`, `title`, `summary`, `journey`, `position`, `minutes`,
  `prerequisites` (decks), `concepts`, `balance_assumptions` (voir ci-dessous).
- **Slide** : `id`, `title`, `cites` (au moins une ancre des règles joueurs),
  `gdd` (ancres de `gdd.md`), `concepts`, `check` optionnel, `kind` valant
  `rule` (défaut) ou `tip`, `tracks` (personas servis, tous par défaut).
- **Deck** : `kind` vaut `deck`, `bridge` (deck-pont d'un persona) ou `tip`.
- **Parcours de persona** : `kind: track`, `id` (`diplomacy`, `fief`,
  `beginner`, `veteran`), `assumes`, `steps` (liste de `{deck, mode}` avec
  `mode` valant `full`, `skim` ou `skip`), `done_when`.
- **Concept** : `id`, `name`, `aliases`, `definition` (une phrase),
  `cites`, `see` (decks où l'approfondir).
- **Parcours** : `id`, `title`, `goal`, `audience` (`human`, `agent`, `both`),
  `decks` (liste ordonnée), `done_when` (ce que le joueur sait faire à la fin).

### Identifiants de règle

Les règles joueurs portent déjà une trentaine d'ancres `<a id="rules-…">`
(`rules-seasons`, `rules-orders`, `rules-combat`, `rules-borders`,
`rules-sacrifice`, `rules-maneuver`, `rules-retreats`, `rules-worked-example`,
etc.), identiques en FR et EN. On étend cette convention :

- **Une ancre par passage citable**, dans `regles-joueurs.md` **et** `.en.md`,
  avec le même identifiant. Ajoutées pour le deck pilote : `rules-chain`,
  `rules-orders-table`, `rules-army-strength`, `rules-stalemate`,
  `rules-head-on`, `rules-support`, `rules-support-cut`, `rules-failed-attack`,
  `rules-maneuver-combat`. Une ancre de puce se place après le marqueur de
  puce (`- <a id="…"></a>Texte`), pour ne pas casser la liste.
- **`gdd.md` reçoit des ancres `gdd-…`** (`gdd-armies-force`,
  `gdd-chain-syntax`, `gdd-cycle-seasons`).
- **`get_rule(id)` renvoie le texte du passage** : de l'ancre à la prochaine
  ancre ou au prochain titre de même niveau.

### Placeholders et exemples chiffrés

Les slides utilisent `{{noble_command_bonus}}` et les autres clés déjà
supportées par `assetgen.renderRules`. Un exemple chiffré (« 5 contre 3 ») ne
peut pas être un placeholder : le deck déclare `balance_assumptions` (ici
`noble_command_bonus: 1`, `castle_defense_bonus: 1`, `city_defense_bonus: 2`).
Un test échoue si ces valeurs diffèrent de `balance.yaml`, ce qui force à
revoir les exemples quand l'équilibrage change.

### Tests de cohérence (Go)

À placer à côté de `internal/api/rules_test.go` :

1. chaque `cites` / `gdd` d'une slide pointe une ancre existante ;
2. FR et EN ont les mêmes ids, les mêmes `cites`, le même ordre ;
3. chaque `prerequisite` et `concept` existe, et le graphe des prérequis est
   acyclique ;
4. aucun deck ne dépasse 8 slides ni une slide 200 mots ;
5. `balance_assumptions` égales à `balance.yaml` ;
6. les placeholders se rendent sans clé inconnue ;
7. les exemples d'ordres des blocs de code des slides respectent la syntaxe des
   ordres d'armée (expression régulière : le parseur du moteur dépend de
   `assetgen` et ne peut pas être importé ici) ;
8. un parcours de persona ne référence que des decks existants, et chaque
   deck en `skim` a au moins une slide taguée pour ce persona ;
9. aucune formulation interdite (« désormais », « no longer », « now instead »).

## 5. Livraison

### Chargement

`assetgen.LoadCodex(dir, balance)` s'écrit à côté de `LoadRules` : il lit
l'arbre, rend les placeholders et construit un index immuable en mémoire (decks,
slides, concepts, parcours, rules extraites des ancres). Le serveur en tient un
exemplaire, comme il tient `assetgen.Rules`.

### API REST (front)

Routes publiques en lecture, comme `GET /api/rules` :

```text
GET /api/codex/journeys?lang=
GET /api/codex/journeys/{id}?lang=
GET /api/codex/decks/{id}?lang=
GET /api/codex/concepts/{id}?lang=
GET /api/codex/search?q=&lang=
GET /api/codex/rules/{id}?lang=      # passage canonique d'une ancre : {id, title, text}
```

Le même paquet sert le front et le MCP : le MCP n'est qu'un second adaptateur.

### Front (Vite)

- Une vue « Codex » sous le routeur existant (`react-router`), ouverte depuis le
  menu de partie et depuis `HelpPopover`.
- Un parcours = liste de decks ; un deck = diaporama (flèches, clavier,
  progression) rendu avec `react-markdown`, déjà dans les dépendances.
- Les concepts sont des liens dans le corps (`[[support-cut]]`) qui ouvrent un
  panneau latéral. Une slide « citée » ouvre le passage des règles joueurs.
- La progression (dernier deck vu) est stockée localement, sans compte.
- `FaqPanel` reste inchangé ; la FAQ et le codex ne se dupliquent pas : une
  question de FAQ peut renvoyer à un deck.

### Serveur MCP (Go), lecture seule

Outils, tous sans effet de bord et sans accès à une partie (livrés dans
`internal/mcp`, annotés `readOnlyHint`) :

| Outil | Paramètres | Retour |
|---|---|---|
| `search` | `query`, `lang?`, `limit?` | Slides, concepts et règles classés |
| `get_journey` | `id?`, `lang?` | Sans `id` : le catalogue des parcours et des profils. Avec un parcours : ses decks. Avec un profil : ses decks, déjà réduits à l'essentiel |
| `get_deck` | `id`, `lang?` | Deck et slides |
| `get_concept` | `name`, `lang?` | Définition, alias, citations |
| `get_rule` | `rule_id`, `lang?` | Texte canonique du passage |

`search` est un index lexical en mémoire (tokens, alias de concepts, titres
pondérés) : le corpus tient en quelques centaines de ko, pas besoin
d'embeddings. Chaque résultat porte les `cites` de sa slide.

**Transport.** Un serveur MCP en HTTP (Streamable HTTP), monté sur le serveur
existant sous `/mcp`, sans authentification car il ne sert que le corpus
public. Décision : le **SDK Go officiel** de MCP, plutôt qu'un handler
JSON-RPC écrit à la main. La dépendance est acceptée pour suivre l'évolution du
protocole ; elle reste confinée à un seul paquet (`internal/mcp`) qui
n'importe que le chargeur du codex et des règles, pour que le reste du
serveur n'en dépende pas. Le transport est sans session (`Stateless`) et
répond en JSON : `GET /mcp` renvoie 405. Chaque outil rend un texte Markdown
pour le modèle et une sortie structurée validée par un schéma.

**Objectif.** Donner aux agents IA le même accès au codex que les humains, pour
qu'ils apprennent et vérifient les règles **à la demande** plutôt que de les
recevoir toutes dans leur prompt :

- chercher un terme, un cas limite ou un exemple d'ordre (`search`) ;
- relire le texte canonique d'un passage des règles joueurs (`get_rule`), pour
  limiter les erreurs de syntaxe d'ordres ;
- suivre un parcours adapté à ce que le modèle sait déjà : `get_journey`
  accepte un profil (`diplomacy`, `fief`, `beginner`, `veteran`) ;
- retrouver la définition d'un terme (`get_concept`).

**Les joueurs aussi.** Un joueur peut brancher `/mcp` sur son propre assistant
(compatible MCP) et lui poser ses questions sur le jeu, sans accès au dépôt ni
au code : les réponses viennent des règles joueurs en vigueur, avec les valeurs
de `balance.yaml` et l'identifiant de chaque règle citée. Un assistant sans MCP
dispose de l'API REST ou de `GET /api/rules`.

- **Exposition publique, sans authentification** : comme `/api/codex/…`, le
  serveur ne sert que du texte de règles, jamais de donnée de partie. Les appels
  `POST /mcp` ont leur propre seau de limitation de débit (classe `mcp`).
- **Pas d'accès à sa partie** : l'assistant ne voit pas la situation du joueur,
  qui doit la décrire. Lire l'état d'une partie serait une fonction à part,
  authentifiée, hors périmètre de cette spécification.

Le MCP n'est qu'un second adaptateur, au-dessus du même chargeur que l'API et
l'interface : lecture seule, aucun accès à une partie, aucun ordre envoyé,
aucun contenu propre.

**Premier consommateur.** Les bots de la ligue (`cmd/botleague`) parlent à des
API compatibles OpenAI et non MCP : ils reçoivent aujourd'hui les règles
entières (`full`) ou un résumé (`compact`) dans le prompt système. Deux voies,
à trancher avec la ligue :

1. **Injection** : un mode `rules: codex` assemble les parcours « Ton premier
   tour » et « Combats » depuis `LoadCodex` à la place du résumé `compact`.
   Même corpus, sans MCP.
2. **Outils** : l'orchestrateur expose `search` / `get_rule` comme fonctions du
   modèle (function calling) et les traduit en appels à `/api/codex/…`.
   Les agents externes compatibles MCP (Claude, etc.) se branchent directement
   sur `/mcp`.

## 6. Plan de mise en œuvre

État (suivi dans l'issue #1038 et la PR #1092) :

1. **Ancres** : faites, FR/EN et GDD ; l'écart sur la coupure de soutien et
   l'exemple de l'annexe D sont corrigés.
2. **Chargeur et tests** : faits (`LoadCodex`, tracks, passages de règles).
3. **Deck pilote et parcours par persona** : faits.
4. **API REST et vue front** : faites, y compris le choix du profil.
5. **Parcours thématiques** : six livrés ; voir la liste « reste à écrire » en 3.1.
6. **MCP** : fait (`/mcp`, SDK Go officiel v1.9.1). Le branchement des bots de
   la ligue (mode `rules: codex` ou function calling) reste à trancher avec
   elle.

## 7. Questions ouvertes

- **Où héberger la FAQ** : la garder dans les messages i18n, ou migrer ses 26
  entrées en slides `kind: tip` ?
- **Illustrations** (tranché) : pas de schéma décoratif ; des listes et des
  tableaux avec les icônes du jeu en ligne, les captures des règles quand
  elles montrent le jeu, et quatre schémas SVG au même style (flèches portant
  le symbole de l'ordre) pour le combat. Un deck tient sur un écran de
  téléphone : 80 mots au plus par slide.
- **Mode agent** : un champ `audience: agent` pour des decks de pièges
  d'implémentation (syntaxe des ordres, erreurs fréquentes), à valider avec la
  ligue de bots.
