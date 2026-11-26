package fenetre

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Interface de la vue première personne (Remaster) : la vue occupe tout le canevas, et par-
// dessus, en haut à gauche les messages (la ligne en cours et les trois précédentes, qui
// s'estompent), en haut à droite la mini-carte, en bas au centre la jauge des points de vie
// et la barre d'état de l'original, et sous elle le rappel des touches.
//
// Choix non évidents :
//   - La mini-carte est centrée sur le héros et tournée pour que son regard pointe vers le
//     haut, comme dans les jeux en première personne ; elle ne tourne que par quarts de tour
//     (le regard n'a que quatre sens), donc sans flou. Un « N » sur le cadre garde le nord.
//   - Elle se dessine en cases nettes (mur clair, sol vu, sol connu plus sombre) et reprend
//     les tuiles de la carte pour ce qui compte (escalier, magasin, eau, trappe) ; monstres
//     en rouge, objets en or, le héros en flèche blanche.
//   - Les textes viennent tels quels des écrans (journal, barre d'état, rappel des touches) :
//     la fenêtre ne compose aucun texte de jeu.

// Mise en page de l'interface, en pixels du canevas.
const (
	margeHUD       = 24
	coteMini       = 22 // une case de la mini-carte
	rayonMini      = 9  // cases montrées de part et d'autre du héros
	tailleMini     = (2*rayonMini + 1) * coteMini
	xMini          = largeurCanevas - margeHUD - tailleMini
	yMini          = margeHUD
	bordMini       = 4
	messagesHUD    = 4 // la ligne en cours et les précédentes
	largeurJaugePV = 640
	hautJaugePV    = 22
)

// ordresHUD : messages, jauge et barre d'état, rappel des touches (sans la mini-carte).
func ordresHUD(v *instantane) []ordre {
	pn := v.panneau
	var out []ordre
	// Messages : du plus récent (en haut, blanc) aux plus anciens (gris, estompés).
	y := margeHUD
	for i := 0; i < messagesHUD && i < len(pn.Journal); i++ {
		m := strings.TrimSpace(pn.Journal[len(pn.Journal)-1-i])
		if m == "" {
			if i == 0 {
				continue
			}
			break
		}
		l := len([]rune(m)) * largeurTexte
		t, voile := teinteBlanc, float32(0)
		if i > 0 {
			t, voile = teinteGris, 0.25*float32(i)
		}
		out = append(out,
			ordre{genre: ordreRect, x: margeHUD - 12, y: y - 4, l: l + 24, h: cote + 8, teinte: teinteHUD, voile: voile},
			ordre{genre: ordreTexte, x: margeHUD, y: y, l: l, h: cote, texte: m, teinte: t, voile: voile})
		y += cote + 12
	}
	// Barre d'état de l'original (ligne 25), centrée en bas, et la jauge au-dessus.
	etat := strings.TrimSpace(ligneTexte(v, ecrans.Lignes))
	le := len([]rune(etat)) * largeurTexte
	yEtat := hauteurCanevas - margeHUD - 2*cote - 8
	xEtat := (largeurCanevas - le) / 2
	if etat != "" {
		out = append(out,
			ordre{genre: ordreRect, x: xEtat - 16, y: yEtat - 6, l: le + 32, h: cote + 12, teinte: teinteHUD},
			ordre{genre: ordreTexte, x: xEtat, y: yEtat, l: le, h: cote, texte: etat, teinte: teinteBlanc})
	}
	if pn.PVMax > 0 {
		xj, yj := (largeurCanevas-largeurJaugePV)/2, yEtat-hautJaugePV-18
		plein := largeurJaugePV * min(max(pn.PV, 0), pn.PVMax) / pn.PVMax
		out = append(out,
			ordre{genre: ordreRect, x: xj - 3, y: yj - 3, l: largeurJaugePV + 6, h: hautJaugePV + 6, teinte: teinteCarteBord},
			ordre{genre: ordreRect, x: xj, y: yj, l: largeurJaugePV, h: hautJaugePV, teinte: teintePVFond},
			ordre{genre: ordreRect, x: xj, y: yj, l: plein, h: hautJaugePV, teinte: teintePV})
	}
	if pn.Tutoriel != nil {
		out = append(out, ordresTutoriel(pn.Tutoriel)...)
	}
	if pn.Vue3D != nil && pn.Vue3D.Aide != "" {
		a := pn.Vue3D.Aide
		la := len([]rune(a)) * largeurTexte
		out = append(out, ordre{genre: ordreTexte, x: (largeurCanevas - la) / 2, y: yEtat + cote + 16, l: la, h: cote,
			texte: a, teinte: teinteGris, voile: 0.35})
	}
	return out
}

