package fenetre

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // décodeur des bandes de textures
)

// Décors de la vue première personne (vue3d.go), choisis à l'œil sur des aperçus : un décor
// par palier de profondeur, qui s'assombrit en descendant, comme la musique (sons.go). Chaque
// surface (mur, sol, plafond) est une bande de textures carrées : la base, puis ses
// variantes (textures sœurs du même jeu, ou retouches de la base : salissure, mousse,
// fissures, usure, humidité, teintes). Provenance : decors/SOURCES.md (CC0).
//
// Choix non évidents :
//   - Le choix d'une variante ne tire aucun hasard : il hache la case, la surface et le
//     niveau. Une case garde son aspect d'une visite à l'autre, et le cœur n'en sait rien.
//   - La variation joue à deux échelles : case par case (près de la moitié des cases), et
//     par plaques de 3 × 3 cases qui penchent vers une même variante (grosses sections).
//   - Sol et plafond tournent d'un quart de tour au hasard de la case ; les murs, eux, ne
//     tournent pas (des briques debout se verraient) mais passent en miroir.
//   - Une variante « rare » ne sort qu'une fois sur trois de ses tirages (une dalle plus
//     sombre au palier 1, les touches de roche noire du repaire de Morgoth).

//go:embed decors/*.png
var decorsFS embed.FS

// Taille d'une texture (côté, en pixels) et part des cases en variante.
const (
	tailleTexture   = 128
	partVariantes   = 0.45
	partSections    = 0.30 // plaques de 3 × 3 qui penchent vers une variante
	forceSection    = 0.65 // part des cases d'une telle plaque qui la suivent
	tirageRare      = 0.33
	coteSection     = 3
	nbDecors        = 4
	dernierNiveau   = 15
	debutDecor2     = 6
	debutDecor3     = 11
	surfaceMur      = 1
	surfaceSol      = 2
	surfacePlafond  = 3
	saltZone        = 7
	saltVariante    = 5
	saltRotation    = 11
	saltMiroir      = 13
	saltRare        = 17
	saltZoneChoisie = 9
)

// bande : les textures d'une surface, côte à côte (la base d'abord).
type bande struct {
	pix   []uint8 // RGBA, largeur n × tailleTexture
	n     int
	rares map[int]bool
}

// texel rend la couleur du texel (u, v) de la texture i.
func (b *bande) texel(i, u, v int) (r, g, bl uint8) {
	o := (v*b.n*tailleTexture + i*tailleTexture + u) * 4
	return b.pix[o], b.pix[o+1], b.pix[o+2]
}

// decor : les trois surfaces d'un palier, et la teinte de sa lumière.
type decor struct {
	mur, sol, plafond *bande
	lumiere           [3]float32
}

// Lumières : torche chaude, lueur rouge du repaire de Morgoth.
var (
	lumiereTorche = [3]float32{1.0, 0.86, 0.66}
	lumiereRouge  = [3]float32{1.0, 0.62, 0.42}
)

// raresDecors : les variantes rares de chaque bande (rang dans la bande).
var raresDecors = map[string][]int{"decor1-sol": {4}, "decor4-mur": {2, 3}}

// chargerDecors lit les quatre décors embarqués.
func chargerDecors() ([nbDecors]decor, error) {
	var out [nbDecors]decor
	for i := range out {
		var err error
		d := &out[i]
		for _, s := range []struct {
			nom  string
			dest **bande
		}{{"mur", &d.mur}, {"sol", &d.sol}, {"plafond", &d.plafond}} {
			nom := fmt.Sprintf("decor%d-%s", i+1, s.nom)
			if *s.dest, err = chargerBande(nom); err != nil {
				return out, err
			}
		}
		d.lumiere = lumiereTorche
	}
	out[nbDecors-1].lumiere = lumiereRouge
	return out, nil
}

func chargerBande(nom string) (*bande, error) {
	brut, err := decorsFS.ReadFile("decors/" + nom + ".png")
	if err != nil {
		return nil, fmt.Errorf("décor %s : %w", nom, err)
	}
	img, _, err := image.Decode(bytes.NewReader(brut))
	if err != nil {
		return nil, fmt.Errorf("décor %s : %w", nom, err)
	}
	b := img.Bounds()
	if b.Dy() != tailleTexture || b.Dx()%tailleTexture != 0 {
		return nil, fmt.Errorf("décor %s : %d × %d, attendu des carrés de %d", nom, b.Dx(), b.Dy(), tailleTexture)
	}
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	out := &bande{pix: rgba.Pix, n: b.Dx() / tailleTexture, rares: map[int]bool{}}
	for _, r := range raresDecors[nom] {
		out.rares[r] = true
	}
	return out, nil
}

// numeroDecor : le décor d'un niveau (0..3) — trois paliers, puis le repaire de Morgoth.
func numeroDecor(niveau int) int {
	switch {
	case niveau >= dernierNiveau:
		return 3
	case niveau >= debutDecor3:
		return 2
	case niveau >= debutDecor2:
		return 1
	}
	return 0
}

// hacher : un nombre de [0, 1) tiré des entiers donnés, toujours le même pour les mêmes.
func hacher(v ...int) float64 {
	h := uint32(0x9E3779B9)
	for _, x := range v {
		h = (h ^ uint32(int32(x))) * 0x85EBCA6B
		h ^= h >> 13
		h *= 0xC2B2AE35
		h ^= h >> 16
	}
	return float64(h) / (1 << 32)
}

// aspect : la texture d'une case de surface, sa rotation (quarts de tour) et son miroir.
type aspect struct {
	texture  int
	rotation int
	miroir   bool
}

// choisir : l'aspect de la case (cx, cy) d'une surface, au niveau donné.
func (b *bande) choisir(cx, cy, surface, niveau int) aspect {
	a := aspect{}
	if surface == surfaceMur {
		a.miroir = hacher(cx, cy, niveau, saltMiroir) < 0.5
	} else {
		a.rotation = int(hacher(cx, cy, niveau, surface, saltRotation) * 4)
	}
	if b.n < 2 {
		return a
	}
	zx, zy := diviserBas(cx, coteSection), diviserBas(cy, coteSection)
	r := hacher(cx, cy, niveau, surface)
	if hacher(zx, zy, niveau, surface, saltZone) < partSections {
		v := 1 + int(hacher(zx, zy, niveau, surface, saltZoneChoisie)*float64(b.n-1))
		if r < forceSection && (!b.rares[v] || r < forceSection*tirageRare) {
			a.texture = v
			return a
		}
	}
	if r < partVariantes {
		v := 1 + int(hacher(cx, cy, niveau, surface, saltVariante)*float64(b.n-1))
		if !b.rares[v] || hacher(cx, cy, niveau, surface, saltRare) < tirageRare {
			a.texture = v
		}
	}
	return a
}

// diviserBas : la division entière arrondie vers le bas (les cases négatives comprises).
func diviserBas(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// texelOriente : le texel (u, v) ∈ [0,1)² d'une case, rotation et miroir appliqués.
func (b *bande) texelOriente(a aspect, u, v float64) (r, g, bl uint8) {
	if a.miroir {
		u = 1 - u
	}
	for range a.rotation {
		u, v = v, 1-u
	}
	tu := min(int(u*tailleTexture), tailleTexture-1)
	tv := min(int(v*tailleTexture), tailleTexture-1)
	return b.texel(a.texture, max(tu, 0), max(tv, 0))
}
