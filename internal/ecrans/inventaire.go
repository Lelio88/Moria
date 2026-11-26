package ecrans

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// Inventaire : l'écran « i ». Le terminal y montre la liste de l'original (0x5FD2, pages de
// 24 lignes) ; la fenêtre, qui trouve un Inventaire joint à l'écran, dessine à la place le
// personnage (sa Poupee), ses emplacements d'équipement et le sac, où l'on glisse les objets.
//
// Choix non évident : un geste à la souris rejoue les touches du clavier (executer, comme
// le menu des clics) : glisser une armure sur le personnage, c'est « revêtir » puis sa
// lettre ; la partie refuse ce qui ne se peut pas, avec le message de l'original, et
// chaque geste coûte le tour qu'il coûte au clavier. Une question posée par la partie
// (lire un parchemin d'identification…) ferme l'écran : la partie la pose sur la carte.
//
// Invariant : comme le Panneau, un Inventaire joint à un écran n'est plus modifié.

// Poupee : ce que le personnage porte, pour le dessiner (race, arme en main, armure, heaume,
// cape, gantelets). Race 0 : le mode Origine, sans race.
type Poupee struct {
	Race                    int
	Arme, Armure            int // types d'objets (0 : rien)
	Heaume, Cape, Gantelets bool
}

// Inventaire est ce que la fenêtre dessine pour l'écran d'inventaire.
type Inventaire struct {
	Poupee     Poupee
	Sac        []LigneObjet
	Equipement []LigneObjet // comme Panneau.Equipement
	Message    string       // la ligne de messages après le dernier geste
	Titres     TitresInventaire
	Menu       *Menu
	Question   bool // la partie attend un objet : un clic y répond, les gestes sont coupés
	// Remaster : l'objet choisi au clavier (rang dans Sac, -1 : aucun), ses actions dans
	// l'ordre de leurs touches (la première : Entrée), et la barre d'état du héros.
	Choix   int
	Actions []string
	Etat    string
	// Lot et Animations : les objets utilisés par le dernier geste (AnimObjet), numérotés
	// comme les lots du panneau, pour que la fenêtre les fasse entendre une seule fois.
	Lot        int
	Animations []Animation
}

// TitresInventaire : libellés traduits de l'écran.
type TitresInventaire struct {
	Titre, Sac, Equipement, Sol, Aide string
}

// ColonnesSacInventaire : colonnes de la grille du sac dans la fenêtre (Remaster) ; les
// flèches s'y déplacent d'une case ou d'une ligne.
const ColonnesSacInventaire = 6

// Cibles d'un objet glissé (Touche.Rang d'une touche Glisser).
const (
	CibleCorps = iota + 1 // le personnage ou un emplacement : équiper, boire, manger, lire
	CibleSac              // le sac : enlever ce qu'on porte
	CibleSol              // la zone « abandonner » : laisser l'objet
)

// AvecInventaire joint l'inventaire à l'écran (effacé par ClrScr).
func (e *Ecran) AvecInventaire(i *Inventaire) { e.inventaire = i }

// Inventaire renvoie l'inventaire joint à l'écran, ou nil.
func (e *Ecran) Inventaire() *Inventaire { return e.inventaire }

// poupee : ce que porte le héros.
func (v *vuePartie) poupee() Poupee {
	eq := v.p.Equipement()
	pp := Poupee{Race: int(v.p.Joueur.Race), Heaume: eq.Heaume != nil, Cape: eq.Cape != nil,
		Gantelets: eq.Gantelets != nil}
	if eq.Arme != nil {
		pp.Arme = eq.Arme.Type
	}
	if eq.Armure != nil {
		pp.Armure = eq.Armure.Type
	}
	return pp
}

// inventaire reproduit 0x5FD2 : « a/   une ration alimentaire », pages de 24 lignes.
// Correction de regles/06 O2 : le saut de page met « -- encore -- » en bas à droite. Dans
// la fenêtre, le même écran porte l'Inventaire où l'on glisse les objets.
func (v *vuePartie) inventaire() {
	if len(v.p.Sac()) == 0 {
		v.effacerMessage()
		v.ajouter(v.a.texte(langue.Msg(msgSacVide)))
		return
	}
	if v.a.r.Remaster() {
		v.inventaireRemaster()
		return
	}
	page := 0
	var menu *Menu
	for !v.a.quitter && len(v.p.Sac()) > 0 {
		sac := v.p.Sac()
		pages := (len(sac) + Lignes - 2) / (Lignes - 1)
		page = min(page, pages-1)
		v.pageInventaire(page, menu)
		k := v.a.touche()
		if menu != nil {
			menu = nil
			fermer := v.choixMenuInventaire(k)
			if _, fini := v.p.Terminee(); fermer || fini {
				break
			}
			continue
		}
		fermer := false
		switch {
		case k.Speciale == Echap || k.Speciale == Fermeture:
			fermer = true
		case k.Speciale == Aucune && k.Car == ' ':
			if page++; page >= pages {
				fermer = true
			}
		case k.Speciale == ClicObjet:
			menu, fermer = v.clicInventaire(k.Car)
		case k.Speciale == Glisser && v.p.Question() == jeu.AucuneQuestion:
			v.glisser(k.Car, k.Rang)
			fermer = v.p.Question() != jeu.AucuneQuestion
		}
		if _, fini := v.p.Terminee(); fermer || fini {
			break
		}
	}
	v.a.e.ClrScr()
}

