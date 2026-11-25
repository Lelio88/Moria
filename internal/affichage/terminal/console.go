package terminal

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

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

// Console montre un écran et lit les touches. TCell la réalise ; les tests utilisent un
// double qui rejoue une suite de touches.
type Console interface {
	Montrer(e *Ecran)
	Touche() Touche
}

// TCell est la console tcell.
type TCell struct {
	s tcell.Screen
}

// OuvrirTCell prend le terminal ; Fermer le rend.
func OuvrirTCell() (*TCell, error) {
	s, err := tcell.NewScreen()
	if err != nil {
		return nil, fmt.Errorf("terminal : %w", err)
	}
	if err := s.Init(); err != nil {
		return nil, fmt.Errorf("terminal : %w", err)
	}
	s.SetStyle(tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack))
	s.Clear()
	return &TCell{s: s}, nil
}

// Fermer rend le terminal dans son état d'origine.
func (c *TCell) Fermer() { c.s.Fini() }

var styles = [...]tcell.Style{
	Blanc:     tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack).Bold(true),
	VertClair: tcell.StyleDefault.Foreground(tcell.ColorLime).Background(tcell.ColorBlack),
	FondVert:  tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorGreen).Bold(true),
}

// Montrer recopie l'écran en mémoire dans le terminal.
func (c *TCell) Montrer(e *Ecran) {
	for y := 1; y <= Lignes; y++ {
		for x := 1; x <= Colonnes; x++ {
			k := e.Case(x, y)
			c.s.SetContent(x-1, y-1, k.Car, nil, styles[k.Couleur])
		}
	}
	x, y := e.Curseur()
	c.s.ShowCursor(x-1, y-1)
	c.s.Show()
}

// Touche attend une touche.
func (c *TCell) Touche() Touche {
	for {
		switch ev := c.s.PollEvent().(type) {
		case nil:
			return Touche{Speciale: Fermeture}
		case *tcell.EventResize:
			c.s.Sync()
		case *tcell.EventKey:
			if t, ok := traduire(ev); ok {
				return t
			}
		}
	}
}

func traduire(ev *tcell.EventKey) (Touche, bool) {
	switch ev.Key() {
	case tcell.KeyUp:
		return Touche{Speciale: FlecheHaut}, true
	case tcell.KeyDown:
		return Touche{Speciale: FlecheBas}, true
	case tcell.KeyLeft:
		return Touche{Speciale: FlecheGauche}, true
	case tcell.KeyRight:
		return Touche{Speciale: FlecheDroite}, true
	case tcell.KeyEnter:
		return Touche{Speciale: Entree}, true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return Touche{Speciale: Effacement}, true
	case tcell.KeyEscape:
		return Touche{Speciale: Echap}, true
	case tcell.KeyRune:
		return Touche{Car: ev.Rune()}, true
	}
	if k := ev.Key(); k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ {
		return Touche{Car: rune(k - tcell.KeyCtrlA + 1)}, true
	}
	return Touche{}, false
}
