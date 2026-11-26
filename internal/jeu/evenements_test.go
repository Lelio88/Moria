package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

// genres : les types des événements, dans l'ordre.
func genres(ev []Evenement) []TypeEvenement {
	var out []TypeEvenement
	for _, e := range ev {
		out = append(out, e.Type)
	}
	return out
}

func trouver(ev []Evenement, t TypeEvenement) (Evenement, bool) {
	for _, e := range ev {
		if e.Type == t {
			return e, true
		}
	}
	return Evenement{}, false
}

func TestEvenements_pas_du_joueur(t *testing.T) {
	p := nouvelle(t, 3)
	p.Evenements()
	depart := p.Joueur.Position
	d, q := voisinOuvert(t, p)
	p.Appliquer(Deplacer(d))
	e, ok := trouver(p.Evenements(), EvPas)
	if !ok || e.De != depart || e.Vers != q || e.Monstre || e.Niveau != 1 {
		t.Fatalf("pas du joueur = %+v (trouvé %v)", e, ok)
	}
	if len(p.Evenements()) != 0 {
		t.Error("Evenements vide la liste")
	}
}

func TestEvenements_coup_porte_et_monstre_tue(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.Position = Position{Y: 10, X: 41}
	m.PV, m.Niveau, m.Defense = 1, -1000, 0 // touché et tué à coup sûr
	p.Evenements()
	p.Appliquer(Deplacer(Droite))
	ev := p.Evenements()
	coup, ok := trouver(ev, EvCoup)
	if !ok || coup.Vers != m.Position || coup.Valeur < 1 || !coup.Monstre {
		t.Fatalf("coup = %+v dans %v", coup, genres(ev))
	}
	mort, ok := trouver(ev, EvMort)
	if !ok || mort.Vers != m.Position || mort.Apparence != 20 {
		t.Errorf("mort = %+v dans %v", mort, genres(ev))
	}
	if _, ok := trouver(ev, EvPas); ok {
		t.Error("attaquer n'est pas un pas")
	}
}

func TestEvenements_coup_rate(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.Position = Position{Y: 10, X: 41}
	m.Niveau, m.Defense = 1000, 0 // jamais touché
	p.Evenements()
	p.attaquer(m)
	if e, ok := trouver(p.Evenements(), EvRate); !ok || e.Vers != m.Position {
		t.Fatalf("coup raté = %+v", e)
	}
}

func TestEvenements_monstre_frappe_et_rate(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.Position = Position{Y: 10, X: 41}
	m.DeAttaque, m.Niveau, m.NbDes, m.Faces = 1, 1000, 1, 1 // touche à coup sûr, 1 PV
	p.Joueur.PV = 50
	p.Evenements()
	p.attaqueDuMonstre(m)
	e, ok := trouver(p.Evenements(), EvTouche)
	if !ok || e.De != m.Position || e.Valeur != 50-p.Joueur.PV || e.Valeur < 1 {
		t.Fatalf("joueur touché = %+v (PV %d)", e, p.Joueur.PV)
	}
	m.Niveau = -1000
	p.attaqueDuMonstre(m)
	if e, ok := trouver(p.Evenements(), EvEsquive); !ok || e.De != m.Position {
		t.Fatalf("monstre qui rate = %+v", e)
	}
}

func TestEvenements_projectile(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.PV, m.Niveau = 1, -1000
	fleches := p.Sac()[2]
	p.Evenements()
	p.lancer(fleches, Droite)
	ev := p.Evenements()
	e, ok := trouver(ev, EvProjectile)
	if !ok || e.De != p.Joueur.Position || e.Vers != m.Position || e.Valeur != int(CatArme) {
		t.Fatalf("projectile = %+v dans %v", e, genres(ev))
	}
	b := &Objet{Categorie: CatBaguette, Type: bagCombat, Quantite: 1, Valeur: 3, Poids: 2}
	m2 := couloir(p, 20)
	p.Evenements()
	p.utiliserBaguette(b, Droite)
	if e, ok := trouver(p.Evenements(), EvProjectile); !ok || e.Vers != m2.Position || e.Valeur != ProjectileSort {
		t.Fatalf("sort = %+v", e)
	}
}

func TestEvenements_or_ramasse(t *testing.T) {
	p := nouvelle(t, 1)
	pos := p.Joueur.Position
	o := &Objet{Categorie: CatOr, Quantite: 1, Valeur: 42, Position: pos}
	p.Etage().Objets = append(p.Etage().Objets, o)
	p.Evenements()
	p.ramasser()
	if e, ok := trouver(p.Evenements(), EvOr); !ok || e.Vers != pos || e.Valeur != 42 {
		t.Fatalf("or = %+v", e)
	}
}