// pageInventaire écrit la page de l'original et joint l'Inventaire de la fenêtre.
func (v *vuePartie) pageInventaire(page int, menu *Menu) { v.pageInventaireChoix(page, menu, -1) }

// pageInventaireChoix : la page, avec l'objet choisi au clavier (Remaster) et ses actions.
func (v *vuePartie) pageInventaireChoix(page int, menu *Menu, choix int) {
	e := v.a.e
	e.ClrScr()
	sac := v.p.Sac()
	debut := page * (Lignes - 1)
	for i := debut; i < len(sac) && i < debut+Lignes-1; i++ {
		e.GotoXY(1, i-debut+1)
		e.Ecrire(fmt.Sprintf("%2c/  %s", jeu.LettreDuSac(i+1), v.designation(sac[i])))
	}
	e.GotoXY(65, Lignes)
	v.a.msg(msgEncore)
	e.ClrEol()
	pn := v.panneau()
	t := v.a.texte
	lot, objets := v.objetsUtilises()
	e.AvecInventaire(&Inventaire{Poupee: v.poupee(), Sac: pn.Sac, Equipement: pn.Equipement,
		Lot: lot, Animations: objets,
		Message: strings.TrimSpace(string(v.message[min(v.debutMessage, len(v.message)):])),
		Titres: TitresInventaire{Titre: t("inventaire.titre"), Sac: pn.Titres.Sac,
			Equipement: pn.Titres.Equipement, Sol: t("inventaire.sol"), Aide: v.aideInventaire()},
		Menu: menu, Question: v.p.Question() != jeu.AucuneQuestion,
		Choix: choix, Actions: v.libellesActions(choix), Etat: v.ligneEtat()})
}

// clicInventaire : pendant une question d'objet, le clic y répond et ferme l'écran ; sinon
// il ouvre le menu des actions de l'objet.
func (v *vuePartie) clicInventaire(l rune) (*Menu, bool) {
	switch v.p.Question() {
	case jeu.QuestionObjet, jeu.QuestionAbandonForce:
		v.jouer(jeu.Commande{Type: jeu.CmdRepondre, Lettre: l})
		return nil, true
	case jeu.AucuneQuestion:
	default:
		return nil, false
	}
	o := v.objetDe(l)
	if o == nil {
		return nil, false
	}
	return v.menuDe(o, l), false
}

// choixMenuInventaire joue l'entrée choisie du menu ouvert ; vrai si l'écran doit se fermer.
func (v *vuePartie) choixMenuInventaire(k Touche) bool {
	inv := v.a.e.Inventaire()
	if inv == nil || inv.Menu == nil {
		return false
	}
	o := v.objetDe(inv.Menu.Lettre)
	if o == nil {
		return false
	}
	actions := v.actionsPour(o)
	switch {
	case k.Speciale == ClicMenu && k.Rang >= 0 && k.Rang < len(actions):
		v.executer(actions[k.Rang], o)
	case k.Speciale == Aucune && k.Car >= '1' && int(k.Car-'1') < len(actions):
		v.executer(actions[k.Car-'1'], o)
	default:
		return false
	}
	return v.p.Question() != jeu.AucuneQuestion
}

// glisser joue le geste « objet de lettre l lâché sur la cible ».
func (v *vuePartie) glisser(l rune, cible int) {
	o := v.objetDe(l)
	if o == nil {
		return
	}
	if action := v.actionGlissee(o, cible); action != "" {
		v.executer(action, o)
	}
}

// actionGlissee : l'action du clavier qu'un geste représente, ou "" s'il n'en est aucune.
func (v *vuePartie) actionGlissee(o *jeu.Objet, cible int) string {
	porte := v.porte(o)
	switch cible {
	case CibleSol:
		return "laisser"
	case CibleSac:
		switch {
		case porte && o.Categorie == jeu.CatArmure:
			return "enlever"
		case porte && o.Categorie == jeu.CatAnneau:
			return "oter_anneau"
		}
	case CibleCorps:
		if porte {
			return ""
		}
		return map[jeu.Categorie]string{jeu.CatArme: "brandir", jeu.CatArmure: "revetir",
			jeu.CatAnneau: "enfiler", jeu.CatPotion: "boire", jeu.CatParchemin: "lire",
			jeu.CatNourriture: "manger"}[o.Categorie]
	}
	return ""
}

