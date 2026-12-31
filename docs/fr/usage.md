# Utilisation

## Synopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Si aucun filtre n’est donné et que l’entrée standard n’est pas un terminal, `tq` utilise `.`.

## JSON, le format par défaut

`tq` lit un flux de valeurs JSON, comme `jq` :

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

L’analyse JSON utilise l’analyseur jq, y compris les extensions jq telles que `NaN` et `Infinity` (les deux deviennent `null` après conversion en nombres IEEE, comme jq).

L’entrée JSON peut aussi contenir des commentaires JSONC (`//` et `/* */`). Les chaînes comme `"http://example.com"` restent inchangées. Lorsque la sortie JSON conserve le document d’origine, ces commentaires sont préservés :

```bash
printf '// keep\n{"port":8080}\n' | tq '.port = 9090'
```

## TOML, YAML et CSV

Lorsqu’un nom de fichier se termine par `.toml`, `.yaml`, `.yml` ou `.csv`, `tq` sélectionne ce format automatiquement :

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Pour l’entrée standard, indiquez le format explicitement :

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Ou utilisez `--input-format json|toml|yaml|csv|auto`.

### Règles CSV

- Par défaut, la première ligne est traitée comme un en-tête. Chaque ligne suivante devient un objet.
- `--csv-no-header` lit le CSV comme un tableau de tableaux.
- Les champs CSV sont des chaînes. Convertissez-les dans le filtre, par exemple avec `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### Valeurs YAML et TOML

- Les documents YAML sont convertis vers le modèle de données jq. Plusieurs documents YAML deviennent plusieurs entrées jq.
- Les tables TOML deviennent des objets. Les dates-heures TOML deviennent des chaînes RFC 3339.
- Lorsque la sortie reste dans le même format TOML ou YAML, `tq` réécrit le document d’origine et conserve les commentaires.

## Formats de sortie

La sortie par défaut est du JSON indenté, sauf si `-c` est défini.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- La sortie TOML exige que chaque résultat soit un objet.
- La sortie CSV exige que chaque résultat soit un tableau. Les tableaux d’objets écrivent une ligne d’en-tête sauf si `--csv-no-header` est défini.
- Une sortie TOML et YAML de même format conserve les commentaires du document d’entrée.
- Les commentaires JSONC sont conservés lorsque JSON est réécrit en JSON. `-c` écrit toujours du JSON compact sans commentaires.

## Modification sur place

```bash
tq -i '.port = 9090' config.toml
tq --in-place '.nested.host = "example"' config.yaml
tq -i '.port = 9090' config.json
```

`-i` / `--in-place` écrit chaque fichier via un fichier temporaire puis remplace l’original. Si le filtre échoue, le fichier d’origine reste inchangé. Avec `-i`, le format de sortie par défaut suit le format du fichier, de sorte qu’un fichier `.json` reste JSON et qu’un fichier `.toml` reste TOML.

## Filtres

Le filtre est un programme jq. Motifs courants :

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Mettez le filtre entre guillemets afin que l’interpréteur n’étende pas `|`, `*` ou les espaces.

## Fichiers et entrée standard

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Si aucun fichier n’est donné, `tq` lit l’entrée standard.

## Texte brut

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Code de sortie

| Code | Signification |
|------|---------|
| 0 | Succès |
| 1 | `-e` et la dernière sortie était `false` ou `null` |
| 2 | Erreur d’utilisation ou système |
| 3 | Erreur de compilation du filtre |
| 4 | `-e` et aucune sortie n’a été produite |
| 5 | Erreur d’analyse ou d’exécution |

`halt` et `halt_error` utilisent les mêmes codes que jq.
