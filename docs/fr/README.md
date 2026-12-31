# Documentation de tq

`tq` est un processeur en ligne de commande dans l’esprit de [`jq`](https://jqlang.org/). Il applique un filtre **jq 1.8.1** à une entrée structurée et écrit le résultat sur la sortie standard.

Contrairement à `jq`, `tq` peut lire **JSON, TOML, YAML et CSV**. Le langage de filtres, les options et les codes de sortie suivent jq 1.8.1. Le moteur est la vraie bibliothèque `libjq`, donc les modules, `inputs`, `halt_error`, `--stream` et les autres fonctions de jq se comportent comme dans `jq`.

## Sommaire

1. [Installation](installation.md)
2. [Utilisation](usage.md)
3. [Référence de la ligne de commande](cli.md)
4. [Développement, tests et publications](development.md)

## Ce que fait tq

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- L’entrée par défaut est JSON, comme pour `jq`.
- Les fichiers se terminant par `.toml`, `.yaml`, `.yml` ou `.csv` sont détectés automatiquement.
- La sortie par défaut est JSON. Les sorties YAML, TOML et CSV sont disponibles via des options.
- L’entrée JSON accepte les commentaires JSONC (`//` et `/* */`). Une sortie JSONC/TOML/YAML de même format conserve les commentaires. `-i` modifie les fichiers sur place.
- Le langage de filtres est jq. Voir le [manuel jq](https://jqlang.org/manual/) pour le langage lui-même.

## Exemples rapides

```bash
echo '[3, 1, 4, 1, 5]' | tq -c 'map(select(. > 2))'
# [3,4,5]

tq -c '.name' config.toml
tq -c '.database.host' values.yaml
tq -c 'map(.price | tonumber) | add' prices.csv

tq --yaml-input --yaml-output '.items[]' < data.yaml
tq --toml-input '.database.host' config.toml
tq --csv-input -c 'map(.price | tonumber) | add' prices.csv
```

## Faits du projet

| Élément | Valeur |
|------|--------|
| Langage | Go 1.27+ with CGO |
| Moteur jq | libjq 1.8.1 |
| Formats d’entrée | JSON, TOML, YAML, CSV |
| Formats de sortie | JSON (par défaut), TOML, YAML, CSV |
| Licence | MIT |
| Dépôt | https://github.com/raidkon-world/tq |

## Autres langues

Voir l’[index de la documentation](../README.md) pour toutes les traductions.
