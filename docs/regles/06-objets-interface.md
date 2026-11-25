# 06 — Objets : désignation, inventaire, sélection, équipement (MORIA4.COM v4.1.1)

Pseudo-code relevé instruction par instruction dans `principal.asm` (segment principal).
Complète la fiche [03](./03-objets.md) (§3.2, §5) ; les divergences sont regroupées au §11, les bugs au §12.
Confiance : **sûr** sauf mention.

## 0. Primitives utilisées

| Appel | Sens |
|---|---|
| `lcall 0x114c:0x17f7` / `0x1799` / `0x1882` / `0x1755` / `0x173c` | Write(chaîne) / Write(car : largeur) / Write(longint : largeur) / fin de Write / Writeln, sur Output (ds:E654) |
| `lcall 0x10e6:0x260` | GotoXY(X, Y) — 1ᵉʳ empilé = X ; coordonnée hors fenêtre → **ignoré** (le curseur ne bouge pas) |
| `0x10e6:0x227` / `0x20d` / `0x357` | ClrEol / ClrScr / ReadKey |
| `0x114c:0x8af` / `0x8be` / `0x8df` / `0x933` | ensemble vide / + élément / + intervalle lo..hi / test « x in E » |
| `msg(n)` (0x16A) | n > 0 : écrit le texte à la position courante. **n < 0** : efface d'abord la ligne de message (0x40), écrit, puis 0x1448 |
| 0x40 | efface la ligne de message (et y réécrit les indicateurs de faim / soif) |
| 0x1448 | `msg(192)` « -- encore -- » (avec son espace initial), attend la touche **Espace** (toute autre est ignorée), puis 0x11FC(1) si le curseur est en ligne 2, sinon 0x40 |
| 0x94 / 0xB3 | Write(' ') / Write('. ') (chaîne cs:0xB0 = « . ») |
| 0x11FC(n) | efface les lignes 1..n+1 et redessine la carte |
| 0x0(p) | signe du mot pointé : −1 / 0 / 1 |
| 0x296 | réaffiche la ligne d'état (Niv, Or, PV… CA) |

Aucune des routines de ce document ne tire de nombre aléatoire (`0x1162` / `0x1178` absents).

## 1. Désignation d'un objet — 0x557C (entrée réelle) et 0x5527 (sous-procédure)

`procs.txt` place le début à 0x5527 : c'est la **sous-procédure imbriquée** « pluriel » ; la
procédure elle-même commence en **0x557C**, après des chaînes `cs:` en ligne :

| cs: | chaîne exacte (entre guillemets) |
|---|---|
| 0x555C | "une" |
| 0x5560 | " +" |
| 0x5563 | "un" |
| 0x5566 | " (" |
| 0x5569 | " charges)" |
| 0x5573 | "  (" (deux espaces) |
| 0x5577 | " po)" |

**Signature** : `Designer(obj : ^Objet ; pluriel : boolean ; montrer : boolean)` (ret 8).
Empilés dans l'ordre obj, pluriel, montrer : l'appel `push obj, 1, 0` de 0x90C7 vaut
`Designer(obj, pluriel = vrai, montrer = faux)`.
- `pluriel` (bp+6) : autorise l'accord et l'écriture de la quantité ; recalculé en entrée :
  `pluriel := pluriel et (obj.quantité > 1)`.
- `montrer` (bp+4) : « tout dévoiler » (fin de partie, 0x637B et 0x64DB : `1, 1`) : fait
  écrire le vrai nom et le +N/charges comme si l'objet était identifié et connu. **N'agit pas
  sur les amulettes** (ni nom, ni valeur).

**Sous-procédure 0x5527 `S`** : `si pluriel (du parent) ou obj.cat = 7 alors Write('s')`.
Elle n'est appelée qu'aux endroits indiqués par `S` ci-dessous.

Appelants : inventaire 0x6080 (1,0) ; liste filtrée 0x61EC (1,0) ; trouvé 0x90C7 (1,0) ;
laissé 0x99F4 (**0,0**) ; volé 0x8412 (**0,0**) ; renommer 0x9B3D (1,0) ; identifier 0x9D3F
(1,0) ; brandir/revêtir 0x9D9F (1,0) ; portiez 0xA444 (1,0) ; enfilé 0xA72C (1,0) ; aviez
0xA821 (1,0) ; fin de partie 0x637B, 0x64DB (1,1).

