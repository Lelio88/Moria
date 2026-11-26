package fenetre

import (
	"image"
	"image/draw"
	"math"
	"path"
	"runtime"
	"sync"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Vue première personne : un lancer de rayons façon Wolfenstein (murs par colonnes, sol et
// plafond texturés ligne par ligne, monstres et objets en images debout), calculé sur le
// processeur dans une petite image (largeur3D × hauteur3D) que la fenêtre agrandit.
//
// Choix non évidents :
//   - La scène vient des tuiles de l'écran, pas du cœur : on ne voit en première personne
//     que ce que la carte montrerait (monstres hors de vue absents, apparences trompeuses,
//     hallucinations). Une case jamais vue n'est ni mur ni sol connu : le sol et le plafond
//     s'y prolongent mais se noient dans une brume qui s'épaissit à chaque case traversée,
//     et ce qui est derrière s'y efface. Rien n'y trahit la forme des lieux.
//   - Les murs font deux cases de haut et les yeux sont près du sol : le plafond paraît haut.
//     Le sol porte 2 × 2 dalles par case. Les cases particulières (escalier, eau, magasin,
//     trappe, piège) posent leur tuile de carte au sol.
//   - La caméra glisse d'une case à l'autre et tourne en quelques images (camera3D) ; un saut
//     (escalier, téléportation) la pose sans glisser.
//
// Coordonnées : une case de carte (colonne 1..79, ligne 2..24 de l'écran) est la case (x, y)
// de la scène, x = colonne-1, y = ligne-2 ; la caméra est au centre de sa case (+0,5).

// Image de la vue, en pixels de rendu (agrandie quatre fois à l'écran : tout le canevas,
// 2528 × 1408).
const (
	largeur3D = 632
	hauteur3D = 352
	// focale3D : pixels de rendu par case à une case de distance, à la verticale ; liée à
	// la largeur (et non à la hauteur) pour que changer le format de la vue ne l'étire pas.
	focale3D   = largeur3D / 2
	echelle3D  = 4
	hautMurs   = 2.0  // en cases
	hautYeux   = 0.62 // en cases
	dallesSol  = 2    // dalles par case et par côté
	champVue   = 66.0 // degrés
	portee3D   = 24.0 // au-delà, le noir
	ombreCote  = 0.78 // une face nord-sud un peu plus sombre
	gainPlafon = 0.85
	tailleObj  = 0.45 // objets posés au sol (fraction de la hauteur d'une case de mur)
	tailleMons = 0.85
	// Brume des cases jamais vues : la lumière y perd une part par case traversée ; sous le
	// seuil, on ne dessine plus rien.
	densiteBrume    = 0.9
	seuilBrume      = 0.02
	maxTronconsNuit = 6
)

// genreCase3D : ce qu'est une case pour le lancer de rayons.
type genreCase3D uint8

const (
	caseNuit genreCase3D = iota // jamais vue
	caseSol
	caseMur
)

// sprite3D : un monstre, un objet ou un effet (projectile, éclat) debout dans la scène.
type sprite3D struct {
	x, y        float64 // centre, en cases
	image       string  // vide : un carré de la couleur donnée
	couleur     [3]uint8
	taille      float64 // côté, en cases
	z           float64 // hauteur du bas au-dessus du sol, en cases
	voile       float32 // transparence, de 0 (opaque) à 1 (invisible)
	eclat       float32 // part de la teinte de l'éclat (coup porté), de 0 à 1
	teinteEclat [3]uint8
	lueur       bool // brille de lui-même : ni torche ni brume
}

// scene3D : la carte vue par la caméra.
type scene3D struct {
	cases  [lignesCarte][colonnesCarte]genreCase3D
	decals [lignesCarte][colonnesCarte]string // tuile de carte posée au sol (vide : aucune)
	objets []sprite3D
	niveau int
}

// camera3D : la position (en cases) et l'angle (radians) du regard.
type camera3D struct{ x, y, angle float64 }

// scenePour lit la scène dans l'écran d'une partie.
func scenePour(v *instantane) scene3D {
	var s scene3D
	pn := v.panneau
	if pn != nil && pn.Vue3D != nil {
		s.niveau = pn.Vue3D.Niveau
	}
	for y := range lignesCarte {
		for x := range colonnesCarte {
			t := v.cases[y+premiereLigneCarte-1][x].Tuile
			terrain := t
			switch t.Genre {
			case ecrans.TuileMonstre, ecrans.TuileObjet:
				taille := tailleMons
				if t.Genre == ecrans.TuileObjet {
					taille = tailleObj
				}
				if nom, ok := nomImage(t); ok {
					s.objets = append(s.objets, sprite3D{x: float64(x) + 0.5, y: float64(y) + 0.5, image: nom, taille: taille})
				}
				terrain = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainSol}
				if pn != nil && pn.Fonds[y+premiereLigneCarte-1][x].Genre == ecrans.TuileTerrain {
					terrain = pn.Fonds[y+premiereLigneCarte-1][x]
				}
			case ecrans.TuileJoueur:
				terrain = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainSol}
				if pn != nil && pn.Fonds[y+premiereLigneCarte-1][x].Genre == ecrans.TuileTerrain {
					terrain = pn.Fonds[y+premiereLigneCarte-1][x]
				}
			}
			s.cases[y][x], s.decals[y][x] = genreDe(terrain)
		}
	}
	return s
}

