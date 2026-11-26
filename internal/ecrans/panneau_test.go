package ecrans

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
)

// vueDeTest monte une partie de graine fixe dont la console rejoue k.
func vueDeTest(t *testing.T, k []Touche) (*vuePartie, *consoleDeTest) {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	a := NouvelleApplication(c, cat, filepath.Join(t.TempDir(), "scores.json"), func() uint32 { return 42 })
	a.AvecRegles(reglages.ReglesOrigine) // une création sans race : l'Origine 1986
	p := jeu.NouvellePartie(hasard.Nouveau(42), jeu.Creation{Nom: "Aragorn", Standard: true})
	return &vuePartie{a: a, p: p, de: hasard.Nouveau(7)}, c
}

func TestPanneau_sac_et_equipement_tels_que_l_inventaire(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.jouer(jeu.Commande{Type: jeu.CmdBrandir})
	v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: 'b'}) // l'arc
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn == nil {
		t.Fatal("pas de panneau pendant la partie")
	}
	sac := v.p.Sac()
	if len(pn.Sac) != len(sac) {
		t.Fatalf("sac : %d lignes, attendu %d", len(pn.Sac), len(sac))
	}
	for i, o := range sac {
		l := pn.Sac[i]
		if l.Lettre != jeu.LettreDuSac(i+1) || l.Texte != v.designation(o) || l.Categorie != int(o.Categorie) {
			t.Errorf("ligne %d = %+v", i, l)
		}
	}
	if !pn.Sac[1].Porte || pn.Sac[0].Porte {
		t.Errorf("seul l'arc est porté : %+v", pn.Sac)
	}
	arme := pn.Equipement[0]
	if arme.Emplacement != "Arme" || arme.Lettre != 'b' || arme.Texte != v.designation(sac[1]) {
		t.Errorf("arme = %+v", arme)
	}
	if armure := pn.Equipement[1]; armure.Lettre != 0 || armure.Texte != "-" {
		t.Errorf("armure non portée = %+v", armure)
	}
	if got := len(pn.Equipement); got != 5+v.p.Joueur.Doigts {
		t.Errorf("%d emplacements, attendu 5 pièces et %d doigts", got, v.p.Joueur.Doigts)
	}
	if pn.PV != v.p.Joueur.PV || pn.PVMax != v.p.Joueur.PVMax {
		t.Errorf("PV = %d/%d", pn.PV, pn.PVMax)
	}
}

func TestPanneau_journal_garde_les_messages_effaces(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.ajouter("Bonjour.")
	v.effacerMessage()
	v.effacerMessage() // une ligne déjà vide n'entre pas au journal
	v.ajouter("Suite.")
	v.redessiner()
	got := v.a.e.Panneau().Journal
	if want := []string{"Bonjour.", "Suite."}; !slices.Equal(got, want) {
		t.Fatalf("journal = %q, attendu %q", got, want)
	}
	for range maxJournal + 10 {
		v.ajouter("x")
		v.effacerMessage()
	}
	v.redessiner()
	if n := len(v.a.e.Panneau().Journal); n != maxJournal {
		t.Errorf("journal de %d entrées, attendu %d au plus", n, maxJournal)
	}
}

func TestPanneau_journal_sans_le_prefixe_faim(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.p.Joueur.Nourriture = 50
	v.effacerMessage()
	v.ajouter("Miam.")
	v.effacerMessage()
	v.redessiner()
	pn := v.a.e.Panneau()
	if want := []string{"Miam."}; !slices.Equal(pn.Journal, want) {
		t.Errorf("journal = %q, attendu %q", pn.Journal, want)
	}
	if !pn.Faim || pn.Soif {
		t.Errorf("faim %v, soif %v", pn.Faim, pn.Soif)
	}
}

func TestPanneau_efface_avec_l_ecran(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.redessiner()
	v.a.e.ClrScr()
	if v.a.e.Panneau() != nil {
		t.Error("un écran effacé (inventaire, fiche, aide) n'a pas de panneau")
	}
}

