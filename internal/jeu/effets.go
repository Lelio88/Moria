package jeu

// Effets des potions, parchemins, baguettes et objets lancés (regles/03 §4) ; complétés
// dans les fichiers potions.go, parchemins.go et baguettes.go.

func (p *Partie) boire(*Objet)            {}
func (p *Partie) lire(*Objet)             {}
func (p *Partie) preparerBaguette(*Objet) {}
func (p *Partie) preparerLancer(*Objet)   {}
func (p *Partie) renommer(*Objet)         {}
func (p *Partie) diriger(Direction)       {}
func (p *Partie) nommerType(string)       {}
