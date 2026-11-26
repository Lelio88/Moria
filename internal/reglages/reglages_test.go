package reglages

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Lelio88/moria/internal/jeu"
)

func TestCharger_Enregistrer(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "moria", "reglages.json")
	if r := Charger(chemin); !reflect.DeepEqual(r, ParDefaut()) {
		t.Fatalf("fichier absent : %+v", r)
	}
	r := ParDefaut()
	r.Langue, r.Difficulte = "en", DifficultePerso
	r.Perso = jeu.Difficulte{Apparitions: 75, Degats: 150, Nourriture: 100, Regeneration: 125}
	r, _ = r.AvecTouche("avancer", 'w') // Remaster
	r.Regles = ReglesOrigine
	r, _ = r.AvecTouche("manger", 'x')
	r.Regles = ReglesRemaster // les règles ne s'écrivent pas : relues par défaut
	if err := r.Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	if relu := Charger(chemin); !reflect.DeepEqual(relu, r) {
		t.Fatalf("relu %+v, écrit %+v", relu, r)
	}
	if err := os.WriteFile(chemin, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := Charger(chemin); !reflect.DeepEqual(r, ParDefaut()) {
		t.Fatal("un fichier illisible redonne les réglages par défaut")
	}
}

func TestCharger_fichier_incoherent(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "reglages.json")
	brut := `{"langue":"fr","difficulte":"cauchemar","perso":{"apparitions":5000},
		"touches":{"manger":"b","boire":"m","lire":"zz","inconnue":"k","haut":"w","bas":"w","aide":" "}}`
	if err := os.WriteFile(chemin, []byte(brut), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Charger(chemin)
	if r.Difficulte != DifficulteOrigine {
		t.Errorf("difficulté inconnue gardée : %q", r.Difficulte)
	}
	if r.Perso.Apparitions != jeu.DifficulteMax || r.Perso.Degats != 100 {
		t.Errorf("leviers non bornés : %+v", r.Perso)
	}
	want := map[string]string{"manger": "b", "boire": "m"} // l'échange est permis
	if !reflect.DeepEqual(r.Touches, want) {
		t.Errorf("touches %v, want %v", r.Touches, want)
	}
}

func TestDifficulteDeJeu(t *testing.T) {
	perso := jeu.Difficulte{Apparitions: 25, Degats: 300, Nourriture: 50, Regeneration: 75}
	tests := []struct {
		name string
		code string
		want jeu.Difficulte
	}{
		{name: "origine", code: DifficulteOrigine, want: jeu.PreReglageOrigine},
		{name: "facile", code: DifficulteFacile, want: jeu.PreReglageFacile},
		{name: "difficile", code: DifficulteDifficile, want: jeu.PreReglageDifficile},
		{name: "perso", code: DifficultePerso, want: perso},
		{name: "vide", code: "", want: jeu.PreReglageOrigine},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Reglages{Difficulte: tt.code, Perso: perso}
			if got := r.DifficulteDeJeu(); got != tt.want {
				t.Errorf("DifficulteDeJeu() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTouches(t *testing.T) {
	r := ParDefaut()
	r.Regles = ReglesOrigine
	if r.Touche("manger") != 'm' || !r.TouchesDOrigine() {
		t.Fatal("touche d'origine attendue")
	}
	tests := []struct {
		name   string
		action string
		k      rune
		ok     bool
	}{
		{name: "libre", action: "manger", k: 'x', ok: true},
		{name: "prise_par_boire", action: "manger", k: 'b', ok: false},
		{name: "la_sienne", action: "manger", k: 'm', ok: true},
		{name: "espace_refuse", action: "manger", k: ' ', ok: false},
		{name: "etoile_reservee", action: "manger", k: '*', ok: false},
		{name: "ctrl_refuse", action: "manger", k: 19, ok: false},
		{name: "accent_refuse", action: "manger", k: 'é', ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := r.AvecTouche(tt.action, tt.k); ok != tt.ok {
				t.Errorf("AvecTouche(%s, %q) = %v, want %v", tt.action, tt.k, ok, tt.ok)
			}
		})
	}
	n, _ := r.AvecTouche("manger", 'x')
	if r.Touche("manger") != 'm' {
		t.Fatal("AvecTouche a modifié les réglages reçus")
	}
	if a, ok := n.ActionDe('x'); !ok || a != "manger" {
		t.Fatalf("ActionDe('x') = %q", a)
	}
	if _, ok := n.ActionDe('m'); ok {
		t.Fatal("'m' doit être libérée")
	}
	if n, _ = n.AvecTouche("manger", 'm'); !n.TouchesDOrigine() {
		t.Fatalf("retour à l'origine : %v", n.Touches)
	}
}

func TestAffichage(t *testing.T) {
	tests := []struct {
		name string
		brut string
		want string
	}{
		{name: "absent_donne_la_fenetre", brut: `{"langue":"fr"}`, want: AffichageFenetre},
		{name: "terminal_garde", brut: `{"langue":"fr","affichage":"terminal"}`, want: AffichageTerminal},
		{name: "inconnu_donne_la_fenetre", brut: `{"langue":"fr","affichage":"teletype"}`, want: AffichageFenetre},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chemin := filepath.Join(t.TempDir(), "reglages.json")
			if err := os.WriteFile(chemin, []byte(tt.brut), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := Charger(chemin).Affichage; got != tt.want {
				t.Errorf("affichage = %q, attendu %q", got, tt.want)
			}
		})
	}
	if ParDefaut().Affichage != AffichageFenetre {
		t.Error("par défaut, le jeu s'ouvre en fenêtre")
	}
}

func TestCodeScores_regles_et_difficulte(t *testing.T) {
	tests := []struct {
		name               string
		regles, difficulte string
		want               string
	}{
		{name: "origine_normale", regles: ReglesOrigine, difficulte: DifficulteOrigine, want: DifficulteOrigine},
		{name: "origine_ignore_la_difficulte", regles: ReglesOrigine, difficulte: DifficulteFacile, want: DifficulteOrigine},
		{name: "remaster_normale", regles: ReglesRemaster, difficulte: DifficulteOrigine, want: "remaster"},
		{name: "remaster_difficile", regles: ReglesRemaster, difficulte: DifficulteDifficile, want: "remaster-difficile"},
		{name: "remaster_par_defaut", regles: "", difficulte: DifficulteOrigine, want: "remaster"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Reglages{Regles: tt.regles, Difficulte: tt.difficulte}
			if got := r.CodeScores(); got != tt.want {
				t.Errorf("CodeScores = %q, attendu %q", got, tt.want)
			}
		})
	}
	if !ParDefaut().Remaster() {
		t.Error("le remaster est la règle par défaut")
	}
}

