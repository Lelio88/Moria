package ecrans

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// commandesObjets : commande de chaque action d'objet (touches dans internal/reglages,
// celles d'origine en regles/05 §4.2).
var commandesObjets = map[string]jeu.TypeCommande{
	"manger": jeu.CmdManger, "boire": jeu.CmdBoire, "lire": jeu.CmdLire, "laisser": jeu.CmdLaisser,
	"brandir": jeu.CmdBrandir, "revetir": jeu.CmdRevetir, "enlever": jeu.CmdEnlever,
	"enfiler": jeu.CmdEnfiler, "oter_anneau": jeu.CmdOterAnneau, "renommer": jeu.CmdRenommer,
	"baguette": jeu.CmdBaguette, "lancer": jeu.CmdLancer,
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
		d, ok := v.direction(k)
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

// reparer : la liste des objets usés que le marchand remet à neuf (usure du remaster) ; 2 et 8
// (ou les flèches) déplacent le choix, Entrée répare, Échap sort.
func (v *vuePartie) reparer() {
	e := v.a.e
	choix := 0
	for !v.a.quitter {
		reparations := v.p.Reparations()
		e.ClrScr()
		e.GotoXY(1, 1)
		e.Ecrire(v.a.texte("etat.or") + fmt.Sprint(v.p.Joueur.Or))
		if len(reparations) == 0 {
			e.GotoXY(5, 3)
			e.Ecrire(v.a.texte("magasin.rien_a_reparer"))
			e.GotoXY(65, Lignes)
			v.a.encore()
			return
		}
		choix = min(choix, len(reparations)-1)
		for i, r := range reparations {
			e.GotoXY(5, 3+i)
			marque := "  "
			if i == choix {
				marque = "► "
			}
			e.Ecrire(fmt.Sprintf("%s%-60s%6d%s", marque, strings.TrimSpace(v.designation(r.Objet)), r.Prix, v.a.texte("magasin.po")))
		}
		k := v.a.touche()
		switch {
		case k.Car == '8' || k.Speciale == FlecheHaut:
			choix = max(choix-1, 0)
		case k.Car == '2' || k.Speciale == FlecheBas:
			choix++
		case k.Speciale == Entree:
			v.jouer(jeu.Commande{Type: jeu.CmdReparer, Article: choix})
		case k.Speciale == Echap || k.Car == ' ':
			return
		}
	}
}

// magasin reproduit l'échoppe 0x9554 : « 1   armure » / « 2   arme », puis la liste des
// articles ; 2 et 8 (ou les flèches) déplacent le choix, Entrée achète, Échap sort.
func (v *vuePartie) magasin() {
	e := v.a.e
	e.ClrScr()
	e.GotoXY(30, 10)
	e.Ecrire(v.a.texte("magasin.armure"))
	e.GotoXY(30, 12)
	e.Ecrire(v.a.texte("magasin.arme"))
	if v.p.Usure() {
		e.GotoXY(30, 14)
		e.Ecrire(v.a.texte("magasin.reparer"))
	}
	k := v.a.touche()
	cat, lettre := jeu.CatArmure, '1'
	switch k.Car {
	case '1':
	case '2':
		cat, lettre = jeu.CatArme, '2'
	case '3':
		if v.p.Usure() {
			v.reparer()
		}
		e.ClrScr()
		return
	default:
		e.ClrScr()
		return
	}
	liste := "armure"
	if cat == jeu.CatArme {
		liste = "arme"
	}
	choix := 0
	for !v.a.quitter {
		articles := v.p.Articles(cat)
		e.ClrScr()
		e.GotoXY(1, 1)
		e.Ecrire(v.a.texte("etat.or") + fmt.Sprint(v.p.Joueur.Or))
		if len(articles) == 0 {
			e.GotoXY(65, Lignes)
			v.a.encore()
			break
		}
		choix = min(choix, len(articles)-1)
		for i, a := range articles {
			e.GotoXY(5, 3+i)
			marque := "  "
			if i == choix {
				marque = "► "
			}
			e.Ecrire(fmt.Sprintf("%s%-40s%6d%s", marque, v.a.texte(langue.Nom(liste, a.Type)), a.Prix, v.a.texte("magasin.po")))
		}
		k := v.a.touche()
		switch {
		case k.Car == '8' || k.Speciale == FlecheHaut:
			choix = max(choix-1, 0)
		case k.Car == '2' || k.Speciale == FlecheBas:
			choix++
		case k.Speciale == Entree:
			v.jouer(jeu.Commande{Type: jeu.CmdAcheter, Lettre: lettre, Article: articles[choix].Type})
		case k.Speciale == Echap || k.Car == ' ':
			e.ClrScr()
			return
		}
	}
	e.ClrScr()
}
