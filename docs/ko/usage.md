# 사용법

## 개요

```text
tq [options] <jq filter> [file...]
tq [options] --args <jq filter> [strings...]
tq [options] --jsonargs <jq filter> [JSON_TEXTS...]
```

필터가 없고 표준 입력이 터미널이 아니면 `tq`는 `.`를 사용합니다.

## 기본 형식인 JSON

`tq`는 `jq`와 같이 JSON 값 스트림을 읽습니다:

```bash
echo '{"b":1,"a":2}' | tq -c .
# {"b":1,"a":2}

printf '1\n2\n3\n' | tq -c -s .
# [1,2,3]
```

JSON 구문 분석은 jq 파서를 사용하며 `NaN`, `Infinity` 같은 jq 확장을 포함합니다(IEEE 숫자로 변환된 뒤 둘 다 `null`이 되며 jq와 같습니다).

## TOML, YAML 및 CSV

파일 이름이 `.toml`, `.yaml`, `.yml`, `.csv`로 끝나면 `tq`가 해당 형식을 자동으로 선택합니다:

```bash
tq . config.toml
tq -c '.servers[]' inventory.yaml
tq -c '.[0].name' users.csv
```

표준 입력에서는 형식을 명시하십시오:

```bash
tq --toml-input '.title' < config.toml
tq --yaml-input -c '.items | length' < data.yaml
tq --csv-input -c 'map(.id)' < users.csv
```

또는 `--input-format json|toml|yaml|csv|auto`를 사용하십시오.

### CSV 규칙

- 기본적으로 첫 행을 헤더로 취급합니다. 이후 각 행은 객체가 됩니다.
- `--csv-no-header`는 CSV를 배열의 배열로 읽습니다.
- CSV 필드는 문자열입니다. 필터에서 `tonumber` 등으로 변환하십시오.

```bash
printf 'name,age\nAda,36\n' | tq --csv-input -c .
# [{"name":"Ada","age":"36"}]
```

### YAML 및 TOML 값

- YAML 문서는 jq 데이터 모델로 변환됩니다. 여러 YAML 문서는 여러 jq 입력이 됩니다.
- TOML 테이블은 객체가 됩니다. TOML 날짜-시간은 RFC 3339 문자열이 됩니다.
- 변환 후 TOML/YAML 객체 키 순서는 보장되지 않습니다.

## 출력 형식

기본 출력은 `-c`가 없으면 보기 좋게 출력된 JSON입니다.

```bash
tq --yaml-output . config.toml
tq --toml-output '.database' config.toml
tq --csv-output '.' users.csv
tq --output-format yaml . data.json
```

- TOML 출력은 각 결과가 객체여야 합니다.
- CSV 출력은 각 결과가 배열이어야 합니다. 객체 배열은 `--csv-no-header`가 없으면 헤더 행을 씁니다.

## 필터

필터는 jq 프로그램입니다. 일반적인 패턴:

```bash
tq '.name' person.json
tq '.items[] | .id' data.json
tq -c '{id, title}' book.json
tq 'map(select(.active))' users.json
tq -n '{sum: (1 + 2 + 3)}'
tq --arg name Ada -n '$name'
```

셸이 `|`, `*`, 공백을 확장하지 않도록 필터를 따옴표로 묶으십시오.

## 파일과 표준 입력

```bash
tq -c . a.json b.json
tq -c . *.toml
```

파일이 없으면 `tq`는 표준 입력을 읽습니다.

## 원시 텍스트

```bash
printf 'one\ntwo\n' | tq -R -c .
# "one"
# "two"

printf 'one\ntwo\n' | tq -R -s .
# "one\ntwo\n"
```

## 종료 상태

| 코드 | 의미 |
|------|---------|
| 0 | 성공 |
| 1 | `-e`이고 마지막 출력이 `false` 또는 `null` |
| 2 | 사용법 또는 시스템 오류 |
| 3 | 필터 컴파일 오류 |
| 4 | `-e`이고 출력이 생성되지 않음 |
| 5 | 구문 분석 또는 런타임 오류 |

`halt`와 `halt_error`는 jq와 같은 코드를 사용합니다.
