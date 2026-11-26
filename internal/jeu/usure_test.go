package jeu

import (
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

// usant : un guerrier nain du remaster (épée en main, armure de cuir), usure active ou non.
func usant(t *testing.T, usure bool) *Partie {
	t.Helper()
	cr := Creation{Nom: "Essai", Standard: true, Race: RaceNain, Classe: ClasseGuerrier, Usure: usure}
	p := NouvellePartie(hasard.Nouveau(1), cr)
	p.Ecritures()
	p.Evenements()
	if p.equipement.Arme == nil || p.equipement.Armure == nil {
		t.Fatal("le guerrier part armé et vêtu")
	}
	return p
}

// cible : un monstre voisin qui se laisse toujours toucher et ne meurt pas.
func cible(t *testing.T, p *Partie) *Monstre {
	t.Helper()
	m, _ := monstreAdjacent(t, p, 20)
	m.Defense, m.Niveau, m.PV = -1000, 1, 1_000_000
	return m
}

func TestUsure_arme_a_chaque_coup_porte(t *testing.T) {
	tests := []struct {
		name  string
		usure bool
		want  int
	}{
		{name: "remaster_avec_usure", usure: true, want: 3},
		{name: "remaster_sans_usure", usure: false, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := usant(t, tt.usure)
			m := cible(t, p)
			for range 3 {
				p.attaquer(m)
			}
			if u := p.equipement.Arme.Usure; u != tt.want {
				t.Errorf("usure de l'épée après 3 coups : %d, attendu %d", u, tt.want)
			}
			m.Defense, m.Niveau = 1000, 1000 // ne touche plus
			p.attaquer(m)
			if u := p.equipement.Arme.Usure; u != tt.want {
				t.Errorf("un coup manqué n'use pas l'arme : %d", u)
			}
		})
	}
}

func TestUsure_jamais_en_origine(t *testing.T) {
	p := NouvellePartie(hasard.Nouveau(1), Creation{Nom: "Essai", Standard: true, Usure: true})
	if p.Usure() {
		t.Fatal("Origine 1986 : l'usure n'existe pas, même demandée")
	}
	if NouvellePartie(hasard.Nouveau(1), Creation{Nom: "Essai", Standard: true, Race: RaceNain,
		Classe: ClasseGuerrier, Usure: true}).Usure() != true {
		t.Fatal("remaster avec usure")
	}
}

func TestUsure_meme_tirages(t *testing.T) {
	// L'usure ne tire aucun nombre : avec ou sans elle, le même combat donne les mêmes coups.
	coups := func(usure bool) []int {
		p := usant(t, usure)
		m := cible(t, p)
		var out []int
		for range 20 {
			p.attaquer(m)
			if e, ok := trouver(p.Evenements(), EvCoup); ok {
				out = append(out, e.Valeur)
			}
		}
		return out
	}
	a, b := coups(true), coups(false)
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("%d coups contre %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("coup %d : %d avec usure, %d sans", i, a[i], b[i])
		}
	}
}

func TestUsure_arme_hors_d_usage_frappe_a_mains_nues(t *testing.T) {
	p := usant(t, true)
	m := cible(t, p)
	epee := p.equipement.Arme
	epee.Usure = durabiliteMax(epee) - 1
	p.attaquer(m) // le coup qui la brise
	if !p.HorsDUsage(epee) {
		t.Fatal("l'épée doit être hors d'usage")
	}
	if !strings.Contains(rendre(t, p, p.Ecritures()), "hors d'usage") {
		t.Error("un message dit que l'arme lâche")
	}
	p.Evenements()
	maxi := 0
	for range 200 {
		p.attaquer(m)
		if e, ok := trouver(p.Evenements(), EvCoup); ok {
			maxi = max(maxi, e.Valeur)
		}
	}
	// À mains nues au niveau 1, Force 18 : 1..2, plus le bras solide du guerrier.
	if maxi > 3 {
		t.Errorf("dégât maximal %d avec une épée brisée : elle frappe encore", maxi)
	}
	if epee.Usure != durabiliteMax(epee) {
		t.Errorf("une arme brisée ne s'use plus : %d", epee.Usure)
	}
}

func TestUsure_armures_a_chaque_coup_recu(t *testing.T) {
	p := usant(t, true)
	m := cible(t, p)
	m.DeAttaque, m.Niveau, m.NbDes, m.Faces = 1, 1000, 1, 1 // touche à coup sûr, 1 PV
	p.Joueur.PV = 1000
	armure := p.equipement.Armure
	ca := p.Joueur.CA()
	p.attaqueDuMonstre(m)
	if armure.Usure != 1 {
		t.Fatalf("usure de l'armure après un coup reçu : %d", armure.Usure)
	}
	armure.Usure = durabiliteMax(armure) - 1
	p.attaqueDuMonstre(m)
	if !p.HorsDUsage(armure) || p.Joueur.CA() != ca-caArmure[armure.Type]-armure.Valeur {
		t.Fatalf("armure hors d'usage : CA %d (avant %d)", p.Joueur.CA(), ca)
	}
	m.Niveau = -1000 // ne touche plus
	h := &Objet{Categorie: CatArmure, Type: ArmureHeaume, Quantite: 1}
	p.equipement.Heaume = h
	p.attaqueDuMonstre(m)
	if h.Usure != 0 {
		t.Error("un coup esquivé n'use rien")
	}
}

