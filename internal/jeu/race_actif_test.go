//go:build race

package jeu

// sousRace vaut vrai quand les tests tournent avec -race, qui ralentit la génération
// d'environ cent fois : les tests de propriété réduisent alors leur nombre de graines.
const sousRace = true
