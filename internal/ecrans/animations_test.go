package ecrans

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/reglages"
)

// ecranDe : la case d'écran d'une position de carte (sans désorientation).
func ecranDe(q jeu.Position) Point { return Point{X: q.X, Y: q.Y + 1} }

func animationsDe(t *testing.T, v *vuePartie, g GenreAnimation) []Animation {
	t.Helper()
	var out []Animation
	for _, a := range v.a.e.Panneau().Animations {
		if a.Genre == g {
			out = append(out, a)
		}
	}
	return out
}

// partieAnimee : une partie dessinée une première fois (l'état de départ n'anime rien).
func partieAnimee(t *testing.T) *vuePartie {
	t.Helper()
	v, _ := vueDeTest(t, nil)
	v.p.Evenements()
	v.redessiner()
	if n := len(v.a.e.Panneau().Animations); n != 0 {
		t.Fatalf("le premier dessin n'anime rien : %d animations", n)
	}
	return v
}

// Les lots se suivent d'une partie à l'autre de la séance : la fenêtre ne joue les bruits
// et les animations que d'un lot plus récent que le dernier entendu.
func TestAnimations_lots_croissants_d_une_partie_a_l_autre(t *testing.T) {
	premiere := partieAnimee(t)
	d, _ := voisinLibre(t, premiere.p)
	premiere.jouer(jeu.Deplacer(d))
	premiere.redessiner()
	dernier := premiere.a.e.Panneau().Lot

	seconde := &vuePartie{a: premiere.a, p: jeu.NouvellePartie(hasard.Nouveau(43),
		jeu.Creation{Nom: "Boromir", Standard: true}), de: hasard.Nouveau(8)}
	seconde.p.Evenements()
	seconde.redessiner()
	d, _ = voisinLibre(t, seconde.p)
	seconde.jouer(jeu.Deplacer(d))
	seconde.redessiner()
	if lot := seconde.a.e.Panneau().Lot; lot <= dernier {
		t.Fatalf("premier lot de la seconde partie : %d, après %d : il ne serait pas entendu", lot, dernier)
	}
}

func TestAnimations_pas_du_joueur_et_lot(t *testing.T) {
	v := partieAnimee(t)
	lot := v.a.e.Panneau().Lot
	depart := v.p.Joueur.Position
	d, q := voisinLibre(t, v.p)
	v.jouer(jeu.Deplacer(d))
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn.Lot != lot+1 {
		t.Fatalf("lot %d, attendu %d", pn.Lot, lot+1)
	}
	pas := animationsDe(t, v, AnimPas)
	if len(pas) != 1 {
		t.Fatalf("%d pas animés", len(pas))
	}
	a := pas[0]
	if a.De != ecranDe(depart) || a.Vers != ecranDe(q) || a.Tuile.Genre != TuileJoueur || a.Fond.Genre != TuileTerrain {
		t.Errorf("pas = %+v", a)
	}
	if pn.Joueur != ecranDe(q) || !pn.Eclairees[q.Y][q.X-1] {
		t.Errorf("joueur en %+v, case éclairée %v", pn.Joueur, pn.Eclairees[q.Y][q.X-1])
	}
	v.redessiner() // un dessin de plus sans commande ne rejoue rien
	if v.a.e.Panneau().Lot != pn.Lot {
		t.Error("un nouveau lot sans nouvel événement")
	}
}

// voisinLibre : une direction vers une case de sol voisine, et cette case.
func voisinLibre(t *testing.T, p *jeu.Partie) (jeu.Direction, jeu.Position) {
	t.Helper()
	j := p.Joueur.Position
	for _, c := range []struct {
		d jeu.Direction
		q jeu.Position
	}{
		{jeu.Bas, jeu.Position{Y: j.Y + 1, X: j.X}}, {jeu.Gauche, jeu.Position{Y: j.Y, X: j.X - 1}},
		{jeu.Droite, jeu.Position{Y: j.Y, X: j.X + 1}}, {jeu.Haut, jeu.Position{Y: j.Y - 1, X: j.X}},
	} {
		if p.Etage().Carte.A(c.q) == jeu.Sol && p.MonstreVisible(c.q) == nil {
			return c.d, c.q
		}
	}
	t.Fatal("aucun voisin libre")
	return 0, jeu.Position{}
}

func TestAnimations_monstre_vu_ou_invisible(t *testing.T) {
	v := partieAnimee(t)
	p := v.p
	q := voisinVisible(t, p, p.Joueur.Position)
	orc := &jeu.Monstre{Espece: 19, Apparence: 19, Symbole: 'O', SymboleVu: 'O', Position: q}
	p.Etage().Monstres = []*jeu.Monstre{orc}
	v.redessiner()
	tests := []struct {
		name      string
		invisible bool
		want      int
	}{
		{name: "vu", want: 1},
		{name: "invisible", invisible: true, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orc.Invisible = tt.invisible
			v.redessiner()
			lot := v.a.e.Panneau().Lot
			v.evenements = append(v.evenements, jeu.Evenement{Type: jeu.EvPas, De: q, Vers: q,
				Monstre: true, Apparence: 19, Niveau: 1})
			v.redessiner()
			var pas []Animation
			if v.a.e.Panneau().Lot != lot { // sans animation nouvelle, le lot ne change pas
				pas = animationsDe(t, v, AnimPas)
			}
			if len(pas) != tt.want {
				t.Fatalf("%d pas animés, attendu %d", len(pas), tt.want)
			}
			if tt.want == 1 && pas[0].Tuile != (Tuile{Genre: TuileMonstre, Code: 19}) {
				t.Errorf("tuile animée %+v", pas[0].Tuile)
			}
		})
	}
}

