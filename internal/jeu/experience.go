package jeu

// NiveauXPMax est le niveau d'expérience le plus haut (regles/02 §6).
const NiveauXPMax = 14

// PalierSuivant renvoie l'expérience à atteindre pour quitter le niveau n. Correction de
// regles/02 B1 : l'original lisait un 14e palier hors des données (810) ; au niveau 14 il
// n'y a pas de palier suivant.
func PalierSuivant(n int) (int, bool) {
	if n < 1 || n >= len(paliersExperience) {
		return 0, false
	}
	return paliersExperience[n], true
}
