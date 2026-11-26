// Package ecrans contient les écrans du remaster (menu, nom, création, partie, fiche, aide,
// manuel, fin, scores, réglages), communs aux deux affichages : ils dessinent dans l'écran
// 80 × 25 de l'original et lisent les touches par une Console.
//
// Choix non évidents :
//   - L'écran est d'abord un modèle en mémoire (Ecran) qui imite l'unité Crt de Turbo
//     Pascal : GotoXY 1-based, Write à la position du curseur, ClrEol. Les procédures
//     d'affichage de l'original (regles/05 §3) se recopient ainsi telles quelles et se
//     testent sans terminal ni fenêtre ; chaque affichage ne fait que recopier le modèle.
//   - Les écrans pilotent le cœur (internal/jeu) par des commandes et lisent son état ; ils
//     ne décident d'aucune règle. Les textes viennent tous de internal/langue.
//
// Invariants : rien n'est écrit hors des 80 × 25 cases (l'original faisait défiler l'écran
// en écrivant la case (80, 25), regles/05 B14 et B15) ; ce paquet n'importe aucune
// bibliothèque de rendu (ni tcell, ni Ebitengine).
//
// Usage :
//
//	app := ecrans.NouvelleApplication(console, cat, cheminScores, graine)
//	app.AvecReglages(cheminReglages)
//	err := app.Lancer()
package ecrans

// Dimensions de l'écran texte de l'original.
const (
	Colonnes = 80
	Lignes   = 25
)

// Couleur d'une case (palette de l'unité Crt réduite à ce que le jeu utilise).
type Couleur uint8

// Couleurs utilisées.
const (
	Blanc     Couleur = iota // TextColor(15), la couleur du jeu
	VertClair                // carte révélée par le parchemin (couleur 10)
	FondVert                 // bandeau de la fiche de personnage (TextBackground 2)
)

// Cellule est une case de l'écran. Tuile n'est renseignée que sur la carte (tuiles.go).
type Cellule struct {
	Car     rune
	Couleur Couleur
	Tuile   Tuile
}

// Ecran est l'écran en mémoire, à la manière de Crt.
type Ecran struct {
	cases   [Lignes][Colonnes]Cellule
	x, y    int // curseur 1-based
	couleur Couleur
	panneau *Panneau // panneau de la partie (panneau.go), effacé par ClrScr
	rendu   Rendu    // réglages d'affichage (animations.go), joints à chaque écran montré
	// inventaire : l'écran « i » vu par la fenêtre (inventaire.go), effacé par ClrScr
	inventaire *Inventaire
	// accueil : un menu du Remaster vu par la fenêtre (accueil.go), effacé par ClrScr
	accueil *Accueil
}

// NouvelEcran renvoie un écran effacé, curseur en (1, 1).
func NouvelEcran() *Ecran {
	e := &Ecran{}
	e.ClrScr()
	return e
}

// ClrScr efface l'écran et ramène le curseur en (1, 1).
func (e *Ecran) ClrScr() {
	for y := range e.cases {
		for x := range e.cases[y] {
			e.cases[y][x] = Cellule{Car: ' '}
		}
	}
	e.x, e.y = 1, 1
	e.panneau = nil
	e.inventaire = nil
	e.accueil = nil
}

// AvecPanneau joint à l'écran le panneau de la partie. Le panneau n'est plus modifié
// ensuite : l'affichage peut le garder tel quel.
func (e *Ecran) AvecPanneau(p *Panneau) { e.panneau = p }

// Panneau renvoie le panneau joint à l'écran, ou nil (hors partie, écran effacé).
func (e *Ecran) Panneau() *Panneau { return e.panneau }

// Rendu renvoie les réglages d'affichage en cours (animations, filtre cathodique).
func (e *Ecran) Rendu() Rendu { return e.rendu }

// GotoXY place le curseur (colonne x, ligne y, 1-based).
func (e *Ecran) GotoXY(x, y int) {
	e.x, e.y = min(max(x, 1), Colonnes), min(max(y, 1), Lignes)
}

// Couleur choisit la couleur des écritures suivantes.
func (e *Ecran) Couleur(c Couleur) { e.couleur = c }

// Ecrire écrit s au curseur ; arrivé en colonne 80, il passe à la ligne suivante comme
// Crt, mais ne fait jamais défiler l'écran.
func (e *Ecran) Ecrire(s string) {
	for _, r := range s {
		if e.y > Lignes {
			return
		}
		e.cases[e.y-1][e.x-1] = Cellule{Car: r, Couleur: e.couleur}
		e.x++
		if e.x > Colonnes {
			e.x = 1
			e.y++
		}
	}
	e.y = min(e.y, Lignes)
}

// EcrireTuile écrit le caractère r au curseur, comme Ecrire, en notant ce que la case
// représente sur la carte.
func (e *Ecran) EcrireTuile(r rune, t Tuile) {
	x, y := e.x, e.y
	e.Ecrire(string(r))
	e.cases[y-1][x-1].Tuile = t
}

// WriteLn passe au début de la ligne suivante.
func (e *Ecran) WriteLn() {
	e.x = 1
	e.y = min(e.y+1, Lignes)
}

// ClrEol efface du curseur à la fin de la ligne.
func (e *Ecran) ClrEol() {
	for x := e.x; x <= Colonnes; x++ {
		e.cases[e.y-1][x-1] = Cellule{Car: ' '}
	}
}

// Curseur renvoie la position du curseur.
func (e *Ecran) Curseur() (x, y int) { return e.x, e.y }

// Case renvoie la cellule (x, y) 1-based.
func (e *Ecran) Case(x, y int) Cellule { return e.cases[y-1][x-1] }

// Ligne renvoie le texte de la ligne y, espaces de fin compris.
func (e *Ecran) Ligne(y int) string {
	r := make([]rune, Colonnes)
	for x := range r {
		r[x] = e.cases[y-1][x].Car
	}
	return string(r)
}
