package ecrans

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lelio88/moria/internal/defi"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/rediffusion"
	"github.com/Lelio88/moria/internal/reglages"
)

// ToucheAvant rejoue la touche suivante ; une touche nulle (ou plus de touche du tout)
// figure un délai écoulé.
func (c *consoleDeTest) ToucheAvant(time.Duration) (Touche, bool) {
	if len(c.touches) == 0 {
		return Touche{}, false
	}
	k := c.touches[0]
	c.touches = c.touches[1:]
	return k, k != Touche{}
}

// delais : n délais écoulés (la lecture avance d'autant) ; ailleurs, des touches sans effet.
func delais(n int) []Touche { return make([]Touche, n) }

// jour : date fixe des tests.
var jour = time.Date(2026, 11, 26, 14, 3, 5, 0, time.Local)

// lancerAvecRediffusions : le jeu avec rediffusions et défi dans dir, en Origine 1986.
func lancerAvecRediffusions(t *testing.T, dir string, k []Touche) *consoleDeTest {
	t.Helper()
	return lancerRediffusionsRegles(t, dir, reglages.ReglesOrigine, k)
}

func lancerRediffusionsRegles(t *testing.T, dir, regles string, k []Touche) *consoleDeTest {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	app := NouvelleApplication(c, cat, filepath.Join(dir, "scores.json"), func() uint32 { return 42 })
	app.AvecRegles(regles)
	app.AvecRediffusions(filepath.Join(dir, "rediffusions"), filepath.Join(dir, "defis.json"),
		func() time.Time { return jour })
	if err := app.Lancer(); err != nil {
		t.Fatal(err)
	}
	return c
}

// partieCourte : nom, héros standard, trois pas, puis « en finir » (^S) jusqu'aux scores.
func partieCourte(nom string, standard bool) []Touche {
	var k []Touche
	k = append(k, touches(nom, Entree)...)
	if standard {
		k = append(k, touches("o")...)
	}
	k = append(k, touches("626")...)
	return append(k, Touche{Car: ctrlS}, Touche{Car: 'o'}, Touche{Car: ' '})
}

func TestMenu_defi_et_rediffusions(t *testing.T) {
	c := lancerAvecRediffusions(t, t.TempDir(), touches("F"))
	for _, texte := range []string{"Défi du jour                        --->  entrez D",
		"Voir les rediffusions               --->  entrez V"} {
		if !c.vu(texte) {
			t.Errorf("menu sans %q", texte)
		}
	}
	if c2 := lancer(t, filepath.Join(t.TempDir(), "s.json"), touches("F")); c2.vu("Défi du jour") {
		t.Error("sans dossier des rediffusions, pas de défi au menu")
	}
}

func TestRediffusion_partie_enregistree_puis_relue(t *testing.T) {
	dir := t.TempDir()
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, partieCourte("Bilbo", true)...)
	k = append(k, touches("v")...)
	k = append(k, Touche{Speciale: Entree})
	k = append(k, delais(30)...)
	k = append(k, touches(" ")...) // l'écran de fin de la rediffusion
	k = append(k, Touche{Speciale: Echap})
	k = append(k, touches("F")...)
	c := lancerAvecRediffusions(t, dir, k)

	fiches, err := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lister()
	if err != nil || len(fiches) != 1 {
		t.Fatalf("rediffusions %v (%v)", fiches, err)
	}
	f := fiches[0]
	if f.Heros.Nom != "Bilbo" || f.Fin == nil || f.Fin.Cause != 's' || len(f.Coups) != 4 || f.Verifier() != rediffusion.Verifiee {
		t.Errorf("rediffusion %+v", f.Rediffusion)
	}
	for _, texte := range []string{"►   2026-11-26 14:03 Bilbo", "Rediffusion ► x1  Espace + - → F Échap",
		"Vous avez renoncé à la vie au niveau 1", "Fin de la rediffusion : résultat vérifié."} {
		if !c.vu(texte) {
			t.Errorf("écran sans %q", texte)
		}
	}
}