// genreDe : le genre d'une case de terrain, et la tuile qu'elle pose au sol.
func genreDe(t ecrans.Tuile) (genreCase3D, string) {
	if t.Genre != ecrans.TuileTerrain {
		return caseNuit, ""
	}
	switch t.Code {
	case ecrans.TerrainMur:
		return caseMur, ""
	case ecrans.TerrainSol:
		return caseSol, ""
	}
	nom, _ := nomImage(t)
	return caseSol, nom
}

// cameraPour : la caméra d'une partie, au centre de la case du joueur, dans le sens du regard.
func cameraPour(pn *ecrans.Panneau) camera3D {
	r := pn.Vue3D.Regard
	return camera3D{x: float64(pn.Joueur.X-1) + 0.5, y: float64(pn.Joueur.Y-premiereLigneCarte) + 0.5,
		angle: math.Atan2(float64(r.Y), float64(r.X))}
}

// genreEn : le genre de la case (x, y) ; hors de la carte, le noir (jamais vu).
func (s *scene3D) genreEn(x, y int) genreCase3D {
	if x < 0 || y < 0 || x >= colonnesCarte || y >= lignesCarte {
		return caseNuit
	}
	return s.cases[y][x]
}

// rendeur3D : l'image de la vue et ce qu'il faut pour la calculer.
type rendeur3D struct {
	pix     []uint8 // RGBA, largeur3D × hauteur3D
	zbuf    [largeur3D]float64
	rayons  [largeur3D]rayon3D
	decors  [nbDecors]decor
	images  map[string]*image.RGBA // tuiles de carte et pièces de la poupée
	mains   map[string]pieceMain   // mains du héros en première personne (mains3d.go)
	lumiere [3]float32
	vue     base3D // le repère de la dernière caméra rendue
}

// rayon3D : ce que le rayon d'une colonne a traversé : le mur touché, et les tronçons passés
// dans des cases jamais vues (la brume).
type rayon3D struct {
	dist   float64
	cote   int
	mx, my int
	nuit   [maxTronconsNuit][2]float64
	nNuit  int
}

// base3D : la caméra et son repère (direction du regard, plan de l'écran).
type base3D struct {
	cam                      camera3D
	dirX, dirY, planX, planY float64
}

func baseDe(cam camera3D) base3D {
	dirX, dirY := math.Cos(cam.angle), math.Sin(cam.angle)
	plan := math.Tan(champVue * math.Pi / 360)
	return base3D{cam: cam, dirX: dirX, dirY: dirY, planX: -dirY * plan, planY: dirX * plan}
}

