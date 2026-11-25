# Bugs de l'original corrigés dans le remaster

Chaque ligne est un écart volontaire avec le Moria d'origine. La colonne « Fiche » renvoie à
la description du bug, avec ses adresses dans le code machine, dans [`regles/`](./regles).
Une correction a toujours un test, qui échouerait avec le comportement d'origine.

| Bug | Fiche | Correction | Test |
|---|---|---|---|
| Escaliers jamais tirés en ligne 22 ni en colonne 78 | [01 B8](./regles/01-labyrinthe.md) | `Random(11)` et `Random(39)` : toutes les salles peuvent recevoir un escalier | `TestEscaliers_couvrent_toutes_les_salles` |
| Chute par trappe aux mêmes coordonnées : joueur parfois emmuré dans un pilier | [01 B1](./regles/01-labyrinthe.md) | Atterrissage sur la salle de sol libre la plus proche | `TestChute_jamais_emmure` |
| Sortie du niveau 1 stockée comme sol, recouvrable par un objet | [01 B5](./regles/01-labyrinthe.md) | La carte ne garde que le terrain ; la sortie est masquée à l'affichage et ne réagit pas sans Silmaril | `TestSortie_cachee_sans_Silmaril` |
| Départ sans contrôle (eau, trappe, sortie) | [01 B9](./regles/01-labyrinthe.md) | Nouveau tirage jusqu'à une salle de sol libre | `TestDepart_toujours_sur_une_salle_libre` |
| Création sans contrôle : Int négative, héros fou au premier tour | [02 B3](./regles/02-combat-progression.md), [05 B13](./regles/05-interface-partie.md) | Chaque caractéristique entre 3 et 18 | `TestCreation_valide` |
| Une fin de partie ne coupe pas le tour (double fin possible) | [05 B18](./regles/05-interface-partie.md) | La première fin compte, la partie ne bouge plus | `TestFins_par_commande` |
| `^F` annoncé par l'aide, seul `Q` abandonnait | [05 B1](./regles/05-interface-partie.md) | Ctrl+F et Q abandonnent | `terminal` (touches) |
| Fichier MORIA4.SCR fragile : écran muet sans fichier, table effacée, Saroumane et Voleur perdus, contrôle signé, nom de 16 caractères | [05 B2 à B8](./regles/05-interface-partie.md) | Table JSON lisible, cases vides absentes, nom de 15 caractères | `TestInserer_classement`, `TestCharger_Enregistrer` |
| Manuel jamais fermé, introuvable après une quinzaine de lectures | [05 B9](./regles/05-interface-partie.md) | Manuel embarqué (`internal/langue/manuel_fr.txt`) | `TestManuel_et_aide` |
| Nom vide refusé par un faux message sur Saroumane | [05 B12](./regles/05-interface-partie.md) | « Ca ne peut pas être votre nom ! » | `TestNom_deja_inscrit_refuse` |
| Table de victoire qui fait défiler l'écran | [05 B14](./regles/05-interface-partie.md) | Victoire en lignes 2-3, table ligne 5 ; l'écran ne défile jamais | `TestEcran_ne_defile_jamais` |
| Flèches de l'aide inversées | [05 B19](./regles/05-interface-partie.md) | Textes corrigés dans `fr.txt` | `TestManuel_et_aide` |
| Barre d'état « Exp niveau/points » trompeuse | [02 B13](./regles/02-combat-progression.md) | « Exp points/palier suivant » | `TestPartie_complete_jusqu_aux_scores` |
