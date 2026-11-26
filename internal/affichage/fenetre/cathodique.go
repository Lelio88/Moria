package fenetre

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

// Filtre « écran cathodique » (réglage, désactivé par défaut) : un shader Kage
// d'Ebitengine, sans autre dépendance, appliqué à l'image finale. Courbure de l'écran,
// léger flou horizontal (la lueur des phosphores), lignes de balayage et coins assombris.

// shaderCathodique : le programme Kage. L'unité est le pixel de l'image source (le canevas).
const shaderCathodique = `//kage:unit pixels

package main

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	origine := imageSrc0Origin()
	taille := imageSrc0Size()
	c := (srcPos-origine)/taille*2 - 1
	c *= 1 + 0.035*dot(c.yx, c.yx)
	uv := (c + 1) / 2
	if uv.x < 0 || uv.x > 1 || uv.y < 0 || uv.y > 1 {
		return vec4(0, 0, 0, 1)
	}
	p := origine + uv*taille
	col := imageSrc0At(p) * 0.6
	col += imageSrc0At(p+vec2(2, 0)) * 0.2
	col += imageSrc0At(p-vec2(2, 0)) * 0.2
	ligne := 0.78 + 0.22*sin(p.y*3.14159/3)
	coin := 1 - 0.3*dot(c, c)*0.5
	return vec4(col.rgb*ligne*coin*1.08, 1)
}
`

func compilerCathodique() (*ebiten.Shader, error) {
	s, err := ebiten.NewShader([]byte(shaderCathodique))
	if err != nil {
		return nil, fmt.Errorf("filtre cathodique : %w", err)
	}
	return s, nil
}

// filtrer dessine src sur dst à travers le filtre.
func filtrer(dst, src *ebiten.Image, s *ebiten.Shader) {
	b := src.Bounds()
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = src
	dst.DrawRectShader(b.Dx(), b.Dy(), s, op)
}
