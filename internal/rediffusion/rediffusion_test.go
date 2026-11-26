package rediffusion

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
)

var heros = jeu.Creation{Nom: "Aragorn", Standard: true, Difficulte: jeu.PreReglageOrigine}

// jouee : une partie jouée et enregistrée en même temps (quelques pas, puis la fin choisie).
func jouee(t *testing.T, finir bool) *Rediffusion {
	t.Helper()
	r := Nouvelle(42, 7, heros, "2026-11-26 14:03:05")
	p := jeu.NouvellePartie(hasard.Nouveau(42), heros)
	cmds := []jeu.Commande{jeu.Deplacer(jeu.Droite), jeu.Deplacer(jeu.Bas), {Type: jeu.CmdAttendre},
		jeu.Deplacer(jeu.Gauche)}
	if finir {
		cmds = append(cmds, jeu.Commande{Type: jeu.CmdSuicider})
	}
	for _, c := range cmds {
		p.Appliquer(c)
		r.Noter(c)
	}
	if fin, ok := p.Terminee(); ok {
		r.Terminer(fin)
	}
	return r
}

func TestVerifier(t *testing.T) {
	tests := []struct {
		name     string
		finir    bool
		retouche func(*Rediffusion)
		want     Verdict
	}{
		{name: "partie_finie", finir: true, want: Verifiee},
		{name: "partie_interrompue", want: Interrompue},
		{name: "or_gonfle", finir: true, retouche: func(r *Rediffusion) { r.Fin.Or += 1000 }, want: NonConforme},
		{name: "commande_retiree", finir: true, retouche: func(r *Rediffusion) { r.Coups = r.Coups[:2] },
			want: NonConforme},
		{name: "fin_inventee", retouche: func(r *Rediffusion) { r.Fin = &Issue{Cause: 1, Niveau: 3} },
			want: NonConforme},
		{name: "heros_impossible", finir: true, retouche: func(r *Rediffusion) {
			r.Heros.Standard, r.Heros.Force = false, 40
		}, want: NonConforme},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := jouee(t, tt.finir)
			if tt.retouche != nil {
				tt.retouche(r)
			}
			if got := r.Verifier(); got != tt.want {
				t.Errorf("Verifier = %d, attendu %d", got, tt.want)
			}
		})
	}
}

func TestCreation_aller_retour(t *testing.T) {
	c := jeu.Creation{Nom: "Lúthien", Force: 12, Dex: 17, Difficulte: jeu.PreReglageDifficile,
		Race: jeu.RaceHobbit, Classe: jeu.ClasseVoleur}
	r := Nouvelle(1, 2, c, "")
	if got := r.Creation(); got != c {
		t.Errorf("création %+v, attendu %+v", got, c)
	}
	cmd := jeu.Commande{Type: jeu.CmdRepondre, Lettre: 'é', Texte: "bleue", Article: 3, Direction: jeu.Haut}
	r.Noter(cmd)
	if got := r.Commandes()[0]; got != cmd {
		t.Errorf("commande %+v, attendu %+v", got, cmd)
	}
}

func TestDossier_enregistre_et_relit(t *testing.T) {
	d := Dossier(filepath.Join(t.TempDir(), "rediffusions"))
	r := jouee(t, true)
	nom, err := d.Enregistrer(r)
	if err != nil {
		t.Fatal(err)
	}
	nom2, err := d.Enregistrer(r)
	if err != nil || nom2 == nom {
		t.Fatalf("deux parties de même date : %q et %q (%v)", nom, nom2, err)
	}
	lu, err := d.Lire(nom)
	if err != nil {
		t.Fatal(err)
	}
	if lu.Verifier() != Verifiee || len(lu.Coups) != len(r.Coups) || lu.Date != r.Date {
		t.Errorf("relue : %+v", lu)
	}
}

func TestDossier_ignore_les_fichiers_illisibles(t *testing.T) {
	dir := t.TempDir()
	d := Dossier(dir)
	if _, err := d.Enregistrer(jouee(t, true)); err != nil {
		t.Fatal(err)
	}
	for nom, contenu := range map[string]string{"casse.json": "{", "futur.json": `{"format":99}`,
		"notes.txt": "rien"} {
		if err := os.WriteFile(filepath.Join(dir, nom), []byte(contenu), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fiches, err := d.Lister()
	if err != nil || len(fiches) != 1 {
		t.Errorf("fiches %v (%v), attendu la seule rediffusion lisible", fiches, err)
	}
}

func TestDossier_garde_vingt_parties_et_les_favoris(t *testing.T) {
	d := Dossier(t.TempDir())
	debut := time.Date(2026, 11, 1, 10, 0, 0, 0, time.Local)
	var noms []string
	for i := range Gardees + 5 {
		r := jouee(t, true)
		r.Date = debut.Add(time.Duration(i) * time.Minute).Format("2006-01-02 15:04:05")
		nom, err := d.Enregistrer(r)
		if err != nil {
			t.Fatal(err)
		}
		// L'âge est la date du fichier : on le fixe pour ne pas dépendre de l'horloge.
		if err := os.Chtimes(filepath.Join(string(d), nom), debut, debut.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
		noms = append(noms, nom)
		if i == 0 {
			if fav, err := d.BasculerFavori(nom); err != nil || !fav {
				t.Fatalf("favori : %v %v", fav, err)
			}
			if err := os.Chtimes(filepath.Join(string(d), nom), debut, debut); err != nil {
				t.Fatal(err)
			}
		}
	}
	fiches, err := d.Lister()
	if err != nil {
		t.Fatal(err)
	}
	if len(fiches) != Gardees+1 {
		t.Fatalf("%d fiches, attendu %d parties et le favori", len(fiches), Gardees)
	}
	if fiches[0].Fichier != noms[len(noms)-1] || fiches[len(fiches)-1].Fichier != noms[0] {
		t.Errorf("ordre : la plus récente en tête, le vieux favori gardé : %s … %s", fiches[0].Fichier,
			fiches[len(fiches)-1].Fichier)
	}
	for _, f := range fiches {
		if f.Fichier == noms[1] {
			t.Errorf("la plus vieille partie ordinaire aurait dû être effacée")
		}
	}
}

func TestDossier_vingt_favoris_au_plus(t *testing.T) {
	d := Dossier(t.TempDir())
	for i := range MaxFavoris + 1 {
		r := jouee(t, true)
		r.Date = fmt.Sprintf("2026-11-26 10:%02d:00", i)
		r.Favori = i < MaxFavoris
		nom := fmt.Sprintf("p%02d.json", i)
		if err := d.Ecrire(nom, r); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.BasculerFavori(fmt.Sprintf("p%02d.json", MaxFavoris)); !errors.Is(err, ErrTropDeFavoris) {
		t.Errorf("vingt et unième favori : %v, attendu ErrTropDeFavoris", err)
	}
	if fav, err := d.BasculerFavori("p00.json"); err != nil || fav {
		t.Errorf("retirer un favori : %v %v", fav, err)
	}
}