// projeter : la colonne (en pixels de rendu) et la profondeur du point (x, y) de la scène ;
// faux s'il est derrière la caméra ou trop près d'elle.
func (b base3D) projeter(x, y float64) (sx, tz float64, ok bool) {
	inv := 1 / (b.planX*b.dirY - b.dirX*b.planY)
	dx, dy := x-b.cam.x, y-b.cam.y
	tz = inv * (-b.planY*dx + b.planX*dy)
	if tz < 0.2 {
		return 0, tz, false
	}
	tx := inv * (b.dirY*dx - b.dirX*dy)
	return largeur3D / 2 * (1 + tx/tz), tz, true
}

// hauteurEcran : la ligne (en pixels de rendu) d'un point à z cases au-dessus du sol, à la
// profondeur tz.
func hauteurEcran(z, tz float64) float64 {
	return hauteur3D/2 + (hautYeux-z)*focale3D/tz
}

func nouveauRendeur3D() (*rendeur3D, error) {
	d, err := chargerDecors()
	if err != nil {
		return nil, err
	}
	m, err := chargerMains()
	if err != nil {
		return nil, err
	}
	r := &rendeur3D{pix: make([]uint8, largeur3D*hauteur3D*4), decors: d, images: map[string]*image.RGBA{}, mains: m}
	for _, dossier := range dossiersImages {
		entrees, err := imagesFS.ReadDir(dossier)
		if err != nil {
			return nil, err
		}
		for _, e := range entrees {
			if path.Ext(e.Name()) != ".png" {
				continue
			}
			f, err := imagesFS.Open(path.Join(dossier, e.Name()))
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
			r.images[e.Name()] = rgba
		}
	}
	return r, nil
}

// lumiereA : la lumière de la torche à la distance d (en cases).
func (r *rendeur3D) lumiereA(d float64) [3]float32 {
	v := float32(min(max(1.35/(1+0.035*d*d), 0.04), 1))
	return [3]float32{v * r.lumiere[0], v * r.lumiere[1], v * r.lumiere[2]}
}

// brume : la part de lumière qui traverse, dans la colonne x jusqu'à la distance d, les cases
// jamais vues (1 : aucune brume).
func (r *rendeur3D) brume(x int, d float64) float32 {
	ry := &r.rayons[x]
	l := 0.0
	for i := range ry.nNuit {
		a, b := ry.nuit[i][0], ry.nuit[i][1]
		if d <= a {
			break
		}
		l += min(d, b) - a
	}
	if l <= 0 {
		return 1
	}
	return float32(math.Exp(-densiteBrume * l))
}

func attenuer(l [3]float32, f float32) [3]float32 { return [3]float32{l[0] * f, l[1] * f, l[2] * f} }

func (r *rendeur3D) poser(x, y int, cr, cg, cb uint8, l [3]float32) {
	o := (y*largeur3D + x) * 4
	r.pix[o] = uint8(min(float32(cr)*l[0], 255))
	r.pix[o+1] = uint8(min(float32(cg)*l[1], 255))
	r.pix[o+2] = uint8(min(float32(cb)*l[2], 255))
	r.pix[o+3] = 0xFF
}

// melanger pose une couleur déjà éclairée en laissant voir le fond de voile (0 : opaque).
func (r *rendeur3D) melanger(x, y int, cr, cg, cb float32, voile float32) {
	o := (y*largeur3D + x) * 4
	k := 1 - voile
	r.pix[o] = uint8(min(float32(r.pix[o])*voile+cr*k, 255))
	r.pix[o+1] = uint8(min(float32(r.pix[o+1])*voile+cg*k, 255))
	r.pix[o+2] = uint8(min(float32(r.pix[o+2])*voile+cb*k, 255))
	r.pix[o+3] = 0xFF
}

// rendre calcule la vue de la caméra dans r.pix.
func (r *rendeur3D) rendre(s *scene3D, cam camera3D) {
	d := &r.decors[numeroDecor(s.niveau)]
	r.lumiere = d.lumiere
	r.vue = baseDe(cam)
	clear(r.pix)
	r.lancerRayons(s)
	r.solPlafond(s, d)
	r.murs(s, d)
	r.sprites(s)
}