func TestPanneau_details_seulement_avec_le_reglage(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.redessiner()
	pn := v.a.e.Panneau()
	if pn.Detail != nil || pn.Noms.Monstres[19] != "" {
		t.Fatal("sans le réglage, ni jauges, ni effets, ni noms de monstres")
	}
	if pn.Noms.Terrains[TerrainMur] != "mur" || pn.Noms.Objets[jeu.CatPotion] != "une potion" {
		t.Errorf("noms des cases : %+v", pn.Noms)
	}
	v.a.r.Details = true
	v.redessiner()
	pn = v.a.e.Panneau()
	if pn.Detail == nil {
		t.Fatal("pas de détails avec le réglage")
	}
	d := pn.Detail
	if d.Nourriture != v.p.Joueur.Nourriture || d.NourritureMax != jeu.NourritureDepart ||
		d.Eau != v.p.Joueur.Soif() || d.EauMax != jeu.SoifDepart {
		t.Errorf("jauges = %+v", d)
	}
	if pn.Noms.Monstres[19] != "Orc" {
		t.Errorf("nom du monstre 19 = %q", pn.Noms.Monstres[19])
	}
}

func TestPanneau_monstres_en_vue_et_effets(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	v.a.r.Details = true
	p := v.p
	j := p.Joueur.Position
	for _, m := range p.Monstres() {
		m.Position = jeu.Position{} // hors de vue
	}
	// Un Orc en vue, seul monstre du niveau.
	q := voisinVisible(t, p, j)
	orc := &jeu.Monstre{Espece: 19, Apparence: 19, Symbole: 'O', SymboleVu: 'O', Position: q}
	p.Etage().Monstres = append(p.Etage().Monstres, orc)
	v.redessiner()
	d := v.a.e.Panneau().Detail
	if want := []string{"Orc"}; !slices.Equal(d.Monstres, want) {
		t.Errorf("en vue = %q, attendu %q", d.Monstres, want)
	}
	if len(d.Effets) != 0 {
		t.Errorf("effets au départ = %q (la soif ne compte pas)", d.Effets)
	}
}

// voisinVisible : une case voisine du joueur que le joueur voit et où un monstre peut se tenir.
func voisinVisible(t *testing.T, p *jeu.Partie, j jeu.Position) jeu.Position {
	t.Helper()
	for _, d := range []jeu.Position{{Y: 0, X: 1}, {Y: 0, X: -1}, {Y: 1, X: 0}, {Y: -1, X: 0}} {
		q := jeu.Position{Y: j.Y + d.Y, X: j.X + d.X}
		if c := p.Etage().Carte.A(q); p.Visible(q) && !c.EstMur() && !c.EstCoin() {
			return q
		}
	}
	t.Fatal("aucune case voisine visible")
	return j
}

// etatApres joue k dans une partie de graine fixe : même graine, deux chemins (clavier ou
// souris), même partie attendue.
func etatApres(t *testing.T, k []Touche) (*vuePartie, string) {
	t.Helper()
	v, c := vueDeTest(t, k)
	v.boucle()
	return v, c.ecrans[len(c.ecrans)-1]
}

func TestClic_menu_equivaut_aux_touches(t *testing.T) {
	brandir := 0 // rang de « brandir » dans le menu de l'arc
	tests := []struct {
		name    string
		clavier []Touche
		souris  []Touche
	}{
		{name: "brandir_l_arc", clavier: touches("Bb"),
			souris: []Touche{{Speciale: ClicObjet, Car: 'b'}, {Speciale: ClicMenu, Rang: brandir}}},
		{name: "chiffre_du_menu", clavier: touches("Bb"),
			souris: []Touche{{Speciale: ClicObjet, Car: 'b'}, {Car: '1'}}},
		{name: "manger_la_ration", clavier: touches("m"),
			souris: []Touche{{Speciale: ClicObjet, Car: 'a'}, {Speciale: ClicMenu, Rang: 0}}},
		{name: "clic_repond_a_la_question", clavier: touches("Bb"),
			souris: []Touche{{Car: 'B'}, {Speciale: ClicObjet, Car: 'b'}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vc, ec := etatApres(t, tt.clavier)
			vs, es := etatApres(t, tt.souris)
			if ec != es {
				t.Errorf("écrans différents :\n%s\n---\n%s", ec, es)
			}
			if vc.p.Equipement().Arme != nil != (vs.p.Equipement().Arme != nil) ||
				vc.p.Joueur.Nourriture != vs.p.Joueur.Nourriture {
				t.Error("parties différentes")
			}
		})
	}
}

