package ecrans

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// Panneau est ce qu'un affichage peut montrer à côté de l'écran 80 × 25 pendant une partie :
// le journal des messages, l'équipement, le sac, les points de vie, la faim et la soif, et
// les noms qui servent aux bulles de survol. La fenêtre le dessine sous la carte ; le
// terminal l'ignore (il reste l'écran de l'original).
//
// Choix non évidents :
//   - Tout y est déjà traduit et composé par les écrans (désignations, libellés) : la
//     fenêtre ne connaît ni le cœur ni les langues, elle ne fait que placer du texte.
//   - Il ne dit rien de plus que l'original, sauf avec le réglage Infos détaillées
//     (Detail, Noms.Monstres), désactivé par défaut. Un objet non identifié reste désigné
//     comme dans l'inventaire.
//   - Le journal recueille la ligne de messages chaque fois qu'elle s'efface (l'original
//     n'en gardait aucune trace) ; « Faim » et « Soif » en tête de ligne n'y entrent pas,
//     le panneau les montre à part.
//
// Invariant : un panneau joint à un écran (Ecran.AvecPanneau) n'est plus jamais modifié :
// chaque dessin de la partie en construit un neuf.
type Panneau struct {
	Journal    []string     // messages, du plus ancien au plus récent (le dernier : la ligne en cours)
	Equipement []LigneObjet // arme, armure, heaume, gantelets, cape, puis un doigt par ligne
	Sac        []LigneObjet // dans l'ordre des lettres
	PV, PVMax  int
	Faim, Soif bool // les seuils de « Faim » et « Soif » en tête de la ligne de messages
	Titres     TitresPanneau
	Noms       NomsCases
	Detail     *Detail // nil sans le réglage Infos détaillées
	Menu       *Menu   // menu d'actions ouvert par un clic sur un objet, ou nil
	// Lot et Animations : les animations de la dernière commande (animations.go) ; un même
	// lot ne se joue qu'une fois.
	Lot        int
	Animations []Animation
	// Eclairees : les cases de l'écran que le joueur voit en ce moment (le reste de la carte
	// connue n'est qu'un souvenir) ; Joueur : sa case, centre de la torche.
	Eclairees [Lignes][Colonnes]bool
	Joueur    Point
	// Fonds : sous un monstre, un objet ou le joueur, le terrain vu de la case (zéro si elle
	// n'est pas vue), pour que la fenêtre ne le dessine pas sur du noir.
	Fonds [Lignes][Colonnes]Tuile
	// Poupee : ce que porte le héros, pour dessiner le joueur sur la carte.
	Poupee Poupee
	// Vue3D : la partie se montre en première personne (vue3d.go) ; nil sur la carte.
	Vue3D *Vue3D
	// Carte : la carte du niveau du Remaster est ouverte (carte.go) ; nil sinon.
	Carte *Carte
	// Tutoriel : la bulle du tutoriel en cours (tutoriel.go) ; nil sinon.
	Tutoriel *Tutoriel
}

// LigneObjet est un objet du sac ou un emplacement d'équipement.
type LigneObjet struct {
	Lettre      rune   // lettre du sac ; 0 pour un emplacement vide
	Emplacement string // libellé de l'emplacement (équipement seulement)
	Texte       string // désignation, comme dans l'inventaire
	Categorie   int    // jeu.Categorie (icône) ; sans objet si Lettre vaut 0
	Porte       bool   // l'objet du sac est porté (arme brandie, armure, anneau)
}

// TitresPanneau : libellés traduits du panneau.
type TitresPanneau struct {
	Journal, Equipement, Sac, PV, Faim, Soif, Nourriture, Eau, Effets, EnVue, Aucun string
}

// NomsCases : ce que dit la bulle de survol d'une case de carte, selon sa tuile.
type NomsCases struct {
	Terrains [NbTerrains]string
	Objets   [nbCategories]string // par jeu.Categorie
	Monstres [jeu.NbEspeces + 1]string
	// Monstre : nom générique, quand Monstres[espèce] est vide (sans Infos détaillées).
	Monstre, Joueur string
}

// nbCategories : jeu.CatOr (0) … jeu.CatAmulette (8).
const nbCategories = int(jeu.CatAmulette) + 1

