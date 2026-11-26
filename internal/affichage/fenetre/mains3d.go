package fenetre

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"math"
	"path"
	"strings"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Mains du héros en première personne, posées sur la vue (vue3d.go) à chaque image : à
// droite l'arme portée, à gauche la torche qui éclaire la scène ; la manche porte la couleur
// de l'armure, la peau celle de la race ou des gantelets.
//
// Choix non évidents :
//   - Les mains sont des modèles 3D rendus en pixel art par Blender (mains/mains.py), une
//     image par arme de la poupée, à la taille réelle de la vue : sa place dans l'image EST sa
//     place à l'écran. Les variantes (elfique, de glace, vampirique) gardent la forme de leur
//     famille et les couleurs de leur pièce de poupée.
//   - Peau et manche sont rendues en gris et teintées ici, d'après l'image des zones de chaque
//     pièce (rouge : peau, vert : manche) : une seule image par arme sert toutes les races,
//     gantelets et armures.
//   - Chaque main est faite de deux calques : le bras (bras-droit, bras-gauche), qui ne fait
//     que se déplacer, et le poing avec ce qu'il tient, qui tourne autour du poing pendant un
//     coup ; le coude ne vole donc pas à travers l'écran.
//   - Les mains vivent sans toucher à la partie : elles balancent pendant un pas, frappent
//     sur un coup porté ou manqué, tressaillent sous un coup reçu, lancent avec l'objet lancé,
//     la main droite descend et remonte quand on change d'arme, et la main gauche montre l'objet qu'on utilise (geste3D, anim3d.go). Réduites ou sans
//     animations, elles ne balancent plus ; la flamme, dessinée ici, ne vacille qu'en
//     animations complètes.
//
// Invariants : une pièce par arme de armesPoupee (même ordre), aucune image de mains/
// inutilisée, et au repos le haut du tiers central de la vue reste libre (tests).

//go:embed mains/*.png
var mainsFS embed.FS

// Poings, en pixels de rendu (largeur3D × hauteur3D) : la projection des poses de
// mains/mains.py (POING_DROIT, POING_GAUCHE, POING_OBJET) ; à changer avec elles.
const (
	poingDroitX, poingDroitY   = 492.0, 291.0
	poingGaucheX, poingGaucheY = 140.0, 281.0
	poingObjetX, poingObjetY   = 241.0, 281.0
	// um : l'unité des gestes, un pixel de la vue d'origine (368 de large) ; les amplitudes
	// des gestes s'y expriment et suivent la largeur de la vue.
	um           = largeur3D / 368.0
	hautObjet    = 60 * um // hauteur d'un objet montré par la main gauche
	bandeMailles = 5       // hauteur des rangs de mailles sur la manche (pixels)
)

// piecesArmes : la pièce tenue en main droite pour chaque arme de la poupée (armesPoupee).
var piecesArmes = [...]string{"poing", "poignard", "dague", "lance", "massue", "sabre",
	"cimeterre", "epee", "epee-deux-mains", "epee-elfique", "hache", "arc", "fleche",
	"dague-elfique", "epee-de-glace", "epee-vampirique"}

// piecesFixes : les pièces qui ne dépendent pas de l'arme.
var piecesFixes = []string{"bras-droit", "bras-gauche", "torche", "main-objet"}

// pieceMain : une image de mains/ et ses zones, avec le rectangle de ses pixels opaques et
// son sommet (le haut de la torche, où brûle la flamme).
type pieceMain struct {
	couleur, zones *image.RGBA
	boite          image.Rectangle
	sommet         image.Point
}

// mains3D : ce qu'il faut pour dessiner les mains à une image.
type mains3D struct {
	poupee  ecrans.Poupee
	geste   geste3D
	marche  float64 // progression d'un pas (0 à 1), négative à l'arrêt
	image   int
	niveau  ecrans.NiveauAnimations
	lumiere [3]float32
}

// teinteMains : la peau et la manche d'une image, et si la manche est une cotte de mailles.
type teinteMains struct {
	peau, manche [3]uint8
	mailles      bool
}

// Couleurs des mains : peau par race (poupee.go : corpsPoupee), gantelets, manches par armure.
var (
	peauRace       = [...][3]uint8{{224, 172, 130}, {224, 172, 130}, {205, 150, 115}, {240, 205, 170}, {215, 160, 120}}
	couleurGant    = [3]uint8{150, 156, 168}
	manchesArmure  = [...][3]uint8{{110, 80, 55}, {122, 80, 42}, {100, 66, 36}, {142, 142, 148}, {96, 96, 102}, {176, 181, 192}, {200, 214, 236}}
	armureMailles  = 3
	couleursFlamme = [...][3]uint8{{230, 70, 20}, {255, 150, 30}, {255, 235, 140}}
)

