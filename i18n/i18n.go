// Package i18n provides the message catalogs (French, English) for
// TermDevTools' user interface, selected via config.Config.Language. See
// SPEC.md §3 for the screens this covers.
package i18n

import "strings"

const (
	FR = "fr"
	EN = "en"
)

// Strings is the full set of user-facing text in the interface. Both the fr
// and en catalogs below are values of this same struct. The compiler doesn't
// notice a field given a value in one and forgotten in the other — it is
// simply empty there: the package's tests do, along with format verbs that
// differ between the two.
type Strings struct {
	// Connect screen (connect.go)
	ConnectListTitle       string
	NewConnectionLabel     string
	NewConnectionSecondary string
	QuitLabel              string
	// added to an open cluster's line in the list (Ctrl+O): choosing it goes back to it
	ConnectOpenMarker string
	// an open cluster's URL typed as a new connection: it is gone back to, what the form held not applied
	WarnAlreadyOpen            string
	NewConnectionFormTitle     string
	ConnectFormTitleFmt        string // " Connecting to %s "
	AuthFieldLabel             string
	AuthNone                   string
	AuthBasic                  string
	AuthAPIKey                 string
	AuthBearer                 string
	AuthMTLS                   string
	FieldURL                   string
	FieldURLReadOnly           string
	FieldUsername              string
	FieldPassword              string
	FieldAPIKeyID              string
	FieldAPIKeySecret          string // the secret, or the whole key in its "encoded" form
	FieldBearerToken           string
	FieldClientCert            string
	FieldClientKey             string
	FieldKeyPassphrase         string
	FieldCAFile                string
	FieldVerifyTLS             string
	ButtonConnect              string
	ButtonCancel               string
	ErrURLRequired             string
	ErrURLCredentials          string // a user:password@ part in the URL, which is saved and displayed as is
	ErrAPIKeyIDRequired        string // API Key authentication with neither an ID nor an encoded key
	StatusConnecting           string
	ErrConnectFailedFmt        string // "%s" — why the connection failed
	ErrClusterHTTPFmt          string // "%d" — the HTTP status the cluster answered with
	WarnConnectedSaveFailedFmt string // "%s" — why config.yaml couldn't be saved, though connected
	WarnTargetOverrideFmt      string // "%s" — why config.yaml's distribution/version override was ignored
	// A proxy is never used without being shown. The first "%s" is its
	// address; the second, where given, where it comes from: an environment
	// variable (HTTPS_PROXY) or "config.yaml".
	StatusConnectingViaProxyFmt string // "%s", "%s"
	InfoProxyFmt                string // "%s", "%s" — once connected
	HintProxyEnvFmt             string // "%s", "%s" — put in front of a connection failure
	HintProxyConfigFmt          string // "%s" — same, for a proxy set in config.yaml
	DisplayUserNoAuth           string
	// The secret a cluster's secret_env or secret_file points to: where it
	// was read from, or why it wasn't — then it is typed as usual. "%s" is
	// the variable or the file as written in config.yaml.
	InfoSecretEnvFmt          string // "%s"
	InfoSecretFileFmt         string // "%s"
	WarnSecretFileReadableFmt string // "%s" — read, but other users can read the file too
	ErrSecretEnvFmt           string // "%s" — not set, or empty
	ErrSecretFileFmt          string // "%s", "%v" — why the file couldn't be read
	ErrSecretFileRelativeFmt  string // "%s"
	ErrSecretFileSizeFmt      string // "%s" — empty, or larger than a secret can be
	ErrSecretFileEncodingFmt  string // "%s" — UTF-16 or binary, not text in UTF-8
	ErrSecretBothKeys         string

	// Certificate picker popup (connect.go): Enter on the CA/client-cert/
	// client-key fields browses the configured default_ca_dir/
	// default_client_cert_dir instead of typing a filename from memory.
	BrowseHint                string
	CertPickerTitleFmt        string
	ErrNoCertDirConfiguredFmt string
	ErrNoCertFilesInDirFmt    string
	ErrCertDirNotFoundFmt     string // "the %s directory doesn't exist"

	// Main layout (app.go, editor.go, result.go)
	EditorTitle         string
	ResultTitle         string
	ResultWatchTitleFmt string // "%d", "%s" — seconds between runs, time of the last one
	CompletionTitle     string
	ResultDiffTitleFmt  string // "%s" — time of the run compared with
	HelpViewTitle       string
	SearchLabel         string

	// Watch mode (watch.go)
	WatchLabel       string
	ErrWatchWriteFmt string // "%s", "%s" — the method and path refused
	ErrWatchInterval string
	// Status line of a pass: "%s" is the result (StatusResultFmt).
	WatchRunningForFmt string // "%d" — seconds since the pass was sent
	WatchFirstFmt      string // "%s"
	WatchChangesFmt    string // "%s", "%d", "%d" — changes, then what disappeared
	WatchSameFmt       string // "%s"
	WatchTooBigFmt     string // "%s"
	WatchStoppedFmt    string // "%d" — successful passes
	WatchHTTPFmt       string // "%d" — a failed pass's status code
	WatchRetryFmt      string // "%s", "%d" — the failure, seconds before the next pass
	WatchAuthFmt       string // "%s" — the failure; the watch stops

	// Comparison with the previous run (Ctrl+D).
	DiffOfferFmt      string // "%s", "%s" — the result (StatusResultFmt), time of the previous run
	DiffHTTPFmt       string // "%d" — status code
	DiffHTTPBeforeFmt string // "%d", "%d" — status code, previous one
	DiffChangesFmt    string // "%s", "%d", "%d" — the result, changes, then what disappeared
	DiffSameFmt       string // "%s", "%s" — the result, time of the previous run
	DiffNothing       string
	DiffFormats       string
	DiffWatching      string
	DiffTooBig        string

	// Status bar (statusbar.go)
	StatusClusterCaption string // caption in front of the URL when the cluster's product isn't known
	StatusIdle           string
	StatusRunning        string
	StatusResultFmt      string // "%d", "%s" — HTTP status, duration
	StatusRunningForFmt  string // "%d" — seconds since the request was sent
	ShortcutsHelpBar     string

	// App-level status/error messages (app.go)
	ErrLoadFailedFmt         string // "%s", "%s" — the file, why it couldn't be loaded
	ErrNoMatchFound          string
	ErrNoCompletion          string
	ErrSaveFailedFmt         string
	WarnHistoryNotWrittenFmt string // "%s" — why the history could not be written; appended to the first result shown
	InfoSavedFmt             string
	ErrExportFailedFmt       string
	InfoExportedFmt          string
	ErrNothingToCopy         string
	InfoCopied               string
	ErrNothingToExport       string // result.go's Export()
	ErrNoBodyToFormat        string // F4 (reformat JSON body, SPEC.md §7 backlog #1): nothing under the cursor to reformat
	InfoCurlCopied           string // F9 ("copy as cURL", SPEC.md §7 backlog #3)
	// appended to InfoCopied/InfoCurlCopied when the copy went through the
	// terminal (OSC 52), which can't confirm it
	InfoCopiedViaTerminal string
	// F4: the body can't be re-indented because of "#" lines in or before it
	ErrFormatCommentsInBody string
	// F12: "%s" the editor command, "%s" why it failed (could not start, or exited with an error)
	ErrExternalEditorFmt string
	// F12: "%s" why the edited file could not be read back
	ErrExternalEditorReadFmt string
	// Ctrl+C: "%s" — why the left panel wasn't saved; the next Ctrl+C quits anyway
	ErrExitSaveFailedFmt string
	// the reason given to ErrExitSaveFailedFmt when the saved requests couldn't be read at startup
	ErrSavedRequestsUnread string

	// Reference data (endpoints, recipes: built in, extended by the team's
	// and user's files — refdata package)
	WarnMoreProblemsFmt   string // "%s (+%d more)" — first problem found in those files, count of the others
	WarnCatColumnsBuiltIn string // _cat columns offered from the built-in table: the cluster couldn't be asked
	WarnNamesUnavailable  string // names for completion: the cluster didn't answer, refused or failed
	WarnNamesTruncatedFmt string // "%d" — more names than the list holds: type more to narrow
	InfoReloadedFmt       string // F7: "%d variable(s), %d recipe(s), %d endpoint(s)" reloaded

	// Recipe palette (F8, recipes.go)
	RecipeFilterLabel     string
	RecipesTitleFmt       string // "Recipes (%d)" — how many are listed
	RecipesHint           string // keys reminder shown in the palette's border
	RecipePreviewTitle    string
	RecipesNoMatch        string
	RecipeOwnMark         string // flags a recipe that comes from a team's or user's file
	InfoRecipeInsertedFmt string // "%s" — the recipe's title

	// Execution history (Ctrl+P, history.go)
	HistoryTitleFmt       string // "History (%d)" — how many executions are listed
	HistoryHint           string // keys reminder shown in the window's border
	HistoryTimeFormat     string // Go layout of an execution's date, local time
	HistoryEmpty          string
	HistoryNoMatch        string
	HistoryAddedFmt       string // "%s" — date of the execution; its request was added to the editor
	HistoryAddedNoBodyFmt string // same, when the body was not kept
	HistoryAlreadyFmt     string // "%s" — date of the execution; its request is already in the editor
	HistoryFailed         string // status of an execution that got no HTTP response
	HistoryWatchedFmt     string // "%d" — watch interval in seconds, after the path
	HistoryActualPathFmt  string // "%s" — the path as sent, when it differs from the typed one
	HistoryNoReplyWrite   string // comment: no reply to a request that may have changed something
	HistoryNoReplyRead    string // comment: no reply to a read
	HistoryBodySecret     string // comment: body not kept, it may hold a secret
	HistoryBodySize       string // comment: body not kept, too big
	WarnHistoryOff        string
	ErrHistoryLoadFmt     string // "%s" — why the history file couldn't be read

	// Reusable variables (${name}, SPEC.md §3.2)
	ErrUnknownVariablesFmt string // "unknown variable(s): %s"

	// Help popup content (F1): HelpHeaderFmt, HelpClusterFmt when the
	// cluster's product is known, then HelpContent
	HelpHeaderFmt  string // "%s" — TermDevTools' own version
	HelpClusterFmt string // "%s" — the cluster's product ("Elasticsearch 9.5.4")
	HelpContent    string

	// Startup errors shown before the UI is up (main.go)
	ErrConfigLoadFmt             string
	ErrExecDirFmt                string
	ErrFatalFmt                  string
	ErrCrashedFmt                string // "%v" — the recovered panic value
	InfoCrashReportFmt           string // "%s" — path to the written crash log
	ErrCrashReportWriteFailedFmt string // "%s" — the write error

	// Command line (main.go)
	UsageExportDefaults     string // description of the --export-defaults flag
	UsageVersion            string // description of the --version flag
	InfoExportedDefaultsFmt string // "%d", "%s" — number of files written, directory
	ErrExportDefaultsFmt    string // "%s" — why the export failed
	ErrExportIntoSourceFmt  string // "%s" — the directory, one that reference files are read from

	// Language switch (F3, app.go)
	LanguageName            string // this catalog's own language, in its own language ("Français"/"English")
	InfoLanguageSwitchedFmt string

	// Protected clusters (SPEC.md §5, protection.go): the names of the
	// protection levels, as the connection form offers them and the banner at
	// the top of the main screen shows them
	ProtectionNoneName     string
	ProtectionConfirmName  string
	ProtectionReadOnlyName string
	FieldProtection        string
	FieldLabel             string
	// "%s" — the value config.yaml holds, replaced by the read-only level
	WarnUnknownProtectionFmt string
	// What Ctrl+E does with a request that writes: confirmed first (the
	// cluster, then the method and path), refused, or given up on
	ConfirmWriteTitle   string
	ConfirmWriteFmt     string // "%s", "%s", "%s"
	ButtonSend          string
	InfoWriteCancelled  string
	ErrReadOnlyWriteFmt string // "%s", "%s" — the method and path not sent
	// What Esc does with the request in progress: abandoned, a read with
	// nothing more to say, a write with what can't be known ("%d" — seconds)
	InfoRequestAbandonedFmt string
	WarnWriteAbandonedFmt   string
	// on screen, when a cluster off screen gets the answer to its request
	// ("%s" — its URL)
	InfoAnsweredElsewhereFmt string
}