// lancerRayons : un rayon par colonne, case à case (DDA), jusqu'au premier mur ; il note
// les tronçons passés dans des cases jamais vues.
func (r *rendeur3D) lancerRayons(s *scene3D) {
	b := r.vue
	cam := b.cam
	for x := range largeur3D {
		cam01 := 2*float64(x)/largeur3D - 1
		rx, ry := b.dirX+b.planX*cam01, b.dirY+b.planY*cam01
		mx, my := int(math.Floor(cam.x)), int(math.Floor(cam.y))
		ddx, ddy := math.Inf(1), math.Inf(1)
		if rx != 0 {
			ddx = math.Abs(1 / rx)
		}
		if ry != 0 {
			ddy = math.Abs(1 / ry)
		}
		sx, sy := 1, 1
		sdx, sdy := (float64(mx)+1-cam.x)*ddx, (float64(my)+1-cam.y)*ddy
		if rx < 0 {
			sx, sdx = -1, (cam.x-float64(mx))*ddx
		}
		if ry < 0 {
			sy, sdy = -1, (cam.y-float64(my))*ddy
		}
		ra := &r.rayons[x]
		*ra = rayon3D{dist: portee3D}
		dansNuit := s.genreEn(mx, my) == caseNuit
		if dansNuit {
			ra.ouvrirNuit(0)
		}
		for range 4 * (colonnesCarte + lignesCarte) {
			var t float64 // distance où le rayon passe dans la case suivante
			if sdx < sdy {
				t, sdx, mx, ra.cote = sdx, sdx+ddx, mx+sx, 0
			} else {
				t, sdy, my, ra.cote = sdy, sdy+ddy, my+sy, 1
			}
			if t >= portee3D {
				break
			}
			g := s.genreEn(mx, my)
			if g == caseNuit && !dansNuit {
				ra.ouvrirNuit(t)
			} else if g != caseNuit && dansNuit {
				ra.nuit[ra.nNuit-1][1] = t
			}
			dansNuit = g == caseNuit
			if g == caseMur {
				ra.dist, ra.mx, ra.my = t, mx, my
				break
			}
		}
		r.zbuf[x] = ra.dist
	}
}

// ouvrirNuit : un tronçon de brume commence à la distance t ; s'il y en a trop, le dernier
// court jusqu'au bout.
func (ra *rayon3D) ouvrirNuit(t float64) {
	if ra.nNuit == maxTronconsNuit {
		ra.nuit[ra.nNuit-1][1] = portee3D
		return
	}
	ra.nuit[ra.nNuit] = [2]float64{t, portee3D}
	ra.nNuit++
}

// solPlafond : chaque ligne sous l'horizon (au-dessus, pour le plafond) est à une distance
// connue ; on y suit le rayon de gauche à droite. Une case jamais vue garde son sol et son
// plafond, noyés dans la brume.
func (r *rendeur3D) solPlafond(s *scene3D, d *decor) {
	enParallele(hauteur3D, func(y int) { r.solLigne(s, d, y) })
}

// solLigne : une ligne de sol ou de plafond (les lignes sont indépendantes).
func (r *rendeur3D) solLigne(s *scene3D, d *decor, y int) {
	b := r.vue
	h := float64(hauteur3D)
	{
		var dist float64
		var surf *bande
		var rep, numSurf int
		gain := float32(1)
		switch {
		case float64(y) > h/2:
			dist = hautYeux * focale3D / (float64(y) - h/2)
			surf, rep, numSurf = d.sol, dallesSol, surfaceSol
		case float64(y) < h/2:
			dist = (hautMurs - hautYeux) * focale3D / (h/2 - float64(y))
			surf, rep, numSurf, gain = d.plafond, 1, surfacePlafond, gainPlafon
		default:
			return
		}
		if dist > portee3D {
			return
		}
		l := attenuer(r.lumiereA(dist), gain)
		for x := range largeur3D {
			if dist > r.zbuf[x] {
				continue // derrière le mur de la colonne
			}
			br := r.brume(x, dist)
			if br < seuilBrume {
				continue
			}
			cam01 := 2*float64(x)/largeur3D - 1
			wx := b.cam.x + dist*(b.dirX+b.planX*cam01)
			wy := b.cam.y + dist*(b.dirY+b.planY*cam01)
			cx, cy := int(math.Floor(wx)), int(math.Floor(wy))
			g := s.genreEn(cx, cy)
			if g == caseMur {
				continue
			}
			fx, fy := wx*float64(rep), wy*float64(rep)
			ix, iy := int(math.Floor(fx)), int(math.Floor(fy))
			a := surf.choisir(ix, iy, numSurf, s.niveau)
			cr, cg, cb := surf.texelOriente(a, fx-float64(ix), fy-float64(iy))
			if numSurf == surfaceSol && g == caseSol && s.decals[cy][cx] != "" {
				cr, cg, cb = r.decalcomanie(s.decals[cy][cx], wx-float64(cx), wy-float64(cy), cr, cg, cb)
			}
			r.poser(x, y, cr, cg, cb, attenuer(l, br))
		}
	}
}

