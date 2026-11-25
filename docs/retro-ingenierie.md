# Rétro-ingénierie de Moria (MORIA4.COM v4.1.1, AJM86)

Ce que l'on sait du jeu d'origine, établi en lisant l'exécutable et ses données, puis en le
faisant tourner sous DOSBox-X. Sert de référence à la réécriture en Go. Les fichiers d'origine
sont intacts dans [`legacy/`](../legacy) ; les règles détaillées, sous-système par
sous-système, sont dans [`regles/`](./regles) :
[labyrinthe](./regles/01-labyrinthe.md), [combat et progression](./regles/02-combat-progression.md),
[objets](./regles/03-objets.md), [monstres](./regles/04-monstres.md),
[interface et partie](./regles/05-interface-partie.md). En cas d'écart, ces fiches font foi.

## L'exécutable

- `MORIA4.COM` est un EXE « MZ » compilé en **Turbo Pascal** (auteur signé « Tof » dans les
  messages de débogage). En-tête de 0x1DD0 octets : adresse virtuelle = offset fichier − 0x1DD0.
- Désassemblage : `objdump -D -b binary -m i8086` sur une tranche découpée avec `dd`.
- Touches de déplacement (routine vers 0xF078) : ASCII `2 4 6 8`, ou flèches / pavé
  numérique (codes étendus 0x48, 0x4B, 0x4D, 0x50). Direction = (code − '0') / 2.

## Le fichier de données `MORIA4.DON`

Chiffrement par flux, routine de lecture à 0xFB7B :

```
c = octet lu ; si c == 0xFF alors c = 0x1A      (évite le caractère de fin de fichier DOS)
clair = (c + précédent + 0xFE − 0x11) mod 0xFE  (précédent = dernier octet chiffré, initial 0x7B)
```

Un entier vaut `octet clair − 0x28` ; une chaîne finit par CR LF. Le chargeur (vers 0xFE06)
lit dans l'ordre :

| Bloc | Contenu |
|---|---|
| 31 chaînes de 72 car. | messages longs, aide des commandes |
| 90 chaînes de 50 car. | messages de jeu |
| 109 chaînes de 30 car. | messages courts, causes de mort, épitaphes |
| 25 chaînes de 15 car. | fragments (« ration », « potion », « pièces d'or »…) |
| 4×2 entiers | vecteurs de direction |
| 34 entiers | nombre de noms par catégorie (24, 24, 19, 22, 11, 15, 10), puis objets posés par niveau : 9 bases, 9 tirages, 9 bonus de la catégorie favorisée |
| 34 entiers | nombre de noms par catégorie (24, 24, 19, 22, 11, 15, 10), puis objets posés par niveau : 9 bases, 9 tirages, 9 bonus de catégorie favorisée |
| 24 / 19 / 22 / 10 chaînes | couleurs des potions, matières des anneaux, bois des baguettes, gemmes |
| 20 × 3 car. | syllabes des titres de parchemins |
| 35 monstres | 11 entiers, 3 booléens, 16 fréquences (une par niveau, indice 0 inutilisé), symbole, nom |
| noms d'objets | 24 potions, 24 parchemins, 19 anneaux, 22 baguettes, 11 armures, 15 armes, 10 amulettes |
| 125 entiers | poids de génération de chaque objet, dans l'ordre ci-dessus |
| 109 entiers | conservation des 24 parchemins, charges des 22 baguettes, CA des 11 armures, bonus des 15 armes, portée des baguettes, dégâts lancés des armes |
| 11 + 15 paires | prix des armures puis des armes au magasin (centaines, unités) |
| 13 paires | paliers d'expérience (valeur × multiplicateur) : 10, 20, 40, 80, 160, 320, 640, 1280, 2200, 3700, 6000, 9000, 14000 |

### Monstres : sens des champs (établi dans le code, voir regles/04-monstres.md)

Ordre de lecture : PV, défense, niveau, dés de dégâts (nombre puis faces), XP, dé d'attaque,
creusement des murs, chance et catégorie d'un objet porté, passe-muraille ; puis booléens
« invisible », « endormi à la naissance », « unique ». Aucun champ de vitesse. Article
féminin pour les symboles A, C, F, s.

## L'écran (observé)

- Mode texte 80×25. Ligne 0 : messages. Ligne 24 : `Niv 1 Or 0 PV 12/12 Int 14 Dex 14 For 16 CA 0 Exp 1/0`.
- Labyrinthe en traits fins (`┼ ─ │`) au pas d'un caractère, découvert autour du joueur `☻`.
- Création : « personage standart ? (o/n) » ; sinon 44 points à répartir entre force,
  dextérité et intelligence. Le personnage standard a For 16, Dex 14, Int 14, 12 PV.
- Inventaire de départ : une ration alimentaire, un arc +0, 13 flèches +0.

## Banc d'essai DOSBox-X (local, non versionné)

`_outils/pilote.ps1` fait tourner DOSBox-X (build **SDL2**) sur un **bureau Windows caché** :
la fenêtre n'apparaît jamais et ne prend jamais le focus. Les touches partent par
`PostMessage` avec des scancodes QWERTY fixes ; les captures viennent du raccourci interne
F10 (`_outils/moria.map`) et sont écrites dans `_outils/captures/`. Pièges rencontrés :

- La build SDL1 ignore les messages postés (elle lit le clavier par DirectInput).
- Un fichier de mapper remplace **toutes** les associations par défaut : il faut les déclarer toutes.
- DOSBox-X calque la disposition du DOS invité sur celle de l'hôte (AZERTY) :
  `keyboardlayout=us` dans `[dos]` est indispensable.