var fr = Strings{
	ConnectListTitle:           " TermDevTools — connexion ",
	NewConnectionLabel:         "+ Nouvelle connexion",
	NewConnectionSecondary:     "saisir une nouvelle connexion",
	QuitLabel:                  "Quitter",
	ConnectOpenMarker:          "connexion ouverte",
	WarnAlreadyOpen:            "déjà ouverte : reprise telle quelle, réglages du formulaire ignorés",
	NewConnectionFormTitle:     " Nouvelle connexion ",
	ConnectFormTitleFmt:        " Connexion à %s ",
	AuthFieldLabel:             "Authentification",
	AuthNone:                   "aucune",
	AuthBasic:                  "Basic Auth",
	AuthAPIKey:                 "API Key",
	AuthBearer:                 "jeton Bearer",
	AuthMTLS:                   "certificat client (mTLS)",
	FieldURL:                   "URL (https://host:port)",
	FieldURLReadOnly:           "URL",
	FieldUsername:              "Username",
	FieldPassword:              "Mot de passe",
	FieldAPIKeyID:              "API Key ID",
	FieldAPIKeySecret:          "Secret, ou clé encodée (sans ID)",
	FieldBearerToken:           "Jeton",
	FieldClientCert:            "Certificat client",
	FieldClientKey:             "Clé privée client",
	FieldKeyPassphrase:         "Passphrase de la clé (si chiffrée)",
	FieldCAFile:                "Fichier CA",
	FieldVerifyTLS:             "Vérifier le certificat serveur (TLS)",
	ButtonConnect:              "Se connecter",
	ButtonCancel:               "Annuler",
	ErrURLRequired:             "L'URL est obligatoire.",
	ErrURLCredentials:          "Pas d'identifiants dans l'URL (elle est enregistrée et affichée) : choisissez l'authentification Basic Auth.",
	ErrAPIKeyIDRequired:        "API Key ID manquant : renseignez-le, ou collez la clé sous sa forme encodée à la place du secret.",
	StatusConnecting:           "Connexion en cours...",
	ErrConnectFailedFmt:        "Échec de connexion : %s",
	ErrClusterHTTPFmt:          "Le cluster a répondu HTTP %d",
	WarnConnectedSaveFailedFmt: "Connecté, mais échec de sauvegarde de config.yaml : %s",
	WarnTargetOverrideFmt:      "config.yaml : distribution/version forcée ignorée (%s)",

	StatusConnectingViaProxyFmt: "Connexion en cours via le proxy %s (%s)...",
	InfoProxyFmt:                "via le proxy %s (%s)",
	HintProxyEnvFmt:             "Via le proxy %s (%s) — pour s'en passer : ajoutez le cluster à NO_PROXY, ou « proxy: none » à son entrée de config.yaml.",
	HintProxyConfigFmt:          "Via le proxy %s (« proxy: » de ce cluster dans config.yaml).",
	DisplayUserNoAuth:           "(aucune auth)",

	InfoSecretEnvFmt:          "Secret lu dans la variable %s.",
	InfoSecretFileFmt:         "Secret lu dans le fichier %s.",
	WarnSecretFileReadableFmt: "Secret lu dans le fichier %s, que d'autres utilisateurs peuvent lire : réservez-le à vous seul (chmod 600).",
	ErrSecretEnvFmt:           "Variable %s absente ou vide (« secret_env » de config.yaml) : saisissez le secret.",
	ErrSecretFileFmt:          "Fichier %s illisible (%v) : saisissez le secret.",
	ErrSecretFileRelativeFmt:  "« secret_file » doit être un chemin absolu ou commencer par ~/ : %s. Saisissez le secret.",
	ErrSecretFileSizeFmt:      "Fichier %s vide ou de plus de 64 Kio : saisissez le secret.",
	ErrSecretFileEncodingFmt:  "Fichier %s en UTF-16 ou binaire : enregistrez-le en UTF-8, ou saisissez le secret.",
	ErrSecretBothKeys:         "« secret_env » et « secret_file » sont tous deux dans l'entrée de config.yaml : n'en gardez qu'un. Saisissez le secret.",

	BrowseHint:                " (Entrée : parcourir)",
	CertPickerTitleFmt:        " Choisir un fichier — %s (Entrée: ouvrir, Retour: dossier parent, Echap: annuler) ",
	ErrNoCertDirConfiguredFmt: "aucun dossier configuré (%s dans config.yaml)",
	ErrNoCertFilesInDirFmt:    "aucun fichier dans %s",
	ErrCertDirNotFoundFmt:     "le dossier %s n'existe pas",

	EditorTitle:         " Requêtes ",
	ResultTitle:         " Résultat ",
	ResultWatchTitleFmt: " Résultat — suivi %d s — %s ",
	ResultDiffTitleFmt:  " Résultat — comparé à %s ",
	CompletionTitle:     " Compléter (Entrée, Echap pour annuler) ",
	HelpViewTitle:       " Aide (Echap pour fermer) ",
	SearchLabel:         "Rechercher : ",

	WatchLabel:         "Rejouer toutes les (secondes) : ",
	ErrWatchWriteFmt:   "suivi refusé : %s %s écrit sur le cluster",
	ErrWatchInterval:   "intervalle attendu : un nombre entier de 1 à 3600",
	WatchRunningForFmt: "requête en cours... %d s — Echap : arrêter le suivi",
	WatchFirstFmt:      "%s — Echap : arrêter le suivi",
	WatchChangesFmt:    "%s — changements : %d, disparus : %d — Echap : arrêter le suivi",
	WatchSameFmt:       "%s — aucun changement — Echap : arrêter le suivi",
	WatchTooBigFmt:     "%s — trop gros pour comparer — Echap : arrêter le suivi",
	WatchStoppedFmt:    "suivi arrêté après %d passage(s)",
	WatchHTTPFmt:       "HTTP %d",
	WatchRetryFmt:      "%s — nouvel essai dans %d s — Echap : arrêter le suivi",
	WatchAuthFmt:       "%s — suivi arrêté",

	DiffOfferFmt:      "%s — Ctrl+D : comparer à %s",
	DiffHTTPFmt:       "HTTP %d",
	DiffHTTPBeforeFmt: "HTTP %d, avant %d",
	DiffChangesFmt:    "%s — changements : %d, disparus : %d — Ctrl+D : réponse brute",
	DiffSameFmt:       "%s — aucun changement depuis %s — Ctrl+D : réponse brute",
	DiffNothing:       "rien à comparer : aucune exécution précédente de cette requête",
	DiffFormats:       "rien à comparer : une réponse en JSON, l'autre en texte",
	DiffWatching:      "comparaison indisponible pendant le suivi — Echap : arrêter le suivi",
	DiffTooBig:        "trop gros pour comparer (plus de 1 Mio)",

	StatusClusterCaption: "Cluster",
	StatusIdle:           "prêt",
	StatusRunning:        "requête en cours...",
	StatusResultFmt:      "HTTP %d en %s",
	StatusRunningForFmt:  "requête en cours... %d s — Echap pour abandonner",
	// Deliberate order: what is used all the time comes first, what the
	// status bar shows of it depending on the room its message leaves
	// (StatusBar.compose): entries are three spaces apart, and never cut.
	// "Ctrl(/Opt)" flags the shortcuts where Option also works, on macOS,
	// as an alternative to Ctrl (see HelpContent for why and its limits).
	ShortcutsHelpBar: "[aqua]F1[gray] aide   [aqua]Ctrl+E[gray] exécuter   [aqua]F8[gray] recettes   [aqua]Ctrl+C[gray] quitter   " +
		"[aqua]F3[gray] langue   [aqua]Tab/F10[gray] compléter   [aqua]Ctrl(/Opt)+←/→[gray] changer de panneau   " +
		"[aqua]F5/F6[gray] redimensionner   [aqua]Ctrl+F[gray] rechercher   [aqua]Ctrl+S[gray] sauvegarder/exporter   " +
		"[aqua]F2[gray] copier   [aqua]F4[gray] reformater le JSON   [aqua]F9[gray] copier en cURL   [aqua]F7[gray] recharger vos fichiers",

	ErrLoadFailedFmt:         "échec du chargement de %s : %s",
	ErrNoMatchFound:          "aucune occurrence trouvée",
	ErrNoCompletion:          "aucune complétion",
	ErrSaveFailedFmt:         "échec de sauvegarde : %s",
	WarnHistoryNotWrittenFmt: " — historique non écrit : %s",
	InfoSavedFmt:             "requêtes sauvegardées dans %s",
	ErrExportFailedFmt:       "échec d'export : %s",
	InfoExportedFmt:          "résultat exporté dans %s",
	ErrNothingToCopy:         "aucun résultat à copier",
	InfoCopied:               "résultat copié",
	ErrNothingToExport:       "aucun résultat à exporter",
	ErrNoBodyToFormat:        "aucun corps JSON à reformater",
	InfoCurlCopied:           "commande cURL copiée",
	InfoCopiedViaTerminal:    " (OSC 52 — nécessite un terminal compatible)",
	ErrFormatCommentsInBody:  "reformatage impossible : ligne # dans ou avant le corps JSON",
	ErrExternalEditorFmt:     "éditeur externe (%s) en échec : %s",
	ErrExternalEditorReadFmt: "relecture du fichier édité impossible : %s",
	ErrExitSaveFailedFmt:     "non sauvegardé, Ctrl+C pour quitter quand même : %s",
	ErrSavedRequestsUnread:   "requêtes existantes illisibles au démarrage (Ctrl+S pour les remplacer)",
	WarnMoreProblemsFmt:      "%s (+%d autre(s))",
	WarnCatColumnsBuiltIn:    "colonnes de la table intégrée (cluster muet)",
	WarnNamesUnavailable:     "noms indisponibles (cluster muet ou refus)",
	WarnNamesTruncatedFmt:    "%d premiers noms : précisez le début",
	InfoReloadedFmt:          "rechargé : %d variable(s), %d recette(s), %d endpoint(s)",
	RecipeFilterLabel:        "Filtrer : ",
	RecipesTitleFmt:          "Recettes (%d)",
	RecipesHint:              "Entrée: insérer, Echap: fermer",
	RecipePreviewTitle:       " Aperçu ",
	RecipesNoMatch:           "aucune recette ne correspond",
	RecipeOwnMark:            "(ajoutée)",
	InfoRecipeInsertedFmt:    "recette insérée : %s",
	HistoryTitleFmt:          "Historique (%d)",
	HistoryHint:              "Entrée: aller à la requête, Echap: fermer",
	HistoryTimeFormat:        "02/01 15:04:05",
	HistoryEmpty:             "aucune requête exécutée sur ce cluster pour l'instant",
	HistoryNoMatch:           "aucune exécution ne correspond",
	HistoryAddedFmt:          "requête du %s ajoutée à l'éditeur",
	HistoryAddedNoBodyFmt:    "requête du %s ajoutée à l'éditeur, sans son corps",
	HistoryAlreadyFmt:        "requête du %s : déjà dans l'éditeur",
	HistoryFailed:            "échec",
	HistoryWatchedFmt:        "(suivi %d s)",
	HistoryActualPathFmt:     "# envoyée : %s",
	HistoryNoReplyWrite:      "# sans réponse : le cluster a pu l'exécuter quand même",
	HistoryNoReplyRead:       "# sans réponse",
	HistoryBodySecret:        "# corps non gardé : il peut contenir un secret",
	HistoryBodySize:          "# corps non gardé : plus de 16 Kio",
	WarnHistoryOff:           "historique désactivé (history: false dans config.yaml)",
	ErrHistoryLoadFmt:        "historique illisible : %v",
	ErrUnknownVariablesFmt:   "variable(s) inconnue(s) : %s",

	HelpHeaderFmt:  "[aqua]TermDevTools %s[white] — client Elasticsearch et OpenSearch en mode terminal",
	HelpClusterFmt: "Cluster : [green]%s[white]",
	HelpContent: `[green]Panneau gauche[white] : requêtes "MÉTHODE endpoint" + JSON optionnel
sur les lignes suivantes. Lignes [gray]#[white] = commentaires.

[green]Panneau droit[white] : résultat de la dernière requête — JSON coloré,
ou texte brut (ex. réponses _cat/*).

[green]Raccourcis clavier[white]
[gray]PuTTY est connu pour mal gérer certains raccourcis : fortement
déconseillé. Aucun souci sous macOS/Windows 10+ natifs. En cas de
doute, préférez Ctrl+E, Alt+←/→, F5/F6 et Tab/F10.[white]

  [aqua]Ctrl+E[white]           Exécuter la requête sous le curseur
                     (aussi : Ctrl+Entrée, Option/Alt+Entrée sur macOS — non garanti partout)
  [aqua]Ctrl+R[white]           Suivre la requête sous le curseur : la rejouer toutes les
                     N secondes et surligner ce qui change (lectures seules).
                     Ctrl+R ou Echap arrête
  [aqua]Ctrl+D[white]           Comparer le résultat à l'exécution précédente de la même
                     requête (surlignage) ; Ctrl+D revient à la réponse brute.
                     Dans l'éditeur, Suppr efface vers l'avant
  [aqua]Echap[white]            Abandonner la requête en cours
  [aqua]F8[white]               Catalogue de recettes : requêtes prêtes à l'emploi,
                     choisies selon la version du cluster (taper pour filtrer)
  [aqua]Ctrl+P[white]           Historique : les requêtes déjà exécutées sur ce cluster
                     (taper pour filtrer, Entrée : aller à la requête)
  [aqua]Tab/F10[white]          Compléter en cours de frappe : endpoint, nom d'index, d'alias ou
                     de data stream, colonne _cat
                     (aussi : Ctrl+Espace)
  [aqua]Ctrl+←/→[white]         Changer de panneau
                     (aussi : Alt+←/→, Option+←/→ sur macOS)
  [aqua]F5/F6[white]            Redimensionner le split gauche/droite
                     (aussi : Ctrl+Maj+←/→, Option/Alt+Maj+←/→ sur macOS — non garanti partout)
  [aqua]Ctrl+F[white]           Rechercher dans le panneau actif
  [aqua]Ctrl+S[white]           Sauvegarder (gauche) / exporter (droite)
  [aqua]Ctrl+U[white]           Supprimer la ligne sous le curseur (Ctrl+Z annule, Ctrl+Y rétablit)
  [aqua]F12[white]              Modifier les requêtes dans votre propre éditeur ($VISUAL, $EDITOR)
  [aqua]F4[white]               Reformater (indenter) le JSON de la requête sous le curseur
  [aqua]F9[white]               Copier la requête sous le curseur en commande cURL (secrets non inclus)
  [aqua]F7[white]               Recharger vos fichiers édités à la main : variables ${nom},
                     recettes, endpoints
  [aqua]F2[white]               Copier le résultat (panneau droit) dans le presse-papier
  [aqua]F1[white]               Afficher cette aide
  [aqua]F3[white]               Changer la langue de l'interface (fr/en)
  [aqua]Ctrl+O[white]           Ouvrir un autre cluster, revenir à un cluster ouvert
                     (chacun garde ses requêtes et sa requête en cours)
  [aqua]Ctrl+C[white]           Quitter (sauvegarde chaque panneau gauche)

[green]Fichiers[white]
[gray]Rien n'est requis à côté du binaire : recettes et endpoints y sont
intégrés. Ces fichiers, tous facultatifs, s'y ajoutent.[white]

  [aqua]~/.config/termdevtools/[white]  (personnel)
    config.yaml      clusters connus
    queries_*.txt    sauvegarde par cluster (Ctrl+S)
    variables_*.txt  variables ${nom} par cluster
    history_*.jsonl  requêtes exécutées, par cluster (Ctrl+P)
    recipes/*.txt    vos recettes
    endpoints.txt    vos endpoints pour la complétion
    exports/         résultats exportés (Ctrl+S)
  [aqua]<dossier du binaire>/[white]  (équipe, partagé)
    recipes/*.txt, endpoints.txt   ceux de l'équipe
    cheatsheet.txt   contenu initial de l'éditeur

[gray]Echap pour fermer cette aide.[white]`,

	ErrConfigLoadFmt:             "Erreur de chargement de config.yaml : %s",
	ErrExecDirFmt:                "Impossible de déterminer le dossier de l'exécutable : %s",
	ErrFatalFmt:                  "Erreur fatale : %s",
	ErrCrashedFmt:                "TermDevTools a planté : %v",
	InfoCrashReportFmt:           "Rapport complet écrit dans : %s",
	ErrCrashReportWriteFailedFmt: "Impossible d'écrire le rapport de plantage : %s",

	UsageExportDefaults:     "écrit dans ce `dossier` les recettes et endpoints intégrés au binaire (à lire, ou comme exemples), puis quitte",
	UsageVersion:            "affiche la version, puis quitte",
	InfoExportedDefaultsFmt: "%d fichier(s) écrit(s) dans %s",
	ErrExportDefaultsFmt:    "Export impossible : %s",
	ErrExportIntoSourceFmt:  "Export refusé : %s est un dossier où TermDevTools lit vos recettes et endpoints. Les fichiers exportés y seraient relus comme les vôtres et masqueraient ceux des versions suivantes. Choisissez un autre dossier.",

	LanguageName:            "Français",
	InfoLanguageSwitchedFmt: "Langue : %s",

	ProtectionNoneName:       "aucune",
	ProtectionConfirmName:    "confirmation des écritures",
	ProtectionReadOnlyName:   "lecture seule",
	FieldProtection:          "Protection",
	FieldLabel:               "Libellé (bandeau)",
	WarnUnknownProtectionFmt: "protection « %s » inconnue dans config.yaml : lecture seule retenue, enregistrée à la connexion",
	ConfirmWriteTitle:        " Écriture sur un cluster protégé ",
	ConfirmWriteFmt:          "Cette requête écrit sur %s :\n\n%s %s\n\nL'envoyer ?",
	ButtonSend:               "Envoyer",
	InfoWriteCancelled:       "envoi annulé : rien n'a été envoyé",
	ErrReadOnlyWriteFmt:      "lecture seule : écriture non envoyée (%s %s) — pour l'autoriser, reconnectez-vous en protection « confirmation des écritures »",
	InfoRequestAbandonedFmt:  "requête abandonnée après %d s",
	WarnWriteAbandonedFmt:    "écriture abandonnée après %d s : le cluster a pu l'exécuter quand même",
	InfoAnsweredElsewhereFmt: "réponse reçue sur %s — Ctrl+O pour y revenir",
}

