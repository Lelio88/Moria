// Package origine lit le fichier de données chiffré du Moria d'origine (MORIA4.DON, v4.1.1).
//
// Il ne sert qu'à l'outillage : le jeu n'en dépend pas à l'exécution. Il fournit la matière
// brute (textes, table des monstres, noms d'objets, poids de génération, paliers
// d'expérience) que l'outil d'extraction convertit en fichiers lisibles du projet.
//
// Choix non évidents :
//   - Le chiffrement est un flux chaîné relevé dans MORIA4.COM (routine 0xFB7B) :
//     clair = (c + précédent + 0xFE - 0x11) mod 0xFE, précédent initial 0x7B, l'octet 0xFF
//     valant 0x1A (le jeu évitait le caractère de fin de fichier DOS).
//   - L'ordre et la taille des blocs reproduisent le chargeur (unité 0xF98, vers 0xFE06).
//   - Les textes restent en octets CP437 : la conversion en UTF-8 se fait avec CP437ToUTF8.
//
// Invariant : Lire échoue (erreur explicite) si le fichier n'a pas exactement la structure
// attendue, plutôt que de renvoyer des tables décalées.
//
// Exemple :
//
//	brut, _ := os.ReadFile("legacy/MORIA4.DON")
//	d, err := origine.Lire(brut)
//	fmt.Println(origine.CP437ToUTF8(d.Monstres[0].Nom))
package origine

import (
	"bytes"
	"fmt"
	"strings"
)

// Tailles des blocs, dans l'ordre du chargeur.
const (
	nbMsg72, nbMsg50, nbMsg30, nbMsg15 = 31, 90, 109, 25
	nbCouleurs, nbMatieres, nbBois     = 24, 19, 22
	nbGemmes, nbMonstres               = 10, 35
	nbChampsMonstre                    = 30 // 11 entiers + 3 booléens + 16 fréquences
	nbPotions, nbParchemins            = 24, 24
	nbAnneaux, nbBaguettes             = 19, 22
	nbArmures, nbArmes, nbAmulettes    = 11, 15, 10
	nbPoids                            = 125
)

// Monstre est une ligne brute de la table des monstres.
type Monstre struct {
	Nom       []byte  // CP437, sans l'espace initial
	Symbole   byte    // caractère CP437 affiché sur la carte
	Entiers   [11]int // dans l'ordre de lecture du chargeur
	Booleens  [3]bool
	Frequence [16]int // par niveau ; l'indice 0 est inutilisé
}

// Donnees regroupe le contenu décodé de MORIA4.DON.
type Donnees struct {
	Attente                      []byte // message affiché pendant le chargement
	Msg72, Msg50, Msg30, Msg15   [][]byte
	Directions                   [8]int // 4 vecteurs (dx, dy)
	TableInconnue                []int  // 2e ligne numérique, sens à établir
	Couleurs, Matieres, Bois     [][]byte
	Gemmes                       [][]byte
	Syllabes                     []byte // 20 syllabes de 3 caractères
	Monstres                     []Monstre
	Potions, Parchemins, Anneaux [][]byte
	Baguettes, Armures, Armes    [][]byte
	Amulettes                    [][]byte
	Poids                        []int   // 125 poids de génération des objets
	TablesObjets                 [][]int // lignes numériques suivantes, sens à établir
	PaliersExperience            []int   // 13 paliers (valeur × multiplicateur)
}

// Dechiffrer applique le chiffrement inverse de MORIA4.DON à un contenu brut.
func Dechiffrer(brut []byte) []byte {
	clair := make([]byte, len(brut))
	prec := 0x7b
	for i, b := range brut {
		c := int(b)
		if c == 0xff {
			c = 0x1a
		}
		clair[i] = byte((c + prec + 0xfe - 0x11) % 0xfe)
		prec = c
	}
	return clair
}

// lecteur parcourt les lignes CR LF du contenu déchiffré.
type lecteur struct {
	lignes [][]byte
	pos    int
	err    error
}

func (l *lecteur) ligne() []byte {
	if l.err != nil {
		return nil
	}
	if l.pos >= len(l.lignes) {
		l.err = fmt.Errorf("fin de fichier inattendue à la ligne %d", l.pos)
		return nil
	}
	s := l.lignes[l.pos]
	l.pos++
	return s
}

func (l *lecteur) chaines(n int) [][]byte {
	out := make([][]byte, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, l.ligne())
	}
	return out
}

// entiers décode une ligne numérique : chaque octet vaut entier + 0x28.
func entiers(s []byte) []int {
	out := make([]int, len(s))
	for i, b := range s {
		out[i] = int(b) - 0x28
	}
	return out
}