// Relever les événements ne change rien à la partie : même graine, mêmes commandes, même
// état, qu'on les lise ou non.
func TestEvenements_sans_effet_sur_la_partie(t *testing.T) {
	jouer := func(lire bool) *Partie {
		de := hasard.Nouveau(99)
		p := NouvellePartie(hasard.Nouveau(5), Creation{Nom: "Robot", Standard: true})
		p.Joueur.PV, p.Joueur.PVMax = 100_000, 100_000
		for range 400 {
			c := Commande{Type: CmdDeplacer, Direction: Direction(de.Intn(4) + 1)}
			if p.Question() != AucuneQuestion {
				c = Commande{Type: CmdRepondre}
			}
			p.Appliquer(c)
			p.Ecritures()
			if lire {
				p.Evenements()
			}
		}
		return p
	}
	a, b := jouer(true), jouer(false)
	if a.Joueur.Position != b.Joueur.Position || a.Joueur.PV != b.Joueur.PV || a.Courant != b.Courant ||
		a.g.Intn(1_000_000) != b.g.Intn(1_000_000) {
		t.Fatal("lire les événements a changé la partie")
	}
}

// Chaque objet utilisé ou équipé est relevé, avec sa catégorie et son type : l'affichage
// en tire le bruit (une épée qu'on dégaine, une cotte de mailles, une potion).
func TestEvenements_objet_utilise(t *testing.T) {
	tests := []struct {
		name  string
		objet *Objet
		agir  func(p *Partie, o *Objet)
	}{
		{name: "arme_brandie", objet: &Objet{Categorie: CatArme, Type: ArmeArc, Quantite: 1},
			agir: func(p *Partie, o *Objet) { p.equiper(o) }},
		{name: "heaume_revetu", objet: &Objet{Categorie: CatArmure, Type: ArmureHeaume, Quantite: 1},
			agir: func(p *Partie, o *Objet) { p.equiper(o) }},
		{name: "anneau_enfile", objet: &Objet{Categorie: CatAnneau, Type: 1, Quantite: 1},
			agir: func(p *Partie, o *Objet) { p.enfiler(o) }},
		{name: "potion_bue", objet: &Objet{Categorie: CatPotion, Type: 1, Quantite: 1},
			agir: func(p *Partie, o *Objet) { p.boire(o) }},
		{name: "parchemin_lu", objet: &Objet{Categorie: CatParchemin, Type: 1, Quantite: 1},
			agir: func(p *Partie, o *Objet) { p.lire(o) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 1)
			p.Joueur.Force = 10
			p.sac = append(p.sac, tt.objet)
			p.Evenements()
			tt.agir(p, tt.objet)
			e, ok := trouver(p.Evenements(), EvObjet)
			if !ok || e.Valeur != int(tt.objet.Categorie) || e.TypeObjet != tt.objet.Type {
				t.Fatalf("objet = %+v (trouvé %v)", e, ok)
			}
		})
	}
}

func TestEvenements_ration_mangee_et_refus_muet(t *testing.T) {
	p := nouvelle(t, 1)
	p.Evenements()
	p.manger()
	if e, ok := trouver(p.Evenements(), EvObjet); !ok || e.Valeur != int(CatNourriture) {
		t.Fatalf("ration = %+v", e)
	}
	arme := p.equipement.Arme
	if arme == nil {
		t.Skip("pas d'arme en main au départ")
	}
	p.Evenements()
	p.equiper(arme) // déjà en main : refusé, rien ne s'entend
	if _, ok := trouver(p.Evenements(), EvObjet); ok {
		t.Error("un refus ne fait pas de bruit")
	}
}

func TestEvenements_souffle_du_dragon(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	p.Joueur.PV, p.Joueur.Cape = 1000, -1000 // le souffle part à coup sûr
	m := couloir(p, 6)
	m.Position = Position{Y: 10, X: 41}
	m.NbDes, m.Faces = 1, 1
	p.Evenements()
	p.souffle(m)
	ev := p.Evenements()
	e, ok := trouver(ev, EvSouffle)
	if !ok || e.De != m.Position || e.Valeur < 1 {
		t.Fatalf("souffle = %+v dans %v", e, genres(ev))
	}
	if _, ok := trouver(ev, EvTouche); ok {
		t.Error("le souffle n'est pas un coup de griffe")
	}
}
