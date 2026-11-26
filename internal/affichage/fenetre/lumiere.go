package fenetre

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Éclairage de la carte : une ombre posée sur les cases dont le joueur n'a que le souvenir,
// une pénombre qui croît avec la distance dans ce qu'il voit, et une lueur chaude de torche
// autour de lui, qui vacille. Les deux calques sont de petites images (une case = un pixel)
// agrandies avec un filtre linéaire : les bords de la lumière sont doux sans rien calculer
// de plus. Elles ne changent qu'avec l'écran ; seul le vacillement bouge à chaque image.

// Lignes de la carte à l'écran (2 à 24) et ses colonnes (1 à 79).
const (
	premiereLigneCarte = 2
	lignesCarte        = ecrans.Lignes - 2
)

// Réglage de la lumière, en opacité de 0 à 1.
const (
	ombreSouvenir   = 0.55 // une case connue mais hors de vue
	penombreParCase = 0.025
	penombreMax     = 0.35
	lueurCentre     = 0.22
	lueurParCase    = 0.03
	vacillement     = 0.15
)

// lumieres : l'opacité de l'ombre et de la lueur de chaque case de la carte.
type lumieres struct {
	ombre, lueur [lignesCarte][colonnesCarte]float64
}

// eclairer calcule la lumière d'un panneau de partie.
func eclairer(pn *ecrans.Panneau) lumieres {
	var l lumieres
	jx, jy := float64(pn.Joueur.X), float64(pn.Joueur.Y)
	for y := range lignesCarte {
		for x := range colonnesCarte {
			if !pn.Eclairees[y+premiereLigneCarte-1][x] {
				l.ombre[y][x] = ombreSouvenir
				continue
			}
			d := math.Hypot(float64(x+1)-jx, float64(y+premiereLigneCarte)-jy)
			l.ombre[y][x] = min(d*penombreParCase, penombreMax)
			l.lueur[y][x] = max(lueurCentre-d*lueurParCase, 0)
		}
	}
	return l
}

// calquesLumiere : les deux images de la lumière, à poser sur la carte.
type calquesLumiere struct {
	ombre, lueur *ebiten.Image
}

func nouveauxCalquesLumiere() calquesLumiere {
	return calquesLumiere{ombre: ebiten.NewImage(colonnesCarte, lignesCarte),
		lueur: ebiten.NewImage(colonnesCarte, lignesCarte)}
}

// remplir écrit la lumière dans les calques (pixels à alpha prémultiplié).
func (c calquesLumiere) remplir(l lumieres) {
	ombre := make([]byte, 4*colonnesCarte*lignesCarte)
	lueur := make([]byte, 4*colonnesCarte*lignesCarte)
	for y := range lignesCarte {
		for x := range colonnesCarte {
			i := 4 * (y*colonnesCarte + x)
			ombre[i+3] = octet(l.ombre[y][x])
			a := l.lueur[y][x]
			lueur[i], lueur[i+1], lueur[i+2], lueur[i+3] = octet(a), octet(a*0.6), octet(a*0.25), octet(a)
		}
	}
	c.ombre.WritePixels(ombre)
	c.lueur.WritePixels(lueur)
}

func octet(f float64) byte { return byte(math.Round(min(max(f, 0), 1) * 255)) }

// dessiner pose l'ombre puis la lueur (ajoutée, et qui vacille) sur la carte de dst.
func (c calquesLumiere) dessiner(dst *ebiten.Image, decalage point, flamme float64) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(cote, cote)
	op.GeoM.Translate(float64(decalage.x), float64((premiereLigneCarte-1)*cote+decalage.y))
	dst.DrawImage(c.ombre, op)
	op.Blend = ebiten.BlendLighter
	op.ColorScale.Scale(float32(flamme), float32(flamme), float32(flamme), float32(flamme))
	dst.DrawImage(c.lueur, op)
}

// flamme : l'intensité de la torche à l'image t ; fixe sans animations complètes.
func flamme(t int, vacille bool) float64 {
	if !vacille {
		return 1
	}
	f := float64(t)
	return 1 + vacillement*(0.6*math.Sin(f*0.21)+0.4*math.Sin(f*0.83+1.3))
}

// imageRougeur : les bords rouges d'un coup reçu, transparents au centre (image agrandie).
func imageRougeur() *ebiten.Image {
	const l, h = 64, 24
	img := ebiten.NewImage(l, h)
	px := make([]byte, 4*l*h)
	for y := range h {
		for x := range l {
			dx, dy := (float64(x)+0.5)/l*2-1, (float64(y)+0.5)/h*2-1
			a := min(max((math.Hypot(dx, dy)-0.55)*1.4, 0), 0.75)
			i := 4 * (y*l + x)
			px[i], px[i+3] = octet(a*0.8), octet(a)
		}
	}
	img.WritePixels(px)
	return img
}
