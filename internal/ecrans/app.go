package ecrans

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/rediffusion"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

// Messages de l'original utilisés par les écrans hors partie (regles/05).
const (
	msgTitre       = 329
	msgVousDesirez = 124
	msgChoix1      = 52 // 52..55 : E, S, J, F
	msgVotreChoix  = 125
	msgAccueil1    = 42 // 42..45
	msgPlausible   = 38
	msgPasUnNom    = 40
	msgEtonnerait  = 153
	msgEncore      = 192
	msgTableScores = 123
	msgSansManuel  = 330
	longueurNom    = 15 // correction de regles/05 B7 : 16 caractères saisis, 15 relus
)

// Application est le programme terminal : menu d'accueil, parties, scores.
type Application struct {
	console Console
	cat     *langue.Catalogue
	e       *Ecran
	chemin  string       // fichier des scores du jeu d'origine (scores.CheminPour donne les autres)
	table   scores.Table // table de la difficulté choisie
	graine  func() uint32
	quitter bool
	// cheminReglages : fichier des réglages ; vide, le menu des réglages n'apparaît pas.
	cheminReglages string
	r              reglages.Reglages // réglages en cours (difficulté, touches)
	musique        Musique           // ce que l'écran en cours appelle (animations.go)
	// Rediffusions et défi du jour (rediffusions.go, defi.go) : dossier des rediffusions
	// (vide : ni enregistrement, ni défi), journal des défis, horloge, et verdicts déjà
	// calculés par fichier.
	rediff      rediffusion.Dossier
	cheminDefis string
	maintenant  func() time.Time
	verdicts    map[string]rediffusion.Verdict
	// lots : le dernier lot d'animations numéroté, sur toute la séance (animations.go).
	lots int
}

// AvecReglages active le menu des réglages, enregistrés dans chemin, et applique ceux qui
// y sont déjà (la langue est celle du catalogue reçu). Les règles de la séance restent
// celles imposées (AvecRegles) : le fichier ne les porte pas.
func (a *Application) AvecReglages(chemin string) {
	regles := a.r.Regles
	a.cheminReglages = chemin
	a.r = reglages.Charger(chemin)
	a.r.Regles = regles
}

// AvecRegles impose les règles de la séance (reglages.ReglesRemaster ou ReglesOrigine) :
// cmd/moria les déduit de l'affichage, la fenêtre jouant le Remaster et le terminal
// l'Origine 1986. Elles décident du menu, des réglages proposés, du défi, des rediffusions
// montrées et de la vue (première personne en Remaster, sur une console qui la dessine).
func (a *Application) AvecRegles(regles string) {
	a.r.Regles = regles
	if regles != reglages.ReglesOrigine {
		a.r.Regles = reglages.ReglesRemaster
	}
}

// cheminScores : fichier de la table de la difficulté choisie.
func (a *Application) cheminScores() string { return scores.CheminPour(a.chemin, a.r.CodeScores()) }

// chargerTable lit la table de la difficulté choisie.
func (a *Application) chargerTable() error {
	t, err := scores.Charger(a.cheminScores())
	if err != nil {
		return err
	}
	a.table = t
	return nil
}

// oui dit si la touche répond oui (« o » en français, « y » en anglais : touche.oui).
func (a *Application) oui(k Touche) bool { return a.estLettre(k, "touche.oui") }

func (a *Application) estLettre(k Touche, cle langue.Cle) bool {
	l := []rune(a.texte(cle))
	return k.Speciale == Aucune && len(l) == 1 && unicode.ToLower(k.Car) == l[0]
}

// NouvelleApplication prépare le programme. graine fournit la graine de chaque partie
// (l'horloge dans cmd/moria, une valeur fixe dans les tests).
func NouvelleApplication(c Console, cat *langue.Catalogue, cheminScores string, graine func() uint32) *Application {
	return &Application{console: c, cat: cat, e: NouvelEcran(), chemin: cheminScores, graine: graine,
		r: reglages.ParDefaut()}
}

