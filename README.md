<div align="center">
  <img src="/docs/src/assets/lilbox.svg" height="200"/>
</div>

<h1 align="center" style="margin-top: -10px;"> HomeBox </h1>

> [!IMPORTANT]
> Ceci est le fork personnalisé de HomeBox maintenu par **CanopeeGroup**.
> Les différences avec le projet officiel, les instructions Docker et la stratégie de mise à jour sont détaillées dans [FORK_CHANGES.md](FORK_CHANGES.md).

## Dernières mises à jour du fork

| Fonction | Ce qui change |
| --- | --- |
| **Codes-barres des modèles** | Un code-barres Code 128 est généré à partir de `HB.model_number`. Il apparaît à côté de la référence dans la liste et à droite du libellé **Code Barre** dans la fiche. [Ajout](https://github.com/CanopeeGroup/homebox/commit/2ace3b5) · [Alignement](https://github.com/CanopeeGroup/homebox/commit/a2b46fa) |
| **Contrôle des références à l’import** | Les références inconnues ou ambiguës ouvrent la fenêtre de correction avant toute création, même si `HB.name` est absente. La correction permet de choisir un modèle ou une référence manuelle, de renseigner la famille, de marquer le produit fermé ou d’ignorer l’article en choisissant de conserver son emplacement. [Validation](https://github.com/CanopeeGroup/homebox/commit/8a397a6) · [Articles ignorés](https://github.com/CanopeeGroup/homebox/commit/c2704f9) |
| **Réimport de l’inventaire** | Un produit retrouvé dans le même emplacement est mis à jour. Si la référence identifie un seul produit existant et que le fichier indique un seul emplacement de destination, le produit peut être déplacé. Une famille absente du CSV est reprise du modèle correspondant. [Mise à jour](https://github.com/CanopeeGroup/homebox/commit/291186e) · [Déplacement](https://github.com/CanopeeGroup/homebox/commit/3f87d7e) · [Famille](https://github.com/CanopeeGroup/homebox/commit/7682709) |
| **Exports CSV et Excel** | La fenêtre d’export permet de cocher une, plusieurs ou toutes les familles. Les cases sont disposées sur plusieurs colonnes selon la largeur de l’écran. [Sélection des familles](https://github.com/CanopeeGroup/homebox/commit/8ec08e9) |
| **Outils de la collection** | Les administrateurs peuvent vider les articles ou supprimer des branches d’emplacements depuis une arborescence repliable. Cocher un parent inclut ses descendants. La suppression des emplacements retire aussi leurs articles. La remise à zéro des quantités affiche une barre de progression. [Vider les articles](https://github.com/CanopeeGroup/homebox/commit/2b4b27a) · [Supprimer les emplacements](https://github.com/CanopeeGroup/homebox/commit/e98f53b) · [Quantités](https://github.com/CanopeeGroup/homebox/commit/f30bac6) |
| **Produits fermés** | La carte compacte est accessible lorsqu’un produit est marqué fermé. La liste est paginée et son chargement a été optimisé. Le statut **Produit Fermé** est enregistré séparément de la famille. [Affichage](https://github.com/CanopeeGroup/homebox/commit/8977169) · [Chargement](https://github.com/CanopeeGroup/homebox/commit/93dfb15) |

## Personnalisations du fork

### Installation PWA

L’application peut être installée sur ordinateur, téléphone ou tablette, avec une icône
Homebox et une fenêtre indépendante. Elle s’ouvre sur Emplacements (ou demande une connexion).

- Déployer le conteneur derrière un reverse proxy **HTTPS avec certificat valide**.
  Une adresse HTTP sur le réseau local ne suffit pas pour le service worker ; localhost est une exception de développement.
- Android/Chrome et ordinateur/Chrome ou Edge : ouvrir le site puis choisir Installer l’application
  dans le menu du navigateur (ou son icône d’installation).
- iPhone/iPad : ouvrir le site dans Safari, puis Partager → Sur l’écran d’accueil.
- Après publication : reconstruire l’image Docker et rouvrir l’application avec une connexion réseau.
  Le service worker vérifie les mises à jour ; si nécessaire, fermer puis rouvrir l’application.

Seuls les fichiers statiques de l’interface sont précachés. Les réponses API, pièces jointes et données
privées ne sont pas mises en cache par le service worker. L’ancien cache `api-cache` est supprimé
lors de son activation. La consultation et les modifications des stocks nécessitent une connexion réseau ;
aucune synchronisation hors ligne n’est proposée.

Les changements ci-dessous sont publiés sur la branche `main` du fork CanopeeGroup.
Le dépôt conserve les sources du projet officiel ; les fonctionnalités et captures officielles
présentées plus bas ne reflètent donc pas nécessairement cette interface personnalisée.

### Modèles et recherche

- Une grille présente les familles. Chaque carte ouvre la liste compacte des modèles de la famille. **Sans famille** apparaît lorsqu’au moins un modèle n’a pas de famille.
- Les administrateurs peuvent supprimer des modèles ou des familles sélectionnés et réaffecter plusieurs modèles à une famille existante.
- Import et export des modèles en CSV à séparateur point-virgule avec `HB.model_number`, `HB.name` et `HB.family`.
- Les modèles sont inclus dans les résultats de recherche.
- Les résultats d’objets utilisent désormais une pagination visible même dans la vue compacte : au-delà de 12 résultats, l’utilisateur peut naviguer entre les pages.
- Chaque résultat d’objet affiche son emplacement sous le nom, avec le chemin hiérarchique lorsqu’il est disponible ; la légende est cliquable pour ouvrir directement l’emplacement et distinguer les objets portant le même nom.
- Quantité `0` autorisée et utilisée par défaut pour les objets et les modèles.

### Création et fiches des objets

- Sélection du modèle via le champ **Sélection Produit**.
- Champ Numéro de modèle disponible pour la création manuelle d’un objet sans produit sélectionné,
  enregistré sur l’objet et réinitialisé après création.
- Sélecteurs Produit et Emplacement Parent adaptés aux téléphones, aux tablettes et au clavier tactile.
- Correction de la recherche dans les sélecteurs et des soumissions involontaires lors d’une sélection.
- Réinitialisation du produit et de l’emplacement après chaque création, avec notification de confirmation.
- Traduction en français des libellés des formulaires concernés.
- Suppression de la description, de la photo, de Numériser et d’Importer un produit dans le formulaire de création.
- Suppression des champs Assuré et Archivé de la fiche et du formulaire de modification ; les données existantes sont conservées.
- Suppression du bouton Afficher Vide et de l’onglet Entretien de la fiche.
- Suppression des actions Étiquettes, Télécharger l’étiquette, Imprimer et QR Code en haut de la fiche.
- Suppression du bouton de numérisation/QR Code dans l’en-tête global, en haut à droite.

### Import/export CSV dans Collection → Outils

Le CSV compact exporté contient huit colonnes (UTF-8 avec BOM, séparateur point-virgule) et prend en charge quatre niveaux d’emplacements :

```csv
Subfolder-level1;Subfolder-level2;Subfolder-level3;Subfolder-level4;HB.name;HB.model_number;HB.quantity;HB.family
A;A0110;;;;;;
A;A0110;A0110-1;;;;;
A;A0110;A0110-1;A0110-1-A;;;;
A;A0110;A0110-1;A0110-1-A;Objet exemple;REF-001;2;ACC
```

Une ligne sans nom ni référence importe uniquement le chemin d’emplacement. Une ligne avec une référence est contrôlée par rapport au catalogue, même sans `HB.name`. Le nom du modèle est alors repris lorsque la référence correspond.
Les chemins d’emplacement existants ou répétés sont réutilisés, sans distinction de casse ni des espaces en bordure.
Les imports CSV sont sérialisés pour éviter les créations simultanées du même chemin.
À l’export, un emplacement occupé est représenté par ses lignes d’objets : aucune ligne vide supplémentaire.
Seuls les emplacements vides non représentés par un chemin descendant ont une ligne dédiée, une fois par chemin.
Les objets distincts restent tous exportés, même s’ils ont des noms identiques. Les anciens CSV Homebox restent acceptés.
Dans ce format sans `HB.import_ref`, une référence déjà présente au même emplacement permet de mettre à jour l’article lors du réimport.

Le format compact prend en charge jusqu’à quatre niveaux d’emplacements. Une hiérarchie plus profonde
est refusée explicitement afin de ne pas perdre ni modifier les relations : utiliser la sauvegarde ZIP complète.
Un objet peut être créé ou importé directement dans un emplacement de niveau 4 ; cet emplacement utilise
les mêmes fonctions que les autres niveaux (navigation, création d’objet, modification, suppression et compteurs).
L’import accepte les fichiers UTF-8, UTF-8 avec BOM et Windows-1252/ANSI ; les fichiers Windows-1252
sont convertis automatiquement en UTF-8 avant l’analyse. L’export écrit explicitement un BOM UTF-8 et annonce
`text/csv; charset=utf-8`, afin d’éviter les interprétations erronées de caractères comme `°` (`NÂ°`) dans Excel et les outils Windows.
Le CSV réduit n’est pas une sauvegarde complète (photos, métadonnées et relations entre objets non incluses).
Les données absentes du CSV ne sont pas supprimées de la base par l’export.

Les boutons de la page Emplacements et le système parallèle sont retirés.
L’import reste progressif : les créations réussies sont conservées en cas d’erreur.

### Emplacements et navigation

- Suppression d’un emplacement : suppression de tous les sous-emplacements et objets descendants,
  du niveau le plus profond jusqu’au parent, avec nettoyage des pièces jointes par le mécanisme existant.
  Confirmation explicite et filtrage par collection ; les emplacements indépendants sont conservés.
  La suppression est progressive et non transactionnelle : en cas d’erreur, les suppressions déjà réussies
  ne sont pas annulées. Faire une sauvegarde ZIP avant une suppression importante.

- Écran de connexion sans liens GitHub, Noc.social, Discord et documentation ;
  sélecteur de langue conservé. Pied de page de version retiré de l’écran de connexion et des pages de l’application.
- Dans une fiche d’emplacement, les sous-emplacements sont affichés avant les articles.
- Fiches d’emplacement : retrait des actions Étiquettes, téléchargement, impression et QR Code.
- Objets d’un emplacement en petites tuiles sans photo, avec nom et quantité, sans choix Carte/Tableau ;
  pagination et sélection groupée conservées.
- Emplacements de premier niveau en petites tuiles ; sous-emplacements en liste hiérarchique.
- Tri disponible sur la page Emplacements et dans chaque niveau de sous-emplacements : nom A → Z, nom Z → A, nombre d’objets décroissant ou croissant. Chaque parent possède son propre tri indépendant, afin de pouvoir ordonner différemment deux branches de l’arborescence.
- Navigation récursive jusqu’au quatrième niveau dans l’arbre et les sélecteurs d’emplacement ; un objet peut être ajouté directement dans un emplacement de niveau 4.
- Bouton escalier pour afficher ou masquer les sous-emplacements, repliés par défaut.
- Retrait des blocs Détails/Notes des pages d’emplacement et simplification des formulaires Description/Photo.
- Aucun emplacement de démonstration créé automatiquement pour les nouveaux comptes, y compris OIDC.
  Les emplacements déjà présents ne sont pas supprimés.
- La page Emplacements remplace l’accueil après connexion ; les anciennes adresses d’accueil sont redirigées.
- Menu **Réglages** simplifié : Profil, Collection et, pour les administrateurs, Utilisateurs. La rubrique Entretien a été retirée des Réglages.
- Descriptions distinctes pour chaque module de Réglages.
- Retrait des menus Balises, Clés API et Types d’entités ; création d’objets disponible par défaut.
  Ces retraits d’interface ne constituent pas une suppression de toutes les API correspondantes.

### Création rapide sur mobile et tablette

- Deux boutons sont affichés dans l’en-tête mobile/tablette, à côté de la recherche : **Nouvel Emplacement** et **Nouvel Objet**.
- Ces boutons réutilisent les formulaires de création existants ; aucun formulaire parallèle n’est maintenu.
- Après une création, le formulaire se ferme et l’utilisateur reste sur la page courante : il n’y a plus de redirection automatique vers la fiche de l’objet ou de l’emplacement créé.
- La création d’un emplacement actualise immédiatement les listes d’emplacements, les emplacements parents et l’arbre, puis renouvelle les caches associés.
- La création d’un objet actualise immédiatement la liste de l’emplacement concerné et synchronise son compteur d’objets dans l’arbre global et dans les cartes de sous-emplacements.
- Depuis une fiche **Subfolder-level4**, **Nouvel Objet** conserve automatiquement cet emplacement comme destination, y compris après une longue mise en veille de la PWA.
- Le sélecteur tactile affiche le chemin complet, indente les niveaux profonds et rouvre automatiquement la branche contenant l’emplacement déjà sélectionné.
- Les recherches dans le sélecteur n’utilisent plus le moteur fuzzy tant que le champ de recherche est vide, afin de réduire le travail sur les gros arbres d’emplacements.
- Les mises à jour ne dépendent pas uniquement des événements WebSocket, afin d’éviter un affichage obsolète derrière certains reverse proxies.

### Utilisateurs et collections

- Connexion avec session prolongée activée par défaut (28 jours) ; retrait de Se souvenir de moi
  et du lien Mot de passe oublié de l’écran de connexion. La déconnexion et l’expiration restent actives.
- Sur une base vide, formulaire automatique de création du premier administrateur.
  Après initialisation, l’inscription publique est fermée côté serveur et le bouton S’enregistrer est masqué.
  Les comptes supplémentaires sont créés dans Réglages → Utilisateurs par un administrateur.
  Les comptes existants sont conservés ; l’initialisation locale nécessite que la connexion locale soit activée.
- Connexion avec le courriel ou le nom du profil, sans distinction de casse ; mot de passe inchangé.
  En cas de noms identiques, utiliser le courriel. Une correspondance de courriel reste prioritaire.
- Premier utilisateur administrateur de la solution ; sur une installation existante sans administrateur,
  une migration promeut le compte le plus ancien.
- Gestion des comptes dans **Réglages → Utilisateurs** : ajout, modification, suppression,
  changement facultatif du mot de passe et attribution du statut Administrateur.
- Routes d’administration protégées côté serveur.
- Protection contre la suppression de son propre compte depuis ce module et contre la suppression
  ou la rétrogradation du dernier administrateur.
- Retrait des boutons Invitations et Notifiants du module Collection.
- Paramètres et Outils visibles uniquement pour le propriétaire de la collection.
  Le renommage reste protégé côté serveur par le droit de propriété de la collection.
- Les droits d’administration globale et de propriété d’une collection sont distincts.
- Devise EUR par défaut pour les nouvelles collections ; migration des collections existantes vers EUR. Le sélecteur de format de devise a été retiré de Collection → Paramètres ; la valeur existante est conservée côté API.

### Journal d’activité

- Journal persistant par collection, avec date, utilisateur, action, ressource et nombre d’éléments concernés.
- Opérations présentées sous forme de phrases lisibles ; détection de certains traitements groupés.
- Historique conservé sans suppression automatique liée à la limite d’affichage.
- Pagination de 1 000 opérations, compteur total et navigation entre pages.
- Export CSV UTF-8 avec séparateur point-virgule, récupérant toutes les pages de la collection sélectionnée.
- Tri stable par date et identifiant, et indexation du journal par collection et date.

### Personnalisation administrateur et synchronisation multi-appareils

- Dans **Profil**, un administrateur peut définir un avatar personnalisé et renommer le titre affiché dans l’en-tête de l’application.
- L’avatar et le titre sont enregistrés dans les paramètres persistants du compte et rechargés sur ordinateur, téléphone et tablette.
- La synchronisation des préférences d’affichage fusionne désormais ses changements avec les paramètres déjà présents côté serveur au lieu de remplacer l’objet complet. Une première connexion depuis un navigateur vierge ne doit donc plus supprimer l’avatar, le titre ou d’autres paramètres persistants.
- Le branding partagé est chargé par un composable commun afin que le logo, l’en-tête et la page Profil utilisent la même source de données.

### Actualisation de l’affichage

- Actualisation après les écritures réussies dans l’interface, en complément des événements WebSocket.
- Rafraîchissement ciblé des listes d’objets, des arbres d’emplacement et des résultats de recherche.
- Les changements de quantité sont appliqués immédiatement à la fiche, aux cartes compactes et au cache des objets par emplacement.
- Une modification complète d’un objet invalide le cache de liste concerné afin d’éviter de réafficher une ancienne quantité ou un ancien emplacement.
- Regroupement des rafraîchissements rapprochés et traitement du dernier événement WebSocket d’une série.
- Un import CSV d’inventaire déclenche, une fois terminé, une invalidation complète des caches d’emplacements et un rechargement de l’arbre, des listes parentes/enfants et des pages ouvertes sur ordinateur, tablette et téléphone.
- Une restauration ZIP de collection distingue désormais les événements de progression de l’événement final : le rafraîchissement complet n’est lancé qu’après restauration terminée.
- Une restauration complète d’instance purge tout le cache IndexedDB de tous les espaces avant la reconnexion et avertit également les autres clients ouverts.
- Les réponses de requêtes d’emplacements lancées avant un import/restauration sont rejetées par génération afin qu’une réponse tardive ne puisse plus réinjecter d’anciennes données dans le cache.
- Correction du client mis en cache dans le magasin d’emplacements pour utiliser la collection courante.
- Le fork ne dispose plus de CI GitHub Actions : reconstruire l’image et valider fonctionnellement les changements après déploiement.

### Sauvegarde complète de l’instance

- Ajout d’une sauvegarde/restauration ZIP réservée aux administrateurs couvrant les utilisateurs, collections, appartenances, paramètres persistants, inventaire, modèles, emplacements, pièces jointes, invitations et clés API.
- L’avatar administrateur et le titre personnalisé sont inclus via les paramètres utilisateur.
- Les jetons de session et de réinitialisation ne sont pas restaurés ; une reconnexion est demandée après restauration.
- La restauration redirige vers la racine de l’application, qui porte l’écran de connexion dans ce fork.

### Optimisations téléphone et tablette

- Déduplication des requêtes d'emplacements dans le store Pinia.
- Premier chargement de l’arbre accéléré côté serveur : les compteurs d’objets par emplacement sont agrégés en une seule requête SQL au lieu d’une sous-requête répétée pour chaque emplacement.
- Le formulaire Créer un objet / Nouvel objet résout immédiatement l’emplacement courant depuis l’arbre déjà chargé et évite les rechargements bloquants des listes d’emplacements.
- Les hiérarchies jusqu’à quatre niveaux sont affichées et navigables avec le bouton escalier sur les sous-emplacements.
- Bouton Actualiser sur la page Emplacements pour forcer uniquement la synchronisation de l’arbre sans réintroduire de chargement depuis la barre latérale.
- Cache mémoire des fiches d’emplacements, de leurs sous-emplacements et de leurs objets pendant la navigation, afin d’accélérer les parcours parent → enfant → sous-enfant → retour sur mobile et tablette.
- Synchronisation immédiate des compteurs d’objets après création dans un sous-emplacement, puis réconciliation serveur en arrière-plan.
- Synchronisation du cache des quantités après modification directe d’un objet afin qu’un retour vers l’emplacement n’affiche pas une valeur obsolète.
- Réutilisation de l'arbre d'emplacements déjà chargé au lieu de multiplier les appels API.
- Chargement différé de l'arbre complet : le layout global ne le télécharge plus systématiquement.
- Rafraîchissement de l'arbre en arrière-plan lors des événements serveur sans effacer les emplacements déjà affichés.
- Regroupement des rafraîchissements rapprochés afin de limiter les appels réseau et les recalculs.
- Recherche Objets protégée contre les réponses obsolètes de requêtes précédentes.
- Mise en cache en mémoire de la liste des modèles utilisée par la recherche globale.
- Temporisation de la recherche adaptée aux saisies tactiles rapides.
- Décodage asynchrone des images d'objets en complément du chargement différé.
- Rendu différé des lignes hors écran dans Journal et Modèles avec `content-visibility`.
- Sélections de modèles optimisées avec un `Set` pour les inventaires importants.
- Journal conservé à 1 000 opérations par page tout en réduisant le coût de rendu hors écran.
- OpenTelemetry retiré du chemin critique de démarrage : la détection du backend et l'initialisation OTel sont lancées après que Nuxt est prêt.
- Les principaux composants de modales globales sont séparés du bundle JavaScript initial via des composants asynchrones.
- Internationalisation optimisée : seuls le français et l'anglais de secours sont intégrés au démarrage ; les autres traductions sont chargées dynamiquement à la demande.
- Le chargement initial des traductions passe ainsi d'environ 1,46 Mo de fichiers JSON de langues à uniquement FR/EN avant compilation et compression.

### Cache persistant des données

- Ajout d'un cache applicatif persistant basé sur **IndexedDB**, distinct du cache du Service Worker.
- Cache isolé par collection afin d'éviter tout mélange de données entre inventaires.
- Mise en cache persistante des listes d'emplacements, emplacements parents, arbre d'emplacements et modèles.
- Stratégie **stale-while-revalidate** : les données déjà enregistrées sont affichées immédiatement, puis une copie à jour est récupérée depuis l'API en arrière-plan.
- Durée maximale actuelle du cache persistant : 24 heures ; une réponse serveur réussie renouvelle le cache.
- La page Emplacements peut restituer l'arbre depuis IndexedDB avant la fin de la requête réseau, puis effectue systématiquement une actualisation serveur à chaque visite et renouvelle le cache après une réponse réussie.
- Les modèles bénéficient du même principe : affichage du cache local puis rafraîchissement serveur.
- Le Service Worker conserve les appels API en `NetworkOnly` : le cache IndexedDB est contrôlé par l'application et ne transforme pas arbitrairement les réponses privées de l'API en ressources hors ligne.
- Les opérations d'écriture et l'authentification restent dépendantes du serveur ; le cache vise l'accélération de l'affichage, pas un mode de modification hors ligne.

### GitHub Actions

Le workflow `Docker main` exécute les tests du fork, puis publie l’image sur GHCR pour `linux/amd64` et `linux/arm64`.

### Déployer et mettre à jour ce fork

Utiliser `image: ghcr.io/canopeegroup/homebox:main` dans le service HomeBox du fichier Compose, puis exécuter les commandes suivantes depuis son répertoire.

```bash
docker compose pull
docker compose up -d
```

Le commit [`5c803e3`](https://github.com/CanopeeGroup/homebox/commit/5c803e32c6f571e110629f4a9cb7c57f343198a3) épingle Node.js à **22.23.5 LTS** pour la compilation du frontend et les tests GitHub Actions. Cette version inclut le correctif **Node2Shell (CVE-2026-111497)**. Pour déployer précisément l’image vérifiée de ce commit, épingler son digest dans Compose. [Exécution GitHub Actions](https://github.com/CanopeeGroup/homebox/actions/runs/43437956730)

```yaml
image: ghcr.io/canopeegroup/homebox@sha256:138f919887370cda7092d2c661abbcf45a4180821177d8277c92bb8fdf4c0d64
```

Pour construire l’image à partir des sources du fork :

```bash
git clone --branch main https://github.com/CanopeeGroup/homebox.git
cd homebox
docker compose build --no-cache
docker compose up -d
```

Pour mettre à jour un clone déjà installé :

```bash
git fetch origin
git switch main
git pull --ff-only origin main
docker compose build --no-cache
docker compose up -d
docker compose logs --tail=100 homebox
```

Sauvegarder les données avant chaque mise à jour importante. Utiliser un volume nommé ou un montage
persistant explicite pour `/data`, qui contient notamment la base SQLite et les fichiers joints.
Ne pas utiliser `docker compose down --volumes` pour une mise à jour : cette option supprime les volumes
du projet. Les montages de dossiers hôtes ne sont pas effacés par cette commande.
Les migrations de base sont appliquées au démarrage. Une actualisation sans cache du navigateur
peut être nécessaire après la reconstruction du frontend.

La branche dédiée facilite l’intégration des changements officiels, mais cette compatibilité nécessite
de résoudre les conflits et de tester les migrations sur une copie des données ; elle n’est pas automatique.

<p align="center" style="width: 100%;">
   <a href="https://homebox.software/en/">Docs</a>
   |
   <a href="https://demo.homebox.software">Demo</a>
   |
   <a href="https://discord.gg/aY4DCkpNA9">Discord</a>
</p>
<p align="center" style="width: 100%;">
    <img src="https://img.shields.io/github/check-runs/sysadminsmedia/homebox/main" alt="Github Checks"/>
    <img src="https://img.shields.io/github/license/sysadminsmedia/homebox"/>
    <img src="https://img.shields.io/github/v/release/sysadminsmedia/homebox?sort=semver&display_name=release"/>
    <img src="https://img.shields.io/weblate/progress/homebox?server=https%3A%2F%2Ftranslate.sysadminsmedia.com"/>
</p>
<p align="center" style="width: 100%;">
    <img src="https://img.shields.io/reddit/subreddit-subscribers/homebox"/>
    <img src="https://img.shields.io/mastodon/follow/110749314839831923?domain=infosec.exchange"/>
    <img src="https://img.shields.io/lemmy/homebox%40lemmy.world?label=lemmy"/>
</p>
<p align="center" style="width: 100%;">
  <a href="https://www.pikapods.com/pods?run=homebox"><img src="https://www.pikapods.com/static/run-button.svg"/></a>
</p>

## What is HomeBox

HomeBox is the inventory and organization system built for the Home User! With a focus on simplicity and ease of use, Homebox is the perfect solution for your home inventory, organization, and management needs. While developing this project, We've tried to keep the following principles in mind:

- 🧘 _Simple but Expandable_ - Homebox is designed to be simple and easy to use. No complicated setup or configuration required. But expandable to whatever level of infrastructure you want to put into it.
- 🚀 _Blazingly Fast_ - Homebox is written in Go, which makes it extremely fast and requires minimal resources to deploy. In general, idle memory usage is less than 50MB for the whole container.
- 📦 _Portable_ - Homebox is designed to be portable and run on anywhere. We use SQLite and an embedded Web UI to make it easy to deploy, use, and backup.

### Key Features
- 📇 Rich Organization - Organize your items into categories, locations, and tags. You can also create custom fields to store additional information about your items.
- 🔍 Powerful Search - Quickly find items in your inventory using the powerful search feature.
- 📸 Image Upload - Upload images of your items to make it easy to identify them.
- 📄 Document and Warranty Tracking - Keep track of important documents and warranties for your items.
- 💰 Purchase & Maintenance Tracking - Track purchase dates, prices, and maintenance schedules for your items.
- 📱 Responsive Design - Homebox is designed to work on any device, including desktops, tablets, and smartphones.

## Screenshots
![Login Screen](.github/screenshots/1.png)
![Dashboard](.github/screenshots/2.png)
![Item View](.github/screenshots/3.png)
![Create Item](.github/screenshots/9.png)
![Search](.github/screenshots/8.png)

You can also try the demo instances of Homebox:
- [Demo](https://demo.homebox.software)
- [Nightly](https://nightly.homebox.software)

## Quick Start

[Configuration & Docker Compose](https://homebox.software/en/quick-start/)

```bash
# Save pepper to local file
openssl rand -base64 48 > hbox.pepper
chmod 400 hbox.pepper
# If using the rootless or hardened image, ensure data 
# folder has correct permissions
mkdir -p /path/to/data/folder
chown 65532:65532 -R /path/to/data/folder
docker run -d \
  --name homebox \
  --restart unless-stopped \
  --publish 3100:7745 \
  --env TZ=Europe/Bucharest \
  --env HBOX_AUTH_API_KEY_PEPPER=$(cat hbox.pepper) \
  --volume /path/to/data/folder/:/data \
  ghcr.io/sysadminsmedia/homebox:latest
# ghcr.io/sysadminsmedia/homebox:latest-rootless
# ghcr.io/sysadminsmedia/homebox:latest-hardened
```

<!-- CONTRIBUTING -->

## Contributing

Contributions are what make the open source community such an amazing place to learn, inspire, and create. Any contributions you make are **greatly appreciated**.

To get started with code based contributions, please see our [contributing guide](https://homebox.software/en/contribute/).

If you are not a coder and can't help translate, you can still contribute financially. Financial contributions help us maintain the project and keep demos running.

## Help us Translate
We want to make sure that Homebox is available in as many languages as possible. If you are interested in helping us translate Homebox, please help us via our [Weblate instance](https://translate.sysadminsmedia.com/projects/homebox/).

[![Translation status](https://translate.sysadminsmedia.com/widget/homebox/multi-auto.svg)](https://translate.sysadminsmedia.com/engage/homebox/)

## Credits
- Original project by [@hay-kot](https://github.com/hay-kot)
- Logo by [@lakotelman](https://github.com/lakotelman)

### Contributors
<a href="https://github.com/sysadminsmedia/homebox/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=sysadminsmedia/homebox" />
</a>
