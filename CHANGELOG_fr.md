*(English version: [CHANGELOG.md](CHANGELOG.md))*

# Journal des versions

## 0.9.5 (bêta) — décembre 2026

**En une phrase** : `Ctrl+D` compare le résultat à l'exécution précédente de la même requête, et surligne ce qui a changé.

### Nouveautés

- **Comparaison avec l'exécution précédente (`Ctrl+D`)**, depuis les deux panneaux : le résultat bascule entre la réponse brute et sa comparaison avec la dernière exécution de la même requête — les valeurs changées et les lignes nouvelles en vidéo inverse, les disparitions comptées en barre d'état, les lignes `_cat` appariées par leur clé. Pour voir ce qu'un réglage, un reindex ou une mise à niveau a changé, sans comparer à l'œil. Un nouveau `Ctrl+D` revient à la réponse brute.
- **Proposée quand elle s'applique** : après une exécution qui en a une précédente, la barre d'état dit `Ctrl+D : comparer à 14:02:26` ; le titre du panneau dit à quoi l'on compare, et la barre d'état signale un statut HTTP différent (`HTTP 404, avant 200`).
- **Même requête** : même méthode, même chemin et même corps envoyés, variables remplacées. Gardée en mémoire seulement, la dernière réponse de chaque requête, par connexion : 50 requêtes au plus, les réponses de plus de 1 Mio ne sont pas gardées, tout est perdu à la fermeture. Les exécutions sans réponse (abandon, réseau), les passages du suivi et la complétion ne sont pas gardés. Indisponible pendant un suivi, qui surligne déjà.
- **Export (`Ctrl+S`) et copie (`F2`)** restent en texte seul, sans surlignage.

### Avant de passer de la 0.9.4

- **`Ctrl+D` ne supprime plus le caractère après le curseur dans l'éditeur** : `Suppr` le fait.

### Vérifications

- `go vet` et `go test -race ./...` passent sous Linux ; `go vet` passe et les binaires se compilent pour Windows et macOS.
- Toute l'interface face à de vrais clusters : Elasticsearch 7.17.29 et 9.5.4, OpenSearch 2.11.1 et 3.9.0 — exécuter `_cluster/settings`, changer un réglage, l'exécuter à nouveau, `Ctrl+D`.
- Face à un serveur de substitution : des lignes de `_cat` qui changent de place, un statut qui change, une exécution abandonnée par `Echap`, une réponse de plus de 1 Mio, un suivi, deux connexions, la 51e requête.
- Une relecture des changements avant cette version a trouvé deux défauts, corrigés : une réponse JSON compacte de moins de 1 Mio qui la dépassait une fois indentée n'était jamais comparée, et un suivi arrêté avant son premier passage laissait le résultat surligné.
- `govulncheck` : aucune vulnérabilité connue.
- Pas de revue de sécurité. Rien de nouveau n'est envoyé au cluster, rien de nouveau n'est écrit sur disque.

### Limites connues

- Ce qui a disparu est compté, pas montré.
- Seule l'exécution précédente est comparée : exécutez la requête entre-temps, et l'« avant » est perdu.
- `took` change à chaque `_search` et est surligné ; les tableaux sont comparés par position, si bien qu'un élément inséré en tête surligne les suivants.

## 0.9.4 (bêta) — décembre 2026

**En une phrase** : `Ctrl+P` liste les requêtes déjà exécutées sur le cluster, pour en retrouver une et la relancer.

### Nouveautés

- **Historique d'exécution (`Ctrl+P`)** : une ligne par exécution, la plus récente en haut — date, statut, durée, requête — avec un aperçu. Tapez pour filtrer, `Entrée` mène à la requête dans l'éditeur, rajoutée si elle n'y est plus ; `Ctrl+E` l'exécute. Il est conservé d'une session à l'autre, dans un fichier par cluster, pour les 1000 dernières exécutions.
- **Une trace de ce qui a été envoyé** : une requête est notée à son envoi ; une écriture abandonnée par `Echap`, ou interrompue par un plantage, y figure donc aussi. Une requête avec variables montre le chemin réellement envoyé : `DELETE logs-2025`, et pas seulement `DELETE ${index}`.
- **Ce qui n'est pas gardé** : les réponses, les valeurs des variables d'un corps, et le corps des requêtes qui semblent porter un secret (API de sécurité, clés comme `password` ou `api_key`) ou dépassent 16 Kio.
- **`history: false`** dans `config.yaml` le coupe.

### Corrections

- **Fermer l'aide (`F1`) ou les recettes (`F8`) par `Echap`** rend le clavier au résultat quand elles ont été ouvertes depuis lui, et non plus à l'éditeur.

### Avant de passer de la 0.9.3

- **Les requêtes sont désormais gardées sur disque**, dans `~/.config/termdevtools/history_<cluster>.jsonl`, lisible par vous seul. Pour l'éviter, ajoutez `history: false` à `config.yaml` avant le premier lancement. Sinon, le paramètre est ajouté au fichier, à `true`.

### Vérifications

- `go vet` et `go test ./...` passent sous Windows, Linux et macOS. Sous macOS, après la publication : GitHub n'avait pas de machine macOS disponible au moment de la publication, les tests y sont passés plus tard, sur le même code.
- Toute l'interface sur de vrais clusters : Elasticsearch 7.17.29 et 9.5.4, OpenSearch 2.11.1 et 3.9.0 — exécuter des requêtes, les retrouver après un redémarrage, en relancer une.
- Aucun secret dans le fichier : vérifié sur son contenu, pour les API de sécurité, les clés qui évoquent un secret et les variables d'un corps.
- Une écriture abandonnée par `Echap`, une ligne tronquée, un dossier en lecture seule, `history: false` : vérifiés sur un serveur de test.
- Une relecture des changements avant cette version n'a trouvé aucun défaut bloquant.
- `govulncheck` : aucune vulnérabilité connue.
- Pas d'audit de sécurité. Rien de nouveau n'est envoyé au cluster.

### Limites connues

- Un secret sous une clé anodine, ou dans le chemin, n'est pas reconnu : il est gardé avec la requête.
- Certains terminaux gardent `Ctrl+P` pour eux.

## 0.9.3 (bêta) — décembre 2026

**En une phrase** : `Ctrl+R` rejoue la requête sous le curseur toutes les N secondes et surligne ce qui a changé.

### Nouveautés

- **Mode watch (`Ctrl+R`)** : saisissez l'intervalle (5 secondes par défaut), `Entrée`, et la requête est rejouée jusqu'à `Echap` ou `Ctrl+R`. Les valeurs qui diffèrent du passage précédent et les lignes nouvelles sont surlignées, ce qui a disparu est compté, et le défilement reste où vous l'avez laissé. Une ligne de `_cat` qui a seulement changé de place n'est pas surlignée.
- **Pensé pour la production** : seules les requêtes qui lisent peuvent être suivies, jamais deux à la fois, et le suivi se met en pause quand un autre cluster est à l'écran (`Ctrl+O`). Un passage en échec laisse le dernier bon résultat affiché ; un compte refusé (401, 403) arrête le suivi.