// chargerMains lit les pièces de mains/ (image et zones).
func chargerMains() (map[string]pieceMain, error) {
	lire := func(nom string) (*image.RGBA, error) {
		f, err := mainsFS.Open(path.Join("mains", nom))
		if err != nil {
			return nil, err
		}
		img, _, err := image.Decode(f)
		_ = f.Close() // fichier embarqué : sa fermeture n'échoue pas
		if err != nil {
			return nil, err
		}
		rgba := image.NewRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
		return rgba, nil
	}
	entrees, err := mainsFS.ReadDir("mains")
	if err != nil {
		return nil, err
	}
	pieces := map[string]pieceMain{}
	for _, e := range entrees {
		nom, ok := strings.CutSuffix(e.Name(), ".png")
		if !ok || strings.HasSuffix(nom, "-zones") {
			continue
		}
		c, err := lire(e.Name())
		if err != nil {
			return nil, err
		}
		z, err := lire(nom + "-zones.png")
		if err != nil {
			return nil, err
		}
		bo := boiteOpaque(c)
		pieces[nom] = pieceMain{couleur: c, zones: z, boite: bo, sommet: sommetOpaque(c, bo)}
	}
	return pieces, nil
}

// sommetOpaque : le milieu de la plus haute ligne opaque de l'image.
func sommetOpaque(img *image.RGBA, bo image.Rectangle) image.Point {
	n, somme := 0, 0
	for x := bo.Min.X; x < bo.Max.X; x++ {
		if img.RGBAAt(x, bo.Min.Y).A >= 0x80 {
			n, somme = n+1, somme+x
		}
	}
	if n == 0 {
		return bo.Min
	}
	return image.Pt(somme/n, bo.Min.Y)
}

// dessinerMains pose les deux mains sur r.pix.
func (r *rendeur3D) dessinerMains(m mains3D) {
	vacille := m.niveau == ecrans.AnimationsCompletes
	fl := flamme(m.image, vacille)
	l := attenuer(m.lumiere, float32(fl))
	bx, by := m.balancement()
	g := m.geste
	if g.recul >= 0 {
		s := math.Sin(math.Pi * g.recul)
		bx, by = bx+6*um*s, by+18*um*s
	}
	race := m.poupee.Race
	if race < 0 || race >= len(peauRace) {
		race = 0
	}
	te := teinteMains{peau: peauRace[race], manche: manchesArmure[0], mailles: m.poupee.Armure == armureMailles}
	if m.poupee.Gantelets {
		te.peau = couleurGant
	}
	if a := m.poupee.Armure; a > 0 && a < len(manchesArmure) {
		te.manche = manchesArmure[a]
	}
	r.mainGauche(m, fl, bx, by, te, l)
	r.mainDroite(m, bx, by, te, l)
}

// balancement : le déplacement des mains pendant un pas, et leur respiration au repos.
func (m mains3D) balancement() (float64, float64) {
	if m.niveau != ecrans.AnimationsCompletes {
		return 0, 0
	}
	y := 1.5 * um * math.Sin(float64(m.image)*0.045)
	if m.marche < 0 {
		return 0, y
	}
	return 6 * um * math.Sin(2*math.Pi*m.marche), y + 6*um*math.Abs(math.Sin(math.Pi*m.marche))
}

// mainDroite : le bras, puis le poing et l'arme, qui tournent autour du poing pendant un coup.
func (r *rendeur3D) mainDroite(m mains3D, bx, by float64, te teinteMains, l [3]float32) {
	dx, dy, angle := bx, by, 0.0
	arme := 0
	if a := m.poupee.Arme; a > 0 && a < len(piecesArmes) {
		arme = a
	}
	g := m.geste
	switch {
	case g.attaque >= 0 && arme != 0:
		ax, ay, da := coupDEpee(g.attaque)
		dx, dy, angle = dx+ax, dy+ay, da
	case g.attaque >= 0: // à mains nues : un coup de poing droit devant
		s := math.Sin(math.Pi * g.attaque)
		dx, dy = dx-70*um*s, dy-30*um*s
	case g.lancer >= 0:
		s := math.Sin(math.Pi * g.lancer)
		dx, dy, angle = dx-35*um*s, dy-28*um*s, -0.5*s
	}
	if g.changeArme >= 0 { // la main descend hors de la vue et remonte avec l'arme maniée
		dy += 190 * um * plateau(g.changeArme)
	}
	r.piece("bras-droit", dx, dy, 0, poingDroitX, poingDroitY, te, l)
	r.piece(piecesArmes[arme], dx, dy, angle, poingDroitX, poingDroitY, te, l)
}

