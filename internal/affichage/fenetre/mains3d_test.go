package fenetre

import (
	"image"
	"path"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

// mainsSur : les mains dessinées sur une vue noire.
func mainsSur(t *testing.T, m mains3D) *rendeur3D {
	t.Helper()
	r := rendeurDeTest(t)
	clear(r.pix)
	if m.lumiere == ([3]float32{}) {
		m.lumiere = lumiereTorche
	}
	r.dessinerMains(m)
	return r
}

// allumes : le nombre de pixels non noirs dans le rectangle [x0, x1) × [y0, y1).
func (r *rendeur3D) allumes(x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if r.lum(x, y) > 0 {
				n++
			}
		}
	}
	return n
}

func differents(a, b *rendeur3D) int {
	n := 0
	for i := range a.pix {
		if a.pix[i] != b.pix[i] {
			n++
		}
	}
	return n
}

func TestMains_torche_et_arme(t *testing.T) {
	nues := mainsSur(t, mains3D{geste: gesteNul(), marche: -1})
	if nues.allumes(0, hauteur3D/2, largeur3D/3, hauteur3D) < 500 {
		t.Error("la main gauche tient la torche, en bas à gauche")
	}
	if nues.allumes(2*largeur3D/3, hauteur3D/2, largeur3D, hauteur3D) < 500 {
		t.Error("la main droite est en bas à droite")
	}
	if nues.allumes(largeur3D/3, 0, 2*largeur3D/3, hauteur3D/2) != 0 {
		t.Error("au repos, les mains laissent le milieu de la vue libre")
	}
	jaune := 0 // le cœur de la flamme
	for y := range hauteur3D {
		for x := range largeur3D / 3 {
			o := (y*largeur3D + x) * 4
			if nues.pix[o] > 240 && nues.pix[o+1] > 220 && nues.pix[o+2] > 100 {
				jaune++
			}
		}
	}
	if jaune < 20 {
		t.Errorf("la flamme de la torche brille : %d pixels jaunes", jaune)
	}
	epee := mainsSur(t, mains3D{poupee: ecrans.Poupee{Arme: 7}, geste: gesteNul(), marche: -1})
	if epee.allumes(2*largeur3D/3, 0, largeur3D, hauteur3D) <= nues.allumes(2*largeur3D/3, 0, largeur3D, hauteur3D)+200 {
		t.Error("l'épée portée se voit dans la main droite")
	}
	gants := mainsSur(t, mains3D{poupee: ecrans.Poupee{Gantelets: true, Armure: 3}, geste: gesteNul(), marche: -1})
	if differents(gants, nues) == 0 {
		t.Error("gantelets et cotte de mailles changent les mains")
	}
}

func TestMains_gestes(t *testing.T) {
	poupee := ecrans.Poupee{Arme: 7}
	repos := mainsSur(t, mains3D{poupee: poupee, geste: gesteNul(), marche: -1})
	g := gesteNul()
	g.attaque = 0.45
	coup := mainsSur(t, mains3D{poupee: poupee, geste: g, marche: -1})
	if coup.allumes(largeur3D/3, 0, 2*largeur3D/3, hauteur3D) <= repos.allumes(largeur3D/3, 0, 2*largeur3D/3, hauteur3D) {
		t.Error("en plein coup, l'épée balaie le milieu de la vue")
	}
	g = gesteNul()
	g.objet, g.imageObjet = 0.5, "objet-2-potion.png"
	boire := mainsSur(t, mains3D{poupee: poupee, geste: g, marche: -1})
	if differents(boire, repos) < 1000 {
		t.Error("la main gauche montre l'objet utilisé")
	}
	pas := mainsSur(t, mains3D{poupee: poupee, geste: gesteNul(), marche: 0.5, niveau: ecrans.AnimationsCompletes})
	if differents(pas, mainsSur(t, mains3D{poupee: poupee, geste: gesteNul(), marche: -1, niveau: ecrans.AnimationsCompletes})) == 0 {
		t.Error("les mains balancent pendant un pas")
	}
	reduites := mains3D{poupee: poupee, geste: gesteNul(), marche: 0.5, niveau: ecrans.AnimationsReduites}
	arret := reduites
	arret.marche = -1
	if differents(mainsSur(t, reduites), mainsSur(t, arret)) != 0 {
		t.Error("réduites : les mains ne balancent pas")
	}
}