// decalcomanie : la tuile de carte posée au sol, sur la texture du sol.
func (r *rendeur3D) decalcomanie(nom string, u, v float64, cr, cg, cb uint8) (uint8, uint8, uint8) {
	img, ok := r.images[nom]
	if !ok {
		return cr, cg, cb
	}
	b := img.Bounds()
	px := img.RGBAAt(b.Min.X+min(int(u*float64(b.Dx())), b.Dx()-1), b.Min.Y+min(int(v*float64(b.Dy())), b.Dy()-1))
	if px.A < 0x80 {
		return cr, cg, cb
	}
	return px.R, px.G, px.B
}

// murs : la colonne de mur que chaque rayon a touchée.
func (r *rendeur3D) murs(s *scene3D, d *decor) {
	enParallele(largeur3D, func(x int) { r.murColonne(s, d, x) })
}

// murColonne : la colonne de mur du rayon x (les colonnes sont indépendantes).
func (r *rendeur3D) murColonne(s *scene3D, d *decor, x int) {
	b := r.vue
	h := float64(hauteur3D)
	{
		ra := &r.rayons[x]
		if ra.dist >= portee3D {
			return
		}
		br := r.brume(x, ra.dist)
		if br < seuilBrume {
			return
		}
		cam01 := 2*float64(x)/largeur3D - 1
		rx, ry := b.dirX+b.planX*cam01, b.dirY+b.planY*cam01
		dist := max(ra.dist, 1e-3)
		y0 := h/2 - (hautMurs-hautYeux)*focale3D/dist
		y1 := h/2 + hautYeux*focale3D/dist
		u := b.cam.x + dist*rx
		if ra.cote == 0 {
			u = b.cam.y + dist*ry
		}
		u -= math.Floor(u)
		l := attenuer(r.lumiereA(dist), br)
		if ra.cote == 1 {
			l = attenuer(l, ombreCote)
		}
		for y := max(int(y0), 0); y < min(int(y1), hauteur3D); y++ {
			z := hautMurs * (y1 - float64(y)) / (y1 - y0) // hauteur dans le mur, en cases
			etage := int(math.Floor(z))
			a := d.mur.choisir(ra.mx*2+ra.cote, ra.my*2+etage, surfaceMur, s.niveau)
			cr, cg, cb := d.mur.texelOriente(a, u, 1-(z-math.Floor(z)))
			r.poser(x, y, cr, cg, cb, l)
		}
	}
}

// sprites : monstres, objets et effets, du plus loin au plus proche, cachés par les murs.
func (r *rendeur3D) sprites(s *scene3D) {
	type vu struct {
		sp     sprite3D
		sx, tz float64
	}
	var vus []vu
	for _, sp := range s.objets {
		sx, tz, ok := r.vue.projeter(sp.x, sp.y)
		if !ok || tz > portee3D || sp.voile >= 1 {
			continue
		}
		vus = append(vus, vu{sp, sx, tz})
	}
	for i := 1; i < len(vus); i++ { // du plus loin au plus proche (peu d'objets : tri simple)
		for j := i; j > 0 && vus[j].tz > vus[j-1].tz; j-- {
			vus[j], vus[j-1] = vus[j-1], vus[j]
		}
	}
	for _, v := range vus {
		r.sprite(v.sp, v.sx, v.tz)
	}
}