```
Designer(obj, pluriel, montrer):
  pluriel := pluriel and obj.qte > 1
  Write(' ')                                   # 0x559B : TOUJOURS une espace en tête
  cas obj.cat :
  1 (nourriture) :                             # 0x55AD
      si pluriel : Write(obj.qte:0) sinon Write("une")
      msg(403) " ration" ; S ; msg(404) " alimentaire" ; S
  6, 7 (armure, arme) :                        # 0x5605
      si cat = 6 et type in [9..11] (gantelets) :
          si obj.connu(+13) : Write(vrai_nom)  sinon msg(424) "des gantelets"
          # jamais de +N pour des gantelets, même connus
      sinon :
          si obj.type = 12 : Write(obj.qte:0)  # flèches : quantité toujours écrite, même 1
          Write(vrai_nom)                      # ds:75FA + cat·0x2B8 + type·29
          si obj.qte > 1 : S                   # cat 7 : 's' même si pluriel = faux
          si obj.connu ou montrer :
              si obj.val(+9) >= 0 : Write(" +") ; Write(val:0)
              sinon               : Write(val:3)          # " -1", "-10"
      si obj ∈ {arme B922, armure B926, heaume B92A, cape B932, gantelets B92E} :
          msg(405) "  (en service)"
  2, 3 (potion, parchemin) :                   # 0x57B4
      si pluriel : Write(obj.qte:0)
      sinon      : Write(cat = 2 ? "une" : "un")
      msg(cat = 2 ? 406 " potion" : 407 " parchemin") ; S
      si identifié[cat][type] (ds:9A5E) ou montrer :
          Write(' ') ; Write(vrai_nom)
          si cat = 2 : si type in [6..13] : S
                       Write(" (") ; Write(couleur[type]) ; Write(')')   # couleur sans 's'
          sinon     : si type in {3, 9} : S                              # voir bug O1
      sinon si renommé[cat][type] (ds:9ABE) :
          msg(408) " renommé" ; si cat = 2 : Write('e') ; S
          Write(' ') ; Write(nom_donné)        # ds:8A22 + cat·0x2B8 + type·29
          si cat = 2 : Write(" (") ; Write(couleur[type]) ; S ; Write(')')
      sinon si cat = 3 :
          msg(409) " intitulé" ; S ; Write(' ') ; Write(titre[type])   # ds:9EF2 + type·29
      sinon (potion inconnue) :
          Write(' ') ; Write(couleur[type]) ; S                  # PAS de parenthèses
  4 (anneau) :                                 # 0x5AA3
      msg(410) "un anneau" ; Write(' ')
      si identifié ou montrer :
          Write(vrai_nom)
          si type in {4, 7, 9} et (obj.connu ou montrer) : même +N que les armes
          Write(" (") ; Write(matière[type]) ; Write(')')        # ds:A5E7 + 16·type
      sinon si renommé :
          msg(411) "renommé" ; Write(' ') ; Write(nom_donné) ; Write(" (") ; matière ; ')'
      sinon : Write(matière[type])
      pour k = 1..nb_doigts (B936) : si doigt[k] = obj : Write(" (") ; Write(k:0) ; Write(')')
  5 (baguette) :                               # 0x5D18
      msg(412) "une baguette" ; Write(' ')
      si identifié ou montrer :
          Write(vrai_nom)
          si obj.connu ou montrer : Write(" (") ; Write(|val|:0) ; Write(" charges)")
          Write(" (") ; Write(bois[type]) ; Write(')')            # ds:A877 + 16·type
      sinon si renommé : msg(413) "renommée" ; ' ' ; nom_donné ; " (" ; bois ; ')'
      sinon : Write(bois[type])
  8 (amulette) :                               # 0x5EE0
      si type = 0 : msg(414) "Un Silmaril"
      sinon :
          Write(gemme[obj.gemme(+11)])          # ds:A9D7 + 16·g (voir §11, D1)
          si obj.connu : Write(vrai_nom)        # les noms commencent par une espace
          si obj.maléfice(+14) = 0 (valeur connue) :
              Write("  (") ; Write(obj.prix(+0D, longint):0) ; Write(" po)")
  0 (or) :                                     # 0x5FA1
      Write(obj.val:0) ; msg(415) " pièces d'or"
```

**Exemples exacts** (sortie complète, espace initiale comprise) :

