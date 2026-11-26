package fenetre

import (
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Répétition des touches spéciales tenues (flèches, effacement), en images à 60 par seconde.
// Les caractères, eux, sont répétés par le système.
const (
	delaiRepetition      = 24 // 0,4 s avant la première répétition
	intervalleRepetition = 4  // puis 15 par seconde
)

// specialesSurveillees : touches sans caractère, et ce qu'elles valent pour les écrans.
var specialesSurveillees = []struct {
	cle      ebiten.Key
	speciale ecrans.Speciale
	repetee  bool
}{
	{ebiten.KeyArrowUp, ecrans.FlecheHaut, true},
	{ebiten.KeyArrowDown, ecrans.FlecheBas, true},
	{ebiten.KeyArrowLeft, ecrans.FlecheGauche, true},
	{ebiten.KeyArrowRight, ecrans.FlecheDroite, true},
	{ebiten.KeyEnter, ecrans.Entree, false},
	{ebiten.KeyNumpadEnter, ecrans.Entree, false},
	{ebiten.KeyBackspace, ecrans.Effacement, true},
	{ebiten.KeyEscape, ecrans.Echap, false},
	{ebiten.KeyTab, ecrans.Tabulation, false},
}

// saisie : ce que le clavier a produit pendant une image, déjà lu d'Ebitengine.
type saisie struct {
	caracteres []rune // caractères tapés (disposition du clavier respectée)
	speciales  []ecrans.Speciale
	ctrl       []rune // lettres tapées avec Ctrl seul (sans Alt : AltGr vaut Ctrl+Alt)
}

// traduire rend les touches des écrans, dans l'ordre : spéciales, Ctrl+lettre, caractères.
// Ctrl+lettre vaut le code 1..26, comme ReadKey de Turbo Pascal ; les caractères de
// contrôle et DEL éventuellement remontés par le système sont ignorés.
func traduire(s saisie) []ecrans.Touche {
	var out []ecrans.Touche
	for _, sp := range s.speciales {
		out = append(out, ecrans.Touche{Speciale: sp})
	}
	for _, l := range s.ctrl {
		if l >= 'a' && l <= 'z' {
			out = append(out, ecrans.Touche{Car: l - 'a' + 1})
		}
	}
	for _, r := range s.caracteres {
		if r >= ' ' && r != 0x7F {
			out = append(out, ecrans.Touche{Car: r})
		}
	}
	return out
}

// clavier lit Ebitengine à chaque image.
type clavier struct {
	tampon []rune
}

func (c *clavier) lire() []ecrans.Touche {
	var s saisie
	c.tampon = ebiten.AppendInputChars(c.tampon[:0])
	s.caracteres = c.tampon
	for _, k := range specialesSurveillees {
		if appuyee(k.cle, k.repetee) {
			s.speciales = append(s.speciales, k.speciale)
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyControl) && !ebiten.IsKeyPressed(ebiten.KeyAlt) {
		for k := ebiten.KeyA; k <= ebiten.KeyZ; k++ {
			if inpututil.IsKeyJustPressed(k) {
				s.ctrl = append(s.ctrl, lettreDe(k))
			}
		}
		s.caracteres = nil // Ctrl+lettre n'est pas un caractère
	}
	return traduire(s)
}

// appuyee : enfoncée à cette image, ou tenue assez longtemps pour se répéter.
func appuyee(k ebiten.Key, repetee bool) bool {
	d := inpututil.KeyPressDuration(k)
	if d == 1 {
		return true
	}
	return repetee && d > delaiRepetition && (d-delaiRepetition)%intervalleRepetition == 0
}

// lettreDe : la lettre que porte la touche dans la disposition du joueur (Ctrl+A d'un
// clavier AZERTY est la touche Q d'un QWERTY) ; à défaut, la lettre QWERTY.
func lettreDe(k ebiten.Key) rune {
	if nom := strings.ToLower(ebiten.KeyName(k)); utf8.RuneCountInString(nom) == 1 {
		if r, _ := utf8.DecodeRuneInString(nom); r >= 'a' && r <= 'z' {
			return r
		}
	}
	return 'a' + rune(k-ebiten.KeyA)
}
