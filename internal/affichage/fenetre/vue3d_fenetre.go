package fenetre

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Vue première personne dans la fenêtre : la vue (vue3d.go) à gauche de la zone de la carte,
// au format 2:1, et à droite la carte réduite (une case = un carré de couleur) avec le
// joueur et son regard, puis le rappel des touches. Les animations posées sur la carte
// sont rejouées dans la vue (anim3d.go), et les mains du héros posées par-dessus (mains3d.go) ;
// le tremblement, le voile noir et les bords rouges restent ceux de la carte.

// Mise en page, en pixels du canevas.
const (
	xCarteReduite    = largeur3D*echelle3D + 40
	yCarteReduite    = cote + 24
	coteCarteReduite = 12
)

// Vue3D : la fenêtre dessine la vue première personne (ecrans.ConsoleVue3D).
func (f *Fenetre) Vue3D() bool { return true }

// etat3D : la vue première personne en cours dans la fenêtre.
type etat3D struct {
	rendeur       *rendeur3D
	vue, reduite  *ebiten.Image
	scene         scene3D
	depart, cible camera3D
	debut         int
	rendue        camera3D
	aJour         bool // la vue montre la scène et la caméra courantes
	active        bool // la dernière scène était en première personne
	pixReduite    []uint8
	reduiteAJour  bool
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
	e.reduire(v)
}

// dessiner pose la vue, ses effets, les mains et la carte réduite sur dst, décalées du
// tremblement ; elle rend les ordres à dessiner par-dessus (chiffres, éclair). sc est la
// scène d'animations en cours (nil si elle est finie).
func (e *etat3D) dessiner(dst *ebiten.Image, image int, d point, sc *scene, niveau ecrans.NiveauAnimations) []ordre {
	if e.vue == nil {
		e.vue = ebiten.NewImage(largeur3D, hauteur3D)
		e.reduite = ebiten.NewImage(colonnesCarte, lignesCarte)
		e.aJour, e.reduiteAJour = false, false
	}
	if !e.reduiteAJour && e.pixReduite != nil {
		e.reduite.WritePixels(e.pixReduite)
		e.reduiteAJour = true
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
	op.GeoM.Translate(float64(d.x), float64(cote+d.y))
	dst.DrawImage(e.vue, op)
	op = &ebiten.DrawImageOptions{}
	op.GeoM.Scale(coteCarteReduite, coteCarteReduite)
	op.GeoM.Translate(float64(xCarteReduite+d.x), float64(yCarteReduite+d.y))
	dst.DrawImage(e.reduite, op)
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
		y := cote + d.y + int(sy*echelle3D) - cote/2
		out = append(out,
			ordre{genre: ordreTexte, x: x + 2, y: y + 2, l: l, h: cote, texte: tx.texte, teinte: teinteNoir, voile: tx.voile},
			ordre{genre: ordreTexte, x: x, y: y, l: l, h: cote, texte: tx.texte, teinte: tx.teinte, voile: tx.voile})
	}
	if ef.forceFlash > 0 {
		out = append(out, ordre{genre: ordreRect, x: d.x, y: cote + d.y, l: largeur3D * echelle3D,
			h: hauteur3D * echelle3D, teinte: ef.flash, voile: 1 - ef.forceFlash})
	}
	return out
}

// Couleurs de la carte réduite.
var (
	couleurMurReduit   = [3]uint8{110, 100, 88}
	couleurSolVu       = [3]uint8{70, 62, 52}
	couleurSolSouvenir = [3]uint8{36, 32, 28}
	couleurParticulier = [3]uint8{80, 140, 255}
	couleurMonstre     = [3]uint8{235, 60, 60}
	couleurObjet       = [3]uint8{235, 205, 70}
	couleurJoueur      = [3]uint8{255, 255, 255}
	couleurRegard      = [3]uint8{255, 220, 90}
)

// reduire calcule la carte réduite de l'écran.
func (e *etat3D) reduire(v *instantane) {
	pix := make([]uint8, colonnesCarte*lignesCarte*4)
	pn := v.panneau
	poser := func(x, y int, c [3]uint8) {
		if x < 0 || y < 0 || x >= colonnesCarte || y >= lignesCarte {
			return
		}
		o := (y*colonnesCarte + x) * 4
		pix[o], pix[o+1], pix[o+2], pix[o+3] = c[0], c[1], c[2], 0xFF
	}
	for y := range lignesCarte {
		for x := range colonnesCarte {
			t := v.cases[y+premiereLigneCarte-1][x].Tuile
			switch {
			case t.Genre == ecrans.TuileMonstre:
				poser(x, y, couleurMonstre)
			case t.Genre == ecrans.TuileObjet:
				poser(x, y, couleurObjet)
			case e.scene.cases[y][x] == caseMur:
				poser(x, y, couleurMurReduit)
			case e.scene.decals[y][x] != "":
				poser(x, y, couleurParticulier)
			case e.scene.cases[y][x] == caseSol && pn.Eclairees[y+premiereLigneCarte-1][x]:
				poser(x, y, couleurSolVu)
			case e.scene.cases[y][x] == caseSol:
				poser(x, y, couleurSolSouvenir)
			}
		}
	}
	jx, jy := pn.Joueur.X-1, pn.Joueur.Y-premiereLigneCarte
	poser(jx+pn.Vue3D.Regard.X, jy+pn.Vue3D.Regard.Y, couleurRegard)
	poser(jx, jy, couleurJoueur)
	e.pixReduite, e.reduiteAJour = pix, false
}

// ordresAide : le rappel des touches, sous la carte réduite.
func ordresAide(pn *ecrans.Panneau) []ordre {
	return []ordre{{genre: ordreTexte, x: xCarteReduite, y: yCarteReduite + lignesCarte*coteCarteReduite + 24,
		texte: pn.Vue3D.Aide, teinte: teinteGris}}
}
