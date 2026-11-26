package ecrans

import (
	"github.com/Lelio88/moria/internal/defi"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/rediffusion"
	"github.com/Lelio88/moria/internal/scores"
)

// Défi du jour (internal/defi) : le même héros et la même graine pour tous les joueurs du
// jour. Le premier essai est noté dès qu'il commence ; les suivants sont de l'entraînement.
// Le défi n'entre pas dans la table des scores : il a son journal, et sa rediffusion
// prouve le résultat à qui la reçoit.

// historiqueDefis : défis précédents montrés.
const historiqueDefis = 10

// defiDuJour : le défi du jour, dans les règles de la séance.
func (a *Application) defiDuJour() defi.Defi {
	d := defi.Du(a.maintenant())
	if !a.r.Remaster() {
		d = d.Origine()
	}
	return d
}

// ecranDefi montre le défi du jour et le journal, jusqu'au retour au menu.
func (a *Application) ecranDefi() error {
	note := ""
	for !a.quitter {
		d := a.defiDuJour()
		j, err := defi.Charger(a.cheminDefis)
		if err != nil {
			return err
		}
		essai, joue := j.Essai(d.Jour)
		a.dessinerDefi(d, j, note)
		note = ""
		k := a.touche()
		switch {
		case k.Speciale == Fermeture || k.Speciale == Echap || a.estLettre(k, "touche.menu.finir"):
			return nil
		case a.estLettre(k, "touche.menu.jouer"):
			if err := a.jouerDefi(d, j, !joue); err != nil {
				return err
			}
		case a.estLettre(k, "touche.defi.voir") && joue:
			if note, err = a.revoir(essai); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *Application) dessinerDefi(d defi.Defi, j defi.Journal, note string) {
	e := a.e
	e.ClrScr()
	e.GotoXY(3, 2)
	e.Ecrire(a.texte("defi.titre") + d.Jour)
	if a.r.Remaster() { // en Origine 1986, le héros n'a ni race ni classe
		e.GotoXY(3, 4)
		e.Ecrire(a.texte("defi.heros") + a.raceEtClasse(d.Race, d.Classe) + a.texte("defi.heros_suite"))
	}
	e.GotoXY(3, 6)
	if essai, ok := j.Essai(d.Jour); ok {
		e.Ecrire(a.texte("defi.note") + essai.Nom + "  " + a.issueDefi(essai))
		e.GotoXY(3, 7)
		e.Ecrire(a.texte("defi.entrainement"))
	} else {
		e.Ecrire(a.texte("defi.premier"))
	}
	e.GotoXY(3, 10)
	e.Ecrire(a.texte("defi.historique"))
	y := 12
	for _, essai := range j {
		if essai.Jour == d.Jour {
			continue
		}
		if y >= 12+historiqueDefis {
			break
		}
		e.GotoXY(3, y)
		e.Ecrire(tronquer(essai.Jour+"  "+essai.Nom, 30))
		e.GotoXY(32, y)
		e.Ecrire(tronquer(a.issueDefi(essai), Colonnes-32))
		y++
	}
	if y == 12 {
		e.GotoXY(3, y)
		e.Ecrire(a.texte("defi.aucun"))
	}
	e.GotoXY(3, 23)
	e.Ecrire(note)
	e.GotoXY(1, Lignes)
	e.Ecrire(a.texte("defi.touches"))
}

// issueDefi : la fin d'un essai, comme une ligne de la table des scores.
func (a *Application) issueDefi(e defi.Essai) string {
	if !e.Fini {
		return a.texte("defi.interrompu")
	}
	return a.ligneScore(scores.Entree{Nom: e.Nom, Niveau: e.Niveau, Or: e.Or, Cause: e.Cause,
		Race: e.Race, Classe: e.Classe})
}

// jouerDefi joue le défi d, noté ou en entraînement. L'essai noté entre au journal et sa
// rediffusion est écrite avant la première commande : une partie interrompue reste notée.
func (a *Application) jouerDefi(d defi.Defi, j defi.Journal, notee bool) error {
	nom := a.saisirNom(false)
	if a.quitter {
		return nil
	}
	c := d.Creation(nom)
	rec := a.enregistrement(d.Graine, d.GraineAffichage, c)
	rec.Defi, rec.Notee = d.Jour, notee
	fichier := ""
	if notee {
		var err error
		if fichier, err = a.rediff.Enregistrer(rec); err != nil {
			return err
		}
		j = j.Commencer(defi.Essai{Jour: d.Jour, Nom: nom, Race: int(d.Race), Classe: int(d.Classe),
			Rediffusion: fichier})
		if err := j.Enregistrer(a.cheminDefis); err != nil {
			return err
		}
	}
	fin, ok, err := a.partie(c, d.Graine, d.GraineAffichage, rec, fichier)
	if err != nil || !ok {
		return err
	}
	if notee {
		j = j.Finir(d.Jour, int(fin.Cause), fin.Niveau, fin.Or)
		if err := j.Enregistrer(a.cheminDefis); err != nil {
			return err
		}
	}
	if !a.quitter {
		a.finDeDefi(fin, notee)
	}
	return nil
}

// finDeDefi : l'écran de fin d'un défi, sans table des scores.
func (a *Application) finDeDefi(fin jeu.Fin, notee bool) {
	a.annoncerFin(fin)
	a.e.GotoXY(10, 7)
	if notee {
		a.e.Ecrire(a.texte("defi.fin_notee"))
	} else {
		a.e.Ecrire(a.texte("defi.fin_entrainement"))
	}
	a.e.GotoXY(60, Lignes)
	a.encore()
	a.musique = Musique{Genre: MusiqueMenu}
}

// revoir relit la rediffusion de l'essai noté, si elle est encore au dossier.
func (a *Application) revoir(e defi.Essai) (string, error) {
	r, err := a.rediff.Lire(e.Rediffusion)
	if e.Rediffusion == "" || err != nil {
		return a.texte("defi.rediffusion_effacee"), nil
	}
	return a.regarder(rediffusion.Fiche{Fichier: e.Rediffusion, Rediffusion: r})
}
