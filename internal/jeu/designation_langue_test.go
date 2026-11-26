package jeu

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/langue"
)

// resoudre rend le texte d'une désignation dans une langue, comme le ferait un affichage.
func resoudre(t *testing.T, code string, e []Ecriture) string {
	t.Helper()
	cat, err := langue.Charger(code)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, w := range e {
		switch w.Type {
		case EcrTexte:
			b.WriteString(cat.Texte(w.Cle))
		case EcrNombre:
			fmt.Fprint(&b, w.Nombre)
		case EcrBrut:
			b.WriteString(w.Brut)
		}
	}
	return b.String()
}

func TestDesignation_selon_la_langue(t *testing.T) {
	p := nouvelle(t, 1)
	couleur := func(code string, o *Objet) string {
		cat, _ := langue.Charger(code)
		return cat.Texte(langue.Nom("couleur", p.ident.couleur[o.Type]))
	}
	potion := &Objet{Categorie: CatPotion, Type: 1, Quantite: 1}
	potions := &Objet{Categorie: CatPotion, Type: 1, Quantite: 3}
	rations := &Objet{Categorie: CatNourriture, Quantite: 2}
	tests := []struct {
		name string
		code string
		o    *Objet
		want string
	}{
		{name: "potion_fr", code: "fr", o: potion, want: " une potion " + couleur("fr", potion)},
		{name: "potions_fr_accord", code: "fr", o: potions, want: " 3 potions " + couleur("fr", potions) + "s"},
		{name: "potion_en", code: "en", o: potion, want: " a potion (" + couleur("en", potion) + ")"},
		{name: "potions_en_sans_accord", code: "en", o: potions, want: " 3 potions (" + couleur("en", potions) + ")"},
		{name: "rations_fr", code: "fr", o: rations, want: " 2 rations alimentaires"},
		{name: "rations_en", code: "en", o: rations, want: " 2 food rations"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resoudre(t, tt.code, p.Designation(tt.o)); got != tt.want {
				t.Errorf("désignation %q, want %q", got, tt.want)
			}
		})
	}
}
