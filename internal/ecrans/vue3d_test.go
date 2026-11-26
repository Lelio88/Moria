package ecrans

import (
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/rediffusion"
	"github.com/Lelio88/moria/internal/reglages"
)

// console3D : la console de test, qui sait en plus dessiner la vue première personne.
type console3D struct{ *consoleDeTest }

func (console3D) Vue3D() bool { return true }

// vue3DDeTest : une partie montrée sur une console qui a la vue première personne.
func vue3DDeTest(t *testing.T) (*vuePartie, *consoleDeTest) {
	t.Helper()
	v, c := vueDeTest(t, nil)
	v.a.console = console3D{c}
	v.a.AvecRegles(reglages.ReglesRemaster)
	return v, c
}

func TestVue3D_remaster_toujours_en_premiere_personne(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn.Vue3D == nil || pn.Vue3D.Regard != (Point{Y: -1}) || pn.Vue3D.Niveau != 1 || pn.Vue3D.Aide == "" {
		t.Fatalf("vue première personne %+v", pn.Vue3D)
	}
	v.toucher(Touche{Speciale: Tabulation})
	v.redessiner()
	if v.a.e.Panneau().Vue3D == nil {
		t.Error("Tab ne ramène plus à la carte : le Remaster est en première personne")
	}

	origine, _ := vue3DDeTest(t)
	origine.a.AvecRegles(reglages.ReglesOrigine)
	origine.redessiner()
	if origine.a.e.Panneau().Vue3D != nil {
		t.Error("l'Origine 1986 se joue sur la carte")
	}
	terminal, _ := vueDeTest(t, nil)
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
			v.regard = tt.regard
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

func TestVue3D_zqsd_depuis_le_regard(t *testing.T) {
	tests := []struct {
		name   string
		k      rune
		regard jeu.Direction
		pas    jeu.Direction
	}{
		{name: "z_avance", k: 'z', regard: jeu.Droite, pas: jeu.Droite},
		{name: "s_recule", k: 's', regard: jeu.Droite, pas: jeu.Gauche},
		{name: "q_pas_a_gauche", k: 'q', regard: jeu.Haut, pas: jeu.Gauche},
		{name: "d_pas_a_droite", k: 'd', regard: jeu.Bas, pas: jeu.Gauche},
		{name: "majuscule", k: 'Z', regard: jeu.Haut, pas: jeu.Haut},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, _ := vue3DDeTest(t)
			v.regard = tt.regard
			v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
			v.toucher(Touche{Car: tt.k})
			if joue := v.enreg.Commandes(); len(joue) != 1 || joue[0] != jeu.Deplacer(tt.pas) {
				t.Errorf("commandes %v, attendu un pas %d", joue, tt.pas)
			}
			if v.regard != tt.regard {
				t.Errorf("le regard ne change pas : %d", v.regard)
			}
		})
	}
}

func TestVue3D_agir_prend_l_escalier(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.p.Joueur.Position = v.p.Etage().Descente
	v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
	v.toucher(Touche{Car: 'e'})
	if joue := v.enreg.Commandes(); len(joue) != 1 || joue[0].Type != jeu.CmdDescendre {
		t.Errorf("sur la descente, « e » descend : %v", joue)
	}
	v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
	v.p.Joueur.Position = jeu.Position{Y: 2, X: 2}
	if v.p.Joueur.Position == v.p.Etage().Montee || v.p.Joueur.Position == v.p.Etage().Descente {
		t.Skip("case d'essai sur un escalier")
	}
	v.toucher(Touche{Car: 'e'})
	if joue := v.enreg.Commandes(); len(joue) != 0 {
		t.Errorf("ailleurs, « e » ne joue rien : %v", joue)
	}
}

func TestVue3D_echap_ouvre_la_pause(t *testing.T) {
	v, c := vue3DDeTest(t)
	c.touches = touches("1")
	v.toucher(Touche{Speciale: Echap})
	if !c.vu("Pause") || !c.vu("4   Abandonner la partie") {
		t.Error("Échap ouvre le menu de pause")
	}
}

func TestVue3D_origine_fleches_absolues(t *testing.T) {
	v, _ := vue3DDeTest(t)
	v.a.AvecRegles(reglages.ReglesOrigine)
	v.regard = jeu.Haut
	v.toucher(Touche{Speciale: FlecheGauche}) // sur la carte : un pas à gauche, absolu
	if v.regard != jeu.Gauche {
		t.Errorf("hors vue 3D, la flèche déplace et oriente : regard %d", v.regard)
	}
}

func TestCarte_m_ouvre_puis_referme(t *testing.T) {
	v, c := vue3DDeTest(t)
	c.touches = touches("x")
	c.touches = append(c.touches, Touche{Car: 'M'})
	v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
	v.toucher(Touche{Car: 'm'})
	if len(v.enreg.Commandes()) != 0 {
		t.Error("ouvrir la carte ne joue aucune commande")
	}
	if v.carteOuverte {
		t.Error("M referme la carte")
	}
	v.carteOuverte = true
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn.Vue3D != nil || pn.Carte == nil || pn.Carte.Titre != "Carte du niveau 1" ||
		pn.Carte.Aide != "M ou Échap : revenir" || len(pn.Carte.Legende) == 0 {
		t.Errorf("carte ouverte : vue %+v, carte %+v", pn.Vue3D, pn.Carte)
	}
	v.carteOuverte = false
	v.redessiner()
	if v.a.e.Panneau().Carte != nil || v.a.e.Panneau().Vue3D == nil {
		t.Error("carte fermée : retour à la vue première personne")
	}
}

func TestTutoriel_cinq_gestes_puis_vu(t *testing.T) {
	v, c := vue3DDeTest(t)
	v.tuto = 1
	c.touches = []Touche{{Car: 'x'}, {Car: 'z'}, {Speciale: FlecheDroite}, {Car: 'i'}, {Speciale: Echap},
		{Car: 'm'}, {Car: 'm'}, {Speciale: Entree}}
	v.enreg = rediffusion.Nouvelle(0, 0, jeu.Creation{}, "")
	v.boucle()
	if v.tuto != 0 || !v.a.r.TutorielVu {
		t.Fatalf("étape %d, vu %v : le tutoriel se termine après cinq gestes", v.tuto, v.a.r.TutorielVu)
	}
	var etapes []string
	for _, pn := range c.vusPanneaux {
		if pn != nil && pn.Tutoriel != nil && (len(etapes) == 0 || etapes[len(etapes)-1] != pn.Tutoriel.Titre) {
			etapes = append(etapes, pn.Tutoriel.Titre)
		}
	}
	want := []string{"Tutoriel 1/5", "Tutoriel 2/5", "Tutoriel 3/5", "Tutoriel 4/5", "Tutoriel 5/5"}
	if strings.Join(etapes, ",") != strings.Join(want, ",") {
		t.Errorf("bulles %v, attendu %v", etapes, want)
	}
	if n := len(v.enreg.Commandes()); n != 1 {
		t.Errorf("le tutoriel ne joue aucune commande : %d commandes (le seul pas)", n)
	}
}

func TestTutoriel_tab_passe(t *testing.T) {
	v, c := vue3DDeTest(t)
	v.tuto = 1
	c.touches = []Touche{{Speciale: Tabulation}}
	v.boucle()
	if v.tuto != 0 || !v.a.r.TutorielVu {
		t.Error("Tab passe le tutoriel, qui est retenu comme vu")
	}
}
