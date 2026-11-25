package terminal

import (
	"fmt"

	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
)

// reglages affiche l'écran des réglages du remaster : la langue, pour l'instant. Le choix
// est enregistré tout de suite et s'applique aussitôt.
func (a *Application) reglages() error {
	r := reglages.Charger(a.cheminReglages)
	e := a.e
	e.ClrScr()
	e.GotoXY(30, 5)
	e.Ecrire(a.texte("reglages.titre"))
	e.GotoXY(10, 8)
	e.Ecrire(a.texte("reglages.langue"))
	for i, code := range langue.Langues {
		cat, err := langue.Charger(code)
		if err != nil {
			return err
		}
		marque := " "
		if code == r.Langue {
			marque = "►"
		}
		e.GotoXY(12, 10+i)
		e.Ecrire(fmt.Sprintf("%s %d  %s", marque, i+1, cat.Texte("langue.nom")))
	}
	e.GotoXY(10, 20)
	e.Ecrire(a.texte("reglages.aide"))
	k := a.touche()
	i := int(k.Car - '1')
	if i < 0 || i >= len(langue.Langues) {
		return nil
	}
	r.Langue = langue.Langues[i]
	cat, err := langue.Charger(r.Langue)
	if err != nil {
		return err
	}
	a.cat = cat
	return r.Enregistrer(a.cheminReglages)
}
