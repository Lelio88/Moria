package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

func TestKitDeDepart(t *testing.T) {
	p := nouvelle(t, 4)
	sac := p.Sac()
	if len(sac) != 3 || sac[0].Categorie != CatNourriture || sac[1].Type != ArmeArc || !sac[2].EstFleche() {
		t.Fatalf("sac de départ %+v", sac)
	}
	if q := sac[2].Quantite; q < 7 || q > 20 {
		t.Fatalf("%d flèches, attendu 7..20", q)
	}
	if p.Charge() != 6 || p.Capacite() != 38 {
		t.Fatalf("charge %d / %d, attendu 6 / 38", p.Charge(), p.Capacite())
	}
}

func TestGenererObjets_bornes_par_categorie(t *testing.T) {
	for graine := uint32(1); graine <= 200; graine++ {
		p := nouvelle(t, graine)
		var n [nbCategories]int
		for _, o := range p.Etage().Objets {
			n[o.Categorie]++
			if p.Etage().Carte.A(o.Position) != Sol {
				t.Fatalf("graine %d : objet posé sur %c", graine, p.Etage().Carte.A(o.Position).Glyphe())
			}
			if !joignables(&p.Etage().Carte, p.Etage().Montee)[o.Position.Y][o.Position.X] {
				t.Fatalf("graine %d : objet injoignable en %v", graine, o.Position)
			}
		}
		for c := CatOr; c < nbCategories; c++ {
			min := objetsParNiveau[0][c]
			max := min + max(objetsParNiveau[1][c]-1, 0) + objetsParNiveau[2][c]
			if n[c] < min || n[c] > max {
				t.Fatalf("graine %d : %d objets de catégorie %d, attendu %d..%d", graine, n[c], c, min, max)
			}
		}
	}
}

func TestCreerObjet_regles(t *testing.T) {
	p := NouvellePartie(hasard.Nouveau(1), Creation{Standard: true})
	for k := 0; k < 3000; k++ {
		for c := CatOr; c < nbCategories; c++ {
			o := p.creerObjet(c, 1+k%NiveauMax)
			switch {
			case c == CatBaguette && (o.Valeur < 1 || o.Valeur > 2*(chargesBaguette[o.Type]/2)+1):
				t.Fatalf("baguette %d : %d charges", o.Type, o.Valeur)
			case c == CatAmulette && (o.Lot < 1 || o.Lot > nbGemmes || o.Prix < 60 || !o.Malefice):
				t.Fatalf("amulette %+v", o)
			case c == CatArme && o.EstFleche() && (o.Quantite < 5 || o.Quantite > 14):
				t.Fatalf("lot de %d flèches", o.Quantite)
			case c != CatOr && c != CatAmulette && o.Malefice != (o.Valeur < 0 ||
				c == CatAnneau && (o.Type == anneauTeleportation || o.Type == anneauFaiblesse)):
				t.Fatalf("maléfice incohérent %+v", o)
			case o.Poids != poidsObjet(c, o.Type):
				t.Fatalf("poids %+v", o)
			}
		}
	}
	if !p.anneauUniqueCree {
		t.Fatal("l'Anneau unique aurait dû apparaître")
	}
}

func poserSousLeJoueur(p *Partie, o *Objet) {
	o.Position = p.Joueur.Position
	p.Etage().Objets = append(p.Etage().Objets, o)
}

func TestRamasser_or_et_pile(t *testing.T) {
	p := nouvelle(t, 2)
	poserSousLeJoueur(p, &Objet{Categorie: CatOr, Valeur: 42, Quantite: 1})
	p.ramasser()
	if p.Joueur.Or != 42 || p.ObjetEn(p.Joueur.Position) != nil {
		t.Fatal("l'or va dans la bourse")
	}
	for k := 0; k < 2; k++ {
		poserSousLeJoueur(p, &Objet{Categorie: CatPotion, Type: 3, Quantite: 1, Poids: 1})
		p.ramasser()
	}
	if len(p.Sac()) != 4 || p.Sac()[1].Categorie != CatPotion || p.Sac()[1].Quantite != 2 {
		t.Fatalf("potions mal rangées : %+v", p.Sac())
	}
	if p.Charge() != 8 {
		t.Fatalf("charge %d, attendu 8", p.Charge())
	}
}

func TestRamasser_trop_lourd(t *testing.T) {
	p := nouvelle(t, 2)
	p.Joueur.Force = 3
	poserSousLeJoueur(p, &Objet{Categorie: CatArmure, Type: 6, Quantite: 1, Poids: 12})
	p.Ecritures()
	p.ramasser()
	if len(p.Sac()) != 3 || p.ObjetEn(p.Joueur.Position) == nil || !contientMessage(p.Ecritures(), msgPlusDePlace) {
		t.Fatal("l'objet trop lourd reste au sol")
	}
}

func TestRanger_ordre_des_categories(t *testing.T) {
	p := nouvelle(t, 2)
	if k := p.ranger(&Objet{Categorie: CatArme, Type: 2, Quantite: 1}); k != 2 {
		t.Fatalf("arme rangée en %d, attendu 2 (avant les armes déjà là)", k)
	}
	if k := p.ranger(&Objet{Categorie: CatOr - 0, Quantite: 1}); k != 1 {
		t.Fatalf("catégorie la plus basse en tête : %d", k)
	}
}

func TestPermuter_est_une_permutation(t *testing.T) {
	p := nouvelle(t, 8)
	vu := map[int]bool{}
	for _, c := range p.ident.couleur[1:] {
		vu[c] = true
	}
	if len(vu) != nbCouleurs || vu[0] {
		t.Fatalf("couleurs %v", p.ident.couleur)
	}
	for ty := 1; ty <= maxTypes; ty++ {
		if n := len(p.Titre(ty)); n < syllabesMin || n > syllabesMin+syllabesTirage-1 {
			t.Fatalf("titre de %d syllabes", n)
		}
	}
}

func TestLettreDuSac(t *testing.T) {
	tests := []struct {
		k    int
		want rune
	}{{1, 'a'}, {26, 'z'}, {27, 'A'}, {28, 'B'}}
	for _, tt := range tests {
		if got := LettreDuSac(tt.k); got != tt.want {
			t.Errorf("LettreDuSac(%d) = %c, want %c", tt.k, got, tt.want)
		}
	}
}

func TestMagasin(t *testing.T) {
	p := nouvelle(t, 1)
	for y := 1; y <= Hauteur; y++ {
		for x := 1; x <= Largeur; x++ {
			if p.Etage().Carte.A(Position{Y: y, X: x}) == Magasin {
				p.Joueur.Position = Position{Y: y, X: x}
			}
		}
	}
	if !p.AuMagasin() {
		t.Fatal("le niveau 1 a un marchand")
	}
	p.Joueur.Or = 150
	if a := p.Articles(CatArme); len(a) != 2 || a[0].Prix != 100 { // poignard et dague
		t.Fatalf("articles à moins de 150 po : %+v", a)
	}
	p.Etage().Objets = nil
	p.Appliquer(Commande{Type: CmdAcheter, Lettre: '2', Article: 1})
	if p.Joueur.Or != 50 || len(p.Etage().Objets) != 1 || p.Etage().Objets[0].Type != 1 || p.Joueur.Nourriture != 1000 {
		t.Fatalf("achat du poignard : or %d, objets %d", p.Joueur.Or, len(p.Etage().Objets))
	}
}