### À savoir avant de mettre à jour depuis la 0.9.2

- **Rien à faire** : `Ctrl+R` ne faisait rien jusqu'ici ; les autres raccourcis, la configuration et les fichiers enregistrés ne changent pas.

### Vérifications

- `go vet` et `go test ./...` passent sous Windows et Linux. **Les tests n'ont pas tourné sous macOS pour cette version** : GitHub n'avait pas de machine macOS disponible. Le binaire macOS est compilé et `go vet` passe pour lui, rien de plus.
- Toute l'interface avec de vrais clusters : Elasticsearch 7.17.29 et 9.5.4, OpenSearch 2.11.1 et 3.9.0 — un index créé pendant le suivi de `_cat/indices`, un document indexé pendant celui de son décompte.
- Les colonnes qui identifient une ligne de chaque commande `_cat` contrôlées sur les réponses d'Elasticsearch 9.5.4 et d'OpenSearch 3.9.0.
- Un cluster plus lent que l'intervalle, un passage en échec, un compte refusé, deux clusters ouverts : vérifiés avec un serveur de substitution.
- Une relecture des changements avant cette version a trouvé, corrigés avec leurs tests : deux réplicas d'un même shard pouvaient être pris l'un pour l'autre ; l'intervalle était retenu par cluster au lieu de l'être pour la session ; pendant un passage lent, la barre d'état disait qu'`Echap` abandonne la requête alors qu'il arrête le suivi.
- `govulncheck` : aucune vulnérabilité connue.
- Pas de relecture de sécurité. La nouveauté vis-à-vis du cluster est la requête que vous avez choisi de suivre, renvoyée avec le compte de la connexion, seulement si elle lit.

### Limites connues

- Lire ne veut pas dire léger : une recherche lourde peut être suivie, choisissez son intervalle en conséquence.
- Un passage n'est comparé qu'au précédent, pas au premier. Les éléments d'un tableau JSON sont comparés par position : un élément inséré en tête fait surligner les suivants.
- Une réponse de plus de 1 Mio est rafraîchie sans surlignage.
- Le surlignage n'existe qu'à l'écran : la copie et les exports contiennent le résultat brut.
- Non vérifié sur Elasticsearch 8.0.1 ni OpenSearch 2.0.1 : leurs conteneurs ne démarrent pas sur la machine de test.

## 0.9.2 (bêta) — décembre 2026

**En une phrase** : `Tab` complète les vrais noms d'index, d'alias et de data streams du cluster, puis les endpoints d'un index.

### Nouveautés

- **`Tab` complète les noms du cluster** : `GET lo` puis `Tab` propose les index, alias et data streams qui commencent par `lo`, ouverts ou fermés ; aussi après une virgule (`GET logs-a,lo`), et après un endpoint qui prend un nom en dernier (`_cat/shards/lo`, `_cluster/health/lo`, `_data_stream/lo`...). Les noms sont demandés au cluster à chaque fois, donc aucun n'est périmé ; les index cachés et les noms commençant par `.` ne sont proposés qu'une fois le `.` tapé.
- **`Tab` complète les endpoints d'un index** : `GET logs/_se` propose `_search`, `_settings`..., aussi après un motif, une liste ou une variable (`logs-*/`, `${index}/`). La liste est intégrée au binaire, sélectionnée pour la version du cluster.
- **`{index}` dans votre `endpoints.txt`** : `{index}/_mon_endpoint` est proposé après un nom, `_mon/chemin/{index}` complète un nom à cette place.

### Corrections

- **Le compteur d'une requête en cours ne s'arrête plus** quand une complétion est faite pendant ce temps.

### À savoir avant de mettre à jour depuis la 0.9.1

- **Rien à faire** : les raccourcis, la configuration et les fichiers enregistrés ne changent pas. `Tab` sur un nom en cours de frappe, en tête du chemin ou après un endpoint qui en prend un (`_cat/shards/lo`), envoie désormais un petit `GET` au cluster (`_resolve/index`) ; partout ailleurs, rien de plus qu'avant.
- Un `endpoints.txt` écrit par `--export-defaults` avec cette version contient des lignes à `{index}` que les versions précédentes proposeraient telles quelles.

### Vérifications

- `go vet` et `go test ./...` passent sous Windows, Linux et macOS.
- Noms demandés à de vrais clusters, à travers toute l'interface : Elasticsearch 7.17.29 et 9.5.4, OpenSearch 2.11.1 et 3.9.0, avec des index ouverts, fermés et cachés, un alias et un data stream ; et un compte limité à `logs-*` sur un Elasticsearch 9.5.4 sécurisé, qui ne se voit proposer que ses propres noms.
- Endpoints d'un index sondés sur neuf versions, d'Elasticsearch 7.17.29 à 9.5.4 et d'OpenSearch 2.11.1 à 3.9.0.
- Cluster lent, qui refuse ou répond autre chose que du JSON, texte modifié pendant l'attente, plusieurs `Tab` de suite, requête en cours : vérifiés avec un serveur de substitution.
- Une relecture des changements avant cette version a trouvé, corrigés avec leurs tests : « aucune complétion » recouvrait encore le compteur d'une requête en cours ; après `logs/`, une ligne d'`endpoints.txt` portant sur un autre index (`logs-app/...`) était proposée.
- `govulncheck` : aucune vulnérabilité connue.
- Pas de relecture de sécurité. La nouveauté vis-à-vis du cluster est un seul `GET` en lecture, envoyé uniquement sur `Tab`, avec le compte de la connexion.

### Limites connues

- Pas encore complétés : les noms de champs dans le corps d'une requête, les noms à l'intérieur d'un corps, les noms de nœuds, de dépôts et de snapshots, les index d'un cluster distant (`cluster:index`).
- 500 noms au plus dans la liste : au-delà, précisez le début. Les noms hors ASCII ne sont pas proposés.
- Les majuscules comptent dans un nom, contrairement à un endpoint.
- Non vérifié sur Elasticsearch 8.0.1 ni OpenSearch 2.0.1 : leurs conteneurs ne démarrent pas sur la machine de test.

## 0.9.1 (bêta) — décembre 2026

**En une phrase** : `F12` ouvre les requêtes dans votre propre éditeur, `Ctrl+U` supprime une ligne, et les binaires sont compilés avec Go 1.27.5.

### Nouveautés

