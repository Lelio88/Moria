package ecrans

import (
	"strconv"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
	"github.com/Lelio88/moria/internal/scores"
)

// Modes de TexteCause (0x22C8, regles/05 §5.1).
const (
	modeTable = 0  // table des scores : « tué par »
	modeFin   = 10 // écran de fin : « Vous avez été tué par »
	modeTiers = 35 // refus d'un nom : « a été tué par »
)

const (
	causesLettres  = "fsezngrbaQ"
	msgCauses      = 126
	msgEsclave     = 69
	msgGagne       = 142
	msgPiecesDOr   = 415
	msgQuelDommage = 419
)

// Clés des textes écrits en dur dans MORIA4.COM (fr.txt).
const (
	cleAuNiveau langue.Cle = "cause.au_niveau"
	cleAvec     langue.Cle = "cause.avec"
	clePiece    langue.Cle = "cause.piece"
	cleDOr      langue.Cle = "cause.d_or"
	cleBravo    langue.Cle = "fin.bravo"
)

// texteCause reproduit 0x22C8, suivi du nom du monstre pour les causes 1..35.
func (a *Application) texteCause(c jeu.Cause, mode int) string {
	switch {
	case c.EstMonstre():
		return a.texte(langue.Msg(msgCauses+mode)) + a.nomMonstre(int(c))
	case c == jeu.CauseFolie:
		return a.texte(langue.Msg(map[int]int{modeTable: 206, modeFin: 207, modeTiers: 208}[mode]))
	case c == jeu.CauseAnneau && mode == modeFin:
		return a.texte(langue.Msg(msgEsclave))
	}
	p := strings.IndexRune(causesLettres, rune(c)) + 1
	return a.texte(langue.Msg(msgCauses + mode + p))
}

// nomMonstre reproduit 0x499 (article indéfini) : « un Orc », « une Araignée », « l'Air »,
// « Morgoth » (regles/05 §5.1). Une langue peut imposer l'article d'une espèce par la clé
// article_indefini.N (« an Orc » : le genre et l'élision du français n'y disent rien).
func (a *Application) nomMonstre(i int) string {
	article := articleIndefini(i)
	if k := langue.Nom("article_indefini", i); a.cat.Existe(k) {
		article = k
	}
	return a.texte(article) + a.texte(langue.Nom("monstre", i))
}

func articleIndefini(i int) langue.Cle {
	f := jeu.FicheEspece(i)
	switch {
	case f.Unique:
		return "article.unique"
	case f.Symbole == 'a':
		return "article.elide_indefini"
	case strings.ContainsRune("ACFs", f.Symbole):
		return "article.une"
	}
	return "article.un"
}

// afficherScores reproduit 0x6F02 à partir de la ligne courante ; surligne doit être le
// rang de la nouvelle entrée (-1 sinon).
func (a *Application) afficherScores(surligne int) {
	e := a.e
	_, y := e.Curseur()
	bord := func(g, d string) {
		e.GotoXY(1, y)
		e.Ecrire(g + strings.Repeat("─", Colonnes-2) + d)
		y++
	}
	bord("┌", "┐")
	e.GotoXY(1, y)
	e.Ecrire("│")
	e.GotoXY(34, y)
	a.msg(msgTableScores)
	var precisions []string
	if a.r.Remaster() {
		precisions = append(precisions, a.texte("regles.remaster"))
	}
	if a.r.Remaster() && a.r.Difficulte != reglages.DifficulteOrigine {
		precisions = append(precisions, a.texte(langue.Cle("difficulte."+a.r.Difficulte)))
	}
	if len(precisions) > 0 {
		e.Ecrire(" (" + strings.Join(precisions, ", ") + ")")
	}
	e.GotoXY(Colonnes, y)
	e.Ecrire("│")
	y++
	e.GotoXY(1, y)
	e.Ecrire("│")
	e.GotoXY(Colonnes, y)
	e.Ecrire("│")
	y++
	for i, s := range a.table {
		if y >= Lignes-1 {
			break
		}
		e.GotoXY(1, y)
		marque := "│"
		if i == surligne {
			marque = "►"
		}
		e.Ecrire(marque + s.Nom)
		e.GotoXY(20, y)
		e.Ecrire(a.ligneScore(s))
		e.ClrEol()
		e.GotoXY(Colonnes, y)
		e.Ecrire("│")
		y++
	}
	bord("└", "┘")
	e.GotoXY(1, y)
}

