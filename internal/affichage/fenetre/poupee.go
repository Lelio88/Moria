package fenetre

import (
	"fmt"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Poupée du personnage : des pièces de 32 × 32 de Dungeon Crawl (CC0, poupee/SOURCES.md)
// superposées dans l'ordre de Crawl : corps de la race, cape, armure, gantelets, heaume,
// arme en main. Elle sert à la fois de tuile du joueur sur la carte et de grand personnage
// de l'écran d'inventaire.
//
// Choix non évident : une seule image pour tous les gantelets, comme une seule image par
// catégorie d'objet sur la carte : des gantelets dessinés selon leur type trahiraient des
// gantelets non identifiés (de force, de dextérité ou de maladresse).

// corpsPoupee[race] : 0 (mode Origine) dessine l'humain.
var corpsPoupee = [...]string{"corps-1-humain", "corps-1-humain", "corps-2-nain", "corps-3-elfe", "corps-4-hobbit"}

// armuresPoupee[type] : armures de corps 1..6 (cuir … Mithril).
var armuresPoupee = [...]string{"", "armure-1-cuir", "armure-2-cuir-renforce", "armure-3-cotte-de-mailles",
	"armure-4-fer", "armure-5-cuirasse-acier", "armure-6-mithril"}

// armesPoupee[type] : armes 1..15, dans l'ordre de MORIA4.DON.
var armesPoupee = [...]string{"", "arme-01-poignard", "arme-02-dague", "arme-03-lance", "arme-04-massue",
	"arme-05-sabre", "arme-06-cimeterre", "arme-07-epee", "arme-08-epee-deux-mains", "arme-09-epee-elfique",
	"arme-10-hache", "arme-11-arc", "arme-12-fleche", "arme-13-dague-elfique", "arme-14-epee-de-glace",
	"arme-15-epee-vampirique"}

// piecesPoupee : les images de la poupée, de la plus basse à la plus haute.
func piecesPoupee(p ecrans.Poupee) []string {
	race := p.Race
	if race < 0 || race >= len(corpsPoupee) {
		race = 0
	}
	out := []string{corpsPoupee[race]}
	if p.Cape {
		out = append(out, "cape")
	}
	if p.Armure > 0 && p.Armure < len(armuresPoupee) {
		out = append(out, armuresPoupee[p.Armure])
	}
	if p.Gantelets {
		out = append(out, "gantelets")
	}
	if p.Heaume {
		out = append(out, "heaume")
	}
	if p.Arme > 0 && p.Arme < len(armesPoupee) {
		out = append(out, armesPoupee[p.Arme])
	}
	for i, n := range out {
		out[i] = fmt.Sprintf("%s.png", n)
	}
	return out
}

// ordresPoupee : la poupée dessinée dans le carré (x, y, taille).
func ordresPoupee(p ecrans.Poupee, x, y, taille int) []ordre {
	var out []ordre
	for _, n := range piecesPoupee(p) {
		out = append(out, ordre{genre: ordreTuile, x: x, y: y, l: taille, h: taille, image: n})
	}
	return out
}
