package ecrans

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
)

// guerrierNain : une partie Remaster (épée en main, armure de cuir revêtue) dont la
// console rejoue k.
func guerrierNain(t *testing.T, k []Touche) (*vuePartie, *consoleDeTest) {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	a := NouvelleApplication(c, cat, filepath.Join(t.TempDir(), "scores.json"), func() uint32 { return 42 })
	p := jeu.NouvellePartie(hasard.Nouveau(42), jeu.Creation{Nom: "Gimli", Standard: true,
		Race: jeu.RaceNain, Classe: jeu.ClasseGuerrier})
	return &vuePartie{a: a, p: p, de: hasard.Nouveau(7)}, c
}

func lettre(t *testing.T, v *vuePartie, cat jeu.Categorie, typ int) rune {
	t.Helper()
	for i, o := range v.p.Sac() {
		if o.Categorie == cat && o.Type == typ {
			return jeu.LettreDuSac(i + 1)
		}
	}
	t.Fatalf("objet %d/%d absent du sac", cat, typ)
	return 0
}

func TestInventaire_poupee_et_liste_d_origine(t *testing.T) {
	v, c := guerrierNain(t, []Touche{{Car: 'i'}, {Speciale: Echap}})
	v.boucle()
	var inv *Inventaire
	for i, e := range c.ecrans {
		if c.vusInventaires[i] != nil && inv == nil {
			inv = c.vusInventaires[i]
			if want := " a/   une ration alimentaire"; e[:len(want)] != want {
				t.Errorf("la liste de l'original reste : %q", e[:40])
			}
		}
	}
	if inv == nil {
		t.Fatal("pas d'inventaire joint à l'écran « i »")
	}
	want := Poupee{Race: int(jeu.RaceNain), Arme: jeu.ArmeEpee, Armure: 1}
	if inv.Poupee != want {
		t.Errorf("poupée %+v, attendu %+v", inv.Poupee, want)
	}
	if inv.Titres.Sol != "Abandonner au sol" || len(inv.Sac) != len(v.p.Sac()) || len(inv.Equipement) == 0 {
		t.Errorf("inventaire %+v", inv)
	}
	if pn := c.vusPanneaux[len(c.vusPanneaux)-1]; pn == nil || pn.Poupee != want {
		t.Error("de retour sur la carte, le panneau porte la poupée")
	}
}

func TestInventaire_gestes(t *testing.T) {
	tests := []struct {
		name    string
		geste   func(v *vuePartie) Touche
		verifie func(t *testing.T, v *vuePartie)
	}{
		{name: "arc_sur_le_personnage_brandi",
			geste: func(v *vuePartie) Touche {
				return Touche{Speciale: Glisser, Car: lettre(t, v, jeu.CatArme, jeu.ArmeArc), Rang: CibleCorps}
			},
			verifie: func(t *testing.T, v *vuePartie) {
				if a := v.p.Equipement().Arme; a == nil || a.Type != jeu.ArmeArc {
					t.Errorf("arme en main : %+v", a)
				}
			}},
		{name: "armure_vers_le_sac_enlevee",
			geste: func(v *vuePartie) Touche {
				return Touche{Speciale: Glisser, Car: lettre(t, v, jeu.CatArmure, 1), Rang: CibleSac}
			},
			verifie: func(t *testing.T, v *vuePartie) {
				if v.p.Equipement().Armure != nil || v.p.Joueur.CA() != 0 {
					t.Error("l'armure doit être enlevée")
				}
			}},
		{name: "ration_mangee",
			geste: func(v *vuePartie) Touche {
				return Touche{Speciale: Glisser, Car: 'a', Rang: CibleCorps}
			},
			verifie: func(t *testing.T, v *vuePartie) {
				if v.p.Joueur.Nourriture <= 1000 {
					t.Errorf("nourriture %d : la ration est mangée", v.p.Joueur.Nourriture)
				}
			}},
		{name: "epee_au_sol",
			geste: func(v *vuePartie) Touche {
				return Touche{Speciale: Glisser, Car: lettre(t, v, jeu.CatArme, jeu.ArmeEpee), Rang: CibleSol}
			},
			verifie: func(t *testing.T, v *vuePartie) {
				if o := v.p.ObjetEn(v.p.Joueur.Position); o == nil || o.Type != jeu.ArmeEpee {
					t.Errorf("objet au sol : %+v", o)
				}
			}},
		{name: "porte_sur_le_personnage_rien",
			geste: func(v *vuePartie) Touche {
				return Touche{Speciale: Glisser, Car: lettre(t, v, jeu.CatArmure, 1), Rang: CibleCorps}
			},
			verifie: func(t *testing.T, v *vuePartie) {
				if v.p.Equipement().Armure == nil {
					t.Error("l'armure portée reste portée")
				}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, c := guerrierNain(t, nil)
			c.touches = []Touche{{Car: 'i'}, tt.geste(v), {Speciale: Echap}}
			v.boucle()
			tt.verifie(t, v)
		})
	}
}

