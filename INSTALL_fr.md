*(English version: [INSTALL.md](INSTALL.md))*

# Installer et paramétrer TermDevTools

Ce guide va du téléchargement à la première requête, puis détaille chaque réglage. Pour une vue d'ensemble du produit, voir le [README](README_fr.md).

- [1. Ce qu'il faut](#1-ce-quil-faut)
- [2. Installer le binaire](#2-installer-le-binaire)
- [3. Première connexion](#3-première-connexion)
- [4. Premiers pas dans l'interface](#4-premiers-pas-dans-linterface)
- [5. Réglages : `config.yaml`](#5-réglages--configyaml)
- [6. Vos fichiers : requêtes, variables, recettes, endpoints](#6-vos-fichiers--requêtes-variables-recettes-endpoints)
- [7. Installation partagée](#7-installation-partagée)
- [8. Mettre à jour](#8-mettre-à-jour)
- [9. Désinstaller](#9-désinstaller)
- [10. En cas de problème](#10-en-cas-de-problème)

## 1. Ce qu'il faut

- **Un seul fichier** : le binaire `termdevtools`. Aucune dépendance, aucun fichier à poser à côté, aucun accès à Internet à l'exécution.
- **Un terminal d'au moins 80 colonnes sur 24 lignes.** Recommandés : Windows Terminal, le Terminal de macOS ou iTerm2, n'importe quel terminal Linux, y compris à travers SSH. PuTTY est déconseillé (plusieurs raccourcis y sont mal transmis).
- **Un accès réseau au cluster** depuis la machine où tourne TermDevTools — direct, ou à travers un proxy HTTP ou SOCKS5 (§5) — et un compte autorisé au minimum à lire la racine du cluster (`GET /`) : c'est la requête qui valide la connexion.

Clusters pris en charge : Elasticsearch de la 7.17 à la 9.x, OpenSearch 2.x et 3.x auto-hébergé.

## 2. Installer le binaire

Les binaires sont publiés sur la page [Releases](https://github.com/gnocent/termdevtools/releases) :

| Plateforme | Fichier |
|---|---|
| Linux (x86-64) | `termdevtools-linux-amd64` |
| Windows (x86-64) | `termdevtools-windows-amd64.exe` |
| macOS (Apple Silicon) | `termdevtools-darwin-arm64` |
| Sommes de contrôle | `SHA256SUMS` |

### 2.1 Linux

1. Téléchargez `termdevtools-linux-amd64` et `SHA256SUMS` dans le même dossier.
2. Vérifiez le fichier :
   ```bash
   sha256sum -c SHA256SUMS --ignore-missing
   ```
   La ligne `termdevtools-linux-amd64: OK` (ou `Réussi`) doit s'afficher.
3. Rendez-le exécutable et placez-le dans un dossier de votre `PATH` :
   ```bash
   chmod +x termdevtools-linux-amd64
   mkdir -p ~/.local/bin
   mv termdevtools-linux-amd64 ~/.local/bin/termdevtools
   ```
4. Vérifiez :
   ```bash
   termdevtools --version
   ```
   Si la commande est introuvable, `~/.local/bin` n'est pas dans votre `PATH` : ajoutez `export PATH="$HOME/.local/bin:$PATH"` à votre `~/.bashrc`, ou lancez le binaire par son chemin complet.

**Machine sans accès à Internet** : téléchargez les deux fichiers ailleurs, transférez-les (`scp`, support amovible), puis reprenez à l'étape 2. Rien d'autre n'est à transférer.

### 2.2 macOS (Apple Silicon)

1. Téléchargez `termdevtools-darwin-arm64` et `SHA256SUMS`.
2. Vérifiez le fichier : la commande ci-dessous affiche une empreinte, qui doit être identique à celle de la ligne `termdevtools-darwin-arm64` de `SHA256SUMS`.
   ```bash
   shasum -a 256 termdevtools-darwin-arm64
   ```
3. Rendez-le exécutable et placez-le dans votre `PATH` :
   ```bash
   chmod +x termdevtools-darwin-arm64
   mkdir -p ~/.local/bin
   mv termdevtools-darwin-arm64 ~/.local/bin/termdevtools
   ```
4. Le binaire n'est pas signé par un compte développeur Apple. Si macOS refuse de le lancer parce qu'il a été téléchargé, retirez la marque de quarantaine :
   ```bash
   xattr -d com.apple.quarantine ~/.local/bin/termdevtools
   ```
5. Vérifiez avec `termdevtools --version`.

Les Mac à processeur Intel ne sont pas fournis en binaire : compilez depuis les sources (§2.4).

### 2.3 Windows

1. Téléchargez `termdevtools-windows-amd64.exe` et `SHA256SUMS`.
2. Vérifiez le fichier dans PowerShell : l'empreinte affichée doit être celle de la ligne correspondante de `SHA256SUMS` (la casse des lettres n'a pas d'importance).
   ```powershell
   Get-FileHash .\termdevtools-windows-amd64.exe -Algorithm SHA256
   ```
3. Renommez-le `termdevtools.exe` et placez-le dans un dossier à vous, par exemple `%LOCALAPPDATA%\termdevtools\`.
4. Lancez-le depuis **Windows Terminal** (ou PowerShell) par son chemin, ou ajoutez ce dossier à votre `PATH`.
5. Le binaire n'est pas signé : Windows peut afficher un avertissement au premier lancement.

### 2.4 Depuis les sources

Il faut [Go](https://go.dev/) 1.26 ou plus récent. `go.mod` demande la chaîne de compilation Go 1.27.5, celle qui compile les binaires publiés : une version plus ancienne de Go la télécharge d'elle-même. Sur une machine sans accès à Internet, installez donc Go 1.27.5 ou plus récent.

```bash
git clone https://github.com/gnocent/termdevtools.git
cd termdevtools
./install.sh        # Linux, macOS
```

```powershell
.\install.ps1       # Windows
```

Les scripts compilent pour votre machine et installent le binaire dans `~/.local/share/termdevtools` (lié dans `~/.local/bin`) ou `%LOCALAPPDATA%\termdevtools`. Les variables `TERMDEVTOOLS_INSTALL_DIR` et `TERMDEVTOOLS_BIN_DIR` changent ces emplacements. Pour seulement compiler : `go build -o termdevtools .`

Sans cloner, à partir de la 0.7.2 : `go install github.com/gnocent/termdevtools@latest` (ou `@v0.7.2` pour une version donnée) place le binaire dans `GOBIN`, ou dans `$(go env GOPATH)/bin` si `GOBIN` n'est pas défini.

## 3. Première connexion

Lancez `termdevtools`. L'interface démarre en anglais ; une fois connecté, `F3` la passe en français et retient ce choix (ou mettez `language: fr` dans `config.yaml`, §5, avant de relancer). Les libellés ci-dessous sont ceux, en anglais, d'un premier lancement, suivis entre parenthèses de leur équivalent en français.

1. **L'écran de connexion** liste les clusters déjà utilisés — aucun la première fois — puis **« + New connection »** (*+ Nouvelle connexion*) et **« Quit »** (*Quitter*). Choisissez « + New connection » avec les flèches et `Entrée`.
2. **URL** : l'adresse du cluster, schéma et port compris, par exemple `https://es.example.com:9200`. N'y mettez pas d'identifiants (`https://utilisateur:motdepasse@…` est refusé : l'URL est enregistrée).
3. **Protection** : pour un cluster qui compte — la production —, `Entrée` ouvre la liste.

   | Choix | Effet |
   |---|---|
   | none (*aucune*) | Tout est envoyé, comme dans les versions précédentes. |
   | writes need confirmation (*confirmation des écritures*) | Bandeau rouge. Une requête qui écrit ouvre une fenêtre de confirmation dont le bouton actif est « Cancel » (*Annuler*) : `Entrée` par réflexe n'envoie rien. `Tab` ou `→` jusqu'à « Send » (*Envoyer*), puis `Entrée`, l'envoie. |
   | read-only (*lecture seule*) | Bandeau jaune. Une requête qui écrit est refusée, rien n'est envoyé. |

   Une requête qui écrit, c'est tout `PUT` et tout `DELETE`, et tout `POST` qui n'est pas une recherche ou une autre lecture connue (`_search`, `_count`, `_msearch`, `_mget`, `_analyze`…) : `_bulk`, `_delete_by_query`, mais aussi `_refresh` ou `_forcemerge`. Les `GET` sont envoyés, sauf `_refresh` et `_flush`, qui agissent sur le cluster. Le niveau vaut pour toute la session : pour en changer, quittez et reconnectez-vous.

   **Label (banner)** (*Libellé (bandeau)*), juste dessous : quelques mots affichés dans le bandeau, par exemple `PROD`. Avec « none », le champ est grisé et `Tab` le saute.
4. **Authentication** (*Authentification*) : `Tab` jusqu'au champ, `Entrée` pour ouvrir la liste, puis choisissez. Les champs qui suivent s'adaptent à ce choix.

   | Choix | Champs à remplir |
   |---|---|
   | none (*aucune*) | — |
   | Basic Auth | *Username*, *Password* (*Mot de passe*) |
   | API Key | *API Key ID*, puis *Secret, or encoded key (no ID)* (*Secret, ou clé encodée (sans ID)*) : le secret de la clé — ou la clé entière sous sa forme `encoded`, auquel cas l'identifiant est inutile |
   | Bearer token (*jeton Bearer*) | *Token* (*Jeton*) |
   | client certificate (mTLS) (*certificat client (mTLS)*) | *Client certificate*, *Client private key*, *Key passphrase* si la clé est chiffrée |

5. **TLS** (URL en `https://` seulement) :
   - *CA file* (*Fichier CA*) : le certificat de l'autorité qui a signé celui du cluster, s'il ne fait pas partie des autorités connues de votre système. `Entrée` sur ce champ ouvre un sélecteur de fichier quand un dossier par défaut est configuré (§5) ; sinon, tapez le chemin.
   - *Verify server certificate (TLS)* (*Vérifier le certificat serveur (TLS)*) : coché par défaut. Ne le décochez que pour un test, sur un réseau de confiance.
6. `Tab` jusqu'à **« Connect »** (*Se connecter*), puis `Entrée`. `Echap` ou « Cancel » (*Annuler*) revient à la liste.

Une fois connecté, la barre de statut indique ce qui a été reconnu : `ES 9.5.4`, `OS 2.19.6`.

**Ce qui est retenu, et ce qui ne l'est pas.** L'URL, la protection et son libellé, le type d'authentification, le nom d'utilisateur, l'identifiant de clé d'API et les chemins de certificats sont enregistrés dans `config.yaml` : à la prochaine connexion, ce cluster apparaît dans la liste et seul le secret est redemandé. Les mots de passe, secrets de clé d'API, jetons et passphrases ne sont **jamais** écrits sur le disque. Pour ne plus saisir le secret, ajoutez à la main `secret_env: NOM_DE_VARIABLE` ou `secret_file: ~/chemin/du/fichier` à l'entrée du cluster dans `config.yaml` : il y est lu à l'ouverture du formulaire (voir le [README](README_fr.md#configuration)).

### Créer une clé d'API (Elasticsearch)

Depuis un outil déjà connecté au cluster (TermDevTools avec Basic Auth convient) :

```
POST _security/api_key
{
  "name": "termdevtools"
}
```

La réponse contient `id`, `api_key` et `encoded`. Deux façons de la saisir, au choix :

- `id` dans *API Key ID* et `api_key` dans le champ du secret ;
- `encoded` seul dans le champ du secret, *API Key ID* laissé vide. C'est aussi la forme que Kibana affiche à la création d'une clé. L'identifiant est alors tiré de la clé et enregistré pour la prochaine fois.

### Jeton Bearer

Choisissez *Bearer token* quand le cluster attend un en-tête `Authorization: Bearer …` : jeton de compte de service ou jeton d'accès d'Elasticsearch, JWT d'Elasticsearch ou d'OpenSearch. Collez le jeton seul ; s'il a été copié avec le mot `Bearer`, celui-ci est retiré.

Le jeton n'est jamais enregistré : il est redemandé à chaque connexion, et TermDevTools ne le renouvelle pas quand il expire. Pour un accès durable, préférez une clé d'API.

### Certificat client (mTLS)

- Le certificat et la clé sont attendus au format PEM, dans deux fichiers.
- Une clé protégée par une passphrase est acceptée dans les deux formats courants : `BEGIN ENCRYPTED PRIVATE KEY` (PKCS#8, celui qu'OpenSSL écrit par défaut) et `BEGIN RSA PRIVATE KEY` avec un en-tête `DEK-Info`.
- Les fichiers `.p12`/`.pfx` ne sont pas lus : convertissez-les en PEM avec OpenSSL.

## 4. Premiers pas dans l'interface

- **À gauche**, l'éditeur : une requête par bloc, comme dans la console de Kibana. À la première connexion à un cluster, il contient déjà quelques requêtes valables partout.
  ```
  GET _cluster/health

  GET _cat/indices?v&s=store.size:desc
  ```
- **`Ctrl+E`** exécute la requête où se trouve le curseur ; le résultat s'affiche **à droite**.
- **`F8`** ouvre le catalogue de recettes : tapez quelques mots (`unassigned`, `disk`, `snapshot`…), choisissez avec les flèches, `Entrée` insère la recette à la fin de l'éditeur, prête à être exécutée.
- **`Ctrl+P`** liste les requêtes déjà exécutées sur ce cluster : tapez pour filtrer, `Entrée` en ramène une dans l'éditeur, prête à être exécutée.
- **`Tab`** (ou `F10`) complète un endpoint en cours de frappe, et les colonnes des commandes `_cat` après `h=` ou `s=`.
- **`Ctrl+S`** sauvegarde vos requêtes pour ce cluster ; elles le sont aussi en quittant avec **`Ctrl+C`**.
- **`F1`** affiche tous les raccourcis.

## 5. Réglages : `config.yaml`

Le fichier est créé au premier lancement, chaque paramètre accompagné d'un commentaire (en anglais).

| Système | Emplacement |
|---|---|
| Linux, macOS | `~/.config/termdevtools/config.yaml` |
| Windows | `%USERPROFILE%\.config\termdevtools\config.yaml` |

Si la variable `XDG_CONFIG_HOME` est définie, le dossier est `$XDG_CONFIG_HOME/termdevtools/`.

| Paramètre | Valeur par défaut | Rôle |
|---|---|---|
| `default_timeout_seconds` | `120` | Délai maximal d'une requête, en secondes. |
| `language` | `en` | Langue de l'interface : `en` ou `fr`. `F3` la change et met cette ligne à jour. |
| `mouse` | `false` | Active la souris (clic pour changer de panneau, choisir dans une liste). Désactivée, la sélection et le copier-coller du terminal restent disponibles. |
| `history` | `true` | Garde les requêtes exécutées sur chaque cluster, pour `Ctrl+P` (§6). `false` : rien n'est lu ni écrit ; les fichiers existants restent, supprimez-les si vous le souhaitez. |
| `default_ca_dir` | `/etc/pki/tls/certs` sous Linux, vide ailleurs | Dossier d'où part le sélecteur du champ *Fichier CA* (`Entrée` dessus). Le champ lui-même reste vide tant qu'aucun fichier n'est choisi. |
| `default_client_cert_dir` | idem | Même chose pour le certificat et la clé du client. |
| `clusters` | vide | L'historique des connexions, le plus récent en premier. Tenu à jour par le programme. |

Pour chaque cluster, deux lignes facultatives remplacent la détection automatique quand elle ne peut pas aboutir — un proxy qui masque la réponse du cluster, ou un OpenSearch en mode compatibilité, qui annonce une fausse version :

```yaml
clusters:
  - url: https://search.example.com
    auth_type: basic
    username: admin
    distribution: opensearch   # elasticsearch | opensearch
    version: "2.19"
    tls:
      verify: true
```

**Proxy.** Sans rien régler, un cluster est joint à travers le proxy que désignent les variables d'environnement, comme le fait `curl` :

| Variable | Rôle |
|---|---|
| `HTTPS_PROXY` | Proxy pour les clusters en `https://`. |
| `HTTP_PROXY` | Proxy pour les clusters en `http://`. |
| `NO_PROXY` | Noms, domaines ou adresses à joindre sans proxy, séparés par des virgules : `es-interne.example.com,.intra.example.com,10.0.0.0/8`. |

`localhost` et `127.0.0.1` ne passent jamais par le proxy de l'environnement. Sous Windows, seules ces variables sont lues, pas les réglages proxy du système.

Pour un cluster en particulier, la ligne facultative `proxy:` l'emporte sur l'environnement :

```yaml
clusters:
  - url: https://es-dmz.example.com:9200
    auth_type: basic
    username: admin
    proxy: http://proxy.example.com:3128   # ou socks5://127.0.0.1:1080, ou none
    tls:
      verify: true
```

| Valeur de `proxy:` | Effet |
|---|---|
| `http://hôte:port` | Ce proxy HTTP. Un cluster en https y passe par un tunnel : le proxy ne voit que l'adresse demandée. |
| `socks5://hôte:port` | Ce proxy SOCKS5 — par exemple `socks5://127.0.0.1:1080` après `ssh -D 1080 bastion`. |
| `none` | Connexion directe, quel que soit l'environnement. |

Trois limites : un proxy joint en TLS (`https://proxy…`) est refusé ; un proxy qui demande un mot de passe se déclare dans la variable d'environnement (`HTTPS_PROXY=http://utilisateur:motdepasse@proxy:3128`), jamais dans `config.yaml` ; l'authentification NTLM ou Kerberos et les fichiers PAC ne sont pas pris en charge.

Le proxy utilisé est affiché pendant la connexion, puis dans la barre de statut. Pour un cluster qui n'est pas encore dans l'historique, écrivez son entrée à la main comme ci-dessus, ou passez par les variables d'environnement.

**Protection.** Le niveau choisi dans le formulaire de connexion (§3) est enregistré sur l'entrée du cluster, avec son libellé :

```yaml
clusters:
  - url: https://es-prod.example.com:9200
    protection: confirm   # none (défaut, ligne alors absente) | confirm | read_only
    label: PROD
    auth_type: basic
    username: admin
```

Une valeur que le programme ne connaît pas (`protection: readonly`, faute de frappe) vaut `read_only`, le plus restrictif : le formulaire le signale à son ouverture, et la connexion suivante enregistre `read_only`. Un libellé sans protection est conservé, sans effet.

Cette protection est un filet contre l'erreur, pas une sécurité : n'importe qui pouvant lancer l'outil peut la retirer. Pour qu'un cluster ne puisse vraiment pas être modifié, connectez-vous avec un compte qui n'a pas le droit d'écrire.

Modifiez le fichier avec TermDevTools fermé : le programme le réécrit à chaque connexion réussie (il conserve vos commentaires et les clés qu'il ne connaît pas).

## 6. Vos fichiers : requêtes, variables, recettes, endpoints

Tous se trouvent dans le dossier de configuration (§5), et aucun n'est obligatoire.

| Fichier | Contenu | Créé par |
|---|---|---|
| `queries_<cluster>.txt` | Le contenu de l'éditeur pour ce cluster. | `Ctrl+S`, et en quittant |
| `variables_<cluster>.txt` | Vos variables `${nom}` pour ce cluster, une par ligne : `index=mon-index`. | le programme, à la première connexion |
| `history_<cluster>.jsonl` | Les requêtes exécutées sur ce cluster, avec leur date, leur statut et leur durée (`Ctrl+P` liste les 1000 dernières) — jamais les réponses, ni les corps qui semblent porter un secret. Supprimez-le pour vider l'historique. | le programme, à chaque requête exécutée |
| `recipes/*.txt` | Vos recettes, ajoutées au catalogue. | le programme crée un modèle commenté, `my-recipes.txt` |
| `endpoints.txt` | Vos endpoints, ajoutés à la complétion : un par ligne. | vous |
| `exports/` | Les résultats exportés, un fichier horodaté par export. | `Ctrl+S` sur le résultat |

**Variables.** Une requête peut contenir `${index}` : la valeur est prise dans le fichier de variables au moment de l'exécution. Les recettes du catalogue utilisent `index`, `node`, `repository`, `snapshot`, `field` et `task_id`. Une variable non définie arrête la requête avec un message qui la nomme.

**Recettes.** Un fichier de recettes s'écrit comme l'éditeur, avec quelques directives en commentaire :

```
# @group Snapshots
# @recipe Snapshots nocturnes
# @tags backup
# Ce commentaire s'affiche dans l'aperçu.
GET _snapshot/nightly/_all
```

- `@group` : le thème ; un thème existant range la recette avec celles du binaire.
- `@recipe` : le titre ; avec le groupe et le titre d'une recette intégrée, elle la remplace.
- `@tags` : des mots supplémentaires pour le filtre.
- `@es >=8.7` ou `@opensearch >=2.4 <3.0` : réserve la recette à certains clusters.

Après toute modification, **`F7`** recharge sans redémarrer. Une erreur dans un fichier est signalée dans la barre de statut, avec le fichier et la ligne. Les fichiers doivent être en UTF-8.

Pour lire les recettes et endpoints intégrés, ou vous en inspirer :

```bash
termdevtools --export-defaults ~/termdevtools-defaults
```

## 7. Installation partagée

Plusieurs personnes peuvent utiliser le même binaire sur un serveur : chacune garde son historique, ses requêtes et ses variables dans son propre dossier de configuration.

Ce qui est déposé **à côté du binaire** vaut pour tous :

| Fichier | Effet |
|---|---|
| `recipes/*.txt` | Recettes communes, ajoutées au catalogue de chacun. |
| `endpoints.txt` | Endpoints communs, ajoutés à la complétion. |
| `cheatsheet.txt` | Contenu de départ de l'éditeur, à la place de celui du binaire. |

**Le dossier du binaire doit n'être modifiable que par des personnes de confiance** : ce qui s'y trouve est proposé à tous les utilisateurs. Il peut rester en lecture seule pour les utilisateurs : le programme n'y écrit rien, et les exports (`Ctrl+S` sur le résultat) vont dans le dossier de configuration de chacun (§6).

## 8. Mettre à jour

Remplacez le binaire par le nouveau. Vos fichiers ne sont pas touchés.

### Depuis la 0.6

- **Proxy.** La 0.6 ignorait les variables `HTTPS_PROXY` et `HTTP_PROXY` ; elles sont désormais respectées. Si l'une d'elles est définie sur votre poste, un cluster joint en direct jusqu'ici passera par ce proxy, et la connexion peut échouer si le proxy ne sait pas l'atteindre. Le message commence alors par `Through proxy …` (*Via le proxy …*). Pour le joindre sans proxy : ajoutez-le à `NO_PROXY`, ou mettez `proxy: none` sur son entrée dans `config.yaml` (§5).
- **Exports.** Ils étaient écrits dans un dossier `exports/` à côté du binaire ; ils le sont désormais dans le dossier de configuration (§6). L'ancien dossier n'est ni déplacé ni supprimé : récupérez-y vos fichiers si vous en avez besoin.

### Depuis la 0.5

Tout ce qui précède, et de plus :

- Trois fichiers étaient installés à côté du binaire :
  - `cat_columns.txt` n'est plus lu : supprimez-le.
  - `endpoints.txt` est lu comme un complément de la liste intégrée : supprimez-le, sauf si vous y aviez ajouté vos propres endpoints.
  - `cheatsheet.txt` fournit toujours le contenu de départ de l'éditeur : supprimez-le pour obtenir celui du binaire.
- L'interface démarre en anglais tant qu'aucune langue n'a été choisie : si elle était en français, appuyez une fois sur `F3` après la connexion, le choix est retenu.

Voir aussi « À savoir avant de mettre à jour » dans le [journal des versions](CHANGELOG_fr.md), pour chaque version.

## 9. Désinstaller

Supprimez le binaire et le dossier de configuration (§5) : TermDevTools n'écrit rien ailleurs. Une version jusqu'à la 0.6 a pu laisser, à côté du binaire, un dossier `exports/` et des fichiers `crash-<date>.log`.

## 10. En cas de problème

Les messages sont cités en anglais, tels qu'un premier lancement les affiche, puis en français (après `F3`).

| Symptôme | Cause probable, et que faire |
|---|---|
| `x509: certificate signed by unknown authority` | Le certificat du cluster est signé par une autorité inconnue de votre système : renseignez le champ *CA file* (*Fichier CA*). |
| `The cluster responded HTTP 401` / `Le cluster a répondu HTTP 401` | Identifiants refusés — mot de passe, secret de clé d'API, ou jeton Bearer erroné ou expiré. |
| `API Key ID missing…` / `API Key ID manquant…` | Le champ du secret ne contient qu'un secret, sans identifiant : renseignez *API Key ID*, ou collez la clé sous sa forme `encoded` (§3). |
| `The cluster responded HTTP 403` / `Le cluster a répondu HTTP 403` | Le compte n'a pas le droit de lire la racine du cluster (`GET /`) : il lui faut au moins le privilège de supervision (`monitor`). |
| `The cluster responded HTTP 301` (ou `302`…) suivi d'une adresse | L'URL saisie redirige ailleurs : utilisez l'adresse indiquée. Les redirections ne sont jamais suivies. |
| `No credentials in the URL…` / `Pas d'identifiants dans l'URL…` | Retirez `utilisateur:motdepasse@` de l'URL et choisissez Basic Auth. |
| L'en-tête affiche `Cluster` au lieu de `ES …` ou `OS …` | Le cluster n'a pas été reconnu : tout est proposé sans filtrage. Indiquez `distribution` et `version` dans `config.yaml` (§5). |
| `Tab` ne complète pas | Certains terminaux interceptent `Tab` : utilisez `F10`. |
| `Ctrl+←/→` ne change pas de panneau sous macOS | Le système l'intercepte : utilisez `Option+←/→`. |
| `F2` ou `F9` ne copie rien | La copie passe par le terminal (OSC 52) — sauf sur un Mac hors SSH, où elle passe par `pbcopy` et fonctionne dans n'importe quel terminal. Windows Terminal, WezTerm, kitty, Alacritty et iTerm2 (une fois activé dans ses réglages) la prennent en charge ; PuTTY, le Terminal de macOS (à travers SSH), GNOME Terminal et les autres terminaux basés sur VTE, non. Dans `tmux` : `set -g set-clipboard on` ; `screen` demande une configuration. |
| Une requête sur une énorme réponse échoue avec « response larger than 64 MB » | Restreignez-la : `filter_path`, `size`, ou `h=` pour les commandes `_cat`. |
| Un proxy est nécessaire pour atteindre le cluster | Définissez `HTTPS_PROXY`, ou `proxy:` sur l'entrée du cluster dans `config.yaml` (§5). |
| Le message commence par `Through proxy …` / `Via le proxy …` | La tentative est passée par ce proxy. Si le cluster se joint sans proxy — c'était le cas jusqu'à la 0.6, qui ignorait `HTTPS_PROXY` — ajoutez-le à `NO_PROXY`, ou mettez `proxy: none` sur son entrée dans `config.yaml` (§5). |
| `HTTP 407`, ou `Proxy Authentication Required` | Le proxy demande un mot de passe : `HTTPS_PROXY=http://utilisateur:motdepasse@proxy:3128`. Seule l'authentification Basic est prise en charge. |
| `a proxy reached over TLS (https://) is not supported` | Le proxy est déclaré en `https://` : utilisez son adresse en `http://`, ou un proxy SOCKS5 (§5). |
| Le programme a planté | Un fichier `crash-<date>.log` est écrit dans le dossier de configuration (§5), ou affiché s'il ne peut pas l'être : joignez-le à un [rapport d'anomalie](https://github.com/gnocent/termdevtools/issues), après avoir vérifié qu'il ne contient rien de confidentiel. |
