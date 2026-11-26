package ecrans

// Touche est une touche lue : un caractère (Ctrl+lettre = code 1..26, comme ReadKey) ou une
// touche spéciale.
type Touche struct {
	Car      rune
	Speciale Speciale
}

// Speciale désigne une touche sans caractère.
type Speciale uint8

// Touches spéciales reconnues.
const (
	Aucune Speciale = iota
	FlecheHaut
	FlecheBas
	FlecheGauche
	FlecheDroite
	Entree
	Effacement
	Echap
	Fermeture // fenêtre fermée ou terminal perdu : quitter proprement
)

// Console montre un écran et lit les touches. Chaque affichage en réalise une (terminal
// tcell, fenêtre Ebitengine) ; les tests utilisent un double qui rejoue une suite de touches.
type Console interface {
	Montrer(e *Ecran)
	Touche() Touche
}