var en = Strings{
	ConnectListTitle:           " TermDevTools — connect ",
	NewConnectionLabel:         "+ New connection",
	NewConnectionSecondary:     "enter a new connection",
	QuitLabel:                  "Quit",
	ConnectOpenMarker:          "open connection",
	WarnAlreadyOpen:            "already open: taken back as it was, the form's settings ignored",
	NewConnectionFormTitle:     " New connection ",
	ConnectFormTitleFmt:        " Connecting to %s ",
	AuthFieldLabel:             "Authentication",
	AuthNone:                   "none",
	AuthBasic:                  "Basic Auth",
	AuthAPIKey:                 "API Key",
	AuthBearer:                 "Bearer token",
	AuthMTLS:                   "client certificate (mTLS)",
	FieldURL:                   "URL (https://host:port)",
	FieldURLReadOnly:           "URL",
	FieldUsername:              "Username",
	FieldPassword:              "Password",
	FieldAPIKeyID:              "API Key ID",
	FieldAPIKeySecret:          "Secret, or encoded key (no ID)",
	FieldBearerToken:           "Token",
	FieldClientCert:            "Client certificate",
	FieldClientKey:             "Client private key",
	FieldKeyPassphrase:         "Key passphrase (if encrypted)",
	FieldCAFile:                "CA file",
	FieldVerifyTLS:             "Verify server certificate (TLS)",
	ButtonConnect:              "Connect",
	ButtonCancel:               "Cancel",
	ErrURLRequired:             "The URL is required.",
	ErrURLCredentials:          "No credentials in the URL (it is saved and displayed): choose the Basic Auth authentication instead.",
	ErrAPIKeyIDRequired:        "API Key ID missing: fill it in, or paste the key in its encoded form in place of the secret.",
	StatusConnecting:           "Connecting...",
	ErrConnectFailedFmt:        "Connection failed: %s",
	ErrClusterHTTPFmt:          "The cluster responded HTTP %d",
	WarnConnectedSaveFailedFmt: "Connected, but failed to save config.yaml: %s",
	WarnTargetOverrideFmt:      "config.yaml: forced distribution/version ignored (%s)",

	StatusConnectingViaProxyFmt: "Connecting through proxy %s (%s)...",
	InfoProxyFmt:                "through proxy %s (%s)",
	HintProxyEnvFmt:             "Through proxy %s (%s) — to do without it: add the cluster to NO_PROXY, or \"proxy: none\" to its entry in config.yaml.",
	HintProxyConfigFmt:          "Through proxy %s (this cluster's \"proxy:\" in config.yaml).",
	DisplayUserNoAuth:           "(no auth)",

	InfoSecretEnvFmt:          "Secret read from the %s variable.",
	InfoSecretFileFmt:         "Secret read from file %s.",
	WarnSecretFileReadableFmt: "Secret read from file %s, which other users can read: keep it to yourself (chmod 600).",
	ErrSecretEnvFmt:           "Variable %s is not set or empty (\"secret_env\" in config.yaml): type the secret.",
	ErrSecretFileFmt:          "Cannot read file %s (%v): type the secret.",
	ErrSecretFileRelativeFmt:  "\"secret_file\" must be an absolute path or start with ~/: %s. Type the secret.",
	ErrSecretFileSizeFmt:      "File %s is empty or larger than 64 KiB: type the secret.",
	ErrSecretFileEncodingFmt:  "File %s is UTF-16 or binary: save it as UTF-8, or type the secret.",
	ErrSecretBothKeys:         "Both \"secret_env\" and \"secret_file\" are in the config.yaml entry: keep only one. Type the secret.",

	BrowseHint:                " (Enter: browse)",
	CertPickerTitleFmt:        " Choose a file — %s (Enter: open, Backspace: parent dir, Esc: cancel) ",
	ErrNoCertDirConfiguredFmt: "no directory configured (%s in config.yaml)",
	ErrNoCertFilesInDirFmt:    "no files in %s",
	ErrCertDirNotFoundFmt:     "the %s directory doesn't exist",

	EditorTitle:         " Requests ",
	ResultTitle:         " Result ",
	ResultWatchTitleFmt: " Result — watch %d s — %s ",
	ResultDiffTitleFmt:  " Result — compared with %s ",
	CompletionTitle:     " Complete (Enter, Esc to cancel) ",
	HelpViewTitle:       " Help (Esc to close) ",
	SearchLabel:         "Search: ",

	WatchLabel:         "Replay every (seconds): ",
	ErrWatchWriteFmt:   "watch refused: %s %s writes to the cluster",
	ErrWatchInterval:   "interval expected: a whole number from 1 to 3600",
	WatchRunningForFmt: "request in progress... %d s — Esc: stop watching",
	WatchFirstFmt:      "%s — Esc: stop watching",
	WatchChangesFmt:    "%s — changes: %d, gone: %d — Esc: stop watching",
	WatchSameFmt:       "%s — no change — Esc: stop watching",
	WatchTooBigFmt:     "%s — too big to compare — Esc: stop watching",
	WatchStoppedFmt:    "watch stopped after %d run(s)",
	WatchHTTPFmt:       "HTTP %d",
	WatchRetryFmt:      "%s — retrying in %d s — Esc: stop watching",
	WatchAuthFmt:       "%s — watch stopped",

	DiffOfferFmt:      "%s — Ctrl+D: compare with %s",
	DiffHTTPFmt:       "HTTP %d",
	DiffHTTPBeforeFmt: "HTTP %d, was %d",
	DiffChangesFmt:    "%s — changes: %d, gone: %d — Ctrl+D: raw response",
	DiffSameFmt:       "%s — no change since %s — Ctrl+D: raw response",
	DiffNothing:       "nothing to compare: no previous run of this request",
	DiffFormats:       "nothing to compare: one response is JSON, the other text",
	DiffWatching:      "comparison unavailable while watching — Esc: stop watching",
	DiffTooBig:        "too big to compare (over 1 MiB)",

	StatusClusterCaption: "Cluster",
	StatusIdle:           "ready",
	StatusRunning:        "request in progress...",
	StatusResultFmt:      "HTTP %d in %s",
	StatusRunningForFmt:  "request in progress... %d s — Esc to abandon",
	// Deliberate order: what is used all the time comes first, what the
	// status bar shows of it depending on the room its message leaves
	// (StatusBar.compose): entries are three spaces apart, and never cut.
	// "Ctrl(/Opt)" flags the shortcuts where Option also works, on macOS,
	// as an alternative to Ctrl (see HelpContent for why and its limits).
	ShortcutsHelpBar: "[aqua]F1[gray] help   [aqua]Ctrl+E[gray] execute   [aqua]F8[gray] recipes   [aqua]Ctrl+C[gray] quit   " +
		"[aqua]F3[gray] language   [aqua]Tab/F10[gray] complete   [aqua]Ctrl(/Opt)+←/→[gray] switch panel   " +
		"[aqua]F5/F6[gray] resize   [aqua]Ctrl+F[gray] search   [aqua]Ctrl+S[gray] save/export   " +
		"[aqua]F2[gray] copy   [aqua]F4[gray] reformat JSON   [aqua]F9[gray] copy as cURL   [aqua]F7[gray] reload your files",

	ErrLoadFailedFmt:         "failed to load %s: %s",
	ErrNoMatchFound:          "no match found",
	ErrNoCompletion:          "no completion",
	ErrSaveFailedFmt:         "save failed: %s",
	WarnHistoryNotWrittenFmt: " — history not written: %s",
	InfoSavedFmt:             "requests saved to %s",
	ErrExportFailedFmt:       "export failed: %s",
	InfoExportedFmt:          "result exported to %s",
	ErrNothingToCopy:         "nothing to copy",
	InfoCopied:               "result copied",
	ErrNothingToExport:       "nothing to export",
	ErrNoBodyToFormat:        "no JSON body to reformat",
	InfoCurlCopied:           "cURL command copied",
	InfoCopiedViaTerminal:    " (OSC 52 — requires a compatible terminal)",
	ErrFormatCommentsInBody:  "cannot reformat: # line inside or before the JSON body",
	ErrExternalEditorFmt:     "external editor (%s) failed: %s",
	ErrExternalEditorReadFmt: "cannot read back the edited file: %s",
	ErrExitSaveFailedFmt:     "not saved, Ctrl+C again to quit anyway: %s",
	ErrSavedRequestsUnread:   "saved requests could not be read at startup (Ctrl+S to replace them)",
	WarnMoreProblemsFmt:      "%s (+%d more)",
	WarnCatColumnsBuiltIn:    "built-in column list (no answer from cluster)",
	WarnNamesUnavailable:     "names unavailable (no answer or refused)",
	WarnNamesTruncatedFmt:    "first %d names: type more to narrow",
	InfoReloadedFmt:          "reloaded: %d variable(s), %d recipe(s), %d endpoint(s)",
	RecipeFilterLabel:        "Filter: ",
	RecipesTitleFmt:          "Recipes (%d)",
	RecipesHint:              "Enter: insert, Esc: close",
	RecipePreviewTitle:       " Preview ",
	RecipesNoMatch:           "no recipe matches",
	RecipeOwnMark:            "(added)",
	InfoRecipeInsertedFmt:    "recipe inserted: %s",
	HistoryTitleFmt:          "History (%d)",
	HistoryHint:              "Enter: go to the request, Esc: close",
	HistoryTimeFormat:        "01-02 15:04:05",
	HistoryEmpty:             "no request run on this cluster yet",
	HistoryNoMatch:           "no execution matches",
	HistoryAddedFmt:          "request of %s added to the editor",
	HistoryAddedNoBodyFmt:    "request of %s added to the editor, without its body",
	HistoryAlreadyFmt:        "request of %s: already in the editor",
	HistoryFailed:            "failed",
	HistoryWatchedFmt:        "(watched %d s)",
	HistoryActualPathFmt:     "# sent: %s",
	HistoryNoReplyWrite:      "# no reply: the cluster may have run it anyway",
	HistoryNoReplyRead:       "# no reply",
	HistoryBodySecret:        "# body not kept: it may hold a secret",
	HistoryBodySize:          "# body not kept: over 16 KiB",
	WarnHistoryOff:           "history is off (history: false in config.yaml)",
	ErrHistoryLoadFmt:        "history unreadable: %v",
	ErrUnknownVariablesFmt:   "unknown variable(s): %s",

	HelpHeaderFmt:  "[aqua]TermDevTools %s[white] — terminal-mode Elasticsearch and OpenSearch client",
	HelpClusterFmt: "Cluster: [green]%s[white]",
	HelpContent: `[green]Left panel[white]: "METHOD endpoint" requests + optional JSON
on the following lines. Lines starting with [gray]#[white] = comments.

[green]Right panel[white]: result of the last request — colorized JSON,
or plain text (e.g. _cat/* responses).

[green]Keyboard shortcuts[white]
[gray]PuTTY is known to mishandle some shortcuts: strongly discouraged.
No issues on native macOS/Windows 10+ terminals. When in doubt, prefer
Ctrl+E, Alt+←/→, F5/F6, and Tab/F10.[white]

  [aqua]Ctrl+E[white]           Execute the request under the cursor
                     (also: Ctrl+Enter, Option/Alt+Enter on macOS — not guaranteed everywhere)
  [aqua]Ctrl+R[white]           Watch the request under the cursor: run it again every
                     N seconds and highlight what changes (reads only).
                     Ctrl+R or Esc stops
  [aqua]Ctrl+D[white]           Compare the result with the previous run of the same request
                     (highlighting); Ctrl+D again goes back to the raw answer.
                     In the editor, Delete erases forward
  [aqua]Esc[white]              Abandon the request in progress
  [aqua]F8[white]               Recipe catalog: ready-made requests, selected for the
                     cluster's version (type to filter)
  [aqua]Ctrl+P[white]           History: the requests already run on this cluster
                     (type to filter, Enter: go to the request)
  [aqua]Tab/F10[white]          Complete while typing: an endpoint, an index, alias or data
                     stream name, a _cat column
                     (also: Ctrl+Space)
  [aqua]Ctrl+←/→[white]         Switch panel
                     (also: Alt+←/→, Option+←/→ on macOS)
  [aqua]F5/F6[white]            Resize the left/right split
                     (also: Ctrl+Shift+←/→, Option/Alt+Shift+←/→ on macOS — not guaranteed everywhere)
  [aqua]Ctrl+F[white]           Search in the active panel
  [aqua]Ctrl+S[white]           Save (left) / export (right)
  [aqua]Ctrl+U[white]           Delete the line under the cursor (Ctrl+Z undoes, Ctrl+Y redoes)
  [aqua]F12[white]              Edit the requests in your own editor ($VISUAL, $EDITOR)
  [aqua]F4[white]               Reformat (indent) the JSON body of the request under the cursor
  [aqua]F9[white]               Copy the request under the cursor as a cURL command (secrets not included)
  [aqua]F7[white]               Reload your hand-edited files: ${name} variables, recipes,
                     endpoints
  [aqua]F2[white]               Copy the result (right panel) to the clipboard
  [aqua]F1[white]               Show this help
  [aqua]F3[white]               Switch the interface language (fr/en)
  [aqua]Ctrl+O[white]           Open another cluster, go back to an open one
                     (each keeps its requests and its running request)
  [aqua]Ctrl+C[white]           Quit (auto-saves every left panel)

[green]Files[white]
[gray]Nothing is required next to the binary: recipes and endpoints are
built in. These files, all optional, add to them.[white]

  [aqua]~/.config/termdevtools/[white]  (personal)
    config.yaml      known clusters
    queries_*.txt    per-cluster save (Ctrl+S)
    variables_*.txt  ${name} variables, per cluster
    history_*.jsonl  requests run, per cluster (Ctrl+P)
    recipes/*.txt    your recipes
    endpoints.txt    your endpoints for completion
    exports/         exported results (Ctrl+S)
  [aqua]<binary's directory>/[white]  (team, shared)
    recipes/*.txt, endpoints.txt   the team's
    cheatsheet.txt   editor's initial content

[gray]Esc to close this help.[white]`,

	ErrConfigLoadFmt:             "Error loading config.yaml: %s",
	ErrExecDirFmt:                "Could not determine the executable's directory: %s",
	ErrFatalFmt:                  "Fatal error: %s",
	ErrCrashedFmt:                "TermDevTools crashed: %v",
	InfoCrashReportFmt:           "Full report written to: %s",
	ErrCrashReportWriteFailedFmt: "Could not write crash report: %s",

	UsageExportDefaults:     "write the recipes and endpoints built into the binary to this `directory` (to read them, or as examples), then exit",
	UsageVersion:            "print the version, then exit",
	InfoExportedDefaultsFmt: "%d file(s) written to %s",
	ErrExportDefaultsFmt:    "Export failed: %s",
	ErrExportIntoSourceFmt:  "Export refused: %s is a directory TermDevTools reads your recipes and endpoints from. The exported files would be read back as your own and hide those of later versions. Choose another directory.",

	LanguageName:            "English",
	InfoLanguageSwitchedFmt: "Language: %s",

	ProtectionNoneName:       "none",
	ProtectionConfirmName:    "writes need confirmation",
	ProtectionReadOnlyName:   "read-only",
	FieldProtection:          "Protection",
	FieldLabel:               "Label (banner)",
	WarnUnknownProtectionFmt: "unknown protection \"%s\" in config.yaml: read-only applied, saved on connecting",
	ConfirmWriteTitle:        " Write to a protected cluster ",
	ConfirmWriteFmt:          "This request writes to %s:\n\n%s %s\n\nSend it?",
	ButtonSend:               "Send",
	InfoWriteCancelled:       "cancelled: nothing was sent",
	ErrReadOnlyWriteFmt:      "read-only: write not sent (%s %s) — to allow it, connect again with the \"writes need confirmation\" protection",
	InfoRequestAbandonedFmt:  "request abandoned after %d s",
	WarnWriteAbandonedFmt:    "write abandoned after %d s: the cluster may have carried it out anyway",
	InfoAnsweredElsewhereFmt: "answer received on %s — Ctrl+O to go back to it",
}

// Normalize maps lang ("fr"/"en", case-insensitive, possibly padded with
// whitespace) to exactly FR or EN, defaulting to EN for anything else
// (empty, unrecognized): English is the interface's default language, like
// the rest of what the project publishes.
func Normalize(lang string) string {
	if strings.ToLower(strings.TrimSpace(lang)) == FR {
		return FR
	}
	return EN
}

// For returns the message catalog for lang (see Normalize).
func For(lang string) *Strings {
	if Normalize(lang) == FR {
		return &fr
	}
	return &en
}
