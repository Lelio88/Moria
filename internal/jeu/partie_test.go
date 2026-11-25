package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/langue"
)

func nouvelle(t *testing.T, graine uint32) *Partie {
	t.Helper()
	p := NouvellePartie(hasard.Nouveau(graine), Creation{Nom: "Essai", Standard: true})
	p.Ecritures()
	return p
}

// voisinOuvert renvoie une direction vers une case de sol libre, et cette case.
func voisinOuvert(t *testing.T, p *Partie) (Direction, Position) {
	t.Helper()
	for d := Bas; d <= Haut; d++ {
		q := Position{Y: p.Joueur.Position.Y + vecteurs[d].Y, X: p.Joueur.Position.X + vecteurs[d].X}
		if p.Etage().Carte.A(q) == Sol {
			return d, q
		}
	}
	t.Fatal("aucun voisin ouvert")
	return 0, Position{}
}

func contientMessage(e []Ecriture, n int) bool {
	for _, w := range e {
		if w.Type == EcrTexte && w.Cle == langue.Msg(n) {
			return true
		}
	}
	return false
}

func TestCreation_valide(t *testing.T) {
	tests := []struct {
		name string
		c    Creation
		want bool
	}{
		{name: "standard", c: Creation{Standard: true}, want: true},
		{name: "equilibre", c: Creation{Force: 15, Dex: 15}, want: true},
		{name: "intelligence_negative", c: Creation{Force: 30, Dex: 20}, want: false},
		{name: "force_trop_faible", c: Creation{Force: 2, Dex: 24}, want: false},
		{name: "intelligence_trop_forte", c: Creation{Force: 10, Dex: 10}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.c.Valide(); got != tt.want {
				t.Errorf("Valide() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNouvellePartie_etat_initial(t *testing.T) {
	p := nouvelle(t, 7)
	j := p.Joueur
	if j.PV != 12 || j.PVMax != 12 || j.Force != 16 || j.Dex != 14 || j.Int != 14 {
		t.Fatalf("caractéristiques %+v", j)
	}
	if j.Nourriture != 1000 || j.Soif() != 3000 || j.NiveauXP != 1 || p.Courant != 1 {
		t.Fatalf("état de départ %+v niveau %d", j, p.Courant)
	}
	if !p.Etage().Vu(j.Position) {
		t.Fatal("la case du joueur doit être découverte")
	}
}

// TestDepart_toujours_sur_une_salle_libre vérifie la correction de regles/01 B9.
func TestDepart_toujours_sur_une_salle_libre(t *testing.T) {
	for graine := uint32(1); graine <= 300; graine++ {
		p := nouvelle(t, graine)
		if pos := p.Joueur.Position; !EstSalle(pos) || p.Etage().Carte.A(pos) != Sol {
			t.Fatalf("graine %d : départ en %v sur %c", graine, pos, p.Etage().Carte.A(pos).Glyphe())
		}
	}
}

func TestDeplacer_mur_ne_coute_pas_de_tour(t *testing.T) {
	p := nouvelle(t, 3)
	pos := p.Joueur.Position
	for d := Bas; d <= Haut; d++ {
		q := Position{Y: pos.Y + vecteurs[d].Y, X: pos.X + vecteurs[d].X}
		p.Etage().Carte.Poser(q, MurHorizontal)
	}
	p.Appliquer(Deplacer(Haut))
	if p.Joueur.Position != pos || p.Joueur.Nourriture != 1000 {
		t.Fatalf("bloqué : position %v, nourriture %d", p.Joueur.Position, p.Joueur.Nourriture)
	}
}

func TestDeplacer_case_ouverte(t *testing.T) {
	p := nouvelle(t, 3)
	d, q := voisinOuvert(t, p)
	p.Appliquer(Deplacer(d))
	if p.Joueur.Position != q || p.Joueur.Nourriture != 999 {
		t.Fatalf("position %v (attendu %v), nourriture %d", p.Joueur.Position, q, p.Joueur.Nourriture)
	}
}

func TestDecouvrir_s_arrete_au_premier_mur(t *testing.T) {
	p := nouvelle(t, 11)
	pos := p.Joueur.Position
	e := p.Etage()
	for k := 1; ; k++ {
		q := Position{Y: pos.Y - k, X: pos.X}
		if !e.Vu(q) {
			t.Fatalf("case %v non découverte avant le mur", q)
		}
		if e.Carte.A(q).EstMur() || k == p.Joueur.NiveauXP+porteeBase {
			if au := (Position{Y: q.Y - 1, X: q.X}); DansLaCarte(au) && e.Vu(au) && !p.Visible(au) {
				t.Fatalf("la vue a traversé le mur en %v", au)
			}
			break
		}
	}
}

func TestEscaliers_descendre_puis_remonter(t *testing.T) {
	p := nouvelle(t, 5)
	p.Joueur.Position = p.Etage().Descente
	p.Appliquer(Commande{Type: CmdDescendre})
	if p.Courant != 2 || p.Joueur.Position != p.Etage().Montee {
		t.Fatalf("niveau %d en %v", p.Courant, p.Joueur.Position)
	}
	if p.Joueur.Nourriture != 998 {
		t.Fatalf("la descente et le repos automatique coûtent deux tours : nourriture %d", p.Joueur.Nourriture)
	}
	p.Appliquer(Commande{Type: CmdMonter})
	if p.Courant != 1 || p.Joueur.Position != p.Etage().Descente {
		t.Fatalf("remontée : niveau %d en %v", p.Courant, p.Joueur.Position)
	}
}

func TestEscaliers_mauvais_escalier(t *testing.T) {
	p := nouvelle(t, 5)
	p.Joueur.Position = p.Etage().Descente
	p.Appliquer(Commande{Type: CmdMonter})
	if !contientMessage(p.Ecritures(), msgPasMontee) || p.Courant != 1 {
		t.Fatal("monter par la descente doit être refusé")
	}
}

// TestSortie_cachee_sans_Silmaril : la sortie du niveau 1 passe pour du sol (regles/01 §2.7).
func TestSortie_cachee_sans_Silmaril(t *testing.T) {
	p := nouvelle(t, 5)
	p.Joueur.Position = p.Etage().Montee
	p.Appliquer(Commande{Type: CmdDescendre})
	p.Appliquer(Commande{Type: CmdMonter})
	if _, fini := p.Terminee(); fini || len(filtrerTextes(p.Ecritures())) != 0 {
		t.Fatal("la sortie cachée ne doit ni réagir ni se trahir par un message")
	}
}

func filtrerTextes(e []Ecriture) []Ecriture {
	var out []Ecriture
	for _, w := range e {
		if w.Type == EcrTexte {
			out = append(out, w)
		}
	}
	return out
}

func TestChute_par_une_trappe(t *testing.T) {
	p := nouvelle(t, 9)
	d, q := voisinOuvert(t, p)
	p.Etage().Carte.Poser(q, TrappeCachee)
	niveau1 := p.Etage()
	p.Appliquer(Deplacer(d))
	if p.Courant != 2 {
		t.Fatalf("niveau %d après la chute", p.Courant)
	}
	if niveau1.Carte.A(q) != Trappe {
		t.Fatal("la trappe doit devenir un trou visible")
	}
	if p.Joueur.PV != 9 { // Trunc(12 × 0,7) + 1
		t.Fatalf("PV %d après la chute", p.Joueur.PV)
	}
}

// TestChute_jamais_emmure vérifie la correction de regles/01 B1 : on atterrit toujours
// sur une salle libre, joignable depuis l'escalier de montée.
func TestChute_jamais_emmure(t *testing.T) {
	for graine := uint32(1); graine <= 200; graine++ {
		p := nouvelle(t, graine)
		p.entrer(2)
		for _, q := range []Position{{3, 3}, {11, 41}, {21, 77}, {1, 1}, {23, 79}} {
			a := p.atterrissage(q)
			if !EstSalle(a) || p.Etage().Carte.A(a) != Sol {
				t.Fatalf("graine %d : atterrissage en %v depuis %v", graine, a, q)
			}
			if !joignables(&p.Etage().Carte, p.Etage().Montee)[a.Y][a.X] {
				t.Fatalf("graine %d : atterrissage %v injoignable", graine, a)
			}
		}
	}
}

func TestPiege_blesse_et_disparait(t *testing.T) {
	p := nouvelle(t, 13)
	d, q := voisinOuvert(t, p)
	p.Etage().Carte.Poser(q, PiegeCache)
	p.Joueur.PV, p.Joueur.PVMax = 50, 50
	p.Appliquer(Deplacer(d))
	if pv := p.Joueur.PV; pv > 50-degatsPiege || pv < 50-degatsPiege-desPiege*(facesPiege-1) {
		t.Fatalf("PV %d après le piège", pv)
	}
	if p.Etage().Carte.A(q) != Sol {
		t.Fatal("le piège déclenché disparaît")
	}
}

func TestEau_desaltere(t *testing.T) {
	p := nouvelle(t, 13)
	d, q := voisinOuvert(t, p)
	p.Etage().Carte.Poser(q, Eau)
	p.Joueur.compteurs[EffetSoif] = 300
	p.Appliquer(Deplacer(d))
	if p.Joueur.Soif() != soifBoire-1 {
		t.Fatalf("soif %d après avoir bu", p.Joueur.Soif())
	}
}

func TestFaim_messages_et_morts(t *testing.T) {
	tests := []struct {
		name       string
		nourriture int
		force      int
		msg        int
		cause      Cause
	}{
		{name: "annonce_faim", nourriture: 101, force: 16, msg: msgFaim},
		{name: "affaibli", nourriture: 51, force: 16, msg: msgAffaibli},
		{name: "mort_de_faim", nourriture: -200, force: 16, cause: CauseFaim},
		{name: "epuisement", nourriture: 500, force: 0, cause: CauseEpuisement},
		{name: "gourmandise", nourriture: 4002, force: 16, cause: CauseGourmandise},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 1)
			p.Joueur.Nourriture, p.Joueur.Force = tt.nourriture, tt.force
			p.Appliquer(Commande{Type: CmdAttendre})
			fin, fini := p.Terminee()
			if tt.cause != 0 {
				if !fini || fin.Cause != tt.cause {
					t.Fatalf("fin %+v, attendu %c", fin, tt.cause)
				}
				return
			}
			if !contientMessage(p.Ecritures(), tt.msg) {
				t.Fatalf("message %d attendu", tt.msg)
			}
		})
	}
}

func TestSoif_mortelle(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.compteurs[EffetSoif] = 1
	p.Appliquer(Commande{Type: CmdAttendre})
	if fin, _ := p.Terminee(); fin.Cause != CauseSoif {
		t.Fatalf("fin %+v", fin)
	}
}

func TestEffet_fin_avec_message(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.activer(EffetAveugle, 1)
	p.Appliquer(Commande{Type: CmdAttendre})
	e := p.Ecritures()
	if p.Joueur.A(EffetAveugle) || !contientMessage(e, 12) || e[len(e)-1].Type != EcrEncore {
		t.Fatalf("fin de cécité mal annoncée : %+v", e)
	}
}

func TestRegeneration(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.PV, p.Joueur.compteRegen = 5, 0
	p.Appliquer(Commande{Type: CmdAttendre})
	if p.Joueur.PV != 6 || p.Joueur.compteRegen != (NiveauMax-1)/2 {
		t.Fatalf("PV %d, compte %d", p.Joueur.PV, p.Joueur.compteRegen)
	}
}

func TestParalysie_passe_les_tours_seule(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.paralysie = 3
	p.Appliquer(Commande{Type: CmdAttendre})
	if p.Joueur.Paralyse() || p.Joueur.Nourriture != 1000-4 || !contientMessage(p.Ecritures(), msgPlusParalyse) {
		t.Fatalf("paralysie : nourriture %d", p.Joueur.Nourriture)
	}
}

func TestAccelere_rejoue_dans_le_tour(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.activer(EffetAccelere, 10)
	p.Joueur.PV, p.Joueur.compteRegen = 5, 0
	p.Appliquer(Commande{Type: CmdAttendre})
	if !p.bonusEnAttente || p.Joueur.PV != 5 {
		t.Fatal("la seconde commande doit venir avant la régénération")
	}
	p.Appliquer(Commande{Type: CmdAttendre})
	if p.bonusEnAttente || p.Joueur.PV != 6 || p.Joueur.Nourriture != 999 {
		t.Fatalf("tour accéléré : PV %d, nourriture %d", p.Joueur.PV, p.Joueur.Nourriture)
	}
}

func TestFins_par_commande(t *testing.T) {
	tests := []struct {
		name  string
		cmd   Commande
		intel int
		cause Cause
	}{
		{name: "suicide", cmd: Commande{Type: CmdSuicider}, intel: 14, cause: CauseLassitude},
		{name: "abandon", cmd: Commande{Type: CmdAbandonner}, intel: 14, cause: CauseAbandon},
		{name: "folie", cmd: Commande{Type: CmdAttendre}, intel: 0, cause: CauseFolie},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 1)
			p.Joueur.Int = tt.intel
			p.Appliquer(tt.cmd)
			fin, fini := p.Terminee()
			if !fini || fin.Cause != tt.cause || fin.Niveau != 1 {
				t.Fatalf("fin %+v", fin)
			}
			p.Appliquer(Commande{Type: CmdAttendre})
			if p.Joueur.Nourriture != 1000 {
				t.Fatal("une partie finie ne bouge plus")
			}
		})
	}
}
