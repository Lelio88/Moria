package fenetre

import (
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func TestCouloir_camera_dans_le_couloir_et_fondu(t *testing.T) {
	s := sceneCouloir(1)
	for _, image := range []int{0, 1, 600, 4000, 4319, 4320, 20000} {
		cam, voile, _ := cameraMenu(image)
		if g := s.genreEn(int(cam.x), int(cam.y)); g != caseSol {
			t.Errorf("image %d : caméra hors du couloir (%.1f, %.1f)", image, cam.x, cam.y)
		}
		if voile < 0 || voile > 1 {
			t.Errorf("image %d : voile %v", image, voile)
		}
	}
	if _, v, _ := cameraMenu(0); v != 1 {
		t.Errorf("le premier tour sort du noir : voile %v", v)
	}
	_, _, t1 := cameraMenu(0)
	_, _, t2 := cameraMenu(int(longueurTour / vitesseCouloir * imagesSeconde))
	if t2 != t1+1 {
		t.Error("après trente-six cases, le tour suivant (et son décor) commence")
	}
}

func TestCouloir_rendu_eclaire(t *testing.T) {
	s := sceneCouloir(1)
	r := rendeurDeTest(t)
	cam, _, _ := cameraMenu(600)
	r.rendre(&s, cam)
	if r.lum(largeur3D/2, hauteur3D-2) == 0 || r.lum(2, hauteur3D/2) == 0 {
		t.Error("le couloir est éclairé : sol devant, mur sur le côté")
	}
}

func TestPlanAccueil_entrees_et_choix(t *testing.T) {
	acc := &ecrans.Accueil{Titre: "MORIA", SousTitre: "sous", Entrees: []string{"Jouer", "Quitter"}, Choix: 1,
		Aide: "aide"}
	p := planAccueil(acc)
	var zones []int
	for _, z := range p.zones {
		if z.genre == zoneMenu {
			zones = append(zones, z.rang)
		}
	}
	if len(zones) != 2 {
		t.Fatalf("zones %v", zones)
	}
	choisi := false
	for _, o := range p.ordres {
		if o.genre == ordreTexte && o.texte == "► Quitter" && o.teinte == teinteCarteBord {
			choisi = true
		}
		if o.x < 0 || o.y < 0 || o.x+o.l > largeurCanevas || o.y+o.h > hauteurCanevas {
			t.Errorf("ordre hors du canevas : %+v", o)
		}
	}
	if !choisi {
		t.Error("l'entrée choisie est dorée et marquée")
	}
	acc.SurPartie = true
	for _, o := range planAccueil(acc).ordres {
		if o.x < 0 || o.x+o.l > largeurCanevas {
			t.Errorf("pause : ordre hors du canevas : %+v", o)
		}
	}
}
