package ecrans

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

// consoleDeTest rejoue des touches et garde les écrans montrés.
type consoleDeTest struct {
	touches     []Touche
	ecrans      []string
	vusPanneaux []*Panneau // panneau de chaque écran montré (nil hors partie)
	// vusInventaires : inventaire de chaque écran montré (nil hors écran « i »)
	vusInventaires []*Inventaire
	vusRendus      []Rendu    // réglages d'affichage joints à chaque écran montré
	vusAccueils    []*Accueil // menus du Remaster joints à chaque écran montré
}

func (c *consoleDeTest) Montrer(e *Ecran) {
	var b strings.Builder
	for y := 1; y <= Lignes; y++ {
		b.WriteString(e.Ligne(y))
		b.WriteByte('\n')
	}
	c.ecrans = append(c.ecrans, b.String())
	c.vusPanneaux = append(c.vusPanneaux, e.Panneau())
	c.vusInventaires = append(c.vusInventaires, e.Inventaire())
	c.vusRendus = append(c.vusRendus, e.Rendu())
	c.vusAccueils = append(c.vusAccueils, e.Accueil())
}

func (c *consoleDeTest) Touche() Touche {
	if len(c.touches) == 0 {
		return Touche{Speciale: Fermeture}
	}
	k := c.touches[0]
	c.touches = c.touches[1:]
	return k
}

func (c *consoleDeTest) vu(texte string) bool {
	for _, e := range c.ecrans {
		if strings.Contains(e, texte) {
			return true
		}
	}
	return false
}

func touches(s string, speciales ...Speciale) []Touche {
	var out []Touche
	for _, r := range s {
		out = append(out, Touche{Car: r})
	}
	for _, sp := range speciales {
		out = append(out, Touche{Speciale: sp})
	}
	return out
}

func lancer(t *testing.T, chemin string, k []Touche) *consoleDeTest {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	app := NouvelleApplication(c, cat, chemin, func() uint32 { return 42 })
	app.r.Regles = reglages.ReglesOrigine // les séquences de touches de l'original
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	return c
}

// lancerRemaster : comme lancer, avec les règles du remaster (choix de race et de classe).
func lancerRemaster(t *testing.T, chemin string, k []Touche) *consoleDeTest {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	app := NouvelleApplication(c, cat, chemin, func() uint32 { return 42 })
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMenu_puis_finir(t *testing.T) {
	c := lancer(t, filepath.Join(t.TempDir(), "s.json"), touches("F"))
	if !c.vu("MORIA  (TM)") || !c.vu("Commencer à jouer") {
		t.Fatal("menu d'accueil absent")
	}
}

func TestPartie_complete_jusqu_aux_scores(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "moria", "s.json")
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches("Bilbo", Entree)...)
	k = append(k, touches("o")...)
	k = append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '})
	k = append(k, touches("F")...)
	c := lancer(t, chemin, k)
	barre := "Niv  1 Or     0   PV  12/ 12   Int 14   Dex 14   For 16   CA 0   Exp    0/  10"
	if !c.vu(barre) {
		t.Fatal("barre d'état absente ou mal formée")
	}
	if !c.vu("Vous avez renoncé à la vie au niveau 1 avec 0 pièces d'or") {
		t.Fatal("écran de fin absent")
	}
	tab, err := scores.Charger(chemin)
	if err != nil || len(tab) != 1 || tab[0].Nom != "Bilbo" || tab[0].Cause != 's' {
		t.Fatalf("scores %+v, %v", tab, err)
	}
	if !c.vu("►Bilbo             mort de lassitude au niveau 1 avec 0 pièce d'or") {
		t.Fatal("ligne de la table des scores absente")
	}
}

