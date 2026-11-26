package ecrans

import (
	"fmt"
	"strings"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/rediffusion"
)

// Messages de la partie gérés par l'affichage (regles/05 §4.2).
const (
	msgConfirme     = 194
	msgEnFinir      = 416
	msgTerminer     = 417
	msgVersion      = 418
	msgAide1        = 308 // 308..326
	msgAideDepl     = 318
	msgAideCtrl     = 324
	msgAideDerniere = 326
)

// Codes des touches Ctrl+lettre (ReadKey).
const (
	ctrlF = 6
	ctrlG = 7
	ctrlH = 8
	ctrlP = 16
	ctrlS = 19
	ctrlT = 20
	ctrlV = 22
)

// vuePartie affiche une partie et y traduit les touches.
type vuePartie struct {
	tuto         int   // étape du tutoriel du Remaster (tutoriel.go), 0 : aucun
	carteOuverte bool  // la carte du niveau (carte.go) remplace la vue première personne
	err          error // erreur d'écriture (réglages ouverts depuis la pause) : arrête la partie
	a            *Application
	p            *jeu.Partie
	message      []rune // ligne de messages (peut déborder sur la ligne 2)
	son          bool
	de           *hasard.Generateur // hasard de l'affichage (hallucinations)
	// Rediffusions (rediffusions.go) : enreg note les commandes jouées (nil : partie non
	// enregistrée) ; lecture n'est pas nil quand la vue relit une rediffusion.
	enreg   *rediffusion.Rediffusion
	lecture *lecture
	regard  jeu.Direction // sens du regard de la vue première personne (vue3d.go)
	// Panneau (panneau.go) : journal des messages effacés, début du message après « Faim »
	// et « Soif », menu d'actions ouvert, monstres dessinés au dernier dessin de la carte.
	journal      []string
	debutMessage int
	menu         *Menu
	enVue        []int
	// Animations (animations.go) : événements pas encore dessinés, état du dessin
	// précédent, lot en cours, tuiles du dessin précédent, décalage de la désorientation.
	evenements  []jeu.Evenement
	avant       etatAnime
	lot         int
	animations  []Animation
	tuilesAvant [Lignes][Colonnes]Tuile
	decalage    Point
	fonds       [Lignes][Colonnes]Tuile // terrain sous ce qui se tient sur une case (Panneau.Fonds)
}

// boucle lit les touches jusqu'à la fin de la partie (0xF5F2 côté affichage).
func (v *vuePartie) boucle() {
	v.son = true
	v.p.Evenements() // ce qui a précédé la première commande ne s'anime pas
	v.rejouer(v.p.Ecritures())
	for !v.a.quitter {
		if _, fini := v.p.Terminee(); fini {
			return
		}
		v.redessiner()
		k := v.a.touche()
		if k.Speciale == Fermeture {
			return
		}
		if k.Speciale != Tabulation {
			v.toucher(k)
		}
		v.suivreTutoriel(k)
	}
}

// toucher reproduit la distribution de 0xF020 pour les touches de l'affichage.
func (v *vuePartie) toucher(k Touche) {
	switch k.Speciale {
	case ClicObjet:
		v.cliquer(k.Car)
		return
	case ClicMenu:
		return // menu déjà fermé
	}
	if v.p.Question() != jeu.AucuneQuestion {
		v.repondre(k)
		return
	}
	if v.toucherVue3D(k) {
		return
	}
	if k.Speciale == Echap && v.a.r.Remaster() {
		v.pause()
		return
	}
	if d, ok := v.direction(k); ok {
		v.regard = d
		v.jouer(jeu.Deplacer(d))
		return
	}
	if action, ok := v.a.r.ActionDe(k.Car); ok && k.Speciale == Aucune {
		v.agir(action)
		return
	}
	switch k.Car {
	case '*': // « * » fait aussi l'inventaire, quelle que soit la touche de « i »
		v.inventaire()
	case ctrlF: // correction de regles/05 B1 : l'aide annonce ^F, l'original n'acceptait que Q
		v.agir("abandonner")
	case ctrlS:
		if v.confirmer(msgEnFinir) {
			v.jouer(jeu.Commande{Type: jeu.CmdSuicider})
		}
	case ctrlV:
		v.effacerMessage()
		v.ajouter(v.a.texte(langue.Msg(msgVersion)))
	case ctrlG:
		v.son = !v.son
	case ctrlP:
		v.a.e.ClrScr()
	case ctrlH:
		v.a.manuel()
		v.a.e.ClrScr()
	case ctrlT:
		v.tableauDeChasse()
	}
	if k.Speciale == Effacement { // Ctrl+H arrive souvent comme la touche d'effacement
		v.a.manuel()
		v.a.e.ClrScr()
	}
}