// Detail : ce que montre le réglage Infos détaillées.
type Detail struct {
	Nourriture, NourritureMax int
	Eau, EauMax               int
	Effets                    []string // effets actifs, traduits
	Monstres                  []string // noms des monstres en vue (tels qu'ils paraissent)
}

// Menu : actions proposées pour un objet cliqué. Le choix d'une entrée (clic ou chiffre)
// revient à taper la touche de l'action puis la lettre de l'objet.
type Menu struct {
	Lettre  rune
	Entrees []string
}

// maxJournal : messages gardés au journal.
const maxJournal = 200

// Seuils de « Faim » et « Soif » (0x40, regles/05 §3.3).
const (
	seuilFaim = 100
	seuilSoif = 400
)

// effetsMontres : les effets que montre Infos détaillées (la soif, toujours active, n'en est
// pas un) et leur clé de texte.
var effetsMontres = []struct {
	e   jeu.Effet
	cle langue.Cle
}{
	{jeu.EffetAccelere, "effet.accelere"}, {jeu.EffetAveugle, "effet.aveugle"},
	{jeu.EffetAmnesique, "effet.amnesique"}, {jeu.EffetConfus, "effet.confus"},
	{jeu.EffetHallucine, "effet.hallucine"}, {jeu.EffetLevitation, "effet.levitation"},
	{jeu.EffetDesoriente, "effet.desoriente"}, {jeu.EffetPasseMuraille, "effet.passe_muraille"},
	{jeu.EffetInvisible, "effet.invisible"}, {jeu.EffetGazeux, "effet.gazeux"},
	{jeu.EffetProtege, "effet.protege"}, {jeu.EffetExtralucide, "effet.extralucide"},
}

// clesTerrains : clé du nom de chaque terrain (ecrans.Terrain*).
var clesTerrains = [NbTerrains]langue.Cle{
	TerrainSol: "case.sol", TerrainMur: "case.mur", TerrainEscalier: "case.escalier",
	TerrainEau: "case.eau", TerrainMagasin: "case.magasin", TerrainTrappe: "case.trappe",
	TerrainPiege: "case.piege",
}

// archiver met au journal la ligne de messages qui va s'effacer (hors « Faim » et « Soif »).
func (v *vuePartie) archiver() {
	debut := min(v.debutMessage, len(v.message))
	s := strings.TrimSpace(string(v.message[debut:]))
	if s == "" {
		return
	}
	v.journal = append(v.journal, s)
	if len(v.journal) > maxJournal {
		v.journal = slices.Delete(v.journal, 0, len(v.journal)-maxJournal)
	}
}

// panneau compose le panneau du dessin en cours.
func (v *vuePartie) panneau() *Panneau {
	j := &v.p.Joueur
	pn := &Panneau{
		Journal: slices.Clone(v.journal),
		PV:      j.PV, PVMax: j.PVMax,
		Faim: j.Nourriture < seuilFaim, Soif: j.Soif() < seuilSoif,
		Titres: v.titresPanneau(),
		Noms:   v.nomsCases(),
		Menu:   v.menu,
		Lot:    v.lot, Animations: v.animations,
		Fonds: v.fonds, Poupee: v.poupee(),
		Vue3D: v.vue3D(), Carte: v.carteDuNiveau(), Tutoriel: v.tutoriel(),
	}
	v.lumiere(pn)
	debut := min(v.debutMessage, len(v.message))
	if s := strings.TrimSpace(string(v.message[debut:])); s != "" {
		pn.Journal = append(pn.Journal, s)
	}
	for i, o := range v.p.Sac() {
		pn.Sac = append(pn.Sac, LigneObjet{Lettre: jeu.LettreDuSac(i + 1), Texte: v.designation(o),
			Categorie: int(o.Categorie), Porte: v.porte(o)})
	}
	pn.Equipement = v.lignesEquipement()
	if v.a.r.Details {
		pn.Detail = v.detail()
	}
	return pn
}

