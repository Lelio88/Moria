# Provenance des mains en première personne

Images **créées pour Moria** : aucune ressource extérieure. Les modèles 3D (poings, bras,
torche, quinze armes) sont construits par [`mains.py`](./mains.py) à partir de formes simples,
puis rendus par Blender en pixel art, à la taille réelle de la vue du jeu (368 × 184).

Chaque pièce `<nom>.png` s'accompagne de `<nom>-zones.png` : rouge = peau, vert = manche,
que le jeu teinte selon la race, les gantelets et l'armure (`mains3d.go`). Un test vérifie
qu'il y a une pièce par arme de la poupée et qu'aucune image n'est inutilisée.

## Régénérer

Blender 4.2 ou plus récent (essayé avec 5.3), sans fenêtre, depuis ce dossier :

```bash
blender -b --factory-startup -P mains.py -- .              # toutes les pièces
blender -b --factory-startup -P mains.py -- . epee torche  # quelques-unes
```

Le rendu est déterministe : relancé, il redonne les mêmes octets. Si l'on déplace un poing
dans `mains.py` (`POING_DROIT`, `POING_GAUCHE`, `POING_OBJET`), sa projection doit être
reportée dans `mains3d.go` (`poingDroitX/Y`, `poingGaucheX/Y`, `poingObjetX/Y`).
