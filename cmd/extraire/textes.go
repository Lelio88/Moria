package main

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/Lelio88/moria/internal/origine"
)

// Textes écrit le fichier de langue français d'origine : une ligne `clé "valeur"` par texte,
// valeur entre guillemets Go pour garder les espaces de tête et de fin (les messages de
// l'original se concatènent, « Vous frappez » + « le Rat »).
//
// Les messages gardent le numéro qu'ils ont dans msg(n) de l'original (regles/05 §3.1), ce
// qui permet de citer une adresse et un numéro de message dans le code du cœur.
func Textes(d *origine.Donnees) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("# Textes d'origine de Moria v4.1.1, extraits de legacy/MORIA4.DON par cmd/extraire.\n")
	b.WriteString("# Fichier généré : ne pas modifier à la main, les ajouts vont dans fr.txt.\n")
	section := func(prefixe string, debut int, textes [][]byte) {
		for i, t := range textes {
			fmt.Fprintf(&b, "%s.%d %s\n", prefixe, debut+i, strconv.Quote(origine.CP437ToUTF8(t)))
		}
	}
	section("msg", 1, d.Msg50)
	section("msg", 101, d.Msg30)
	section("msg", 301, d.Msg72)
	section("msg", 401, d.Msg15)
	noms := make([][]byte, len(d.Monstres))
	for i, m := range d.Monstres {
		noms[i] = m.Nom
	}
	section("monstre", 1, noms)
	section("potion", 1, d.Potions)
	section("parchemin", 1, d.Parchemins)
	section("anneau", 1, d.Anneaux)
	section("baguette", 1, d.Baguettes)
	section("armure", 1, d.Armures)
	section("arme", 1, d.Armes)
	section("amulette", 1, d.Amulettes)
	section("couleur", 1, d.Couleurs)
	section("matiere", 1, d.Matieres)
	section("bois", 1, d.Bois)
	section("gemme", 1, d.Gemmes)
	if len(d.Syllabes) < 60 {
		return nil, fmt.Errorf("syllabes : %d caractères, 60 attendus", len(d.Syllabes))
	}
	syllabes := make([][]byte, 20)
	for i := range syllabes {
		syllabes[i] = d.Syllabes[3*i : 3*i+3]
	}
	section("syllabe", 1, syllabes)
	return b.Bytes(), nil
}

// Manuel convertit MORIA.TXT (CP437, CR LF, fin de fichier 0x1A) en texte UTF-8.
func Manuel(brut []byte) []byte {
	if i := bytes.IndexByte(brut, 0x1a); i >= 0 {
		brut = brut[:i]
	}
	lignes := bytes.Split(brut, []byte{'\r', '\n'})
	var b bytes.Buffer
	for _, l := range lignes {
		b.WriteString(origine.CP437ToUTF8(l))
		b.WriteByte('\n')
	}
	return b.Bytes()
}