func (v *vuePartie) titresPanneau() TitresPanneau {
	t := v.a.texte
	return TitresPanneau{Journal: t("panneau.journal"), Equipement: t("panneau.equipement"),
		Sac: t("panneau.sac"), PV: t("panneau.pv"), Faim: t("panneau.faim"), Soif: t("panneau.soif"),
		Nourriture: t("panneau.nourriture"), Eau: t("panneau.eau"), Effets: t("panneau.effets"),
		EnVue: t("panneau.en_vue"), Aucun: t("panneau.aucun")}
}

func (v *vuePartie) nomsCases() NomsCases {
	t := v.a.texte
	n := NomsCases{Monstre: t("case.monstre"), Joueur: t("case.joueur")}
	for i, c := range clesTerrains {
		n.Terrains[i] = t(c)
	}
	for c := range n.Objets {
		n.Objets[c] = t(langue.Cle("categorie." + strconv.Itoa(c)))
	}
	if v.a.r.Details {
		for i := 1; i <= jeu.NbEspeces; i++ {
			n.Monstres[i] = t(langue.Nom("monstre", i))
		}
	}
	return n
}

// lignesEquipement : les cinq pièces puis les doigts, avec la lettre de l'objet porté.
func (v *vuePartie) lignesEquipement() []LigneObjet {
	eq := v.p.Equipement()
	t := v.a.texte
	places := []struct {
		cle langue.Cle
		o   *jeu.Objet
	}{
		{"panneau.arme", eq.Arme}, {"panneau.armure", eq.Armure}, {"panneau.heaume", eq.Heaume},
		{"panneau.gantelets", eq.Gantelets}, {"panneau.cape", eq.Cape},
	}
	var out []LigneObjet
	for _, pl := range places {
		out = append(out, v.ligneEmplacement(t(pl.cle), pl.o))
	}
	for k := 1; k <= v.p.Joueur.Doigts && k < len(eq.Anneaux); k++ {
		out = append(out, v.ligneEmplacement(t("panneau.doigt")+strconv.Itoa(k), eq.Anneaux[k]))
	}
	return out
}

func (v *vuePartie) ligneEmplacement(libelle string, o *jeu.Objet) LigneObjet {
	l := LigneObjet{Emplacement: libelle, Texte: v.a.texte("panneau.vide")}
	if o == nil {
		return l
	}
	l.Lettre, l.Texte, l.Categorie, l.Porte = v.lettreDe(o), v.designation(o), int(o.Categorie), true
	return l
}

// lettreDe : la lettre du sac d'un objet, 0 s'il n'y est pas.
func (v *vuePartie) lettreDe(o *jeu.Objet) rune {
	if i := slices.Index(v.p.Sac(), o); i >= 0 {
		return jeu.LettreDuSac(i + 1)
	}
	return 0
}

// objetDe : l'objet du sac de lettre l, ou nil.
func (v *vuePartie) objetDe(l rune) *jeu.Objet {
	for i, o := range v.p.Sac() {
		if jeu.LettreDuSac(i+1) == l {
			return o
		}
	}
	return nil
}

// porte : l'objet est l'arme brandie, une pièce d'armure ou un anneau à un doigt.
func (v *vuePartie) porte(o *jeu.Objet) bool {
	eq := v.p.Equipement()
	if o == eq.Arme || o == eq.Armure || o == eq.Heaume || o == eq.Gantelets || o == eq.Cape {
		return true
	}
	return slices.Contains(eq.Anneaux[:], o)
}

func (v *vuePartie) detail() *Detail {
	j := &v.p.Joueur
	d := &Detail{Nourriture: j.Nourriture, NourritureMax: jeu.NourritureDepart,
		Eau: j.Soif(), EauMax: jeu.SoifDepart}
	for _, e := range effetsMontres {
		if j.A(e.e) {
			d.Effets = append(d.Effets, v.a.texte(e.cle))
		}
	}
	if j.Paralyse() {
		d.Effets = append(d.Effets, v.a.texte("effet.paralyse"))
	}
	if j.Ralenti() {
		d.Effets = append(d.Effets, v.a.texte("effet.ralenti"))
	}
	for _, code := range v.enVue {
		nom := v.a.texte(langue.Nom("monstre", code))
		if !slices.Contains(d.Monstres, nom) {
			d.Monstres = append(d.Monstres, nom)
		}
	}
	return d
}