func TestNom_deja_inscrit_refuse(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "s.json")
	if err := (scores.Table{{Nom: "Bilbo", Niveau: 15, Or: 10, Cause: 35}}).Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches("Bilbo", Entree)...)
	k = append(k, Touche{Speciale: Entree})
	c := lancer(t, chemin, k)
	if !c.vu("Voilà qui m'étonnerait, car Bilbo a été tué par Morgoth au niveau 15.") {
		t.Fatal("refus du nom inscrit absent")
	}
	if !c.vu("Ca ne peut pas être votre nom !") {
		t.Fatal("refus du nom vide absent")
	}
}

func TestCreation_repartition_invalide_redemandee(t *testing.T) {
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches("Frodon", Entree)...)
	k = append(k, touches("n")...)
	k = append(k, touches("30", Entree)...)
	k = append(k, touches("10", Entree)...)
	k = append(k, Touche{Car: ' '})
	k = append(k, touches("15", Entree)...)
	k = append(k, touches("15", Entree)...)
	c := lancer(t, filepath.Join(t.TempDir(), "s.json"), k)
	if !c.vu("L'intelligence reçoit les points restants.") {
		t.Fatal("rien ne dit que l'intelligence ne se saisit pas")
	}
	if !c.vu("intelligence  : 4") {
		t.Fatal("l'intelligence reçue (44 - 30 - 10) n'est pas montrée")
	}
	if !c.vu("Chaque caractéristique doit être entre 3 et 18.") {
		t.Fatal("répartition invalide acceptée")
	}
	if !c.vu("Int 14   Dex 15   For 15") {
		t.Fatal("la partie ne démarre pas avec la répartition valide")
	}
}

func TestEcran_ne_defile_jamais(t *testing.T) {
	e := NouvelEcran()
	e.GotoXY(Colonnes, Lignes)
	e.Ecrire("xy")
	if e.Case(Colonnes, Lignes).Car != 'x' || e.Ligne(1)[0] != ' ' {
		t.Fatal("l'écriture en (80, 25) ne doit ni déborder ni défiler")
	}
}

func TestManuel_et_aide(t *testing.T) {
	var k []Touche
	k = append(k, touches("Ef")...)
	k = append(k, touches("J")...)
	k = append(k, touches("Sam", Entree)...)
	k = append(k, touches("o?")...)
	k = append(k, Touche{Car: ' '}, Touche{Car: 'c'}, Touche{Car: ' '})
	c := lancer(t, filepath.Join(t.TempDir(), "s.json"), k)
	if !c.vu("MANUEL DU PARFAIT CHEVALIER") {
		t.Fatal("manuel absent")
	}
	if !c.vu(" 4 ◄  mouvement vers la gauche") || !c.vu("^F   abandonner la partie") {
		t.Fatal("aide absente")
	}
	if !c.vu("Pts de vie  : 12") {
		t.Fatal("fiche de personnage absente")
	}
}

func TestReglages_changer_de_langue(t *testing.T) {
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	c := &consoleDeTest{touches: touches("R12xF")}
	app := NouvelleApplication(c, cat, filepath.Join(dir, "s.json"), func() uint32 { return 1 })
	app.AvecReglages(filepath.Join(dir, "r.json"))
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	if !c.vu("1   Langue        : Français") || !c.vu("2  English") || !c.vu("1   Language      : English") {
		t.Fatal("le menu passe en anglais après le choix")
	}
}

func TestRemaster_race_classe_et_scores(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "scores.json")
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches("Gimli", Entree)...)
	k = append(k, touches("x2")...) // une touche hors liste est ignorée, puis Nain
	k = append(k, touches("1")...)  // Guerrier
	k = append(k, touches("o")...)
	k = append(k, touches("c")...) // fiche de personnage
	k = append(k, Touche{Car: ' '})
	k = append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '})
	k = append(k, touches("F")...)
	c := lancerRemaster(t, chemin, k)
	for _, l := range []string{"Choisissez votre race :", "2   Nain       +2 Force, +3 PV, -2 Dextérité",
		"Nyctalope : voit 3 cases plus loin.", "Choisissez votre classe :", "Gimli, Nain Guerrier",
		"Table des scores (Remaster)", "Nain Guerrier"} {
		if !c.vu(l) {
			t.Errorf("absent : %q", l)
		}
	}
	tab, err := scores.Charger(filepath.Join(dir, "scores-remaster.json"))
	if err != nil || len(tab) != 1 || tab[0].Race != 2 || tab[0].Classe != 1 {
		t.Fatalf("table remaster %+v, %v", tab, err)
	}
	if origine, _ := scores.Charger(chemin); len(origine) != 0 {
		t.Error("une partie Remaster n'entre pas dans la table d'origine")
	}
}

