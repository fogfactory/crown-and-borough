# Roadmap produit : Crown & Borough

Ce document décrit l'état de référence de la v1 et les évolutions qui restent
à suivre dans GitHub. Les plans d'implémentation et les prompts correspondant
aux étapes terminées ont été supprimés : le code et les tests sont désormais la
source de vérité pour les fonctionnalités livrées.

## État v1

La v1 comprend :

- le moteur de jeu en Go pur ;
- la génération déterministe d'une carte de `8 x N` territoires de jeu et de
  `(N + 1) x 4` territoires supplémentaires, portant `2 x N + 1` villages au
  total (un village dédié par territoire de départ, plus `N + 1` chefs-lieux) ;
- les chaînes d'ordres, leur progression simultanée, les combats, les retraites,
  les manœuvres et le pillage ;
- le ravitaillement, la famine et la résolution des ordres d'hiver ;
- les rapports de tour et la boucle de jeu locale ;
- le front SVG React ;
- le serveur multijoueur en mémoire, utilisable en ligne entre plusieurs
  joueurs : chaque joueur soumet ses ordres séparément et le tour se résout
  lorsque tous les joueurs ont soumis, ou lorsqu'un joueur force la résolution.

La carte et les données dynamiques chiffrées sont actuellement communes à tous
les clients. La politique de divulgation privée des chaînes et des combats est
définie dans le GDD v1, mais son filtrage serveur reste une fonctionnalité
online à réaliser et à suivre par issue.

## Fonctionnalités livrées

