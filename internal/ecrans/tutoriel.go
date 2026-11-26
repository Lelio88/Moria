package ecrans

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/langue"
)

// Tutoriel du Remaster : à la première partie (Reglages.TutorielVu), cinq bulles qui
// attendent chacune un geste : marcher, tourner, ouvrir le sac, ouvrir la carte, puis un
// dernier conseil (Entrée le referme). Tab le passe à tout moment. Il ne joue aucune
// commande : la partie et sa rediffusion sont celles qu'on aurait jouées sans lui.
//
// Invariant : les touches citées sont les touches actuelles (remappables) ; une
// rediffusion relue ne montre pas le tutoriel.

// Tutoriel : la bulle en cours, vue par la fenêtre.
type Tutoriel struct {
	Titre, Texte, Aide string
}

// etapesTutoriel : nombre de bulles.
const etapesTutoriel = 5

// tutoriel : la bulle de l'étape en cours, ou nil.
func (v *vuePartie) tutoriel() *Tutoriel {
	if v.tuto < 1 || v.tuto > etapesTutoriel {
		return nil
	}
	t := v.a.texte
	k := func(action string) any { return strings.ToUpper(string(v.a.r.Touche(action))) }
	var texte string
	switch v.tuto {
	case 1:
		texte = fmt.Sprintf(t("tuto.1"), k("avancer"), k("reculer"), k("pas_gauche"), k("pas_droite"))
	case 2:
		texte = t("tuto.2")
	case 3:
		texte = fmt.Sprintf(t("tuto.3"), k("inventaire"), k("inventaire"))
	case 4:
		texte = fmt.Sprintf(t("tuto.4"), k("carte"))
	case 5:
		texte = fmt.Sprintf(t("tuto.5"), k("agir"))
	}
	aide := t("tuto.passer")
	if v.tuto == etapesTutoriel {
		aide = t("tuto.fin")
	}
	return &Tutoriel{Titre: fmt.Sprintf(t("tuto.titre"), v.tuto, etapesTutoriel), Texte: texte, Aide: aide}
}

// suivreTutoriel : le geste k fait-il passer à la bulle suivante ? Tab passe tout.
func (v *vuePartie) suivreTutoriel(k Touche) {
	if v.tuto < 1 {
		return
	}
	if k.Speciale == Tabulation {
		v.finirTutoriel()
		return
	}
	action := ""
	if k.Speciale == Aucune {
		action, _ = v.a.r.ActionDe(k.Car)
	}
	fait := false
	switch v.tuto {
	case 1:
		fait = k.Speciale == FlecheHaut || k.Speciale == FlecheBas ||
			action == "avancer" || action == "reculer" || action == "pas_gauche" || action == "pas_droite"
	case 2:
		fait = k.Speciale == FlecheGauche || k.Speciale == FlecheDroite
	case 3:
		fait = action == "inventaire" || k.Speciale == Aucune && k.Car == '*'
	case 4:
		fait = action == "carte"
	case 5:
		fait = k.Speciale == Entree
	}
	if !fait {
		return
	}
	if v.tuto++; v.tuto > etapesTutoriel {
		v.finirTutoriel()
	}
}

// finirTutoriel : le tutoriel est vu, et le reste aux parties suivantes.
func (v *vuePartie) finirTutoriel() {
	v.tuto = 0
	if v.a.r.TutorielVu {
		return
	}
	r := v.a.r
	r.TutorielVu = true
	if v.a.cheminReglages == "" {
		v.a.r = r
		return
	}
	if err := v.a.enregistrer(r); err != nil {
		v.err, v.a.quitter = err, true
	}
}

// cleTutoriel : la valeur du réglage « Tutoriel » (déjà vu, ou à la prochaine partie).
func cleTutoriel(vu bool) langue.Cle {
	if vu {
		return "tutoriel.vu"
	}
	return "tutoriel.a_voir"
}
