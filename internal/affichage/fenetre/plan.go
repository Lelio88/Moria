package fenetre

import "github.com/Lelio88/moria/internal/ecrans"

// Géométrie du canevas. La carte de l'original occupe 79 colonnes (la 80e reste vide) sur
// les lignes 2 à 24 ; ses cases deviennent des tuiles carrées. Le texte garde la forme de la
// police VGA 8 × 16, agrandie deux fois : 16 × 32. Sous l'écran 80 × 25, le panneau de la
// partie (panneau.go) porte le canevas aux proportions d'un écran 16:9 ; les écrans de texte
// (menus, fiches) sont centrés dans tout le canevas.
const (
	cote           = 32                  // côté d'une tuile, et hauteur de toute ligne
	largeurTexte   = 16                  // largeur d'un caractère
	colonnesCarte  = ecrans.Colonnes - 1 // regles/01 : la carte fait 79 colonnes
	largeurCanevas = colonnesCarte * cote
	hauteurCanevas = (ecrans.Lignes + lignesPanneau) * cote
	epaisseurCurs  = 4  // hauteur du curseur souligné, en pixels
	periodeCurseur = 16 // images par demi-période de clignotement (60 images par seconde)
)

// instantane est une copie de l'écran prise par Montrer.
type instantane struct {
	cases   [ecrans.Lignes][ecrans.Colonnes]ecrans.Cellule
	cx, cy  int             // curseur 1-based
	panneau *ecrans.Panneau // jamais modifié une fois joint à l'écran : partagé sans copie
	// inventaire : l'écran « i » (inventaire.go), dessiné à la place du texte s'il est là
	inventaire *ecrans.Inventaire
	// accueil : un menu du Remaster (menu3d.go), dessiné à la place du texte s'il est là
	accueil *ecrans.Accueil
	rendu   ecrans.Rendu
}

func copier(e *ecrans.Ecran) instantane {
	var v instantane
	for y := 1; y <= ecrans.Lignes; y++ {
		for x := 1; x <= ecrans.Colonnes; x++ {
			v.cases[y-1][x-1] = e.Case(x, y)
		}
	}
	v.cx, v.cy = e.Curseur()
	v.panneau = e.Panneau()
	v.inventaire = e.Inventaire()
	v.accueil = e.Accueil()
	v.rendu = e.Rendu()
	return v
}

// genreOrdre : ce qu'un ordre de dessin dessine.
type genreOrdre uint8

const (
	ordreRien      genreOrdre = iota
	ordreTuile                // image nommée, l × h
	ordreCaractere            // car, dans la couleur de texte
	ordreFond                 // rectangle plein de la couleur de fond
	ordreCurseur              // trait clignotant
	ordreTexte                // texte, dans sa teinte (panneau)
	ordreRect                 // rectangle plein de sa teinte (panneau)
)

// ordre est une chose à dessiner, en pixels du canevas.
type ordre struct {
	genre   genreOrdre
	x, y    int
	l, h    int
	image   string
	car     rune
	couleur ecrans.Couleur
	revele  bool // tuile d'une carte révélée par parchemin, jamais vue : teintée de vert
	texte   string
	teinte  teinte
	voile   float32 // transparence de 0 (opaque) à 1 (invisible) : fondus des animations
	echelle float64 // texte agrandi (titres des menus) ; 0 ou 1 : taille normale
}

// plan : les ordres de dessin d'un écran, et son curseur à part (il clignote).
type plan struct {
	ordres  []ordre
	curseur ordre
}

