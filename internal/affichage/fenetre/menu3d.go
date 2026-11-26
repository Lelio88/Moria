package fenetre

import (
	"bytes"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Fond animé des menus du Remaster : un couloir de la Moria rendu par le moteur de la vue
// première personne (vue3d.go), où la caméra avance lentement à la torche. Sur ce fond, le
// menu d'accueil (titre, Silmaril, entrées), et les écrans de texte (réglages, scores,
// crédits, création du héros…) dans une carte sombre. La pause se dessine, elle, sur la vue
// de la partie, figée et assombrie.
//
// Choix non évidents :
//   - Le couloir est une scène fabriquée ici (sceneCouloir), pas un niveau du jeu : aucun
//     tirage, aucune règle ; ses alcôves reviennent toutes les six cases. La caméra en
//     parcourt trente-six puis repart, le temps d'un fondu au noir, dans le décor suivant
//     (une profondeur par tour) : le retour au départ ne se voit pas.
//   - Tout dépend du numéro de l'image : le fond est le même à chaque lancement.

// Couloir et caméra du fond animé.
const (
	yCouloir       = 11  // ligne du couloir dans la scène
	periodeAlcove  = 6   // une alcôve toutes les six cases
	longueurTour   = 36  // cases parcourues avant le fondu
	departCouloir  = 6.5 // x de départ de la caméra
	vitesseCouloir = 0.5 // cases par seconde
	imagesSeconde  = 60.0
	voileTexte     = 0.45 // assombrit le fond sous les écrans de texte
	voilePause     = 0.5  // assombrit la partie sous la pause
)

// niveauxMenu : la profondeur (donc le décor) de chaque tour du couloir.
var niveauxMenu = [...]int{1, 5, 10, 15}

// sceneCouloir : un long couloir est-ouest, ses alcôves de part et d'autre, dans le décor
// du niveau donné.
func sceneCouloir(niveau int) scene3D {
	var s scene3D
	s.niveau = niveau
	for y := yCouloir - 3; y <= yCouloir+3; y++ {
		for x := range colonnesCarte {
			s.cases[y][x] = caseMur
		}
	}
	for x := 1; x < colonnesCarte-1; x++ {
		s.cases[yCouloir][x] = caseSol
		if x%periodeAlcove == periodeAlcove/2 {
			s.cases[yCouloir-1][x], s.cases[yCouloir+1][x] = caseSol, caseSol
		}
	}
	return s
}

// cameraMenu : la caméra du fond à l'image donnée, le voile du fondu (0 : aucun) et le
// numéro du tour (le décor).
func cameraMenu(image int) (camera3D, float32, int) {
	t := float64(image) / imagesSeconde
	chemin := t * vitesseCouloir
	tour := int(chemin / longueurTour)
	f := chemin - float64(tour*longueurTour)
	cam := camera3D{x: departCouloir + f, y: yCouloir + 0.5 + 0.06*math.Sin(t*1.3), angle: 0.07 * math.Sin(t*0.35)}
	var voile float32
	switch {
	case f < 1:
		voile = float32(1 - f)
	case f > longueurTour-1:
		voile = float32(f - (longueurTour - 1))
	}
	return cam, voile, tour
}

// fondMenu : l'image du couloir et le Silmaril, gardés d'une image à l'autre.
type fondMenu struct {
	img      *ebiten.Image
	silmaril *ebiten.Image
	scenes   [len(niveauxMenu)]*scene3D
}

// dessiner pose le couloir de l'image donnée sur tout dst.
func (f *fondMenu) dessiner(dst *ebiten.Image, r *rendeur3D, image int) {
	if f.img == nil {
		f.img = ebiten.NewImage(largeur3D, hauteur3D)
	}
	cam, voile, tour := cameraMenu(image)
	k := tour % len(niveauxMenu)
	if f.scenes[k] == nil {
		s := sceneCouloir(niveauxMenu[k])
		f.scenes[k] = &s
	}
	r.rendre(f.scenes[k], cam)
	f.img.WritePixels(r.pix)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(echelle3D, echelle3D)
	op.ColorScale.Scale(1-voile, 1-voile, 1-voile, 1)
	dst.DrawImage(f.img, op)
}

// imageSilmaril : le logo du jeu (la plus grande taille de l'icône), ou nil.
func (f *fondMenu) imageSilmaril() *ebiten.Image {
	if f.silmaril != nil {
		return f.silmaril
	}
	brut, err := iconesFS.ReadFile("icone/icone-256.png")
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(brut))
	if err != nil {
		return nil // l'icône est vérifiée par ses tests : le menu reste lisible sans elle
	}
	f.silmaril = ebiten.NewImageFromImage(img)
	return f.silmaril
}