| Objet | `pluriel = 1` | `pluriel = 0` |
|---|---|---|
| 1 ration / 3 rations | `" une ration alimentaire"` / `" 3 rations alimentaires"` | `" une ration alimentaire"` |
| potion inconnue ×3 | `" 3 potions rouges"` | `" une potion rouge"` |
| potion identifiée ×2 | `" 2 potions empoisonnées (rouge)"`, `" 2 potions de guérison (rouge)"` | `" une potion empoisonnée (rouge)"` |
| potion renommée ×2 | `" 2 potions renommées toto (rouges)"` | `" une potion renommée toto (rouge)"` |
| parchemin inconnu ×2 | `" 2 parchemins intitulés <titre>"` | `" un parchemin intitulé <titre>"` |
| parchemin renommé | `" un parchemin renommé toto"` | |
| anneau connu enfilé doigt 2 | `" un anneau de protection +2 (d'étain) (2)"` | |
| anneau inconnu | `" un anneau d'étain"` | |
| baguette connue | `" une baguette de combat (5 charges) (de chêne)"` | |
| flèches connues ×15 en main | `" 15 fleches +0  (en service)"` | `" 15 fleches +0  (en service)"` |
| arme maudite connue | `" une épée -1"` ; `" une épée-10"` (largeur 3) | |
| gantelets inconnus portés | `" des gantelets  (en service)"` | |
| amulette, pouvoir et valeur connus | `" un rubis de chance  (340 po)"` | |
| amulette inconnue | `" un rubis"` (valeur inconnue : `+14 = 1` à la création) | |
| or | `" 125 pièces d'or"` (toujours au pluriel) | |

Articles : l'article fait partie du **vrai nom** pour armures et armes (« une armure de cuir »,
« un heaume », « des gantelets de force », « un arc ») et pour les gemmes (« un rubis »,
« une émeraude »). Les flèches n'ont pas d'article : leur nom est `" fleche"` (espace initiale,
sans accent) précédé de la quantité. Potions, parchemins, rations : « une » / « un » écrits en
dur, remplacés par la quantité seulement si `pluriel` et quantité > 1.

## 2. Inventaire `i` / `*` — 0x5FD2

Appelé par la commande `i` ou `*` (0xF3E7) et par `*` dans la sélection de T, I, R, a.

```
Inventaire():
  p := sac (B91E)
  si p = nil : msg(189) "Vous avez atteint" ; aller FIN        # bug B7 de la fiche + bug O3
  n := 0
  tant que p ≠ nil :
      n += 1
      GotoXY(1, n) ; ClrEol
      Write(lettre(n) : 2)          # n ≤ 26 : chr(0x60+n) ; sinon chr(0x40+n−26) ('A', 'B'…)
      Write("/  ")                  # cs:5FCE, barre + 2 espaces
      Designer(p, 1, 0) ; Writeln
      p := p.suivant
      si (n = 24 ou n = 48) et p ≠ nil :
          GotoXY(25, 65)            # 0x60B0 : coordonnées inversées → ignoré (bug O2)
          0x1448                    # « -- encore -- » à la position courante, attend Espace
          ClrScr ; GotoXY(1, 1)
FIN:
  GotoXY(1, 25) ; ClrEol ; GotoXY(65, 25) ; 0x1448
  0x11FC( n < 24 ? n : 23 )
```

Ligne affichée : `" a/   une ration alimentaire"` — lettre sur 2 colonnes, « / », **trois
espaces** (2 de la chaîne + 1 de la désignation). Pages de 24 lignes, au plus 2 sauts (48) ; au-delà
la liste défile sans pause.

## 3. Liste filtrée — 0x610B (paramètre : catégorie)

```
ListeFiltrée(cat):
  plusieurs := compteur[cat] (longint ds:B8C8 + 4·cat) > 1     # compte des UNITÉS, pas des lignes
  k := 0 ; ligne := 0
  pour chaque p du sac :
      k += 1                                  # la lettre reste celle de l'inventaire complet
      si p.cat = cat :
          ligne += 1 ; GotoXY(1, ligne) ; ClrEol
          Write(lettre(k) : 2) ; Write("/ ") ; ClrEol      # cs:6108, barre + 1 espace
          Designer(p, 1, 0)
          si plusieurs : Writeln
  si plusieurs :
      GotoXY(65, ligne+1) ; 0x1448 ; 0x11FC( ligne < 23 ? ligne+1 : 23 )
  sinon :
      0x1448                                  # « -- encore -- » à la suite, sur la même ligne
```

Ligne : `" c/  2 potions rouges"` (deux espaces). Pas de pagination (au-delà de 25 lignes la
liste défile). Une seule unité de la catégorie : l'objet s'affiche en ligne 1 suivi
immédiatement de « -- encore -- », sans redessin de la carte.

## 4. Sélection commune — 0xD2BB (et décodage de la lettre en 0xD57D)