func TestInventaire_clic_repond_a_la_question(t *testing.T) {
	v, c := guerrierNain(t, nil)
	arc := lettre(t, v, jeu.CatArme, jeu.ArmeArc)
	// « t » (lancer, Remaster) puis « * » ouvre tout l'inventaire ; cliquer l'arc répond,
	// « z » donne la direction (devant soi).
	c.touches = []Touche{{Car: 't'}, {Car: '*'}, {Speciale: ClicObjet, Car: arc}, {Car: 'z'}}
	v.boucle()
	for _, o := range v.p.Sac() {
		if o.Categorie == jeu.CatArme && o.Type == jeu.ArmeArc {
			t.Error("l'arc cliqué devait être lancé")
		}
	}
}

func TestInventaire_menu_d_un_objet(t *testing.T) {
	v, c := guerrierNain(t, nil)
	arc := lettre(t, v, jeu.CatArme, jeu.ArmeArc)
	c.touches = []Touche{{Car: 'i'}, {Speciale: ClicObjet, Car: arc}, {Speciale: ClicMenu, Rang: 0}, {Speciale: Echap}}
	v.boucle()
	if a := v.p.Equipement().Arme; a == nil || a.Type != jeu.ArmeArc {
		t.Errorf("le menu « brandir » de l'inventaire : arme %+v", a)
	}
}

// L'objet glissé sur le personnage sonne aussitôt, dans l'inventaire, et pas une seconde
// fois de retour sur la carte.
func TestInventaire_le_geste_sonne_tout_de_suite(t *testing.T) {
	v, c := guerrierNain(t, nil)
	arc := lettre(t, v, jeu.CatArme, jeu.ArmeArc)
	c.touches = []Touche{{Car: 'i'}, {Speciale: Glisser, Car: arc, Rang: CibleCorps}, {Speciale: Echap}}
	v.boucle()
	var sonne *Inventaire
	for _, inv := range c.vusInventaires {
		if inv != nil && len(inv.Animations) > 0 {
			sonne = inv
		}
	}
	if sonne == nil || sonne.Animations[0].Genre != AnimObjet || sonne.Animations[0].TypeObjet != jeu.ArmeArc ||
		sonne.Lot == 0 {
		t.Fatalf("inventaire après le geste : %+v", sonne)
	}
	for _, pn := range c.vusPanneaux {
		if pn != nil && pn.Lot > sonne.Lot {
			for _, a := range pn.Animations {
				if a.Genre == AnimObjet {
					t.Fatal("l'objet sonne deux fois")
				}
			}
		}
	}
}

func TestInventaire_remaster_au_clavier(t *testing.T) {
	v, c := guerrierNain(t, nil)
	v.a.AvecRegles(reglages.ReglesRemaster)
	arc := lettre(t, v, jeu.CatArme, jeu.ArmeArc)
	rang := int(arc - 'a')
	// se placer sur l'arc avec la flèche droite, puis Entrée : la première action, brandir
	c.touches = []Touche{{Car: 'i'}}
	for i := 0; i < rang; i++ {
		c.touches = append(c.touches, Touche{Speciale: FlecheDroite})
	}
	c.touches = append(c.touches, Touche{Speciale: Entree}, Touche{Car: 'I'})
	v.boucle()
	if a := v.p.Equipement().Arme; a == nil || a.Type != jeu.ArmeArc {
		t.Errorf("Entrée sur l'arc le brandit : arme %+v", a)
	}
	var vu *Inventaire
	for _, inv := range c.vusInventaires {
		if inv != nil && inv.Choix == rang {
			vu = inv
		}
	}
	if vu == nil || len(vu.Actions) == 0 || !strings.HasPrefix(vu.Actions[0], "Entrée") || vu.Etat == "" {
		t.Fatalf("inventaire vu : %+v", vu)
	}
}