func TestAnimations_coup_et_mort_avec_l_apparence_dessinee(t *testing.T) {
	v := partieAnimee(t)
	p := v.p
	q := voisinVisible(t, p, p.Joueur.Position)
	// Carcharoth (29) sous l'apparence d'un Rat (20) : la mort montre le Rat.
	m := &jeu.Monstre{Espece: 29, Apparence: 20, Symbole: 'L', SymboleVu: 'R', Position: q}
	p.Etage().Monstres = []*jeu.Monstre{m}
	v.redessiner()
	p.Etage().Monstres = nil
	v.evenements = append(v.evenements,
		jeu.Evenement{Type: jeu.EvCoup, Vers: q, Valeur: 7, Monstre: true, Apparence: 20, Niveau: 1},
		jeu.Evenement{Type: jeu.EvMort, Vers: q, Monstre: true, Apparence: 20, Niveau: 1},
		jeu.Evenement{Type: jeu.EvPas, De: q, Vers: q, Monstre: true, Niveau: 2}) // autre niveau : ignoré
	v.redessiner()
	coups := animationsDe(t, v, AnimCoup)
	if len(coups) != 1 || coups[0].Vers != ecranDe(q) || coups[0].Valeur != 7 {
		t.Fatalf("coups = %+v", coups)
	}
	morts := animationsDe(t, v, AnimMort)
	if len(morts) != 1 || morts[0].Tuile != (Tuile{Genre: TuileMonstre, Code: 20}) {
		t.Fatalf("morts = %+v", morts)
	}
	if n := len(animationsDe(t, v, AnimPas)); n != 0 {
		t.Errorf("pas d'un autre niveau animé : %d", n)
	}
}

func TestAnimations_blessure_niveau_et_teleportation(t *testing.T) {
	v := partieAnimee(t)
	p := v.p
	p.Joueur.PV -= 3 // piège, poison… : une perte sans coup de monstre
	v.redessiner()
	if b := animationsDe(t, v, AnimBlessure); len(b) != 1 || b[0].Valeur != 3 || b[0].Vers != ecranDe(p.Joueur.Position) {
		t.Fatalf("blessure = %+v", b)
	}
	avant := p.Joueur.Position
	_, q := voisinLibre(t, p)
	p.Joueur.Position = jeu.Position{Y: q.Y, X: q.X} // déplacé sans pas : téléporté
	v.redessiner()
	if tp := animationsDe(t, v, AnimTeleportation); len(tp) != 1 || tp[0].De != ecranDe(avant) {
		t.Fatalf("téléportation = %+v", tp)
	}
	p.Joueur.Position = p.Etage().Descente
	p.Appliquer(jeu.Commande{Type: jeu.CmdDescendre})
	v.evenements = append(v.evenements, p.Evenements()...)
	v.redessiner()
	pn := v.a.e.Panneau()
	if len(pn.Animations) != 1 || pn.Animations[0].Genre != AnimNiveau {
		t.Fatalf("changement de niveau : %+v", pn.Animations)
	}
}

func TestAnimations_rendu_suit_les_reglages(t *testing.T) {
	v := partieAnimee(t)
	v.a.r.Animations = reglages.AnimationsReduites
	v.a.r.Cathodique = true
	v.a.appliquerRendu()
	if r := v.a.e.Rendu(); r.Animations != AnimationsReduites || !r.Cathodique {
		t.Errorf("rendu = %+v", r)
	}
}

func TestFonds_sous_le_joueur_sans_trahir_la_sortie(t *testing.T) {
	v := partieAnimee(t)
	p := v.p
	v.redessiner()
	j := ecranDe(p.Joueur.Position)
	if f := v.a.e.Panneau().Fonds[j.Y-1][j.X-1]; f != (Tuile{Genre: TuileTerrain, Code: TerrainSol}) {
		t.Fatalf("fond sous le joueur = %+v", f)
	}
	// Sur la sortie du niveau 1, sans le Silmaril : du sol, comme la carte.
	p.Joueur.Position = p.Etage().Montee
	v.redessiner()
	j = ecranDe(p.Joueur.Position)
	if f := v.a.e.Panneau().Fonds[j.Y-1][j.X-1]; f.Genre == TuileTerrain && f.Code == TerrainEscalier {
		t.Errorf("la sortie cachée se trahit sous le joueur : %+v", f)
	}
}