// agir exécute une action remappable (internal/reglages.Actions) hors déplacement.
func (v *vuePartie) agir(action string) {
	if c, ok := commandesObjets[action]; ok {
		v.jouer(jeu.Commande{Type: c})
		return
	}
	switch action {
	case "inventaire":
		v.inventaire()
	case "magasin":
		if v.p.AuMagasin() {
			v.magasin()
		}
	case "attendre":
		v.jouer(jeu.Commande{Type: jeu.CmdAttendre})
	case "descendre":
		v.jouer(jeu.Commande{Type: jeu.CmdDescendre})
	case "monter":
		v.jouer(jeu.Commande{Type: jeu.CmdMonter})
	case "abandonner":
		if v.confirmer(msgTerminer) {
			v.jouer(jeu.Commande{Type: jeu.CmdAbandonner})
		}
	case "aide":
		v.aide()
	case "avancer", "reculer", "pas_gauche", "pas_droite":
		v.jouer(jeu.Deplacer(v.pas(action))) // le regard ne change pas
	case "agir":
		v.agirSurPlace()
	case "carte":
		if v.enVue3D() {
			v.carte()
		}
	case "fiche":
		v.fiche()
	case "scores":
		v.a.e.ClrScr()
		v.a.afficherScores(-1)
		v.a.e.GotoXY(65, Lignes)
		v.a.encore()
		v.a.e.ClrScr()
	}
}

// direction lit une flèche ou la touche de direction des réglages (2, 4, 6, 8 d'origine).
func (v *vuePartie) direction(k Touche) (jeu.Direction, bool) {
	if d, ok := v.directionRelative(k); ok && v.enVue3D() {
		return d, true
	}
	if v.a.r.Remaster() && k.Speciale == Aucune && v.p.Question() != jeu.AucuneQuestion {
		// une direction demandée (lancer, baguette) : ZQSD, depuis le regard ; hors question,
		// ZQSD passe par agir et ne tourne pas le regard
		if a, ok := v.a.r.ActionDe(k.Car); ok && v.pas(a) != 0 {
			return v.pas(a), true
		}
	}
	r := v.a.r
	switch {
	case k.Speciale == FlecheBas || k.Speciale == Aucune && k.Car == r.Touche("bas"):
		return jeu.Bas, true
	case k.Speciale == FlecheGauche || k.Speciale == Aucune && k.Car == r.Touche("gauche"):
		return jeu.Gauche, true
	case k.Speciale == FlecheDroite || k.Speciale == Aucune && k.Car == r.Touche("droite"):
		return jeu.Droite, true
	case k.Speciale == FlecheHaut || k.Speciale == Aucune && k.Car == r.Touche("haut"):
		return jeu.Haut, true
	}
	return 0, false
}

func (v *vuePartie) jouer(c jeu.Commande) {
	if v.enreg != nil {
		v.enreg.Noter(c)
	}
	v.p.Appliquer(c)
	v.evenements = append(v.evenements, v.p.Evenements()...)
	v.rejouer(v.p.Ecritures())
}

// confirmer reproduit 0x763D : « Vous désirez vraiment terminer ? », O pour oui.
func (v *vuePartie) confirmer(question int) bool {
	v.effacerMessage()
	v.ajouter(v.a.texte(langue.Msg(msgConfirme)) + v.a.texte(langue.Msg(question)))
	v.redessiner()
	k := v.a.touche()
	v.effacerMessage()
	return v.a.oui(k)
}

// rejouer applique les écritures du cœur à la ligne de messages.
func (v *vuePartie) rejouer(ecritures []jeu.Ecriture) {
	for _, w := range ecritures {
		switch w.Type {
		case jeu.EcrEfface:
			v.archiver()
			v.message = v.message[:0]
			v.debutMessage = 0
		case jeu.EcrTexte:
			v.ajouter(v.a.texte(w.Cle))
		case jeu.EcrNombre:
			v.ajouter(fmt.Sprint(w.Nombre))
		case jeu.EcrLettre:
			v.ajouter(string(jeu.LettreDuSac(w.Nombre)))
		case jeu.EcrBrut:
			v.ajouter(w.Brut)
		case jeu.EcrTitre:
			v.ajouter(v.titre(w.Nombre))
		case jeu.EcrEncore:
			v.ajouter(v.a.texte(langue.Msg(msgEncore)))
			v.redessiner()
			if v.lecture != nil {
				v.patienter()
			}
			for v.lecture == nil && !v.a.quitter {
				if k := v.a.touche(); k.Car == ' ' {
					break
				}
			}
			v.effacerMessage()
		}
	}
}

