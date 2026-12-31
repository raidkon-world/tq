# Référence de la ligne de commande

`tq --help` affiche la liste complète des options. Les options correspondent à jq 1.8.1, plus les options de format.

## Options compatibles jq

| Option | Description |
|--------|-------------|
| `-n`, `--null-input` | Utiliser `null` comme unique valeur d’entrée. |
| `-R`, `--raw-input` | Lire chaque ligne d’entrée comme une chaîne. |
| `-s`, `--slurp` | Lire toutes les entrées dans un seul tableau. |
| `-c`, `--compact-output` | JSON compact au lieu de JSON indenté. |
| `-r`, `--raw-output` | Écrire les chaînes sans guillemets. |
| `--raw-output0` | Comme `-r`, et terminer chaque valeur par NUL. |
| `-j`, `--join-output` | Comme `-r`, sans saut de ligne après chaque valeur. |
| `-a`, `--ascii-output` | Échapper les caractères non ASCII. |
| `-S`, `--sort-keys` | Trier les clés d’objets en sortie. |
| `-C`, `--color-output` | Colorer le JSON même hors terminal. |
| `-M`, `--monochrome-output` | Désactiver la couleur. |
| `--tab` | Indenter avec des tabulations. |
| `--indent n` | Indenter avec `n` espaces (`-1` signifie tabulations, maximum `7`). |
| `--unbuffered` | Vider le tampon après chaque valeur de sortie. |
| `--stream` | Analyser l’entrée en flux. |
| `--stream-errors` | Comme `--stream`, et signaler les erreurs d’analyse sous forme de tableaux. |
| `--seq` | Utiliser `application/json-seq` (JSON séparé par RS). |
| `-f`, `--from-file` | Lire le filtre depuis un fichier. |
| `-L`, `--library-path dir` | Chercher les modules dans le répertoire `dir`. |
| `--arg name value` | Lier `$name` à une chaîne. |
| `--argjson name value` | Lier `$name` à une valeur JSON. |
| `--slurpfile name file` | Lier `$name` à un tableau de valeurs JSON provenant de `file`. |
| `--rawfile name file` | Lier `$name` au contenu brut de `file`. |
| `--args` | Les arguments restants deviennent des chaînes `$ARGS.positional`. |
| `--jsonargs` | Les arguments restants deviennent des valeurs JSON `$ARGS.positional`. |
| `-e`, `--exit-status` | Définir le code de sortie à partir de la dernière valeur de sortie. |
| `-b`, `--binary` | Accepté pour la compatibilité jq. |
| `-V`, `--version` | Afficher la version. |
| `--build-configuration` | Afficher les informations de compilation. |
| `-h`, `--help` | Afficher l’aide. |
| `--` | Arrêter l’analyse des options. |
| `--run-tests [file]` | Exécuter le format de suite de tests jq. |

Les arguments nommés sont aussi disponibles via `$ARGS.named`. Les arguments positionnels sont `$ARGS.positional`.

## Options de format de tq

| Option | Description |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` ou `auto` (par défaut). |
| `--output-format f` | `json` (par défaut), `toml`, `yaml` ou `csv`. |
| `--toml-input` | Identique à `--input-format toml`. |
| `--yaml-input` | Identique à `--input-format yaml`. |
| `--csv-input` | Identique à `--input-format csv`. |
| `--toml-output` | Identique à `--output-format toml`. |
| `--yaml-output` | Identique à `--output-format yaml`. |
| `--csv-output` | Identique à `--output-format csv`. |
| `--csv-no-header` | Traiter le CSV comme des tableaux plutôt que des objets. |
| `-i`, `--in-place` | Réécrit les fichiers d’entrée. Une sortie JSONC/TOML/YAML de même format conserve les commentaires. |

## Environnement

| Variable | Signification |
|----------|---------|
| `JQ_COLORS` | Schéma de couleurs utilisé par libjq, même format que jq. |
| `NO_COLOR` | Si définie et non vide, désactive la couleur sauf si `-C` est donné. |

## Version

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
