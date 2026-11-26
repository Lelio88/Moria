package fenetre

import (
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

// sceneDe : un lot d'une animation, commencé à l'image 0.
func sceneDe(niveau ecrans.NiveauAnimations, anims ...ecrans.Animation) scene {
	return scene{lot: 1, anims: anims, niveau: niveau}
}

var (
	joueur3D = ecrans.Point{X: 10, Y: 10}
	orc3D    = ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 19}
)

func TestEffets3D_monstre_qui_glisse(t *testing.T) {
	de, vers := ecrans.Point{X: 12, Y: 6}, ecrans.Point{X: 12, Y: 7}
	s := sceneDe(ecrans.AnimationsCompletes, ecrans.Animation{Genre: ecrans.AnimPas, De: de, Vers: vers, Tuile: orc3D})
	ef := s.effets3D(2, joueur3D)
	p, ok := ef.places[celluleDe(vers)]
	_, yd := celluleDe(de).centre()
	_, yv := celluleDe(vers).centre()
	if !ok || p[1] <= yd || p[1] >= yv {
		t.Fatalf("l'orc doit être entre ses deux cases : %v", ef.places)
	}
	objets := avecEffets([]sprite3D{{x: 11.5, y: yv, image: "monstre-19-orc.png"}}, &ef)
	if objets[0].y != p[1] {
		t.Errorf("le sprite de l'orc n'a pas suivi son pas : %+v", objets[0])
	}
	if fin := s.effets3D(dureePas, joueur3D); len(fin.places) != 0 {
		t.Error("le pas fini, l'orc est dans sa case")
	}
	pasJoueur := sceneDe(ecrans.AnimationsCompletes, ecrans.Animation{Genre: ecrans.AnimPas, De: de, Vers: vers,
		Tuile: ecrans.Tuile{Genre: ecrans.TuileJoueur}})
	if ef := pasJoueur.effets3D(2, joueur3D); len(ef.places) != 0 {
		t.Error("le pas du joueur est celui de la caméra, pas celui d'un sprite")
	}
}

func TestEffets3D_coup_porte(t *testing.T) {
	cible := ecrans.Point{X: 10, Y: 9}
	coup := ecrans.Animation{Genre: ecrans.AnimCoup, Vers: cible, Valeur: 7}
	tests := []struct {
		name                       string
		niveau                     ecrans.NiveauAnimations
		eclat, geste, chiffreMonte bool
	}{
		{name: "completes", niveau: ecrans.AnimationsCompletes, eclat: true, geste: true, chiffreMonte: true},
		{name: "reduites", niveau: ecrans.AnimationsReduites, geste: true, chiffreMonte: true},
		{name: "aucune", niveau: ecrans.AnimationsAucune},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ef := sceneDe(tt.niveau, coup).effets3D(4, joueur3D)
			if _, ok := ef.eclats[celluleDe(cible)]; ok != tt.eclat {
				t.Errorf("éclat sur le monstre : %v, attendu %v", ok, tt.eclat)
			}
			if (ef.geste.attaque >= 0) != tt.geste {
				t.Errorf("geste d'attaque %.2f, attendu %v", ef.geste.attaque, tt.geste)
			}
			if len(ef.textes) != 1 || ef.textes[0].texte != "-7" || ef.textes[0].surJoueur {
				t.Fatalf("chiffre des dégâts au-dessus du monstre : %+v", ef.textes)
			}
			if (ef.textes[0].montee > 0) != tt.chiffreMonte {
				t.Errorf("montée du chiffre %.2f", ef.textes[0].montee)
			}
		})
	}
}

func TestEffets3D_coup_recu_et_or(t *testing.T) {
	attaquant := ecrans.Point{X: 11, Y: 10}
	s := sceneDe(ecrans.AnimationsCompletes,
		ecrans.Animation{Genre: ecrans.AnimTouche, De: attaquant, Vers: joueur3D, Valeur: 3},
		ecrans.Animation{Genre: ecrans.AnimOr, Vers: joueur3D, Valeur: 40})
	ef := s.effets3D(3, joueur3D)
	if len(ef.textes) != 2 || !ef.textes[0].surJoueur || !ef.textes[1].surJoueur || ef.textes[1].texte != "+40" {
		t.Errorf("le joueur est la caméra : ses chiffres vont au milieu de l'écran : %+v", ef.textes)
	}
	if ec, ok := ef.eclats[celluleDe(attaquant)]; !ok || ec.teinte != eclatBlanc {
		t.Error("l'attaquant vu s'illumine en blanc")
	}
	if ef.geste.recul < 0 {
		t.Error("les mains tressaillent sous le coup")
	}
}