// ligneTexte : le texte de la ligne y (1-based) de l'écran.
func ligneTexte(v *instantane, y int) string {
	var b strings.Builder
	for _, c := range v.cases[y-1] {
		if c.Car == 0 {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(c.Car)
	}
	return b.String()
}

// ordresMiniCarte : la mini-carte, non tournée, dans une image de tailleMini de côté dont
// le centre est le centre de la case du héros.
func ordresMiniCarte(v *instantane, sc *scene3D) []ordre {
	pn := v.panneau
	jx, jy := pn.Joueur.X-1, pn.Joueur.Y-premiereLigneCarte
	var murs, sols, marques []ordre
	for dy := -rayonMini; dy <= rayonMini; dy++ {
		for dx := -rayonMini; dx <= rayonMini; dx++ {
			x, y := jx+dx, jy+dy
			if x < 0 || y < 0 || x >= colonnesCarte || y >= lignesCarte {
				continue
			}
			px, py := (dx+rayonMini)*coteMini, (dy+rayonMini)*coteMini
			switch sc.cases[y][x] {
			case caseMur:
				murs = append(murs, ordre{genre: ordreRect, x: px, y: py, l: coteMini, h: coteMini, teinte: teinteCarteMur})
				continue
			case caseSol:
				t := teinteCarteVu
				if pn.Eclairees[y+premiereLigneCarte-1][x] {
					t = teinteCarteSol
				}
				sols = append(sols, ordre{genre: ordreRect, x: px, y: py, l: coteMini, h: coteMini, teinte: t})
			default:
				continue
			}
			if d := sc.decals[y][x]; d != "" {
				marques = append(marques, ordre{genre: ordreTuile, x: px, y: py, l: coteMini, h: coteMini, image: d})
			}
			switch v.cases[y+premiereLigneCarte-1][x].Tuile.Genre {
			case ecrans.TuileMonstre:
				marques = append(marques, ordre{genre: ordreRect, x: px + 4, y: py + 4, l: coteMini - 8, h: coteMini - 8,
					teinte: teinteRougeVif})
			case ecrans.TuileObjet:
				marques = append(marques, ordre{genre: ordreRect, x: px + 7, y: py + 7, l: coteMini - 14, h: coteMini - 14,
					teinte: teinteJaune})
			}
		}
	}
	out := append(append(sols, murs...), marques...)
	// Le relief des murs : un liseré sombre en bas et à droite de chaque mur.
	for _, m := range murs {
		out = append(out, ordre{genre: ordreRect, x: m.x, y: m.y + coteMini - 3, l: coteMini, h: 3, teinte: teinteCarteVu})
	}
	return out
}

// angleMini : la rotation de la mini-carte qui met le regard vers le haut (radians, sens
// des aiguilles d'une montre à l'écran).
func angleMini(regard ecrans.Point) float64 {
	return -math.Atan2(float64(regard.X), float64(-regard.Y))
}

// miniCarte : l'image de la mini-carte tournée, son cadre, le héros et le nord, sur dst.
type miniCarte struct {
	img *ebiten.Image
}

func (m *miniCarte) dessiner(dst *ebiten.Image, r *ressources, v *instantane, sc *scene3D) {
	pn := v.panneau
	if pn == nil || pn.Vue3D == nil {
		return
	}
	if m.img == nil {
		m.img = ebiten.NewImage(tailleMini, tailleMini)
	}
	m.img.Clear()
	r.dessiner(m.img, []ordre{{genre: ordreRect, l: tailleMini, h: tailleMini, teinte: teinteCarteFond}})
	r.dessiner(m.img, ordresMiniCarte(v, sc))
	r.dessiner(dst, []ordre{
		{genre: ordreRect, x: xMini - bordMini, y: yMini - bordMini, l: tailleMini + 2*bordMini, h: tailleMini + 2*bordMini,
			teinte: teinteCarteBord}})
	a := angleMini(pn.Vue3D.Regard)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-tailleMini/2, -tailleMini/2)
	op.GeoM.Rotate(a)
	op.GeoM.Translate(xMini+tailleMini/2, yMini+tailleMini/2)
	dst.DrawImage(m.img, op)
	// Le héros, flèche blanche vers le haut au centre ; le nord, sur le cadre.
	cx, cy := float32(xMini+tailleMini/2), float32(yMini+tailleMini/2)
	fleche(dst, cx, cy, coteMini*0.55)
	nx, ny := nordMini(pn.Vue3D.Regard)
	rayon := float64(tailleMini)/2 - cote/2
	lN := largeurTexte
	r.dessiner(dst, []ordre{
		{genre: ordreRect, x: int(float64(cx)+nx*rayon) - lN/2 - 6, y: int(float64(cy)+ny*rayon) - cote/2 - 2, l: lN + 12,
			h: cote + 4, teinte: teinteHUD},
		{genre: ordreTexte, x: int(float64(cx)+nx*rayon) - lN/2, y: int(float64(cy)+ny*rayon) - cote/2, l: lN, h: cote,
			texte: pn.Vue3D.Nord, teinte: teinteCarteBord}})
}

