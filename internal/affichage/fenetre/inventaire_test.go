package fenetre

import (
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func inventaireDeTest() *ecrans.Inventaire {
	inv := &ecrans.Inventaire{
		Poupee: ecrans.Poupee{Race: 2, Arme: 7, Armure: 1},
		Equipement: []ecrans.LigneObjet{
			{Emplacement: "Arme", Lettre: 'b', Texte: "une épée +0 (en main)", Categorie: 7, Porte: true},
			{Emplacement: "Armure", Lettre: 'c', Texte: "une armure de cuir", Categorie: 6, Porte: true},
			{Emplacement: "Heaume", Texte: "-"},
		},
		Titres: ecrans.TitresInventaire{Titre: "Inventaire", Sac: "Sac", Equipement: "Équipement",
			Sol: "Abandonner au sol", Aide: "Glissez…"},
	}
	for i := range 52 { // un sac plein : sept rangées
		inv.Sac = append(inv.Sac, ecrans.LigneObjet{Lettre: rune('a' + i%26), Texte: "un objet", Categorie: 2})
	}
	return inv
}

func cibleEn(zones []zone, c int) zone {
	for _, z := range zones {
		if z.genre == zoneCible && z.rang == c {
			return z
		}
	}
	return zone{}
}

func TestInventaire_dans_le_canevas(t *testing.T) {
	inv := inventaireDeTest()
	inv.Menu = &ecrans.Menu{Lettre: 'a', Entrees: []string{"1  boire une potion"}}
	p := planifierInventaire(inv, ihm{ancre: point{largeurCanevas, hauteurCanevas}})
	for _, o := range p.ordres {
		if o.x < 0 || o.y < 0 || o.x+o.l > largeurCanevas || o.y+o.h > hauteurCanevas {
			t.Fatalf("ordre hors du canevas : %+v", o)
		}
	}
	for _, c := range []int{ecrans.CibleCorps, ecrans.CibleSac, ecrans.CibleSol} {
		if cibleEn(p.zones, c).l == 0 {
			t.Errorf("cible %d absente", c)
		}
	}
	var corps int
	for _, o := range p.ordres {
		if o.image == "corps-2-nain.png" && o.l == taillePoupee {
			corps++
		}
	}
	if corps != 1 {
		t.Error("le personnage en grand : le corps du nain")
	}
}

func TestInventaire_glisser_cliquer(t *testing.T) {
	p := planifierInventaire(inventaireDeTest(), ihm{})
	var potion zone
	for _, z := range p.zones {
		if z.genre == zoneObjet && z.lettre == 'a' {
			potion = z
		}
	}
	if potion.image != "objet-2-potion.png" || potion.bulle != "un objet" {
		t.Fatalf("zone de la potion : %+v", potion)
	}
	x0, y0 := potion.x+10, potion.y+10
	corps, solZ := cibleEn(p.zones, ecrans.CibleCorps), cibleEn(p.zones, ecrans.CibleSol)
	tests := []struct {
		name string
		x, y int
		want ecrans.Touche
		ok   bool
	}{
		{name: "clic", x: x0 + 2, y: y0 + 1, want: ecrans.Touche{Speciale: ecrans.ClicObjet, Car: 'a'}, ok: true},
		{name: "sur_le_personnage", x: corps.x + 100, y: corps.y + 100,
			want: ecrans.Touche{Speciale: ecrans.Glisser, Car: 'a', Rang: ecrans.CibleCorps}, ok: true},
		{name: "au_sol", x: solZ.x + 5, y: solZ.y + 5,
			want: ecrans.Touche{Speciale: ecrans.Glisser, Car: 'a', Rang: ecrans.CibleSol}, ok: true},
		{name: "dans_le_vide", x: 5, y: hauteurCanevas - 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := lacher(p.zones, 'a', x0, y0, tt.x, tt.y)
			if ok != tt.ok || got != tt.want {
				t.Errorf("lacher = %+v, %v ; attendu %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