func TestEffets3D_projectile_et_sort(t *testing.T) {
	cible := ecrans.Point{X: 10, Y: 4}
	tests := []struct {
		name   string
		valeur int
		image  string
	}{
		{name: "objet_lance", valeur: 7, image: "objet-7-arme.png"},
		{name: "sort", valeur: ecrans.ProjectileSort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := sceneDe(ecrans.AnimationsReduites,
				ecrans.Animation{Genre: ecrans.AnimProjectile, De: joueur3D, Vers: cible, Valeur: tt.valeur})
			ef := s.effets3D(5, joueur3D)
			if len(ef.sprites) != 1 {
				t.Fatalf("un projectile en vol : %+v", ef.sprites)
			}
			sp := ef.sprites[0]
			_, yj := celluleDe(joueur3D).centre()
			_, yc := celluleDe(cible).centre()
			if sp.image != tt.image || sp.y >= yj || sp.y <= yc || sp.z <= 0 {
				t.Errorf("projectile %+v : entre le joueur et la cible, au-dessus du sol", sp)
			}
			if tt.image == "" && !sp.lueur {
				t.Error("le sort brille de lui-même")
			}
			if ef.geste.lancer < 0 {
				t.Error("le joueur lance : sa main suit")
			}
			if fin := s.effets3D(6*imagesParCase, joueur3D); len(fin.sprites) != 0 {
				t.Error("arrivé, le projectile disparaît")
			}
		})
	}
}

func TestEffets3D_mort_eclair_objet(t *testing.T) {
	mort := ecrans.Animation{Genre: ecrans.AnimMort, Vers: ecrans.Point{X: 10, Y: 8}, Tuile: orc3D}
	ef := sceneDe(ecrans.AnimationsCompletes, mort).effets3D(dureeMort/2, joueur3D)
	if len(ef.sprites) != 5 || ef.sprites[0].image != "monstre-19-orc.png" || ef.sprites[0].voile <= 0 {
		t.Errorf("l'orc pâlit et quatre éclats s'échappent : %+v", ef.sprites)
	}
	tele := ecrans.Animation{Genre: ecrans.AnimTeleportation, De: joueur3D, Vers: ecrans.Point{X: 40, Y: 12}}
	if ef := sceneDe(ecrans.AnimationsCompletes, tele).effets3D(2, joueur3D); ef.forceFlash <= 0 || ef.flash != teinteBleu {
		t.Error("la téléportation éclaire l'écran de bleu")
	}
	if ef := sceneDe(ecrans.AnimationsReduites, tele).effets3D(2, joueur3D); ef.forceFlash != 0 {
		t.Error("réduites : pas d'éclair")
	}
	potion := ecrans.Animation{Genre: ecrans.AnimObjet, Vers: joueur3D, Valeur: 2}
	if ef := sceneDe(ecrans.AnimationsCompletes, potion).effets3D(10, joueur3D); ef.geste.objet < 0 ||
		ef.geste.imageObjet != "objet-2-potion.png" {
		t.Errorf("la main montre la potion bue : %+v", ef.geste)
	}
	arme := ecrans.Animation{Genre: ecrans.AnimObjet, Vers: joueur3D, Valeur: categorieArme}
	if ef := sceneDe(ecrans.AnimationsCompletes, arme).effets3D(10, joueur3D); ef.geste.changeArme < 0 || ef.geste.objet >= 0 {
		t.Errorf("changer d'arme passe par la main droite, la torche reste en main : %+v", ef.geste)
	}
	if ef := sceneDe(ecrans.AnimationsCompletes, mort).effets3D(dureeChiffre, joueur3D); ef.anime() || len(ef.textes) != 0 {
		t.Error("la scène finie n'ajoute plus rien")
	}
}

func TestRendu_projectile_visible(t *testing.T) {
	v := ecranCarte(
		"#####",
		"#...#",
		"#...#",
		"#.@.#",
		"#####",
	)
	s := scenePour(v)
	sans := rendeurDeTest(t)
	sans.rendre(&s, cameraPour(v.panneau))
	s.objets = append(s.objets, sprite3D{x: 2.5, y: 2.2, couleur: lueurSort, taille: tailleSort3D, z: hautProjectile, lueur: true})
	avec := rendeurDeTest(t)
	avec.rendre(&s, cameraPour(v.panneau))
	diff := 0
	for i := range avec.pix {
		if avec.pix[i] != sans.pix[i] {
			diff++
		}
	}
	if diff < 100 {
		t.Errorf("le sort devant ne change que %d octets de l'image", diff)
	}
}