func (v *vuePartie) ajouter(s string) { v.message = append(v.message, []rune(s)...) }

// effacerMessage reproduit 0x40 : ligne vidée puis « Faim » et « Soif ».
func (v *vuePartie) effacerMessage() {
	v.archiver()
	v.message = v.message[:0]
	j := &v.p.Joueur
	if j.Nourriture < seuilFaim {
		v.ajouter(v.a.texte("prefixe.faim"))
	}
	if j.Soif() < seuilSoif {
		v.ajouter(v.a.texte("prefixe.soif"))
	}
	v.debutMessage = len(v.message)
}

// redessiner reproduit Redessine(23) : message, carte, barre d'état.
func (v *vuePartie) redessiner() {
	e := v.a.e
	v.a.musique = Musique{Genre: MusiqueNiveau, Niveau: v.p.Courant}
	v.dessinerCarte()
	v.animer()
	e.GotoXY(1, 1)
	e.ClrEol()
	if len(v.message) > Colonnes {
		e.GotoXY(1, 2)
		e.ClrEol()
		e.GotoXY(1, 1)
	}
	e.Ecrire(string(v.message))
	v.barreEtat()
	e.AvecPanneau(v.panneau())
	v.retenirTuiles()
	x, y := e.Curseur()
	e.GotoXY(x, y)
}

// dessinerCarte reproduit 0x11FC. Désorienté, le joueur reste au centre de l'écran et la
// carte glisse autour de lui (décalage de 0xE5C).
func (v *vuePartie) dessinerCarte() {
	e := v.a.e
	v.enVue = v.enVue[:0]
	v.fonds = [Lignes][Colonnes]Tuile{}
	v.decalage = Point{}
	dy, dx := 0, 0
	if j := v.p.Joueur; j.A(jeu.EffetDesoriente) {
		dy, dx = 12-j.Position.Y, 39-j.Position.X
		v.decalage = Point{X: dx, Y: dy}
		for y := 2; y <= jeu.Hauteur+1; y++ {
			e.GotoXY(1, y)
			e.ClrEol()
		}
	}
	for y := 1; y <= jeu.Hauteur; y++ {
		for x := 1; x <= jeu.Largeur; x++ {
			sy, sx := y+dy, x+dx
			if sy < 1 || sy > jeu.Hauteur || sx < 1 || sx > jeu.Largeur {
				continue
			}
			q := jeu.Position{Y: y, X: x}
			r, c, t := v.cellule(q)
			if t.Genre == TuileMonstre {
				v.enVue = append(v.enVue, t.Code)
			}
			if t.Genre == TuileMonstre || t.Genre == TuileObjet || t.Genre == TuileJoueur {
				v.fonds[sy][sx-1] = v.fondEn(q)
			}
			e.GotoXY(sx, sy+1)
			e.Couleur(c)
			e.EcrireTuile(r, t)
		}
	}
	e.Couleur(Blanc)
}

// terrainMontre : le terrain que l'écran peut montrer en q, et si la case est vue. La sortie
// du niveau 1 reste du sol sans le Silmaril ; amnésique, seule la vue du moment compte.
func (v *vuePartie) terrainMontre(q jeu.Position) (jeu.Case, bool) {
	p := v.p
	et := p.Etage()
	terrain := et.Carte.A(q)
	if p.Courant == 1 && q == et.Montee && !p.SortieVisible() {
		terrain = jeu.Sol
	}
	return terrain, et.Vu(q) && (!p.Joueur.A(jeu.EffetAmnesique) || p.Visible(q))
}

// halluciner : sous hallucination, monstres et objets changent d'aspect à chaque dessin
// (0xA9F tire un glyphe au hasard). Le hasard est celui de l'affichage, pas de la partie.
// Le glyphe se déduit de la tuile tirée, si bien que les deux s'accordent toujours.
func (v *vuePartie) halluciner(r rune, t Tuile) (rune, Tuile) {
	if !v.p.Joueur.A(jeu.EffetHallucine) {
		return r, t
	}
	if t.Genre == TuileMonstre {
		t.Code = v.de.Intn(jeu.NbEspeces) + 1
		return jeu.FicheEspece(t.Code).Symbole, t
	}
	t.Code = v.de.Intn(len(glyphesHallucines))
	return glyphesHallucines[t.Code], t
}

// glyphesHallucines : les symboles d'objets de l'original, dans l'ordre des catégories
// (jeu.CatOr … jeu.CatAmulette), si bien que l'indice tiré est la catégorie montrée.
var glyphesHallucines = []rune("$:¡?°/⌂=☼")

