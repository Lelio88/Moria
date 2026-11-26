package fenetre

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png" // décodeur des tuiles
	"path"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Police : Px437 IBM VGA 8x16 de VileR (The Ultimate Oldschool PC Font Pack, int10h.org),
// CC BY-SA 4.0, embarquée sans modification (police/LICENCE-CC-BY-SA-4.0.txt). Dessinée
// à 32 pixels, chaque caractère fait exactement 16 × 32.
//
//go:embed police/Px437_IBM_VGA_8x16.ttf
var policeTTF []byte

//go:embed images/*.png poupee/*.png
var imagesFS embed.FS

// dossiersImages : les images chargées, rangées par leur seul nom de fichier (les noms des
// deux dossiers ne se recouvrent pas : un test le vérifie).
var dossiersImages = []string{"images", "poupee"}

// taillePolice : hauteur de dessin de la police (16 pixels natifs, agrandis deux fois).
const taillePolice = 32

// Couleurs de l'unité Crt utilisées par le jeu (palette VGA).
var (
	blanc     = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF} // couleur 15
	vertClair = color.RGBA{0x55, 0xFF, 0x55, 0xFF} // couleur 10
	vert      = color.RGBA{0x00, 0xAA, 0x00, 0xFF} // fond 2
)

// teintes du panneau : la palette VGA, plus trois gris sombres pour les fonds.
var teintes = [...]color.RGBA{
	teinteBlanc:    blanc,
	teinteGris:     {0xAA, 0xAA, 0xAA, 0xFF},
	teinteJaune:    {0xFF, 0xFF, 0x55, 0xFF},
	teinteRouge:    {0xAA, 0x00, 0x00, 0xFF},
	teinteVert:     vert,
	teinteBleu:     {0x55, 0x55, 0xFF, 0xFF},
	teinteFond:     {0x14, 0x14, 0x1C, 0xF0},
	teinteCadre:    {0x55, 0x55, 0x55, 0xFF},
	teinteSurvol:   {0x28, 0x28, 0x38, 0x40}, // voile clair posé sur le texte (alpha prémultiplié)
	teinteRougeVif: {0xFF, 0x55, 0x55, 0xFF},
	teinteNoir:     {0x00, 0x00, 0x00, 0xFF},
	// alpha prémultiplié : chaque composante est au plus l'alpha
	teinteHUD:       {0x06, 0x05, 0x04, 0xB8},
	teinteCarteMur:  {0x9A, 0x8C, 0x76, 0xFF},
	teinteCarteSol:  {0x5C, 0x4E, 0x3C, 0xFF},
	teinteCarteVu:   {0x2E, 0x28, 0x22, 0xFF},
	teinteCarteBord: {0xC8, 0xA4, 0x5A, 0xFF},
	teintePV:        {0xC8, 0x24, 0x24, 0xFF},
	teintePVFond:    {0x2A, 0x08, 0x08, 0xE0},
	teinteCarteFond: {0x08, 0x07, 0x06, 0xD8},
}

// voilee : la teinte t rendue transparente de v (alpha prémultiplié).
func voilee(t teinte, v float32) color.RGBA {
	c := teintes[t]
	f := 1 - min(max(v, 0), 1)
	return color.RGBA{uint8(float32(c.R) * f), uint8(float32(c.G) * f), uint8(float32(c.B) * f), uint8(float32(c.A) * f)}
}

// teinte d'une tuile de carte révélée mais jamais vue (le vert clair de l'original).
const teinteRevele, teinteAutre = 0.45, 1.0

// ressources : images et police chargées une fois.
type ressources struct {
	images map[string]*ebiten.Image
	police *text.GoTextFace
}

func chargerRessources() (*ressources, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(policeTTF))
	if err != nil {
		return nil, fmt.Errorf("police : %w", err)
	}
	r := &ressources{images: map[string]*ebiten.Image{},
		police: &text.GoTextFace{Source: src, Size: taillePolice}}
	for _, dossier := range dossiersImages {
		entrees, err := imagesFS.ReadDir(dossier)
		if err != nil {
			return nil, fmt.Errorf("tuiles : %w", err)
		}
		for _, e := range entrees {
			if path.Ext(e.Name()) != ".png" {
				continue
			}
			donnees, err := imagesFS.ReadFile(path.Join(dossier, e.Name()))
			if err != nil {
				return nil, fmt.Errorf("tuile %s : %w", e.Name(), err)
			}
			img, _, err := image.Decode(bytes.NewReader(donnees))
			if err != nil {
				return nil, fmt.Errorf("tuile %s : %w", e.Name(), err)
			}
			r.images[e.Name()] = ebiten.NewImageFromImage(img)
		}
	}
	return r, nil
}

// dessiner exécute les ordres sur dst.
func (r *ressources) dessiner(dst *ebiten.Image, ordres []ordre) {
	for _, o := range ordres {
		switch o.genre {
		case ordreTuile:
			r.tuile(dst, o)
		case ordreFond:
			vector.FillRect(dst, float32(o.x), float32(o.y), float32(o.l), float32(o.h), vert, false)
		case ordreCaractere:
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(o.x), float64(o.y))
			op.ColorScale.ScaleWithColor(couleurTexte(o.couleur))
			text.Draw(dst, string(o.car), r.police, op)
		case ordreCurseur:
			vector.FillRect(dst, float32(o.x), float32(o.y), float32(o.l), float32(o.h), blanc, false)
		case ordreRect:
			vector.FillRect(dst, float32(o.x), float32(o.y), float32(o.l), float32(o.h), voilee(o.teinte, o.voile), false)
		case ordreTexte:
			op := &text.DrawOptions{}
			if o.echelle > 1 {
				op.GeoM.Scale(o.echelle, o.echelle)
			}
			op.GeoM.Translate(float64(o.x), float64(o.y))
			op.ColorScale.ScaleWithColor(voilee(o.teinte, o.voile))
			text.Draw(dst, o.texte, r.police, op)
		}
	}
}

func (r *ressources) tuile(dst *ebiten.Image, o ordre) {
	img, ok := r.images[o.image]
	if !ok {
		return // image absente : un test vérifie qu'il n'en manque aucune
	}
	op := &ebiten.DrawImageOptions{}
	b := img.Bounds()
	op.GeoM.Scale(float64(o.l)/float64(b.Dx()), float64(o.h)/float64(b.Dy()))
	op.GeoM.Translate(float64(o.x), float64(o.y))
	if o.revele {
		op.ColorScale.Scale(teinteRevele, teinteAutre, teinteRevele, teinteAutre)
	}
	if o.voile > 0 {
		op.ColorScale.ScaleAlpha(1 - min(o.voile, 1))
	}
	dst.DrawImage(img, op)
}

func couleurTexte(c ecrans.Couleur) color.Color {
	if c == ecrans.VertClair {
		return vertClair
	}
	return blanc
}
