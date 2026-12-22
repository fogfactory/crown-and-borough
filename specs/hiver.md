# Résolution de l'hiver

**Milestone lié :** [Religieux](https://github.com/fogfactory/crown-and-borough/milestone/5)

**Dépend de :** [GDD § Phase d'hiver](gdd.md), [religieux.md](religieux.md),
[dames.md](dames.md), [succession.md](succession.md), [titres.md](titres.md),
[economie.md](economie.md).

L'hiver accumule des ordres qui se lisent les uns les autres : sanctions du
pape, enquêtes, mariages, élections, procès. Ce document fixe **l'ordre exact
de résolution** et les **effets croisés**. Il est la référence unique : les
specs thématiques décrivent chaque ordre, celui-ci dit quand il s'exécute et ce
qu'il voit des autres.

> **Annonce.** En hiver, la projection d'état de chaque joueur porte
> `openElections` : les élections du registre, ses propres voix et ses nobles
> éligibles ; l'aperçu d'ordres rappelle la syntaxe `K`/`V` et qu'un titre
> acquis cet hiver n'est utilisable qu'à l'hiver suivant
> ([#375](https://github.com/fogfactory/crown-and-borough/issues/375)). Aucun
> bulletin n'y figure. Pendant l'appel aux candidatures (voir
> [§ Appel aux candidatures](#appel-aux-candidatures)), l'annonce porte les
> élections convoquées et la feuille n'accepte que les lignes `K`.
>
> **État.** Les étapes 0 (instantané et registre des élections), 1
> (excommunication et levée,
> [#376](https://github.com/fogfactory/crown-and-borough/issues/376)), 2 (dont
> l'achat de cardinal `N C NNN` et la carte de cardinal `D N NNN CAR`), 5, 6
> (élections), 7 (investiture, y compris les cardinaux achetés) et 8 sont en
> place dans le moteur
> ([#374](https://github.com/fogfactory/crown-and-borough/issues/374)). Les
> étapes 3, 4 et 9 (enquête, dissolution, procès à deux cardinaux) sont en
> place. L'ordre de résolution est repris dans `gdd.md`
> (§ Phase d'hiver) et dans les règles joueurs
> ([#377](https://github.com/fogfactory/crown-and-borough/issues/377)).
> L'élection royale (`K R` / `V R`, [politique.md](politique.md#élection)) suit
> le conclave à l'étape 6 et la couronne est conférée à l'investiture
> ([#404](https://github.com/fogfactory/crown-and-borough/issues/404)).

## Principes

1. **Étapes ordonnées.** L'hiver se résout en étapes fixes, dans l'ordre du
   tableau ci-dessous. Dans une étape, les ordres sont traités par identifiant
   de joueur croissant, puis dans l'ordre de la feuille, sauf mention contraire.
2. **Un ordre lit l'état courant de son étape.** Il voit tout ce que les étapes
   précédentes ont changé (R payés, statut d'un noble, titre perdu, mariage
   conclu). Il ne voit rien des étapes suivantes.
3. **Une perte de titre est immédiate, un gain est différé.** Un titre
   religieux perdu (excommunication, démasquage) cesse de produire voix,
   pouvoirs et candidature dès l'étape où il est perdu. Un titre religieux
   *gagné* pendant l'hiver par élection ou par achat de cardinal n'est conféré
   qu'à l'**investiture**, à la fin des élections : il ne donne ni voix, ni pouvoir,
   ni éligibilité avant l'hiver suivant. Un titre ne franchit donc jamais
   plus d'un échelon par hiver (évêque → cardinal → pape). Les cartes de
   dignité font exception : elles se jouent à tout moment, la carte de cardinal
   (`D N NNN CAR`, étape 2) prend effet aussitôt et ses voix comptent dès les
   élections du même hiver.
4. **Le registre des élections est figé avant l'hiver.** Une élection est
   ouverte si, à l'instant où l'hiver commence, son siège est vacant et sa
   condition de déclenchement est vraie. Quand au moins une élection est
   ouverte et qu'un noble au moins peut s'y présenter, le registre est figé au
   début de l'**appel aux candidatures**, le tour inséré entre l'automne et
   l'hiver ; sinon, il est figé au début de l'hiver. Un siège rendu vacant
   pendant l'hiver n'est électable qu'à l'hiver suivant. Le poste de commandement peut ainsi
   annoncer les élections avant la saisie des ordres
   ([#375](https://github.com/fogfactory/crown-and-borough/issues/375)).
5. **Les positions ne bougent pas en hiver.** Contrôle, occupation et
   appartenance régionale sont ceux du début de l'hiver pendant toutes les
   étapes (aucune armée ne bouge). Constituer un fief (`T F`) ne change donc
   jamais les voix territoriales d'un évêché, qui comptent les lieux-dits
   (villages et châteaux, ruines comprises) « contrôlés **ou** occupés » du
   début de l'hiver : un village fondé pendant l'hiver ne donne aucune voix.
6. **Les élections se résolvent l'une après l'autre.** Évêchés par identifiant
   de région croissant, puis conclave, puis trône. Les voix se lisent toutes sur
   l'instantané des titres (principe 3 compris) : un résultat ne change les
   voix d'aucune autre élection. Seule l'éligibilité en tient compte : un noble
   élu à un évêché n'est plus éligible aux évêchés suivants du même hiver.
7. **Les morts d'hiver arrivent en dernier.** Les ordres d'hiver qui tuent sont
   le procès à deux cardinaux et les cartes Assassinat et Justice, résolus à
   l'étape 9 après toute autre résolution, les verdicts des procès d'abord,
   puis les assassinats, puis les justices.
   Aucun ne peut donc influencer les élections de l'hiver.

## Appel aux candidatures

Avant l'hiver, quand au moins une élection (évêché, conclave ou trône) est
ouverte et qu'au moins un noble peut s'y présenter, un tour supplémentaire est
inséré après l'automne : l'**appel aux candidatures**.

- **Un vrai tour pour l'horloge, pas pour le calendrier.** Il a une échéance et
  se résout automatiquement à l'échéance, comme tout tour (rythme, scellement
  automatique, résolution forcée). Il n'est compté ni dans le nombre de tours,
  ni dans les années, ni dans les saisons de la partie : il porte la saison et
  l'année de l'hiver qu'il précède, et l'hiver qui le suit garde son rang dans
  l'année. Rien ne s'y produit en dehors des candidatures : ni tirage, ni
  ravitaillement, ni revenu, ni effet de région.
- **Registre figé.** Les élections ouvertes sont déterminées au début de l'appel
  et ne changent plus jusqu'à la fin de l'hiver. Elles sont annoncées dans
  `openElections` ; la projection de chaque joueur donne ses propres voix et ses
  nobles éligibles.
- **Feuille.** La feuille ne contient que des lignes de candidature `K E NNN BBB`
  (évêché dont le village seed est `BBB`), `K P NNN` (conclave) et `K R NNN`
  (trône) : ni chaînes, ni cartes, ni autres ordres d'hiver. Toute autre ligne
  est rejetée (`candidacy_turn_only`). Le chat reste disponible.
- **Validation.** Chaque candidature est vérifiée sur l'état de l'appel : le noble
  existe et appartient au joueur, il est éligible à l'élection (conditions de
  [§ Candidatures](#candidatures)), l'élection est dans le registre, et le
  joueur n'a pas déjà déclaré de candidature à cette élection
  (`candidacy_already_filed`). Une ligne invalide est une erreur de saisie,
  comme pour toute feuille.
- **Publiques et définitives.** Les candidatures déclarées sont publiques dès la
  résolution de l'appel (rapport, `candidacies` de la projection d'état). Elles
  ne se retirent ni ne se remplacent.
- **Qui doit sceller.** Seules les maisons qui possèdent au moins un noble
  éligible à l'une des élections convoquées sont attendues ; les autres n'ont
  pas à sceller mais sont prévenues du tour (avec leur nombre de voix dans les
  élections convoquées si les notifications sont activées), pour qu'elles
  négocient leurs voix par le chat.

En hiver, les lignes `K` de la feuille sont rejetées (`candidacy_out_of_turn`) :
seuls les votes `V E` / `V P` / `V R` se saisissent, pour les candidats déclarés.
À l'étape 6, chaque candidature déclarée est revérifiée sur l'instantané de
l'hiver : un candidat marié (étape 5), capturé ou excommunié depuis l'appel est
écarté, avec le motif habituel (`candidate_not_eligible`), et les voix qui le
soutenaient sont sans effet. Le registre est effacé, avec les candidatures, à
la fin de l'hiver.

## Ordre de résolution

| # | Étape | Ordres et effets | Spec |
|---|---|---|---|
| 0 | **Instantané** | Fige le contrôle, l'occupation, les statuts, les mariages, les titres ; le registre des élections ouvertes est celui de l'appel aux candidatures, ou calculé ici quand il n'y en a pas eu. | ce document |
| 1 | **Sanctions pontificales** | `X E NNN` (excommunier), `X L NNN` (lever), dans l'ordre de la feuille du pape. | [religieux.md](religieux.md#excommunication) |
| 2a | **Ordres royaux** | `W X`, `W R`, `W F`, `W G` du roi ou de la régente (autorisations, octroi gratuit) ; lus par l'étape 2. | [politique.md](politique.md#pouvoirs-royaux) |
| 2 | **Ordres de gestion** | Ordres individuels actuels : `R N`, `D N`, `C N`, `A N`, `R T`, `C M/C/D`, `E C`, `O N`, `P N`, `H N`, `G`, `T F`, `T A`, `T X`, `T R` ; plus l'achat de cardinal (`N C NNN`). Tous les transferts `G` d'abord, en une passe (débits immédiats, crédits en fin de passe : un don reçu ne peut pas être retransmis) ; puis les autres ordres. Joueurs par identifiant, ordres dans l'ordre saisi. | GDD, [succession.md](succession.md), [titres.md](titres.md) |
| 3 | **Actions des cardinaux** | Enquêtes `Q HHH NNN` (dans l'ordre des joueurs, puis de la feuille) ; dépôt des ordres de procès `J HHH NNN` (jugés à l'étape 9). | [religieux.md](religieux.md#enquête) |
| 4 | **Dissolutions de mariage** | `X D NNN` du pape et demande de l'époux, par couple. | [religieux.md](religieux.md#dissolution-de-mariage) |
| 5 | **Mariages** | Ordres `M N` réciproques. | [succession.md](succession.md#conclusion-dun-mariage) |
| 6 | **Élections** | Les candidatures déclarées à l'appel (`K E` / `K P` / `K R`) sont revérifiées sur l'instantané ; votes `V E` / `V P` / `V R` pour les seuls candidats déclarés : évêchés par identifiant de région croissant, puis conclave, puis trône. Résolues dans cet ordre ; voix lues sur l'instantané des titres. Une élection sans candidat déclaré n'est pas proposée au vote. | [religieux.md](religieux.md) |
| 7 | **Investiture** | Les élus deviennent évêque ou pape ; les achats de cardinal gagnés à l'étape 2 prennent effet. | ce document |
| 8 | **Fin d'hiver** | Rituels des dignités puis tirage des saisons et des régions des calamités de l'année suivante ([ordres-speciaux.md](ordres-speciaux.md#calamités)), fiefs vacants attribués par défaut, rapatriement, répartition et conservation des stocks, prospérité, territoires sans ancre redevenus neutres, rapports. | GDD § Phase d'hiver |
| 9 | **Jugement des procès, puis assassinats** | Procès `J` déposés à l'étape 3, jugés dans l'ordre croissant du code de la cible. Mort normale (lignée, fiefs, Claims). Puis les cartes Assassinat `P AS HHH NNN`, puis Justice `P JU HHH`, de la feuille d'hiver, joueurs par identifiant puis ordre de la feuille : la carte a été consommée au début de l'étape 8 ; un ordre dont la victime, le commanditaire ou la cible est mort entre temps est rejeté, carte perdue. | [dames.md](dames.md#procès) |

Deux conséquences directes du tableau :

- une excommunication frappe **avant** qu'un évêque soit promu cardinal : le
  noble visé est déjà sans titre à l'étape 2, l'achat est rejeté sans
  prélèvement ;
- un noble excommunié ou démasqué cet hiver peut être jugé le même hiver
  (étapes 1 ou 3, puis 9).

## Effets croisés

### Titres religieux

| Événement | Effet immédiat | Effet sur les élections du même hiver |
|---|---|---|
| Excommunication (étape 1) | Titre perdu définitivement ; plus de voix ni candidature. | Le siège est vacant mais n'est pas dans le registre : élection à l'hiver suivant. Un excommunié ne peut pas être candidat. Le dénominateur de la majorité absolue papale baisse s'il était cardinal. |
| Levée (étape 1) | Le noble redevient éligible. Aucun titre rendu. | Peut être candidat dès cet hiver. |
| Démasquage par enquête (étape 3) | Éon, Sorcière et Enchanteresse : excommunication d'office, même effet que ci-dessus. Correspondante et Espionne : aucun effet religieux. | Idem excommunication. |
| Carte de cardinal (étape 2) | Gratuite, jouée sur un évêque du joueur ; effet immédiat. | Le noble est cardinal dès l'étape 2 : ses 2 voix comptent dans les élections de l'hiver, il vote au conclave s'il est ouvert et compte dans la majorité absolue. L'ouverture du conclave reste décidée par le registre figé à l'étape 0. |
| Achat de cardinal (étape 2) | Mises départagées en début d'étape 2 (après les dons `G`) ; R de la mise gagnante prélevés à ce moment, rien pour les mises perdantes ou à égalité, dont les R restent disponibles aux autres ordres. | Aucun avant l'investiture : le nouveau cardinal ne vote pas au conclave, n'y est pas candidat (en tant que cardinal) et ne compte pas pour la majorité absolue. |
| Élection d'un évêque (étape 6) | Titre conféré à l'investiture. | Aucun : ses voix d'évêque ne comptent pas dans les autres élections de l'hiver. |
| Élection du pape (étape 6) | Titre conféré à l'investiture. | Aucun : ses 3 voix n'ont pas compté, ses pouvoirs commencent l'hiver suivant. |
| Procès exécuté (étape 9) | Mort ; titres vacants (hors cible excommuniée, déjà sans titre). | Siège électable l'hiver suivant. |

Les cartes jouées en saison d'action (dîme, apaisement)
sont appliquées avant l'instantané de l'hiver suivant : leurs effets sont donc
déjà visibles de toutes les étapes.

### Statuts de capture

Un statut changé à l'étape 2 (`O N`, `P N`, `H N`) pèse sur toutes les étapes
suivantes : un noble devenu `hostage` n'est plus candidat (capturé) ; un noble
mis au `dungeon` voit ses voix et pouvoirs suspendus (étape 3 et 6) ; un pape
au cachot ne peut plus excommunier. Un noble `hostage` garde voix et pouvoirs.
Les voix d'un titre reviennent toujours au **joueur propriétaire** du noble,
jamais à son geôlier.

### Mariage

- L'enquête (étape 3) lit les mariages **avant** dissolution et conclusion :
  le coût « conjoint − 1 » est celui que le joueur voyait en saisissant l'ordre.
- Une dissolution (étape 4) précède les mariages (étape 5) : un noble libéré
  peut être remarié le même hiver. Elle ne retire aucune prétention en cours.
- Les élections (étape 6) lisent les mariages après étapes 4 et 5 : un noble
  marié cet hiver n'est plus « célibataire » ; sa candidature est rejetée
  (`candidate_not_eligible`), de même qu'un noble libéré par dissolution
  devient candidat éligible.
- Le jugement (étape 9) lit les mariages finaux : une dame qui s'est mariée cet
  hiver n'est plus jugeable en procès direct ; une dissolution de l'étape 4
  lève la protection.

### Cartes de dignité et Abbesse

Une dignité jouée à l'étape 2 produit ses effets dès l'étape 3. L'Abbesse
posée à l'étape 2 apporte donc sa voix dès l'élection de l'étape 6. Une
Abbesse excommuniée (étape 1) ne vote pas.

### Argent

Tous les coûts en R sont prélevés dans l'étape de l'ordre (2 pour achats et
investissements, 3 pour l'enquête), sur les réserves de paiement du joueur,
sans prélèvement partiel en cas de rejet. Les ordres coûteux de l'étape 2
sont donc servis avant une enquête. Un ordre rejeté pour une raison de
condition ne prélève jamais.

## Règles propres aux élections

### Candidatures

- Les candidatures se déclarent pendant l'appel aux candidatures, jamais sur la
  feuille d'hiver. Un joueur ne présente qu'**une candidature par élection**
  (`candidacy_already_filed` pour la suivante). Un même noble peut être candidat à plusieurs
  élections, mais la candidature à une élection est rejetée
  (`candidate_not_eligible`) si le noble a été élu à un évêché plus tôt dans
  l'hiver.
- Éligibilité évaluée à l'appel, puis revérifiée à l'étape 6 : homme, célibataire, non excommunié, pas au cachot
  (`dungeon`) ; un otage (`hostage`) se présente comme un noble libre. Élection épiscopale : en outre pas déjà
  évêque. Conclave : **évêque ou cardinal** en titre à l'instantané (un
  titre gagné cet hiver ne compte pas). Trône : homme (libre ou otage), non excommunié,
  non bâtard, ni pape ni élu pape cet hiver, titulaire d'au moins un fief ;
  l'état civil est indifférent (le candidat peut être marié).
- Un siège absent du registre figé rejette toute candidature
  (`election_not_open`).

### Votes

- Un joueur vote une fois par élection (premier vote valide) pour un candidat
  déclaré de cette élection, quel que soit son propriétaire. Le vote pour un
  candidat inexistant est rejeté (`unknown_candidate`).
- Les voix lisent l'instantané des titres (principe 6) et le titre **le plus
  haut** de chaque noble (pape 3, cardinal 2, évêque 1). Un noble excommunié
  (étapes 1 ou 3) ou au cachot ne compte pas.
- Conclave : seuls les cardinaux de l'instantané votent, 1 voix chacun, par
  `V P` porté par un cardinal du joueur. La **majorité absolue** est
  strictement plus de la moitié de **tous** les cardinaux en titre, y compris
  ceux dont la voix est suspendue (cachot). Un cardinal au cachot bloque donc
  la majorité tant qu'il n'est pas libéré.
- Trône : chaque noble titré (fief, évêché, cardinalat, papauté), dames
  titulaires de fief comprises, donne 1 voix à son propriétaire, quel que soit le nombre de ses titres ; le cachot
  suspend la voix. Le trône n'est ouvert que s'il est vacant, que 3 nobles
  titrés au moins peuvent voter et que parmi eux deux évêques (ou plus) ou un
  cardinal ou le pape peuvent oindre.
- Le conclave n'est ouvert que si le trône est vacant et qu'au moins deux
  cardinaux sont en titre à l'instantané.

### Résultat

- Majorité relative (évêque), absolue (pape), ou relative avec au moins 3 voix
  et l'onction (roi : `no_majority` sous 3 voix, `no_anointment` sans
  onction). Égalité au sommet ou aucun candidat éligible : siège vacant,
  réévalué à l'hiver suivant. Une élection où personne n'a déclaré de
  candidature n'est pas proposée au vote et se termine sans vainqueur
  (`no_candidate`), ce que le rapport note ; il en va de même quand tous les
  candidats déclarés ont été écartés à l'étape 6.
- Les voix ne dépendent pas de l'ordre des élections ; seule l'éligibilité des
  candidats en dépend (ci-dessus). Un vote pour un candidat écarté est rejeté
  (`unknown_candidate`).
- Le rapport public donne, pour chaque élection, les candidats, le total de
  voix par candidat et les bulletins : chaque maison y figure avec ses voix et
  le candidat qu'elle a choisi, ou sans candidat si elle n'a voté pour personne.

## Pouvoirs : ce qu'ils lisent

| Ordre | Étape | Qui peut | Conditions lues |
|---|---|---|---|
| `X E` / `X L` | 1 | Pape (titre actif, non au cachot) | Cible de n'importe quel joueur ; 1 `X E` par hiver ; 1 excommunié à la fois par joueur adverse (une levée précédente de la feuille libère la place). Jamais sur soi. |
| `X D NNN` | 4 | Pape (titre actif, non au cachot) et propriétaire d'un des époux | Mariage actif à l'étape 4 (lu après les étapes 1 à 3) ; l'ordre du pape et la demande d'un propriétaire d'époux ; un seul ordre si le pape possède un époux. |
| `D S NNN CAL` / `D E NNN CAL` / `D A NNN CAL` | 8 (effet) | Propriétaire de la Sorcière, de l'Enchanteresse ou de l'Astrologue `NNN` (la Sorcière et l'Enchanteresse peuvent être au cachot ; l'Astrologue prisonnière ou morte perd sa vision) | Un rituel par noble et par hiver, validé à la soumission (`ritual_duplicate_noble`) ; effet à l'étape 8 dans l'ordre Astrologue, Enchanteresse, Sorcière, avant le tirage des saisons et des régions des calamités de l'année suivante ([dames.md](dames.md#rituels-et-calamités)) ; région lue au moment du rituel. |
| `N C NNN [R]` (enchère de cardinal) | 2 | Tout joueur | Évêque non excommunié, le sien ou celui d'un adversaire ; une mise par joueur et par hiver ; mise `R ≥ religion.cardinal_cost` (balance, défaut) ; mises départagées après les dons `G` et avant les autres ordres de gestion : classées par montant seul (plusieurs joueurs peuvent viser le même évêque, la plus haute l'emporte), les plus hautes prennent les places sous le plafond et paient leur mise, une égalité sur la dernière place fait échouer toutes les mises égales sans frais. |
| `Q HHH NNN` | 3 | Cardinal ou pape titré à l'instantané, ni excommunié ni au cachot à l'étape 3 | 1 par cardinal ou pape et par hiver ; coût selon le rang de la cible lu après l'étape 2 ; consommé sans effet si aucune dignité cachée. |
| `J HHH NNN` | 3 (dépôt) / 9 (jugement) | Deux cardinaux distincts, titrés à l'instantané, ni excommuniés ni au cachot à l'étape 3 | 1 par cardinal et par hiver (`trial_limit`) ; mêmes cible et motif pour les deux ; éligibilité de la cible relue au jugement ([dames.md](dames.md#procès)). |
| `X D NNN` | 4 | Pape + un époux | Le pape et le propriétaire d'un des époux soumettent chacun `X D NNN` pour le même couple (un seul ordre si le pape est lui-même propriétaire d'un époux). Les deux nobles doivent être mariés à l'étape 4. |
| `M N` | 5 | Les deux propriétaires | Inchangé. |
| `K` / `V` | 6 | Voir ci-dessus | Voir ci-dessus. |

## Morts et leurs suites

Seuls le procès à deux cardinaux et les cartes Assassinat et Justice tuent en
hiver. Les morts survenues pendant les saisons d'action sont déjà dans
l'instantané. Au jugement d'un procès :

- fiefs, prétentions et cartes de la cible sont réglés comme pour toute mort
  ([succession.md](succession.md)) ; un fief laissé vacant l'est jusqu'à un
  `T A` ou à l'attribution par défaut de la fin de l'hiver suivant ;
- les titres religieux de la cible sont vacants (un excommunié n'en porte plus ;
  un commanditaire d'assassinat, jugé sans excommunication, peut en porter) ;
- l'exécution d'une dame ou d'un excommunié ouvre l'éligibilité des révoltes de
  sa région pour le printemps ([ordres-speciaux.md](ordres-speciaux.md)) ;
  celle d'un commanditaire d'assassinat n'en ouvre pas ;
- aucune élection n'est tenue sur un siège libéré ce jour.

## Hors périmètre

- La syntaxe `N C` (achat de cardinal) et `X D` (dissolution) est confirmée.
