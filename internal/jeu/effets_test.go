package jeu

import "testing"

func potion(t int) *Objet { return &Objet{Categorie: CatPotion, Type: t, Quantite: 1, Poids: 1} }

func parchemin(t int) *Objet { return &Objet{Categorie: CatParchemin, Type: t, Quantite: 1, Poids: 1} }

func TestBoire_effets(t *testing.T) {
	tests := []struct {
		name  string
		type_ int
		avant func(*Partie)
		apres func(*Partie) bool
	}{
		{name: "guerison_pleine_sante", type_: potGuerison, apres: func(p *Partie) bool { return p.Joueur.PVMax > 12 && p.Joueur.PV == p.Joueur.PVMax }},
		{name: "force", type_: potForce, avant: func(p *Partie) { p.Joueur.Force = 10 }, apres: func(p *Partie) bool { return p.Joueur.Force == 16 }},
		{name: "confusion", type_: potConfusion, apres: func(p *Partie) bool { return p.Joueur.A(EffetConfus) && p.Identifie(CatPotion, potConfusion) }},
		{name: "paralysante", type_: potParalysante, apres: func(p *Partie) bool { return p.Joueur.Paralyse() || p.Joueur.Nourriture < 990 }},
		{name: "nourrissante", type_: potNourrissante, apres: func(p *Partie) bool { return p.Joueur.Nourriture >= 1499 }},
		{name: "dexterite", type_: potDexterite, apres: func(p *Partie) bool { return p.Joueur.Dex == 15 }},
		{name: "experience", type_: potExperience, apres: func(p *Partie) bool { return p.Joueur.NiveauXP == 2 && p.Joueur.XP >= 10 && p.Joueur.XP < 20 }},
		{name: "desalterante_assoiffe", type_: potDesalterante, avant: func(p *Partie) { p.Joueur.compteurs[EffetSoif] = 100 },
			apres: func(p *Partie) bool { return p.Joueur.Soif() > 600 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 1)
			if tt.avant != nil {
				tt.avant(p)
			}
			o := potion(tt.type_)
			p.ranger(o)
			p.Appliquer(Commande{Type: CmdBoire})
			repondre(p, lettreDe(p, o))
			if !tt.apres(p) {
				t.Fatalf("effet absent : %+v", p.Joueur)
			}
			if p.contient(o) {
				t.Fatal("la potion est bue")
			}
		})
	}
}

// TestDesalterante_messages vérifie la correction de regles/02 B9.
func TestDesalterante_messages(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.compteurs[EffetSoif] = 100
	p.boire(potion(potDesalterante))
	if !contientMessage(p.Ecritures(), msgAhh) {
		t.Fatal("assoiffé : « Ahh! Ça fait vraiment du bien! »")
	}
}

func TestBoire_proposer_un_nom(t *testing.T) {
	p := nouvelle(t, 1)
	o := potion(potForce)
	p.ranger(o)
	p.Appliquer(Commande{Type: CmdBoire})
	repondre(p, lettreDe(p, o))
	if p.Question() != QuestionNom {
		t.Fatal("un type inconnu se nomme après usage")
	}
	p.Appliquer(Commande{Type: CmdRepondre, Texte: "muscle"})
	if p.Renomme(CatPotion, potForce) != "muscle" || p.Joueur.Nourriture != 999 {
		t.Fatalf("nom %q, nourriture %d", p.Renomme(CatPotion, potForce), p.Joueur.Nourriture)
	}
}

func lireReussi(p *Partie, t int) {
	p.Joueur.Int = 100 // lecture toujours réussie
	o := parchemin(t)
	p.ranger(o)
	p.lire(o)
}

func TestLire_effets(t *testing.T) {
	tests := []struct {
		name  string
		type_ int
		avant func(*Partie)
		apres func(*Partie) bool
	}{
		{name: "topographique", type_: parTopographique, apres: func(p *Partie) bool { return p.Etage().Cartographie }},
		{name: "protection", type_: parProtection, apres: func(p *Partie) bool { return p.Joueur.A(EffetProtege) }},
		{name: "intelligence", type_: parIntelligence, apres: func(p *Partie) bool { return p.Joueur.Int == 101 }},
		{name: "enchanter_arme", type_: parEnchanterArme, avant: func(p *Partie) { p.equipement.Arme = p.sac[1] },
			apres: func(p *Partie) bool { return p.sac[1].Valeur == 1 && p.Joueur.ClasseArme == 2 }},
		{name: "detecter_or", type_: parDetecterOr, apres: func(p *Partie) bool {
			for _, o := range p.Etage().Objets {
				if o.Categorie == CatOr && !o.Detecte {
					return false
				}
			}
			return true
		}},
		{name: "identification", type_: parIdentification, avant: func(p *Partie) { p.Joueur.Or = 1000 },
			apres: func(p *Partie) bool { return p.Question() == QuestionObjet && p.Joueur.Or == 900 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 1)
			if tt.avant != nil {
				tt.avant(p)
			}
			lireReussi(p, tt.type_)
			if !tt.apres(p) {
				t.Fatal("effet absent")
			}
		})
	}
}

func TestLire_rate_si_trop_bete(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Int = -100
	o := parchemin(parIntelligence)
	p.ranger(o)
	p.lire(o)
	if !contientMessage(p.Ecritures(), msgCharabia) || p.contient(o) || p.Joueur.Int != -100 {
		t.Fatal("lecture ratée : charabia, parchemin perdu, aucun effet")
	}
}

// TestDemolition_ne_perce_pas_le_cadre vérifie la correction de regles/01 B4.
func TestDemolition_ne_perce_pas_le_cadre(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 2, X: 2}
	lireReussi(p, parDemolition)
	c := &p.Etage().Carte
	if c.A(Position{Y: 1, X: 2}) != MurHorizontal || c.A(Position{Y: 2, X: 1}) != MurVertical {
		t.Fatal("le cadre a été ouvert")
	}
	if c.A(Position{Y: 3, X: 2}).EstMur() || c.A(Position{Y: 2, X: 3}).EstMur() {
		t.Fatal("les murs intérieurs voisins tombent")
	}
}
