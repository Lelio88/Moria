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
 │ Console tcell : recopie la  │         │ Console Ebitengine : texte  │
 │ grille 80×25, lit le clavier│         │ + tuiles de carte, clavier  │
 └──────────────┬──────────────┘         └──────────────┬──────────────┘
                │      Montrer(écran) ↑   Touche() ↓     │
 ┌──────────────▼───────────────────────────────────────▼──────────────┐
 │ internal/ecrans — écran 80×25 façon Crt, menu, partie, fiche,       │
 │ manuel, scores, réglages ; aucune bibliothèque de rendu             │
 └──────────────┬───────────────────────────────────────┬──────────────┘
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
 internal/rediffusion (graine + commandes, vérification) et internal/defi (défi du jour) servent
 les écrans ; ils s'appuient sur jeu et hasard.
```

## Catalogue des paquets

| Package | Rôle |
|---|---|
| `internal/hasard` | Générateur de Turbo Pascal (graine × 134775813 + 1 ; `Random(n)` = mot haut mod n). Seule source d'aléa du cœur, pour la fidélité des distributions et la reproductibilité. |
| `internal/origine` | Déchiffre et découpe `MORIA4.DON` (textes CP437, 35 monstres, objets, poids, paliers d'expérience). Sert à produire les données du projet ; le jeu n'en dépend pas à l'exécution. |
| `internal/jeu` | Règles du jeu d'origine, une fiche de `docs/regles/` par sous-système. Expose l'état (lecture seule pour les affichages) et applique des commandes. Races, classes et talents du remaster (`races.go`) : une création sans race ni classe est le mode Origine, exact. Relève aussi les faits de chaque commande (`Evenements` : pas, coups, souffle du dragon, morts, projectiles, or, objet brandi, revêtu, enfilé, bu, mangé ou lu), sans hasard ni effet sur la partie, pour les animations et le son. |
| `cmd/icone` | Dessine le logo (un Silmaril) par programme, en PNG de 16 à 256 pixels, dans `internal/affichage/fenetre/icone/` ; la fenêtre en fait son icône (barre des tâches). Outil, jamais lancé par le jeu. |
| `internal/langue` | Résout les clés vers la langue choisie : `Msg(n)` = message n de l'original, `Nom(liste, i)` = nom d'un monstre ou d'un objet. Catalogues embarqués : `fr_origine.txt` (généré), `fr.txt` (textes de l'exécutable et du remaster), `en.txt` (traduction complète, un test l'exige), `manuel_fr.txt` (MORIA.TXT extrait tel quel) et `manuel_fr_retouches.txt`, `manuel_en.txt`, `credits_fr.txt` et `credits_en.txt` (écran des crédits : auteurs et licences des images, de la police, des musiques et des bruitages). Le remaster réécrit quelques textes datés (sexisme, accueil au seul masculin) dans `fr.txt`, qui l'emporte sur `fr_origine.txt`, et dans les retouches du manuel ; les originaux restent intacts. Les écarts de grammaire passent par des clés, jamais par du code propre à une langue : `objet.s_accord` (pluriel d'un adjectif, vide en anglais), `objet.apparence_ouvre`/`_ferme` (« une potion rouge » / « a potion (red) »), `article.elide_indefini` (« l' » / « an »), `article_indefini.N` (article imposé à une espèce : « an Orc »). |
| `cmd/moria` | Point d'entrée : langue (`MORIA_LANGUE`), affichage (réglage, ou `--fenetre` / `--terminal`), chemins des scores, des rediffusions et du journal des défis, graine et date du défi tirées de l'horloge (seul usage du temps). Sous Windows, rouvre une console en mode terminal : Ebitengine libère celle d'un double-clic. |
| `cmd/extraire` | Génère `internal/langue/fr_origine.txt`, `manuel_fr.txt` et `internal/jeu/donnees_origine.go` depuis `legacy/MORIA4.DON` ; un test vérifie que les fichiers versionnés sont à jour. |
| `internal/reglages` | Préférences du joueur (`reglages.json` dans `os.UserConfigDir()/moria`) : langue, difficulté, touches, affichage. Ne change jamais une règle : la difficulté y est un choix de paramètres `jeu.Difficulte`, les touches une table action → caractère que les affichages lisent. Fichier absent, illisible ou incohérent = jeu d'origine pour ce qu'il a de faux. |
| `internal/rediffusion` | Une rediffusion = graine de la partie, graine de l'affichage, héros créé, commandes jouées et issue annoncée (JSON aux clés courtes, indépendant des champs du cœur). `Verifier` rejoue les commandes dans le cœur, sans affichage, et compare l'issue : c'est la preuve d'un résultat reçu (`Verifiee`, `Interrompue`, `NonConforme` pour un fichier retouché ou d'autres règles). `Dossier` (`os.UserConfigDir()/moria/rediffusions`) garde les 20 dernières parties, âge = date du fichier, plus 20 favoris jamais effacés ; un fichier reçu s'y dépose. |
| `internal/defi` | Défi du jour : la date (FNV-1a puis le générateur du jeu) donne la graine, celle de l'affichage, la race et la classe ; héros standard, difficulté d'origine, règles de l'édition (en Origine 1986, `Defi.Origine` : ni race ni classe). Même niveau 1 pour tous, puis le flux unique du hasard fait diverger les niveaux suivants. Journal `defis.json` (`defis-origine.json` pour l'Origine 1986) : le premier essai du jour est noté dès qu'il commence (une partie interrompue compte), les suivants sont de l'entraînement. Hors table des scores. |
| `internal/scores` | Quinze meilleures parties, classement de l'original ; une table JSON par difficulté dans `os.UserConfigDir()/moria` : `scores.json` (Origine), `scores-facile.json`, `scores-difficile.json`, `scores-perso.json` (`CheminPour`). L'ancien `MORIA4.SCR` perdait des entrées. |
| `internal/ecrans` | Écrans communs aux deux affichages : écran 80 × 25 modélisé comme l'unité Crt (`Ecran` : GotoXY, Write, ClrEol), menu, nom, création, partie, fiche, aide, manuel, fin, scores et réglages. Lit les touches et montre l'écran par l'interface `Console`. Chaque case de la carte porte aussi une `Tuile` (terrain, espèce *affichée*, catégorie d'objet, joueur), posée au moment où le caractère est choisi : la fenêtre dessine des images sans recalculer ce que voit le joueur (apparences, hallucination, carte révélée, case jamais vue). Chaque partie s'enregistre (rediffusion : la vue note chaque commande qu'elle passe au cœur) ; une rediffusion se relit dans une vue de partie ordinaire, alimentée par ses commandes au rythme de `ConsoleMinutee` (attente d'une touche au plus un délai), avec le bandeau de lecture au bout de la ligne des messages. En partie, l'écran porte aussi un `Panneau` (journal des messages, équipement, sac, PV, faim et soif, noms pour les bulles de survol ; jauges, effets et monstres en vue avec le réglage Détails), entièrement traduit, que le terminal ignore. Un clic de souris arrive comme une touche (`ClicObjet`, `ClicMenu`) et rejoue les touches du clavier (`clics.go`). Testé avec une console qui rejoue des touches. |
| `internal/affichage/terminal` | `Console` tcell : recopie l'écran 80 × 25 au centre du terminal (marges noires ; en haut à gauche si le terminal est plus petit), traduit les touches. |
| `internal/affichage/fenetre` | `Console` Ebitengine : mêmes écrans, carte en tuiles, texte dans la police VGA 8 × 16. Les écrans tournent dans une goroutine (touches par canal, écran copié sous verrou) ; mise en page et clavier sont des fonctions pures testées sans carte graphique (voir § Fenêtre). |

## Règles de couplage

| Package | Peut importer | Ne doit jamais importer |
|---|---|---|
| `internal/jeu` | `hasard`, `langue` (clés seulement), stdlib pure | `affichage/*`, `reglages`, `os`, `time`, `math/rand`, tcell, Ebitengine |
| `internal/ecrans` | `jeu`, `hasard` (hallucinations), `langue`, `reglages`, `scores`, `rediffusion`, `defi` | `affichage/*`, tcell, Ebitengine |
| `internal/rediffusion`, `internal/defi` | `jeu`, `hasard`, stdlib (l'heure leur est passée) | `ecrans`, `affichage/*`, l'horloge |
| `internal/affichage/*` | `ecrans`, sa bibliothèque de rendu | l'autre affichage, `jeu` (les écrans s'en chargent) |
| `internal/reglages` | `jeu` (le type `Difficulte` et ses préréglages), stdlib | `affichage/*`, `langue` |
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
- **Événements** (`evenements.go`) : relevés là où le cœur décide (un pas, un coup, une mort),
  avec leur niveau ; ils disent tout, même l'invisible, et c'est aux écrans de ne montrer que
  ce qui se voit (`ecrans/animations.go`). Les lire ou non ne change pas la partie
  (`TestEvenements_sans_effet_sur_la_partie`).
- **Rediffusion** : toute commande passe par `vuePartie.jouer`, seul appel à `Appliquer`, qui
  la note. Un écran qui modifierait la partie autrement casserait les rediffusions et leur
  vérification.
- **Fidélité tracée** : une fonction qui reproduit une règle d'origine cite sa fiche et
  l'adresse du code machine en commentaire (ex. « regles/02, 0x8573 »).
- **Bug corrigé = écart documenté** : la correction cite le numéro du bug de la fiche et a
  son test, qui échouerait avec le comportement d'origine.
- **Difficulté** : les préréglages ne modifient que des paramètres du cœur (pas de code
  conditionnel dispersé) ; `PreReglageOrigine` reproduit le jeu d'origine.

## Réglages

**Deux éditions, imposées par l'affichage** (`cmd/moria`, `Application.AvecRegles`) : la
fenêtre joue le **Remaster** (vue première personne, races, classes, talents, usure), le
terminal l'**Origine 1986** (le jeu de 1986, bugs corrigés, en français, à la difficulté
d'origine). Les règles ne s'écrivent pas dans `reglages.json`. L'Origine 1986 ne garde que
ses touches et le choix de l'affichage, sans crédits au menu ; elle a son journal des défis
(`defis-origine.json`) et son dossier de rediffusions (`rediffusions-origine/`), et chaque
édition ne liste que ses propres parties. Chaque règle a ses tables de scores
(`Reglages.CodeScores` : `scores.json` pour l'Origine 1986, `scores-remaster.json`,
`scores-remaster-facile.json`…).

Numéros du menu `R` : en Remaster, 1 langue, 2 difficulté, 3 touches, 4 affichage, 5 détails,
6 animations, 7 cathodique, 8 musique, 9 bruitages, 0 tutoriel ; en Origine 1986, 1 touches,
2 affichage.

| Réglage | Où | Effet |
|---|---|---|
| Langue | Remaster : menu `R` → 1 ; variable `MORIA_LANGUE` | catalogue de `internal/langue` (`fr`, `en` ; une clé non traduite retombe sur le français). Les réponses O/N (`touche.oui`, `touche.non` : Y/N en anglais), les lettres du menu d'accueil (`touche.menu.*` : E S J F R, en anglais E S P Q O) et le pluriel des nombres (`pluriel.zero` : « 0 pièce », « 0 gold pieces ») suivent la langue. |
| Usure de l'équipement | menu `R` → 2 → 5 | Remaster seulement : l'équipement s'use et se répare chez le marchand (`docs/regles/07-races-classes.md` §5) ; active par défaut (`Reglages.SansUsure` la coupe). Gardée par la création du héros (`jeu.Creation.Usure`) et ses rediffusions ; les scores restent ceux de la difficulté choisie. |
| Difficulté | Remaster : menu `R` → 2 | `jeu.Difficulte`, quatre leviers en % de l'original (voir ci-dessous) ; la table des scores est celle de la difficulté choisie, qu'elle nomme en titre. Une table illisible annule le choix (le jeu doit toujours redémarrer). Les dégâts des potions, parchemins, anneaux et chutes ne suivent pas le levier « Dégâts reçus ». |
| Affichage | menu `R` → 4 (Origine : 2) ; options `--fenetre`, `--terminal` | fenêtre Ebitengine (par défaut, Remaster) ou terminal (Origine 1986) ; pris en compte au lancement suivant (les options priment sur le réglage). |
| Détails | menu `R` → 5 | panneau de la fenêtre seulement : jauges de nourriture et d'eau, effets actifs, noms des monstres en vue (panneau et bulles). Désactivé par défaut : l'original ne donne pas ces informations. Le terminal l'ignore. |
| Animations | menu `R` → 6 | fenêtre seulement : complètes (par défaut), réduites (ni tremblement, ni éclat, ni rougeur, ni étincelles, ni vacillement de la torche) ou aucune (seuls les chiffres de dégâts et d'or restent, immobiles). |
| Cathodique | menu `R` → 7 | fenêtre seulement : filtre « écran cathodique » (shader Kage : courbure, lignes de balayage, lueur, coins sombres), désactivé par défaut. |
| Musique, Bruitages | menu `R` → 8, 9 | fenêtre seulement : volume de 0 (muet) à 100 %, par pas de 20 (60 et 80 % par défaut) ; le fond sonore des niveaux suit les bruitages. Toujours écrits dans le fichier : 0 est un choix. |
| Tutoriel | Remaster : menu `R` → 0 ; `Reglages.TutorielVu` | à la première partie du Remaster (hors rediffusions), cinq bulles qui attendent chacune un geste : marcher, tourner, ouvrir le sac, ouvrir la carte, un dernier conseil (Entrée le referme) ; Tab le passe. Aucune commande jouée (`ecrans/tutoriel.go`, `Panneau.Tutoriel`, bulle dessinée par `hud.go`). Vu ou passé, il est retenu ; le réglage le remet pour la prochaine partie. |
| Touches | menu `R` → 3 (Origine : 1) | `reglages.Actions` : quatre directions et vingt et une commandes de partie. Une touche prise ou réservée (espace, `*`, Ctrl, hors ASCII imprimable) est refusée ; `0` rétablit les touches d'origine. Fixes : flèches, `*` (inventaire et listes), commandes Ctrl (^S ^V ^G ^P ^H ^T ^F), réponses aux questions. Touches changées → `?` montre la liste des touches actuelles au lieu de l'aide d'origine. |
| Commandes du Remaster | menu `R` → 3 ; `reglages.ActionsRemaster`, `Reglages.TouchesRemaster` | jeu de touches à part, ZQSD par défaut (lettres sans casse) : Z/S avancer, reculer ; Q/D pas de côté ; E « agir » (escalier de la case, magasin) ; I inventaire ; M carte ; T lancer ; F baguette ; R attendre ; C fiche ; H commandes. Fixes : ← → tournent, ↑ ↓ avancent et reculent, Échap ouvre la pause (reprendre, commandes, réglages, abandonner), `*` l'inventaire. Le cœur ne reçoit que des pas absolus (`vuePartie.pas`) : rediffusions inchangées. Une direction demandée (lancer, baguette) se donne aussi par ZQSD, depuis le regard. |

**Leviers de difficulté** (`internal/jeu/difficulte.go`). À 100 %, chaque formule rend la valeur
d'origine sans tirer un nombre de plus : Origine est le jeu d'origine graine pour graine
(test `TestDifficulte_origine_rejoue_la_meme_partie`).

| Levier | Agit sur | Facile | Origine | Difficile |
|---|---|---|---|---|
| Apparitions | chance de chaque espèce ordinaire (0x3544) | 50 % | 100 % | 150 % |
| Dégâts reçus | coups des monstres, souffle du dragon, pièges (un coup qui porte coûte au moins 1 PV) | 75 % | 100 % | 125 % |
| Nourriture et eau | rations, fontaines, potions nourrissante et désaltérante, eau de toute potion | 150 % | 100 % | 75 % |
| Régénération | période entre deux PV regagnés, divisée par le levier (agit aussi aux niveaux 14 et 15) | 200 % | 100 % | 50 % |

Personnalisée : chaque levier de 25 à 300 %, par pas de 25. La faim se règle par ce que
rapportent repas et boissons, pas par son rythme : les apparitions sont cadencées sur le
compteur de nourriture (regles/04), ralentir la faim ralentirait aussi les monstres.

## Fenêtre

- **Canevas fixe** de 2528 × 1408 pixels (79 tuiles de 32 de large ; 25 lignes de 32 pour
  l'écran de l'original, 19 pour le panneau), aux proportions d'un écran 16:9, mis à
  l'échelle de la fenêtre sans déformation ; recalculé seulement quand l'écran change (ou le
  défilement du journal, ou la place du menu).
- **Mise en page par ligne** (`plan.go`) : un écran sans tuile (menu, fiche, manuel, listes)
  est une grille de texte 80 × 25 centrée dans le canevas ; en partie, une ligne qui porte
  des tuiles est en cases carrées, une ligne sans tuile (messages, barre d'état, ligne
  effacée) en texte serré.
- **Panneau** (`panneau.go`), sous la carte pendant une partie : journal à gauche (la molette
  le fait défiler), PV, faim, soif, équipement, et avec Détails jauges, effets et monstres en
  vue au centre ; sac à droite, en une à trois colonnes, objets portés en jaune. Texte
  tronqué : la bulle de survol le montre en entier ; sur la carte, la bulle nomme la case.
- **Animations** (`animation.go`) : les écrans traduisent les événements d'une commande en un
  lot numéroté (`ecrans.Animation`, en cases d'écran, déjà filtré : un monstre invisible ou
  hors de vue n'est jamais animé, un mort s'efface sous l'apparence dessinée). La fenêtre
  joue chaque lot une fois, par-dessus le canevas : glissés d'une case (100 ms), éclat et
  chiffre de dégâts, coups dans le vide, tremblement et bords rouges quand le joueur est
  touché, projectiles, or qui scintille, téléportation, fondu au noir d'un niveau à l'autre.
  Rien ne retient le clavier : un nouveau lot coupe le précédent.
- **Lumière** (`lumiere.go`) : ombre sur les cases connues mais hors de vue, pénombre croissante
  avec la distance, lueur chaude qui vacille autour du joueur ; deux petites images (une case
  = un pixel) agrandies avec un filtre linéaire. Le panneau est un calque à part, dessiné
  après la lumière.
- **Filtre cathodique** (`cathodique.go`) : appliqué à l'image finale quand le réglage le demande.
- **Poupée** (`poupee.go`, pièces dans `poupee/`, CC0, `poupee/SOURCES.md`) : corps de la race,
  cape, armure, gantelets (une seule image : leur type resterait secret), heaume, arme en
  main, superposés ; elle remplace la tuile du joueur sur la carte, glissés compris.
- **Menus du Remaster** (`ecrans/accueil.go`, `fenetre/menu3d.go`) : le menu d'accueil et la
  pause sont des `ecrans.Accueil` (titre, entrées, choix, aide) joints à l'écran, que la
  fenêtre dessine en grand ; ↑ ↓ et Entrée, un clic sur une entrée (`ClicMenu`), et au menu
  d'accueil les lettres d'origine comme raccourcis. L'écran garde le texte d'origine dessous.
  Le menu d'accueil, comme tous les écrans de texte (réglages, scores, crédits, création…),
  se pose sur un couloir rendu par le moteur de la vue (`sceneCouloir`, caméra qui avance et
  change de décor à chaque tour, après un fondu ; tout dépend du numéro de l'image) ; les
  écrans de texte dans une carte sombre au liseré doré. La pause se pose sur la vue de la
  partie, figée et assombrie. Le terminal garde le menu de 1986.
- **Écran d'inventaire** (`inventaire.go`) : quand l'écran « i » porte un `ecrans.Inventaire`,
  la fenêtre dessine, au lieu de la liste de l'original (que garde le terminal), trois cartes :
  la fiche du personnage (poupée en grand, emplacements), le sac en grille (cases réduites
  quand il est plein) et la zone « abandonner au sol », et le détail de l'objet choisi (grande
  icône, nom entier, actions avec leurs touches, cliquables) ; la barre d'état en haut. Au
  clavier (Remaster, `inventaireRemaster`) : flèches ou touches de marche pour choisir
  (`Inventaire.Choix`, grille de `ColonnesSacInventaire`), Entrée ou « agir » pour la
  première action, 1 à 9 pour les autres, I ou Échap pour revenir ; chaque action rejoue les
  touches de l'original (`executer`). Glisser
  un objet devient la touche `Glisser` (lettre, cible : personnage, sac ou sol) ; les écrans
  la rejouent comme les touches du clavier (`ecrans/inventaire.go`) : sur le personnage,
  brandir, revêtir, enfiler, boire, manger ou lire ; vers le sac, enlever ou ôter ; au sol,
  abandonner. Un clic ouvre le menu d'actions, ou répond à « Quel objet ? ».
- **Souris** : un clic sur un objet ouvre le menu de ses actions (ou répond à « Quel objet ? ») ;
  choisir une action (clic ou chiffre) revient à taper sa touche puis la lettre de l'objet.
  La fenêtre ne fait que traduire le clic en touche ; les écrans décident.
- **Tuiles** : une image par espèce *affichée*, par catégorie d'objet (jamais par type : ce
  serait identifier), par terrain ; carte révélée mais jamais vue teintée de vert, comme le
  vert clair de l'original. Provenance : `internal/affichage/fenetre/images/SOURCES.md`.
- **Clavier** : caractères dans la disposition du joueur (AZERTY compris), Ctrl+lettre = code
  1..26 comme ReadKey (AltGr exclu), flèches et effacement répétés quand on les tient.
- **Son** (`sons.go` choisit, `audio.go` joue ; fichiers dans `sons/` et `musique/`, provenance
  et licences dans leurs `SOURCES.md`, auteurs aussi à l'écran des crédits, menu `C`) :
  - bruitages tirés des lots d'animations, donc de ce que le joueur voit ; un lot ne sonne
    qu'une fois, chaque genre une fois par lot, les variantes alternent selon le numéro du
    lot (aucun hasard). Pas muets ; morsure pour les araignées ; cotte de mailles sous les
    coups quand le héros porte une armure ; un bruit par famille d'arme et d'équipement.
    Dans l'inventaire, l'objet glissé sonne aussitôt (`Inventaire.Lot`, `Animations`) ;
  - musique selon le moment que l'écran annonce (`ecrans.Rendu.Musique` : menu, niveau,
    mort, victoire) : trois paliers de niveaux qui s'assombrissent, puis le repaire de
    Morgoth ; fondu d'une liste à l'autre ; un fond sonore en boucle sous la musique des
    niveaux. Le terminal est muet.
- **Vue première personne** (toujours, en Remaster ; `ecrans/vue3d.go` pour les
  touches, `fenetre/vue3d.go` pour le rendu, `decors.go` pour les textures, `anim3d.go` pour les
  animations, `mains3d.go` pour les mains, `hud.go` pour l'interface, `ecrans/carte.go` pour
  la carte) :
  - lancer de rayons sur le processeur (632 × 352, agrandi quatre fois : tout le canevas) ;
    sol, plafond et murs se calculent en parallèle, ligne par ligne et colonne par colonne
    (`enParallele` : le résultat ne dépend pas du découpage ; `BenchmarkRendu3D`, environ
    4 ms l'image). La focale est liée à la largeur (`focale3D`) : changer le format de la
    vue ne l'étire pas ;
  - par-dessus, l'interface (`hud.go`) : les messages en haut à gauche (la ligne en cours,
    puis les trois précédentes qui s'estompent, `Panneau.Journal`), la mini-carte en haut à
    droite (centrée sur le héros, tournée pour que le regard pointe vers le haut, par quarts
    de tour ; tuiles de la carte pour l'escalier, le magasin, l'eau et la trappe ; monstres en
    rouge, objets en or ; le nord sur le cadre), en bas la jauge des points de vie, la barre
    d'état de l'original et le rappel des touches. Ni panneau, ni curseur, ni bulles ;
  - **carte du niveau** (M, `Panneau.Carte`) : la vue de partie de l'original, en tuiles et
    éclairée par la torche, avec titre, légende illustrée et touche de retour à la place du
    panneau ; la partie est figée tant qu'elle est ouverte ;
  - la scène vient des tuiles de l'écran : on ne voit que ce que la carte montrerait. Une case
    jamais vue n'est ni mur ni sol connu : sol et plafond s'y prolongent dans une brume qui
    s'épaissit à chaque case traversée (rien n'y trahit la forme des lieux). Murs de deux cases de haut, yeux près du sol, sol à 2 × 2
    dalles par case, escalier, eau, magasin, trappe et piège posés au sol, monstres et objets
    debout ;
  - le regard est un état de l'affichage : `↑` avance, `↓` recule, `←` `→` tournent sans
    commande ; la partie ne reçoit que des pas absolus, d'où des rediffusions inchangées ;
  - quatre décors selon la profondeur (`decors/`, provenance dans `SOURCES.md`), chacun
    avec ses variantes choisies par hachage de la case (aucun tirage) : près de la moitié
    des cases, des plaques de 3 × 3, rotation du sol et du plafond, miroir des murs ; lueur
    rouge chez Morgoth. La caméra glisse d'une case à l'autre en neuf images ;
  - le lot d'animations de la carte est rejoué dans la vue : monstres qui glissent, pâlissent
    ou s'illuminent sous les coups, projectiles et sorts qui filent, débris, chiffres au-dessus
    des monstres (au milieu de l'écran pour ce qui vise le joueur), éclair de téléportation
    et de souffle ; tremblement, bords rouges et fondu au noir restent ceux de la carte ;
  - les mains du héros par-dessus : l'arme portée à droite, la torche à gauche, modèles 3D
    rendus en pixel art par Blender (`fenetre/mains/`, script `mains.py`, une image par arme
    de la poupée, aux couleurs de sa pièce). Peau et manche y sont grises, teintées d'après
    une image de zones : peau selon la race ou les gantelets, manche selon l'armure. Le bras
    se déplace, le poing et l'arme tournent autour du poing. Elles balancent pendant un pas,
    frappent, tressaillent, lancent ; la droite descend et remonte quand on manie une arme,
    la gauche montre tout autre objet utilisé ; les réglages d'animation s'y appliquent comme
    sur la carte.
- **Fermeture** : fermer la fenêtre rend Fermeture aux écrans, qui finissent proprement.

## Stratégie de test

- Tests table-driven, graine fixe, `go test -race -cover ./...` ; ≥ 80 % sur `internal/jeu`.
- Sous `-race` (environ cent fois plus lent), les tests de propriété réduisent leur nombre de
  graines (`sousRace`, fichiers `race_*_test.go`) ; la propriété complète tourne sans `-race`.
- **Parties au hasard** : `TestParties_au_hasard` joue des milliers de commandes tirées au
  hasard sur 120 graines (aucune panique, jamais dans un mur, toute question a sa réponse).
- **Faisabilité des niveaux** : test de propriété sur des milliers de graines. Dans chaque
  niveau, le joueur, les deux escaliers, les objets et les monstres uniques doivent être
  joignables, chute par trappe comprise (le bug d'origine est décrit dans `regles/01`).
- **Rediffusions et défi** : la console de test figure un délai écoulé par une touche nulle
  (`delais(n)`) ; une partie jouée puis relue doit se vérifier, un fichier retouché non.
- Une règle douteuse se vérifie sur l'original avec le banc DOSBox-X ; le résultat va dans la
  fiche (« vérifié en jeu »).

## Anti-patterns à éviter

- ❌ `math/rand`, `time.Now()` ou une lecture de fichier dans `internal/jeu`.
- ❌ Un texte affiché au joueur écrit en dur dans le code.
- ❌ Un affichage qui déduit ce que montre une case de carte depuis l'état du cœur ou depuis son caractère : il lit la `Tuile` que les écrans y ont posée (« L » est le Loup comme Carcharoth).
- ❌ Une action de souris qui appelle le cœur par un autre chemin que les touches : la partie
  jouée à la souris doit rester celle du clavier (`TestClic_menu_equivaut_aux_touches`).
- ❌ Une animation qui montre ce que la carte cache (monstre invisible, case jamais vue) : les
  écrans filtrent les événements avant de les confier à l'affichage.
- ❌ Lire `Touche.Car` comme un caractère sans vérifier `Speciale == Aucune` : un clic porte
  la lettre de l'objet dans `Car`.
- ❌ « Améliorer » une règle d'origine sans qu'elle soit un bug documenté ou une option de difficulté.
- ❌ Une touche de commande de partie écrite en dur dans un affichage : elle passe par
  `reglages.Actions` (sinon le remappage l'ignore).
- ❌ Un levier de difficulté qui, à 100 %, change une valeur ou tire un nombre au hasard de
  plus ou de moins : Origine doit rester le jeu d'origine graine pour graine.
- ❌ Modifier un fichier de `legacy/` ou retirer `.gitattributes`.
- ❌ Piloter DOSBox-X au premier plan (SendKeys, capture du bureau visible).

## Dépendances externes

| Dépendance | Usage |
|---|---|
| `github.com/gdamore/tcell/v2` | Affichage terminal multiplateforme (V1) |
| `github.com/hajimehoshi/ebiten/v2` | Affichage en fenêtre (Ebitengine) ; police dessinée par son `text/v2` ; son par son paquet `audio` et `audio/vorbis`, qui amènent `ebitengine/oto/v3` (sortie audio), `jfreymuth/oggvorbis` et `jfreymuth/vorbis` (décodage), `jfreymuth/pulse` (PulseAudio sous Linux), toutes indirectes |
| DOSBox-X (local, `_outils/`) | Banc d'observation du jeu d'origine, non versionné |
