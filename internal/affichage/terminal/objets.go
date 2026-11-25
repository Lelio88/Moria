package terminal

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// commandesObjets : touches d'origine des commandes d'objets (regles/05 §4.2).
var commandesObjets = map[rune]jeu.TypeCommande{
	'm': jeu.CmdManger, 'b': jeu.CmdBoire, 'l': jeu.CmdLire, 'a': jeu.CmdLaisser,
	'B': jeu.CmdBrandir, 'r': jeu.CmdRevetir, 'e': jeu.CmdEnlever, 'E': jeu.CmdEnfiler,
	'N': jeu.CmdOterAnneau, 'R': jeu.CmdRenommer, 'L': jeu.CmdBaguette, 'T': jeu.CmdLancer,
}

const (
	msgSacVide     = 187 // correction de regles/05 B11 : l'original affichait msg 189
	longueurNomDon = 28
)

// repondre traduit une touche en réponse à la question posée par la partie.
func (v *vuePartie) repondre(k Touche) {
	rep := jeu.Commande{Type: jeu.CmdRepondre}
	switch v.p.Question() {
	case jeu.QuestionObjet, jeu.QuestionAbandonForce:
		if k.Car == '*' {
			if cat, filtree := v.p.ListeDeLaQuestion(); filtree {
				v.listeFiltree(cat)
			} else {
				v.inventaire()
			}
			return
		}
		if k.Speciale != Echap {
			rep.Lettre = k.Car
		}
	case jeu.QuestionPiece:
		if k.Speciale != Echap && !strings.ContainsRune("ahcg", k.Car) {
			return // l'original bipe et redemande
		}
		rep.Lettre = k.Car
	case jeu.QuestionDoigt:
		if k.Speciale == Echap {
			rep.Lettre = '0'
		} else if k.Car < '1' || k.Car > rune('0'+v.p.Joueur.Doigts) {
			return
		} else {
			rep.Lettre = k.Car
		}
	case jeu.QuestionDirection:
		d, ok := direction(k)
		if !ok && k.Speciale != Echap {
			return // l'original redemande
		}
		rep.Direction = d
	case jeu.QuestionNom:
		v.redessiner()
		x := len([]rune(v.message)) + 1
		v.a.e.GotoXY(min(x, Colonnes), 1)
		rep.Texte = v.a.lireLigne(longueurNomDon, toutCaractere)
	}
	v.jouer(rep)
}

// designation compose le texte d'un objet tel que la partie le désigne.
func (v *vuePartie) designation(o *jeu.Objet) string {
	var b strings.Builder
	for _, w := range v.p.Designation(o) {
		switch w.Type {
		case jeu.EcrTexte:
			b.WriteString(v.a.texte(w.Cle))
		case jeu.EcrNombre:
			fmt.Fprint(&b, w.Nombre)
		case jeu.EcrBrut:
			b.WriteString(w.Brut)
		case jeu.EcrTitre:
			b.WriteString(v.titre(w.Nombre))
		}
	}
	return b.String()
}

// titre compose le titre d'un parchemin : ses syllabes, tronquées à 28 caractères.
func (v *vuePartie) titre(t int) string {
	var b strings.Builder
	for _, s := range v.p.Titre(t) {
		b.WriteString(v.a.texte(langue.Nom("syllabe", s)))
	}
	return tronquer(b.String(), longueurNomDon)
}

// inventaire reproduit 0x5FD2 : « a/   une ration alimentaire », pages de 24 lignes.
// Correction de regles/06 O2 : le saut de page met « -- encore -- » en bas à droite.
func (v *vuePartie) inventaire() {
	e := v.a.e
	sac := v.p.Sac()
	if len(sac) == 0 {
		v.effacerMessage()
		v.ajouter(v.a.texte(langue.Msg(msgSacVide)))
		return
	}
	e.ClrScr()
	ligne := 0
	for i, o := range sac {
		if ligne == Lignes-1 {
			e.GotoXY(65, Lignes)
			v.a.encore()
			e.ClrScr()
			ligne = 0
		}
		ligne++
		e.GotoXY(1, ligne)
		e.Ecrire(fmt.Sprintf("%2c/  %s", jeu.LettreDuSac(i+1), v.designation(o)))
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}

// listeFiltree reproduit 0x610B : les objets d'une catégorie, avec leur lettre du sac.
func (v *vuePartie) listeFiltree(cat jeu.Categorie) {
	e := v.a.e
	e.ClrScr()
	ligne := 0
	for i, o := range v.p.Sac() {
		if o.Categorie != cat || ligne >= Lignes-1 {
			continue
		}
		ligne++
		e.GotoXY(1, ligne)
		e.Ecrire(fmt.Sprintf("%2c/ %s", jeu.LettreDuSac(i+1), v.designation(o)))
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}
