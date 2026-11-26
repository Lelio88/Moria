package ecrans

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/rediffusion"
	"github.com/Lelio88/moria/internal/scores"
)

// Rediffusions : la liste des parties enregistrées (internal/rediffusion) et leur lecture.
// Une rediffusion se relit dans une vue de partie ordinaire, alimentée par les commandes
// enregistrées au lieu des touches : la carte, le panneau, les animations et les sons sont
// ceux de la partie jouée. La lecture avance seule (ConsoleMinutee) ; Espace la met en
// pause, + et - changent la vitesse, → avance d'une commande en pause, F met en favori,
// Échap l'arrête.

// Lecture : délai entre deux commandes à la vitesse ×1, vitesse maximale, et lignes de la
// liste par page.
const (
	delaiLecture  = 400 * time.Millisecond
	vitesseMax    = 8
	lignesParPage = 14
	ligneListe    = 5 // première ligne de la liste
)

// AvecRediffusions active l'enregistrement de chaque partie dans le dossier, l'écran des
// rediffusions et le défi du jour (journal dans cheminDefis). maintenant donne la date et
// l'heure : l'horloge dans cmd/moria, une date fixe dans les tests.
func (a *Application) AvecRediffusions(dossier, cheminDefis string, maintenant func() time.Time) {
	a.rediff = rediffusion.Dossier(dossier)
	a.cheminDefis = cheminDefis
	a.maintenant = maintenant
	a.verdicts = map[string]rediffusion.Verdict{}
}

// enregistrement commence l'enregistrement d'une partie (nil sans dossier des rediffusions).
func (a *Application) enregistrement(graine, graineAffichage uint32, c jeu.Creation) *rediffusion.Rediffusion {
	if a.rediff == "" {
		return nil
	}
	return rediffusion.Nouvelle(graine, graineAffichage, c, a.maintenant().Format("2006-01-02 15:04:05"))
}

// toucheAvant montre l'écran et attend une touche au plus d ; faux si le délai s'écoule (ou
// tout de suite, si la console ne sait pas attendre).
func (a *Application) toucheAvant(d time.Duration) (Touche, bool) {
	a.appliquerRendu()
	a.console.Montrer(a.e)
	cm, ok := a.console.(ConsoleMinutee)
	if !ok {
		return Touche{}, false
	}
	k, ok := cm.ToucheAvant(d)
	if ok && k.Speciale == Fermeture {
		a.quitter = true
	}
	return k, ok
}

// verdict vérifie une rediffusion (une fois par fichier : rejouer coûte quelques
// millisecondes par millier de commandes).
func (a *Application) verdict(f rediffusion.Fiche) rediffusion.Verdict {
	cle := f.Fichier + "|" + f.Date + "|" + strconv.Itoa(len(f.Coups))
	v, ok := a.verdicts[cle]
	if !ok {
		v = f.Verifier()
		a.verdicts[cle] = v
	}
	return v
}

// fichesDesRegles : les rediffusions jouées dans les règles de la séance (un héros avec
// race et classe a joué le Remaster) ; les autres se relisent dans l'autre affichage.
func (a *Application) fichesDesRegles(fiches []rediffusion.Fiche) []rediffusion.Fiche {
	var out []rediffusion.Fiche
	for _, f := range fiches {
		if f.Creation().Remaster() == a.r.Remaster() {
			out = append(out, f)
		}
	}
	return out
}