**Signature** : `Sélection(cmd : char ; vivant : ^boolean)` (ret 6). `vivant` est le pointeur
d'état de la partie transmis à `lire` (0xBD2D) et, déréférencé, à `boire` (0xC8DD).
Sous-procédure 0xD2A4 `Refus(n)` : `msg(n)` (positif) puis `continuer := faux`.

```
Sélection(cmd, vivant):
  0x40 ; continuer := vrai
  # 1. Contrôles préalables (0xD2C8)
  cmd ∈ {T, R, a} : si nb_objets (B8C0) ≤ 0 : Refus(75) "Vous n'avez même plus un seul objet à abandonner."
                    sinon si cmd = a et carte[niv][lig_j][col_j] ≠ ' ' :
                         Refus(76) "Il y a déjà quelque chose à cet endroit."
  cmd = I : nb_objets ≤ 0 → Refus(11) "... mais il n'y a plus rien dans votre chargement!"
  cmd = l : compteur[3] ≤ 0 → Refus(1)  "Je ne vois pas de parchemins dans votre sac."
  cmd = b : compteur[2] ≤ 0 → Refus(22) "Et où voulez-vous que je trouve une potion ?"
  cmd = L : compteur[5] ≤ 0 → Refus(27) "Il vous faudrait pour cela une baguette...."
  cmd = E : compteur[4] ≤ 0 → Refus(34) "Vous n'avez aucun anneau a enfiler."
            sinon si doigt[k] ≠ nil pour tout k = 1..nb_doigts → Refus(154) "Et où voulez vous le mettre ?"
  cmd = B : compteur[7] ≤ 0 → Refus(174) "Vous n'avez rien a brandir."
  cmd = r : compteur[6] ≤ 0 → Refus(35) "Trouvez d'abord une armure à mettre."
            sinon si armure, heaume, cape ET gantelets portés → Refus(89) "Vous avez déjà tous ce qu'il vous faut !."
  si non continuer : fin
  # 2. Invite (0xD475), répétée tant qu'on tape '*'
  répéter :
      0x40
      msg(l:2 | b:23 | T:178 | L:158 | E:155 | B:67 | r:61 | I:66 | R:63 | a:77)   # textes §8
      msg(193) " ( * pour la liste )"
      touche := ReadKey
      si touche = '*' :
          cmd ∈ {T, I, R, a} → Inventaire()            # 0x5FD2
          l → ListeFiltrée(3) ; b → (2) ; L → (5) ; E → (4) ; B → (7) ; r → (6)
  jusqu'à touche ≠ '*'
  # 3. Décodage (0xD57D)
  si touche > '`' (0x60) : k := ord(touche) − 0x60  sinon : k := ord(touche) − 0x40 + 26
  0x40
  si k < 1 ou k > nb_lignes (B8C2) :
      si cmd ∈ {L, E, B, r, a} : msg(301) "Il n'y a pas d'objet de ce nom dans votre chargement." ; fin
      sinon (l, b, T, I, R)    : msg(−301) (même texte, effacement + « -- encore -- »)
                                 Sélection(cmd, vivant)   # récursion : contrôles ET invite refaits
                                 fin
  # 4. Objet = k-ième ligne du sac (0xD60C)
  si obj.cat = 1 et cmd ∈ {b, l} : msg(l ? 4 "Lire de la nourriture !? Ca ne va pas ?" : 102 "Désolé, ça ne se boit pas ...") ; fin
  cas cmd :
    T → Lancer(obj)                                  0xB8C7
    l → cat = 3 ? Lire(obj, vivant)        : msg(302) "Il n'y a rien de spécialement intéressant à lire là dessus."
    b → cat = 2 ? Boire(obj, vivant^)      : msg(26)  "Expliquez-moi donc comment boire ça !"
    L → cat = 5 ? Baguette(obj)            : msg(305) "Il faut être un très bon magicien, pour lancer un sort avec ça."
    E → cat = 4 ? Enfiler(obj) (0xA68A)    : msg(33)  "Vous allez souffrir, si vous essayez d'enfiler ça!"
        puis TOUJOURS (0xD734) : si obj.type = 8 et obj.val = 1 : 0x8E03 ; obj.val := 0     # bug B3
    B → cat = 7 ? Équiper(obj) (0x9D52)    : msg(68)  "Je ne considère pas cela comme une arme."
    r → cat = 6 ? Équiper(obj) (0x9D52)    : msg(46)  "Jamais vous ne réussirez à enfiler ça."
    I → Identifier(obj)                              0x9CA1
    R → Renommer(obj)                                0x9A91
    a → Abandonner(obj)                              0x99C5
