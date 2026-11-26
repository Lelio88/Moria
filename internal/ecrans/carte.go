package ecrans

import (
	"fmt"
	"strings"
)

// Carte du niveau du Remaster (action « carte », M) : la carte de l'original, en tuiles,
// sur tout l'écran de la fenêtre, avec un titre, une légende et la touche pour revenir. La
// partie est figée tant qu'elle est ouverte (aucune commande n'est jouée) ; M ou Échap
// ramènent à la vue première personne.
//
// Choix non évident : la carte n'est que la vue de partie de l'original sans la vue
// première personne (Panneau.Vue3D nil) : ce que montre la carte est exactement ce que le
// joueur connaît, souvenirs et cases révélées compris.

// Carte : ce que la fenêtre dessine autour de la carte du niveau.
type Carte struct {
	Titre   string
	Aide    string
	Legende []EntreeLegende
}

// EntreeLegende : une tuile de la carte et ce qu'elle désigne.
type EntreeLegende struct {
	Tuile Tuile
	Texte string
}

// carte ouvre la carte du niveau jusqu'à M (la touche de « carte ») ou Échap.
func (v *vuePartie) carte() {
	v.carteOuverte = true
	defer func() { v.carteOuverte = false }()
	for !v.a.quitter {
		v.redessiner()
		k := v.a.touche()
		switch {
		case k.Speciale == Echap || k.Speciale == Fermeture:
			return
		case k.Speciale == Aucune:
			if a, ok := v.a.r.ActionDe(k.Car); ok && a == "carte" {
				return
			}
		}
	}
}

// carteDuNiveau : le titre, la légende et l'aide de la carte ouverte, ou nil.
func (v *vuePartie) carteDuNiveau() *Carte {
	if !v.carteOuverte {
		return nil
	}
	t := v.a.texte
	terrain := func(code int) Tuile { return Tuile{Genre: TuileTerrain, Code: code} }
	return &Carte{
		Titre: fmt.Sprintf(t("carte.titre"), v.p.Courant),
		Aide:  fmt.Sprintf(t("carte.aide"), strings.ToUpper(string(v.a.r.Touche("carte")))),
		Legende: []EntreeLegende{
			{Tuile{Genre: TuileJoueur}, t("carte.toi")},
			{terrain(TerrainEscalier), t("carte.escalier")},
			{terrain(TerrainMagasin), t("carte.magasin")},
			{terrain(TerrainEau), t("carte.eau")},
			{terrain(TerrainTrappe), t("carte.trappe")},
			{Tuile{Genre: TuileMonstre, Code: 19}, t("carte.monstre")},
			{Tuile{Genre: TuileObjet, Code: 0}, t("carte.objet")},
		},
	}
}
