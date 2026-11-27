"""Mains du héros en première personne : modèles 3D et rendu en pixel art (Blender, sans fenêtre).

Ce script construit, pour chaque pièce, une main droite serrant l'arme (ou le poing nu), ou une
main gauche tenant la torche, puis la rend à la taille réelle de la vue du jeu (632 × 352 pixels,
vue3d.go : largeur3D × hauteur3D) sur fond transparent. Le jeu l'agrandit avec la vue.

Choix non évidents :
  - Rendu EEVEE sans anticrénelage, ombrage par paliers (Shader to RGB + rampe constante) et
    contour sombre d'un pixel ajouté après coup : le résultat se lit comme les tuiles de
    32 pixels et les murs texturés, pas comme une 3D lisse.
  - La peau et la manche sont rendues en gris : le jeu les teinte (peau de la race ou
    gantelets, couleur de l'armure). Chaque pièce s'accompagne donc d'une image de zones
    `<nom>-zones.png` : rouge = peau, vert = manche, le reste garde ses couleurs.
  - Chaque image couvre toute la vue : sa position dans l'image EST sa position à l'écran,
    sans métadonnée ; le jeu la décale et la tourne pour animer.
  - Les variantes (elfique, glace, vampirique) gardent la forme de leur famille, avec d'autres
    couleurs : ce qu'on tient ressemble à la pièce de la poupée.

Invariants : sortie déterministe (aucun aléa) ; au repos, le haut du tiers central de la vue
reste vide (mains3d_test.go) ; noms de fichiers = ceux qu'attend mains3d.go.

Usage (depuis ce dossier) :
    blender -b --factory-startup -P mains.py -- . [nom ...]
"""

import math
import os
import sys

import bpy
import bmesh
import numpy as np
from mathutils import Matrix, Vector

LARGEUR, HAUTEUR = 632, 352
OBJECTIF = 20.0  # mm, capteur 36 mm : demi-champ horizontal d'environ 42°

# Couleurs (linéaires approchées, vue « Standard »).
BLANC = (1.0, 1.0, 1.0)
CUIR = (0.10, 0.05, 0.025)
LAITON = (0.75, 0.52, 0.16)
ACIER = (0.50, 0.62, 0.86)  # froid : il reste gris acier sous la lumière orangée de la torche
BOIS = (0.30, 0.16, 0.07)
ETOUPE = (0.16, 0.12, 0.08)
FER_SOMBRE = (0.28, 0.28, 0.31)

# ---------------------------------------------------------------- scène


def vider():
    bpy.ops.wm.read_factory_settings(use_empty=True)
    sc = bpy.context.scene
    for moteur in ("BLENDER_EEVEE", "BLENDER_EEVEE_NEXT"):
        try:
            sc.render.engine = moteur
            break
        except TypeError:
            continue
    sc.render.resolution_x, sc.render.resolution_y = LARGEUR, HAUTEUR
    sc.render.resolution_percentage = 100
    sc.render.film_transparent = True
    sc.render.filter_size = 0.0
    sc.render.image_settings.file_format = "PNG"
    sc.render.image_settings.color_mode = "RGBA"
    sc.view_settings.view_transform = "Standard"
    sc.view_settings.look = "None"
    try:
        sc.eevee.taa_render_samples = 1
    except AttributeError:
        pass
    monde = bpy.data.worlds.new("monde")
    monde.color = (0, 0, 0)
    sc.world = monde

    cam = bpy.data.cameras.new("cam")
    cam.lens = OBJECTIF
    cam.sensor_width = 36
    cam.sensor_fit = "HORIZONTAL"
    cam.clip_start = 0.01
    oc = bpy.data.objects.new("cam", cam)
    oc.rotation_euler = (math.pi / 2, 0, 0)  # regarde vers +Y, haut = +Z
    sc.collection.objects.link(oc)
    sc.camera = oc

    soleil = bpy.data.lights.new("soleil", "SUN")
    soleil.energy = 3.0
    os_ = bpy.data.objects.new("soleil", soleil)
    # lumière venue d'en haut, de devant et un peu de gauche (la torche)
    os_.rotation_euler = Vector((-0.85, -0.35, 0.65)).to_track_quat("Z", "Y").to_euler()
    sc.collection.objects.link(os_)


