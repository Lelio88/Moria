# Moria — Contexte d'Opération et Garde-Fous Agentiques

Résolvez les problèmes sans introduire de régression ni de dette technique architecturale.

## I. Finalité

**Application** : Moria — remaster en Go du rogue-like DOS français *Moria* v4.1.1 (AJM86, Turbo Pascal) : 15 niveaux de labyrinthe, or à remonter, Silmaril à reprendre à Morgoth.
**Objectif** : deux éditions, imposées par l'affichage. **Remaster** (fenêtre, par défaut) : le jeu d'origine en première personne, enrichi de races, classes, talents et usure, avec langues, difficulté et touches réglables ; **Origine 1986** (terminal) : le jeu d'origine **à l'identique**, bugs corrigés, en français, seules ses touches se règlent. Défi du jour et rediffusions dans les deux. Un seul exécutable sans installation (Windows, Linux, macOS).

## II. Architecture

**Modèle** : cœur de jeu pur et déterministe, piloté par des affichages interchangeables (terminal tcell, puis fenêtre Ebitengine).

**Détails complets** (diagramme, règles de couplage, déterminisme, stratégie de test) : voir [`docs/architecture.md`](./docs/architecture.md). **Règles du jeu d'origine** : [`docs/regles/`](./docs/regles) (une fiche par sous-système, adresses du code machine à l'appui) et [`docs/retro-ingenierie.md`](./docs/retro-ingenierie.md).

Topologie rapide :
- `internal/hasard` — générateur Turbo Pascal à graine explicite (seule source d'aléa du jeu)
- `internal/origine` — lecture de `MORIA4.DON` d'origine (outillage, jamais utilisé à l'exécution)
- `internal/jeu` — règles : carte, labyrinthe, joueur, monstres, objets, tour de jeu
- `internal/ecrans` — écrans communs (écran 80 × 25 façon Crt, menus, partie, fiches), sans bibliothèque de rendu
- `internal/affichage/terminal`, `internal/affichage/fenetre` — consoles : rendu et saisie
- `internal/reglages`, `internal/langue`, `internal/scores` — configuration, textes, meilleurs scores
- `internal/rediffusion`, `internal/defi` — rediffusions vérifiables (graine + commandes), défi du jour
- `cmd/moria` — point d'entrée
- `legacy/` — fichiers d'origine intacts (référence, non embarqués)

## III. Pile Technologique

*Versions contraintes par `go.mod`. N'introduisez aucune dépendance alternative sans approbation.*

- **Langage** : Go 1.26 (module `github.com/Lelio88/moria`)
- **Terminal** : `github.com/gdamore/tcell/v2` (validé ; multiplateforme)
- **Fenêtre** : `github.com/hajimehoshi/ebiten/v2` (Ebitengine ; sans cgo sous Windows et macOS, cgo et X11/GL pour compiler sous Linux)
- **Ressources embarquées** : tuiles Dungeon Crawl (CC0), police Px437 IBM VGA (CC BY-SA 4.0), musiques, bruitages et textures de la vue première personne d'OpenGameArt (CC0, CC-BY, CC-BY-SA ; son par `ebiten/v2/audio`), mains en première personne modélisées et rendues par un script Blender (`fenetre/mains/mains.py`, outil hors build) — provenance dans `internal/affichage/fenetre/*/SOURCES.md`, auteurs à l'écran des crédits
- Rien d'autre : bibliothèque standard en priorité.

## IV. Garde-Fous non négociables