// planifier met l'écran en page. Un écran sans aucune tuile (menu, fiche, manuel, listes) est
// une grille de texte 80 × 25 centrée. Un écran de partie dessine ligne par ligne : une
// ligne qui porte des tuiles est en cases carrées (une case sans tuile y montre son
// caractère au centre), une ligne sans tuile (messages, barre d'état, ligne effacée) est du
// texte serré, aligné à gauche.
func planifier(v *instantane) plan {
	var p plan
	if !aDesTuiles(v) {
		x0 := (largeurCanevas - ecrans.Colonnes*largeurTexte) / 2
		y0 := (hauteurCanevas - ecrans.Lignes*cote) / 2
		for y := 1; y <= ecrans.Lignes; y++ {
			p.ordres = ligneDeTexte(p.ordres, v, y, x0, y0)
		}
		p.curseur = curseur(x0+(v.cx-1)*largeurTexte, v.cy, largeurTexte)
		p.curseur.y += y0
		return p
	}
	for y := 1; y <= ecrans.Lignes; y++ {
		if !ligneATuiles(v, y) {
			p.ordres = ligneDeTexte(p.ordres, v, y, 0, 0)
			continue
		}
		p.ordres = ligneDeTuiles(p.ordres, v, y)
	}
	if ligneATuiles(v, v.cy) {
		p.curseur = curseur((v.cx-1)*cote, v.cy, cote)
	} else {
		p.curseur = curseur((v.cx-1)*largeurTexte, v.cy, largeurTexte)
	}
	return p
}

func aDesTuiles(v *instantane) bool {
	for y := 1; y <= ecrans.Lignes; y++ {
		if ligneATuiles(v, y) {
			return true
		}
	}
	return false
}

func ligneATuiles(v *instantane, y int) bool {
	for _, k := range v.cases[y-1] {
		if k.Tuile.Genre != ecrans.TuileAucune {
			return true
		}
	}
	return false
}

// ligneDeTexte : la ligne y en caractères de largeurTexte, à partir de (x0, y0).
func ligneDeTexte(out []ordre, v *instantane, y, x0, y0 int) []ordre {
	for x, k := range v.cases[y-1] {
		px, py := x0+x*largeurTexte, y0+(y-1)*cote
		out = caractere(out, k, px, py, largeurTexte)
	}
	return out
}

// ligneDeTuiles : la ligne y en cases carrées.
func ligneDeTuiles(out []ordre, v *instantane, y int) []ordre {
	for x, k := range v.cases[y-1] {
		px, py := x*cote, (y-1)*cote
		if px >= largeurCanevas {
			break // 80e colonne : hors de la carte, toujours vide
		}
		if v.panneau != nil {
			if fond, ok := nomImage(v.panneau.Fonds[y-1][x]); ok {
				out = append(out, ordre{genre: ordreTuile, x: px, y: py, l: cote, h: cote, image: fond,
					revele: k.Couleur == ecrans.VertClair})
			}
		}
		if v.panneau != nil && k.Tuile == (ecrans.Tuile{Genre: ecrans.TuileJoueur, Code: ecrans.JoueurNormal}) {
			out = append(out, ordresPoupee(v.panneau.Poupee, px, py, cote)...) // le héros équipé
			continue
		}
		if nom, ok := nomImage(k.Tuile); ok {
			out = append(out, ordre{genre: ordreTuile, x: px, y: py, l: cote, h: cote,
				image: nom, revele: k.Couleur == ecrans.VertClair})
			continue
		}
		out = caractere(out, k, px, py, cote)
	}
	return out
}

// caractere : le fond (s'il est coloré) et le caractère d'une case de largeur l, centré.
func caractere(out []ordre, k ecrans.Cellule, px, py, l int) []ordre {
	if k.Couleur == ecrans.FondVert {
		out = append(out, ordre{genre: ordreFond, x: px, y: py, l: l, h: cote, couleur: k.Couleur})
	}
	if k.Car == ' ' || k.Car == 0 {
		return out
	}
	return append(out, ordre{genre: ordreCaractere, x: px + (l-largeurTexte)/2, y: py,
		l: largeurTexte, h: cote, car: k.Car, couleur: k.Couleur})
}

func curseur(px, y, l int) ordre {
	return ordre{genre: ordreCurseur, x: px, y: y*cote - epaisseurCurs, l: l, h: epaisseurCurs}
}

// texteSeul : un écran de texte (menu, fiche, réglages…), sans partie, inventaire ni menu du
// Remaster : il se pose sur le fond animé.
func (v *instantane) texteSeul() bool {
	return v.panneau == nil && v.inventaire == nil && v.accueil == nil
}