def materiau(nom, couleur, zone, metal=False):
    """Matériau à paliers ; zone = 'peau', 'manche' ou '' (garde sa couleur)."""
    m = bpy.data.materials.new(nom)
    m.use_nodes = True
    n, l = m.node_tree.nodes, m.node_tree.links
    n.clear()
    sortie = n.new("ShaderNodeOutputMaterial")
    diff = n.new("ShaderNodeBsdfDiffuse")
    vers = n.new("ShaderNodeShaderToRGB")
    rampe = n.new("ShaderNodeValToRGB")
    rampe.color_ramp.interpolation = "CONSTANT"
    e = rampe.color_ramp.elements
    e[0].position, e[0].color = 0.0, (0.38, 0.38, 0.38, 1)
    e[1].position, e[1].color = 0.12, (0.68, 0.68, 0.68, 1)
    e3 = e.new(0.45)
    e3.color = (1.0, 1.0, 1.0, 1)
    mult = n.new("ShaderNodeMixRGB")
    mult.blend_type = "MULTIPLY"
    mult.inputs[0].default_value = 1.0
    mult.inputs[2].default_value = (*couleur, 1)
    l.new(diff.outputs[0], vers.inputs[0])
    l.new(vers.outputs[0], rampe.inputs[0])
    l.new(rampe.outputs[0], mult.inputs[1])
    couleur_finale = mult.outputs[0]
    if metal:  # un éclat franc sur les arêtes tournées vers la lumière
        brillant = n.new("ShaderNodeBsdfGlossy")
        brillant.inputs["Roughness"].default_value = 0.25
        v2 = n.new("ShaderNodeShaderToRGB")
        r2 = n.new("ShaderNodeValToRGB")
        r2.color_ramp.interpolation = "CONSTANT"
        r2.color_ramp.elements[0].color = (0, 0, 0, 1)
        r2.color_ramp.elements[1].position = 0.55
        r2.color_ramp.elements[1].color = (0.55, 0.55, 0.5, 1)
        add = n.new("ShaderNodeMixRGB")
        add.blend_type = "ADD"
        add.inputs[0].default_value = 1.0
        l.new(brillant.outputs[0], v2.inputs[0])
        l.new(v2.outputs[0], r2.inputs[0])
        l.new(couleur_finale, add.inputs[1])
        l.new(r2.outputs[0], add.inputs[2])
        couleur_finale = add.outputs[0]
    em = n.new("ShaderNodeEmission")
    l.new(couleur_finale, em.inputs[0])
    l.new(em.outputs[0], sortie.inputs[0])
    m["zone"] = zone
    return m


# ---------------------------------------------------------------- formes


def objet(nom, maillage, mat, parent):
    o = bpy.data.objects.new(nom, maillage)
    o.data.materials.append(mat)
    o.parent = parent
    bpy.context.scene.collection.objects.link(o)
    return o


def maillage(nom, construire):
    bm = bmesh.new()
    construire(bm)
    me = bpy.data.meshes.new(nom)
    bm.to_mesh(me)
    bm.free()
    return me


def cylindre(nom, mat, parent, a, b, r0, r1=None, cotes=10, lisse=True):
    """Tronc de cône de a à b (coordonnées locales du parent)."""
    r1 = r0 if r1 is None else r1
    a, b = Vector(a), Vector(b)
    lg = (b - a).length

    def c(bm):
        bmesh.ops.create_cone(bm, cap_ends=True, segments=cotes, radius1=r0, radius2=r1, depth=lg)

    o = objet(nom, maillage(nom, c), mat, parent)
    o.matrix_parent_inverse = Matrix.Identity(4)
    q = (b - a).normalized().to_track_quat("Z", "Y")
    o.matrix_basis = Matrix.Translation((a + b) / 2) @ q.to_matrix().to_4x4()
    if lisse:
        for p in o.data.polygons:
            p.use_smooth = True
    return o


def boule(nom, mat, parent, centre, rayon, ech=(1, 1, 1)):
    def c(bm):
        bmesh.ops.create_uvsphere(bm, u_segments=12, v_segments=8, radius=rayon)

    o = objet(nom, maillage(nom, c), mat, parent)
    o.location, o.scale = centre, ech
    for p in o.data.polygons:
        p.use_smooth = True
    return o