```

Remarques :
- Décodage : `k = touche − 38` pour toute touche ≤ 0x60. Les **non-lettres sont acceptées** :
  `'` → a (1), `+` → 5, `0`..`9` → lignes 10..19, `:` → 20, `@` → 26, `A` → 27… ; au-dessus de
  `z`, `{` → 27. Échap (k = −11), Espace (−6), Entrée (−25) sont refusés. Une touche étendue
  (ReadKey = 0) est refusée et son 2ᵉ octet reste dans le tampon : il sera lu comme la commande
  suivante.
- La récursion refait les contrôles : si le sac s'est vidé entre-temps, on sort par le refus.
- Commande `l` : sous cécité (ds:B8ED) le répartiteur (0xF342) n'appelle pas 0xD2BB, sans message.
- Commande `I` directe : seulement si ds:B917 ≠ 0 (0xF41F, mode de mise au point) ; sinon
  `I` n'est utilisée que par le parchemin d'identification (0xC04B).

## 5. Identifier — 0x9CA1

```
Identifier(obj):
  si obj.cat in [2..5] : identifié[cat][type] := 1
  si obj.cat = 8 :
      si obj.maléfice(+14) ≠ 0 : obj.maléfice := 0      # 1ʳᵉ fois : la valeur en po apparaît
      sinon                    : obj.connu(+13) := 1     # 2ᵉ fois : le pouvoir apparaît
  sinon : obj.connu := 1                                  # y compris potions, parchemins, anneaux, baguettes
  si obj.cat = 1 et obj.qte = 1 : msg(183) "Un peu de nourriture."
  sinon : Designer(obj, 1, 0)                             # à la suite du texte déjà écrit
```

Pas de message d'introduction : après le parchemin, la ligne lit « C'est un parchemin
d'identification » (msg −10, déjà acquitté par « -- encore -- ») puis l'invite, puis
`" une baguette de combat (5 charges) (de chêne)"` seule sur la ligne effacée (0x40 de 0xD2BB).
Plusieurs rations : `" 3 rations alimentaires"`.

## 6. Brandir `B` / revêtir `r` — 0x9D52 (procédure non listée dans procs.txt)

0x9D48 = cs:" en main." ; la procédure commence en 0x9D52.

```
Équiper(obj):
  équipé := faux
  si obj = arme_en_main (B922) : msg(120) "Vous l'avez déjà à la main." ; fin       # sans 0x296
  0x40
  si obj.cat = 7 : msg(175) "Vous avez maintenant"  sinon msg(122) "Vous portez maintenant"
  Designer(obj, 1, 0)                     # écrit AVANT tout contrôle (voir bug O4)
  si obj.cat = 7 :
      Write(" en main.")
      B922 := obj                          # l'ancienne arme n'est pas testée (maléfice ignoré, B11)
      B882 := P[7][type].a (ds:9E7B + 4·type) + obj.val ; 0x227B (plafond 10 / 13)
  sinon (cat 6) :
      si Force (B874) > 28 : msg(200) "Elle est trop petite !"   # collé : "...de cuirElle est trop petite !"
      sinon :
          Write(". ")
          type 7 (heaume)       : si B92A ≠ nil : msg(−201) "Auriez vous deux têtes ???"
                                  sinon B92A := obj ; B87E := (signe(val) + val) div 2 ; équipé
          type 8 (cape)         : si B932 ≠ nil : msg(−121) "Ah non ! Pas plus d'une !"
                                  sinon B932 := obj ; B884 := obj.val ; équipé
          type 9..11 (gantelets): si B92E ≠ nil : msg(−121) ; sinon B92E := obj ; équipé
          autre (corps 1..6)    : si B926 ≠ nil : msg(−121)
                                  sinon B926 := obj ; B87C := P[6][type].a (ds:9E1B + 4·type) + val ; équipé
      CA (B880) := B87C + B87E
      si équipé et type ∉ [9..11] : obj.connu := 1      # après l'affichage : +N non montré ici
  0x296
```

Sorties : `"Vous avez maintenant une épée +2 en main."` ; `"Vous portez maintenant une
armure de cuir. "` ; emplacement pris : la ligne est effacée et remplacée par « Ah non ! Pas plus
d'une ! -- encore -- ». `div` = division entière signée (vers zéro) : heaume −1 → −1, +1 → 1,
+2 → 1, +3 → 2. Revêtir ne retire jamais la pièce déjà portée.

## 7. Abandonner `a` — 0x99C5, avec 0x8BD (déséquiper) et 0x15D3 (sortir du sac)

