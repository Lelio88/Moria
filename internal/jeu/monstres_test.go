package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

func TestExperience_rat_au_niveau_1(t *testing.T) {
	p := nouvelle(t, 1)
	m := p.creerMonstre(20, 1) // Rat
	if xp := p.experienceDe(m); xp != 4 {
		t.Fatalf("un Rat rapporte %d XP, attendu 4 (regles/04 §8.1)", xp)
	}
}

func TestExperience_cas_fixes(t *testing.T) {
	p := nouvelle(t, 1)
	tests := []struct {
		name   string
		espece int
		want   int
	}{
		{name: "fee", espece: EspeceFee, want: 20},
		{name: "voleur", espece: EspeceVoleur, want: 20},
		{name: "oeil", espece: EspeceOeil, want: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.experienceDe(p.creerMonstre(tt.espece, 1)); got != tt.want {
				t.Errorf("XP %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGagnerExperience_plafond_et_niveau(t *testing.T) {
	p := nouvelle(t, 1)
	p.gagnerExperience(100)
	if p.Joueur.XP != 5 {
		t.Fatalf("XP %d : une victime rapporte au plus la moitié de l'écart (5)", p.Joueur.XP)
	}
	p.Joueur.XP = 9
	p.gagnerExperience(3)
	if p.Joueur.NiveauXP != 2 || p.Joueur.PVMax <= 12 {
		t.Fatalf("passage au niveau 2 attendu : %+v", p.Joueur)
	}
	p.Joueur.NiveauXP, p.Joueur.XP = NiveauXPMax, 20000
	p.gagnerExperience(10)
	if p.Joueur.XP != 20010 {
		t.Fatalf("au niveau 14 l'expérience ne doit plus fondre (regles/02 B1) : %d", p.Joueur.XP)
	}
}

// TestUniques_toujours_sur_une_salle_joignable vérifie la correction de regles/01 B2.
func TestUniques_toujours_sur_une_salle_joignable(t *testing.T) {
	graines := uint32(60)
	if sousRace || testing.Short() {
		graines = 10
	}
	for graine := uint32(1); graine <= graines; graine++ {
		p := nouvelle(t, graine)
		trouves := 0
		for n := 2; n <= NiveauMax; n++ {
			p.entrer(n)
			e := p.Etage()
			acces := joignables(&e.Carte, e.Montee)
			for _, m := range e.Monstres {
				if !m.Unique {
					continue
				}
				trouves++
				if !EstSalle(m.Position) || !acces[m.Position.Y][m.Position.X] {
					t.Fatalf("graine %d : %d mal placé en %v", graine, m.Espece, m.Position)
				}
			}
			if n == NiveauMax && !silmarilAuSol(e) {
				t.Fatalf("graine %d : pas de Silmaril au sol du niveau 15", graine)
			}
		}
		if trouves != len(uniques) {
			t.Fatalf("graine %d : %d uniques posés, attendu %d", graine, trouves, len(uniques))
		}
	}
}

func silmarilAuSol(e *Etage) bool {
	for _, o := range e.Objets {
		if o.EstSilmaril() && EstSalle(o.Position) {
			return true
		}
	}
	return false
}

func TestSauron_deguise(t *testing.T) {
	for graine := uint32(1); graine <= 50; graine++ {
		p := NouvellePartie(hasard.Nouveau(graine), Creation{Standard: true})
		for _, l := range p.monstresEnAttente {
			for _, m := range l {
				if m.Espece != EspeceSauron {
					continue
				}
				f := especes[m.Apparence]
				if f.Unique || containsRune("aEH", f.Symbole) || m.SymboleVu != f.Symbole {
					t.Fatalf("déguisement de Sauron %+v", f)
				}
			}
		}
	}
}

func TestApparitions_a_distance(t *testing.T) {
	p := nouvelle(t, 6)
	for k := 0; k < 60; k++ {
		p.apparitions()
	}
	e := p.Etage()
	if len(e.Monstres) == 0 || len(e.Monstres) > maxMonstresParNiveau {
		t.Fatalf("%d monstres", len(e.Monstres))
	}
	for _, m := range e.Monstres {
		dy, dx := abs(m.Position.Y-p.Joueur.Position.Y), abs(m.Position.X-p.Joueur.Position.X)
		if dy < ecartMin || dy > ecartMin+ecartTirage-1 || dx < ecartMin || dx > ecartMin+ecartTirage-1 {
			t.Fatalf("monstre à (%d, %d) du joueur", dy, dx)
		}
	}
}

func monstreAdjacent(t *testing.T, p *Partie, espece int) (*Monstre, Direction) {
	t.Helper()
	p.Etage().Monstres = nil
	d, q := voisinOuvert(t, p)
	m := p.creerMonstre(espece, 1)
	m.Position = q
	p.Etage().Monstres = []*Monstre{m}
	return m, d
}

func TestAttaquer_tue_et_rapporte(t *testing.T) {
	p := nouvelle(t, 3)
	m, d := monstreAdjacent(t, p, 20)
	m.Defense, m.PV = -1000, 1
	p.Appliquer(Deplacer(d))
	if p.vivant(m) || p.tues[20] != 1 || p.Joueur.XP == 0 {
		t.Fatalf("rat non tué : vivant %v, tués %d, XP %d", p.vivant(m), p.tues[20], p.Joueur.XP)
	}
	if !contientMessage(p.Ecritures(), msgTue) {
		t.Fatal("« Vous avez tué » attendu")
	}
}

func TestAttaqueDuMonstre_blesse_puis_tue(t *testing.T) {
	p := nouvelle(t, 3)
	m, _ := monstreAdjacent(t, p, 20)
	m.Niveau, m.NbDes, m.Faces = 1000, 1, 1
	p.attaqueDuMonstre(m)
	if p.Joueur.PV != 11 {
		t.Fatalf("PV %d après un coup de 1", p.Joueur.PV)
	}
	p.Joueur.PV = 1
	p.attaqueDuMonstre(m)
	if fin, _ := p.Terminee(); fin.Cause != 20 {
		t.Fatalf("fin %+v, attendu tué par le Rat", fin)
	}
}

func TestResurrection(t *testing.T) {
	p := nouvelle(t, 3)
	m, _ := monstreAdjacent(t, p, 20)
	m.Niveau, m.NbDes, m.Faces = 1000, 1, 1
	anneau := &Objet{Categorie: CatAnneau, Type: anneauResurrection, Valeur: 1, Quantite: 1}
	p.sac = append(p.sac, anneau)
	p.equipement.Anneaux[2] = anneau
	p.Joueur.PV = 1
	p.attaqueDuMonstre(m)
	if _, fini := p.Terminee(); fini || anneau.Valeur != 0 || p.Joueur.PV != p.Joueur.PVMax {
		t.Fatalf("résurrection ratée : %+v", p.Joueur)
	}
}

func TestMonstre_se_rapproche(t *testing.T) {
	p := nouvelle(t, 5)
	p.Etage().Monstres = nil
	q, ok := p.presDuJoueur()
	if !ok {
		t.Fatal("aucune case")
	}
	m := p.creerMonstre(20, 1)
	m.Position = q
	m.PasseMur, m.Creuse = 1000, 0
	p.Etage().Monstres = []*Monstre{m}
	avant := abs(q.Y-p.Joueur.Position.Y) + abs(q.X-p.Joueur.Position.X)
	p.tourDesMonstres()
	apres := abs(m.Position.Y-p.Joueur.Position.Y) + abs(m.Position.X-p.Joueur.Position.X)
	if apres >= avant && m.Position == q {
		t.Logf("le rat n'a pas pu avancer (mur), distance %d", avant)
	}
	if apres > avant {
		t.Fatalf("le rat s'est éloigné : %d → %d", avant, apres)
	}
}

// TestPiege_de_Morgoth_jamais_sur_un_escalier vérifie la correction de regles/04 B18.
func TestPiege_de_Morgoth_jamais_sur_un_escalier(t *testing.T) {
	p := nouvelle(t, 5)
	p.poserPiege(p.Etage().Descente)
	if p.Etage().Carte.A(p.Etage().Descente) != Escalier {
		t.Fatal("un piège a remplacé l'escalier")
	}
}

// TestInvoquer_sans_apparition vérifie la correction de regles/04 B4.
func TestInvoquer_sans_apparition(t *testing.T) {
	p := nouvelle(t, 5)
	loin := p.creerMonstre(EspeceMorgoth, 1)
	loin.Position = Position{Y: 2, X: 2}
	p.Etage().Monstres = []*Monstre{loin}
	for i := 0; i < maxMonstresParNiveau-1; i++ {
		p.Etage().Monstres = append(p.Etage().Monstres, &Monstre{Espece: 20, Position: Position{Y: 22, X: 2 + 2*i}})
	}
	p.invoquer()
	if loin.Position != (Position{Y: 2, X: 2}) {
		t.Fatal("un monstre existant a été téléporté")
	}
}

func TestArticles(t *testing.T) {
	tests := []struct {
		espece int
		want   string
	}{{20, "article.le"}, {9, "article.la"}, {19, "article.elide"}, {EspeceMorgoth, "article.unique"}}
	for _, tt := range tests {
		if got := articleDefini(tt.espece); string(got) != tt.want {
			t.Errorf("article de %d = %s, want %s", tt.espece, got, tt.want)
		}
	}
}