def boite(nom, mat, parent, centre, taille, biseau=0.006):
    def c(bm):
        bmesh.ops.create_cube(bm, size=1.0)

    o = objet(nom, maillage(nom, c), mat, parent)
    o.location, o.scale = centre, taille
    if biseau:
        mod = o.modifiers.new("biseau", "BEVEL")
        mod.width, mod.segments = biseau, 2
        mod.use_clamp_overlap = True
    return o


def anneau(nom, mat, parent, z, r_grand, r_petit, ech=(1, 1, 1)):
    me = bpy.data.meshes.new(nom)
    bm = bmesh.new()
    segs, cotes = 14, 6
    anneaux = []
    for i in range(segs):
        u = 2 * math.pi * i / segs
        centre = Vector((r_grand * math.cos(u), r_grand * math.sin(u), 0))
        rad = Vector((math.cos(u), math.sin(u), 0))
        anneaux.append([bm.verts.new(centre + r_petit * (math.cos(v) * rad + math.sin(v) * Vector((0, 0, 1))))
                        for v in (2 * math.pi * j / cotes for j in range(cotes))])
    for i in range(segs):
        a, b = anneaux[i], anneaux[(i + 1) % segs]
        for j in range(cotes):
            bm.faces.new((a[j], b[j], b[(j + 1) % cotes], a[(j + 1) % cotes]))
    bm.to_mesh(me)
    bm.free()
    o = objet(nom, me, mat, parent)
    o.location, o.scale = (0, 0, z), ech
    for p in o.data.polygons:
        p.use_smooth = True
    return o


def lame(nom, mat, parent, z0, z1, larg, epais, pointe, courbe=0.0, larg_bout=None):
    """Lame à section en losange (arête centrale), de z0 à z1 puis pointe ; courbe la plie vers -X."""
    larg_bout = larg if larg_bout is None else larg_bout

    def c(bm):
        pas = 8
        sections = []
        for i in range(pas + 1):
            t = i / pas
            z = z0 + (z1 - z0) * t
            w = (larg + (larg_bout - larg) * t) / 2
            dx = -courbe * t * t
            sections.append([bm.verts.new(v) for v in (
                (dx + w, 0, z), (dx, epais / 2, z), (dx - w, 0, z), (dx, -epais / 2, z))])
        bout = bm.verts.new((-courbe * 1.15 - larg_bout * 0.3, 0, z1 + pointe))
        for a, b in zip(sections, sections[1:]):
            for j in range(4):
                bm.faces.new((a[j], b[j], b[(j + 1) % 4], a[(j + 1) % 4]))
        for j in range(4):
            bm.faces.new((sections[-1][j], bout, sections[-1][(j + 1) % 4]))
        bm.faces.new(list(reversed(sections[0])))

    return objet(nom, maillage(nom, c), mat, parent)


# ---------------------------------------------------------------- mains et armes


def vide(nom, parent=None, echelle=1.0):
    v = bpy.data.objects.new(nom, None)
    v.parent, v.scale = parent, (echelle,) * 3
    bpy.context.scene.collection.objects.link(v)
    return v


def repere(nom, poing_, direction, devant=(0, 1, 0)):
    """Un repère dont l'axe Z suit l'objet tenu (direction), centré sur le poing (vue caméra)."""
    z = Vector(direction).normalized()
    y = Vector(devant)
    y = (y - y.dot(z) * z).normalized()
    x = y.cross(z)
    m = Matrix((x, y, z)).transposed().to_4x4()
    m.translation = Vector(poing_)
    v = vide(nom)
    v.matrix_world = m
    return v