// fleche : le héros sur la mini-carte, un triangle blanc cerclé de noir, pointe vers le haut.
func fleche(dst *ebiten.Image, cx, cy, t float32) {
	for _, c := range []struct {
		t   float32
		col color.RGBA
	}{{t + 3, teintes[teinteNoir]}, {t, teintes[teinteBlanc]}} {
		var p vector.Path
		p.MoveTo(cx, cy-c.t)
		p.LineTo(cx+c.t*0.8, cy+c.t*0.8)
		p.LineTo(cx, cy+c.t*0.35)
		p.LineTo(cx-c.t*0.8, cy+c.t*0.8)
		p.Close()
		op := &vector.FillOptions{}
		dop := &vector.DrawPathOptions{}
		dop.ColorScale.ScaleWithColor(c.col)
		dop.AntiAlias = true
		vector.FillPath(dst, &p, op, dop)
	}
}

// nordMini : la direction du nord sur la mini-carte tournée (vecteur unitaire, y vers le
// bas) : le haut de la carte (0, -1), tourné comme elle.
func nordMini(regard ecrans.Point) (float64, float64) {
	a := angleMini(regard)
	return math.Sin(a), -math.Cos(a)
}

// Légende de la carte du niveau (M), sous la carte, à la place du panneau.
const (
	iconeLegende = 64
	pasLegende   = 330
)

// ordresCarte : le titre, la légende (tuile et nom) et l'aide de la carte ouverte.
func ordresCarte(c *ecrans.Carte, poupee ecrans.Poupee) []ordre {
	x0, y0 := 2*cote, hautPanneau+cote
	out := []ordre{
		{genre: ordreRect, y: hautPanneau, l: largeurCanevas, h: hauteurCanevas - hautPanneau, teinte: teinteFond},
		{genre: ordreRect, y: hautPanneau, l: largeurCanevas, h: 4, teinte: teinteCarteBord},
		{genre: ordreTexte, x: x0, y: y0, l: len([]rune(c.Titre)) * largeurTexte, h: cote, texte: c.Titre,
			teinte: teinteCarteBord},
	}
	y := y0 + 2*cote
	for i, e := range c.Legende {
		x := x0 + (i%7)*pasLegende
		yy := y + (i/7)*(iconeLegende+cote)
		var images []string
		if e.Tuile.Genre == ecrans.TuileJoueur {
			images = piecesPoupee(poupee)
		} else if nom, ok := nomImage(e.Tuile); ok {
			images = []string{nom}
		}
		for _, im := range images {
			out = append(out, ordre{genre: ordreTuile, x: x, y: yy, l: iconeLegende, h: iconeLegende, image: im})
		}
		out = append(out, ordre{genre: ordreTexte, x: x + iconeLegende + 16, y: yy + (iconeLegende-cote)/2,
			l: len([]rune(e.Texte)) * largeurTexte, h: cote, texte: e.Texte, teinte: teinteBlanc})
	}
	aide := c.Aide
	out = append(out, ordre{genre: ordreTexte, x: x0, y: hauteurCanevas - 2*cote, l: len([]rune(aide)) * largeurTexte,
		h: cote, texte: aide, teinte: teinteGris})
	return out
}

// Bulle du tutoriel, en haut au centre de la vue.
const (
	carsTutoriel = 64
	yTutoriel    = 220
)

// ordresTutoriel : la bulle (titre, texte coupé en lignes, aide) dans une carte dorée.
func ordresTutoriel(t *ecrans.Tutoriel) []ordre {
	lignes := envelopper(t.Texte, carsTutoriel)
	l := carsTutoriel*largeurTexte + 64
	h := (len(lignes)+3)*(cote+8) + 48
	x := (largeurCanevas - l) / 2
	out := []ordre{
		{genre: ordreRect, x: x - 3, y: yTutoriel - 3, l: l + 6, h: h + 6, teinte: teinteCarteBord},
		{genre: ordreRect, x: x, y: yTutoriel, l: l, h: h, teinte: teinteCarteFond},
		{genre: ordreTexte, x: x + 32, y: yTutoriel + 24, l: len([]rune(t.Titre)) * largeurTexte, h: cote,
			texte: t.Titre, teinte: teinteCarteBord},
	}
	y := yTutoriel + 24 + 2*(cote+8)
	for _, li := range lignes {
		out = append(out, ordre{genre: ordreTexte, x: x + 32, y: y, l: len([]rune(li)) * largeurTexte, h: cote,
			texte: li, teinte: teinteBlanc})
		y += cote + 8
	}
	return append(out, ordre{genre: ordreTexte, x: x + 32, y: y + 8, l: len([]rune(t.Aide)) * largeurTexte, h: cote,
		texte: t.Aide, teinte: teinteGris})
}
