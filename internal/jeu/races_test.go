package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

func heros(t *testing.T, r Race, c Classe) *Partie {
	t.Helper()
	cr := Creation{Nom: "Essai", Standard: true, Race: r, Classe: c}
	if !cr.Valide() {
		t.Fatalf("création %+v refusée", cr)
	}
	p := NouvellePartie(hasard.Nouveau(1), cr)
	p.Ecritures()
	p.Evenements()
	return p
}

func TestCreation_race_et_classe_ensemble(t *testing.T) {
	tests := []struct {
		name string
		c    Creation
		want bool
	}{
		{name: "origine", c: Creation{Standard: true}, want: true},
		{name: "remaster", c: Creation{Standard: true, Race: RaceNain, Classe: ClasseGuerrier}, want: true},
		{name: "race_seule", c: Creation{Standard: true, Race: RaceNain}, want: false},
		{name: "classe_seule", c: Creation{Standard: true, Classe: ClasseMage}, want: false},
		{name: "race_inconnue", c: Creation{Standard: true, Race: 9, Classe: ClasseMage}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.c.Valide(); got != tt.want {
				t.Errorf("Valide = %v, attendu %v", got, tt.want)
			}
		})
	}
}

func TestCaracteristiques_race_et_classe(t *testing.T) {
	tests := []struct {
		name                     string
		r                        Race
		c                        Classe
		force, dex, intel, pvMax int
	}{
		// Standard : Force 16, Dex 14, Int 14, 12 PV.
		{name: "humain_rodeur", r: RaceHumain, c: ClasseRodeur, force: 16, dex: 16, intel: 14, pvMax: 12},
		{name: "nain_guerrier", r: RaceNain, c: ClasseGuerrier, force: 18, dex: 12, intel: 14, pvMax: 15},
		{name: "elfe_mage", r: RaceElfe, c: ClasseMage, force: 14, dex: 16, intel: 18, pvMax: 8},
		{name: "hobbit_voleur", r: RaceHobbit, c: ClasseVoleur, force: 13, dex: 18, intel: 14, pvMax: 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := heros(t, tt.r, tt.c).Joueur
			if j.Force != tt.force || j.ForceMax != tt.force || j.Dex != tt.dex || j.Int != tt.intel ||
				j.PVMax != tt.pvMax || j.PV != tt.pvMax || j.Race != tt.r || j.Classe != tt.c {
				t.Errorf("joueur %+v", j)
			}
		})
	}
}

func TestEquipement_de_depart(t *testing.T) {
	tests := []struct {
		name   string
		c      Classe
		arme   int
		armure bool
		or     int
	}{
		{name: "guerrier", c: ClasseGuerrier, arme: ArmeEpee, armure: true},
		{name: "rodeur", c: ClasseRodeur, arme: ArmeArc},
		{name: "mage", c: ClasseMage, arme: ArmeArc},
		{name: "voleur", c: ClasseVoleur, arme: ArmeDague, or: 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := heros(t, RaceHumain, tt.c)
			eq := p.Equipement()
			if eq.Arme == nil || eq.Arme.Type != tt.arme || p.Joueur.ClasseArme != classeArme(eq.Arme) {
				t.Fatalf("arme en main : %+v", eq.Arme)
			}
			if (eq.Armure != nil) != tt.armure || tt.armure && p.Joueur.CA() == 0 {
				t.Errorf("armure %+v, CA %d", eq.Armure, p.Joueur.CA())
			}
			if p.Joueur.Or != tt.or {
				t.Errorf("or %d, attendu %d", p.Joueur.Or, tt.or)
			}
			for _, o := range p.Sac() {
				if o.Categorie == CatNourriture {
					return // la ration de l'original reste
				}
			}
			t.Error("plus de ration")
		})
	}
	p := heros(t, RaceHumain, ClasseMage)
	var baguette *Objet
	for _, o := range p.Sac() {
		if o.Categorie == CatBaguette {
			baguette = o
		}
	}
	if baguette == nil || baguette.Valeur < 1 || !p.ident.identifie[CatBaguette][baguette.Type] {
		t.Errorf("baguette du mage : %+v", baguette)
	}
	r := heros(t, RaceHumain, ClasseRodeur)
	o := heros(t, 0, 0)
	if fl := r.Sac()[2]; !fl.EstFleche() || fl.Quantite != o.Sac()[2].Quantite+flechesRodeur {
		t.Errorf("flèches du rôdeur : %d (origine %d)", fl.Quantite, o.Sac()[2].Quantite)
	}
	if o.Equipement().Arme != nil {
		t.Error("mode Origine : l'arc reste dans le sac, comme l'original")
	}
}

func TestTalent_elfe_voit_plus_loin(t *testing.T) {
	portee := func(r Race) int {
		p := heros(t, r, ClasseRodeur)
		pos := Position{Y: 12, X: 4}
		for x := 2; x < Largeur; x++ {
			p.Etage().Carte.Poser(Position{Y: 12, X: x}, Sol)
		}
		p.Joueur.Position = pos
		p.decouvrir()
		n := 0
		for x := pos.X + 1; x < Largeur && p.Visible(Position{Y: 12, X: x}); x++ {
			n++
		}
		return n
	}
	if h, e := portee(RaceHumain), portee(RaceElfe); e != h+bonusVueElfe {
		t.Errorf("portée humain %d, elfe %d", h, e)
	}
}