def poing(parent, peau, gauche=False, r_poignee=0.012):
    """Un poing serré autour d'un manche d'axe Z local (repère de la main, déjà agrandi)."""
    s = -1 if gauche else 1
    boite("paume", peau, parent, (s * 0.030, -0.012, -0.002), (0.040, 0.075, 0.088), biseau=0.014)
    # doigts repliés : quatre anneaux autour du manche, les jointures dépassent devant
    for i, z in enumerate((0.031, 0.010, -0.011, -0.031)):
        anneau(f"doigt{i}", peau, parent, z, r_poignee + 0.012, 0.0115, ech=(1.05, 1.18, 1))
    # pouce, posé en travers par-dessus l'index ; poignet, qui rejoint le bras
    cylindre("pouce", peau, parent, (s * 0.03, -0.035, 0.035), (-s * 0.012, 0.022, 0.048), 0.012, 0.010)
    cylindre("poignet", peau, parent, (s * 0.03, -0.02, -0.02), (s * 0.05, -0.06, -0.07), 0.032, 0.034)


def bras(peau, manche, poing_, coude):
    """L'avant-bras en repère caméra : la peau du poignet, puis la manche jusqu'au coude."""
    p, c = Vector(poing_), Vector(coude)
    u = (c - p).normalized()
    e = ECHELLE_MAIN
    cylindre("poignet", peau, None, p, p + u * 0.05 * e, 0.030 * e, 0.033 * e)
    cylindre("manche", manche, None, p + u * 0.035 * e, c, 0.046 * e, 0.066 * e)
    anneau_libre("revers", manche, p + u * 0.04 * e, u, 0.049 * e, 0.010 * e)


def anneau_libre(nom, mat, centre, axe, r_grand, r_petit):
    v = vide(nom + "-repere")
    v.matrix_world = Matrix.Translation(centre) @ axe.to_track_quat("Z", "Y").to_matrix().to_4x4()
    return anneau(nom, mat, v, 0, r_grand, r_petit)


def plaque(nom, mat, parent, profil, epais, biseau=0.004):
    """Une plaque d'épaisseur epais (axe Y) taillée selon un profil (x, z) : fer de hache, empennage."""

    def c(bm):
        avant = [bm.verts.new((x, -epais / 2, z)) for x, z in profil]
        arriere = [bm.verts.new((x, epais / 2, z)) for x, z in profil]
        bm.faces.new(avant)
        bm.faces.new(list(reversed(arriere)))
        n = len(profil)
        for i in range(n):
            j = (i + 1) % n
            bm.faces.new((avant[j], avant[i], arriere[i], arriere[j]))
        bmesh.ops.recalc_face_normals(bm, faces=bm.faces)

    o = objet(nom, maillage(nom, c), mat, parent)
    if biseau:
        mod = o.modifiers.new("biseau", "BEVEL")
        mod.width, mod.segments = biseau, 1
        mod.use_clamp_overlap = True
    return o


def poignee_epee(parent, mats, longueur=0.11, garde=0.17):
    cylindre("fusee", mats["cuir"], parent, (0, 0, -longueur / 2 - 0.01), (0, 0, longueur / 2), 0.016)
    boule("pommeau", mats["garde"], parent, (0, 0, -longueur / 2 - 0.028), 0.024, ech=(1, 0.8, 1))
    boite("garde", mats["garde"], parent, (0, 0, longueur / 2 + 0.012), (garde, 0.030, 0.022), biseau=0.008)


def lame_courte(longueur, larg, garde):
    def f(parent, mats):
        poignee_epee(parent, mats, longueur=0.10, garde=garde)
        lame("lame", mats["lame"], parent, 0.07, 0.07 + longueur, larg, 0.010, longueur * 0.3,
             larg_bout=larg * 0.8)
    return f


def epee(parent, mats):
    poignee_epee(parent, mats)
    lame("lame", mats["lame"], parent, 0.075, 0.68, 0.060, 0.011, 0.11, larg_bout=0.048)


def epee_elfique(parent, mats):
    poignee_epee(parent, mats, garde=0.13)
    for s in (-1, 1):  # quillons terminés par une perle
        boule(f"quillon{s}", mats["garde"], parent, (s * 0.068, 0, 0.085), 0.016)
    lame("lame", mats["lame"], parent, 0.075, 0.74, 0.046, 0.009, 0.13, larg_bout=0.030)


def epee_deux_mains(parent, mats):
    cylindre("fusee", mats["cuir"], parent, (0, 0, -0.20), (0, 0, 0.06), 0.017)
    boule("pommeau", mats["garde"], parent, (0, 0, -0.22), 0.028, ech=(1, 0.8, 1))
    boite("garde", mats["garde"], parent, (0, 0, 0.075), (0.26, 0.034, 0.026), biseau=0.009)
    lame("lame", mats["lame"], parent, 0.09, 0.86, 0.074, 0.013, 0.12, larg_bout=0.058)


