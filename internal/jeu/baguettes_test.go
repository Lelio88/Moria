package jeu

import "testing"

// couloir ouvre trois cases à droite du joueur et y place un monstre au bout.
func couloir(p *Partie, espece int) *Monstre {
	pos := p.Joueur.Position
	for k := 1; k <= 3; k++ {
		p.Etage().Carte.Poser(Position{Y: pos.Y, X: pos.X + k}, Sol)
	}
	m := p.creerMonstre(espece, 1)
	m.Position = Position{Y: pos.Y, X: pos.X + 3}
	p.Etage().Monstres = []*Monstre{m}
	p.Etage().Objets = nil
	return m
}

func TestBaguette_de_combat(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.PV = 1
	b := &Objet{Categorie: CatBaguette, Type: bagCombat, Quantite: 1, Valeur: 3, Poids: 2}
	p.ranger(b)
	p.Appliquer(Commande{Type: CmdBaguette})
	repondre(p, lettreDe(p, b))
	if p.Question() != QuestionDirection {
		t.Fatal("la direction est demandée")
	}
	p.Appliquer(Commande{Type: CmdRepondre, Direction: Droite})
	if p.vivant(m) || b.Valeur != 2 || p.Joueur.Nourriture != 999 {
		t.Fatalf("baguette de combat : vivant %v, charges %d", p.vivant(m), b.Valeur)
	}
	b.Valeur = 0
	p.utiliserBaguette(b, Droite)
	if !contientMessage(p.Ecritures(), msgRienDInteress) {
		t.Fatal("sans charge, il ne se passe rien")
	}
}

func TestLancer_une_fleche(t *testing.T) {
	p := nouvelle(t, 1)
	p.Joueur.Position = Position{Y: 10, X: 40}
	m := couloir(p, 20)
	m.PV, m.Niveau = 1, -1000 // touché à coup sûr
	fleches := p.Sac()[2]
	avant := fleches.Quantite
	p.equipement.Arme = p.Sac()[1]
	p.lancer(fleches, Droite)
	if p.vivant(m) || fleches.Quantite != avant-1 {
		t.Fatalf("flèche : rat vivant %v, %d flèches (avant %d)", p.vivant(m), fleches.Quantite, avant)
	}
}

func TestLancer_contre_un_mur(t *testing.T) {
	p := nouvelle(t, 1)
	pos := p.Joueur.Position
	p.Etage().Carte.Poser(Position{Y: pos.Y, X: pos.X + 1}, MurVertical)
	p.lancer(p.Sac()[0], Droite)
	if !contientMessage(p.Ecritures(), msgRienLancer) || len(p.Sac()) != 3 {
		t.Fatal("rien ne part contre un mur collé")
	}
}

func TestRenommer(t *testing.T) {
	p := nouvelle(t, 1)
	o := potion(potForce)
	p.ranger(o)
	p.Appliquer(Commande{Type: CmdRenommer})
	repondre(p, lettreDe(p, o))
	p.Appliquer(Commande{Type: CmdRepondre, Texte: "rouge"})
	if p.Renomme(CatPotion, potForce) != "rouge" || p.Joueur.Nourriture != 1000 {
		t.Fatal("renommer ne coûte pas de tour et range le nom")
	}
	p.Appliquer(Commande{Type: CmdRenommer})
	repondre(p, 'a')
	if !contientMessage(p.Ecritures(), msgPasRenommer) {
		t.Fatal("la nourriture ne se renomme pas")
	}
}

func TestAnneau_unique_asservit(t *testing.T) {
	p := nouvelle(t, 1)
	a := &Objet{Categorie: CatAnneau, Type: AnneauUnique, Quantite: 1, Valeur: 1}
	p.sac = append(p.sac, a)
	p.equipement.Anneaux[1] = a
	p.Appliquer(Commande{Type: CmdAttendre})
	if fin, _ := p.Terminee(); fin.Cause != CauseAnneau {
		t.Fatalf("fin %+v", fin)
	}
}

// TestCoupe_doigt vérifie la correction de regles/03 B2.
func TestCoupe_doigt(t *testing.T) {
	p := nouvelle(t, 1)
	autre := &Objet{Categorie: CatAnneau, Type: 7, Quantite: 1}
	coupe := &Objet{Categorie: CatAnneau, Type: anneauCoupeDoigt, Quantite: 1}
	p.sac = append(p.sac, autre, coupe)
	p.equipement.Anneaux[1], p.equipement.Anneaux[3] = coupe, autre
	p.apresEnfilage(coupe)
	eq := p.equipement
	if p.Joueur.Doigts != 3 || p.Joueur.Dex != 12 || eq.Anneaux[2] != autre || eq.Anneaux[1] != nil || eq.Anneaux[4] != nil {
		t.Fatalf("doigts %d, anneaux %v", p.Joueur.Doigts, eq.Anneaux)
	}
}

func TestAnneau_de_regeneration(t *testing.T) {
	p := nouvelle(t, 1)
	a := &Objet{Categorie: CatAnneau, Type: anneauRegeneration, Quantite: 1, Valeur: 30}
	p.sac = append(p.sac, a)
	p.equipement.Anneaux[1] = a
	p.Joueur.PV = 1
	for k := 0; k < 20; k++ {
		p.regenerationAnneaux()
	}
	if p.Joueur.PV <= 1 {
		t.Fatal("l'anneau de régénération rend des PV")
	}
}
