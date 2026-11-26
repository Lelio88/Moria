package fenetre

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Vue première personne dans la fenêtre : la vue (vue3d.go) occupe tout le canevas, et
// l'interface se pose par-dessus (hud.go : messages, mini-carte, jauge, barre d'état). Les
// animations posées sur la carte sont rejouées dans la vue (anim3d.go), et les mains du héros
// posées par-dessus (mains3d.go) ; le tremblement, le voile noir et les bords rouges restent
// ceux de la carte.

// Vue3D : la fenêtre dessine la vue première personne (ecrans.ConsoleVue3D).
func (f *Fenetre) Vue3D() bool { return true }

// etat3D : la vue première personne en cours dans la fenêtre.
type etat3D struct {
	rendeur       *rendeur3D
	vue           *ebiten.Image
	mini          miniCarte
	scene         scene3D
	depart, cible camera3D
	debut         int
	rendue        camera3D
	aJour         bool    // la vue montre la scène et la caméra courantes
	active        bool    // la dernière scène était en première personne
	animee        bool    // la dernière vue rendue montrait des effets
	base          []uint8 // la vue sans les mains, tant que rien n'y bouge
	poupee        ecrans.Poupee
	joueur        ecrans.Point
}

// suivre : un nouvel écran de partie ; la caméra part vers la case et le regard du joueur.
func (e *etat3D) suivre(v *instantane, image int) {
	pn := v.panneau
	if pn == nil || pn.Vue3D == nil {
		e.active = false
		return
	}
	e.scene = scenePour(v)
	cible := cameraPour(pn)
	switch {
	case !e.active:
		e.depart, e.cible = cible, cible
	case cible != e.cible:
		e.depart = suivreCamera(e.depart, e.cible, e.debut, image)
		e.cible, e.debut = cible, image
	}
	e.active, e.aJour = true, false
	e.poupee, e.joueur = pn.Poupee, pn.Joueur
}

// dessiner pose la vue, ses effets et les mains sur tout dst, décalés du
// tremblement ; elle rend les ordres à dessiner par-dessus (chiffres, éclair). sc est la
// scène d'animations en cours (nil si elle est finie).
func (e *etat3D) dessiner(dst *ebiten.Image, image int, d point, sc *scene, niveau ecrans.NiveauAnimations) []ordre {
	if e.vue == nil {
		e.vue = ebiten.NewImage(largeur3D, hauteur3D)
		e.aJour = false
	}
	cam := suivreCamera(e.depart, e.cible, e.debut, image)
	ef := effets3D{geste: gesteNul()}
	if sc != nil {
		ef = sc.effets3D(image, e.joueur)
	}
	r := e.rendeur
	if anime := ef.anime(); !e.aJour || cam != e.rendue || anime || e.animee {
		s := e.scene
		s.objets = avecEffets(s.objets, &ef)
		r.rendre(&s, cam)
		e.base = append(e.base[:0], r.pix...)
		e.rendue, e.aJour, e.animee = cam, true, anime
	} else {
		copy(r.pix, e.base)
	}
	r.dessinerMains(mains3D{poupee: e.poupee, geste: ef.geste, marche: e.marche(image), image: image,
		niveau: niveau, lumiere: r.lumiere})
	e.vue.WritePixels(r.pix)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(echelle3D, echelle3D)
	op.GeoM.Translate(float64(d.x), float64(d.y))
	dst.DrawImage(e.vue, op)
	return ordresEffets3D(r, &ef, d)
}

// marche : la progression du pas en cours (0 à 1), négative si la caméra ne glisse pas
// d'une case à l'autre (un quart de tour ne balance pas les mains).
func (e *etat3D) marche(image int) float64 {
	if e.depart.x == e.cible.x && e.depart.y == e.cible.y {
		return -1
	}
	if f := float64(image-e.debut) / imagesMouvement3D; f < 1 {
		return max(f, 0)
	}
	return -1
}

// ordresEffets3D : les chiffres au-dessus des cases (cachés par les murs) ou au milieu de
// l'écran, et l'éclair de tout l'écran, en pixels du canevas.
func ordresEffets3D(r *rendeur3D, ef *effets3D, d point) []ordre {
	var out []ordre
	for _, tx := range ef.textes {
		sx, sy := largeur3D/2.0, hauteur3D*0.55-30*tx.montee
		if !tx.surJoueur {
			cx, cy := tx.ou.centre()
			x, tz, ok := r.vue.projeter(cx, cy)
			if !ok || x < 0 || x >= largeur3D || r.zbuf[int(x)] < tz {
				continue
			}
			sx, sy = x, hauteurEcran(tailleMons+0.1+monteeTexte3D*tx.montee, tz)
		}
		l := len([]rune(tx.texte)) * largeurTexte
		x := d.x + int(sx*echelle3D) - l/2
		y := d.y + int(sy*echelle3D) - cote/2
		out = append(out,
			ordre{genre: ordreTexte, x: x + 2, y: y + 2, l: l, h: cote, texte: tx.texte, teinte: teinteNoir, voile: tx.voile},
			ordre{genre: ordreTexte, x: x, y: y, l: l, h: cote, texte: tx.texte, teinte: tx.teinte, voile: tx.voile})
	}
	if ef.forceFlash > 0 {
		out = append(out, ordre{genre: ordreRect, x: d.x, y: d.y, l: largeur3D * echelle3D,
			h: hauteur3D * echelle3D, teinte: ef.flash, voile: 1 - ef.forceFlash})
	}
	return out
}