func TestUsure_rouille(t *testing.T) {
	p := usant(t, true)
	mailles := &Objet{Categorie: CatArmure, Type: 3, Quantite: 1}
	p.equipement.Armure = mailles
	p.recalculerCA()
	p.rouiller()
	if mailles.Usure != usureRouille || mailles.Valeur != -1 {
		t.Errorf("rouille : usure %d, +N %d", mailles.Usure, mailles.Valeur)
	}
}

func TestUsure_enchantement_et_designation(t *testing.T) {
	neuve := &Objet{Categorie: CatArme, Type: 7, Quantite: 1, Connu: true}
	enchantee := &Objet{Categorie: CatArme, Type: 7, Quantite: 1, Valeur: 2, Connu: true}
	if durabiliteMax(enchantee) <= durabiliteMax(neuve) {
		t.Error("un enchantement ralentit l'usure")
	}
	fleche := &Objet{Categorie: CatArme, Type: ArmeFleche, Quantite: 5}
	if durabiliteMax(fleche) != 0 {
		t.Error("les flèches ne s'usent pas")
	}
	p := usant(t, true)
	tests := []struct {
		name   string
		usure  int
		want   string
		absent string
	}{
		{name: "neuve", usure: 0, absent: "%"},
		{name: "entamee", usure: durabiliteMax(neuve) / 2, want: "[50 %]"},
		{name: "presque_finie", usure: durabiliteMax(neuve) - 1, want: "[1 %]"},
		{name: "hors_d_usage", usure: durabiliteMax(neuve), want: "[hors d'usage]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			neuve.Usure = tt.usure
			s := rendre(t, p, p.Designation(neuve))
			if tt.want != "" && !strings.Contains(s, tt.want) || tt.absent != "" && strings.Contains(s, tt.absent) {
				t.Errorf("désignation %q", s)
			}
		})
	}
	sans := usant(t, false)
	neuve.Usure = 10
	if s := rendre(t, sans, sans.Designation(neuve)); strings.Contains(s, "%") {
		t.Errorf("sans usure, aucun état : %q", s)
	}
}

// auMarchand pose le joueur sur la case du marchand du niveau courant.
func auMarchand(t *testing.T, p *Partie) {
	t.Helper()
	for y := 1; y <= Hauteur; y++ {
		for x := 1; x <= Largeur; x++ {
			if p.Etage().Carte.A(Position{Y: y, X: x}) == Magasin {
				p.Joueur.Position = Position{Y: y, X: x}
				return
			}
		}
	}
	t.Fatalf("pas de marchand au niveau %d", p.Courant)
}

func TestUsure_reparation_au_marchand(t *testing.T) {
	p := usant(t, true)
	auMarchand(t, p)
	epee, armure := p.equipement.Arme, p.equipement.Armure
	epee.Usure = durabiliteMax(epee) // brisée
	armure.Usure = durabiliteMax(armure) / 2
	p.recalculerCA()
	p.Joueur.Or = 0
	if r := p.Reparations(); len(r) != 0 {
		t.Fatalf("sans or, rien à réparer : %+v", r)
	}
	p.Joueur.Or = 100_000
	r := p.Reparations()
	if len(r) != 2 || r[0].Prix <= 0 || r[1].Prix <= 0 {
		t.Fatalf("épée et armure à réparer, à un prix : %+v", r)
	}
	i := 0
	if r[1].Objet == epee {
		i = 1
	}
	or := p.Joueur.Or
	p.Appliquer(Commande{Type: CmdReparer, Article: i})
	if epee.Usure != 0 || p.Joueur.Or != or-r[i].Prix || p.HorsDUsage(epee) {
		t.Fatalf("réparation : usure %d, or %d (avant %d, prix %d)", epee.Usure, p.Joueur.Or, or, r[i].Prix)
	}
	if p.Joueur.Nourriture != nourritureDepart {
		t.Error("réparer ne coûte pas de tour")
	}
	if pleine, moitie := prixReparation(&Objet{Categorie: CatArmure, Type: 1, Usure: durabiliteMax(armure)}),
		prixReparation(armure); pleine <= moitie {
		t.Errorf("plus l'objet est usé, plus la réparation coûte : %d contre %d", pleine, moitie)
	}
}

func TestUsure_marchands_aux_niveaux_5_et_10(t *testing.T) {
	compter := func(p *Partie, n int) int {
		p.entrer(n)
		k := 0
		for y := 1; y <= Hauteur; y++ {
			for x := 1; x <= Largeur; x++ {
				if p.Etage().Carte.A(Position{Y: y, X: x}) == Magasin {
					k++
				}
			}
		}
		return k
	}
	avec, sans := usant(t, true), usant(t, false)
	for _, n := range []int{5, 10} {
		if compter(avec, n) != 1 || compter(sans, n) != 0 {
			t.Errorf("niveau %d : un marchand avec l'usure, aucun sans", n)
		}
	}
	if compter(avec, 4) != 0 {
		t.Error("niveau 4 : pas de marchand")
	}
}