// coupDEpee : l'élan (l'arme se lève), le coup (elle balaie vers la gauche) puis le retour ;
// le décalage du poing et la rotation de l'arme autour de lui.
func coupDEpee(f float64) (dx, dy, da float64) {
	const elan, coup = 0.25, 0.55
	switch {
	case f < elan:
		g := lisser(f / elan)
		return 0, -10 * um * g, 0.35 * g
	case f < coup:
		g := lisser((f - elan) / (coup - elan))
		return -90 * um * g, um * (-10 + 30*g), 0.35 - 1.75*g
	}
	g := lisser((f - coup) / (1 - coup))
	return -90 * um * (1 - g), 20 * um * (1 - g), -1.4 * (1 - g)
}

// mainGauche : le bras, la torche et sa flamme ; quand on utilise un objet, la torche
// s'abaisse et une main montre l'objet.
func (r *rendeur3D) mainGauche(m mains3D, fl, bx, by float64, te teinteMains, l [3]float32) {
	dx, dy := -bx, by
	montre := 0.0
	if m.geste.objet >= 0 {
		montre = plateau(m.geste.objet)
		dy += 190 * um * montre // la torche et sa flamme sortent de la vue
	}
	r.piece("bras-gauche", dx, dy, 0, poingGaucheX, poingGaucheY, te, l)
	r.piece("torche", dx, dy, 0, poingGaucheX, poingGaucheY, te, l)
	if t, ok := r.mains["torche"]; ok {
		r.flamme(float64(t.sommet.X)+dx, float64(t.sommet.Y)+dy-2*um, fl, m.image)
	}
	if img := r.images[m.geste.imageObjet]; img != nil && montre > 0 {
		ox, oy := poingObjetX-bx, float64(hauteur3D)+(40-85*montre)*um+by // le poing qui tient l'objet
		r.imageTournee(img, ox, oy-14*um, 0, hautObjet, l)
		r.piece("main-objet", ox-poingObjetX, oy-poingObjetY, 0, poingObjetX, poingObjetY, te, l)
	}
}

// plateau : 0 → 1 au premier quart, 1 ensuite, puis 1 → 0 au dernier quart.
func plateau(f float64) float64 {
	switch {
	case f < 0.25:
		return lisser(f / 0.25)
	case f > 0.75:
		return lisser((1 - f) / 0.25)
	}
	return 1
}

// piece : la pièce nom de mains/, tournée de angle autour de (px, py) puis décalée de
// (dx, dy) ; la peau et la manche prennent leur teinte, le tout la lumière l.
func (r *rendeur3D) piece(nom string, dx, dy, angle, px, py float64, te teinteMains, l [3]float32) {
	p, ok := r.mains[nom]
	if !ok || p.boite.Empty() {
		return
	}
	// le carré qui contient la pièce quelle que soit sa rotation autour du pivot
	rayon := 0.0
	for _, c := range []image.Point{p.boite.Min, p.boite.Max, {p.boite.Min.X, p.boite.Max.Y}, {p.boite.Max.X, p.boite.Min.Y}} {
		rayon = max(rayon, math.Hypot(float64(c.X)-px, float64(c.Y)-py))
	}
	if angle == 0 {
		rayon = 0
	}
	cx, cy := px+dx, py+dy
	x0, x1 := float64(p.boite.Min.X)+dx, float64(p.boite.Max.X)+dx
	y0, y1 := float64(p.boite.Min.Y)+dy, float64(p.boite.Max.Y)+dy
	if rayon > 0 {
		x0, x1, y0, y1 = cx-rayon, cx+rayon, cy-rayon, cy+rayon
	}
	cs, sn := math.Cos(angle), math.Sin(angle)
	for y := max(int(y0), 0); y < min(int(y1)+1, hauteur3D); y++ {
		for x := max(int(x0), 0); x < min(int(x1)+1, largeur3D); x++ {
			ex, ey := float64(x)+0.5-cx, float64(y)+0.5-cy
			sx := int(math.Floor(ex*cs + ey*sn + px)) // rotation inverse
			sy := int(math.Floor(-ex*sn + ey*cs + py))
			if !image.Pt(sx, sy).In(p.boite) {
				continue
			}
			c := p.couleur.RGBAAt(sx, sy)
			if c.A < 0x80 {
				continue
			}
			r.point3D(x, y, te.colorer(c, p.zones.RGBAAt(sx, sy), sy, l))
		}
	}
}

// colorer : la couleur éclairée d'un pixel de pièce : la peau et la manche, rendues en gris,
// prennent leur teinte ; la cotte de mailles raye la manche.
func (te teinteMains) colorer(c, zone color.RGBA, y int, l [3]float32) [3]float32 {
	gris := float32(c.R) / 255
	switch {
	case zone.R >= 0x80:
		return eclairee(te.peau, l, 1.1*gris)
	case zone.G >= 0x80:
		f := 1.1 * gris
		if te.mailles && y/bandeMailles%2 == 0 {
			f *= 0.78
		}
		return eclairee(te.manche, l, f)
	}
	return eclairee([3]uint8{c.R, c.G, c.B}, l, 1.1)
}

