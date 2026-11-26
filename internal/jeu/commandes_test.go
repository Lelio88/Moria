package jeu

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/langue"
)

func rendre(t *testing.T, p *Partie, e []Ecriture) string {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, w := range e {
		switch w.Type {
		case EcrTexte:
			b.WriteString(cat.Texte(w.Cle))
		case EcrNombre:
			fmt.Fprint(&b, w.Nombre)
		case EcrBrut:
			b.WriteString(w.Brut)
		case EcrLettre:
			b.WriteRune(LettreDuSac(w.Nombre))
		case EcrTitre:
			b.WriteString("<titre>")
		}
	}
	return b.String()
}

func TestDesignation_formats_d_origine(t *testing.T) {
	p := nouvelle(t, 1)
	p.ident.couleur[3] = 1 // rouge
	p.ident.matiere[7] = 1 // d'or
	p.ident.bois[12] = 1   // de chêne
	tests := []struct {
		name  string
		o     *Objet
		avant func()
		want  string
	}{
		{name: "ration", o: &Objet{Categorie: CatNourriture, Quantite: 1}, want: " une ration alimentaire"},
		{name: "rations", o: &Objet{Categorie: CatNourriture, Quantite: 3}, want: " 3 rations alimentaires"},
		{name: "potions_inconnues", o: &Objet{Categorie: CatPotion, Type: 3, Quantite: 3}, want: " 3 potions rouges"},
		{name: "potion_identifiee", o: &Objet{Categorie: CatPotion, Type: 3, Quantite: 1},
			avant: func() { p.ident.identifie[CatPotion][3] = true }, want: " une potion de constitution (rouge)"},
		{name: "parchemin_inconnu", o: &Objet{Categorie: CatParchemin, Type: 1, Quantite: 1}, want: " un parchemin intitulé <titre>"},
		{name: "anneau_inconnu", o: &Objet{Categorie: CatAnneau, Type: 7, Quantite: 1}, want: " un anneau d'or"},
		{name: "baguette_connue", o: &Objet{Categorie: CatBaguette, Type: 12, Quantite: 1, Valeur: 5, Connu: true},
			avant: func() { p.ident.identifie[CatBaguette][12] = true }, want: " une baguette de combat (5 charges) (de chêne)"},
		{name: "fleches", o: &Objet{Categorie: CatArme, Type: ArmeFleche, Quantite: 15, Connu: true}, want: " 15 fleches +0"},
		{name: "arme_maudite", o: &Objet{Categorie: CatArme, Type: 7, Quantite: 1, Valeur: -1, Connu: true}, want: " une épée -1"},
		{name: "gantelets_inconnus", o: &Objet{Categorie: CatArmure, Type: 9, Quantite: 1}, want: " des gantelets"},
		{name: "amulette_inconnue", o: &Objet{Categorie: CatAmulette, Type: 1, Lot: 1, Quantite: 1, Malefice: true}, want: " un rubis"},
		{name: "amulette_connue", o: &Objet{Categorie: CatAmulette, Type: 1, Lot: 1, Quantite: 1, Prix: 340, Connu: true}, want: " un rubis de chance  (340 po)"},
		{name: "or", o: &Objet{Categorie: CatOr, Valeur: 125}, want: " 125 pièces d'or"},
		{name: "silmaril", o: &Objet{Categorie: CatAmulette, Type: 0, Quantite: 1}, want: " Un Silmaril"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.avant != nil {
				tt.avant()
			}
			if got := rendre(t, p, p.Designation(tt.o)); got != tt.want {
				t.Errorf("désignation %q, want %q", got, tt.want)
			}
		})
	}
}

func repondre(p *Partie, l rune) { p.Appliquer(Commande{Type: CmdRepondre, Lettre: l}) }

func TestBrandir_l_arc(t *testing.T) {
	p := nouvelle(t, 1)
	p.Appliquer(Commande{Type: CmdBrandir})
	if p.Question() != QuestionObjet || p.Joueur.Nourriture != 1000 {
		t.Fatal("la lettre doit être demandée avant que le tour ne passe")
	}
	repondre(p, 'b')
	if p.Equipement().Arme != p.Sac()[1] || p.Joueur.ClasseArme != 1 || p.Joueur.Nourriture != 999 {
		t.Fatalf("arc non brandi : classe %d, nourriture %d", p.Joueur.ClasseArme, p.Joueur.Nourriture)
	}
	if got := rendre(t, p, p.Ecritures()); !strings.Contains(got, "Vous avez maintenant un arc +0 en main.") {
		t.Fatalf("message %q", got)
	}
}

func TestSelection_lettre_invalide_ou_annulee(t *testing.T) {
	p := nouvelle(t, 1)
	p.Appliquer(Commande{Type: CmdBrandir})
	repondre(p, '0')
	if !contientMessage(p.Ecritures(), msgPasDeCeNom) || p.Question() != AucuneQuestion {
		t.Fatal("un chiffre ne désigne pas d'objet (regles/06 O7)")
	}
	p.Appliquer(Commande{Type: CmdBrandir})
	repondre(p, 0)
	if p.Equipement().Arme != nil || p.Question() != AucuneQuestion {
		t.Fatal("Échap annule (regles/03 B13)")
	}
}