// Lire déchiffre et découpe le contenu brut de MORIA4.DON.
func Lire(brut []byte) (*Donnees, error) {
	l := &lecteur{lignes: bytes.Split(Dechiffrer(brut), []byte("\r\n"))}
	d := &Donnees{Attente: l.ligne()}
	d.Msg72, d.Msg50 = l.chaines(nbMsg72), l.chaines(nbMsg50)
	d.Msg30, d.Msg15 = l.chaines(nbMsg30), l.chaines(nbMsg15)
	if dir := entiers(l.ligne()); len(dir) == 8 {
		copy(d.Directions[:], dir)
	} else if l.err == nil {
		l.err = fmt.Errorf("ligne des directions : %d valeurs, 8 attendues", len(dir))
	}
	d.TableInconnue = entiers(l.ligne())
	d.Couleurs, d.Matieres = l.chaines(nbCouleurs), l.chaines(nbMatieres)
	d.Bois, d.Gemmes = l.chaines(nbBois), l.chaines(nbGemmes)
	d.Syllabes = l.ligne()
	d.Monstres = lireMonstres(l)
	d.Potions, d.Parchemins = l.chaines(nbPotions), l.chaines(nbParchemins)
	d.Anneaux, d.Baguettes = l.chaines(nbAnneaux), l.chaines(nbBaguettes)
	d.Armures, d.Armes = l.chaines(nbArmures), l.chaines(nbArmes)
	d.Amulettes = l.chaines(nbAmulettes)
	lireTablesFinales(l, d)
	if l.err != nil {
		return nil, fmt.Errorf("lecture de MORIA4.DON : %w", l.err)
	}
	return d, nil
}

func lireMonstres(l *lecteur) []Monstre {
	out := make([]Monstre, 0, nbMonstres)
	for i := 0; i < nbMonstres; i++ {
		s := l.ligne()
		if l.err != nil {
			return out
		}
		if len(s) < nbChampsMonstre+2 {
			l.err = fmt.Errorf("monstre %d : ligne de %d octets, trop courte", i+1, len(s))
			return out
		}
		v := entiers(s[:nbChampsMonstre])
		m := Monstre{Symbole: s[nbChampsMonstre], Nom: bytes.TrimPrefix(s[nbChampsMonstre+1:], []byte(" "))}
		copy(m.Entiers[:], v[:11])
		for j := 0; j < 3; j++ {
			m.Booleens[j] = v[11+j] != 0
		}
		copy(m.Frequence[:], v[14:30])
		out = append(out, m)
	}
	return out
}

func lireTablesFinales(l *lecteur, d *Donnees) {
	d.Poids = entiers(l.ligne())
	if l.err == nil && len(d.Poids) != nbPoids {
		l.err = fmt.Errorf("poids de génération : %d valeurs, %d attendues", len(d.Poids), nbPoids)
		return
	}
	for l.err == nil && l.pos < len(l.lignes) {
		s := l.ligne()
		if len(s) == 0 {
			continue
		}
		d.TablesObjets = append(d.TablesObjets, entiers(s))
	}
	if n := len(d.TablesObjets); n > 0 {
		d.PaliersExperience = paliers(d.TablesObjets[n-1])
		d.TablesObjets = d.TablesObjets[:n-1]
	}
}

// paliers convertit la dernière ligne (paires valeur, multiplicateur) en seuils d'expérience.
func paliers(v []int) []int {
	out := make([]int, 0, len(v)/2)
	for i := 0; i+1 < len(v); i += 2 {
		out = append(out, v[i]*v[i+1])
	}
	return out
}

// cp437Haut donne les caractères Unicode des octets 0x80 à 0xFF de la page de code 437.
const cp437Haut = "ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜ¢£¥₧ƒáíóúñÑªº¿⌐¬½¼¡«»░▒▓│┤╡╢╖╕╣║╗╝╜╛┐└┴┬├─┼╞╟╚╔╩╦╠═╬╧╨╤╥╙╘╒╓╫╪┘┌█▄▌▐▀αßΓπΣσµτΦΘΩδ∞φε∩≡±≥≤⌠⌡÷≈°∙·√ⁿ²■ "

// cp437Bas donne les glyphes affichés par le mode texte PC pour les octets de contrôle 0x00-0x1F.
const cp437Bas = "\u0000☺☻♥♦♣♠•◘○◙♂♀♪♫☼►◄↕‼¶§▬↨↑↓→←∟↔▲▼"

// CP437ToUTF8 convertit un texte CP437 en UTF-8, avec les glyphes de l'écran PC pour les
// octets de contrôle (0x01 = ☺, le symbole de Sauron).
func CP437ToUTF8(s []byte) string {
	haut, bas := []rune(cp437Haut), []rune(cp437Bas)
	var sb strings.Builder
	for _, b := range s {
		switch {
		case b >= 0x80:
			sb.WriteRune(haut[b-0x80])
		case b < 0x20:
			sb.WriteRune(bas[b])
		default:
			sb.WriteByte(b)
		}
	}
	return sb.String()
}