// sprite dessine un sprite debout centré sur la colonne sx, à la profondeur tz.
func (r *rendeur3D) sprite(sp sprite3D, sx, tz float64) {
	taille := int(focale3D / tz * sp.taille)
	img := r.images[sp.image]
	if taille < 1 || (img == nil && sp.image != "") {
		return
	}
	basY := int(hauteurEcran(sp.z, tz))
	l := r.lumiereA(tz)
	if sp.lueur {
		l = [3]float32{1, 1, 1}
	}
	for i := range taille {
		x := int(sx) - taille/2 + i
		if x < 0 || x >= largeur3D || r.zbuf[x] < tz {
			continue
		}
		lx := l
		if !sp.lueur {
			lx = attenuer(l, r.brume(x, tz))
		}
		for j := range taille {
			y := basY - taille + j
			if y < 0 || y >= hauteur3D {
				continue
			}
			c, ok := sp.couleur, true
			if img != nil {
				b := img.Bounds()
				px := img.RGBAAt(b.Min.X+i*b.Dx()/taille, b.Min.Y+j*b.Dy()/taille)
				c, ok = [3]uint8{px.R, px.G, px.B}, px.A >= 0x80
			} else {
				c, ok = boule(c, i, j, taille)
			}
			if ok {
				r.poserSprite(x, y, sp, c, lx)
			}
		}
	}
}

// boule : le pixel (i, j) d'une boule de la couleur c dans un carré de côté taille, au cœur
// plus clair ; faux hors de la boule.
func boule(c [3]uint8, i, j, taille int) ([3]uint8, bool) {
	dx := (float64(i)+0.5)/float64(taille)*2 - 1
	dy := (float64(j)+0.5)/float64(taille)*2 - 1
	d2 := dx*dx + dy*dy
	if d2 > 1 {
		return c, false
	}
	k := 0.75 * (1 - d2)
	for n := range c {
		c[n] = uint8(float64(c[n]) + (255-float64(c[n]))*k)
	}
	return c, true
}

// poserSprite : un pixel de sprite, éclairé, illuminé de son éclat, fondu de son voile.
func (r *rendeur3D) poserSprite(x, y int, sp sprite3D, c [3]uint8, l [3]float32) {
	f := [3]float32{float32(c[0]) * l[0], float32(c[1]) * l[1], float32(c[2]) * l[2]}
	if sp.eclat > 0 {
		for k := range f {
			f[k] += (float32(sp.teinteEclat[k]) - f[k]) * sp.eclat
		}
	}
	r.melanger(x, y, f[0], f[1], f[2], sp.voile)
}

// Glissement de la caméra : images pour un pas ou un quart de tour.
const imagesMouvement3D = 9

// suivreCamera : la caméra à l'image donnée, qui glisse de depuis vers cible. Un écart de
// plus d'une case et demie (escalier, téléportation) se franchit d'un coup.
func suivreCamera(depuis, cible camera3D, debut, image int) camera3D {
	if math.Hypot(cible.x-depuis.x, cible.y-depuis.y) > 1.5 {
		return cible
	}
	t := min(max(float64(image-debut)/imagesMouvement3D, 0), 1)
	t = t * t * (3 - 2*t) // départ et arrivée en douceur
	da := math.Remainder(cible.angle-depuis.angle, 2*math.Pi)
	return camera3D{x: depuis.x + (cible.x-depuis.x)*t, y: depuis.y + (cible.y-depuis.y)*t,
		angle: depuis.angle + da*t}
}

// enParallele appelle f(i) pour i de 0 à n-1, réparti sur les processeurs. f ne doit écrire
// que ce qui revient à i (une ligne, une colonne) : le résultat ne dépend pas du découpage.
func enParallele(n int, f func(i int)) {
	parts := min(runtime.NumCPU(), 8)
	var wg sync.WaitGroup
	for p := range parts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := p; i < n; i += parts {
				f(i)
			}
		}()
	}
	wg.Wait()
}
