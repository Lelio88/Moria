package ecrans

import "time"

// Touche est une touche lue : un caractère (Ctrl+lettre = code 1..26, comme ReadKey) ou une
// touche spéciale. Un clic de souris (fenêtre) arrive aussi comme une touche spéciale :
// ClicObjet porte la lettre de l'objet dans Car, ClicMenu le rang de l'entrée dans Rang.
// Les écrans ne lisent Car comme un caractère que si Speciale vaut Aucune.
type Touche struct {
	Car      rune
	Speciale Speciale
	Rang     int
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
	ClicObjet // clic sur un objet du panneau (lettre du sac dans Car)
	ClicMenu  // clic sur une entrée du menu d'actions (rang dans Rang)
	Glisser   // objet glissé à la souris (lettre dans Car, Cible* dans Rang), écran d'inventaire
	Tabulation
)

// Console montre un écran et lit les touches. Chaque affichage en réalise une (terminal
// tcell, fenêtre Ebitengine) ; les tests utilisent un double qui rejoue une suite de touches.
type Console interface {
	Montrer(e *Ecran)
	Touche() Touche
}

// ConsoleMinutee est une console qui sait aussi attendre une touche un temps limité : la
// lecture d'une rediffusion avance seule tant qu'on ne touche à rien. ToucheAvant rend faux
// quand le délai s'écoule sans touche. Une console qui ne la réalise pas lit la rediffusion
// d'une traite.
type ConsoleMinutee interface {
	ToucheAvant(d time.Duration) (Touche, bool)
}
