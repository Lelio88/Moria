package ecrans

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

// lancerAvecReglages lance l'application en Origine 1986 (les séquences de touches de
// l'original), avec un fichier de réglages dans dir.
func lancerAvecReglages(t *testing.T, dir, code string, k []Touche) *consoleDeTest {
	t.Helper()
	return lancerReglagesRegles(t, dir, code, reglages.ReglesOrigine, k)
}

// lancerReglagesRemaster : comme lancerAvecReglages, en Remaster.
func lancerReglagesRemaster(t *testing.T, dir string, k []Touche) *consoleDeTest {
	t.Helper()
	return lancerReglagesRegles(t, dir, "fr", reglages.ReglesRemaster, k)
}

func lancerReglagesRegles(t *testing.T, dir, code, regles string, k []Touche) *consoleDeTest {
	t.Helper()
	cat, err := langue.Charger(code)
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	app := NouvelleApplication(c, cat, filepath.Join(dir, "scores.json"), func() uint32 { return 42 })
	chemin := filepath.Join(dir, "r.json")
	if _, err := os.Stat(chemin); os.IsNotExist(err) { // les séquences de touches de l'original
		r := reglages.ParDefaut()
		r.Langue = code
		if err := r.Enregistrer(chemin); err != nil {
			t.Fatal(err)
		}
	}
	app.AvecReglages(chemin)
	app.AvecRegles(regles)
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	return c
}

// suicideRemaster : une partie Remaster (Humain Guerrier) aussitôt abandonnée.
func suicideRemaster(nom string) []Touche {
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches(nom, Entree)...)
	k = append(k, touches("11o")...)
	return append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '})
}

func suicide(nom string) []Touche {
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, touches(nom, Entree)...)
	k = append(k, touches("o")...)
	return append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '})
}

func TestReglages_difficulte_et_sa_table(t *testing.T) {
	dir := t.TempDir()
	k := touches("R22x") // réglages, difficulté, Facile, retour
	k = append(k, suicideRemaster("Bilbo")...)
	k = append(k, touches("F")...)
	c := lancerReglagesRemaster(t, dir, k)
	if !c.vu("2   Difficulté    : Facile") {
		t.Fatal("difficulté Facile non affichée")
	}
	if !c.vu("(Remaster, Facile)") {
		t.Fatal("la table des scores ne nomme pas sa difficulté")
	}
	facile, err := scores.Charger(filepath.Join(dir, "scores-remaster-facile.json"))
	if err != nil || len(facile) != 1 {
		t.Fatalf("table facile %+v, %v", facile, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "scores-remaster.json")); !os.IsNotExist(err) {
		t.Fatal("la table normale ne doit pas recevoir une partie facile")
	}
	if r := reglages.Charger(filepath.Join(dir, "r.json")); r.Difficulte != reglages.DifficulteFacile {
		t.Fatalf("réglage non enregistré : %+v", r)
	}
}

func TestReglages_usure_de_l_equipement(t *testing.T) {
	dir := t.TempDir()
	// réglages, difficulté, 5 (usure : non), retour ; puis de nouveau, pour la réactiver
	c := lancerReglagesRemaster(t, dir, touches("R25xF"))
	if !c.vu("5  Usure de l'équipement : oui") {
		t.Fatal("la bascule de l'usure n'est pas affichée")
	}
	if r := reglages.Charger(filepath.Join(dir, "r.json")); !r.SansUsure {
		t.Fatalf("usure coupée non enregistrée : %+v", r)
	}
	if c := lancerReglagesRemaster(t, dir, touches("R25xF")); !c.vu("5  Usure de l'équipement : non") {
		t.Fatal("l'usure coupée n'est pas affichée")
	}
	if r := reglages.Charger(filepath.Join(dir, "r.json")); r.SansUsure {
		t.Fatal("l'usure se réactive")
	}
}

func TestReglages_difficulte_personnalisee(t *testing.T) {
	dir := t.TempDir()
	// réglages, difficulté, Personnalisée ; levier 2, +, + ; levier 4, - ; retour, retour, fin
	c := lancerReglagesRemaster(t, dir, touches("R242++4-xxF"))
	r := reglages.Charger(filepath.Join(dir, "r.json"))
	want := jeu.Difficulte{Apparitions: 100, Degats: 150, Nourriture: 100, Regeneration: 75}
	if r.Difficulte != reglages.DifficultePerso || r.Perso != want {
		t.Fatalf("réglages %+v", r)
	}
	if !c.vu("Dégâts reçus               150 %") {
		t.Fatal("levier non affiché")
	}
}