func TestVolumes(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "reglages.json")
	if err := os.WriteFile(chemin, []byte(`{"langue":"fr"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if r, d := Charger(chemin), ParDefaut(); r.VolumeMusique != d.VolumeMusique || r.VolumeBruitages != d.VolumeBruitages {
		t.Fatalf("un ancien fichier garde les volumes par défaut : %+v", r)
	}
	r := ParDefaut()
	r.VolumeMusique, r.VolumeBruitages = 0, 140
	if err := r.Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	if got := Charger(chemin); got.VolumeMusique != 0 || got.VolumeBruitages != VolumeMax {
		t.Errorf("muet gardé, volume borné : %+v", got)
	}
	tests := []struct {
		name string
		v    int
		want int
	}{
		{name: "monte_d_un_pas", v: 40, want: 40 + PasVolume},
		{name: "du_maximum_au_silence", v: VolumeMax, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := VolumeSuivant(tt.v); got != tt.want {
				t.Errorf("VolumeSuivant(%d) = %d, attendu %d", tt.v, got, tt.want)
			}
		})
	}
}

func TestRegles_imposees_jamais_ecrites(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "reglages.json")
	r := ParDefaut()
	r.Regles, r.Difficulte = ReglesOrigine, DifficulteFacile
	if r.DifficulteDeJeu() != jeu.PreReglageOrigine {
		t.Error("l'Origine 1986 se joue à la difficulté d'origine")
	}
	if err := r.Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	lu := Charger(chemin)
	if !lu.Remaster() || lu.Difficulte != DifficulteFacile {
		t.Errorf("relu : règles %q, difficulté %q ; les règles ne s'écrivent pas, la difficulté du Remaster reste", lu.Regles, lu.Difficulte)
	}
}

func TestTouches_remaster_a_part(t *testing.T) {
	r := ParDefaut()
	if r.Touche("avancer") != 'z' || r.Touche("manger") != 0 {
		t.Fatal("Remaster : ZQSD par défaut, sans les commandes d'objets de l'original")
	}
	if a, ok := r.ActionDe('Z'); !ok || a != "avancer" {
		t.Error("Remaster : la majuscule vaut la minuscule")
	}
	if _, ok := r.AvecTouche("reculer", 'Z'); ok {
		t.Error("Remaster : « Z » est déjà « avancer »")
	}
	r, ok := r.AvecTouche("avancer", 'w')
	if !ok || r.Touche("avancer") != 'w' || r.TouchesDOrigine() || r.Touches != nil {
		t.Fatalf("touche du Remaster changée seule : %+v", r)
	}
	o := r
	o.Regles = ReglesOrigine
	if !o.TouchesDOrigine() || o.Touche("haut") != '8' {
		t.Error("les touches de l'Origine 1986 ne bougent pas")
	}
	if r = r.SansTouchesChangees(); !r.TouchesDOrigine() {
		t.Error("retour aux touches par défaut")
	}
}

func TestCharger_touches_remaster_incoherentes(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "reglages.json")
	brut := `{"langue":"fr","touches_remaster":{"avancer":"w","reculer":"W","agir":"x","inconnue":"k"}}`
	if err := os.WriteFile(chemin, []byte(brut), 0o644); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"agir": "x"} // « w » et « W » se confondent en Remaster
	if r := Charger(chemin); !reflect.DeepEqual(r.TouchesRemaster, want) {
		t.Errorf("touches %v, want %v", r.TouchesRemaster, want)
	}
}