func TestCoupDEpee_revient_au_repos(t *testing.T) {
	for _, f := range []float64{0, 1} {
		if dx, dy, da := coupDEpee(f); dx != 0 || dy != 0 || da != 0 {
			t.Errorf("coupDEpee(%v) = %v %v %v : le coup part du repos et y revient", f, dx, dy, da)
		}
	}
}

func TestMains_une_piece_par_arme(t *testing.T) {
	if len(piecesArmes) != len(armesPoupee) {
		t.Fatalf("%d pièces en main pour %d armes de la poupée", len(piecesArmes), len(armesPoupee))
	}
	r := rendeurDeTest(t)
	for _, nom := range append(piecesArmes[:], piecesFixes...) {
		p, ok := r.mains[nom]
		if !ok {
			t.Errorf("pièce %q absente de mains/", nom)
			continue
		}
		if p.couleur.Bounds() != image.Rect(0, 0, largeur3D, hauteur3D) || p.zones.Bounds() != p.couleur.Bounds() {
			t.Errorf("%q : l'image et ses zones couvrent la vue (%v, %v)", nom, p.couleur.Bounds(), p.zones.Bounds())
		}
		if p.boite.Empty() {
			t.Errorf("%q : image vide", nom)
		}
	}
}

func TestMains_aucune_piece_inutilisee(t *testing.T) {
	utilisees := map[string]bool{}
	for _, nom := range append(piecesArmes[:], piecesFixes...) {
		utilisees[nom+".png"], utilisees[nom+"-zones.png"] = true, true
	}
	entrees, err := mainsFS.ReadDir("mains")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entrees {
		if path.Ext(e.Name()) == ".png" && !utilisees[e.Name()] {
			t.Errorf("mains/%s n'est utilisée par aucune arme", e.Name())
		}
	}
}

func TestMains_milieu_libre_quelle_que_soit_l_arme(t *testing.T) {
	for a := range armesPoupee {
		r := mainsSur(t, mains3D{poupee: ecrans.Poupee{Arme: a}, geste: gesteNul(), marche: -1})
		if n := r.allumes(largeur3D/3, 0, 2*largeur3D/3, hauteur3D/2); n != 0 {
			t.Errorf("arme %d (%s) : %d pixels au milieu de la vue au repos", a, piecesArmes[a], n)
		}
	}
}

func TestMains_peau_et_manche_teintees(t *testing.T) {
	humain := mainsSur(t, mains3D{poupee: ecrans.Poupee{Race: 0}, geste: gesteNul(), marche: -1})
	nain := mainsSur(t, mains3D{poupee: ecrans.Poupee{Race: 2}, geste: gesteNul(), marche: -1})
	if differents(humain, nain) == 0 {
		t.Error("la peau prend la couleur de la race")
	}
	fer := mainsSur(t, mains3D{poupee: ecrans.Poupee{Armure: 5}, geste: gesteNul(), marche: -1})
	if differents(humain, fer) == 0 {
		t.Error("la manche prend la couleur de l'armure")
	}
}

func TestMains_changer_d_arme(t *testing.T) {
	poupee := ecrans.Poupee{Arme: 7}
	repos := mainsSur(t, mains3D{poupee: poupee, geste: gesteNul(), marche: -1})
	g := gesteNul()
	g.changeArme = 0.5
	change := mainsSur(t, mains3D{poupee: poupee, geste: g, marche: -1})
	if change.allumes(largeur3D/2, 0, largeur3D, hauteur3D) >= repos.allumes(largeur3D/2, 0, largeur3D, hauteur3D)/4 {
		t.Error("au milieu du changement, la main droite est sortie de la vue")
	}
	if change.allumes(0, 0, largeur3D/3, hauteur3D) != repos.allumes(0, 0, largeur3D/3, hauteur3D) {
		t.Error("la torche ne bouge pas pendant le changement d'arme")
	}
	g.changeArme = 0
	if differents(mainsSur(t, mains3D{poupee: poupee, geste: g, marche: -1}), repos) != 0 {
		t.Error("le changement part du repos")
	}
}