func TestTalent_nain_repere_les_pieges_voisins(t *testing.T) {
	p := heros(t, RaceNain, ClasseGuerrier)
	pos := p.Joueur.Position
	voisin := Position{Y: pos.Y + 1, X: pos.X + 1}
	loin := Position{Y: pos.Y, X: pos.X + 3}
	p.Etage().Carte.Poser(voisin, TrappeCachee)
	p.Etage().Carte.Poser(loin, PiegeCache)
	p.decouvrir()
	if p.Etage().Carte.A(voisin) != Trappe {
		t.Error("la trappe voisine doit se révéler")
	}
	if p.Etage().Carte.A(loin) != PiegeCache {
		t.Error("un piège à trois cases reste caché")
	}
	h := heros(t, RaceHumain, ClasseGuerrier)
	h.Etage().Carte.Poser(Position{Y: h.Joueur.Position.Y + 1, X: h.Joueur.Position.X}, TrappeCachee)
	h.decouvrir()
	if h.Etage().Carte.A(Position{Y: h.Joueur.Position.Y + 1, X: h.Joueur.Position.X}) != TrappeCachee {
		t.Error("un humain ne repère rien")
	}
}

func TestTalent_hobbit_chanceux(t *testing.T) {
	h, o := heros(t, RaceHobbit, ClasseVoleur), heros(t, RaceHumain, ClasseVoleur)
	sauves := 0
	for range 1000 {
		if h.sauveParLaChance() {
			sauves++
		}
		if o.sauveParLaChance() {
			t.Fatal("sans amulette, un humain n'a pas de chance")
		}
	}
	if sauves < 700 || sauves > 900 {
		t.Errorf("hobbit sauvé %d fois sur 1000, attendu près de 800", sauves)
	}
}

func TestTalent_humain_ambitieux(t *testing.T) {
	h, n := heros(t, RaceHumain, ClasseGuerrier), heros(t, RaceNain, ClasseGuerrier)
	for range 20 {
		h.gagnerExperience(1)
		n.gagnerExperience(1)
	}
	if h.Joueur.XP != n.Joueur.XP+3 {
		t.Errorf("XP humain %d, nain %d : +15 %% attendu", h.Joueur.XP, n.Joueur.XP)
	}
}

func TestTalent_guerrier_frappe_plus_fort(t *testing.T) {
	somme := func(c Classe) int {
		p := heros(t, RaceHumain, c)
		p.equipement.Arme, p.Joueur.ClasseArme = nil, 0
		s := 0
		for range 2000 {
			s += p.degatsDuJoueur()
		}
		return s
	}
	if g, v := somme(ClasseGuerrier), somme(ClasseVoleur); g-v < 1500 {
		t.Errorf("dégâts : guerrier %d, voleur %d sur 2000 coups (+1 par coup attendu)", g, v)
	}
}

func TestTalent_mage_economise_ses_charges(t *testing.T) {
	p := heros(t, RaceHumain, ClasseMage)
	b := &Objet{Categorie: CatBaguette, Type: bagComblerTrappes, Quantite: 1, Valeur: 3000, Poids: 2}
	for range 1500 {
		p.utiliserBaguette(b, Droite)
	}
	if usees := 3000 - b.Valeur; usees < 900 || usees > 1100 {
		t.Errorf("%d charges usées sur 1500 sorts, attendu près de 1000", usees)
	}
}

func TestTalent_rodeur_tire_mieux(t *testing.T) {
	touches := func(c Classe) int {
		p := heros(t, RaceHumain, c)
		p.Joueur.Position = Position{Y: 10, X: 40}
		n := 0
		for range 400 {
			m := couloir(p, 20)
			m.PV, m.Niveau = 1000, 5
			p.sac = append(p.sac, &Objet{Categorie: CatArme, Type: 1, Quantite: 1, Poids: 2})
			p.lancer(p.sac[len(p.sac)-1], Droite)
			if m.PV < 1000 {
				n++
			}
		}
		return n
	}
	if r, g := touches(ClasseRodeur), touches(ClasseGuerrier); r <= g+30 {
		t.Errorf("touches : rôdeur %d, guerrier %d sur 400", r, g)
	}
}

func TestTalent_voleur_discret(t *testing.T) {
	approches := func(c Classe) int {
		p := heros(t, RaceHumain, c)
		p.Joueur.Position = Position{Y: 12, X: 10}
		for x := 2; x < Largeur; x++ {
			p.Etage().Carte.Poser(Position{Y: 12, X: x}, Sol)
		}
		n := 0
		for range 500 {
			m := p.creerMonstre(20, 1)
			m.Position = Position{Y: 12, X: 30}
			p.Etage().Monstres = []*Monstre{m}
			p.pasDuMonstre(m)
			if m.Position.X < 30 {
				n++
			}
		}
		return n
	}
	if v, g := approches(ClasseVoleur), approches(ClasseGuerrier); g != 500 || v > 400 {
		t.Errorf("le rat s'approche : du voleur %d fois, du guerrier %d fois sur 500", v, g)
	}
}
