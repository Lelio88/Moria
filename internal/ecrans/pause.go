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

// pause ouvre le menu de pause jusqu'à un choix ; Échap reprend. La fenêtre le dessine sur
// la partie figée (Accueil.SurPartie) ; les chiffres 1 à 4 valent aussi.
func (v *vuePartie) pause() {
	e := v.a.e
	fond := func() {
		e.ClrScr()
		e.GotoXY(colTitreReglages, 5)
		e.Ecrire(v.a.texte("pause.titre"))
		for i, c := range choixPause {
			e.GotoXY(colReglages, 8+2*i)
			e.Ecrire(fmt.Sprintf("%d   %s", i+1, v.a.texte(c)))
		}
	}
	entrees := make([]string, len(choixPause))
	for i, c := range choixPause {
		entrees[i] = v.a.texte(c)
	}
	acc := Accueil{Titre: v.a.texte("pause.titre"), Entrees: entrees, Aide: v.a.texte("pause.aide"), SurPartie: true}
	for !v.a.quitter {
		i, k := v.a.choisirAccueil(acc, fond, func(k Touche) bool {
			return k.Speciale == Aucune && k.Car >= '1' && int(k.Car-'1') < len(choixPause)
		})
		if i < 0 && k.Speciale == Aucune {
			i = int(k.Car - '1')
		}
		acc.Choix = max(i, 0)
		switch {
		case i < 0 || i == 0:
			e.ClrScr()
			return
		case i == 1:
			v.aide()
		case i == 2 && v.a.cheminReglages != "":
			if v.err = v.a.reglages(); v.err != nil {
				v.a.quitter = true // comme au menu : une écriture ratée arrête le programme
			}
		case i == 3:
			e.ClrScr()
			if v.confirmer(msgTerminer) {
				v.jouer(jeu.Commande{Type: jeu.CmdAbandonner})
			}
			return
		}
	}
}