func TestClic_menu_selon_l_objet(t *testing.T) {
	v, _ := vueDeTest(t, nil)
	communs := []string{"lancer", "laisser", "renommer"}
	sac := v.p.Sac()
	if got, want := v.actionsPour(sac[0]), append([]string{"manger"}, communs...); !slices.Equal(got, want) {
		t.Errorf("ration : %q, attendu %q", got, want)
	}
	if got, want := v.actionsPour(sac[1]), append([]string{"brandir"}, communs...); !slices.Equal(got, want) {
		t.Errorf("arc : %q, attendu %q", got, want)
	}
	v.jouer(jeu.Commande{Type: jeu.CmdBrandir})
	v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: 'b'})
	if got := v.actionsPour(sac[1]); !slices.Equal(got, communs) {
		t.Errorf("arc brandi : %q, attendu %q", got, communs)
	}
}

func TestClic_menu_affiche_puis_ferme(t *testing.T) {
	v, c := vueDeTest(t, []Touche{{Speciale: ClicObjet, Car: 'b'}, {Speciale: Echap}})
	v.boucle()
	var vu bool
	for _, pn := range c.vusPanneaux {
		if pn != nil && pn.Menu != nil {
			vu = true
			if pn.Menu.Lettre != 'b' || pn.Menu.Entrees[0] != "1  brandir une arme" {
				t.Errorf("menu = %+v", pn.Menu)
			}
		}
	}
	if !vu {
		t.Fatal("le menu n'a pas été montré")
	}
	if last := c.vusPanneaux[len(c.vusPanneaux)-1]; last != nil && last.Menu != nil {
		t.Error("Échap doit fermer le menu")
	}
	if v.p.Equipement().Arme != nil {
		t.Error("Échap ne fait rien")
	}
}

func TestClic_ignore_hors_partie_et_en_saisie(t *testing.T) {
	// Un clic n'est pas une lettre : au menu d'accueil, il ne lance pas de partie.
	c := lancer(t, filepath.Join(t.TempDir(), "s.json"),
		[]Touche{{Speciale: ClicObjet, Car: 'j'}, {Speciale: ClicMenu, Rang: 6}, {Car: 'f'}})
	if c.vu("personage standart") {
		t.Error("un clic a lancé une partie")
	}
}

func TestReglages_animations_et_cathodique(t *testing.T) {
	dir := t.TempDir()
	c := lancerReglagesRemaster(t, dir, touches("R6667xF"))
	for _, l := range []string{"6   Animations    : complètes", "6   Animations    : réduites",
		"6   Animations    : aucune", "7   Cathodique    : oui"} {
		if !c.vu(l) {
			t.Errorf("ligne absente : %q", l)
		}
	}
	r := reglages.Charger(filepath.Join(dir, "r.json"))
	if r.Animations != reglages.AnimationsCompletes || !r.Cathodique {
		t.Fatalf("réglages enregistrés : %+v", r)
	}
}

func TestReglages_infos_detaillees(t *testing.T) {
	dir := t.TempDir()
	c := lancerReglagesRemaster(t, dir, touches("R5xF"))
	if !c.vu("5   Détails       : non") || !c.vu("5   Détails       : oui") {
		t.Fatal("réglage des infos détaillées absent ou non basculé")
	}
	if r := reglages.Charger(filepath.Join(dir, "r.json")); !r.Details {
		t.Fatalf("réglage non enregistré : %+v", r)
	}
}