def sabre(courbe, larg, larg_bout, longueur, garde):
    def f(parent, mats):
        poignee_epee(parent, mats, longueur=0.10, garde=garde)
        lame("lame", mats["lame"], parent, 0.07, 0.07 + longueur, larg, 0.010, 0.08,
             courbe=courbe, larg_bout=larg_bout)
    return f


def lance(parent, mats):
    cylindre("hampe", mats["bois"], parent, (0, 0, -0.40), (0, 0, 1.05), 0.017, lisse=False)
    cylindre("douille", mats["lame"], parent, (0, 0, 1.02), (0, 0, 1.10), 0.022, 0.017)
    lame("fer", mats["lame"], parent, 1.10, 1.20, 0.070, 0.012, 0.14, larg_bout=0.060)


def massue(parent, mats):
    cylindre("prise", mats["cuir"], parent, (0, 0, -0.09), (0, 0, 0.09), 0.019)
    cylindre("tete", mats["bois"], parent, (0, 0, 0.08), (0, 0, 0.50), 0.024, 0.056, lisse=False)
    boule("bout", mats["bois"], parent, (0, 0, 0.50), 0.056, ech=(1, 1, 0.6))
    for i in range(7):
        for z in (0.30, 0.42):
            u = 2 * math.pi * (i + (0.5 if z > 0.4 else 0)) / 7
            r = 0.024 + (0.056 - 0.024) * (z - 0.08) / 0.42
            boule(f"clou{i}-{z}", mats["fer"], parent, (r * math.cos(u), r * math.sin(u), z), 0.011)


def hache(parent, mats):
    cylindre("manche", mats["bois"], parent, (0, 0, -0.12), (0, 0, 0.56), 0.018, lisse=False)
    profil = [(0.03, 0.42), (-0.04, 0.45), (-0.14, 0.37), (-0.165, 0.48), (-0.14, 0.61),
              (-0.04, 0.53), (0.03, 0.57), (0.06, 0.545), (0.06, 0.445)]
    # le fer tourné vers l'extérieur : le milieu de la vue reste libre
    profil = [(-1.35 * x, 0.50 + 1.35 * (z - 0.50)) for x, z in reversed(profil)]
    plaque("fer", mats["lame"], parent, profil, 0.024)
    cylindre("douille", mats["fer"], parent, (0, 0, 0.40), (0, 0, 0.60), 0.024)


def arc(parent, mats):
    cote = Vector((-0.85, 0.55, 0)).normalized()  # le bois se cambre vers l'avant et le milieu
    pts = []
    for i in range(13):
        t = -1 + 2 * i / 12
        pts.append(Vector((0, 0, 0.46 * t)) + cote * (0.15 * (1 - t * t) - 0.15 + 0.03 * t ** 4))
    for i, (a, b) in enumerate(zip(pts, pts[1:])):
        t = abs((i + 0.5) / 6 - 1)
        cylindre(f"branche{i}", mats["bois"], parent, a, b, 0.017 - 0.009 * t, 0.017 - 0.009 * t, cotes=8)
    milieu = pts[6]
    cylindre("poignee", mats["cuir"], parent, milieu - Vector((0, 0, 0.06)), milieu + Vector((0, 0, 0.06)), 0.020)
    cylindre("corde", mats["corde"], parent, pts[0], pts[-1], 0.0045, cotes=6)


def fleche(parent, mats):
    cylindre("fut", mats["bois"], parent, (0, 0, -0.26), (0, 0, 0.44), 0.008, cotes=6)
    lame("pointe", mats["lame"], parent, 0.43, 0.46, 0.032, 0.008, 0.06, larg_bout=0.030)
    for k, ang in enumerate((0, 2.1, 4.2)):
        pl = plaque(f"plume{k}", mats["plume"], parent,
                    [(0.006, -0.25), (0.030, -0.22), (0.030, -0.13), (0.006, -0.11)], 0.003, biseau=0)
        pl.rotation_euler = (0, 0, ang)


