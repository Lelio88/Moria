// Commande icone dessine le logo du jeu, un Silmaril (le joyau à reprendre à Morgoth) : un
// joyau facetté à huit rais de lumière sur une pierre bleu nuit cerclée d'or. Le dessin est
// fait par programme, sans image source : aucune question de licence, et net à toute taille.
//
// Choix non évident : chaque pixel moyenne 6 × 6 échantillons, si bien que les petites
// tailles (16, 24, 32 pixels de la barre des tâches) restent lisibles sans retouche.
//
// Usage (depuis la racine du dépôt) :
//
//	go run ./cmd/icone internal/affichage/fenetre/icone
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// pixel : la couleur du logo au point (u, v) de [-1, 1]², alpha nul hors du carré arrondi.
func pixel(u, v float64) (r, g, b, a float64) {
	// u, v dans [-1, 1]
	// fond : carré arrondi
	q := math.Max(math.Abs(u), math.Abs(v))
	coin := math.Hypot(math.Max(math.Abs(u)-0.62, 0), math.Max(math.Abs(v)-0.62, 0))
	if coin > 0.34 || q > 0.96 {
		return 0, 0, 0, 0
	}
	d := math.Hypot(u, v)
	// pierre : bleu nuit avec dégradé
	r, g, b = 0.05+0.04*(1-d), 0.06+0.05*(1-d), 0.13+0.10*(1-d)
	// bord fin doré
	bord := math.Max(q, 0.62+coin)
	if bord > 0.90 {
		t := math.Min((bord-0.90)/0.04, 1)
		r, g, b = mix(r, 0.75, t), mix(g, 0.58, t), mix(b, 0.25, t)
	}
	// lueur
	glow := math.Exp(-d * d * 7)
	r += 0.85 * glow
	g += 0.70 * glow
	b += 0.35 * glow
	// rais : 8 branches, longues sur les axes
	ang := math.Atan2(v, u)
	for k := 0; k < 8; k++ {
		th := float64(k) * math.Pi / 4
		long := 0.78
		if k%2 == 1 {
			long = 0.5
		}
		dt := math.Abs(math.Remainder(ang-th, 2*math.Pi))
		larg := 0.11 * (1 - d/long)
		if d < long && math.Sin(dt)*d < larg && math.Cos(dt) > 0 {
			t := 1 - d/long
			r, g, b = mix(r, 1, t), mix(g, 0.97, t), mix(b, 0.85, t)
		}
	}
	// joyau central : losange facetté blanc-bleu
	l := math.Abs(u) + math.Abs(v)
	if l < 0.27 {
		// quatre facettes, éclairées d'en haut à gauche, et une table centrale
		var fr, fg, fb float64
		switch {
		case u <= 0 && v <= 0:
			fr, fg, fb = 1, 1, 1
		case u > 0 && v <= 0:
			fr, fg, fb = 0.80, 0.90, 1
		case u <= 0 && v > 0:
			fr, fg, fb = 0.62, 0.78, 1
		default:
			fr, fg, fb = 0.45, 0.60, 0.95
		}
		if l < 0.11 {
			fr, fg, fb = 0.95, 0.98, 1
		}
		if l > 0.245 {
			fr, fg, fb = 1, 0.92, 0.6 // sertissage doré
		}
		r, g, b = fr, fg, fb
	}
	return math.Min(r, 1), math.Min(g, 1), math.Min(b, 1), 1
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }

// tailles des icônes produites, en pixels.
var tailles = []int{16, 24, 32, 48, 64, 128, 256}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage : go run ./cmd/icone <dossier>")
		os.Exit(2)
	}
	if err := dessiner(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dessiner(dir string) error {
	for _, n := range tailles {
		img := image.NewNRGBA(image.Rect(0, 0, n, n))
		const ss = 6
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				var sr, sg, sb, sa float64
				for j := 0; j < ss; j++ {
					for i := 0; i < ss; i++ {
						u := (float64(x)+(float64(i)+0.5)/ss)/float64(n)*2 - 1
						v := (float64(y)+(float64(j)+0.5)/ss)/float64(n)*2 - 1
						r, g, b, a := pixel(u, v)
						sr += r * a
						sg += g * a
						sb += b * a
						sa += a
					}
				}
				if sa == 0 {
					continue
				}
				img.Set(x, y, color.NRGBA{uint8(sr / sa * 255), uint8(sg / sa * 255), uint8(sb / sa * 255), uint8(sa / ss / ss * 255)})
			}
		}
		if err := ecrire(filepath.Join(dir, fmt.Sprintf("icone-%d.png", n)), img); err != nil {
			return err
		}
	}
	return nil
}

func ecrire(chemin string, img image.Image) error {
	f, err := os.Create(chemin)
	if err != nil {
		return fmt.Errorf("icône : %w", err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("icône %s : %w", chemin, err)
	}
	return f.Close()
}
