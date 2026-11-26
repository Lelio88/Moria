package ecrans

import (
	"fmt"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// Menu de pause du Remaster (Échap en partie) : reprendre, revoir les commandes, régler,
// abandonner. La partie est figée tant qu'il est ouvert : Moria se joue au tour par tour,
// rien ne se passe sans commande.
//
// Choix non évident : abandonner passe par la commande d'origine (CmdAbandonner, après la
// même confirmation que « Q » de l'original), la rediffusion la garde donc comme les autres.

// choixPause : les entrées du menu, dans l'ordre (touches 1, 2, 3, 4).
var choixPause = []langue.Cle{"pause.reprendre", "pause.commandes", "pause.reglages", "pause.abandonner"}

// pause ouvre le menu de pause jusqu'à un choix ; Échap reprend.
func (v *vuePartie) pause() {
	e := v.a.e
	for !v.a.quitter {
		e.ClrScr()
		e.GotoXY(colTitreReglages, 5)
		e.Ecrire(v.a.texte("pause.titre"))
		for i, c := range choixPause {
			e.GotoXY(colReglages, 8+2*i)
			e.Ecrire(fmt.Sprintf("%d   %s", i+1, v.a.texte(c)))
		}
		k := v.a.touche()
		switch {
		case k.Speciale == Echap || k.Speciale == Fermeture || k.Car == '1':
			e.ClrScr()
			return
		case k.Car == '2':
			v.aide()
		case k.Car == '3' && v.a.cheminReglages != "":
			if v.err = v.a.reglages(); v.err != nil {
				v.a.quitter = true // comme au menu : une écriture ratée arrête le programme
			}
		case k.Car == '4':
			e.ClrScr()
			if v.confirmer(msgTerminer) {
				v.jouer(jeu.Commande{Type: jeu.CmdAbandonner})
			}
			return
		}
	}
}
