# Architecture de Moria (remaster Go)

## Vue d'ensemble

Le jeu est un **cœur pur et déterministe** (`internal/jeu`) que des **affichages** pilotent :
ils traduisent les touches en commandes, appellent le cœur, puis dessinent l'état qu'il expose.
Le cœur ne connaît ni l'écran, ni le clavier, ni l'horloge, ni le disque. Toute l'aléa passe par
le générateur Turbo Pascal de `internal/hasard` : une partie est entièrement définie par sa
graine et la suite des commandes reçues, ce qui rend chaque règle testable et chaque bug
reproductible.

Les règles reproduisent le Moria d'origine (v4.1.1), établies par rétro-ingénierie dans
[`regles/`](./regles). Les bugs de l'original sont corrigés et listés dans
[`bugs-corriges.md`](./bugs-corriges.md) ; les ajouts du remaster (réglages, langues,
difficulté, graphismes) sont des options autour du cœur, dont le préréglage par défaut est le
jeu d'origine.

## Couches

```
 ┌───────────────────────────── cmd/moria ─────────────────────────────┐
 │  lit les réglages, choisit l'affichage, lance la boucle de partie   │
 └──────────────┬───────────────────────────────────────┬──────────────┘
                │                                       │
 ┌──────────────▼──────────────┐         ┌──────────────▼──────────────┐
 │ internal/affichage/terminal │         │ internal/affichage/fenetre  │
 │ tcell : grille 80×25,       │         │ Ebitengine : tuiles,        │
 │ couleurs, saisie clavier    │         │ animations, souris          │
 └──────────────┬──────────────┘         └──────────────┬──────────────┘
                │  commandes ↓        état + événements ↑ │
 ┌──────────────▼───────────────────────────────────────▼──────────────┐
 │ internal/jeu — règles pures : carte, labyrinthe, joueur, monstres,  │
 │ objets, combat, tour de jeu ; aucune E/S                            │
 └───────┬──────────────────────┬──────────────────────┬───────────────┘
         │                      │                      │
 ┌───────▼───────┐   ┌──────────▼─────────┐   ┌────────▼────────┐
 │internal/hasard│   │internal/langue     │   │internal/scores  │
 │aléa Turbo     │   │clés → textes (fr   │   │table des        │
 │Pascal         │   │d'origine, en…)     │   │meilleurs scores │
 └───────────────┘   └────────────────────┘   └─────────────────┘

 Outillage hors exécution : internal/origine (lit legacy/MORIA4.DON) → données du projet.
 internal/reglages (touches, langue, difficulté, affichage) est lu par cmd/moria et les affichages.
```

## Catalogue des paquets

| Package | Rôle |
|---|---|
| `internal/hasard` | Générateur de Turbo Pascal (graine × 134775813 + 1 ; `Random(n)` = mot haut mod n). Seule source d'aléa du cœur, pour la fidélité des distributions et la reproductibilité. |
| `internal/origine` | Déchiffre et découpe `MORIA4.DON` (textes CP437, 35 monstres, objets, poids, paliers d'expérience). Sert à produire les données du projet ; le jeu n'en dépend pas à l'exécution. |
| `internal/jeu` | Règles du jeu d'origine, une fiche de `docs/regles/` par sous-système. Expose l'état (lecture seule pour les affichages) et applique des commandes. |
| `internal/langue` | Résout les clés vers la langue choisie : `Msg(n)` = message n de l'original, `Nom(liste, i)` = nom d'un monstre ou d'un objet. Catalogues embarqués : `fr_origine.txt` (généré), `fr.txt` (textes de l'exécutable et du remaster), `en.txt` (repli sur le français). |
| `cmd/moria` | Point d'entrée : langue (`MORIA_LANGUE`), chemin des scores, graine tirée de l'horloge (seul usage du temps). |
| `cmd/extraire` | Génère `internal/langue/fr_origine.txt`, `manuel_fr.txt` et `internal/jeu/donnees_origine.go` depuis `legacy/MORIA4.DON` ; un test vérifie que les fichiers versionnés sont à jour. |
| `internal/reglages` | Préférences du joueur (`reglages.json` dans `os.UserConfigDir()/moria`) : langue pour l'instant ; jamais les règles. Fichier absent ou illisible = jeu d'origine. |
| `internal/scores` | Quinze meilleures parties, classement de l'original ; fichier JSON `scores.json` dans `os.UserConfigDir()/moria` (l'ancien `MORIA4.SCR` perdait des entrées). |
| `internal/affichage/terminal` | Écran 80 × 25 modélisé comme l'unité Crt (`Ecran` : GotoXY, Write, ClrEol), recopié par tcell (`Console`). Menu, nom, création, partie, fiche, aide, manuel, fin et scores. Testé avec une console qui rejoue des touches. |
| `internal/affichage/fenetre` | Rendu Ebitengine : graphismes détaillés, même cœur. |