// Lancer exécute le menu d'accueil (0xF841) jusqu'à F, ou la fermeture du terminal. Les
// lettres du menu suivent la langue (touche.menu.* : E S J F R en français, E S P Q O en
// anglais), comme les libellés qui les annoncent.
func (a *Application) Lancer() error {
	if err := a.chargerTable(); err != nil {
		return err
	}
	for !a.quitter {
		a.musique = Musique{Genre: MusiqueMenu}
		var k Touche
		if a.r.Remaster() {
			k = a.toucheAccueil()
		} else {
			a.menu()
			k = a.touche()
		}
		switch {
		case k.Speciale == Fermeture:
			return nil
		case a.estLettre(k, "touche.menu.explications"):
			a.manuel()
		case a.estLettre(k, "touche.menu.scores"):
			a.e.ClrScr()
			a.afficherScores(-1)
			a.e.GotoXY(60, Lignes)
			a.encore()
		case a.estLettre(k, "touche.menu.jouer"):
			if err := a.jouer(); err != nil {
				return err
			}
		case a.estLettre(k, "touche.menu.finir"):
			return nil
		case a.estLettre(k, "touche.menu.credits") && a.r.Remaster():
			a.paginer(langue.Credits(a.langue()))
		case a.estLettre(k, "touche.menu.defi") && a.rediff != "":
			if err := a.ecranDefi(); err != nil {
				return err
			}
		case a.estLettre(k, "touche.menu.rediffusions") && a.rediff != "":
			if err := a.rediffusions(); err != nil {
				return err
			}
		case a.estLettre(k, "touche.menu.reglages") && a.cheminReglages != "":
			if err := a.reglages(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *Application) menu() {
	e := a.e
	e.ClrScr()
	e.GotoXY(1, 1)
	a.msg(msgTitre)
	e.GotoXY(30, 10)
	a.msg(msgVousDesirez)
	for i := 0; i < 4; i++ {
		e.GotoXY(20, 15+2*i)
		a.msg(msgChoix1 + i)
	}
	// Entrées du remaster, entre « Vous désirez » et les quatre choix d'origine.
	var entrees []langue.Cle
	if a.rediff != "" {
		entrees = append(entrees, "menu.defi", "menu.rediffusions")
	}
	if a.cheminReglages != "" {
		entrees = append(entrees, "menu.reglages")
	}
	if a.r.Remaster() { // les crédits citent les ressources du remaster, absentes du terminal
		entrees = append(entrees, "menu.credits")
	}
	for i, k := range entrees {
		e.GotoXY(20, 15-len(entrees)+i)
		e.Ecrire(a.texte(k))
	}
	e.GotoXY(50, 23)
	a.msg(msgVotreChoix)
	e.GotoXY(70, 23)
}

// touche montre l'écran et attend une touche ; la fermeture du terminal arrête tout.
func (a *Application) touche() Touche {
	a.appliquerRendu()
	a.console.Montrer(a.e)
	k := a.console.Touche()
	if k.Speciale == Fermeture {
		a.quitter = true
	}
	return k
}

func (a *Application) texte(k langue.Cle) string { return a.cat.Texte(k) }

func (a *Application) msg(n int) { a.e.Ecrire(a.texte(langue.Msg(n))) }

// encore reproduit 0x1448 : « -- encore -- », puis attente d'Espace.
func (a *Application) encore() {
	a.msg(msgEncore)
	a.e.ClrEol()
	for !a.quitter {
		if k := a.touche(); k.Car == ' ' {
			return
		}
	}
}

// lireLigne reproduit ReadLn avec écho : au plus max caractères, Entrée valide.
func (a *Application) lireLigne(max int, accepte func(rune) bool) string {
	var s []rune
	x0, y0 := a.e.Curseur()
	for !a.quitter {
		a.e.GotoXY(x0, y0)
		a.e.Ecrire(string(s))
		a.e.ClrEol()
		k := a.touche()
		switch {
		case k.Speciale == Entree:
			return string(s)
		case k.Speciale == Effacement && len(s) > 0:
			s = s[:len(s)-1]
		case k.Speciale == Aucune && k.Car >= ' ' && len(s) < max && accepte(k.Car):
			s = append(s, k.Car)
		}
	}
	return ""
}

func toutCaractere(rune) bool { return true }

func chiffre(r rune) bool { return r >= '0' && r <= '9' }

// jouer enchaîne nom, création, partie et fin (0x48B7, 0xF5F2, 0x7364).
func (a *Application) jouer() error {
	nom := a.saisirNom(true)
	if a.quitter {
		return nil
	}
	race, classe := jeu.RaceAucune, jeu.ClasseAucune
	if a.r.Remaster() {
		race = jeu.Race(a.choisir("creation.race", "race", jeu.NbRaces))
		classe = jeu.Classe(a.choisir("creation.classe", "classe", jeu.NbClasses))
	}
	c := a.creer(nom)
	if a.quitter {
		return nil
	}
	c.Difficulte = a.r.DifficulteDeJeu()
	c.Race, c.Classe = race, classe
	c.Usure = a.r.Remaster() && !a.r.SansUsure
	graine := a.graine()
	graineAffichage := a.graine()
	fin, ok, err := a.partie(c, graine, graineAffichage, a.enregistrement(graine, graineAffichage, c), "")
	if err != nil {
		return err
	}
	if ok && !a.quitter {
		return a.finDePartie(scores.Entree{Nom: nom, Niveau: fin.Niveau, Or: fin.Or, Cause: int(fin.Cause),
			Race: int(race), Classe: int(classe)}, fin)
	}
	return nil
}

// partie joue une partie jusqu'à sa fin ou la fermeture de la console, et rend sa fin.
// rec (nil : rien n'est enregistré) note chaque commande ; il est écrit à la fin, même
// interrompue, dans le fichier nom du dossier des rediffusions (vide : un nouveau fichier).
func (a *Application) partie(c jeu.Creation, graine, graineAffichage uint32, rec *rediffusion.Rediffusion,
	nom string) (jeu.Fin, bool, error) {
	p := jeu.NouvellePartie(hasard.Nouveau(graine), c)
	a.e.ClrScr()
	vp := &vuePartie{a: a, p: p, de: hasard.Nouveau(graineAffichage), enreg: rec}
	if a.r.Remaster() && !a.r.TutorielVu && a.vue3DPossible() {
		vp.tuto = 1 // première partie : le tutoriel (tutoriel.go)
	}
	vp.boucle()
	a.musique = Musique{Genre: MusiqueMenu}
	if vp.err != nil {
		return jeu.Fin{}, false, vp.err
	}
	fin, ok := p.Terminee()
	if rec == nil {
		return fin, ok, nil
	}
	if ok {
		rec.Terminer(fin)
	}
	if nom != "" {
		return fin, ok, a.rediff.Ecrire(nom, rec)
	}
	_, err := a.rediff.Enregistrer(rec)
	return fin, ok, err
}

// saisirNom reproduit 0x425E : le nom ne doit pas déjà figurer aux scores (si verifier ;
// le défi du jour a son propre journal). Correction de regles/05 B12 : un nom vide est
// refusé par « Ca ne peut pas être votre nom ! ».
func (a *Application) saisirNom(verifier bool) string {
	e := a.e
	e.ClrScr()
	for i := 0; i < 4; i++ {
		e.GotoXY(10, 9+2*i)
		a.msg(msgAccueil1 + i)
	}
	e.GotoXY(5, 17)
	for !a.quitter {
		nom := a.lireLigne(longueurNom, toutCaractere)
		e.GotoXY(5, 17)
		e.ClrEol()
		pris, ok := a.table.NomPris(nom)
		ok = ok && verifier
		switch {
		case strings.TrimSpace(nom) == "":
			a.msg(msgPasUnNom)
		case ok:
			a.msg(msgEtonnerait)
			e.Ecrire(" " + pris.Nom)
			e.Ecrire(a.texteCause(jeu.Cause(pris.Cause), modeTiers))
			if pris.Cause != scores.CauseVictoire {
				e.Ecrire(a.texte(cleAuNiveau) + strconv.Itoa(pris.Niveau) + ".")
			}
		default:
			return nom
		}
		e.ClrEol()
		e.GotoXY(20, 18)
		a.msg(msgPlausible)
		e.ClrEol()
		e.GotoXY(60, 18)
		e.ClrEol()
	}
	return ""
}

// creer reproduit 0x447B. Correction de regles/02 B3 : la répartition est redemandée tant
// qu'une caractéristique sort de 3..18.
func (a *Application) creer(nom string) jeu.Creation {
	e := a.e
	e.ClrScr()
	e.Ecrire(a.texte("creation.standard"))
	for !a.quitter {
		switch k := a.touche(); {
		case a.oui(k):
			return jeu.Creation{Nom: nom, Standard: true}
		case a.estLettre(k, "touche.non"):
			if c, ok := a.repartir(nom); ok {
				return c
			}
			e.ClrScr()
			e.Ecrire(a.texte("creation.standard"))
		}
	}
	return jeu.Creation{}
}

func (a *Application) repartir(nom string) (jeu.Creation, bool) {
	e := a.e
	for !a.quitter {
		e.ClrScr()
		e.Ecrire(a.texte("creation.vous_avez") + "44" + a.texte("creation.points"))
		for i, k := range []langue.Cle{"creation.force", "creation.dexterite", "creation.intelligence"} {
			e.GotoXY(5, 4+i)
			e.Ecrire(a.texte(k))
		}
		e.GotoXY(5, 8)
		e.Ecrire(a.texte("creation.reste"))
		e.GotoXY(21, 4)
		f, _ := strconv.Atoi(a.lireLigne(2, chiffre))
		a.reste(44 - f)
		e.GotoXY(21, 5)
		d, _ := strconv.Atoi(a.lireLigne(2, chiffre))
		a.reste(44 - f - d)
		e.GotoXY(21, 6) // l'intelligence reçue, montrée même hors de 3..18
		e.Ecrire(strconv.Itoa(44 - f - d))
		c := jeu.Creation{Nom: nom, Force: f, Dex: d}
		if c.Valide() {
			return c, true
		}
		e.GotoXY(5, 10)
		e.Ecrire(a.texte("creation.invalide"))
		e.GotoXY(65, Lignes)
		a.encore()
	}
	return jeu.Creation{}, false
}

// choisir montre les n choix d'une liste (race, classe) avec leurs caractéristiques et leur
// talent, et rend le numéro choisi (1..n) ; 1 si le terminal est perdu.
func (a *Application) choisir(titre langue.Cle, liste string, n int) int {
	e := a.e
	for !a.quitter {
		e.ClrScr()
		e.GotoXY(10, 3)
		e.Ecrire(a.texte(titre))
		for i := 1; i <= n; i++ {
			y := 3 + 3*i
			e.GotoXY(10, y)
			e.Ecrire(fmt.Sprintf("%d   %-10s %s", i, a.texte(langue.Nom(liste, i)),
				a.texte(langue.Cle(fmt.Sprintf("%s.%d.stats", liste, i)))))
			e.GotoXY(14, y+1)
			e.Ecrire(a.texte(langue.Cle(fmt.Sprintf("%s.%d.talent", liste, i))))
		}
		e.GotoXY(10, 22)
		e.Ecrire(a.texte("creation.choix"))
		k := a.touche()
		if c := int(k.Car - '0'); k.Speciale == Aucune && c >= 1 && c <= n {
			return c
		}
	}
	return 1
}

func (a *Application) reste(n int) {
	x, y := a.e.Curseur()
	a.e.GotoXY(11, 1)
	a.e.Ecrire(strconv.Itoa(n) + " ")
	a.e.GotoXY(x, y)
}