1. **Règles tracées, Origine exacte.** Toute règle de jeu s'appuie sur une fiche de `docs/regles/` (formule, adresse ; les règles propres au remaster dans `07-races-classes.md`). En **Origine 1986**, aucun écart sauf **correction de bug** (fiche + `docs/bugs-corriges.md`) ou **option de difficulté** : une partie Origine rejoue l'original graine pour graine, sans un tirage de plus. Les règles **Remaster** (défaut) ne s'ajoutent que par race, classe ou talent, ou par un système du remaster désactivable (usure de l'équipement), décrit dans `07-races-classes.md` et absent du chemin Origine, qu'il ne modifie jamais. Aucune option « mode bugs d'origine ».
2. **Cœur pur.** `internal/jeu` n'importe ni affichage, ni `os`, ni horloge, ni `math/rand` : tout l'aléa passe par `internal/hasard`, toute entrée par des commandes, toute sortie par l'état et des événements. Une partie = une graine + une suite de commandes.
3. **Dépendances à sens unique** : affichages → cœur, jamais l'inverse ; le cœur ignore tcell et Ebitengine.
4. **Aucun texte joueur en dur** dans le code : clés de messages résolues par `internal/langue` (français d'origine, autres langues traduites).
5. **`legacy/` est intouchable**, et `.gitattributes` (`* -text`) ne se retire pas (CP437 et binaires).
6. **Niveaux toujours faisables** : tout générateur de niveau est couvert par un test de propriété sur des milliers de graines (joueur, escaliers, objets et uniques joignables).
7. **Banc DOSBox-X en arrière-plan uniquement** (`_outils/pilote.ps1`, bureau Windows caché) : ne jamais prendre le focus ni l'écran de l'utilisateur.

## V. Flux de Travail (Explore → Plan → Code → Verify)

1. **Exploration** — lire la fiche de règles concernée et les fichiers adjacents pour calquer les patterns
2. **Planification** — soumettre l'approche à l'utilisateur pour les changements non triviaux
3. **TDD** — écrire le test en premier (table-driven, graine fixée), vérifier qu'il échoue, **ne plus l'altérer**
4. **Implémentation** — code minimal pour faire passer le test
5. **Vérification** — `gofmt -l . && go vet ./... && go test -race -cover ./...`

**Auto-documentation des packages (règle transverse)** — tout nouveau package / fichier principal publie en tête un commentaire-doc couvrant :
1. **Ce que fait le package** — une phrase de résumé
2. **Les choix non-évidents et leur motivation** — notamment le lien vers la règle d'origine qu'il reproduit
3. **Les invariants à préserver**
4. **Un exemple d'usage canonique** — si l'API n'est pas évidente

Cette discipline permet à `/claude-md` et aux futurs contributeurs de reconstruire la rationale sans dépendre de docs externes périssables.

## VI. Commandes de Développement

```bash
go build -o moria.exe ./cmd/moria          # exécutable (non versionné) ; fenêtre par défaut, --terminal pour le texte
gofmt -l . && go vet ./...                 # format + analyse
go test -race -cover ./...                 # tests (graine fixe ; propriétés réduites sous -race)
go test -count=1 -run faisables ./internal/jeu   # faisabilité complète : 10 000 graines × 15 niveaux
go run ./cmd/extraire                       # régénère textes et tables depuis legacy/MORIA4.DON
go run ./cmd/icone internal/affichage/fenetre/icone   # redessine le logo (Silmaril)
cd _outils/desasm && go run annote.go ../../legacy/MORIA4.COM ../../legacy/MORIA4.DON .   # désassemblage commenté (local)
pwsh -File _outils/pilote.ps1 start|keys <texte>|key <nom>|shot <png>|stop                 # banc DOSBox-X (local)
pwsh -File _outils/pilote-fenetre.ps1 start <dossier>|keys|key|ctrl|shot <png>|stop       # moria.exe en fenêtre, bureau caché (local)
```

## VII. Maintenance documentaire

**Règle d'or** : le diff du code et le diff de la doc correspondante doivent être dans **le même commit**.

| Modification | Fichier à mettre à jour |
|---|---|
| Règle d'origine établie, corrigée ou vérifiée en jeu | Fiche concernée de `docs/regles/` |
| Race, classe ou talent ajouté ou rééquilibré | `docs/regles/07-races-classes.md` |
| Bug de l'original corrigé | `docs/bugs-corriges.md` + section « Bugs » de la fiche |
| Nouveau paquet ou changement de couplage | `docs/architecture.md` + § II |
| Nouvelle option (réglage, difficulté, langue, touche) | `docs/architecture.md` § Réglages |
| Découverte sur le format des fichiers d'origine | `docs/retro-ingenierie.md` |
| Changement de dépendance | § III + `go.mod` |
| Nouvel anti-pattern découvert | Section « Anti-patterns » de `docs/architecture.md` |

## VIII. Contexte de Session

- **Dernier focus** : vue première personne (brume, animations, mains du héros) ; usure de l'équipement du remaster, réparée chez les marchands des niveaux 1, 5 et 10.
- **Focus immédiat** : retours de jeu sur la vue première personne et l'équilibre de l'usure ; glyphes manquants de la police (Œ).
