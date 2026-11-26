// Package defi tire le défi du jour et tient le journal des défis joués.
//
// Le défi d'un jour est le même pour tous les joueurs de ce jour : la date donne la graine
// de la partie et celle de l'affichage, la race et la classe du héros ; le héros a les
// caractéristiques standard et la difficulté d'origine. En Remaster, il a la race et la
// classe tirées ; en Origine 1986 (Defi.Origine), il n'en a pas, comme dans l'original. Seul
// le premier essai du jour est noté ; les suivants sont de l'entraînement.
//
// Choix non évidents :
//   - Même graine ne veut pas dire même donjon de bout en bout : le hasard du cœur est un
//     flux unique (comme l'original), donc le niveau 1 est le même pour tous, puis chaque
//     niveau dépend de ce que le joueur a fait avant d'y descendre.
//   - Le tirage passe par le générateur du jeu (internal/hasard) depuis un condensé FNV de
//     la date : stable d'une version à l'autre de Go et d'une machine à l'autre.
//   - L'essai est noté dès qu'il commence (Journal.Commencer) : fermer la fenêtre en cours de
//     partie ne rend pas un second essai noté.
//   - La date vient de l'appelant (l'horloge n'entre que par cmd/moria) : le paquet est pur,
//     hors lecture et écriture du journal.
//
// Exemple :
//
//	d := defi.Du(time.Now())
//	c := d.Creation("Aragorn") // héros imposé
//	p := jeu.NouvellePartie(hasard.Nouveau(d.Graine), c)
package defi

import (
	"hash/fnv"
	"time"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
)

// FormatJour : forme d'un jour (« AAAA-MM-JJ »).
const FormatJour = "2006-01-02"

// Defi est le défi d'un jour.
type Defi struct {
	Jour            string // « AAAA-MM-JJ »
	Graine          uint32 // graine de la partie
	GraineAffichage uint32 // graine des hallucinations
	Race            jeu.Race
	Classe          jeu.Classe
}

// Du renvoie le défi du jour de t (date locale de t).
func Du(t time.Time) Defi {
	jour := t.Format(FormatJour)
	h := fnv.New32a()
	_, _ = h.Write([]byte("moria-defi-" + jour)) // l'écriture d'un condensé n'échoue jamais
	g := hasard.Nouveau(h.Sum32())
	d := Defi{Jour: jour}
	d.Race = jeu.Race(g.Intn(jeu.NbRaces) + 1)
	d.Classe = jeu.Classe(g.Intn(jeu.NbClasses) + 1)
	g.Intn(1) // l'état du générateur, un pas plus loin, sert de graine
	d.Graine = g.Graine()
	g.Intn(1)
	d.GraineAffichage = g.Graine()
	return d
}

// Origine renvoie le défi joué en Origine 1986 : mêmes graines, sans race ni classe.
func (d Defi) Origine() Defi {
	d.Race, d.Classe = jeu.RaceAucune, jeu.ClasseAucune
	return d
}

// Creation renvoie le héros imposé du défi, au nom du joueur ; l'usure de l'équipement
// suit les règles du remaster (un héros sans race joue l'Origine 1986).
func (d Defi) Creation(nom string) jeu.Creation {
	return jeu.Creation{Nom: nom, Standard: true, Difficulte: jeu.PreReglageOrigine, Race: d.Race, Classe: d.Classe,
		Usure: d.Race != jeu.RaceAucune}
}
