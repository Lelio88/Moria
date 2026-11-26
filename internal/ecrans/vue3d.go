package ecrans

import "github.com/Lelio88/moria/internal/jeu"

// Vue première personne : la fenêtre (ConsoleVue3D) la dessine par lancer de rayons à partir
// des tuiles de l'écran, donc de ce que le joueur voit ; les écrans n'y ajoutent que le sens
// du regard, le niveau (le décor change avec la profondeur) et l'aide traduite.
//
// Choix non évidents :
//   - Le regard n'est qu'un état de l'affichage : la partie reçoit toujours des pas absolus
//     (jeu.Deplacer). ↑ avance dans le sens du regard, ↓ recule sans se retourner, ← et →
//     tournent sur place sans jouer de commande (tourner ne coûte pas de tour). Rediffusions
//     et vérification sont donc inchangées.
//   - Les touches de direction des réglages (2, 4, 6, 8 d'origine) restent absolues et
//     orientent le regard ; une rediffusion oriente le regard sur chaque pas relu.
//   - Tab bascule seulement sur une console qui dessine la vue (le terminal ne le fait pas :
//     ses flèches restent absolues). Le choix vaut pour toute la séance.

// ConsoleVue3D est une console qui sait dessiner la vue première personne.
type ConsoleVue3D interface {
	Vue3D() bool
}

// Vue3D : ce que la fenêtre doit savoir pour dessiner la vue première personne.
type Vue3D struct {
	Regard Point  // sens du regard, en cases de l'écran : {0,-1} vers le haut de la carte
	Niveau int    // niveau du donjon (le décor suit la profondeur)
	Aide   string // rappel des touches, traduit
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
func (v *vuePartie) enVue3D() bool { return v.a.vue3D && v.a.vue3DPossible() }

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
	case k.Speciale == Tabulation && v.a.vue3DPossible():
		v.a.vue3D = !v.a.vue3D
		return true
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
	if !v.enVue3D() {
		return nil
	}
	return &Vue3D{Regard: vecteursRegard[v.sens()], Niveau: v.p.Courant, Aide: v.a.texte("vue3d.aide")}
}