func TestReglages_touches_changees_en_partie(t *testing.T) {
	dir := t.TempDir()
	// réglages, touches ; « aide » (lettre x) prend « w » ; « m » refusée pour « boire » (j)
	k := touches("R1") // en Origine 1986 : 1 touches, 2 affichage
	k = append(k, touches("xw")...)
	k = append(k, touches("jm")...)
	k = append(k, Touche{Speciale: Echap}, Touche{Car: 'x'})
	k = append(k, touches("J")...)
	k = append(k, touches("Sam", Entree)...)
	k = append(k, touches("o?w")...)
	k = append(k, Touche{Car: ' '})
	k = append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '}, Touche{Car: 'F'})
	c := lancerAvecReglages(t, dir, "fr", k)
	if !c.vu("Touche déjà prise ou réservée.") {
		t.Fatal("la touche prise devait être refusée")
	}
	if !c.vu("1   Touches       : modifiées") {
		t.Fatal("touches modifiées non signalées")
	}
	if !c.vu("Commandes (touches changées dans les réglages) :") || !c.vu("w     liste des commandes") ||
		!c.vu("i,*   faire l'inventaire") {
		t.Fatal("l'aide doit montrer les touches actuelles, ouverte par la nouvelle touche")
	}
	if c.vu(" 4 ◄  mouvement vers la gauche") {
		t.Fatal("« ? » ne doit plus ouvrir l'aide")
	}
}

func TestReponses_oui_en_anglais(t *testing.T) {
	dir := t.TempDir()
	var k []Touche
	k = append(k, touches("P")...)
	k = append(k, touches("Sam", Entree)...)
	k = append(k, touches("y")...)
	k = append(k, Touche{Car: ctrlS}, Touche{Car: 'y'}, Touche{Car: ' '})
	k = append(k, touches("Q")...)
	c := lancerAvecReglages(t, dir, "en", k)
	tab, err := scores.Charger(filepath.Join(dir, "scores.json"))
	if err != nil || len(tab) != 1 || tab[0].Cause != 's' {
		t.Fatalf("« P » puis « y » doivent lancer la partie et valider le suicide : %+v, %v", tab, err)
	}
	if !c.vu("►Sam               died of weariness on level 1 with 0 gold pieces") {
		t.Fatal("pluriel anglais : « 0 gold pieces » attendu")
	}
}

func TestReglages_table_illisible_ne_change_pas_la_difficulte(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "scores-remaster-facile.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := lancerReglagesRemaster(t, dir, touches("R22 xF"))
	if !c.vu("Table des scores de cette difficulté illisible : choix annulé.") {
		t.Fatal("table illisible non signalée")
	}
	if r := reglages.Charger(filepath.Join(dir, "r.json")); r.Difficulte != reglages.DifficulteOrigine {
		t.Fatalf("la difficulté ne devait pas changer : %+v", r)
	}
}

func TestAnglais_manuel_et_articles(t *testing.T) {
	dir := t.TempDir()
	c := lancerAvecReglages(t, dir, "en", touches("EfQ"))
	if !c.vu("THE PERFECT KNIGHT'S MANUAL") {
		t.Fatal("manuel anglais absent")
	}
	cat, err := langue.Charger("en")
	if err != nil {
		t.Fatal(err)
	}
	a := NouvelleApplication(&consoleDeTest{}, cat, filepath.Join(dir, "s.json"), func() uint32 { return 1 })
	tests := []struct {
		espece int
		want   string
	}{
		{19, " an Orc"}, {20, " a Rat"}, {1, " an Air"}, {35, " Morgoth"}, {2, " a Spider"},
	}
	for _, tt := range tests {
		if got := a.nomMonstre(tt.espece); got != tt.want {
			t.Errorf("nomMonstre(%d) = %q, want %q", tt.espece, got, tt.want)
		}
	}
}

func TestReglages_affichage_pour_le_prochain_lancement(t *testing.T) {
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cheminReglages := filepath.Join(dir, "r.json")
	c := &consoleDeTest{touches: touches("R42 xF")}
	app := NouvelleApplication(c, cat, filepath.Join(dir, "s.json"), func() uint32 { return 1 })
	app.AvecReglages(cheminReglages)
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	if !c.vu("4   Affichage     : Fenêtre") || !c.vu("2  Terminal") {
		t.Fatal("le menu montre l'affichage et ses choix")
	}
	if !c.vu("Pris en compte au prochain lancement.") || !c.vu("4   Affichage     : Terminal") {
		t.Fatal("le choix est annoncé pour le prochain lancement, puis affiché")
	}
	if got := reglages.Charger(cheminReglages).Affichage; got != reglages.AffichageTerminal {
		t.Errorf("affichage enregistré = %q", got)
	}
}

func TestReglages_volumes(t *testing.T) {
	dir := t.TempDir()
	c := lancerReglagesRemaster(t, dir, touches("R899xF")) // musique +20, bruitages +20 deux fois
	if !c.vu("8   Musique       : 80 %") || !c.vu("9   Bruitages     : 0 %") {
		t.Fatal("volumes non affichés")
	}
	r := reglages.Charger(filepath.Join(dir, "r.json"))
	if r.VolumeMusique != 80 || r.VolumeBruitages != 0 {
		t.Errorf("volumes enregistrés : %d, %d", r.VolumeMusique, r.VolumeBruitages)
	}
}
