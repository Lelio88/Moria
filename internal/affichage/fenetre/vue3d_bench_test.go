package fenetre

import (
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

// BenchmarkRendu3D : une image de la vue (sol, murs, mains) dans une grande salle.
func BenchmarkRendu3D(b *testing.B) {
	lignes := []string{strings.Repeat("#", 40)}
	for i := 0; i < 20; i++ {
		lignes = append(lignes, "#"+strings.Repeat(".", 38)+"#")
	}
	lignes = append(lignes, strings.Repeat("#", 40))
	lignes[10] = "#" + strings.Repeat(".", 18) + "@" + strings.Repeat(".", 19) + "#"
	v := ecranCarte(lignes...)
	s := scenePour(v)
	r, _ := nouveauRendeur3D()
	cam := cameraPour(v.panneau)
	m := mains3D{poupee: ecrans.Poupee{Arme: 7}, geste: gesteNul(), marche: -1, lumiere: lumiereTorche}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.rendre(&s, cam)
		r.dessinerMains(m)
	}
}