func TestRediffusion_lecture_pause_vitesse_favori(t *testing.T) {
	dir := t.TempDir()
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, partieCourte("Bilbo", true)...)
	k = append(k, touches("v")...)
	k = append(k, Touche{Speciale: Entree})
	k = append(k, touches("++ f")...)             // ×4, pause, favori
	k = append(k, Touche{Speciale: FlecheDroite}) // une commande en pause
	k = append(k, Touche{Speciale: Echap})        // arrêt de la lecture
	k = append(k, Touche{Speciale: Echap})
	k = append(k, touches("F")...)
	c := lancerAvecRediffusions(t, dir, k)
	for _, texte := range []string{"Rediffusion ► x4", "Rediffusion pause *"} {
		if !c.vu(texte) {
			t.Errorf("bandeau sans %q", texte)
		}
	}
	if c.vu("Fin de la rediffusion") {
		t.Error("Échap arrête la lecture sans écran de fin")
	}
	fiches, err := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lister()
	if err != nil || len(fiches) != 1 || !fiches[0].Favori {
		t.Errorf("favori non retenu : %v (%v)", fiches, err)
	}
	if !c.vu("►*  2026-11-26 14:03 Bilbo") {
		t.Error("le favori est marqué dans la liste")
	}
}

func TestRediffusion_recue_et_retouchee(t *testing.T) {
	dir := t.TempDir()
	d := rediffusion.Dossier(filepath.Join(dir, "rediffusions"))
	var k []Touche
	k = append(k, touches("J")...)
	k = append(k, partieCourte("Bilbo", true)...)
	k = append(k, touches("F")...)
	lancerAvecRediffusions(t, dir, k)
	fiches, err := d.Lister()
	if err != nil || len(fiches) != 1 {
		t.Fatal(fiches, err)
	}
	triche := fiches[0].Rediffusion
	triche.Fin.Or = 9999
	triche.Heros.Nom = "Tricheur"
	if err := d.Ecrire("recue.json", triche); err != nil {
		t.Fatal(err)
	}
	c := lancerAvecRediffusions(t, dir, append(touches("v"), Touche{Speciale: Echap}, Touche{Car: 'F'}))
	var ligneTriche, ligneBilbo string
	for _, l := range strings.Split(c.ecrans[len(c.ecrans)-2], "\n") {
		switch {
		case strings.Contains(l, "Tricheur"):
			ligneTriche = l
		case strings.Contains(l, "Bilbo"):
			ligneBilbo = l
		}
	}
	if !strings.HasSuffix(strings.TrimRight(ligneTriche, " "), "!") ||
		!strings.HasSuffix(strings.TrimRight(ligneBilbo, " "), "√") {
		t.Errorf("verdicts :\n%q\n%q", ligneTriche, ligneBilbo)
	}
}

func TestDefi_premier_essai_note_puis_entrainement(t *testing.T) {
	dir := t.TempDir()
	var k []Touche
	k = append(k, touches("d")...)
	k = append(k, touches("j")...)
	k = append(k, partieCourte("Sam", false)...)
	k = append(k, touches("j")...)
	k = append(k, partieCourte("Rosie", false)...)
	k = append(k, touches("f")...)
	k = append(k, touches("F")...)
	c := lancerAvecRediffusions(t, dir, k)

	d := defi.Du(jour)
	if c.vu("Héros imposé") {
		t.Error("en Origine 1986, le héros du défi n'a ni race ni classe")
	}
	for _, texte := range []string{"Défi du jour : 2026-11-26",
		"Votre premier essai d'aujourd'hui sera noté", "Essai noté : il figure au journal des défis.",
		"Essai noté : Sam  mort de lassitude au niveau 1", "Entraînement : cet essai n'est pas noté."} {
		if !c.vu(texte) {
			t.Errorf("écran sans %q", texte)
		}
	}
	j, err := defi.Charger(filepath.Join(dir, "defis.json"))
	if err != nil || len(j) != 1 || j[0].Nom != "Sam" || !j[0].Fini || j[0].Cause != 's' {
		t.Fatalf("journal %+v (%v)", j, err)
	}
	r, err := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lire(j[0].Rediffusion)
	if err != nil || !r.Notee || r.Defi != "2026-11-26" || r.Graine != d.Graine || r.Verifier() != rediffusion.Verifiee {
		t.Fatalf("rediffusion de l'essai noté %+v (%v)", r, err)
	}
	if fiches, _ := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lister(); len(fiches) != 2 {
		t.Errorf("%d rediffusions, attendu l'essai noté et l'entraînement", len(fiches))
	}
	if sc, err := os.ReadFile(filepath.Join(dir, "scores.json")); err == nil {
		t.Errorf("le défi n'entre pas dans la table des scores : %s", sc)
	}
}