```
Abandonner(obj):                                   # 0x99C5
  Déséquiper(obj, ok, silencieux = faux)
  si ok :
      msg(118) "Vous laissez" ; Designer(obj, 0, 0)  # singulier (sauf flèches : " 15 fleches")
      SortirDuSac(obj, poser = vrai, tout = vrai)
      si obj.cat = 8 :
          0x7FB                                      # reconstruit la table des amulettes portées
          si amulette[0] (Silmaril, B894) = nil :
              B918 := 0
              si niveau = 1 : carte[1][78F1][78F3] := ' ' ; 0x428(78F1, 78F3, ' ')   # la sortie disparaît
      0x296

Déséquiper(var obj, var ok, silencieux):           # 0x8BD
  ok := vrai
  si obj ∈ {B926, B92A, B932, B92E} :
      si obj.maléfice : ok := faux ; si non silencieux : msg(79) "Un sort vous en empêche !"
      sinon : vider l'emplacement ; armure → B87C := 0 ; heaume → B87E := 0 ; cape → B884 := 0
      CA := B87C + B87E
  sinon si obj = B922 : B922 := nil ; B882 := 0         # pas de test de maléfice (B11)
  sinon pour k = 1..nb_doigts : si doigt[k] = obj :
      si obj.maléfice : ok := faux ; si non silencieux : msg(78) "Impossible, cet anneau porte un maléfice."
      sinon doigt[k] := nil                             # pas de re-malédiction des anneaux 5 / 19

SortirDuSac(obj, poser, tout):                      # 0x15D3 ; flèche = (cat 7, type 12) (0x52B)
  si non (flèche et non tout et qte ≠ 1) :
      compteur[cat] −= 1 ; nb_objets (B8C0) −= 1      # un lot de flèches compte pour 1
  si qte = 1 ou (flèche et tout) :                    # la ligne entière part
      Enlever(sac, obj) (0x14AB) ; nb_lignes −= 1 ; charge −= obj.poids
      si poser : en tête du sol du niveau (ds:AB27 + 4·niv) ; pos := joueur ; carte := glyphe(obj)
      sinon    : Libérer(obj) (0x63C)
  sinon :                                             # une unité d'une pile
      obj.qte −= 1
      si non flèche : charge −= obj.poids             # une flèche isolée ne diminue pas la charge
      si poser : copie := Allouer ; copie^ := obj^ (26 octets) ; copie.qte := 1 ;
                 en tête du sol, pos := joueur, carte := glyphe
```

`Enlever` (0x14AB) détache l'objet de la liste ; s'il n'est pas trouvé : « Bug dans
enleve,prévenir Tof au plus tôt  » + « -- encore -- ». Pour une amulette, il vide
`amulette[type]` puis reconstruit la table par 0x7FB (une 2ᵉ amulette du même type reste
active). Abandonner n'écrit rien après la désignation (pas de « . »). Les contrôles « sac vide »
et « case occupée » sont ceux de 0xD2BB (§4).

## 8. Enlever une armure `e` — 0x9F40 ; enfiler `E` — 0xA68A ; enlever un anneau `N` — 0xA74B

Chaînes cs: 0x9F38 "a", 0x9F3A "h", 0x9F3C "c", 0x9F3E "g".

```
EnleverArmure():                                   # 0x9F40
  0x40 ; fait := faux
  E := {} ; pour (lettre, emplacement) dans (a B926, h B92A, c B932, g B92E) : si porté : E += lettre
  si E = {} : msg(70) "Mais ! Vous ne portez pas d'armure !" ; aller FIN
  choix := ' '
  si a ∈ E : si h, c, g ∉ E : choix := 'a'
  sinon si h ∉ E : choix := (c ∈ E ? 'c' : 'g')     # bug O5 : cape + gantelets → cape d'office
  sinon si c ∉ E et g ∉ E : choix := 'h'
  tant que choix ∉ {a, c, h, g} :
      msg(87) "Que voulez vous enlever? (a - h - c - g)" ; choix := ReadKey
      si choix ∉ {a, c, h, g} : Write(#7) (bip) ; GotoXY(1, 1)     # l'invite est réécrite par-dessus
  p := emplacement(choix)
  si p = nil : msg(−203) "Mais vous n'en portez pas !"
  sinon si p.maléfice :
      a, c : msg(327) "Impossible. Il semble que votre armure soit ensorcellée."
      h    : msg(88)  "Vous ne réussissez qu'à vous tordre le cou !"
      g    : msg(79)  "Un sort vous en empêche !"
      fait := vrai
  sinon : vider ; a → B87C := 0 ; h → B87E := 0 ; c → B884 := 0 ; fait := vrai
  si non p.maléfice et fait : msg(184) "Vous portiez" ; Designer(p, 1, 0) ; Write(". ")
FIN : CA := B87C + B87E ; 0x296
```