def torche(parent, mats):
    cylindre("baton", mats["bois"], parent, (0, 0, -0.16), (0, 0, 0.26), 0.019, 0.023, lisse=False)
    cylindre("etoupe", mats["etoupe"], parent, (0, 0, 0.22), (0, 0, 0.33), 0.034, 0.029)
    for i, z in enumerate((0.235, 0.28)):
        anneau(f"lien{i}", mats["fer"], parent, z, 0.034, 0.006)


def rien(parent, mats):
    pass


# Poses (repère caméra : X à droite, Y devant, Z en haut). Les poings tombent sur les
# constantes de mains3d.go (poingDroitX/Y, poingGaucheX/Y, poingObjetX/Y), en pixels de vue.
ECHELLE_MAIN = 1.35  # mains un peu grossies, comme dans les jeux en première personne
POING_DROIT, COUDE_DROIT = (0.35, 0.70, -0.23), (0.56, 0.30, -0.60)
POING_GAUCHE, COUDE_GAUCHE = (-0.35, 0.70, -0.21), (-0.54, 0.30, -0.60)
POING_OBJET, COUDE_OBJET = (-0.15, 0.70, -0.21), (-0.42, 0.22, -0.58)
EN_AVANT = (0.12, 0.75, 0.66)  # une lame tenue devant soi, pointe vers le haut
DEBOUT = (0.14, 0.28, 0.95)    # une hampe ou un arc tenu droit

ELFE = {"lame": (0.80, 0.87, 0.84), "garde": (0.80, 0.68, 0.26), "cuir": (0.06, 0.16, 0.07)}
GLACE = {"lame": (0.60, 0.86, 1.00), "garde": (0.82, 0.90, 0.97), "cuir": (0.07, 0.10, 0.24)}
VAMPIRE = {"lame": (0.40, 0.05, 0.07), "garde": (0.10, 0.08, 0.10), "cuir": (0.22, 0.02, 0.03)}
CLASSIQUE = {"lame": ACIER, "garde": LAITON, "cuir": CUIR}
FER = {"lame": ACIER, "bois": BOIS, "fer": FER_SOMBRE, "cuir": CUIR}

# nom : (côté, poing, coude, direction de l'objet, constructeur, couleurs). Les armes suivent
# l'ordre de armesPoupee (poupee.go).
PIECES = {
    "bras-droit": ("bras", POING_DROIT, COUDE_DROIT, None, None, {}),
    "bras-gauche": ("bras", POING_GAUCHE, COUDE_GAUCHE, None, None, {}),
    "poing": ("droite", POING_DROIT, None, (0.15, 0.85, 0.45), rien, {}),
    "poignard": ("droite", POING_DROIT, None, EN_AVANT, lame_courte(0.17, 0.046, 0.08), CLASSIQUE),
    "dague": ("droite", POING_DROIT, None, EN_AVANT, lame_courte(0.26, 0.052, 0.12), CLASSIQUE),
    "lance": ("droite", POING_DROIT, None, DEBOUT, lance, FER),
    "massue": ("droite", POING_DROIT, None, EN_AVANT, massue, FER),
    "sabre": ("droite", POING_DROIT, None, EN_AVANT, sabre(-0.07, 0.048, 0.052, 0.55, 0.10), CLASSIQUE),
    "cimeterre": ("droite", POING_DROIT, None, EN_AVANT, sabre(-0.13, 0.052, 0.080, 0.48, 0.12), CLASSIQUE),
    "epee": ("droite", POING_DROIT, None, EN_AVANT, epee, CLASSIQUE),
    "epee-deux-mains": ("droite", POING_DROIT, None, (0.14, 0.55, 0.82), epee_deux_mains, CLASSIQUE),
    "epee-elfique": ("droite", POING_DROIT, None, EN_AVANT, epee_elfique, ELFE),
    "hache": ("droite", POING_DROIT, None, (0.22, 0.75, 0.66), hache, FER),
    "arc": ("droite", POING_DROIT, None, DEBOUT, arc,
            {"bois": (0.36, 0.11, 0.06), "cuir": CUIR, "corde": (0.85, 0.80, 0.62)}),
    "fleche": ("droite", POING_DROIT, None, EN_AVANT, fleche,
               {"bois": (0.55, 0.38, 0.20), "lame": ACIER, "plume": (0.70, 0.08, 0.06)}),
    "dague-elfique": ("droite", POING_DROIT, None, EN_AVANT, lame_courte(0.26, 0.046, 0.11), ELFE),
    "epee-de-glace": ("droite", POING_DROIT, None, EN_AVANT, epee, GLACE),
    "epee-vampirique": ("droite", POING_DROIT, None, EN_AVANT, epee, VAMPIRE),
    "torche": ("gauche", POING_GAUCHE, None, (0.10, 0.25, 0.96), torche,
               {"bois": BOIS, "etoupe": ETOUPE, "fer": FER_SOMBRE}),
    "main-objet": ("objet", POING_OBJET, COUDE_OBJET, (0.0, 0.25, 0.97), rien, {}),
}