## Règles de couplage

| Package | Peut importer | Ne doit jamais importer |
|---|---|---|
| `internal/jeu` | `hasard`, `langue` (clés seulement), stdlib pure | `affichage/*`, `reglages`, `os`, `time`, `math/rand`, tcell, Ebitengine |
| `internal/affichage/*` | `jeu`, `langue`, `reglages`, sa bibliothèque de rendu | l'autre affichage |
| `internal/origine` | stdlib | `jeu` (il ne sert qu'à l'outillage) |
| `cmd/extraire` | `origine` | `jeu`, `langue` (il écrit leurs fichiers, ne les importe pas) |
| `cmd/moria` | tout `internal/` | — |

## Patterns imposés

- **Déterminisme** : le cœur reçoit son `*hasard.Generateur` à la construction. Un test fixe la
  graine et vérifie un résultat exact.
  ```go
  p := jeu.NouvellePartie(hasard.Nouveau(42), jeu.Creation{Nom: "Aragorn", Standard: true})
  p.Appliquer(jeu.Deplacer(jeu.Haut))
  for _, e := range p.Ecritures() { /* l'affichage résout e.Cle par internal/langue */ }
  ```
- **Une commande = une lecture de touche de l'original** (0xF020). `Appliquer` joue la
  commande puis fait avancer la partie seule (paralysie, repos après un escalier) jusqu'à la
  suivante. La ligne de messages est une suite d'`Ecriture` (effacer, texte, nombre,
  « -- encore -- ») que l'affichage rejoue dans l'ordre.
- **Fidélité tracée** : une fonction qui reproduit une règle d'origine cite sa fiche et
  l'adresse du code machine en commentaire (ex. « regles/02, 0x8573 »).
- **Bug corrigé = écart documenté** : la correction cite le numéro du bug de la fiche et a
  son test, qui échouerait avec le comportement d'origine.
- **Difficulté** : les préréglages ne modifient que des paramètres du cœur (pas de code
  conditionnel dispersé) ; `PreReglageOrigine` reproduit le jeu d'origine.

## Réglages

| Réglage | Où | Effet |
|---|---|---|
| Langue | menu d'accueil, `R` ; variable `MORIA_LANGUE` | catalogue de `internal/langue` (`fr`, `en` ; une clé non traduite retombe sur le français) |

## Stratégie de test

- Tests table-driven, graine fixe, `go test -race -cover ./...` ; ≥ 80 % sur `internal/jeu`.
- Sous `-race` (environ cent fois plus lent), les tests de propriété réduisent leur nombre de
  graines (`sousRace`, fichiers `race_*_test.go`) ; la propriété complète tourne sans `-race`.
- **Parties au hasard** : `TestParties_au_hasard` joue des milliers de commandes tirées au
  hasard sur 120 graines (aucune panique, jamais dans un mur, toute question a sa réponse).
- **Faisabilité des niveaux** : test de propriété sur des milliers de graines. Dans chaque
  niveau, le joueur, les deux escaliers, les objets et les monstres uniques doivent être
  joignables, chute par trappe comprise (le bug d'origine est décrit dans `regles/01`).
- Une règle douteuse se vérifie sur l'original avec le banc DOSBox-X ; le résultat va dans la
  fiche (« vérifié en jeu »).

## Anti-patterns à éviter

- ❌ `math/rand`, `time.Now()` ou une lecture de fichier dans `internal/jeu`.
- ❌ Un texte affiché au joueur écrit en dur dans le code.
- ❌ « Améliorer » une règle d'origine sans qu'elle soit un bug documenté ou une option de difficulté.
- ❌ Modifier un fichier de `legacy/` ou retirer `.gitattributes`.
- ❌ Piloter DOSBox-X au premier plan (SendKeys, capture du bureau visible).

## Dépendances externes

| Dépendance | Usage |
|---|---|
| `github.com/gdamore/tcell/v2` | Affichage terminal multiplateforme (V1) |
| Ebitengine | Affichage en fenêtre (étape graphique) |
| DOSBox-X (local, `_outils/`) | Banc d'observation du jeu d'origine, non versionné |
