package jeu

// Constantes de la découverte (0xE28, 0xA9F).
const (
	porteeBase    = 5 // portée de vue = niveau d'expérience + 5
	porteeRayonX  = 2
	anneauRayonX  = 17
	anneauTrappes = 10
)

// decouvrir reproduit 0xE28 : sauf aveugle, le joueur voit une bande de trois cases dans
// les quatre directions, jusqu'au premier mur (compris) ou à la portée ; l'anneau de rayon X
// éclaire en plus le carré 5 × 5 à travers les murs.
func (p *Partie) decouvrir() {
	p.visibles = [Hauteur + 1][Largeur + 1]bool{}
	j := &p.Joueur
	if j.A(EffetAveugle) {
		return
	}
	pos := j.Position
	p.eclairer(pos)
	portee := j.NiveauXP + porteeBase
	for _, d := range vecteurs[Bas:] {
		cote := Position{Y: d.X, X: d.Y} // perpendiculaire à la direction
		for k := 1; ; k++ {
			centre := Position{Y: pos.Y + k*d.Y, X: pos.X + k*d.X}
			for s := -1; s <= 1; s++ {
				p.eclairer(Position{Y: centre.Y + s*cote.Y, X: centre.X + s*cote.X})
			}
			if p.Etage().Carte.A(centre).EstMur() || k == portee {
				break
			}
		}
	}
	if p.porteAnneau(anneauRayonX) {
		p.rayonX(pos)
	}
}

func (p *Partie) rayonX(pos Position) {
	for dy := -porteeRayonX; dy <= porteeRayonX; dy++ {
		for dx := -porteeRayonX; dx <= porteeRayonX; dx++ {
			q := Position{Y: pos.Y + dy, X: pos.X + dx}
			loin := dy < -1 || dy > 1 || dx < -1 || dx > 1
			if loin && q.Y >= 2 && q.Y <= Hauteur-1 && q.X >= 2 && q.X <= Largeur-1 {
				p.eclairer(q)
			}
		}
	}
}

// eclairer reproduit 0xA9F : la case est vue (sauf amnésie : la carte ne retient rien) ;
// une trappe ou un piège caché s'y révèle si un anneau de détection a encore une charge.
func (p *Partie) eclairer(q Position) {
	if !DansLaCarte(q) {
		return
	}
	p.visibles[q.Y][q.X] = true
	e := p.Etage()
	if !p.Joueur.A(EffetAmnesique) {
		e.vu[q.Y][q.X] = true
	}
	switch e.Carte.A(q) {
	case TrappeCachee:
		if p.chargeDetection() {
			e.Carte.Poser(q, Trappe)
		}
	case PiegeCache:
		if p.chargeDetection() {
			e.Carte.Poser(q, Piege)
		}
	}
}

// porteAnneau et chargeDetection sont complétées avec les objets (regles/03 §4.3).
func (p *Partie) porteAnneau(int) bool  { return false }
func (p *Partie) chargeDetection() bool { return false }