// Mise en page du menu d'accueil et de la pause, en pixels du canevas.
const (
	xMenu         = 200
	yTitreMenu    = 150
	echelleTitre  = 5
	echelleEntree = 2
	yEntrees      = 520
	pasEntree     = 92
	largeurEntree = 900
	tailleLogo    = 240
)

// planAccueil : les ordres du menu (titre, entrées, aide) et les zones de ses entrées.
func planAccueil(acc *ecrans.Accueil) planPanneau {
	var p planPanneau
	x := xMenu
	if acc.SurPartie { // la pause, au centre
		x = (largeurCanevas - largeurEntree) / 2
	} else {
		// une ombre à gauche, qui s'éteint en dégradé vers le couloir
		const bandes, lBande = 8, 120
		fin := xMenu + largeurEntree
		p.ordres = append(p.ordres, ordre{genre: ordreRect, l: fin, h: hauteurCanevas, teinte: teinteHUD, voile: 0.25})
		for i := range bandes {
			p.ordres = append(p.ordres, ordre{genre: ordreRect, x: fin + i*lBande, l: lBande, h: hauteurCanevas,
				teinte: teinteHUD, voile: 0.25 + 0.75*float32(i+1)/bandes})
		}
	}
	echTitre := echelleTitre
	if acc.SurPartie {
		echTitre = 3
	}
	lt := len([]rune(acc.Titre)) * largeurTexte * echTitre
	xt := x
	if !acc.SurPartie {
		xt += tailleLogo + 40
	}
	p.ordres = append(p.ordres,
		ordre{genre: ordreTexte, x: xt + 8, y: yTitreMenu + 8, l: lt, h: cote * echTitre, texte: acc.Titre,
			teinte: teinteNoir, echelle: float64(echTitre)},
		ordre{genre: ordreTexte, x: xt, y: yTitreMenu, l: lt, h: cote * echTitre, texte: acc.Titre,
			teinte: teinteCarteBord, echelle: float64(echTitre)})
	if acc.SousTitre != "" {
		p.texte(xt+8, yTitreMenu+cote*echTitre+24, acc.SousTitre, teinteGris)
	}
	for i, e := range acc.Entrees {
		y := yEntrees + i*pasEntree
		texte, t, voile := "  "+e, teinteBlanc, float32(0.2)
		if i == acc.Choix {
			p.ordres = append(p.ordres, ordre{genre: ordreRect, x: x - 24, y: y - 12, l: largeurEntree, h: cote*echelleEntree + 24,
				teinte: teinteHUD})
			p.ordres = append(p.ordres, ordre{genre: ordreRect, x: x - 24, y: y - 12, l: 6, h: cote*echelleEntree + 24,
				teinte: teinteCarteBord})
			texte, t, voile = "► "+e, teinteCarteBord, 0
		}
		p.ordres = append(p.ordres, ordre{genre: ordreTexte, x: x, y: y, l: len([]rune(texte)) * largeurTexte * echelleEntree,
			h: cote * echelleEntree, texte: texte, teinte: t, voile: voile, echelle: echelleEntree})
		p.zones = append(p.zones, zone{x: x - 24, y: y - 12, l: largeurEntree, h: cote*echelleEntree + 24, genre: zoneMenu,
			rang: i})
	}
	if acc.Aide != "" {
		p.texte(x, hauteurCanevas-2*cote-16, acc.Aide, teinteGris)
	}
	return p
}

// dessinerLogo pose le Silmaril à gauche du titre (menu d'accueil seulement).
func (f *fondMenu) dessinerLogo(dst *ebiten.Image, acc *ecrans.Accueil) {
	img := f.imageSilmaril()
	if img == nil || acc.SurPartie {
		return
	}
	b := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(tailleLogo)/float64(b.Dx()), float64(tailleLogo)/float64(b.Dy()))
	op.GeoM.Translate(xMenu, yTitreMenu-30)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(img, op)
}

// carteTexte : la carte sombre sous la grille de texte 80 × 25 d'un écran sans tuile.
func carteTexte() []ordre {
	x0 := (largeurCanevas - ecrans.Colonnes*largeurTexte) / 2
	y0 := (hauteurCanevas - ecrans.Lignes*cote) / 2
	l, h := ecrans.Colonnes*largeurTexte, ecrans.Lignes*cote
	return []ordre{
		{genre: ordreRect, l: largeurCanevas, h: hauteurCanevas, teinte: teinteNoir, voile: 1 - voileTexte},
		{genre: ordreRect, x: x0 - 51, y: y0 - 51, l: l + 102, h: h + 102, teinte: teinteCarteBord},
		{genre: ordreRect, x: x0 - 48, y: y0 - 48, l: l + 96, h: h + 96, teinte: teinteCarteFond},
	}
}
