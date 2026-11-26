package ecrans

import (
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/rediffusion"
)

// console3D : la console de test, qui sait en plus dessiner la vue première personne.
type console3D struct{ *consoleDeTest }

func (console3D) Vue3D() bool { return true }

// vue3DDeTest : une partie montrée sur une console qui a la vue première personne.
func vue3DDeTest(t *testing.T) (*vuePartie, *consoleDeTest) {
	t.Helper()
	v, c := vueDeTest(t, nil)
	v.a.console = console3D{c}
	return v, c
}

func TestVue3D_tab_bascule_seulement_si_la_console_la_dessine(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.toucher(Touche{Speciale: Tabulation})
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn.Vue3D == nil || pn.Vue3D.Regard != (Point{Y: -1}) || pn.Vue3D.Niveau != 1 || pn.Vue3D.Aide == "" {
		t.Fatalf("vue première personne %+v", pn.Vue3D)
	}
	v.toucher(Touche{Speciale: Tabulation})
	v.redessiner()
	if v.a.e.Panneau().Vue3D != nil {
		t.Error("Tab revient à la carte")
	}

	terminal, _ := vueDeTest(t, nil)
	terminal.toucher(Touche{Speciale: Tabulation})
	terminal.redessiner()
	if terminal.a.e.Panneau().Vue3D != nil {
		t.Error("le terminal n'a pas de vue première personne")
	}
}

func TestVue3D_commandes_relatives(t *testing.T) {
	tests := []struct {
		name   string
		regard jeu.Direction
		k      Speciale
		pas    jeu.Direction // 0 : aucune commande, on tourne sur place
		apres  jeu.Direction
	}{
		{name: "haut_avance", regard: jeu.Droite, k: FlecheHaut, pas: jeu.Droite, apres: jeu.Droite},
		{name: "bas_recule_sans_se_retourner", regard: jeu.Droite, k: FlecheBas, pas: jeu.Gauche, apres: jeu.Droite},
		{name: "gauche_tourne", regard: jeu.Haut, k: FlecheGauche, apres: jeu.Gauche},
		{name: "droite_tourne", regard: jeu.Haut, k: FlecheDroite, apres: jeu.Droite},
		{name: "quatre_quarts_de_tour", regard: jeu.Bas, k: FlecheDroite, apres: jeu.Gauche},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, _ := vue3DDeTest(t)
			v.a.vue3D, v.regard = true, tt.regard
			avant := v.p.Joueur.Position
			v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
			v.toucher(Touche{Speciale: tt.k})
			joue := v.enreg.Commandes()
			if v.regard != tt.apres {
				t.Errorf("regard %d, attendu %d", v.regard, tt.apres)
			}
			switch {
			case tt.pas == 0 && (len(joue) != 0 || v.p.Joueur.Position != avant):
				t.Errorf("tourner ne joue rien : %v", joue)
			case tt.pas != 0 && (len(joue) != 1 || joue[0] != jeu.Deplacer(tt.pas)):
				t.Errorf("commandes %v, attendu un pas %d", joue, tt.pas)
			}
		})
	}
}

func TestVue3D_touches_absolues_orientent_le_regard(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.a.vue3D, v.regard = true, jeu.Haut
	v.toucher(Touche{Car: v.a.r.Touche("droite")})
	if v.regard != jeu.Droite {
		t.Errorf("regard %d après un pas à droite", v.regard)
	}
}

func TestVue3D_carte_inchangee(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.regard = jeu.Haut
	v.toucher(Touche{Speciale: FlecheGauche}) // sans la vue 3D : un pas à gauche, absolu
	if v.regard != jeu.Gauche {
		t.Errorf("hors vue 3D, la flèche déplace et oriente : regard %d", v.regard)
	}
}
