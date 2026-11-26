package defi

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Lelio88/moria/internal/jeu"
)

func TestDu_meme_jour_meme_defi(t *testing.T) {
	matin := time.Date(2026, 11, 26, 0, 5, 0, 0, time.Local)
	soir := time.Date(2026, 11, 26, 23, 55, 0, 0, time.Local)
	lendemain := time.Date(2026, 11, 27, 9, 0, 0, 0, time.Local)
	a, b, c := Du(matin), Du(soir), Du(lendemain)
	if a != b {
		t.Errorf("même jour, défis différents : %+v et %+v", a, b)
	}
	if a.Jour != "2026-11-26" || c.Jour != "2026-11-27" {
		t.Errorf("jours %q et %q", a.Jour, c.Jour)
	}
	if a.Graine == c.Graine || a.Graine == a.GraineAffichage {
		t.Errorf("graines : %+v / %+v", a, c)
	}
}

// Le tirage est figé : un défi publié ne change pas d'une version du jeu à l'autre.
func TestDu_tirage_fige(t *testing.T) {
	got := Du(time.Date(2026, 11, 26, 12, 0, 0, 0, time.Local))
	want := Defi{Jour: "2026-11-26", Graine: 1713688032, GraineAffichage: 1742701921, Race: 4, Classe: 1}
	if got != want {
		t.Errorf("défi du 2026-11-26 : %+v, attendu %+v", got, want)
	}
}

func TestDu_toutes_races_et_classes_sur_un_an(t *testing.T) {
	races, classes := map[jeu.Race]bool{}, map[jeu.Classe]bool{}
	jour := time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)
	for i := range 365 {
		d := Du(jour.AddDate(0, 0, i))
		c := d.Creation("Frodon")
		if !c.Valide() || !c.Remaster() || c.Difficulte != jeu.PreReglageOrigine {
			t.Fatalf("héros du %s invalide : %+v", d.Jour, c)
		}
		races[d.Race], classes[d.Classe] = true, true
	}
	if len(races) != jeu.NbRaces || len(classes) != jeu.NbClasses {
		t.Errorf("races %v, classes %v : toutes doivent sortir", races, classes)
	}
}

func TestJournal_un_essai_note_par_jour(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "moria", "defis.json")
	j, err := Charger(chemin)
	if err != nil || len(j) != 0 {
		t.Fatalf("journal absent : %v %v", j, err)
	}
	j = j.Commencer(Essai{Jour: "2026-11-25", Nom: "Sam"})
	j = j.Finir("2026-11-25", 'g', 0, 5000)
	j = j.Commencer(Essai{Jour: "2026-11-26", Nom: "Aragorn", Rediffusion: "a.json"})
	j = j.Commencer(Essai{Jour: "2026-11-26", Nom: "Boromir"}) // second essai : entraînement
	if err := j.Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	lu, err := Charger(chemin)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := lu.Essai("2026-11-26")
	if !ok || e.Nom != "Aragorn" || e.Fini || len(lu) != 2 || lu[0].Jour != "2026-11-26" {
		t.Errorf("journal %+v", lu)
	}
	if e, _ := lu.Essai("2026-11-25"); !e.Fini || e.Or != 5000 || e.Cause != 'g' {
		t.Errorf("essai fini %+v", e)
	}
}

func TestOrigine_memes_graines_sans_race_ni_usure(t *testing.T) {
	d := Du(time.Date(2026, 11, 26, 9, 0, 0, 0, time.Local))
	o := d.Origine()
	if o.Graine != d.Graine || o.GraineAffichage != d.GraineAffichage || o.Jour != d.Jour {
		t.Error("le défi Origine garde le jour et les graines")
	}
	c := o.Creation("Sam")
	if c.Remaster() || c.Usure {
		t.Errorf("héros Origine 1986 : %+v", c)
	}
	if r := d.Creation("Sam"); !r.Remaster() || !r.Usure {
		t.Errorf("héros Remaster : %+v", r)
	}
}