Sortie : `"Vous portiez une armure de cuir +1. "`. Le choix accepte les 4 lettres quel que soit
ce qui est porté ; aucune touche n'annule.

```
Enfiler(obj):                                      # 0xA68A (contrôles préalables : §4)
  si obj ∈ doigt[1..nb_doigts] : msg(31) "Enfin quoi ! Vous l'avez déjà enfilé !" ; fin
  k := premier k ≥ 1 avec doigt[k] = nil           # boucle sans borne, garantie par 0xD2BB
  doigt[k] := obj
  msg(156) "Vous avez enfilé" ; Designer(obj, 1, 0) ; Write(". ")    # affiche déjà " (k)"
  si obj.type = 12 (coupe doigt) : 0x1448 ; 0x8D6D(k)
  # retour en 0xD734 : anneau d'identification (type 8, val 1) → 0x8E03, val := 0
```

Sortie : `"Vous avez enfilé un anneau d'or (1). "`.

```
EnleverAnneau():                                   # 0xA74B
  0x40
  si non AnneauPorté(0) (0x6D5 : un doigt non nil) : msg(29) "Mais! Vous ne portez aucun anneau !" ; fin
  répéter : 0x40 ; msg(157) "Lequel ?" ; c := ReadKey  jusqu'à c in ['1' .. chr(0x30 + nb_doigts)]
  0x40 ; k := Val(c)
  p := doigt[k]
  si p = nil : msg(28) "Vous n'avez pas d'anneau à cette main." ; fin
  si p.maléfice : msg(78) "Impossible, cet anneau porte un maléfice." ; fin
  doigt[k] := nil
  msg(421) "Vous aviez" ; Designer(p, 1, 0)       # plus de " (k)" : déjà retiré
  si p.type in {5, 19} : p.maléfice := 1
  Write(". ")
```

## 9. Encombrement — 0xD7C9 et l'abandon forcé

**Signature** `Encombrement(var ramasser : boolean ; vivant : ^boolean)` (ret 8). Seul appel :
**0xEB13**, dans la routine de **déplacement** 0xE96E (après le test du Huorn, avant de bouger).

```
Encombrement(ramasser, vivant):
  capacité (B8C6) := 0x26 − (0x20 − 2·Force) = 6 + 2·Force
  si capacité < 15 : capacité := 15
  si charge (B8C4) > capacité :
      0x40 ; msg(328) "Vous êtes trop chargé, vous devez laisser du matériel."
      ramasser := faux          # le pas a lieu, mais l'objet de la case d'arrivée n'est pas ramassé (0xECA3)
      0x1448                    # « -- encore -- », Espace
      Sélection('a', vivant)    # invite « Quel objet voulez-vous abandonner ? »
```

Le joueur **se déplace quand même** (0xEB16 : nouvelle position, 0xE28). L'abandon forcé
passe par les contrôles de 0xD2BB : si la case est occupée → « Il y a déjà quelque chose à cet
endroit. » et rien n'est lâché ; une lettre invalide → msg 301 **sans récursion** (cmd `a`), rien
n'est lâché. Le contrôle se répète à chaque pas tant que la charge dépasse la capacité.

## 10. Messages d'invite (rappel exact)

2 « Quel parchemin voulez-vous lire ? » · 23 « Quelle potion voulez-vous boire ? » · 178 « Quel
objet voulez-vous lancer? » · 158 « Avec quelle baguette ? » · 155 « Quel anneau enfiler ? » ·
67 « Quelle arme voulez-vous brandir ? » · 61 « Quelle armure voulez-vous revêtir ? » · 66 « Que
voulez-vous donc identifier ? » · 63 « Quel objet voulez-vous renommer ? » · 77 « Quel objet
voulez-vous abandonner ? » · 193 «  ( * pour la liste ) » (espace initiale).

## 11. Divergences avec la fiche 03

