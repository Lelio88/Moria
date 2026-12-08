// Package terminal est l'affichage texte du remaster : il recopie l'écran 80 × 25 de
// internal/ecrans dans un terminal par tcell (Windows, Linux, macOS) et lui rend les touches.
//
// Choix non évident : il ne contient aucun écran ni aucune règle. Menus, partie et fiches
// vivent dans internal/ecrans, partagés avec la fenêtre ; ce paquet n'est qu'une Console.
//
// Invariant : il n'importe pas l'autre affichage (internal/affichage/fenetre).
package terminal

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

// TCell est la console tcell.
type TCell struct {
	s     tcell.Screen
	delai int // numéro de la dernière attente minutée ; un réveil plus ancien est ignoré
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
	ecrans.Blanc:     tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack).Bold(true),
	ecrans.VertClair: tcell.StyleDefault.Foreground(tcell.ColorLime).Background(tcell.ColorBlack),
	ecrans.FondVert:  tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorGreen).Bold(true),
}

// marges : décalage (colonnes, lignes) qui centre l'écran 80 × 25 dans un terminal de
// largeur × hauteur ; nul quand le terminal est trop petit (l'écran reste en haut à gauche).
func marges(largeur, hauteur int) (int, int) {
	return max((largeur-ecrans.Colonnes)/2, 0), max((hauteur-ecrans.Lignes)/2, 0)
}

// Montrer recopie l'écran en mémoire au centre du terminal ; le reste est noir.
func (c *TCell) Montrer(e *ecrans.Ecran) {
	c.s.Clear() // les marges changent quand la fenêtre est redimensionnée
	dx, dy := marges(c.s.Size())
	for y := 1; y <= ecrans.Lignes; y++ {
		for x := 1; x <= ecrans.Colonnes; x++ {
			k := e.Case(x, y)
			c.s.SetContent(dx+x-1, dy+y-1, k.Car, nil, styles[k.Couleur])
		}
	}
	x, y := e.Curseur()
	c.s.ShowCursor(dx+x-1, dy+y-1)
	c.s.Show()
}

// Touche attend une touche.
func (c *TCell) Touche() ecrans.Touche {
	t, _ := c.attendre(-1)
	return t
}

// ToucheAvant attend une touche au plus d ; faux si le délai est écoulé. Un minuteur poste
// un réveil numéroté dans la file de tcell : le réveil d'une attente déjà finie par une
// touche arrive plus tard et ne compte pas.
func (c *TCell) ToucheAvant(d time.Duration) (ecrans.Touche, bool) {
	c.delai++
	n := c.delai
	minuteur := time.AfterFunc(d, func() { _ = c.s.PostEvent(tcell.NewEventInterrupt(n)) })
	defer minuteur.Stop()
	return c.attendre(n)
}

// attendre lit les événements jusqu'à une touche, ou jusqu'au réveil numéro n.
func (c *TCell) attendre(n int) (ecrans.Touche, bool) {
	for {
		switch ev := c.s.PollEvent().(type) {
		case nil:
			return ecrans.Touche{Speciale: ecrans.Fermeture}, true
		case *tcell.EventResize:
			c.s.Sync()
		case *tcell.EventInterrupt:
			if r, ok := ev.Data().(int); ok && r == n {
				return ecrans.Touche{}, false
			}
		case *tcell.EventKey:
			if t, ok := traduire(ev); ok {
				return t, true
			}
		}
	}
}

func traduire(ev *tcell.EventKey) (ecrans.Touche, bool) {
	switch ev.Key() {
	case tcell.KeyUp:
		return ecrans.Touche{Speciale: ecrans.FlecheHaut}, true
	case tcell.KeyDown:
		return ecrans.Touche{Speciale: ecrans.FlecheBas}, true
	case tcell.KeyLeft:
		return ecrans.Touche{Speciale: ecrans.FlecheGauche}, true
	case tcell.KeyRight:
		return ecrans.Touche{Speciale: ecrans.FlecheDroite}, true
	case tcell.KeyEnter:
		return ecrans.Touche{Speciale: ecrans.Entree}, true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return ecrans.Touche{Speciale: ecrans.Effacement}, true
	case tcell.KeyEscape:
		return ecrans.Touche{Speciale: ecrans.Echap}, true
	case tcell.KeyRune:
		return ecrans.Touche{Car: ev.Rune()}, true
	}
	if k := ev.Key(); k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ {
		return ecrans.Touche{Car: rune(k - tcell.KeyCtrlA + 1)}, true
	}
	return ecrans.Touche{}, false
}