func TestReglages_selon_les_regles(t *testing.T) {
	origine := lancerAvecReglages(t, t.TempDir(), "fr", touches("RxF"))
	if !origine.vu("1   Touches") || !origine.vu("2   Affichage") || origine.vu("Langue") ||
		origine.vu("Difficulté") || origine.vu("Règles") {
		t.Error("Origine 1986 : touches et affichage seulement")
	}
	if origine.vu("Crédits") {
		t.Error("Origine 1986 : pas de crédits au menu")
	}
	remaster := lancerReglagesRemaster(t, t.TempDir(), touches("RxF"))
	if !remaster.vu("1   Langue") || !remaster.vu("2   Difficulté") || !remaster.vu("9   Bruitages") ||
		remaster.vu("Règles") {
		t.Error("Remaster : langue, difficulté… bruitages, et plus de choix des règles")
	}
}

// Les talents s'écrivent en colonne 14 de l'écran de création : chacun tient sur sa ligne.
func TestTalents_tiennent_sur_une_ligne(t *testing.T) {
	for _, code := range langue.Langues {
		cat, err := langue.Charger(code)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []struct {
			liste string
			n     int
		}{{"race", jeu.NbRaces}, {"classe", jeu.NbClasses}} {
			for i := 1; i <= l.n; i++ {
				for _, suffixe := range []string{"talent", "stats"} {
					k := langue.Cle(fmt.Sprintf("%s.%d.%s", l.liste, i, suffixe))
					limite := Colonnes - 14 + 1 // de la colonne 14 à la 80 incluse
					if suffixe == "stats" {
						limite = Colonnes - 25 + 1 // après le numéro et le nom
					}
					if s := cat.Texte(k); len([]rune(s)) > limite {
						t.Errorf("%s %s : %d caractères (au plus %d) : %q", code, k, len([]rune(s)), limite, s)
					}
				}
			}
		}
	}
}

func TestAccueil_remaster_au_clavier(t *testing.T) {
	// ↓ ↑ ↑ : on fait le tour jusqu'à « Quitter », la dernière entrée ; Entrée quitte.
	c := lancerRemaster(t, filepath.Join(t.TempDir(), "s.json"),
		[]Touche{{Speciale: FlecheBas}, {Speciale: FlecheHaut}, {Speciale: FlecheHaut}, {Speciale: Entree}})
	if len(c.vusAccueils) == 0 || c.vusAccueils[0] == nil {
		t.Fatal("le menu d'accueil du Remaster est joint à l'écran")
	}
	acc := c.vusAccueils[0]
	if acc.Titre != "MORIA" || acc.Entrees[0] != "Jouer" || acc.Entrees[len(acc.Entrees)-1] != "Quitter" {
		t.Errorf("menu %+v", acc)
	}
	dernier := c.vusAccueils[len(c.vusAccueils)-1]
	if dernier == nil || dernier.Choix != len(dernier.Entrees)-1 {
		t.Errorf("↑ depuis la première entrée revient à la dernière : %+v", dernier)
	}
	if !c.vu("MORIA  (TM)") {
		t.Error("le texte d'origine reste sous le menu")
	}
}

func TestAccueil_origine_sans_menu_remaster(t *testing.T) {
	c := lancer(t, filepath.Join(t.TempDir(), "s.json"), touches("F"))
	for _, a := range c.vusAccueils {
		if a != nil {
			t.Fatal("l'Origine 1986 garde le menu d'origine")
		}
	}
}
