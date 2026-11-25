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
| Uniques placés avec les cases libres du niveau 1 : Morgoth ou Sauron parfois dans un mur | [01 B2](./regles/01-labyrinthe.md) | Uniques et Silmaril posés à la génération de leur niveau, sur une salle libre | `TestUniques_toujours_sur_une_salle_joignable` |
| Invocation : le monstre de tête existant téléporté si rien n'apparaît | [01 B6](./regles/01-labyrinthe.md), [04 B4](./regles/04-monstres.md) | Seul le monstre créé vient près du joueur | `TestInvoquer_sans_apparition` |
| Placement d'une apparition : lecture hors carte, boucle sans fin, division par zéro | [01 B10](./regles/01-labyrinthe.md), [04 B13](./regles/04-monstres.md) | Bornes d'abord, signe par `Random(2)`, essais bornés | `TestApparitions_a_distance` |
| 14e palier d'expérience lu hors des données : au niveau 14 chaque victime vide l'expérience | [02 B1](./regles/02-combat-progression.md) | Pas de palier au-delà du 13e ; plafond sur le dernier écart | `TestGagnerExperience_plafond_et_niveau` |
| Bonus de l'amulette d'expérience compté deux fois | [02 B2](./regles/02-combat-progression.md), [04 B17](./regles/04-monstres.md) | Compté une fois | `TestGagnerExperience_plafond_et_niveau` |
| Combat à mains nues : enchantement lu dans la table des interruptions | [02 B4](./regles/02-combat-progression.md) | Sans arme, enchantement et type nuls | `TestAttaquer_tue_et_rapporte` |
| Résurrection : doigts vides lus, boucle figée à 4 doigts | [02 B5](./regles/02-combat-progression.md), [04 B12](./regles/04-monstres.md) | Doigts existants seulement | `TestResurrection` |
| XP négative après une Succube | [02 B11](./regles/02-combat-progression.md) | Plancher à 0 | `TestGagnerExperience_plafond_et_niveau` |
| Perte de niveau au niveau 1 : PV max baissent quand même | [02 B12](./regles/02-combat-progression.md) | Rien n'est retiré au niveau 1 ; PV max ≥ 1 | `TestGagnerExperience_plafond_et_niveau` |
| Dextérité négative (Loup Garou) : toucher presque sûr | [04 B2, B5](./regles/04-monstres.md) | Dextérité d'au moins 1 | `TestAttaquer_tue_et_rapporte` |
| Éveil collectif des Œils et Huorns déclenché à tort (compteur qui dérive) | [04 B6](./regles/04-monstres.md) | Compte des dormeurs vivants | `TestApparitions_a_distance` |
| Épée de glace contre Sauron sans effet (branche morte) | [04 B10](./regles/04-monstres.md) | Dégâts doublés comme contre le Balrog | `TestAttaquer_tue_et_rapporte` |
| Morgoth effrayé immobile | [04 B14](./regles/04-monstres.md) | Il fuit | `TestMonstre_se_rapproche` |
| Piège posé par Morgoth sur un escalier | [04 B18](./regles/04-monstres.md) | Piège sur du sol seulement | `TestPiege_de_Morgoth_jamais_sur_un_escalier` |
| Possession du Silmaril : drapeau effacé par le vol d'une autre amulette, ou jamais effacé | [03 B4, B5](./regles/03-objets.md) | Possession calculée depuis le sac | `TestSortie_cachee_sans_Silmaril` |
| Maléfice de l'arme jamais vérifié | [03 B11](./regles/03-objets.md) | Une pièce portée maudite ne s'ôte pas, arme comprise | `TestKitDeDepart` |
| Silmaril de Morgoth créé sans poids ni drapeaux | [03 B15](./regles/03-objets.md) | Objet initialisé | `TestUniques_toujours_sur_une_salle_joignable` |
| Anneau qui s'enfile seul à la place d'un anneau maudit | [03 B16](./regles/03-objets.md) | Un anneau maudit n'est pas délogé | `TestRamasser_or_et_pile` |
| Pluriel des parchemins identifiés appliqué aux mauvais types | [06 O1](./regles/06-objets-interface.md) | Accord de « topographique » et « vierge » | `TestDesignation_formats_d_origine` |
| Saut de page de l'inventaire mal placé ; sac vide : « Vous avez atteint » | [06 O2, O3](./regles/06-objets-interface.md), [03 B7](./regles/03-objets.md) | « -- encore -- » en bas ; « Vous n'avez rien ! » | `terminal` (inventaire) |
| Revêtir : désignation écrite avant les refus | [06 O4](./regles/06-objets-interface.md) | Refus d'abord | `TestRevetir_et_enlever` |
| Enlever : la cape retirée sans demander avec cape et gantelets | [06 O5](./regles/06-objets-interface.md) | La pièce est demandée | `TestRevetir_et_enlever` |
| Chiffres et ponctuation désignent des objets ; aucune invite ne s'annule | [06 O7](./regles/06-objets-interface.md), [03 B13](./regles/03-objets.md) | Lettres seulement ; Échap annule | `TestSelection_lettre_invalide_ou_annulee` |
| Trop chargé : on avance quand même, l'abandon imposé s'esquive | [06 O8](./regles/06-objets-interface.md) | Pas refusé tant qu'on est trop chargé | `TestTrop_charge_refuse_le_pas` |
| Test de l'anneau d'identification sans contrôle de catégorie | [03 B3](./regles/03-objets.md) | Anneaux seulement | `TestEnfiler_et_oter_un_anneau` |
| Messages de la potion désaltérante inversés | [02 B9](./regles/02-combat-progression.md) | « Ahh! » quand on avait soif, « Hips ! » sinon | `TestDesalterante_messages` |
| Parchemin d'enchantement des armures muet pour le heaume et la cape | [03 B17](./regles/03-objets.md) | Message pour chaque pièce | `TestLire_effets` |
| La démolition ouvre la bordure | [01 B4](./regles/01-labyrinthe.md) | Ni le cadre ni les piliers renforcés ne tombent | `TestDemolition_ne_perce_pas_le_cadre` |
| Objet lancé qui retombe une case trop court | [02 B7](./regles/02-combat-progression.md) | Recul seulement contre un mur | `TestLancer_contre_un_mur` |
| Jet réussi en aveugle : « Vous n'avez rien ! » | [02 B6](./regles/02-combat-progression.md) | « Vous avez atteint un monstre. » | `TestLancer_une_fleche` |
| Table des dégâts lancés lue au mauvais pas : épée lancée à 0 | [03 B1](./regles/03-objets.md) | Dégâts du bon type | `TestLancer_une_fleche` |
| « Le monstre vous gêne ! » après avoir déséquipé l'objet | [03 B12](./regles/03-objets.md) | Contrôle avant de déséquiper | `TestLancer_une_fleche` |
| Baguette d'invisibilité qui téléporte aussi | [03 B9](./regles/03-objets.md) | Invisibilité seule | `TestBaguette_de_combat` |
| Coupe-doigt : mauvais doigt vidé, anneau dupliqué | [03 B2](./regles/03-objets.md) | Le doigt de l'anneau disparaît, les suivants glissent | `TestCoupe_doigt` |
| Baguettes de combat et d'absorption : un monstre à 0 PV survit | [04 B3](./regles/04-monstres.md) | Mort à 0 PV partout | `TestBaguette_de_combat` |
| Transmorphie incomplète | [04 B7](./regles/04-monstres.md) | Toute la fiche de la nouvelle espèce | `TestBaguette_de_combat` |
| La construction écrit │ sur un pilier | [01 B12](./regles/01-labyrinthe.md) | ┼ sur un pilier ; le cadre ne bouge pas | `TestBaguette_de_combat` |