METAUX = {"lame", "garde", "fer"}


def construire(nom):
    vider()
    cote, poing_, coude, direction, fabrique, couleurs = PIECES[nom]
    mats = {k: materiau(k, c, "", metal=k in METAUX) for k, c in couleurs.items()}
    peau, manche = materiau("peau", BLANC, "peau"), materiau("manche", BLANC, "manche")
    if cote in ("bras", "objet"):
        bras(peau, manche, poing_, coude)
    if cote == "bras":
        return
    r = repere("tenu", poing_, direction)
    poing(vide("main", r, ECHELLE_MAIN), peau, gauche=cote != "droite", r_poignee=0.016 / ECHELLE_MAIN)
    fabrique(r, mats)


# ---------------------------------------------------------------- rendu


def rendre(chemin):
    bpy.context.scene.render.filepath = chemin
    bpy.ops.render.render(write_still=True)
    img = bpy.data.images.load(chemin)
    px = np.array(img.pixels[:], dtype=np.float32).reshape(HAUTEUR, LARGEUR, 4)
    bpy.data.images.remove(img)
    return px


def zones():
    """Remplace chaque matériau par une couleur pure de zone (pour l'image des zones)."""
    for m in bpy.data.materials:
        z = m.get("zone", "")
        c = {"peau": (1, 0, 0), "manche": (0, 1, 0)}.get(z, (0, 0, 1))
        n, l = m.node_tree.nodes, m.node_tree.links
        n.clear()
        em, sortie = n.new("ShaderNodeEmission"), n.new("ShaderNodeOutputMaterial")
        em.inputs[0].default_value = (*c, 1)
        l.new(em.outputs[0], sortie.inputs[0])


def contour(opaque):
    autour = np.zeros_like(opaque)
    autour[1:, :] |= opaque[:-1, :]
    autour[:-1, :] |= opaque[1:, :]
    autour[:, 1:] |= opaque[:, :-1]
    autour[:, :-1] |= opaque[:, 1:]
    return autour & ~opaque


def ecrire(chemin, px):
    img = bpy.data.images.new("sortie", LARGEUR, HAUTEUR, alpha=True)
    img.pixels[:] = px.ravel()
    img.filepath_raw = chemin
    img.file_format = "PNG"
    img.save()
    bpy.data.images.remove(img)


def produire(nom, dossier):
    construire(nom)
    base = f"{dossier}/{nom}.png"
    couleur = rendre(base)
    zones()
    z = rendre(f"{dossier}/{nom}-zones.png")
    opaque = couleur[..., 3] >= 0.5
    bord = contour(opaque)
    # couleurs nettes : alpha binaire, contour brun très sombre
    couleur[..., 3] = opaque.astype(np.float32)
    couleur[bord] = (0.05, 0.03, 0.02, 1.0)
    couleur[~(opaque | bord)] = 0
    zz = np.zeros_like(z)
    zz[..., 0] = (z[..., 0] > 0.5) & opaque
    zz[..., 1] = (z[..., 1] > 0.5) & opaque
    zz[..., 3] = (opaque | bord).astype(np.float32)
    ecrire(base, couleur)
    ecrire(f"{dossier}/{nom}-zones.png", zz)


if __name__ == "__main__":
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else ["."]
    dossier, noms = os.path.abspath(args[0]), args[1:] or list(PIECES)
    for nom in noms:
        produire(nom, dossier)
        print("rendu :", nom)