- **`F12` modifie les requêtes dans votre propre éditeur** (issue #15) : tout le contenu du panneau gauche s'ouvre dans `$VISUAL`, sinon `$EDITOR`, sinon `vi` (`notepad` sous Windows), l'interface étant suspendue pendant ce temps ; ce que vous enregistrez revient en une seule modification, que `Ctrl+Z` annule. Les utilisateurs de Vim et Neovim retrouvent leur vrai éditeur, configuration comprise. Un éditeur graphique a besoin de son option d'attente (`code -w`, `subl -w`).
- **`Ctrl+U` supprime la ligne sous le curseur** (issue #16) : cela fonctionnait déjà, c'est maintenant dans l'aide (`F1`) et le README, avec `Ctrl+Z` et `Ctrl+Y` pour annuler et rétablir.

### Corrections

- **Go 1.27.5** : les binaires étaient compilés avec Go 1.27.3, dont la bibliothèque standard a des vulnérabilités connues dans `net/http` et `encoding/json` (GO-2026-7052, 7051, 7049, 7038, 6859). Les dépendances sont aussi à jour.

### À savoir avant de mettre à jour depuis la 0.9.0

- **Rien à faire** avec les binaires : la configuration et les fichiers enregistrés ne changent pas.
- **`go install` demande désormais Go 1.26 ou plus récent** (Go 1.25 n'est plus maintenu, et une dépendance exige la 1.26).

### Vérifications

- `go vet` et `go test ./...` passent sous Windows, Linux et macOS : entre autres, `Ctrl+U` et son annulation à travers toute l'interface, et `F12` avec un éditeur de substitution (contenu modifié puis annulé, éditeur en échec, contenu inchangé, fins de ligne Windows).
- Une relecture des changements avant cette version a trouvé, corrigés avec leurs tests quand c'est possible : un `Ctrl+C` tapé pendant qu'un éditeur graphique était ouvert tuait le programme sans sauvegarder ; quitter l'éditeur effaçait le compteur d'une requête encore en cours ; un chemin Windows avec des espaces dans `$EDITOR` ne fonctionnait pas.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.5, qui compile les binaires. Il tourne désormais aussi chaque jour sur GitHub, pas seulement à chaque changement.
- Pas de relecture de sécurité : rien ne change dans la connexion, l'authentification ou ce qui est envoyé au cluster. Le fichier temporaire qu'écrit `F12` n'est lisible que par vous et est supprimé à la fermeture de l'éditeur.

### Limites connues

- `F12` n'a été essayé qu'avec un éditeur de substitution, pas à la main avec Vim, Neovim, VS Code ou le Bloc-notes dans un vrai terminal.
- `F12` n'a pas de touche de rechange : les terminaux déroulants comme Guake et Yakuake se la réservent.
- Dans `$EDITOR`, les guillemets ne sont pas interprétés : une valeur est soit un programme entier, soit découpée sur les espaces.

## 0.9.0 (bêta) — octobre 2026

**En une phrase** : l'interface reçoit un habillage à elle — des couleurs fixes, un en-tête qui dit de quel cluster il s'agit, des méthodes colorées — sans perdre une ligne sur un terminal 80×24.

### Nouveautés

- **Un nouvel habillage** : des couleurs fixes sur un fond sombre qui lui est propre, les mêmes quel que soit le thème du terminal ; un terminal sans couleurs 24 bits reçoit les plus proches qu'il ait. Le panneau qui a le focus a une bordure épaisse et bleue.
- **Un en-tête** : la première ligne donne le produit, dans un badge qui distingue Elasticsearch d'OpenSearch, l'URL et l'utilisateur. Sur un cluster protégé, toute la ligne prend le rouge ou le jaune de l'ancien bandeau, qui ne coûte plus une ligne aux panneaux.
- **La ligne de statut et les raccourcis sur une seule ligne** : le message à gauche, autant de raccourcis qu'il laisse de place à droite. Il ne partage plus la ligne avec l'URL et l'utilisateur, et les panneaux gardent leur hauteur. À 80 colonnes, moins de raccourcis s'affichent à la fois, les plus utilisés d'abord ; `F1` les donne toujours tous.
- **Méthodes colorées dans l'éditeur** : `GET` en sarcelle, `POST` et `PUT` en bleu, `DELETE` en rouge, commentaires atténués.
- **Un `▼` signale qu'il y a une suite** : sur la bordure inférieure de l'éditeur, du résultat et de l'écran d'aide, tant qu'il reste de quoi défiler.

### À savoir avant de mettre à jour depuis la 0.8.1

- **Rien à faire** : les raccourcis, la configuration et les fichiers sauvegardés ne changent pas. Le cluster et l'utilisateur passent de la ligne du bas à celle du haut, et à 80 colonnes moins de raccourcis s'affichent à la fois.

### Vérifications

- `go vet` et `go test ./...` passent sous Windows, Linux et macOS : entre autres, le contraste et le repli en 8, 16 et 256 couleurs, ce que l'en-tête abandonne quand il ne tient pas, la coloration face à la sélection, au retour à la ligne et au défilement, et le `▼` quand le texte tient pile, une fois replié et une fois défilé jusqu'au bout.
- Essayé dans un vrai terminal sur un Elasticsearch 9.5.4 et un OpenSearch 3.9.0 réellement lancés (instances de laboratoire, pas de production) : la démo y est enregistrée. L'habillage a été relu à la main dans Windows Terminal.
- Une relecture des changements avant cette version a trouvé, corrigés avec leurs tests : sur un panneau très étroit, la coloration débordait de l'éditeur, sur le résultat voisin ; souris activée, un clic sur l'en-tête ne laissait le focus à aucun panneau ; une URL courte pouvait disparaître de l'en-tête alors qu'elle tenait ; un message à plusieurs lignes masquait les raccourcis ; une ligne très longue était parcourue pour chaque rangée à chaque affichage.
- Confidentialité : l'en-tête n'affiche rien de plus que la barre de statut, rien de plus n'est envoyé au cluster, et ni les changements ni les binaires ne contiennent de chemin ou d'adresse locale.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3, avec laquelle les binaires sont construits.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6. Aucun audit externe indépendant n'a été mené.

### Limites connues

- L'habillage est sombre quel que soit le thème du terminal, et il n'y en a pas d'autre.
- Pas essayé à la main dans un terminal sans couleurs 24 bits, dont le Terminal de macOS : les couleurs les plus proches sont calculées par tcell, et seul le fait qu'elles restent distinctes est testé.
- Dans l'éditeur, seules les méthodes et les commentaires sont colorés : `TextArea` ne dessine qu'une couleur, et le JSON d'un corps reste uni.
- Le `▼` couvre l'éditeur, le résultat et l'écran d'aide, pas les listes du catalogue de recettes.
- Les limites de la 0.8.0 restent valables.

L'habillage doit son inspiration, et sa palette, à [Kibanaut](https://github.com/bertokhoury/Kibanaut).

## 0.8.1 (bêta) — octobre 2026

**En une phrase** : l'écran d'aide donne la version de TermDevTools et celle du cluster, et `F2` et `F9` copient dans n'importe quel terminal sur Mac.

### Nouveautés

- **L'écran d'aide (`F1`) donne les versions** : celle de TermDevTools, et celle du cluster connecté (`Elasticsearch 9.5.4`, `OpenSearch 2.19.6`) quand elle a été détectée — les deux choses qu'un rapport de bug demande en premier. La barre d'état continue d'afficher celle du cluster en forme courte (`ES 9.5.4`).
- **`F2` et `F9` copient dans n'importe quel terminal sur Mac** : hors SSH, la copie passe par le presse-papier du système (`pbcopy`) plutôt que par le terminal — y compris dans le Terminal de macOS, qui ne prend pas en charge la voie du terminal. La barre d'état confirme alors la copie sans réserve. À travers SSH, rien ne change : le terminal reste la seule voie vers le presse-papier de la machine où vous êtes.

### Corrections

- **Les terminaux où `F2` et `F9` copient** : la documentation y comptait GNOME Terminal ; ni lui ni les autres terminaux basés sur VTE, ni le Terminal de macOS, ne prennent en charge la copie par le terminal (OSC 52). Elle donne maintenant ceux qui le font, et le réglage que `tmux` demande (`set -g set-clipboard on`).

### À savoir avant de mettre à jour depuis la 0.8.0

- **Rien à faire** : les raccourcis, la configuration et les fichiers sauvegardés ne changent pas.

### Vérifications

- `go vet` et `go test ./...` passent sous Windows, Linux et macOS : entre autres, les versions de l'écran d'aide, dessinées sur un écran simulé de 80×24 ; `F2` et `F9` à travers un presse-papier de substitution, et leur repli sur le terminal ; sous macOS, le vrai `pbcopy`, avec un texte accentué sous une locale qui n'est pas UTF-8.
- Pas essayé à la main : la copie dans une vraie session du Terminal de macOS, ni la copie par le terminal (OSC 52) dans Windows Terminal.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3, avec laquelle les binaires sont construits.
- Pas de revue de sécurité pour cette version : rien ne change dans la connexion, l'authentification ou ce qui est envoyé au cluster. Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6.

### Limites connues

- À travers SSH, depuis un terminal qui ne prend pas en charge la copie par le terminal (dont le Terminal de macOS), `F2` et `F9` ne copient toujours rien : `Ctrl+S` exporte le résultat dans un fichier.
- Les limites de la 0.8.0 restent valables.

## 0.8.0 (bêta) — octobre 2026

**En une phrase** : plusieurs clusters peuvent rester ouverts dans une session — `Ctrl+O` passe de l'un à l'autre, chacun retrouvé tel qu'on l'a laissé.

### Nouveautés

- **Plusieurs clusters dans une session** (`Ctrl+O`, issue #10) : l'écran de connexion se rouvre en cours de session. Chaque connexion reste ouverte avec tout son état — requêtes, curseur, résultat — jusqu'à la sortie : un cluster déjà ouvert, marqué `connexion ouverte`, ramène à son écran tel qu'on l'a laissé, sans se reconnecter ; un autre passe par le formulaire, comme au démarrage. `Echap` ramène au cluster en cours.
- **La bascule n'annule rien** : une requête en cours, lecture comme écriture, va à son terme ; sa réponse arrive dans les panneaux de son cluster, et la barre de statut à l'écran signale son arrivée.
- **La sortie sauvegarde toutes les connexions ouvertes** (`Ctrl+C`, « Quitter », `SIGTERM`/`SIGHUP`), et la bascule sauvegarde le panneau gauche à l'écran.

### Corrections

- **La fenêtre de confirmation d'une écriture ne laisse plus voir le texte qui est derrière** : sa marge, une colonne de chaque côté, n'était jamais redessinée, et le texte de l'éditeur ou du résultat s'y glissait. Présent depuis la 0.7.3.

### À savoir avant de mettre à jour depuis la 0.7.5

- **Rien à faire** : le démarrage, les autres raccourcis et la barre d'aide ne changent pas. Une seule connexion par URL : pour changer la protection ou les identifiants d'une connexion ouverte, on quitte et on relance, comme avant.

### Vérifications

- `go vet` et `go test ./...` passent, lancés sous Windows : tests unitaires et tests de l'interface sur un écran simulé de 80×24, qui bascule entre deux serveurs de test locaux (A → B → A, une requête qui continue hors écran, chaque connexion sauvegardée à la sortie) ; les tests de l'interface passent aussi sous Linux.
- Essayé par un contributeur sur un OpenSearch 3.9.0 et un Elasticsearch 9.5.4 réellement lancés (instances de laboratoire, pas de production), avec des tests ciblés du détecteur de courses ; la nouvelle démo est enregistrée sur ces deux mêmes versions.
- Mémoire, mesurée sous Windows : une réponse JSON de 60 Mio occupe environ 450 Mio une fois affichée ; la requête suivante sur cette connexion la rend.
- Une revue de sécurité indépendante de la bascule a trouvé qu'une tentative de connexion laissée en cours pouvait, après le retour sur un cluster ouvert, prendre l'écran et ouvrir une seconde connexion à ce cluster, les touches allant alors à celle dont la protection n'était pas celle affichée. Corrigé avant cette version, avec un test qui le reproduit.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3, avec laquelle les binaires sont construits.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6. Aucun audit externe indépendant n'a été mené.

### Limites connues

- Une seule connexion par URL : pour changer la protection ou les identifiants d'une connexion ouverte, on quitte et on relance.
- Chaque connexion ouverte garde son dernier résultat en mémoire, plusieurs fois sa taille une fois affiché ; n'importe quelle requête sur cette connexion le libère.
- L'avis d'une réponse reçue hors écran tient sur une ligne de 80 colonnes pour une URL d'environ 35 caractères au plus ; au-delà, sa fin est coupée.
- Les limites de la 0.7 valent toujours.

Merci à @amineamanzou pour l'idée, la discussion qui l'a façonnée, et les tests (#10).

## 0.7.5 (bêta) — octobre 2026

**En une phrase** : une requête en cours peut être abandonnée avec `Echap`, et la barre de statut compte les secondes d'attente.

### Nouveautés

- **Abandonner la requête en cours** : `Echap` ferme sa connexion, et le panneau droit garde ce qu'il affichait. Pour une écriture, la barre de statut prévient que le cluster a pu l'exécuter quand même.
- **Chrono en direct** : dès la première seconde, la barre de statut compte les secondes d'attente — `requête en cours... 12 s — Echap pour abandonner`.
- **Une nouvelle requête annule une lecture encore en cours**, au lieu de la laisser courir jusqu'au délai d'expiration pour une réponse qui serait ignorée : une recherche lourde cesse de charger le cluster. Une écriture va à son terme.

### Corrections

- **Une « nouvelle connexion » saisie avec l'URL d'un cluster connu ne perd plus les clés écrites à la main sur son entrée** (`secret_env`, `secret_file`, `proxy`, `distribution`, `version`) : elles sont conservées, et s'appliquent dès cette connexion — son proxy, son forçage de version. Limite connue de la 0.7.4.

### À savoir avant de mettre à jour depuis la 0.7.4

- **Rien à faire** : sans requête en cours, `Echap` fait ce qu'il faisait avant.

### Vérifications

- `go vet` et `go test ./...` passent, lancés sous Windows : tests unitaires et tests de l'interface sur un écran simulé de 80×24, où une requête est abandonnée, remplacée et chronométrée face à un serveur de test local ; les tests que Windows saute passent sous Linux.
- Les messages de la barre de statut tiennent sur une ligne de 80 colonnes en français et en anglais ; le plus long, une écriture abandonnée, en prend 70.
- À partir de cette version, chaque pull request est vérifiée sur GitHub : formatage, `go vet` et tests unitaires, sous Linux, Windows et macOS. Le workflow n'a que des droits de lecture et ses actions sont épinglées sur un commit.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3, avec laquelle les binaires sont construits.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6.
- L'abandon n'a pas été essayé sur un vrai cluster. Aucun audit externe indépendant n'a été mené.

### Limites connues

- Fermer la connexion n'annule pas ce que le cluster a déjà reçu : une écriture abandonnée a pu être exécutée.
- Les limites de la 0.7 restent valables.

## 0.7.4 (bêta) — octobre 2026

**En une phrase** : le secret d'un cluster peut être lu dans une variable d'environnement ou un fichier au lieu d'être saisi à chaque connexion.

### Nouveautés

- **Secret sans ressaisie** : `secret_env: NOM` (une variable d'environnement) ou `secret_file: chemin` (un fichier, chemin absolu ou en `~/`), ajoutés à la main sur l'entrée d'un cluster dans `config.yaml`, disent où lire son secret — mot de passe, secret ou forme `encoded` d'une API key, jeton Bearer, passphrase de la clé client, celui que demande son authentification. Le formulaire s'ouvre avec le champ rempli et le focus sur « Se connecter » : `Entrée` suffit. La zone de message nomme la variable ou le fichier.
- **Jamais bloquant** : variable absente ou vide, fichier manquant, illisible, vide ou de plus de 64 Kio, chemin relatif, les deux clés sur une même entrée, ou un fichier qui n'est pas un fichier texte ordinaire en UTF-8 (un tube, un périphérique, de l'UTF-16 comme en écrit `>` dans Windows PowerShell 5.1) — le champ reste vide, le message dit pourquoi, et le secret se saisit comme avant. Rien n'est envoyé avant « Se connecter ».
- **Le programme n'écrit toujours aucun secret** : `config.yaml` dit où est le secret, jamais ce qu'il est, et `F9` garde ses rappels à compléter. Le fichier est sous votre responsabilité : sous Linux et macOS, un fichier que d'autres utilisateurs peuvent lire est utilisé quand même, avec un avertissement (`chmod 600`).

### Corrections

- **Formulaire de connexion sur 80 colonnes** : l'URL d'une nouvelle connexion, les chemins du certificat client, de sa clé et du CA, et en français la passphrase, débordaient sur le cadre du formulaire ; ces champs sont désormais rétrécis pour y tenir, leur contenu défilant.
- **Champ secret après un changement d'authentification** : passer à un autre type d'authentification puis revenir laissait le champ vide à l'écran alors que le secret saisi était toujours envoyé ; le champ montre désormais ce qu'il contient.
- **Changement de panneau sous PuTTY** (#8) : l'aide (`F1`) et la documentation réservaient `Alt+←/→` à macOS ; ce raccourci change de panneau sur tous les systèmes, et c'est celui à utiliser là où `Ctrl+←/→` ne passe pas, comme sous PuTTY. Le conseil de l'aide sur PuTTY le cite désormais.

### À savoir avant de mettre à jour depuis la 0.7.3

- **Rien à faire** : un `config.yaml` sans `secret_env` ni `secret_file` se comporte comme avant — le secret est demandé à chaque connexion.

### Vérifications

- `go vet` et `go test ./...` passent, sous Windows : tests unitaires et tests de l'interface sur un écran simulé de 80×24 ; les tests des secrets passent aussi sous Linux, où sont vérifiés l'avertissement sur un fichier lisible par d'autres et le refus d'un périphérique.
- Basic Auth, API key et jeton Bearer se connectent sur un Elasticsearch 9.5.4 réel dont la sécurité est activée, chacun avec son secret lu dans une variable et dans un fichier, en passant par le formulaire de connexion. Les tests réels de l'authentification et de la protection (Elasticsearch 9.5.4, OpenSearch 3.9.0) passent toujours.
- Une relecture de sécurité des secrets a précédé la publication : aucune fuite du secret, rien d'envoyé avant « Se connecter ». Les deux points relevés — un tube ou un terminal désigné par `secret_file` figeait l'interface, un fichier en UTF-16 envoyait un secret déformé — sont corrigés et couverts par des tests.
- Recette visuelle des messages du formulaire, en français et en anglais, en 80×24.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3, qui compile les binaires.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6.
- Aucun audit externe indépendant n'a été réalisé.

### Limites connues

- Le secret est lu à l'ouverture du formulaire ; `F9` ne renvoie ni à la variable ni au fichier (il garde son rappel à compléter). Pas de trousseau du système.
- Une « nouvelle connexion » saisie avec l'URL d'un cluster déjà connu remplace son entrée : les clés écrites à la main (`secret_env`, `secret_file`, `proxy`, `distribution`, `version`) sont perdues. Choisir le cluster dans la liste les conserve.
- Les limites de la 0.7 restent valables.

## 0.7.3 (bêta) — octobre 2026

**En une phrase** : un cluster de production peut être protégé — confirmation ou refus des requêtes qui écrivent, et un bandeau qui le signale.

### Nouveautés

- **Protection par cluster**, choisie dans le formulaire de connexion, juste sous l'URL, et enregistrée dans `config.yaml` (`protection:`) :
  - « confirmation des écritures » (`confirm`) : une requête qui écrit ouvre une fenêtre qui nomme le cluster et la requête, avec le focus sur « Annuler » — `Entrée` par réflexe ou `Echap` n'envoie rien. « Envoyer » envoie la requête telle qu'elle a été résolue au `Ctrl+E`.
  - « lecture seule » (`read_only`) : une requête qui écrit est refusée, rien n'est envoyé, et la barre de statut dit comment l'autoriser.
  - « aucune » (`none`), le défaut : rien ne change pour les clusters existants.
- **Ce qui écrit** : tout `PUT`, tout `DELETE`, et tout `POST` absent d'une liste de lectures connues (`_search`, `_count`, `_msearch`, `_mget`, `_field_caps`, `_analyze`, `_explain`, les simulations de pipeline…) — `_bulk` et `_delete_by_query`, mais aussi `_refresh`, `_flush` ou `_forcemerge`, qui agissent sur le cluster. Le classement porte sur la requête après substitution des variables `${nom}`. Les `GET` passent, sauf `_refresh`, `_flush` et le SQL ou le PPL d'OpenSearch ; `F9`, la complétion et les recettes ne sont pas concernés. Le chemin classé est celui qui part réellement (sans ce qui suit un `#`), et un chemin à segment `.` ou `..` est toujours une écriture.
- **Bandeau** en haut de l'écran principal d'un cluster protégé : rouge en confirmation, jaune en lecture seule, avec un libellé facultatif (« PROD · lecture seule »). Il suit la langue de l'interface (`F3`). Un cluster sans protection garde exactement la mise en page des versions précédentes.
- **Historique des clusters** : la protection apparaît sous l'URL de chaque cluster protégé (`auth: basic · PROD · confirmation des écritures`).
- **Valeur inconnue** dans `config.yaml` (une faute de frappe comme `protection: readonly`) : la lecture seule s'applique, la plus restrictive, et le formulaire le signale.

Le niveau est fixé à la connexion : pour en changer, on se reconnecte. C'est un filet contre l'erreur de manipulation, pas une sécurité — n'importe qui pouvant lancer l'outil peut le retirer. Pour empêcher vraiment d'écrire, utilisez un compte sans droit d'écriture sur le cluster.

### Corrections

- **Le message de la barre d'état n'est plus coupé dès son premier mot sur un terminal de 80 colonnes** : une URL et un nom d'utilisateur réalistes ne lui laissaient que quelques colonnes. Il passe désormais avant le reste — l'utilisateur s'efface d'abord, puis l'URL est raccourcie, puis le cluster — et n'est coupé, avec un `…`, que s'il ne tient pas seul.

### Sécurité

- **Binaires compilés avec Go 1.27.3**, la dernière version de Go ; `go.mod` demande désormais cette version.

### À savoir avant de mettre à jour depuis la 0.7.2

- **Rien à faire** : un `config.yaml` sans `protection:` se charge comme avant, sans protection ni bandeau, et une connexion sans protection n'écrit pas de clé `protection:`.
- **Barre d'état** : sur un terminal étroit, le nom d'utilisateur, puis l'URL, s'effacent devant le message quand la place manque.

### Vérifications

- `go vet` et `go test ./...` passent, sous Windows : tests unitaires, dont un cas par motif de la liste des lectures, et tests de l'interface sur un écran simulé de 80×24.
- La protection est vérifiée sur un Elasticsearch 9.5.4 et un OpenSearch 3.9.0 réels : la suppression d'un index est refusée en lecture seule, où une recherche passe ; elle n'a pas lieu tant que la confirmation est annulée, a lieu une fois confirmée, et aussitôt sans protection. Les deux clusters exécutent bien `GET _refresh` et `GET _flush`, classés en écritures.
- Une relecture de sécurité de la protection a précédé la publication ; les contournements relevés (un `#` dans le chemin, des segments `..`, `GET _refresh`) sont corrigés et couverts par des tests.
- Recette visuelle des écrans de la protection, en 80×24.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.3.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6.
- Aucun audit externe indépendant n'a été réalisé.

### Limites connues

- La liste des lectures n'est pas extensible : une lecture qui n'y figure pas est confirmée, ou refusée en lecture seule, à tort. Seuls Elasticsearch 9.5 et OpenSearch 3.9 ont servi aux essais réels de la protection.
- Les limites de la 0.7 restent valables.

## 0.7.2 (bêta) — octobre 2026

**En une phrase** : TermDevTools s'installe avec `go install`, et la complétion garde la requête qui suit le curseur et accepte un `/` initial.

### Nouveautés

- **`go install github.com/gnocent/termdevtools@latest`** : le module porte désormais le chemin du dépôt, et les versions sont taguées sur trois nombres (`v0.7.2`), la forme que Go reconnaît. Le binaire est placé dans `GOBIN`, ou dans `$(go env GOPATH)/bin` si `GOBIN` n'est pas défini. Les binaires précompilés restent la voie recommandée.
- **`--version` sans version inscrite** : un binaire installé avec `go install` donne la version installée, et un binaire compilé par un simple `go build` dans un clone donne la version que Go déduit de git (`v0.7.3-0.<date>-<commit>`, avec `+dirty` si des fichiers ont été modifiés) au lieu de `dev`. `go run` affiche toujours `dev`.

### Complétion

- **Requête après le curseur** : compléter `_cat/ind` dans `GET _cat/ind?format=json` donne `_cat/indices?v&format=json` — les paramètres par défaut du candidat et votre requête sous un seul `?` — au lieu d'un second `?`. Votre requête est gardée telle que tapée, et une clé que vous fixez remplace le défaut de même clé.
- **`/` initial** : `GET /_cat/pl` ne complétait rien ; il donne désormais `GET /_cat/plugins?v`, en gardant le `/`. Une entrée `/_cat/...` d'un `endpoints.txt` est aussi reconnue comme commande `_cat`, et ses colonnes se complètent.
- **Une recherche au fil de la frappe qui ne trouve rien** : `Entrée` n'insère plus l'entrée restée sélectionnée par une recherche précédente ; elle ne fait rien tant que la recherche n'est pas corrigée (`Retour arrière`), annulée (`Echap`) ou remplacée par un choix explicite — flèches, `Tab`, `PgUp`/`PgDn`, `Home`/`End`, ou un clic sur une entrée.

### Développement

- `tools/testclusters.sh` fonctionne avec le `/bin/bash` 3.2 de macOS, et un test refuse les constructions Bash 4 qui le cassaient.

Merci à @efd6 pour la demande (#1) et à @amineamanzou pour les modifications (#3, #4, #6).

## 0.7.1 (bêta) — octobre 2026

### Corrections

- **Une ligne de requête incomplète n'exécute plus la requête du dessus** : `Ctrl+E` sur une ligne comme `GET`, en cours de saisie, envoyait la requête la plus proche au-dessus, un `DELETE` par exemple. Rien n'est envoyé désormais, et la barre de statut indique qu'aucune requête n'a été trouvée. Une ligne vide ou de commentaire entre deux requêtes exécute toujours celle du dessus.
- **Une nouvelle connexion n'échoue plus sous Linux à cause des dossiers de certificats** : `default_ca_dir` et `default_client_cert_dir` remplissaient les champs de certificat d'une nouvelle connexion avec un dossier, ensuite chargé comme un fichier — même en http, où ces champs sont masqués. Ils ne fixent plus que le point de départ du sélecteur de certificat.
- **Les fichiers TLS ne sont lus que s'ils servent** : le fichier CA seulement en https avec vérification, le certificat client seulement en https. Un chemin enregistré pour un cluster en http, ou sans vérification, ne bloque plus la connexion. La commande de `F9` suit la même règle.
- **Deux exports dans la même seconde ne s'écrasent plus** : le nom du fichier se termine désormais par un nombre aléatoire (`AAAAMMJJ-HHMMSS-<nombre>.json`).
- **`F7` pendant la récupération des colonnes `_cat`** : une réponse antérieure au rechargement ne remplace plus les nouvelles colonnes.

Merci à @fbaligand pour le signalement (#2) et à @amineamanzou pour les correctifs (#5, #7).

## 0.7 (bêta) — octobre 2026

**En une phrase** : TermDevTools atteint un cluster à travers un proxy, accepte les clés d'API telles que Kibana les donne ainsi que les jetons Bearer, et n'écrit plus rien à côté de son binaire.

**Pourquoi « bêta »** : comme la 0.6, cette version n'a encore été utilisée que par son auteur. Le passage par un proxy a été vérifié avec des proxys de test, pas avec un proxy d'entreprise réel. Les retours sont bienvenus.

### Nouveautés

- **Proxy HTTP et SOCKS5** : un cluster est joint à travers le proxy que désignent les variables d'environnement `HTTPS_PROXY` / `HTTP_PROXY`, sauf si `NO_PROXY` l'exclut. Pour un cluster en particulier, `proxy:` sur son entrée dans `config.yaml` l'emporte : une URL de proxy (`http://…`, ou `socks5://…` — ce qu'ouvre `ssh -D`), ou `none` pour une connexion directe. `F9` l'inscrit dans la commande curl quand c'est `config.yaml` qui le fixe.
- **Clé d'API sous sa forme `encoded`** : la clé telle que Kibana l'affiche à sa création se colle directement dans le champ du secret, sans identifiant. Celui-ci est tiré de la clé et enregistré. La saisie de l'identifiant et du secret fonctionne comme avant.
- **Jeton Bearer** : nouveau type d'authentification, pour un jeton de compte de service, un jeton d'accès ou un JWT. Comme tout secret, il est redemandé à chaque connexion et jamais enregistré.
- **Les exports vont dans votre dossier de configuration** : `Ctrl+S` sur le résultat écrit dans `~/.config/termdevtools/exports/`, et plus à côté du binaire. L'export fonctionne donc aussi dans une installation partagée ou en lecture seule, et chaque utilisateur a les siens. La barre de statut affiche toujours le chemin du fichier écrit.
- **Le rapport de plantage** (`crash-<date>.log`) est écrit au même endroit : le programme n'écrit plus rien dans le dossier de son binaire.
- **Messages de l'écran de connexion sur trois lignes** : une erreur longue n'est plus coupée après la première.

### Sécurité

- **Un proxy n'est jamais utilisé sans être affiché** : pendant la connexion, en tête du message si elle échoue, et dans la barre de statut une fois connecté. Ses identifiants, eux, ne sont jamais affichés ni copiés, et ne sont envoyés qu'à lui.
- **Un proxy joint en TLS (`https://proxy…`) est refusé** : les réglages TLS du cluster — son certificat client, une vérification désactivée — s'appliqueraient aussi au proxy.
- **Rien de secret dans `config.yaml`**, comme avant : des identifiants dans `proxy:` sont refusés, et un jeton Bearer n'est jamais enregistré.
- **Un secret de clé d'API sans identifiant est refusé avant tout envoi**, avec un message qui dit quoi saisir.
- **Binaires compilés avec Go 1.27.2.** Cette version de Go corrige des failles de sa bibliothèque standard publiées depuis la 0.6, dont deux concernent un client comme celui-ci : la désynchronisation d'une connexion HTTP/1 après le refus d'un tunnel `CONNECT` par un proxy (GO-2026-6605) et le contournement d'une limite mémoire à l'analyse d'en-têtes (GO-2026-6608). `go.mod` demande désormais cette version.

### À savoir avant de mettre à jour depuis la 0.6

- **Proxy** : la 0.6 ignorait `HTTPS_PROXY` et `HTTP_PROXY`. Si l'une d'elles est définie sur votre poste, un cluster joint en direct jusqu'ici passera par ce proxy. S'il ne le doit pas, ajoutez-le à `NO_PROXY`, ou mettez `proxy: none` sur son entrée dans `config.yaml`. En cas d'échec, le message commence par le proxy emprunté et rappelle ces deux remèdes.
- **Exports** : un dossier `exports/` resté à côté du binaire n'est ni déplacé ni supprimé ; récupérez-y vos fichiers si vous en avez besoin.
- **Clés d'API** : rien à faire. Les entrées existantes gardent leur identifiant ; seul le libellé du champ du secret change.

### Vérifications

- Mot de passe, clé d'API (sous ses deux formes) et jeton Bearer : vérifiés sur un Elasticsearch 9.5.4 réel dont la sécurité est activée — acceptés avec le bon secret, refusés avec un mauvais.
- Proxy : vérifié avec un proxy HTTP et un serveur SOCKS5 de test — tunnel vers un cluster en https avec certificat vérifié de bout en bout, identifiants de chacun gardés pour lui seul.
- `govulncheck` : aucune vulnérabilité connue, ni dans les dépendances ni dans la bibliothèque standard de Go 1.27.2. Avec Go 1.27.1, il en signalait huit dans la bibliothèque standard.
- Les données de référence (recettes, endpoints, colonnes `_cat`) n'ont pas changé depuis la 0.6 : leurs vérifications sur onze clusters réels restent celles de la 0.6 et n'ont pas été refaites.
- Aucun audit externe indépendant n'a été réalisé.

### Limites connues

- OpenSearch managé par AWS avec authentification IAM (SigV4) n'est pas pris en charge.
- Proxy : ses identifiants ne se donnent que par la variable d'environnement, en authentification Basic ; NTLM, Kerberos, les fichiers PAC et les réglages proxy de Windows ne sont pas pris en charge. Aucun proxy d'entreprise réel n'a été essayé.
- Jeton Bearer : seul un jeton de compte de service d'Elasticsearch a été essayé ; les JWT d'Elasticsearch et d'OpenSearch ne l'ont pas été. Le programme ne renouvelle pas un jeton expiré.
- L'animation de démonstration du README a été enregistrée avec la 0.5 : elle ne montre ni le catalogue de recettes, ni ces nouveautés.

## 0.6 (bêta) — octobre 2026

**En une phrase** : TermDevTools n'a plus besoin que de son binaire, reconnaît Elasticsearch et OpenSearch ainsi que leur version, et propose un catalogue de requêtes prêtes à l'emploi adapté au cluster.

**Pourquoi « bêta »** : le catalogue de recettes, la prise en charge d'OpenSearch et la sélection par version sont nouveaux. Ils ont été vérifiés sur onze clusters réels (voir plus bas), mais pas encore par d'autres utilisateurs que leur auteur. Les retours sont bienvenus.

### Nouveautés

- **Catalogue de recettes (`F8`)** : une centaine de requêtes prêtes à l'emploi, classées par thème — vue d'ensemble, shards et allocation, nœuds et ressources, index, tâches, snapshots, cycle de vie des index, montée de version et maintenance, recherche. On filtre en tapant, on prévisualise, `Entrée` insère la recette à la fin de l'éditeur, curseur sur sa requête. Les recettes sont rédigées en anglais.
- **Elasticsearch et OpenSearch, selon la version** : la distribution et la version du cluster sont détectées à la connexion et affichées dans la barre de statut (`ES 9.5.4`, `OS 2.19.6`). Seuls les recettes et les endpoints qui existent sur ce cluster sont proposés. Couverture : Elasticsearch de la 7.17 à la 9.x, OpenSearch 2.x et 3.x auto-hébergé.
- **Plus aucun fichier à installer à côté du binaire** : recettes, endpoints et colonnes `_cat` y sont intégrés. Les releases sont de simples binaires, accompagnés de leurs sommes SHA-256.
- **Vos propres recettes et endpoints** : de simples fichiers texte dans `~/.config/termdevtools/` (ou à côté du binaire, pour les partager), qui s'ajoutent à ceux du binaire sans les remplacer. `F7` les recharge ; une erreur dans un fichier est signalée avec le fichier et la ligne.
- **Colonnes `_cat` demandées au cluster** : la complétion des paramètres `h=` et `s=` interroge le cluster lui-même, elle est donc exacte quelle que soit sa version.
- **Clés client chiffrées au format PKCS#8** (mTLS) : le format qu'OpenSSL écrit par défaut est maintenant lu, en plus de l'ancien format PEM chiffré.
- **`termdevtools --version`** et **`termdevtools --export-defaults <dossier>`** (écrit les recettes et endpoints intégrés sous forme de fichiers, pour les lire ou s'en inspirer).

### Sécurité et fiabilité

- **Les redirections HTTP ne sont plus suivies.** Une redirection est affichée telle quelle. Auparavant, une réponse `302` transformait sans rien dire un `DELETE` ou un `POST` en `GET` de la nouvelle adresse.
- **Une URL contenant des identifiants est refusée** (`https://utilisateur:motdepasse@hôte`) : l'URL est enregistrée dans `config.yaml`, le mot de passe s'y serait retrouvé.
- **`Ctrl+C` sauvegarde toujours avant de quitter**, y compris quand l'aide, la recherche ou une liste est ouverte. Si la sauvegarde échoue, le programme le dit et attend un second `Ctrl+C`.
- **Sauvegardes atomiques** : un disque plein ou une coupure pendant l'écriture ne détruit plus le contenu précédent (requêtes, `config.yaml`).
- **`config.yaml` garde ses commentaires** après chaque connexion, ainsi que les clés que la version ne connaît pas et un dossier par défaut volontairement vide.
- **Une réponse de plus de 64 Mo n'est plus chargée** : la requête est signalée en échec, avec le conseil de la restreindre.
- **Corrections** : plantage de la recherche dans le résultat après un résultat plus court ; une connexion lente abandonnée ne peut plus remplacer la session ouverte entre-temps ; seule la réponse à la dernière requête envoyée est affichée ; avec la souris activée, le focus suit les clics.

### À savoir avant de mettre à jour depuis la 0.5

- **Fichiers annexes** : `cat_columns.txt` n'est plus lu et peut être supprimé. `endpoints.txt`, s'il est resté à côté du binaire, est lu comme un *complément* de la liste intégrée : supprimez-le sauf si vous y aviez ajouté vos propres endpoints. `cheatsheet.txt` garde son rôle ; supprimez-le pour obtenir le contenu de départ intégré.
- **Contenu de départ de l'éditeur** : quelques requêtes universelles au lieu d'une longue cheatsheet, dont le contenu se trouve maintenant dans le catalogue (`F8`). Vos requêtes déjà sauvegardées ne changent pas.
- **Adresse en `http://` qui redirigeait vers `https://`** : la connexion échoue désormais en indiquant la nouvelle adresse ; corrigez l'URL.
- **Identifiants dans l'URL** : une entrée de ce type dans `config.yaml` est refusée à la connexion ; retirez-les de l'URL et choisissez Basic Auth.
- **`F7`** recharge maintenant tous vos fichiers (variables, recettes, endpoints), plus seulement les variables.
- **Interface en anglais par défaut** : le programme démarre en anglais tant qu'aucune langue n'a été choisie ; `F3` passe au français et retient ce choix. Cela vaut aussi pour une installation existante où `F3` n'a jamais servi (la 0.5 n'enregistrait pas durablement la langue tant qu'elle n'avait pas été changée) : appuyez une fois sur `F3`. Une langue déjà choisie avec `F3` est conservée.
- **Fichiers générés en anglais** : les commentaires d'un nouveau `config.yaml` et d'un nouveau fichier de variables sont en anglais. Les fichiers existants ne sont pas réécrits.

### Vérifications

- Détection, endpoints, colonnes `_cat` et **chaque requête de chaque recette** exécutés sur onze clusters réels : Elasticsearch 7.17.29, 8.0.1, 8.11.4, 8.19.22, 9.0.8, 9.5.4 ; OpenSearch 2.0.1, 2.11.1, 2.19.6, 3.0.0, 3.9.0.
- Clés PKCS#8 : vérifiées sur des clés écrites par OpenSSL et par une connexion mTLS complète.
- `govulncheck` : aucune vulnérabilité connue dans les dépendances.

### Limites connues

- OpenSearch managé par AWS avec authentification IAM (SigV4) n'est pas pris en charge.
- Pas de proxy HTTP(S) : `HTTPS_PROXY` n'est pas pris en compte.
- Les clés d'API se saisissent sous la forme identifiant + secret, pas sous la forme `encoded`.
- Les exports (`Ctrl+S` sur le résultat) sont écrits à côté du binaire : dans une installation partagée ou en lecture seule, l'export échoue.
- L'animation de démonstration du README a été enregistrée avec la 0.5 : elle ne montre pas le catalogue de recettes.

## 0.5 — 24 août 2026

- Variables réutilisables `${nom}`, par cluster, rechargées avec `F7`.
- Numéros de ligne dans l'éditeur, fermeture automatique des accolades, crochets et guillemets.
- Sélecteur de fichier pour les certificats de l'écran de connexion.

## 0.4 — 14 août 2026

- `F10` comme alternative à `Tab` pour la complétion, sur les terminaux qui interceptent `Tab`.
- Souris désactivée par défaut.
- Rapport de plantage écrit dans un fichier.
- Complétion améliorée, rappel de la requête en tête du résultat.
- Correction d'un décalage dans la recherche, la complétion et le ciblage de la requête après des caractères accentués.

## 0.3 — 13 août 2026

- Scripts d'installation (`install.sh`, `install.ps1`).
- Sous macOS, `Option`/`Alt` accepté à la place de `Ctrl` pour trois raccourcis.

## 0.2 — 13 août 2026

- Interface en français ou en anglais, `F3` pour changer de langue.

## 0.1 — 12 août 2026

- Première version publiée : éditeur de requêtes, exécution de la requête sous le curseur, résultat JSON mis en forme.