// rediffusions montre la liste des rediffusions jusqu'à Échap.
func (a *Application) rediffusions() error {
	sel, note := 0, ""
	for !a.quitter {
		fiches, err := a.rediff.Lister()
		if err != nil {
			return err
		}
		fiches = a.fichesDesRegles(fiches)
		sel = max(min(sel, len(fiches)-1), 0)
		a.dessinerRediffusions(fiches, sel, note)
		note = ""
		k := a.touche()
		switch {
		case k.Speciale == Fermeture || k.Speciale == Echap:
			return nil
		case k.Speciale == FlecheHaut:
			sel--
		case k.Speciale == FlecheBas:
			sel++
		case len(fiches) == 0:
		case k.Speciale == Entree:
			if note, err = a.regarder(fiches[sel]); err != nil {
				return err
			}
		case a.estLettre(k, "touche.rediff.favori"):
			_, err := a.rediff.BasculerFavori(fiches[sel].Fichier)
			if errors.Is(err, rediffusion.ErrTropDeFavoris) {
				note = a.texte("rediff.trop_de_favoris")
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *Application) dessinerRediffusions(fiches []rediffusion.Fiche, sel int, note string) {
	e := a.e
	e.ClrScr()
	favoris := 0
	for _, f := range fiches {
		if f.Favori {
			favoris++
		}
	}
	e.GotoXY(3, 2)
	e.Ecrire(fmt.Sprintf("%s   %s%d   %s%d/%d", a.texte("rediff.titre"), a.texte("rediff.parties"),
		len(fiches)-favoris, a.texte("rediff.favoris"), favoris, rediffusion.MaxFavoris))
	if len(fiches) == 0 {
		e.GotoXY(3, ligneListe)
		e.Ecrire(a.texte("rediff.aucune"))
	}
	debut := sel / lignesParPage * lignesParPage
	for i := debut; i < min(debut+lignesParPage, len(fiches)); i++ {
		e.GotoXY(1, ligneListe+i-debut)
		e.Ecrire(a.ligneRediffusion(fiches[i], i == sel))
	}
	for i, l := range []string{a.texte("rediff.legende"),
		a.texte("rediff.dossier") + finDe(string(a.rediff), Colonnes-1-len([]rune(a.texte("rediff.dossier")))),
		a.texte("rediff.recue"), note} {
		e.GotoXY(1, 20+i)
		e.Ecrire(l)
	}
	e.GotoXY(1, Lignes)
	e.Ecrire(a.texte("rediff.touches"))
}

// ligneRediffusion : « ►*D 2026-11-26 14:03 Aragorn         tué par un Orc au niv… √ ».
func (a *Application) ligneRediffusion(f rediffusion.Fiche, choisie bool) string {
	marques := []rune("   ")
	if choisie {
		marques[0] = '►'
	}
	if f.Favori {
		marques[1] = '*'
	}
	if f.Defi != "" {
		marques[2] = 'D'
	}
	date := f.Date
	if len(date) > 16 {
		date = date[:16]
	}
	issue := a.texte("rediff.interrompue")
	if f.Fin != nil {
		issue = a.ligneScore(scores.Entree{Nom: f.Heros.Nom, Niveau: f.Fin.Niveau, Or: f.Fin.Or,
			Cause: f.Fin.Cause, Race: f.Heros.Race, Classe: f.Heros.Classe})
	}
	marque := "√"
	if a.verdict(f) == rediffusion.NonConforme {
		marque = "!"
	}
	debut := fmt.Sprintf("%s %-16s %-15s ", string(marques), date, tronquer(f.Heros.Nom, 15))
	largeur := Colonnes - len([]rune(debut)) - 2
	return fmt.Sprintf("%s%-*s %s", debut, largeur, tronquer(issue, largeur), marque)
}

// lecture : l'état de la lecture d'une rediffusion.
type lecture struct {
	vitesse int
	pause   bool
	arret   bool // Échap
	favori  bool
	// basculer met la rediffusion en favori ou l'en retire (nil : rediffusion hors dossier).
	basculer func() (bool, error)
	note     string // message du bandeau (trop de favoris)
	err      error  // erreur d'écriture du favori, rendue après la lecture
}

// regarder relit une rediffusion, puis montre son issue et son verdict ; il rend une note
// pour la liste si la rediffusion ne peut pas se lire.
func (a *Application) regarder(f rediffusion.Fiche) (string, error) {
	r := f.Rediffusion
	if !r.Jouable() {
		return a.texte("rediff.illisible"), nil
	}
	verdict := a.verdict(f)
	l := &lecture{vitesse: 1, favori: f.Favori}
	if f.Fichier != "" {
		l.basculer = func() (bool, error) { return a.rediff.BasculerFavori(f.Fichier) }
	}
	p := r.Partie()
	v := &vuePartie{a: a, p: p, de: hasard.Nouveau(r.GraineAffichage), lecture: l}
	a.e.ClrScr()
	v.relire(r.Commandes())
	a.musique = Musique{Genre: MusiqueMenu}
	if a.quitter || l.arret || l.err != nil {
		return "", l.err
	}
	texte := a.texte(langue.Cle("rediff.fin." + nomVerdict[verdict]))
	if fin, ok := p.Terminee(); ok {
		a.annoncerFin(fin)
		a.e.GotoXY(10, 7)
		a.e.Ecrire(texte)
		a.e.GotoXY(60, Lignes)
		a.encore()
		a.musique = Musique{Genre: MusiqueMenu}
		return "", nil
	}
	v.effacerMessage()
	v.ajouter(texte)
	v.redessiner()
	a.touche()
	return "", nil
}

// nomVerdict : suffixe des clés rediff.fin.*.
var nomVerdict = map[rediffusion.Verdict]string{rediffusion.Verifiee: "verifiee",
	rediffusion.Interrompue: "interrompue", rediffusion.NonConforme: "non_conforme"}

// relire joue les commandes une à une, au rythme de la lecture.
func (v *vuePartie) relire(cmds []jeu.Commande) {
	v.son = true
	v.p.Evenements() // comme boucle : ce qui précède la première commande ne s'anime pas
	v.rejouer(v.p.Ecritures())
	for i := 0; i < len(cmds) && !v.a.quitter && !v.lecture.arret; {
		if _, fini := v.p.Terminee(); fini {
			return
		}
		if v.attendre() {
			if cmds[i].Type == jeu.CmdDeplacer {
				v.regard = cmds[i].Direction // la vue première personne suit les pas relus
			}
			v.jouer(cmds[i])
			i++
		}
	}
}

// attendre dessine la partie et attend le moment de la commande suivante ; il dit si elle
// doit être jouée (délai écoulé, ou → en pause).
func (v *vuePartie) attendre() bool {
	v.redessiner()
	v.bandeau()
	l := v.lecture
	var k Touche
	if l.pause {
		k = v.a.touche()
	} else {
		var ok bool
		if k, ok = v.a.toucheAvant(delaiLecture / time.Duration(l.vitesse)); !ok {
			return true
		}
	}
	return v.commanderLecture(k)
}

// patienter tient un « -- encore -- » de la partie relue : le temps de trois commandes, ou
// une touche.
func (v *vuePartie) patienter() {
	v.bandeau()
	if l := v.lecture; l.pause {
		v.commanderLecture(v.a.touche())
	} else if k, ok := v.a.toucheAvant(3 * delaiLecture / time.Duration(l.vitesse)); ok {
		v.commanderLecture(k)
	}
}

// commanderLecture applique une touche de la lecture ; il dit si elle demande la commande
// suivante (→ en pause).
func (v *vuePartie) commanderLecture(k Touche) bool {
	l := v.lecture
	switch {
	case k.Speciale == Echap || k.Speciale == Fermeture:
		l.arret = true
	case k.Speciale == Aucune && k.Car == ' ':
		l.pause = !l.pause
	case k.Speciale == Aucune && k.Car == '+':
		l.vitesse = min(l.vitesse*2, vitesseMax)
	case k.Speciale == Aucune && k.Car == '-':
		l.vitesse = max(l.vitesse/2, 1)
	case k.Speciale == FlecheDroite:
		return l.pause
	case v.a.estLettre(k, "touche.rediff.favori") && l.basculer != nil:
		fav, err := l.basculer()
		switch {
		case errors.Is(err, rediffusion.ErrTropDeFavoris):
			l.note = v.a.texte("rediff.trop_de_favoris")
		case err != nil:
			l.err, l.arret = err, true
		default:
			l.favori = fav
		}
	}
	return false
}

// bandeau écrit l'état de la lecture au bout de la ligne des messages, si elle a la place.
func (v *vuePartie) bandeau() {
	l, t := v.lecture, v.a.texte
	etat := "► x" + strconv.Itoa(l.vitesse)
	if l.pause {
		etat = t("rediff.pause")
	}
	if l.favori {
		etat += " *"
	}
	s := t("rediff.lecture") + " " + etat + t("rediff.aide")
	if l.note != "" {
		s, l.note = l.note, ""
	}
	n := len([]rune(s))
	if len(v.message)+1 >= Colonnes-n { // la dernière colonne reste vide : l'écran ne défile pas
		return
	}
	v.a.e.GotoXY(Colonnes-n, 1)
	v.a.e.Ecrire(s)
}

// finDe garde la fin de s en n caractères au plus (« …\moria\rediffusions ») : d'un
// chemin, c'est la fin qui compte.
func finDe(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return "..." + string(r[len(r)-n+3:])
}
