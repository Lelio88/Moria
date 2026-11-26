package fenetre

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"path"
)

// Icône de la fenêtre et de la barre des tâches : le Silmaril dessiné par cmd/icone, en
// plusieurs tailles (le système choisit la mieux adaptée).
//
//go:embed icone/*.png
var iconesFS embed.FS

// chargerIcones décode toutes les tailles de l'icône.
func chargerIcones() ([]image.Image, error) {
	entrees, err := iconesFS.ReadDir("icone")
	if err != nil {
		return nil, fmt.Errorf("icône : %w", err)
	}
	var out []image.Image
	for _, e := range entrees {
		brut, err := iconesFS.ReadFile(path.Join("icone", e.Name()))
		if err != nil {
			return nil, fmt.Errorf("icône %s : %w", e.Name(), err)
		}
		img, _, err := image.Decode(bytes.NewReader(brut))
		if err != nil {
			return nil, fmt.Errorf("icône %s : %w", e.Name(), err)
		}
		out = append(out, img)
	}
	return out, nil
}