func TestManger(t *testing.T) {
	p := nouvelle(t, 1)
	p.Appliquer(Commande{Type: CmdManger})
	if p.compte(CatNourriture) != 0 {
		t.Fatal("la ration est consommée")
	}
	if n := p.Joueur.Nourriture; (n < 1799 || n > 2099) && p.Joueur.Force != 15 {
		t.Fatalf("nourriture %d, force %d", n, p.Joueur.Force)
	}
	p.Appliquer(Commande{Type: CmdManger})
	if !contientMessage(p.Ecritures(), msgRienAManger) {
		t.Fatal("plus rien à manger")
	}
}

func TestLaisser_puis_case_occupee(t *testing.T) {
	p := nouvelle(t, 1)
	p.Appliquer(Commande{Type: CmdLaisser})
	repondre(p, 'a')
	if len(p.Sac()) != 2 || p.ObjetEn(p.Joueur.Position) == nil {
		t.Fatal("la ration est posée")
	}
	p.Appliquer(Commande{Type: CmdLaisser})
	if !contientMessage(p.Ecritures(), msgCaseOccupee) || p.Question() != AucuneQuestion {
		t.Fatal("case déjà occupée")
	}
}

func TestRevetir_et_enlever(t *testing.T) {
	p := nouvelle(t, 1)
	armure := &Objet{Categorie: CatArmure, Type: 3, Quantite: 1, Valeur: 1, Poids: 5}
	heaume := &Objet{Categorie: CatArmure, Type: ArmureHeaume, Quantite: 1, Valeur: 3, Poids: 2}
	p.ranger(armure)
	p.ranger(heaume)
	for _, o := range []*Objet{armure, heaume} {
		p.Appliquer(Commande{Type: CmdRevetir})
		repondre(p, lettreDe(p, o))
	}
	if p.Joueur.CA() != 4+2 || !armure.Connu {
		t.Fatalf("CA %d, attendu 6 (cotte +1 = 4, heaume +3 = 2)", p.Joueur.CA())
	}
	p.Appliquer(Commande{Type: CmdEnlever})
	if p.Question() != QuestionPiece {
		t.Fatal("deux pièces portées : la pièce est demandée")
	}
	repondre(p, 'h')
	if p.Equipement().Heaume != nil || p.Joueur.CA() != 4 {
		t.Fatalf("heaume non retiré : CA %d", p.Joueur.CA())
	}
}

func lettreDe(p *Partie, o *Objet) rune {
	for i, x := range p.Sac() {
		if x == o {
			return LettreDuSac(i + 1)
		}
	}
	return 0
}

func TestEnfiler_et_oter_un_anneau(t *testing.T) {
	p := nouvelle(t, 1)
	a := &Objet{Categorie: CatAnneau, Type: 7, Quantite: 1, Valeur: 1, Poids: 1}
	p.ranger(a)
	p.Appliquer(Commande{Type: CmdEnfiler})
	repondre(p, lettreDe(p, a))
	if p.Equipement().Anneaux[1] != a {
		t.Fatal("anneau non enfilé au doigt 1")
	}
	a.Malefice = true
	p.Appliquer(Commande{Type: CmdOterAnneau})
	repondre(p, '1')
	if p.Equipement().Anneaux[1] != a || !contientMessage(p.Ecritures(), msgAnneauMaudit) {
		t.Fatal("un anneau maudit ne s'ôte pas")
	}
	a.Malefice = false
	p.Appliquer(Commande{Type: CmdOterAnneau})
	repondre(p, '1')
	if p.Equipement().Anneaux[1] != nil {
		t.Fatal("anneau non ôté")
	}
}

// TestTrop_charge_refuse_le_pas vérifie la correction de regles/06 O8.
func TestTrop_charge_refuse_le_pas(t *testing.T) {
	p := nouvelle(t, 1)
	p.ranger(&Objet{Categorie: CatArmure, Type: 6, Quantite: 1, Poids: 40})
	pos := p.Joueur.Position
	d, _ := voisinOuvert(t, p)
	p.Appliquer(Deplacer(d))
	if p.Joueur.Position != pos || p.Question() != QuestionAbandonForce {
		t.Fatal("trop chargé : on reste sur place et on doit abandonner")
	}
	repondre(p, 'b')
	if p.Question() != AucuneQuestion || p.Charge() > p.Capacite() {
		t.Fatalf("abandon forcé : charge %d / %d", p.Charge(), p.Capacite())
	}
}

func TestLettre_du_sac_dite_clairement(t *testing.T) {
	p := nouvelle(t, 1)
	p.lettre(2)
	if got := rendre(t, p, p.Ecritures()); got != " (sac : b)" {
		t.Errorf("lettre = %q", got)
	}
}