| Domaine | Fonctionnalités v1 | État |
|---|---|---|
| Fondations | Module Go, chargement des assets CSV, balance JSON, front Vite/React/TypeScript | Fait |
| Carte | Génération Voronoï seedée, territoires nommés par trigramme, frontières franchissables ou infranchissables, graphe connexe, villages neutres et territoires dédiés | Fait |
| Modèle | Joueurs, territoires, armées uniques par territoire, nobles, infrastructures, stocks, chaînes | Fait |
| Ordres | Parser texte, ordres A/S/M/P/T, liaisons `single` et `loop`, validation et remplacement atomique des chaînes ; statuts nobles en ordres d'hiver O/P | Fait |
| Résolution | Progression simultanée, attaques, soutiens, combats multi-contendants, bonus de commandement noble, retraites, manœuvres, contrôle territorial éphémère hors fief et capitale (voir [`titres.md`](titres.md#contrôle-et-occupation)) | Fait |
| Logistique | Rations de terrain, ravitaillement BFS, portée, dépôts de vivres, coûts exponentiels, stocks et famine | Fait |
| Hiver | Recrutement, constructions v1, capitale, libération des nobles, conservation et rapatriement des stocks | Fait |
| Fiefs | Constitution (`T F`), attribution (`T A`), annexion (`T X`) et changement de rang (`T R`) par ordre d'hiver, bonus de cité, contrôle transitif et occupation, conquête réservée aux armées portant un noble libre, avec titulaire usurpateur et titre exilé restaurable ([#610](https://github.com/fogfactory/crown-and-borough/issues/610)), renonciation `T C`/`T D`, vacance avec attribution par défaut (sans dissolution faute d'attribution), dissolution par perte du château capitale, revenu vers la capitale du fief, score dédié (voir [`titres.md`](titres.md)) | Fait |
| Royauté | Élection du roi (`K R`/`V R`, onction), mandat viager, couronne et Claim sur le couple royal, taxe et rente royales, ordres royaux `W X/R/F/G`, reine et régente, fiefs de la couronne (voir [`politique.md`](politique.md)) | Fait |
| Appel aux candidatures | Tour inséré avant l'hiver quand une élection est ouverte et qu'un noble peut s'y présenter : feuille de candidatures `K E`/`K P`/`K R` seules, candidatures publiques et définitives, non compté dans le calendrier, votes en hiver pour les candidats déclarés (voir [`hiver.md`](hiver.md#appel-aux-candidatures), [#924](https://github.com/fogfactory/crown-and-borough/issues/924)) | Fait |
| Boucle de jeu | Cycle printemps/été/automne/hiver, rapport de tour, partie initiale déterministe | Fait |
| Front | Carte interactive, poste de commandement, sélection de joueur, ordres par noble, rapport et signalisation de l'hiver | Fait |
| Online v1 | Session unique en mémoire, création/réinitialisation de partie, soumission par joueur, résolution synchrone, résolution forcée, endpoint de ravitaillement, hôte observateur sans slot | Fait |
| Chat interne | Salon public et conversations privées entre deux maisons, signés de la maison, historique paginé, non-lus par canal, séparateurs de tour, découpage des textes longs, observateur en lecture seule, absent en hotseat (voir [`chat.md`](chat.md)) | Fait |
| Notifications par email | Opt-in dans le profil : nouveau tour, message privé, message du salon public, option « réduire » selon l'activité récente, un email de message par lecture, SMTP configurable (voir [`online.md`](online.md)) | Fait |
| Interface admin | Réparation d'une partie en cours côté serveur (ajout de troupes, ajout d'un moulin, ajout de ressources sur un territoire, désactivation du code d'invitation) : claim Firebase `admin`, aperçu `dryRun` par défaut, transaction unique, journal `adminLog` ([#641](https://github.com/fogfactory/crown-and-borough/issues/641), voir [`architecture.md`](architecture.md#interface-admin-de-réparation)) | Fait |
| Armoiries des maisons | Salon online : préférences de teinture (12) et de pièce (12 + aucune) en trois zones (classées, indifférentes, dernier recours) attribuées ensemble par un appariement stable, choix partageables d'une couleur de pièce, d'un meuble (22 + aucun) et de sa couleur à la fermeture du salon par `store.ResolveArms`, métal déduit du champ ; hotseat inchangé (voir [`charte-graphique.md`](charte-graphique.md#joueurs), [#918](https://github.com/fogfactory/crown-and-borough/issues/918)). Suivi possible : une bascule « mode daltonien » (palette de teintures et pièces renforcées) | Back et spécifications faits ; interface du salon et dessins du front à suivre |
| Chronique de fin de partie | `GET /api/games/{id}/chronicle` (membres, lecture seule, vue par maison comprise) : séries par maison (score, territoires, mariages actifs, troupes, ressources, nobles) et alliances de tête exactes par tour (enregistrées dans chaque rapport, historique complet conservé), faits marquants, statistiques et prix de fin de partie, calculés sur les rapports projetés tant que la partie dure et sur les rapports complets une fois finie, quand le secret des combats est levé (voir [`architecture.md`](architecture.md#chronique-de-fin-de-partie), [#1033](https://github.com/fogfactory/crown-and-borough/issues/1033)) | API et interface (onglets Chronique et Maisons) faites ; démo `scripts/endgame-demo.sh` |
| Webhook Discord | Webhook configuré par l'hôte, par partie : annonces du nouveau tour et du salon public sur un salon Discord, modèles de message configurables avec aperçu, mentions écrites par l'hôte seulement, URL secrète, limite de débit par partie, webhook invalide désactivé et signalé, avertissement à tous les joueurs ([#815](https://github.com/fogfactory/crown-and-borough/issues/815), voir [`online.md`](online.md)) | Fait |

## Contraintes et décisions v1

- Une partie accepte de 2 à 12 joueurs.
- La carte contient `8 x N` territoires de jeu et `(N + 1) x 4` territoires
  supplémentaires, et porte `2 x N + 1` villages neutres : `N + 1` chefs-lieux
  et un village dédié par territoire de départ.
- Les `N` châteaux de départ sont placés sur des territoires qui ne portent pas
  ces villages et qui ne sont ni une montagne ni bordés de moins de deux
  voisins de soutien non montagneux (viabilité du premier tour, voir
  [`economie.md`](economie.md#position-de-départ)), avec au moins 4 étapes
  de soutien entre deux départs. Le village dédié d'un territoire de
  départ est à exactement 2 étapes de lui, à au moins 3 étapes de tout autre
  départ, et à au moins 2 étapes de tout autre village ; les chefs-lieux
  restent à au moins 3 étapes de tout départ et 2 étapes de tout village
  dédié.
- Les villages neutres produisent et stockent leur production. Leur stock est
  inaccessible avant capture et reste sur place lors de la capture.
- Une seule infrastructure occupe une case. Les infrastructures appartiennent
  à leur case, jamais à un joueur ; le contrôleur de la case en bénéficie.
- Une armée est l'unique entité de force d'un territoire et porte un propriétaire
  et une taille. Les ordres s'appliquent à toute l'armée.
- Le trigramme territorial est l'identifiant unique d'une case dans le domaine,
  les contrats et les références de résolution ; aucun matricule séquentiel
  n'est généré ou exposé.
- Une non-adjacence rencontrée pendant la résolution casse la chaîne à cet
  ordre ; les ordres précédents restent valides et le suffixe n'est pas joué.
- Une chaîne reçue remplace immédiatement la chaîne précédente de l'armée
  concernée. Plusieurs chaînes ciblant la même armée au même tour sont toutes
  rejetées ; il n'existe pas de mécanisme de modification partielle.
- Une armée sans chaîne est simplement Sans Ordre : elle ne reçoit aucune
  action automatique.
- Les infrastructures v1 sont le moulin, le dépôt de vivres, le château et le
  village. Les anciennes structures liées à une couche d'information ne font
  pas partie de la v1.
- Lever une troupe exige un noble libre du joueur sur la cible ou un territoire
  adjacent à celle-ci au sens du soutien ; recruter un noble
  conserve les exigences du château ou village et de l'armée sur la cible.

## Organisation des spécifications

L'index thématique est disponible dans [`specs/README.md`](README.md). Les
documents ne portent pas de numéro de version dans leur nom : les versions
d'atterrissage seront décidées dans GitHub lorsque les dépendances seront mieux
stabilisées.

## Fonctionnalités online à suivre

Les prompts liés au mode online restent temporairement dans
[`specs/prompts/`](prompts/) comme matériau de travail. Leur réalisation est
suivie dans [l'issue #2](https://github.com/fogfactory/crown-and-borough/issues/2),
avec une sous-issue testable pour chaque étape du plan
[`specs/online-plan.md`](online-plan.md). Les étapes sont regroupées dans les
milestones GitHub `Online Foundations`, `Online Friends MVP` et `Online Hosted`.

| Sujet | Périmètre | État |
|---|---|---|
| Contrats et architecture online | Figer les contrats JSON, les routes, la confidentialité, la résolution forcée et la frontière Firestore ; fixtures dans [`specs/fixtures/`](fixtures/) | Fait : O1 |
| Identité territoriale | Utiliser le trigramme territorial comme identifiant unique dans le domaine et les contrats | Fait : O2-O3 |
| Vue privée par joueur | Filtrer côté serveur les chaînes connues et les détails des combats selon le joueur | Planifié : O4 |
| API de production | Plusieurs parties, ressources d'une partie, contrats REST stabilisés et gestion des erreurs | Planifié : O5 |
| Authentification | Firebase Auth par lien email, profils Firestore, invitations et membership par UID | Planifié : O6 |
| Persistance | Transactions, projections privées, projection observateur complète et restauration Firestore sans perte après redémarrage | Planifié : O8 |
| Front | Retours de tests, accessibilité, parcours multi-joueur, Firebase Web et listeners temps réel | Planifié : O7 |
| Déploiement | Image de production, Firestore/Firebase et déploiement public Cloud Run | En cours : O10 (workflow et runbook livrés, validation GCP restante) |

## Extensions de règles

Les politiques, ordres spéciaux et autres règles que le GDD accueillera plus
tard doivent être ajoutés comme des compléments à ce cœur v1. Ils ne doivent
pas modifier les invariants de base : résolution simultanée, armée unique par
territoire, chaînes d'ordres, hiver et contrôle territorial.

Le ravitaillement et la famine ne figurent pas dans cette liste d'invariants
protégés : leur algorithme (demande exponentielle, rations de terrain,
sources, portée, résolution du déficit) reste stable, mais le moment où ils se
résolvent dans le tour est un paramètre de calibrage économique assumé, suivi
par issue plutôt que figé ici
([#208](https://github.com/fogfactory/crown-and-borough/issues/208)) : le
ravitaillement, le revenu territorial et les moulins se résolvent aujourd'hui
en fin de tour d'action, sur les positions et le contrôle territorial
définitifs du tour. Tout changement de ce timing reste documenté dans
[`ravitaillement.md`](ravitaillement.md) et [`economie.md`](economie.md).

Tout ajout ou bug découvert après le socle actuel est suivi dans GitHub plutôt
que par un nouveau plan d'implémentation local. Les spécifications thématiques
servent à conserver les règles et les décisions ; les issues servent à planifier
et livrer le travail.