func (a *Application) ligneScore(s scores.Entree) string {
	t := a.texteCause(jeu.Cause(s.Cause), modeTable)
	if s.Cause != scores.CauseVictoire {
		t += a.texte(cleAuNiveau) + strconv.Itoa(s.Niveau)
	}
	t += a.texte(cleAvec) + strconv.Itoa(s.Or) + a.texte(clePiece)
	if a.pluriel(s.Or) {
		t += a.texte("objet.s")
	}
	t += a.texte(cleDOr)
	if s.Race > 0 && s.Classe > 0 { // Remaster : la race et la classe du héros
		t += "  " + a.raceEtClasse(jeu.Race(s.Race), jeu.Classe(s.Classe))
	}
	return tronquer(t, Colonnes-20)
}

// raceEtClasse : « Nain Guerrier ».
func (a *Application) raceEtClasse(r jeu.Race, c jeu.Classe) string {
	return a.texte(langue.Nom("race", int(r))) + " " + a.texte(langue.Nom("classe", int(c)))
}

// finDePartie reproduit 0x7364. Corrections : regles/05 B14 (la table de victoire ne
// défile plus : elle commence ligne 5 comme pour une mort) et B10 (un abandon n'écrit rien).
func (a *Application) finDePartie(s scores.Entree, fin jeu.Fin) error {
	e := a.e
	a.annoncerFin(fin)
	rang := -1
	if fin.Cause != jeu.CauseAbandon {
		a.table = a.table.Inserer(s)
		if rang = a.table.Rang(s); rang >= 0 {
			if err := a.table.Enregistrer(a.cheminScores()); err != nil {
				return err
			}
		}
	}
	e.GotoXY(1, 5)
	a.afficherScores(rang)
	e.GotoXY(60, Lignes)
	a.encore()
	return nil
}

// annoncerFin écrit l'en-tête de l'écran de fin (0x7364) : victoire, ou cause, niveau et or ;
// la musique de la mort ou de la victoire l'accompagne.
func (a *Application) annoncerFin(fin jeu.Fin) {
	e := a.e
	e.ClrScr()
	a.musique = Musique{Genre: MusiqueMort}
	if fin.Cause == jeu.CauseVictoire {
		a.musique = Musique{Genre: MusiqueVictoire}
		e.GotoXY(30, 2)
		a.msg(msgGagne)
		e.GotoXY(35, 3)
		e.Ecrire(a.texte(cleBravo))
	} else {
		e.GotoXY(15, 3)
		e.Ecrire(a.texteCause(fin.Cause, modeFin) + a.texte(cleAuNiveau) + strconv.Itoa(fin.Niveau) +
			a.texte(cleAvec) + strconv.Itoa(fin.Or))
		a.msg(msgPiecesDOr)
		e.GotoXY(35, 4)
		a.msg(msgQuelDommage)
	}
}

// manuel reproduit 0x6921 : pages de 24 lignes, Espace pour la suite, F pour finir.
// Correction de regles/05 B9 : le manuel est embarqué, il ne peut plus « manquer ».
func (a *Application) manuel() { a.paginer(langue.Manuel(a.langue())) }

// paginer montre des lignes par pages de 24 : Espace pour la suivante, F pour sortir.
func (a *Application) paginer(lignes []string) {
	e := a.e
	for debut := 0; debut < len(lignes) && !a.quitter; debut += Lignes - 1 {
		e.ClrScr()
		for _, l := range lignes[debut:min(debut+Lignes-1, len(lignes))] {
			e.Ecrire(tronquer(l, Colonnes))
			e.WriteLn()
		}
		e.GotoXY(40, Lignes)
		a.msg(82)
		for !a.quitter {
			k := a.touche()
			if k.Car == 'f' || k.Car == 'F' {
				return
			}
			if k.Car == ' ' {
				break
			}
		}
	}
}

// pluriel suit la règle de la langue : à partir de 2 en français (« 0 pièce », comme
// l'original), tout sauf 1 en anglais (« 0 gold pieces ») — clé pluriel.zero.
func (a *Application) pluriel(n int) bool {
	return n > 1 || n == 0 && a.texte("pluriel.zero") == "oui"
}

func (a *Application) langue() string { return a.texte("langue.code") }

func tronquer(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