// cellule renvoie ce que montre la case q (0x11FC et 0xA9F) et ce qu'elle représente.
func (v *vuePartie) cellule(q jeu.Position) (rune, Couleur, Tuile) {
	p := v.p
	j := &p.Joueur
	if q == j.Position {
		if j.A(jeu.EffetGazeux) {
			return '~', Blanc, Tuile{Genre: TuileJoueur, Code: JoueurGazeux}
		}
		return '☻', Blanc, Tuile{Genre: TuileJoueur, Code: JoueurNormal}
	}
	if m := p.MonstreVisible(q); m != nil {
		r, t := v.halluciner(m.SymboleVu, Tuile{Genre: TuileMonstre, Code: m.Apparence})
		return r, Blanc, t
	}
	et := p.Etage()
	terrain, vu := v.terrainMontre(q)
	if o := p.ObjetEn(q); o != nil && o.Detecte && !vu {
		return o.Glyphe(), Blanc, Tuile{Genre: TuileObjet, Code: int(o.Categorie)}
	}
	if vu {
		if o := p.ObjetEn(q); o != nil {
			r, t := v.halluciner(o.Glyphe(), Tuile{Genre: TuileObjet, Code: int(o.Categorie)})
			return r, Blanc, t
		}
		return terrain.Glyphe(), Blanc, tuileTerrain(terrain)
	}
	if et.Cartographie && (terrain.EstMur() || terrain.EstCoin() || terrain == jeu.Escalier || terrain == jeu.Eau) {
		return terrain.Glyphe(), VertClair, tuileTerrain(terrain)
	}
	return ' ', Blanc, Tuile{}
}

// barreEtat reproduit 0x296 (regles/05 §3.2). Correction de regles/02 B13 : le bloc
// d'expérience montre « points/palier suivant » au lieu de « niveau/points » ; le niveau
// d'expérience reste sur la fiche de personnage.
func (v *vuePartie) barreEtat() {
	e := v.a.e
	e.GotoXY(1, Lignes)
	e.Ecrire(tronquer(v.ligneEtat(), Colonnes-1))
	e.ClrEol()
}

// ligneEtat : le texte de la barre d'état (niveau, or, PV, caractéristiques, CA, expérience).
func (v *vuePartie) ligneEtat() string {
	j := &v.p.Joueur
	t := v.a.texte
	signe := " "
	if j.CA() > 0 {
		signe = " +"
	}
	palier := "----"
	if s, ok := jeu.PalierSuivant(j.NiveauXP); ok {
		palier = fmt.Sprintf("%4d", s)
	}
	ligne := fmt.Sprintf("%s%2d%s%6d%s%4d/%3d%s%3d%s%3d%s%3d%s%s%d%s%4d/%s",
		t("etat.niv"), v.p.Courant, t("etat.or"), j.Or, t("etat.pv"), j.PV, j.PVMax,
		t("etat.int"), j.Int, t("etat.dex"), j.Dex, t("etat.for"), j.Force,
		t("etat.ca"), signe, j.CA(), t("etat.exp"), j.XP, palier)
	return ligne
}

