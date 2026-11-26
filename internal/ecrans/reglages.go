package ecrans

import (
	"fmt"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

// Mise en page des écrans de réglages.
const (
	colTitreReglages = 30
	colReglages      = 10
	ligneAideReglage = 22
	lignesTouches    = 13 // les 25 actions sur deux colonnes
	colTouches2      = 42
)

// reglages affiche le menu des réglages du remaster : langue, difficulté, touches,
// affichage, détails, animations, filtre cathodique, règles, volumes de la musique et des
// bruitages (9 et 0). Chaque choix est enregistré tout de
// suite ; il s'applique aussitôt, sauf l'affichage, choisi au lancement du programme.
func (a *Application) reglages() error {
	for !a.quitter {
		e := a.e
		e.ClrScr()
		a.titreReglages()
		touches := a.texte("reglages.touches_origine")
		if !a.r.TouchesDOrigine() {
			touches = a.texte("reglages.touches_modifiees")
		}
		lignes := [][2]string{
			{a.texte("reglages.langue"), a.texte("langue.nom")},
			{a.texte("reglages.difficulte"), a.texte(langue.Cle("difficulte." + a.r.Difficulte))},
			{a.texte("reglages.touches"), touches},
			{a.texte("reglages.affichage"), a.texte(langue.Cle("affichage." + a.r.Affichage))},
			{a.texte("reglages.details"), a.texte(cleOuiNon(a.r.Details))},
			{a.texte("reglages.animations"), a.texte(langue.Cle("animations." + a.r.Animations))},
			{a.texte("reglages.cathodique"), a.texte(cleOuiNon(a.r.Cathodique))},
			{a.texte("reglages.regles"), a.texte(langue.Cle("regles." + a.r.Regles))},
			{a.texte("reglages.musique"), fmt.Sprintf("%d %%", a.r.VolumeMusique)},
			{a.texte("reglages.bruitages"), fmt.Sprintf("%d %%", a.r.VolumeBruitages)},
		}
		for i, l := range lignes {
			e.GotoXY(colReglages, 7+i+i/2) // dix réglages, par paires, au-dessus de la ligne d'aide
			e.Ecrire(fmt.Sprintf("%d   %-14s: %s", (i+1)%10, l[0], l[1]))
		}
		a.aideReglages("reglages.aide")
		var err error
		switch a.touche().Car {
		case '1':
			err = a.reglerLangue()
		case '2':
			err = a.reglerDifficulte()
		case '3':
			err = a.reglerTouches()
		case '4':
			err = a.reglerAffichage()
		case '5': // bascule : infos détaillées du panneau de la fenêtre
			r := a.r
			r.Details = !r.Details
			err = a.enregistrer(r)
		case '6': // les niveaux d'animation, l'un après l'autre
			r := a.r
			r.Animations = suivant(reglages.NiveauxAnimations, r.Animations)
			err = a.enregistrer(r)
		case '7':
			r := a.r
			r.Cathodique = !r.Cathodique
			err = a.enregistrer(r)
		case '8':
			err = a.basculerRegles()
		case '9':
			r := a.r
			r.VolumeMusique = reglages.VolumeSuivant(r.VolumeMusique)
			err = a.enregistrer(r)
		case '0':
			r := a.r
			r.VolumeBruitages = reglages.VolumeSuivant(r.VolumeBruitages)
			err = a.enregistrer(r)
		default:
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// basculerRegles passe de Remaster à Origine 1986 et inversement ; comme pour la
// difficulté, la table des scores des nouvelles règles est lue d'abord.
func (a *Application) basculerRegles() error {
	r := a.r
	r.Regles = reglages.ReglesOrigine
	if !a.r.Remaster() {
		r.Regles = reglages.ReglesRemaster
	}
	t, err := scores.Charger(scores.CheminPour(a.chemin, r.CodeScores()))
	if err != nil {
		a.aideReglages("reglages.scores_illisibles")
		a.e.GotoXY(65, Lignes)
		a.encore()
		return nil
	}
	a.table = t
	return a.enregistrer(r)
}

// suivant : le code qui suit c dans codes, en revenant au premier.
func suivant(codes []string, c string) string {
	for i, x := range codes {
		if x == c {
			return codes[(i+1)%len(codes)]
		}
	}
	return codes[0]
}

func cleOuiNon(oui bool) langue.Cle {
	if oui {
		return "details.oui"
	}
	return "details.non"
}

func (a *Application) titreReglages() {
	a.e.GotoXY(colTitreReglages, 5)
	a.e.Ecrire(a.texte("reglages.titre"))
}

func (a *Application) aideReglages(cle langue.Cle) {
	a.e.GotoXY(colReglages, ligneAideReglage)
	a.e.Ecrire(a.texte(cle))
	a.e.ClrEol()
}

func marque(choisi bool) string {
	if choisi {
		return "►"
	}
	return " "
}

// enregistrer applique de nouveaux réglages et les écrit.
func (a *Application) enregistrer(r reglages.Reglages) error {
	a.r = r
	return r.Enregistrer(a.cheminReglages)
}

func (a *Application) reglerLangue() error {
	e := a.e
	e.ClrScr()
	a.titreReglages()
	e.GotoXY(colReglages, 8)
	e.Ecrire(a.texte("reglages.langue"))
	for i, code := range langue.Langues {
		cat, err := langue.Charger(code)
		if err != nil {
			return err
		}
		e.GotoXY(colReglages+2, 10+i)
		e.Ecrire(fmt.Sprintf("%s %d  %s", marque(code == a.texte("langue.code")), i+1, cat.Texte("langue.nom")))
	}
	a.aideReglages("reglages.aide")
	i := int(a.touche().Car - '1')
	if i < 0 || i >= len(langue.Langues) {
		return nil
	}
	cat, err := langue.Charger(langue.Langues[i])
	if err != nil {
		return err
	}
	a.cat = cat
	r := a.r
	r.Langue = langue.Langues[i]
	return a.enregistrer(r)
}

// reglerAffichage choisit l'affichage du prochain lancement (cmd/moria le lit au démarrage).
func (a *Application) reglerAffichage() error {
	e := a.e
	e.ClrScr()
	a.titreReglages()
	e.GotoXY(colReglages, 8)
	e.Ecrire(a.texte("reglages.affichage"))
	for i, code := range reglages.Affichages {
		e.GotoXY(colReglages+2, 10+i)
		e.Ecrire(fmt.Sprintf("%s %d  %s", marque(code == a.r.Affichage), i+1,
			a.texte(langue.Cle("affichage."+code))))
	}
	a.aideReglages("reglages.aide")
	i := int(a.touche().Car - '1')
	if i < 0 || i >= len(reglages.Affichages) {
		return nil
	}
	r := a.r
	r.Affichage = reglages.Affichages[i]
	if err := a.enregistrer(r); err != nil {
		return err
	}
	a.aideReglages("reglages.affichage_prochain")
	e.GotoXY(65, Lignes)
	a.encore()
	return nil
}

func (a *Application) reglerDifficulte() error {
	e := a.e
	e.ClrScr()
	a.titreReglages()
	e.GotoXY(colReglages, 8)
	e.Ecrire(a.texte("reglages.difficulte"))
	for i, code := range reglages.Difficultes {
		e.GotoXY(colReglages+2, 10+i)
		e.Ecrire(fmt.Sprintf("%s %d  %s", marque(code == a.r.Difficulte), i+1,
			a.texte(langue.Cle("difficulte."+code))))
	}
	usure := len(reglages.Difficultes) + 1
	e.GotoXY(colReglages+2, 10+len(reglages.Difficultes))
	e.Ecrire(fmt.Sprintf("  %d  %s : %s", usure, a.texte("reglages.usure"), a.texte(cleOuiNon(!a.r.SansUsure))))
	a.ecrireLeviers(a.r.DifficulteDeJeu(), -1, 16)
	a.aideReglages("reglages.aide")
	i := int(a.touche().Car - '1')
	if i == usure-1 { // bascule : l'usure de l'équipement du remaster
		r := a.r
		r.SansUsure = !r.SansUsure
		return a.enregistrer(r)
	}
	if i < 0 || i >= len(reglages.Difficultes) {
		return nil
	}
	r := a.r
	r.Difficulte = reglages.Difficultes[i]
	// La table de la nouvelle difficulté est lue avant d'enregistrer le choix : illisible,
	// elle est signalée et la difficulté ne change pas (le jeu doit pouvoir redémarrer).
	t, err := scores.Charger(scores.CheminPour(a.chemin, r.CodeScores()))
	if err != nil {
		e.GotoXY(colReglages, ligneAideReglage)
		e.Ecrire(a.texte("reglages.scores_illisibles"))
		e.ClrEol()
		e.GotoXY(65, Lignes)
		a.encore()
		return nil
	}
	a.table = t
	if err := a.enregistrer(r); err != nil {
		return err
	}
	if r.Difficulte == reglages.DifficultePerso {
		return a.reglerPerso()
	}
	return nil
}

// leviers : clé du libellé et accès à chaque levier de jeu.Difficulte, dans l'ordre du menu.
var leviers = []struct {
	cle   langue.Cle
	champ func(*jeu.Difficulte) *int
}{
	{"levier.apparitions", func(d *jeu.Difficulte) *int { return &d.Apparitions }},
	{"levier.degats", func(d *jeu.Difficulte) *int { return &d.Degats }},
	{"levier.nourriture", func(d *jeu.Difficulte) *int { return &d.Nourriture }},
	{"levier.regeneration", func(d *jeu.Difficulte) *int { return &d.Regeneration }},
}

func (a *Application) ecrireLeviers(d jeu.Difficulte, choisi, y int) {
	for i, l := range leviers {
		a.e.GotoXY(colReglages+2, y+i)
		a.e.Ecrire(fmt.Sprintf("%s %d  %-26s %3d %%", marque(i == choisi), i+1, a.texte(l.cle), *l.champ(&d)))
		a.e.ClrEol()
	}
}

// reglerPerso règle les leviers de la difficulté personnalisée : 1 à 4 choisit un levier,
// + et - (ou les flèches) le changent d'un pas, une autre touche revient.
func (a *Application) reglerPerso() error {
	choisi := 0
	for !a.quitter {
		e := a.e
		e.ClrScr()
		a.titreReglages()
		e.GotoXY(colReglages, 8)
		e.Ecrire(a.texte("difficulte.perso"))
		a.ecrireLeviers(a.r.Perso, choisi, 10)
		a.aideReglages("reglages.aide_perso")
		k := a.touche()
		pas := 0
		switch {
		case k.Car >= '1' && int(k.Car-'1') < len(leviers):
			choisi = int(k.Car - '1')
		case k.Car == '+' || k.Speciale == FlecheDroite || k.Speciale == FlecheHaut:
			pas = jeu.DifficultePas
		case k.Car == '-' || k.Speciale == FlecheGauche || k.Speciale == FlecheBas:
			pas = -jeu.DifficultePas
		default:
			return nil
		}
		if pas == 0 {
			continue
		}
		r := a.r
		v := leviers[choisi].champ(&r.Perso)
		*v = min(max(*v+pas, jeu.DifficulteMin), jeu.DifficulteMax)
		if err := a.enregistrer(r); err != nil {
			return err
		}
	}
	return nil
}

// reglerTouches : une lettre (a, b, …) choisit la commande, puis la touche pressée devient
// la sienne si elle est libre ; 0 rétablit les touches d'origine ; Échap ou Entrée revient.
func (a *Application) reglerTouches() error {
	refus := false
	for !a.quitter {
		a.ecranTouches()
		if refus {
			a.e.GotoXY(colReglages, ligneAideReglage-1)
			a.e.Ecrire(a.texte("reglages.touche_refusee"))
			refus = false
		}
		k := a.touche()
		i := int(k.Car - 'a')
		switch {
		case k.Speciale == Echap || k.Speciale == Entree:
			return nil
		case k.Car == '0':
			r := a.r
			r.Touches = nil
			if err := a.enregistrer(r); err != nil {
				return err
			}
		case k.Speciale == Aucune && i >= 0 && i < len(reglages.Actions):
			ok, err := a.changerTouche(reglages.Actions[i].Nom)
			if err != nil {
				return err
			}
			refus = !ok
		}
	}
	return nil
}

func (a *Application) ecranTouches() {
	e := a.e
	e.ClrScr()
	a.titreReglages()
	for i, act := range reglages.Actions {
		e.GotoXY(3+(i/lignesTouches)*colTouches2, 7+i%lignesTouches)
		e.Ecrire(fmt.Sprintf("%c   %-24s %c", 'a'+i, a.texte(langue.Cle("action."+act.Nom)), a.r.Touche(act.Nom)))
	}
	a.aideReglages("reglages.aide_touches")
}

// changerTouche demande la nouvelle touche d'une action ; faux si elle est prise ou réservée.
func (a *Application) changerTouche(action string) (bool, error) {
	a.e.GotoXY(colReglages, ligneAideReglage)
	a.e.Ecrire(a.texte("reglages.nouvelle_touche") + a.texte(langue.Cle("action."+action)) + " : ")
	a.e.ClrEol()
	k := a.touche()
	if k.Speciale == Echap || a.quitter {
		return true, nil
	}
	r, ok := a.r.AvecTouche(action, k.Car)
	if !ok || k.Speciale != Aucune {
		return false, nil
	}
	return true, a.enregistrer(r)
}
