package ecrans

import (
	"fmt"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// Clics de souris sur le panneau (fenêtre). Un clic ne décide d'aucune règle : il rejoue
// les touches qu'aurait tapées le joueur. Pendant une question d'objet (« Quel objet ? »),
// cliquer un objet répond par sa lettre ; sinon le clic ouvre le menu de ses actions, et
// choisir une action revient à taper sa touche, puis la lettre de l'objet si la partie la
// demande. Une partie jouée à la souris est donc la même qu'au clavier, à graine égale.

// actionsCommunes : proposées pour tout objet (la partie refuse ce qui ne se peut pas, avec
// le message de l'original).
var actionsCommunes = []string{"lancer", "laisser", "renommer"}

// actionsPour : les actions du menu d'un objet, la plus probable d'abord.
func (v *vuePartie) actionsPour(o *jeu.Objet) []string {
	var propres []string
	porte := v.porte(o)
	switch o.Categorie {
	case jeu.CatNourriture:
		propres = []string{"manger"}
	case jeu.CatPotion:
		propres = []string{"boire"}
	case jeu.CatParchemin:
		propres = []string{"lire"}
	case jeu.CatBaguette:
		propres = []string{"baguette"}
	case jeu.CatArme:
		if !porte {
			propres = []string{"brandir"}
		}
	case jeu.CatArmure:
		propres = []string{"revetir"}
		if porte {
			propres = []string{"enlever"}
		}
	case jeu.CatAnneau:
		propres = []string{"enfiler"}
		if porte {
			propres = []string{"oter_anneau"}
		}
	}
	return append(propres, actionsCommunes...)
}

// cliquer traite un clic sur l'objet de lettre l.
func (v *vuePartie) cliquer(l rune) {
	switch v.p.Question() {
	case jeu.QuestionObjet, jeu.QuestionAbandonForce:
		v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: l})
		return
	case jeu.AucuneQuestion:
	default:
		return // direction, doigt, nom… : un objet n'y répond pas
	}
	o := v.objetDe(l)
	if o == nil {
		return
	}
	actions := v.actionsPour(o)
	v.menu = v.menuDe(o, l)
	v.redessiner()
	k := v.a.touche()
	v.menu = nil
	switch {
	case k.Speciale == ClicMenu && k.Rang >= 0 && k.Rang < len(actions):
		v.executer(actions[k.Rang], o)
	case k.Speciale == Aucune && k.Car >= '1' && int(k.Car-'1') < len(actions):
		v.executer(actions[k.Car-'1'], o)
	case k.Speciale == ClicObjet:
		v.cliquer(k.Car)
	}
}

// menuDe : le menu des actions de l'objet o, de lettre l.
func (v *vuePartie) menuDe(o *jeu.Objet, l rune) *Menu {
	actions := v.actionsPour(o)
	entrees := make([]string, len(actions))
	for i, a := range actions {
		entrees[i] = fmt.Sprintf("%d  %s", i+1, v.a.texte(langue.Cle("action."+a)))
	}
	return &Menu{Lettre: l, Entrees: entrees}
}

// executer joue l'action choisie au menu sur l'objet o, comme au clavier.
func (v *vuePartie) executer(action string, o *jeu.Objet) {
	switch action {
	case "enlever":
		v.jouer(jeu.Commande{Type: jeu.CmdEnlever})
		if v.p.Question() == jeu.QuestionPiece {
			v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: v.pieceDe(o)})
		}
	case "oter_anneau":
		v.jouer(jeu.Commande{Type: jeu.CmdOterAnneau})
		if k := v.doigtDe(o); k > 0 && v.p.Question() == jeu.QuestionDoigt {
			v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: rune('0' + k)})
		}
	default:
		v.agir(action)
		if v.p.Question() == jeu.QuestionObjet {
			v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: v.lettreDe(o)})
		}
	}
}

// pieceDe : la lettre de la pièce d'armure portée o (a, h, c, g de 0x9F40).
func (v *vuePartie) pieceDe(o *jeu.Objet) rune {
	eq := v.p.Equipement()
	switch o {
	case eq.Heaume:
		return 'h'
	case eq.Cape:
		return 'c'
	case eq.Gantelets:
		return 'g'
	}
	return 'a'
}

// doigtDe : le doigt qui porte l'anneau o, 0 s'il n'est pas porté.
func (v *vuePartie) doigtDe(o *jeu.Objet) int {
	eq := v.p.Equipement()
	for k := 1; k < len(eq.Anneaux); k++ {
		if eq.Anneaux[k] == o {
			return k
		}
	}
	return 0
}