// point3D : pose un pixel éclairé s'il tombe dans l'image.
func (r *rendeur3D) point3D(x, y int, c [3]float32) {
	if x < 0 || y < 0 || x >= largeur3D || y >= hauteur3D {
		return
	}
	o := (y*largeur3D + x) * 4
	r.pix[o], r.pix[o+1], r.pix[o+2], r.pix[o+3] = uint8(min(c[0], 255)), uint8(min(c[1], 255)), uint8(min(c[2], 255)), 0xFF
}

func eclairee(c [3]uint8, l [3]float32, f float32) [3]float32 {
	return [3]float32{float32(c[0]) * l[0] * f, float32(c[1]) * l[1] * f, float32(c[2]) * l[2] * f}
}

// boiteOpaque : le rectangle des pixels opaques d'une image.
func boiteOpaque(img *image.RGBA) image.Rectangle {
	var bo image.Rectangle
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A >= 0x80 {
				bo = bo.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return bo
}

// poignee : la ligne où se tient l'objet : le milieu du trou que la main de la poupée
// laisse dans la pièce (la plus longue suite de lignes vides), sinon vers le bas.
func poignee(img *image.RGBA, bo image.Rectangle) float64 {
	meilleur, debut, long := -1.0, -1, 0
	for y := bo.Min.Y; y <= bo.Max.Y; y++ {
		vide := y < bo.Max.Y
		for x := bo.Min.X; vide && x < bo.Max.X; x++ {
			vide = img.RGBAAt(x, y).A < 0x80
		}
		switch {
		case vide && debut < 0:
			debut = y
		case !vide && debut >= 0:
			if y-debut > long {
				meilleur, long = float64(debut+y)/2, y-debut
			}
			debut = -1
		}
	}
	if meilleur < 0 {
		return float64(bo.Min.Y) + 0.85*float64(bo.Dy())
	}
	return meilleur
}

// imageTournee : la partie opaque de img (un objet montré), agrandie à la hauteur haut,
// tournée de angle autour de sa poignée posée en (cx, cy).
func (r *rendeur3D) imageTournee(img *image.RGBA, cx, cy, angle, haut float64, l [3]float32) {
	bo := boiteOpaque(img)
	if bo.Empty() {
		return
	}
	ech := min(max(haut/float64(bo.Dy()), 2), 7)
	px, py := float64(bo.Min.X+bo.Max.X)/2, poignee(img, bo)
	rayon := ech * math.Hypot(float64(bo.Dx()), float64(bo.Dy()))
	cs, sn := math.Cos(angle), math.Sin(angle)
	for y := max(int(cy-rayon), 0); y < min(int(cy+rayon)+1, hauteur3D); y++ {
		for x := max(int(cx-rayon), 0); x < min(int(cx+rayon)+1, largeur3D); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			sx := (dx*cs+dy*sn)/ech + px // rotation inverse
			sy := (-dx*sn+dy*cs)/ech + py
			ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
			if !image.Pt(ix, iy).In(bo) {
				continue
			}
			c := img.RGBAAt(ix, iy)
			if c.A >= 0x80 {
				r.point3D(x, y, eclairee([3]uint8{c.R, c.G, c.B}, l, 1.1))
			}
		}
	}
}

// flamme : trois couches (rouge, orange, cœur jaune) qui vacillent et dansent ; elle brille
// d'elle-même. (cx, cy) est le bas de la flamme, posé sur l'étoupe de la torche.
func (r *rendeur3D) flamme(cx, cy, fl float64, t int) {
	danse := 2.5 * um * math.Sin(float64(t)*0.31)
	for k, c := range couleursFlamme {
		rx := (9.0 - 2.6*float64(k)) * um
		ry := (24.0 - 6.5*float64(k)) * um * fl
		col := [3]float32{float32(c[0]), float32(c[1]), float32(c[2])}
		for y := int(cy - ry); y <= int(cy+rx); y++ {
			for x := int(cx - rx - 3*um); x <= int(cx+rx+3*um); x++ {
				dy := float64(y) + 0.5 - cy
				h := ry
				if dy > 0 {
					h = rx // le bas de la flamme est rond, le haut s'effile
				}
				off := danse * math.Max(0, -dy) / ry // la pointe danse plus que la base
				dx := float64(x) + 0.5 - cx - off
				lar := rx * math.Sqrt(math.Max(0, 1-(dy*dy)/(h*h)))
				if dy < 0 {
					lar *= 1 + dy/(2*ry) // effilée vers le haut
				}
				if math.Abs(dx) <= lar {
					r.point3D(x, y, col)
				}
			}
		}
	}
}