func TestDefi_essai_interrompu_reste_note(t *testing.T) {
	dir := t.TempDir()
	// Le joueur ferme la fenêtre en pleine partie (plus de touches : Fermeture).
	k := append(touches("dj"), touches("Sam", Entree)...)
	lancerAvecRediffusions(t, dir, append(k, touches("66")...))
	c := lancerAvecRediffusions(t, dir, append(touches("d"), touches("f")...))
	j, err := defi.Charger(filepath.Join(dir, "defis.json"))
	if err != nil || len(j) != 1 || j[0].Fini {
		t.Fatalf("journal %+v (%v)", j, err)
	}
	if !c.vu("Essai noté : Sam  partie interrompue") {
		t.Error("l'essai interrompu compte")
	}
	r, err := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lire(j[0].Rediffusion)
	if err != nil || r.Fin != nil || len(r.Coups) != 2 || r.Verifier() != rediffusion.Interrompue {
		t.Fatalf("rediffusion interrompue %+v (%v)", r, err)
	}
}

// texteRaceClasse : « Hobbit Guerrier » pour le défi d (le catalogue français).
func (c *consoleDeTest) texteRaceClasse(t *testing.T, d defi.Defi) string {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	a := &Application{cat: cat}
	return a.raceEtClasse(d.Race, d.Classe)
}

func TestDefi_remaster_heros_impose_et_rediffusions_separees(t *testing.T) {
	dir := t.TempDir()
	lancerAvecRediffusions(t, dir, append(touches("dj"), append(partieCourte("Sam", false), touches("fF")...)...))
	var k []Touche
	k = append(k, touches("d")...)
	k = append(k, touches("j")...)
	k = append(k, partieCourte("Rosie", false)...)
	k = append(k, touches("f")...)
	k = append(k, touches("v")...)
	k = append(k, Touche{Speciale: Echap}, Touche{Car: 'F'})
	c := lancerRediffusionsRegles(t, dir+"-remaster", reglages.ReglesRemaster, k)
	if !c.vu("Héros imposé : " + c.texteRaceClasse(t, defi.Du(jour))) {
		t.Error("en Remaster, le défi impose race et classe")
	}
	fiches, err := rediffusion.Dossier(filepath.Join(dir+"-remaster", "rediffusions")).Lister()
	if err != nil || len(fiches) != 1 || !fiches[0].Creation().Remaster() {
		t.Fatalf("rediffusion du défi Remaster %+v (%v)", fiches, err)
	}
	origine, err := rediffusion.Dossier(filepath.Join(dir, "rediffusions")).Lister()
	if err != nil || len(origine) != 1 || origine[0].Creation().Remaster() {
		t.Fatalf("rediffusion du défi Origine %+v (%v)", origine, err)
	}
}

func TestRediffusions_listees_dans_les_regles_de_la_seance(t *testing.T) {
	dir := t.TempDir()
	lancerAvecRediffusions(t, dir, append(touches("dj"), append(partieCourte("Sam", false), touches("fF")...)...))
	c := lancerRediffusionsRegles(t, dir, reglages.ReglesRemaster, append(touches("v"), Touche{Speciale: Echap}, Touche{Car: 'F'}))
	if c.vu("Sam") {
		t.Error("le Remaster ne liste pas les parties de l'Origine 1986")
	}
}