// aide reproduit 0x6249 : la liste des commandes. Le Remaster montre toujours ses propres
// commandes, avec leurs touches actuelles.
func (v *vuePartie) aide() {
	e := v.a.e
	e.ClrScr()
	if !v.a.r.TouchesDOrigine() || v.a.r.Remaster() {
		v.aideRemappee()
		return
	}
	for n := msgAide1; n <= msgAideDerniere-1; n++ {
		if n == msgAideDepl || n == msgAideCtrl {
			e.WriteLn()
		}
		v.a.msg(n)
		e.WriteLn()
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}

// fiche reproduit la fiche de personnage « c » (0x4C49).
func (v *vuePartie) fiche() {
	e := v.a.e
	j := &v.p.Joueur
	t := v.a.texte
	e.ClrScr()
	e.GotoXY(18, 1)
	e.Ecrire("╔" + strings.Repeat("═", 43) + "╗")
	for y := 2; y <= 4; y++ {
		e.GotoXY(18, y)
		e.Ecrire("║")
		e.Couleur(FondVert)
		e.Ecrire(strings.Repeat(" ", 43))
		e.Couleur(Blanc)
		e.Ecrire("║")
	}
	titre := j.Nom
	if j.Race != jeu.RaceAucune { // Remaster : « Gimli, Nain Guerrier »
		titre += ", " + v.a.raceEtClasse(j.Race, j.Classe)
	}
	e.GotoXY(40-len([]rune(titre))/2, 3)
	e.Couleur(FondVert)
	e.Ecrire(tronquer(titre, 43))
	e.Couleur(Blanc)
	e.GotoXY(18, 5)
	e.Ecrire("╠" + strings.Repeat("═", 21) + "╤" + strings.Repeat("═", 21) + "╣")
	lignes := []struct {
		g, d   langue.Cle
		vg, vd int
	}{
		{"fiche.niveau", "fiche.experience", j.NiveauXP, j.XP},
		{"fiche.pv", "fiche.maxvie", j.PV, j.PVMax},
		{"fiche.force", "fiche.maxforce", j.Force, j.ForceMax},
		{"fiche.dexterite", "fiche.intelligence", j.Dex, j.Int},
		{"fiche.or", "fiche.ca", j.Or, j.CA()},
	}
	for i, l := range lignes {
		y := 6 + 2*i
		e.GotoXY(18, y)
		e.Ecrire("║ " + t(l.g) + strings.Repeat(" ", 7) + "│ " + t(l.d) + strings.Repeat(" ", 7) + "║")
		e.GotoXY(34, y)
		e.Ecrire(fmt.Sprint(l.vg))
		e.GotoXY(56, y)
		e.Ecrire(fmt.Sprint(l.vd))
		e.GotoXY(18, y+1)
		if i < len(lignes)-1 {
			e.Ecrire("╟" + strings.Repeat("─", 21) + "┼" + strings.Repeat("─", 21) + "╢")
		} else {
			e.Ecrire("╚" + strings.Repeat("═", 21) + "╧" + strings.Repeat("═", 21) + "╝")
		}
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}

// tableauDeChasse reproduit Ctrl+T (0x6A56) : nombre et nom des monstres tués, sur deux
// colonnes ; Sauron et Morgoth à part, sans compte.
func (v *vuePartie) tableauDeChasse() {
	e := v.a.e
	e.ClrScr()
	v.a.msg(182)
	e.Ecrire(" " + v.p.Joueur.Nom)
	x, y := 1, 3
	for i := 1; i <= jeu.NbEspeces; i++ {
		f := jeu.FicheEspece(i)
		n := v.p.Tues(i)
		if n == 0 || i == jeu.EspeceSauron || i == jeu.EspeceMorgoth {
			continue
		}
		e.GotoXY(x, y)
		ligne := ""
		if !f.Unique {
			ligne = fmt.Sprintf("%4d ", n)
		}
		nom := " " + v.a.texte(langue.Nom("monstre", i))
		if n > 1 && f.Symbole == 'E' {
			nom = v.a.texte("chasse.yeux")
		}
		if n > 1 && f.Symbole != 'C' && f.Symbole != 'E' {
			nom += "s"
		}
		e.Ecrire(ligne + nom)
		if y++; y > jeu.Hauteur {
			x, y = x+39, 3
		}
	}
	for _, i := range []int{jeu.EspeceSauron, jeu.EspeceMorgoth} {
		if v.p.Tues(i) != 0 {
			e.GotoXY(x, y)
			e.Ecrire("  " + v.a.texte(langue.Nom("monstre", i)))
			y++
		}
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}

// aideRemappee remplace l'aide d'origine quand des touches ont été changées : chaque
// commande avec sa touche actuelle, sur deux colonnes, puis les commandes Ctrl d'origine.
func (v *vuePartie) aideRemappee() {
	e := v.a.e
	titre := langue.Cle("aide.touches")
	if v.a.r.Remaster() {
		titre = "aide.touches_remaster"
	}
	e.Ecrire(v.a.texte(titre))
	e.WriteLn()
	e.WriteLn()
	actions := v.a.r.ActionsDuJeu()
	for i, a := range actions {
		e.GotoXY(2+(i%2)*40, 3+i/2)
		touche := string(v.a.r.Touche(a.Nom)) + "   "
		if a.Nom == "inventaire" { // « * » fait aussi l'inventaire, quelle que soit sa touche
			touche = string(v.a.r.Touche(a.Nom)) + ",* "
		}
		e.Ecrire(fmt.Sprintf("%s  %s", touche, v.a.texte(langue.Cle("action."+a.Nom))))
	}
	e.GotoXY(1, 4+(len(actions)+1)/2)
	if v.a.r.Remaster() { // les flèches et Échap, fixes
		e.Ecrire(v.a.texte("aide.remaster_fixes"))
		e.WriteLn()
		e.WriteLn()
	}
	for n := msgAideCtrl; n <= msgAideDerniere-1; n++ {
		v.a.msg(n)
		e.WriteLn()
	}
	e.GotoXY(65, Lignes)
	v.a.encore()
	e.ClrScr()
}
