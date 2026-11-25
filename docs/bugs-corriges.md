# Bugs de l'original corrigés dans le remaster

Chaque ligne est un écart volontaire avec le Moria d'origine. La colonne « Fiche » renvoie à
la description du bug, avec ses adresses dans le code machine, dans [`regles/`](./regles).
Une correction a toujours un test, qui échouerait avec le comportement d'origine.

| Bug | Fiche | Correction | Test |
|---|---|---|---|
| Escaliers jamais tirés en ligne 22 ni en colonne 78 | [01 B8](./regles/01-labyrinthe.md) | `Random(11)` et `Random(39)` : toutes les salles peuvent recevoir un escalier | `TestEscaliers_couvrent_toutes_les_salles` |
