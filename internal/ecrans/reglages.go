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

// reglageMenu : une ligne du menu des réglages, son libellé, sa valeur et ce qu'elle fait.
type reglageMenu struct {
	libelle, valeur string
	regler          func() error
}

// reglages affiche le menu des réglages. En Remaster : langue, difficulté, touches,
// affichage, détails, animations, filtre cathodique, volumes de la musique et des
// bruitages. En Origine 1986, le jeu de 1986 sans ajout : touches et affichage seulement.
// Chaque choix est enregistré tout de suite ; il s'applique aussitôt, sauf l'affichage,
// choisi au lancement du programme.
func (a *Application) reglages() error {
	for !a.quitter {
		e := a.e
		e.ClrScr()
		a.titreReglages()
		lignes := a.lignesReglages()
		for i, l := range lignes {
			e.GotoXY(colReglages, 7+i+i/2) // par paires, au-dessus de la ligne d'aide
			e.Ecrire(fmt.Sprintf("%d   %-14s: %s", (i+1)%10, l.libelle, l.valeur))
		}
		a.aideReglages("reglages.aide")
		k := a.touche()
		i := int(k.Car - '1')
		if k.Car == '0' {
			i = 9
		}
		if k.Speciale != Aucune || i < 0 || i >= len(lignes) {
			return nil
		}
		if err := lignes[i].regler(); err != nil {
			return err
		}
	}
	return nil
}

// lignesReglages : les réglages proposés dans les règles de la séance.
func (a *Application) lignesReglages() []reglageMenu {
	touches := a.texte("reglages.touches_origine")
	if !a.r.TouchesDOrigine() {
		touches = a.texte("reglages.touches_modifiees")
	}
	lTouches := reglageMenu{a.texte("reglages.touches"), touches, a.reglerTouches}
	lAffichage := reglageMenu{a.texte("reglages.affichage"), a.texte(langue.Cle("affichage." + a.r.Affichage)),
		a.reglerAffichage}
	if !a.r.Remaster() {
		return []reglageMenu{lTouches, lAffichage}
	}
	basculer := func(f func(*reglages.Reglages)) func() error {
		return func() error {
			r := a.r
			f(&r)
			return a.enregistrer(r)
		}
	}
	return []reglageMenu{
		{a.texte("reglages.langue"), a.texte("langue.nom"), a.reglerLangue},
		{a.texte("reglages.difficulte"), a.texte(langue.Cle("difficulte." + a.r.Difficulte)), a.reglerDifficulte},
		lTouches,
		lAffichage,
		{a.texte("reglages.details"), a.texte(cleOuiNon(a.r.Details)),
			basculer(func(r *reglages.Reglages) { r.Details = !r.Details })},
		{a.texte("reglages.animations"), a.texte(langue.Cle("animations." + a.r.Animations)),
			basculer(func(r *reglages.Reglages) { r.Animations = suivant(reglages.NiveauxAnimations, r.Animations) })},
		{a.texte("reglages.cathodique"), a.texte(cleOuiNon(a.r.Cathodique)),
			basculer(func(r *reglages.Reglages) { r.Cathodique = !r.Cathodique })},
		{a.texte("reglages.musique"), fmt.Sprintf("%d %%", a.r.VolumeMusique),
			basculer(func(r *reglages.Reglages) { r.VolumeMusique = reglages.VolumeSuivant(r.VolumeMusique) })},
		{a.texte("reglages.bruitages"), fmt.Sprintf("%d %%", a.r.VolumeBruitages),
			basculer(func(r *reglages.Reglages) { r.VolumeBruitages = reglages.VolumeSuivant(r.VolumeBruitages) })},
		{a.texte("reglages.tutoriel"), a.texte(cleTutoriel(a.r.TutorielVu)),
			basculer(func(r *reglages.Reglages) { r.TutorielVu = !r.TutorielVu })},
	}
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
// la sienne si elle est libre ; 0 rétablit les touches par défaut ; Échap ou Entrée revient.
// Les commandes sont celles des règles en cours (reglages.Actions ou ActionsRemaster).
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
			if err := a.enregistrer(a.r.SansTouchesChangees()); err != nil {
				return err
			}
		case k.Speciale == Aucune && i >= 0 && i < len(a.r.ActionsDuJeu()):
			ok, err := a.changerTouche(a.r.ActionsDuJeu()[i].Nom)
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
	for i, act := range a.r.ActionsDuJeu() {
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
