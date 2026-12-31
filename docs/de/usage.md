# Verwendung

## Synopsis

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

Wenn kein Filter angegeben ist und die Standardeingabe kein Terminal ist, verwendet `tq` `.`.

## JSON, das Standardformat

`tq` liest einen Strom von JSON-Werten, genau wie `jq`:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

Die JSON-Analyse verwendet den jq-Parser, einschließlich jq-Erweiterungen wie `NaN` und `Infinity` (beide werden nach der Umwandlung in IEEE-Zahlen zu `null`, wie bei jq).

## TOML, YAML und CSV

Wenn ein Dateiname auf `.toml`, `.yaml`, `.yml` oder `.csv` endet, wählt `tq` dieses Format automatisch:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

Für die Standardeingabe setzen Sie das Format ausdrücklich:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

Oder verwenden Sie `--input-format json|toml|yaml|csv|auto`.

### CSV-Regeln

- Standardmäßig gilt die erste Zeile als Kopfzeile. Jede folgende Zeile wird zu einem Objekt.
- `--csv-no-header` liest CSV als Array von Arrays.
- CSV-Felder sind Zeichenketten. Wandeln Sie sie im Filter um, zum Beispiel mit `tonumber`.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML- und TOML-Werte

- YAML-Dokumente werden in das jq-Datenmodell umgewandelt. Mehrere YAML-Dokumente werden zu mehreren jq-Eingaben.
- TOML-Tabellen werden zu Objekten. TOML-Datumswerte werden zu RFC-3339-Zeichenketten.
- Die Reihenfolge der Objektschlüssel aus TOML/YAML ist nach der Umwandlung nicht garantiert.

## Ausgabeformate

Die Standardausgabe ist formatiertes JSON, sofern `-c` nicht gesetzt ist.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML-Ausgabe erfordert, dass jedes Ergebnis ein Objekt ist.
- CSV-Ausgabe erfordert, dass jedes Ergebnis ein Array ist. Arrays von Objekten schreiben eine Kopfzeile, sofern `--csv-no-header` nicht gesetzt ist.

## Filter

Der Filter ist ein jq-Programm. Übliche Muster:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

Setzen Sie den Filter in Anführungszeichen, damit die Shell `|`, `*` oder Leerzeichen nicht expandiert.

## Dateien und Standardeingabe

```bash
tq -c . a.json b.json
tq -c . *.toml
```

Wenn keine Dateien angegeben sind, liest `tq` die Standardeingabe.

## Rohtext

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## Exit-Status

| Code | Bedeutung |
|------|---------|
| 0 | Erfolg |
| 1 | `-e` und die letzte Ausgabe war `false` oder `null` |
| 2 | Aufruf- oder Systemfehler |
| 3 | Fehler beim Kompilieren des Filters |
| 4 | `-e` und es wurde keine Ausgabe erzeugt |
| 5 | Parse- oder Laufzeitfehler |

`halt` und `halt_error` verwenden dieselben Codes wie jq.
