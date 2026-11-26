package ecrans

import (
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

func TestAnimations_objet_souffle_et_attaquant_vu(t *testing.T) {
	v := partieAnimee(t)
	p := v.p
	q := voisinVisible(t, p, p.Joueur.Position)
	araignee := &jeu.Monstre{Espece: 2, Apparence: 2, Symbole: 'A', SymboleVu: 'A', Position: q}
	p.Etage().Monstres = []*jeu.Monstre{araignee}
	v.redessiner()
	p.Joueur.PV -= 5
	v.evenements = append(v.evenements,
		jeu.Evenement{Type: jeu.EvObjet, Valeur: int(jeu.CatArme), TypeObjet: jeu.ArmeArc, Niveau: 1},
		jeu.Evenement{Type: jeu.EvTouche, De: q, Valeur: 2, Monstre: true, Apparence: 2, Niveau: 1},
		jeu.Evenement{Type: jeu.EvSouffle, De: q, Valeur: 3, Monstre: true, Apparence: 2, Niveau: 1})
	v.redessiner()
	if o := animationsDe(t, v, AnimObjet); len(o) != 1 || o[0].Valeur != int(jeu.CatArme) || o[0].TypeObjet != jeu.ArmeArc {
		t.Fatalf("objet = %+v", o)
	}
	if s := animationsDe(t, v, AnimSouffle); len(s) != 1 || s[0].Valeur != 3 {
		t.Fatalf("souffle = %+v", s)
	}
	touche := animationsDe(t, v, AnimTouche)
	if len(touche) != 1 || touche[0].Tuile != (Tuile{Genre: TuileMonstre, Code: 2}) {
		t.Fatalf("touché = %+v : l'attaquant vu est joint (le bruit de l'araignée)", touche)
	}
	if b := animationsDe(t, v, AnimBlessure); len(b) != 0 {
		t.Errorf("le souffle et le coup expliquent les 5 PV perdus : %+v", b)
	}
}

func TestMusique_suit_l_ecran(t *testing.T) {
	v, c := vueDeTest(t, []Touche{{Car: 'x'}, {Car: 'x'}}) // sans touche, la console se ferme
	v.a.touche()                                           // un écran hors partie : le menu
	if m := c.vusRendus[len(c.vusRendus)-1].Musique; m != (Musique{Genre: MusiqueMenu}) {
		t.Fatalf("hors partie : %+v", m)
	}
	v.redessiner()
	v.a.touche()
	if m := c.vusRendus[len(c.vusRendus)-1].Musique; m != (Musique{Genre: MusiqueNiveau, Niveau: 1}) {
		t.Fatalf("en partie : %+v", m)
	}
	tests := []struct {
		name  string
		cause jeu.Cause
		want  GenreMusique
	}{
		{name: "mort", cause: jeu.CauseFaim, want: MusiqueMort},
		{name: "victoire", cause: jeu.CauseVictoire, want: MusiqueVictoire},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c.touches = []Touche{{Car: ' '}}
			fin := jeu.Fin{Cause: tt.cause, Niveau: 3}
			if err := v.a.finDePartie(scores.Entree{Nom: "Essai", Niveau: 3, Cause: int(tt.cause)}, fin); err != nil {
				t.Fatal(err)
			}
			if m := c.vusRendus[len(c.vusRendus)-1].Musique; m.Genre != tt.want {
				t.Errorf("fin : %+v", m)
			}
		})
	}
	c.touches = []Touche{{Car: 'f'}}
	if err := v.a.Lancer(); err != nil {
		t.Fatal(err)
	}
	if m := c.vusRendus[len(c.vusRendus)-1].Musique; m.Genre != MusiqueMenu {
		t.Errorf("retour au menu : %+v", m)
	}
}

func TestRendu_volumes(t *testing.T) {
	v := partieAnimee(t)
	v.a.r.VolumeMusique, v.a.r.VolumeBruitages = 40, 100
	v.a.appliquerRendu()
	if r := v.a.e.Rendu(); r.VolumeMusique != 40 || r.VolumeBruitages != 100 {
		t.Errorf("rendu = %+v", r)
	}
	if d := reglages.ParDefaut(); d.VolumeMusique == 0 || d.VolumeBruitages == 0 {
		t.Errorf("le son est allumé par défaut : %+v", d)
	}
}

func TestCredits_depuis_le_menu(t *testing.T) {
	dir := t.TempDir()
	c := lancerAvecReglages(t, dir, "fr", touches("c F"))
	if !c.vu("CRÉDITS") || !c.vu("Fantasy Musica (CC-BY-SA 4.0)") || !c.vu("Crédits") {
		t.Fatal("crédits introuvables depuis le menu")
	}
}