// objetsUtilises retire des événements en attente les objets utilisés depuis l'inventaire
// et en fait un lot d'animations (AnimObjet) : la fenêtre les fait entendre sur-le-champ,
// la carte ne les rejouera pas. Sans objet utilisé, le lot est celui de la carte.
func (v *vuePartie) objetsUtilises() (int, []Animation) {
	var objets []Animation
	reste := v.evenements[:0]
	for _, e := range v.evenements {
		if e.Type == jeu.EvObjet {
			objets = append(objets, Animation{Genre: AnimObjet, Valeur: e.Valeur, TypeObjet: e.TypeObjet})
			continue
		}
		reste = append(reste, e)
	}
	v.evenements = reste
	if len(objets) > 0 {
		v.nouveauLot()
	}
	return v.lot, objets
}

// inventaireRemaster : l'inventaire du Remaster, au clavier comme à la souris. Les flèches
// ou les touches de déplacement choisissent un objet du sac ; Entrée ou « agir » joue sa
// première action, 1 à 9 les autres ; un clic choisit l'objet, un glissé reste un geste ;
// « inventaire » ou Échap referment. Chaque action rejoue les touches de l'original
// (executer) : une question posée par la partie (direction d'un lancer…) ferme l'écran.
func (v *vuePartie) inventaireRemaster() {
	choix := 0
	for !v.a.quitter && len(v.p.Sac()) > 0 {
		sac := v.p.Sac()
		choix = min(max(choix, 0), len(sac)-1)
		v.pageInventaireChoix(0, nil, choix)
		k := v.a.touche()
		o := sac[choix]
		actions := v.actionsPour(o)
		action, estAction := "", false
		if k.Speciale == Aucune {
			action, estAction = v.a.r.ActionDe(k.Car)
		}
		fermer := false
		switch {
		case k.Speciale == Echap || k.Speciale == Fermeture || estAction && action == "inventaire":
			fermer = true
		case k.Speciale == FlecheGauche || estAction && action == "pas_gauche":
			choix--
		case k.Speciale == FlecheDroite || estAction && action == "pas_droite":
			choix++
		case k.Speciale == FlecheHaut || estAction && action == "avancer":
			if choix >= ColonnesSacInventaire {
				choix -= ColonnesSacInventaire
			}
		case k.Speciale == FlecheBas || estAction && action == "reculer":
			if choix+ColonnesSacInventaire < len(sac) {
				choix += ColonnesSacInventaire
			}
		case k.Speciale == Entree || estAction && action == "agir":
			v.executer(actions[0], o)
			fermer = v.p.Question() != jeu.AucuneQuestion
		case k.Speciale == Aucune && k.Car >= '1' && int(k.Car-'1') < len(actions):
			v.executer(actions[k.Car-'1'], o)
			fermer = v.p.Question() != jeu.AucuneQuestion
		case k.Speciale == ClicMenu && k.Rang >= 0 && k.Rang < len(actions): // une action cliquée
			v.executer(actions[k.Rang], o)
			fermer = v.p.Question() != jeu.AucuneQuestion
		case k.Speciale == ClicObjet:
			if v.p.Question() != jeu.AucuneQuestion {
				_, fermer = v.clicInventaire(k.Car)
			} else if i := int(k.Car - 'a'); i >= 0 && i < len(sac) {
				choix = i
			}
		case k.Speciale == Glisser && v.p.Question() == jeu.AucuneQuestion:
			v.glisser(k.Car, k.Rang)
			fermer = v.p.Question() != jeu.AucuneQuestion
		}
		if _, fini := v.p.Terminee(); fermer || fini {
			break
		}
	}
	v.a.e.ClrScr()
}

// libellesActions : les actions de l'objet de rang choix, avec leur touche (Entrée pour la
// première, puis 2, 3…) ; rien hors du Remaster ou sans choix.
func (v *vuePartie) libellesActions(choix int) []string {
	sac := v.p.Sac()
	if choix < 0 || choix >= len(sac) {
		return nil
	}
	var out []string
	for i, a := range v.actionsPour(sac[choix]) {
		touche := fmt.Sprint(i + 1)
		if i == 0 {
			touche = v.a.texte("inventaire.entree")
		}
		out = append(out, fmt.Sprintf("%-7s %s", touche, v.a.texte(langue.Cle("action."+a))))
	}
	return out
}

// aideInventaire : la ligne d'aide de l'inventaire (celle du Remaster nomme ses touches).
func (v *vuePartie) aideInventaire() string {
	if !v.a.r.Remaster() {
		return v.a.texte("inventaire.aide")
	}
	return fmt.Sprintf(v.a.texte("inventaire.aide_remaster"), strings.ToUpper(string(v.a.r.Touche("inventaire"))))
}