| # | Fiche 03 | Code |
|---|---|---|
| D1 | §1.4 : gemme attribuée = ds:AA77 + 16·g | La désignation lit **ds:A9D7 + 16·g**, la table chargée de MORIA4.DON (0x100C0) ; la permutation copiée en AA77 (0x3238) n'est jamais lue. Sans effet visible (g est tiré par objet) ; à reprendre pour l'oubli des gemmes de la potion amnésiante (probable) |
| D2 | §3.2 : potion « (couleur) » | Inconnue : **sans parenthèses** (« une potion rouge ») ; parenthèses seulement si identifiée ou renommée |
| D3 | §3.2 : « ( N po) » | `"  ("` + N + `" po)"` → « un rubis de chance  (340 po) » |
| D4 | §3.2 : rien sur les gantelets connus | Gantelets connus : vrai nom, **jamais de +N** |
| D5 | §3.3 : cat 2..5 « type identifié » ; « autres » : +13 | Cat 2..5 reçoivent **aussi** `+13 = 1` (charges et +N des anneaux visibles) |
| D6 | §5 `r` : refus puis « Vous portez maintenant … » | « Vous portez maintenant … » est écrit **avant** les refus (Force > 28 : texte collé ; emplacement pris : ligne effacée) |
| D7 | §5 `e` : invite « sautée si une seule pièce » | Aussi sautée (cape choisie) quand seules cape **et** gantelets sont portés (O5) |
| D8 | §5 : I sans contrôle | `I` : sac vide → msg 11 « ... mais il n'y a plus rien dans votre chargement! » |
| D9 | §5 : encombrement « en fin de tour » | Contrôlé **à chaque tentative de déplacement** ; le pas a lieu, le ramassage est annulé ; l'abandon forcé peut être esquivé |
| D10 | §1.3 : saisie « touche − 0x40 + 26 » | Exact, mais cela rend valides chiffres et ponctuation (§4) |
| D11 | 0x5527 dans procs.txt | 0x5527 = sous-procédure « s » ; entrée réelle 0x557C ; 0x9D52 (brandir/revêtir) est une procédure distincte de 0x9CA1 (identifier) |

## 12. Bugs relevés

**Corrigés dans le remaster** : O1, O2, O3, O4, O5, O7, O8 (voir [`bugs-corriges.md`](../bugs-corriges.md)).

| # | Adresse | Bug | Correction proposée | Confiance |
|---|---|---|---|---|
| O1 | 0x5923 | Pluriel des parchemins identifiés appliqué aux types {3, 9} : « 2 parchemins pour enchanter son armes », « … de protections » ; les adjectifs « topographique » (4) et « vierge » (16) ne s'accordent pas | accorder {4, 16} | sûr (intention : hypothèse) |
| O2 | 0x60B0 | Saut de page : `GotoXY(25, 65)` au lieu de (65, 25) → ignoré, « -- encore -- » en colonne 1 ; la 2ᵉ page n'est pas réindexée (GotoXY(1, 25..48)) et défile depuis le bas | GotoXY(65, 25) ; ligne := n − 24·page | sûr (rendu : probable) |
| O3 | 0x5FEC / 0x60EF | Sac vide : en plus du message 189 (B7), la variable `n` non initialisée est passée à 0x11FC | n := 0 ; msg 187 | sûr |
| O4 | 0x9D8C | Revêtir : désignation écrite avant les contrôles ; « Elle est trop petite ! » collé au nom | contrôler d'abord | sûr |
| O5 | 0xA14E | Enlever : avec cape + gantelets seuls, la cape est retirée sans demander | tester aussi `g ∉ E` | sûr |
| O6 | 0xA421 | Enlever : `p.maléfice` lu sur un pointeur non initialisé quand « Mais vous n'en portez pas ! » (lecture sans effet) | initialiser p := nil | sûr (inoffensif) |
| O7 | 0xD57D | Lettres : chiffres et ponctuation sélectionnent des lignes (« 0 » = 10ᵉ objet) ; touche étendue : 2ᵉ octet lu comme commande | n'accepter que a..z, A..Z ; Échap annule (B13) | sûr |
| O8 | 0xD7C9 / 0xEB13 | Surcharge : on avance quand même, et l'abandon « imposé » s'esquive par une mauvaise lettre | refuser le pas tant que charge > capacité | sûr |
| — | 0xD734 | B3 de la fiche confirmé (pas de test `cat = 4`, et exécuté même après « Vous allez souffrir… ») | | sûr |

## 13. À vérifier en jeu

1. Inventaire de plus de 24 lignes : position de « -- encore -- » et défilement de la 2ᵉ page (O2).
2. `r` avec Force > 28 : texte « …de cuirElle est trop petite ! » (O4).
3. `e` avec cape et gantelets seuls (O5).
4. Sélection par `0` ou `'` (O7).
5. Surcharge : le pas a-t-il lieu, l'objet d'arrivée reste-t-il au sol (O8) ?
