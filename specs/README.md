# Spécifications

Les fichiers de ce dossier sont organisés par thème, pas par version de
livraison. Les versions pourront être attribuées plus tard aux milestones
GitHub. Chaque thème possède une spécification de référence et un milestone
correspondant ; les dépendances sont indiquées ci-dessous pour faciliter le
réordonnancement.

## Socle actuel

| Thème | Référence | Suivi GitHub |
|---|---|---|
| Ravitaillement et famine | [`gdd.md`](gdd.md), sections 3 et 5 ; [`ravitaillement.md`](ravitaillement.md) | [Milestone v1](https://github.com/fogfactory/crown-and-borough/milestone/1) |
| Architecture | [`architecture.md`](architecture.md) | [Milestone v1](https://github.com/fogfactory/crown-and-borough/milestone/1) |
| Online | [`online.md`](online.md), [`online-plan.md`](online-plan.md), [`prompts/`](prompts/) | [Issue #2](https://github.com/fogfactory/crown-and-borough/issues/2), [Online Foundations](https://github.com/fogfactory/crown-and-borough/milestone/11), [Online Friends MVP](https://github.com/fogfactory/crown-and-borough/milestone/12), [Online Hosted](https://github.com/fogfactory/crown-and-borough/milestone/10) |
| Chat | [`chat.md`](chat.md), [`online.md`](online.md) | [Issue #442](https://github.com/fogfactory/crown-and-borough/issues/442) |
| Ligue de bots | [`bots.md`](bots.md) ; skill `.opencode/skills/crown-and-borough-league` | — |
| Tests live | [`hotseat-live-test.md`](hotseat-live-test.md) | [Milestone v1](https://github.com/fogfactory/crown-and-borough/milestone/1) |
| Charte graphique | [`charte-graphique.md`](charte-graphique.md) | [Refonte graphique](https://github.com/fogfactory/crown-and-borough/milestone/27) |

## Thèmes futurs

| Thème | Spécification | Milestone | Dépendances indicatives |
|---|---|---|---|
| Titres et victoire | [`titres.md`](titres.md) | [Titres & Victoire](https://github.com/fogfactory/crown-and-borough/milestone/2) ; fiefs et taxe dans [Économie & Fiefs](https://github.com/fogfactory/crown-and-borough/milestone/19) | Socle actuel |
| Cartographie | [`cartographie.md`](cartographie.md) | [Cartographie](https://github.com/fogfactory/crown-and-borough/milestone/3) | Indépendant, mais utile au thème religieux |
| Frontières infranchissables | [`frontieres.md`](frontieres.md) ([#923](https://github.com/fogfactory/crown-and-borough/issues/923)) | — | Socle actuel ; cassant (`develop`) |
| Plafond de troupes | [`plafond-troupes.md`](plafond-troupes.md) ([#928](https://github.com/fogfactory/crown-and-borough/issues/928)) | — | Titres, Succession ; cassant (`develop`) |
| Sacrifice d'armées | [`sacrifice.md`](sacrifice.md) ([#917](https://github.com/fogfactory/crown-and-borough/issues/917)) | — | Socle actuel, Succession ; cassant (`develop`) |
| Boucherie | [`boucherie.md`](boucherie.md) ([#930](https://github.com/fogfactory/crown-and-borough/issues/930)) | — | Sacrifice, Ordres spéciaux ; livré, cassant (`develop`) |
| Ordres spéciaux | [`ordres-speciaux.md`](ordres-speciaux.md) | [Ordres spéciaux & Calamités](https://github.com/fogfactory/crown-and-borough/milestone/4) | Socle actuel |
| Résolution de l'hiver | [`hiver.md`](hiver.md) | [Religieux](https://github.com/fogfactory/crown-and-borough/milestone/5) | Titres, Religieux, Succession, Dames |
| Religieux | [`religieux.md`](religieux.md) | [Religieux](https://github.com/fogfactory/crown-and-borough/milestone/5) | Titres, Cartographie |
| Royauté (politique royale) | [`politique.md`](politique.md) | [Royauté](https://github.com/fogfactory/crown-and-borough/milestone/25) (commandement noble : [Politique royale](https://github.com/fogfactory/crown-and-borough/milestone/6)) | Titres, Religieux, Succession |
| Succession | [`succession.md`](succession.md) | [Succession](https://github.com/fogfactory/crown-and-borough/milestone/7) | Titres, Religieux, Politique, cartes spéciales |
| Économie et prospérité | [`economie.md`](economie.md) | [Économie & Fiefs](https://github.com/fogfactory/crown-and-borough/milestone/19) (transferts livrés dans [Économie & Prospérité](https://github.com/fogfactory/crown-and-borough/milestone/8)) | Socle actuel ; fiefs de `titres.md` |
| Information | [`information.md`](information.md) | Aucun (état actuel de la divulgation ; évolutions incrémentales par issues) | Socle actuel ; [online.md](online.md) pour les ordres privés |
| Codex d'apprentissage (decks, parcours, MCP) | [`narrated-map.md`](narrated-map.md) ([#1038](https://github.com/fogfactory/crown-and-borough/issues/1038)) | — | Socle actuel ; ancres dans `gdd.md` et les règles joueurs |

## Dépendances proposées

```text
Socle actuel
├── Cartographie ───────────────┐
├── Économie et prospérité      │
├── Titres et victoire ─────────┼── Religieux ─── Politique royale ─── Succession
└── Ordres spéciaux             │       │              │                    │
                                └───────┴──────────────┴────────────────────┘

Issue #2 / vue privée online (O4) ─── Brouillard de guerre
```

Ce graphe est une recommandation de planification, pas un ordre de sortie
définitif. Les milestones restent réordonnables dans GitHub.

## Documents différés

La transmission différée des ordres a été retirée du périmètre actif. Les
anciens prompts associés restent supprimés ; [`transmission-differee.md`](transmission-differee.md)
conserve uniquement la décision et le périmètre à reprendre éventuellement.

## Conventions

- Une règle déjà livrée reste décrite dans `gdd.md` et `architecture.md`.
- Une règle future est décrite dans son fichier thématique et planifiée dans
  GitHub.
- Une issue doit renvoyer vers sa spécification thématique ; le milestone doit
  renvoyer vers cette même spécification.
- Les questions encore ouvertes doivent rester visibles dans la spécification
  ou dans l'issue, plutôt que d'être résolues implicitement dans le code.
