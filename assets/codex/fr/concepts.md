---
kind: concept
id: chain
name: Chaîne
aliases: [chaîne d'ordres]
definition: Suite d'ordres écrite à l'avance par un noble pour une armée entière, dont l'armée exécute une ligne par saison d'action.
cites: [rules-chain]
see: [combat-support]
---
kind: concept
id: strength
name: Force
aliases: [force d'une armée]
definition: Taille de l'armée, plus le bonus d'un noble présent, plus ses soutiens, plus en défense le bonus d'une place forte.
cites: [rules-army-strength]
see: [combat-support]
---
kind: concept
id: support
name: Soutien
aliases: [soutien défensif, soutien offensif]
definition: Ordre `S` par lequel une armée voisine ajoute sa taille à la force d'une autre armée, quel que soit son joueur.
cites: [rules-support]
see: [combat-support]
---
kind: concept
id: support-cut
name: Soutien coupé
aliases: [coupure]
definition: Soutien annulé parce que l'armée qui soutient est attaquée par un autre joueur, depuis une autre case que la case soutenue, même si l'attaque échoue.
cites: [rules-support-cut]
see: [combat-support]
---
kind: concept
id: stalemate
name: Statu quo
aliases: [égalité, avantage à la défense]
definition: Quand la force la plus haute n'est pas unique, personne n'entre ; face à une défense à égalité, l'attaquant reste sur place.
cites: [rules-stalemate]
see: [combat-support]
---
kind: concept
id: head-on
name: Face-à-face
aliases: [attaque mutuelle]
definition: Deux armées qui s'attaquent mutuellement ; la plus forte déloge l'autre, et à égalité les deux échouent.
cites: [rules-head-on]
see: [combat-support]
---
kind: concept
id: maneuver
name: Manœuvre
aliases: [M]
definition: Ordre `M` qui déplace pacifiquement une armée ou la répartit en groupes, planifié au début du tour et appliqué à la fin.
cites: [rules-maneuver]
see: [move-and-take, combat-support]
---
kind: concept
id: influence
name: Influence
aliases: [score d'influence, points d'influence]
definition: Score qui désigne le vainqueur, somme des titres (fiefs, couronne, papauté), des mariages d'influence, des otages et de l'allié de tête.
cites: [rules-victory]
see: [goal-and-influence]
---
kind: concept
id: fief
name: Fief
aliases: [fiefs, titre]
definition: Groupe d'au moins trois territoires contigus dont la capitale porte un château ; il vaut un point d'influence et reste à son propriétaire même occupé.
cites: [rules-fiefs, rules-control]
see: [goal-and-influence, move-and-take]
---
kind: concept
id: house
name: Maison
aliases: [maison, joueur]
definition: La famille que dirige un joueur, avec sa couleur, ses nobles, ses armées, ses fiefs et son score d'influence.
cites: [rules-houses]
see: [goal-and-influence]
---
kind: concept
id: noble
name: Noble
aliases: [nobles, noble libre]
definition: Membre de ta maison qui envoie une chaîne d'ordres à une armée par saison et donne un bonus de force à l'armée qui l'accompagne.
cites: [rules-chain]
see: [orders-chain]
---
kind: concept
id: army
name: Armée
aliases: [armées, troupes]
definition: L'unique force d'un territoire, d'une certaine taille en troupes, qui exécute une ligne de sa chaîne par saison.
cites: [rules-houses]
see: [goal-and-influence]
---
kind: concept
id: season
name: Saison
aliases: [saisons, saison d'action, hiver]
definition: Un tour de jeu ; printemps, été et automne sont des saisons d'action, l'hiver est la saison de gestion.
cites: [rules-seasons]
see: [seasons-and-sealing]
---
kind: concept
id: seal
name: Sceau
aliases: [sceller, esquisse]
definition: Vérification et verrouillage des ordres d'une maison ; seuls des ordres scellés sont lus par la résolution.
cites: [rules-sealing]
see: [seasons-and-sealing]
---
kind: concept
id: loop
name: Boucle
aliases: [boucles, ligne en boucle]
definition: Ligne d'ordre entre parenthèses, retentée chaque saison jusqu'à ce que sa condition de fin soit remplie.
cites: [rules-loops]
see: [orders-chain]
---
kind: concept
id: trigram
name: Trigramme
aliases: [code de territoire]
definition: Code de trois lettres d'un territoire, utilisé dans les ordres.
cites: [rules-map]
see: [move-and-take]
---
kind: concept
id: control
name: Contrôle
aliases: [contrôler]
definition: "Appartenance d'un territoire à un joueur, par le fief dont il fait partie ou, hors fief, tant qu'une de ses armées y stationne."
cites: [rules-control]
see: [move-and-take]
---
kind: concept
id: occupation
name: Occupation
aliases: [occuper]
definition: Présence d'une armée sur un territoire neutre ou contrôlé ; une case occupée par l'ennemi coupe la grille de ravitaillement de son propriétaire.
cites: [rules-control]
see: [move-and-take]
---
kind: concept
id: report
name: Rapport de tour
aliases: [rapport, chronique]
definition: Compte rendu d'une résolution, avec le détail des combats auxquels tu as pris part ; la chronique du royaume révèle tout à la fin de la partie.
cites: [rules-visibility]
see: [reading-the-report]
---
kind: concept
id: head-alliance
name: Alliance de tête
aliases: [mariage de tête, allié de tête]
definition: "Union de deux maisons par leur mariage le mieux classé, le mariage de tête : leurs scores d'influence s'additionnent pour une victoire commune, et aucune des deux ne peut gagner seule."
cites: [rules-victory]
see: [goal-and-influence]
---
kind: concept
id: influence-marriage
name: Mariage d'influence
aliases: [mariages d'influence, mariage secondaire]
definition: "Tout mariage qui n'est pas le mariage de tête (le mieux classé entre deux maisons) : chaque maison gagne autant de points que les titres du conjoint de l'autre."
cites: [rules-victory]
see: [goal-and-influence]
---
kind: concept
id: hostage
name: Otage
aliases: [otages]
definition: Noble capturé par l'armée d'un autre joueur ; ses titres rapportent de l'influence à son geôlier tant qu'il n'est pas mis au cachot.
cites: [rules-victory]
see: [goal-and-influence]
---
kind: concept
id: ration
name: Ration
aliases: [rations, ravitaillement]
definition: Nourriture que demande une armée à la fin de chaque saison d'action ; une troupe seule en demande une, et chaque troupe de plus double le besoin.
cites: [rules-army-cost]
see: [army-cost]
---
kind: concept
id: troop-cap
name: Plafond de troupes
aliases: [plafond, démobilisation]
definition: Nombre maximal de troupes qu'une maison peut entretenir ; au-delà, on ne recrute pas et les troupes en trop disparaissent à la fin de l'hiver.
cites: [rules-troop-cap]
see: [army-cost]
---
kind: concept
id: supply-grid
name: Grille de ravitaillement
aliases: [grille, point de ravitaillement, portée]
definition: Réseau qui relie les points de ravitaillement d'un joueur à portée les uns des autres ; une armée y puise les stocks, tant qu'aucune armée adverse ne coupe la liaison.
cites: [rules-supply-network]
see: [supply-grid]
---
kind: concept
id: famine
name: Famine
aliases: [affamée, armée affamée]
definition: "État d'une armée qui manque de rations : elle se défend à force réduite, ne peut ni attaquer ni soutenir, et perd des troupes si la faim dure."
cites: [rules-famine]
see: [famine]
---
kind: concept
id: winter-sheet
name: Feuille d'hiver
aliases: [ordres d'hiver]
definition: "Feuille d'ordres directs, sans chaîne, remplie l'hiver pour recruter, bâtir, fonder des fiefs, marier ses nobles ou donner des ressources."
cites: [rules-winter-sheet]
see: [winter-sheet]
---
kind: concept
id: capital
name: Capitale
aliases: [capitale d'un fief, cité]
definition: "Territoire d'un fief qui porte un château : sa conquête par une armée avec un noble libre fait tomber le fief, et le château devient une cité."
cites: [rules-fiefs]
see: [found-fief]
---
kind: concept
id: prosperity
name: Prospérité
aliases: [villages]
definition: "Chaque tranche de ressources perdue pendant l'hiver fait naître ou grandir un village près de l'endroit de la perte."
cites: [rules-prosperity]
see: [winter-stocks]
---
kind: concept
id: claim
name: Prétention
aliases: [claim, prétentions]
definition: "Carte publique par laquelle un héritier réclame les titres d'un noble fieffé d'un autre joueur ; à sa mort, les fiefs passent au premier héritier vivant."
cites: [rules-claims]
see: [claims-succession]
---
kind: concept
id: succession-line
name: Ligne de succession
aliases: [succession]
definition: "Ordre de recrutement des nobles d'un joueur, les bâtards en dernier ; un noble ne reçoit un titre que si les nobles du même sexe placés avant lui en détiennent déjà un."
cites: [rules-succession-line]
see: [claims-succession]
---
kind: concept
id: dignity
name: Dignité
aliases: [dignités, bâtard]
definition: "Carte jouée sur un noble qui ne rapporte aucun point d'influence mais donne un effet ou un rituel ; les dignités cachées ne sont connues que de leur joueur."
cites: [rules-dignities]
see: [dignities, noble-deck]
---
kind: concept
id: crown
name: Couronne
aliases: [roi, reine, régente]
definition: "Titre unique, détenu à vie par un homme non bâtard, qui vaut 1 point d'influence, donne une rente royale et des ordres royaux ; la reine exerce la régence si le roi est au donjon."
cites: [rules-crown]
see: [crown]
---
kind: concept
id: bishop
name: Clergé
aliases: [évêque, cardinal, pape, évêché]
definition: "Évêques, cardinaux et pape donnent des voix et des pouvoirs mais aucun point (sauf 1 pour la papauté) ; ils ne peuvent pas se marier tant qu'ils gardent leur titre."
cites: [rules-church]
see: [church]
---
kind: concept
id: calamity
name: Calamité
aliases: [calamités, peste, mauvais temps, mauvaise récolte]
definition: "Événement annoncé qui frappe une région pendant une saison : peste, mauvais temps ou mauvaise récolte."
cites: [rules-calamities]
see: [cards]
---
kind: concept
id: bonus-card
name: Carte bonus
aliases: [cartes bonus, cartes spéciales, événements]
definition: "Carte de la main jouée dans les ordres spéciaux, avant les ordres d'armée : temps, récolte, révolte, impôts, embuscade, assassinat, etc."
cites: [rules-bonus-cards]
see: [cards]
---
kind: concept
id: retreat
name: Retraite
aliases: [retraites, délogée, armée délogée]
definition: "Recul d'une armée chassée de sa case par une attaque victorieuse : vers une case vide à soi, une autre case vide, ou en fusionnant avec une armée voisine ; sans issue, elle est détruite."
cites: [rules-retreat]
see: [retreats]
---
kind: concept
id: border
name: Frontière
aliases: [frontières, frontière simple, marais, lac, montagnes]
definition: "Le type d'une frontière entre deux territoires décide ce qui la traverse : attaque, soutien, manœuvre."
cites: [rules-borders]
see: [borders]
---
kind: concept
id: sacrifice
name: Sacrifice
aliases: [mise, sacrifier des troupes]
definition: "Pari de troupes supplémentaires par une armée commandée par un noble libre, ajouté à son attaque et perdu si elle échoue."
cites: [rules-sacrifice]
see: [sacrifice]
---
kind: concept
id: pillage
name: Pillage
aliases: [piller, pillé]
definition: "L'ordre P dégrade l'infrastructure de la case et rapporte des ressources et son stock."
cites: [rules-pillage]
see: [strongholds]
---
kind: concept
id: transfer
name: Transfert
aliases: [transferts, ordre T]
definition: "Ordre par lequel une armée envoie des ressources du stock de sa case vers un château, un village, un dépôt ou l'armée d'un autre propriétaire."
cites: [rules-transfers]
see: [transfers]
