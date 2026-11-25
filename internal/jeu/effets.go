package jeu

// Baguettes, objets lancés et renommage (regles/03 §3.5, §4.4, §5) ; complétés dans
// baguettes.go.

func (p *Partie) preparerBaguette(*Objet) {}
func (p *Partie) preparerLancer(*Objet)   {}
func (p *Partie) renommer(*Objet)         {}
func (p *Partie) diriger(Direction)       {}
