package ecrans

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
)

// Vue première personne : la fenêtre (ConsoleVue3D) la dessine par lancer de rayons à partir
// des tuiles de l'écran, donc de ce que le joueur voit ; les écrans n'y ajoutent que le sens
// du regard, le niveau (le décor change avec la profondeur) et l'aide traduite.
//
// Choix non évidents :
//   - Le regard n'est qu'un état de l'affichage : la partie reçoit toujours des pas absolus
//     (jeu.Deplacer). ↑ ou Z avance dans le sens du regard, ↓ ou S recule sans se retourner,
//     Q et D font un pas de côté, ← et → tournent sur place sans jouer de commande (tourner
//     ne coûte pas de tour). Une direction demandée (lancer, baguette) se donne de même.
//     « agir » (E) prend l'escalier de la case ou entre au magasin ; Échap met en pause.
//     Rediffusions et vérification sont donc inchangées ; une rediffusion oriente le regard
//     sur chaque pas relu.
//   - Le Remaster se joue toujours en première personne sur une console qui la dessine (la
//     fenêtre) ; l'Origine 1986 jamais : ses flèches restent absolues, sur la carte.

// ConsoleVue3D est une console qui sait dessiner la vue première personne.
type ConsoleVue3D interface {
	Vue3D() bool
}

// Vue3D : ce que la fenêtre doit savoir pour dessiner la vue première personne.
type Vue3D struct {
	Regard Point  // sens du regard, en cases de l'écran : {0,-1} vers le haut de la carte
	Niveau int    // niveau du donjon (le décor suit la profondeur)
	Aide   string // rappel des touches, traduit
	Nord   string // la lettre du nord sur la mini-carte, traduite
}

// vecteursRegard : le pas d'écran de chaque direction du cœur.
var vecteursRegard = [...]Point{jeu.Bas: {Y: 1}, jeu.Gauche: {X: -1}, jeu.Droite: {X: 1}, jeu.Haut: {Y: -1}}

// aDroite[d] : la direction après un quart de tour à droite (vu de dessus, nord en haut).
var aDroite = [...]jeu.Direction{jeu.Haut: jeu.Droite, jeu.Droite: jeu.Bas, jeu.Bas: jeu.Gauche, jeu.Gauche: jeu.Haut}

// aGauche[d] : la direction après un quart de tour à gauche.
var aGauche = [...]jeu.Direction{jeu.Haut: jeu.Gauche, jeu.Gauche: jeu.Bas, jeu.Bas: jeu.Droite, jeu.Droite: jeu.Haut}

// opposee[d] : la direction opposée.
var opposee = [...]jeu.Direction{jeu.Haut: jeu.Bas, jeu.Bas: jeu.Haut, jeu.Gauche: jeu.Droite, jeu.Droite: jeu.Gauche}

// vue3DPossible : la console dessine la vue première personne.
func (a *Application) vue3DPossible() bool {
	c, ok := a.console.(ConsoleVue3D)
	return ok && c.Vue3D()
}

// sens : le regard, vers le haut de la carte tant qu'aucun pas ne l'a orienté.
func (v *vuePartie) sens() jeu.Direction {
	if v.regard == 0 {
		return jeu.Haut
	}
	return v.regard
}

// enVue3D : la partie est montrée en première personne.
func (v *vuePartie) enVue3D() bool { return v.a.r.Remaster() && v.a.vue3DPossible() }

// directionRelative : en première personne, les flèches se lisent depuis le regard.
func (v *vuePartie) directionRelative(k Touche) (jeu.Direction, bool) {
	switch k.Speciale {
	case FlecheHaut:
		return v.sens(), true
	case FlecheBas:
		return opposee[v.sens()], true
	case FlecheGauche:
		return aGauche[v.sens()], true
	case FlecheDroite:
		return aDroite[v.sens()], true
	}
	return 0, false
}

// toucherVue3D traite les touches propres à la vue première personne ; il dit si la touche
// est prise.
func (v *vuePartie) toucherVue3D(k Touche) bool {
	switch {
	case !v.enVue3D():
		return false
	case k.Speciale == FlecheGauche:
		v.regard = aGauche[v.sens()]
		return true
	case k.Speciale == FlecheDroite:
		v.regard = aDroite[v.sens()]
		return true
	case k.Speciale == FlecheBas:
		v.jouer(jeu.Deplacer(opposee[v.sens()])) // reculer : le regard ne change pas
		return true
	}
	return false
}

// vue3D : la vue première personne du dessin en cours (nil sur la carte).
func (v *vuePartie) vue3D() *Vue3D {
	if !v.enVue3D() || v.carteOuverte {
		return nil
	}
	return &Vue3D{Regard: vecteursRegard[v.sens()], Niveau: v.p.Courant, Aide: v.aideVue3D(), Nord: v.a.texte("vue3d.nord")}
}

// pas : la direction absolue d'une action de déplacement du Remaster, depuis le regard
// (0 si l'action n'en est pas une).
func (v *vuePartie) pas(action string) jeu.Direction {
	switch action {
	case "avancer":
		return v.sens()
	case "reculer":
		return opposee[v.sens()]
	case "pas_gauche":
		return aGauche[v.sens()]
	case "pas_droite":
		return aDroite[v.sens()]
	}
	return 0
}

// agirSurPlace : l'action de la case du héros (« agir », Remaster) : entrer au magasin,
// descendre ou monter l'escalier. Ailleurs, rien.
func (v *vuePartie) agirSurPlace() {
	ici, etage := v.p.Joueur.Position, v.p.Etage()
	switch {
	case v.p.AuMagasin():
		v.magasin()
	case ici == etage.Descente && etage.AUneDescente():
		v.jouer(jeu.Commande{Type: jeu.CmdDescendre})
	case ici == etage.Montee:
		v.jouer(jeu.Commande{Type: jeu.CmdMonter})
	}
}

// aideVue3D : le rappel des commandes du Remaster, avec les touches actuelles (en
// majuscules, comme sur un clavier).
func (v *vuePartie) aideVue3D() string {
	var k []any
	for _, a := range []string{"avancer", "pas_gauche", "reculer", "pas_droite", "agir", "inventaire", "carte"} {
		k = append(k, strings.ToUpper(string(v.a.r.Touche(a))))
	}
	return fmt.Sprintf(v.a.texte("vue3d.aide"), k...)
}
