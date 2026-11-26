// Package langue résout les clés de textes du jeu vers la langue choisie.
//
// Le cœur ne manipule jamais de texte : il désigne un message par son numéro d'origine
// (Msg(42) = msg(42) de MORIA4.COM, regles/05 §3.1) ou un nom par sa liste et son rang
// (Nom("monstre", 19) = « Orc »). Chaque langue est un catalogue embarqué :
//
//   - fr_origine.txt : textes de MORIA4.DON, générés par cmd/extraire, jamais retouchés ;
//   - fr.txt : textes écrits en dur dans MORIA4.COM et textes propres au remaster ;
//   - en.txt : traduction anglaise (les clés absentes retombent sur le français) ;
//   - manuel_fr.txt (MORIA.TXT extrait tel quel) et manuel_fr_retouches.txt (lignes datées
//     que le remaster réécrit) ; manuel_en.txt (traduction, déjà retouchée).
//
// Le remaster réécrit quelques textes de 1986 (sexisme, accueil au seul masculin) : dans
// fr.txt, qui l'emporte sur fr_origine.txt, et dans les retouches du manuel. Les textes
// d'origine restent intacts dans legacy/ et dans les fichiers extraits.
//
// Format d'une ligne : `clé "valeur"`, la valeur entre guillemets Go (les espaces de tête
// et de fin comptent : l'original concatène ses messages). Les lignes vides et celles qui
// commencent par # sont ignorées.
//
// Exemple :
//
//	cat, _ := langue.Charger("fr")
//	cat.Texte(langue.Msg(43)) // « Vous allez entrer dans le labyrinthe de la Moria. »
package langue

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed *.txt
var fichiers embed.FS

// Cle désigne un texte du catalogue.
type Cle string

// Msg renvoie la clé du message n de l'original.
func Msg(n int) Cle {
	return Cle("msg." + strconv.Itoa(n))
}

// Nom renvoie la clé du rang i (1-based) d'une liste de noms : monstre, potion, parchemin,
// anneau, baguette, armure, arme, amulette, couleur, matiere, bois, gemme, syllabe.
func Nom(liste string, i int) Cle {
	return Cle(liste + "." + strconv.Itoa(i))
}

// Langues disponibles, dans l'ordre du menu de réglages.
var Langues = []string{"fr", "en"}

// Catalogue est l'ensemble des textes d'une langue.
type Catalogue struct {
	textes map[Cle]string
}

// Charger lit le catalogue d'une langue. Le français sert de repli à toute autre langue.
func Charger(code string) (*Catalogue, error) {
	c := &Catalogue{textes: map[Cle]string{}}
	noms := []string{"fr_origine.txt", "fr.txt"}
	if code != "fr" {
		noms = append(noms, code+".txt")
	}
	for _, n := range noms {
		brut, err := fichiers.ReadFile(n)
		if err != nil {
			return nil, fmt.Errorf("langue %q : %w", code, err)
		}
		if err := c.lire(n, brut); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *Catalogue) lire(nom string, brut []byte) error {
	sc := bufio.NewScanner(bytes.NewReader(brut))
	for num := 1; sc.Scan(); num++ {
		ligne := strings.TrimRight(sc.Text(), "\r")
		if ligne == "" || strings.HasPrefix(ligne, "#") {
			continue
		}
		cle, valeur, ok := strings.Cut(ligne, " ")
		if !ok {
			return fmt.Errorf("%s:%d : ligne sans valeur", nom, num)
		}
		texte, err := strconv.Unquote(strings.TrimSpace(valeur))
		if err != nil {
			return fmt.Errorf("%s:%d : valeur mal formée : %w", nom, num, err)
		}
		c.textes[Cle(cle)] = texte
	}
	return sc.Err()
}

// Texte renvoie le texte d'une clé, ou la clé entre crochets si elle manque (visible en
// jeu plutôt qu'un trou silencieux).
func (c *Catalogue) Texte(k Cle) string {
	if t, ok := c.textes[k]; ok {
		return t
	}
	return "[" + string(k) + "]"
}

// Manuel renvoie les lignes du manuel de la langue (MORIA.TXT pour le français, avec les
// retouches du remaster), ou du manuel français s'il n'est pas traduit.
func Manuel(code string) []string {
	brut, err := fichiers.ReadFile("manuel_" + code + ".txt")
	if err != nil {
		code = "fr"
		brut, _ = fichiers.ReadFile("manuel_fr.txt")
	}
	lignes := strings.Split(strings.TrimRight(string(brut), "\n"), "\n")
	if retouches, err := fichiers.ReadFile("manuel_" + code + "_retouches.txt"); err == nil {
		// Un bloc introuvable laisse le manuel tel quel ; TestManuel_retouches l'interdit.
		lignes, _ = retoucher(lignes, retouches)
	}
	return lignes
}

// Credits renvoie les lignes de l'écran des crédits (auteurs et licences des images, de la
// police, des musiques et des bruitages), dans la langue code, ou en français.
func Credits(code string) []string {
	brut, err := fichiers.ReadFile("credits_" + code + ".txt")
	if err != nil {
		brut, _ = fichiers.ReadFile("credits_fr.txt")
	}
	return strings.Split(strings.TrimRight(string(brut), "\n"), "\n")
}

// retoucher remplace dans lignes chaque bloc « <<< anciennes === nouvelles >>> » ; il
// signale le premier bloc dont les lignes d'origine sont introuvables.
func retoucher(lignes []string, brut []byte) ([]string, error) {
	for _, b := range blocsRetouches(string(brut)) {
		i := indexBloc(lignes, b.avant)
		if i < 0 {
			return lignes, fmt.Errorf("retouche du manuel introuvable : %q", b.avant)
		}
		nouvelles := append([]string{}, lignes[:i]...)
		nouvelles = append(nouvelles, b.apres...)
		lignes = append(nouvelles, lignes[i+len(b.avant):]...)
	}
	return lignes, nil
}

// blocRetouche : des lignes du manuel d'origine et leur remplacement.
type blocRetouche struct{ avant, apres []string }

func blocsRetouches(s string) []blocRetouche {
	var out []blocRetouche
	cur, dansAvant := -1, false
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		switch {
		case l == "<<<":
			out = append(out, blocRetouche{})
			cur, dansAvant = len(out)-1, true
		case l == "===" && cur >= 0:
			dansAvant = false
		case l == ">>>":
			cur = -1
		case cur >= 0 && dansAvant:
			out[cur].avant = append(out[cur].avant, l)
		case cur >= 0:
			out[cur].apres = append(out[cur].apres, l)
		}
	}
	return out
}

// indexBloc : la première ligne où bloc apparaît en entier dans lignes, ou -1.
func indexBloc(lignes, bloc []string) int {
	if len(bloc) == 0 {
		return -1
	}
	for i := 0; i+len(bloc) <= len(lignes); i++ {
		if slices.Equal(lignes[i:i+len(bloc)], bloc) {
			return i
		}
	}
	return -1
}

// Existe dit si la clé a un texte.
func (c *Catalogue) Existe(k Cle) bool {
	_, ok := c.textes[k]
	return ok
}
