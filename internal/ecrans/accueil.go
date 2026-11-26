package ecrans

import "github.com/Lelio88/moria/internal/langue"

// Menus du Remaster (menu d'accueil, pause) : une liste d'entrées que la fenêtre dessine en
// grand sur une scène animée (le menu d'accueil) ou sur la partie figée (la pause). Le
// terminal joue l'Origine 1986 et garde le menu d'origine (0xF841).
//
// Choix non évidents :
//   - Les écrans tiennent le choix (flèches ↑ ↓, Entrée) ; un clic sur une entrée arrive en
//     ClicMenu (Rang : l'entrée) et la valide. Les lettres du menu d'origine (E S J F…)
//     restent valables au menu d'accueil, comme des raccourcis.
//   - L'écran porte aussi son texte d'origine (menu() de l'original au menu d'accueil) : un
//     affichage qui ignore l'Accueil montre encore un menu jouable.
//
// Invariant : comme le Panneau, un Accueil joint à un écran n'est plus modifié.

// Accueil : un menu du Remaster, vu par la fenêtre.
type Accueil struct {
	Titre, SousTitre string
	Entrees          []string
	Choix            int    // entrée en évidence
	Aide             string // rappel des touches
	SurPartie        bool   // la pause : la vue de la partie, figée, derrière le menu
}

// AvecAccueil joint un menu du Remaster à l'écran (effacé par ClrScr).
func (e *Ecran) AvecAccueil(a *Accueil) { e.accueil = a }

// Accueil renvoie le menu joint à l'écran, ou nil.
func (e *Ecran) Accueil() *Accueil { return e.accueil }

// entreeAccueil : une entrée du menu d'accueil du Remaster et la lettre d'origine qu'elle
// rejoue.
type entreeAccueil struct {
	libelle, lettre langue.Cle
}

// entreesAccueil : les entrées du menu d'accueil, selon ce que la séance permet.
func (a *Application) entreesAccueil() []entreeAccueil {
	out := []entreeAccueil{{"accueil.jouer", "touche.menu.jouer"}}
	if a.rediff != "" {
		out = append(out, entreeAccueil{"accueil.defi", "touche.menu.defi"},
			entreeAccueil{"accueil.rediffusions", "touche.menu.rediffusions"})
	}
	out = append(out, entreeAccueil{"accueil.scores", "touche.menu.scores"})
	if a.cheminReglages != "" {
		out = append(out, entreeAccueil{"accueil.reglages", "touche.menu.reglages"})
	}
	return append(out, entreeAccueil{"accueil.manuel", "touche.menu.explications"},
		entreeAccueil{"accueil.credits", "touche.menu.credits"}, entreeAccueil{"accueil.quitter", "touche.menu.finir"})
}

// toucheAccueil : le menu d'accueil du Remaster ; rend la touche d'origine de l'entrée
// choisie (Lancer la traite comme au menu d'origine), ou Fermeture.
func (a *Application) toucheAccueil() Touche {
	entrees := a.entreesAccueil()
	libelles := make([]string, len(entrees))
	for i, e := range entrees {
		libelles[i] = a.texte(e.libelle)
	}
	acc := Accueil{Titre: a.texte("accueil.titre"), SousTitre: a.texte("accueil.sous_titre"),
		Entrees: libelles, Aide: a.texte("accueil.aide")}
	i, k := a.choisirAccueil(acc, a.menu, func(k Touche) bool {
		for _, e := range entrees {
			if a.estLettre(k, e.lettre) {
				return true
			}
		}
		return false
	})
	if i < 0 {
		return k
	}
	return Touche{Car: []rune(a.texte(entrees[i].lettre))[0]}
}

// choisirAccueil montre le menu jusqu'à un choix : il rend l'entrée choisie (Entrée, clic),
// ou -1 et la touche qui l'a quitté (Échap, Fermeture, ou une touche que raccourci accepte).
// fond écrit le texte de l'écran, sous le menu (ce que montre un affichage sans Accueil).
func (a *Application) choisirAccueil(acc Accueil, fond func(), raccourci func(Touche) bool) (int, Touche) {
	for !a.quitter {
		fond()
		vu := acc
		a.e.AvecAccueil(&vu)
		k := a.touche()
		switch {
		case k.Speciale == Fermeture || k.Speciale == Echap:
			return -1, k
		case k.Speciale == FlecheHaut:
			acc.Choix = (acc.Choix + len(acc.Entrees) - 1) % len(acc.Entrees)
		case k.Speciale == FlecheBas:
			acc.Choix = (acc.Choix + 1) % len(acc.Entrees)
		case k.Speciale == Entree:
			return acc.Choix, k
		case k.Speciale == ClicMenu && k.Rang >= 0 && k.Rang < len(acc.Entrees):
			return k.Rang, k
		case raccourci != nil && raccourci(k):
			return -1, k
		}
	}
	return -1, Touche{Speciale: Fermeture}
}
