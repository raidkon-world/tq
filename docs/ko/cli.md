# 명령줄 참조

`tq --help`는 전체 옵션 목록을 출력합니다. 옵션은 jq 1.8.1과 같고 형식 플래그가 추가됩니다.

## jq 호환 옵션

| 옵션 | 설명 |
|--------|-------------|
| `-n`, `--null-input` | 단일 입력 값으로 `null`을 사용합니다. |
| `-R`, `--raw-input` | 각 입력 줄을 문자열로 읽습니다. |
| `-s`, `--slurp` | 모든 입력을 하나의 배열로 읽습니다. |
| `-c`, `--compact-output` | 보기 좋은 JSON 대신 압축 JSON. |
| `-r`, `--raw-output` | 문자열을 따옴표 없이 씁니다. |
| `--raw-output0` | `-r`와 같고 각 값을 NUL로 끝냅니다. |
| `-j`, `--join-output` | `-r`와 같고 각 값 뒤에 줄바꿈을 넣지 않습니다. |
| `-a`, `--ascii-output` | 비 ASCII 문자를 이스케이프합니다. |
| `-S`, `--sort-keys` | 출력 시 객체 키를 정렬합니다. |
| `-C`, `--color-output` | 터미널이 아니어도 JSON에 색을 입힙니다. |
| `-M`, `--monochrome-output` | 색을 끕니다. |
| `--tab` | 탭으로 들여씁니다. |
| `--indent n` | `n`개의 공백으로 들여씁니다(`-1`은 탭, 최대 `7`). |
| `--unbuffered` | 각 출력 값 뒤에 플러시합니다. |
| `--stream` | 입력을 스트리밍 방식으로 구문 분석합니다. |
| `--stream-errors` | `--stream`과 같고 구문 분석 오류를 배열로 보고합니다. |
| `--seq` | `application/json-seq`(RS로 구분된 JSON)를 사용합니다. |
| `-f`, `--from-file` | 파일에서 필터를 읽습니다. |
| `-L`, `--library-path dir` | 디렉터리 `dir`에서 모듈을 찾습니다. |
| `--arg name value` | `$name`을 문자열에 바인딩합니다. |
| `--argjson name value` | `$name`을 JSON 값에 바인딩합니다. |
| `--slurpfile name file` | `$name`을 `file`의 JSON 값 배열에 바인딩합니다. |
| `--rawfile name file` | `$name`을 `file`의 원시 내용에 바인딩합니다. |
| `--args` | 나머지 인수가 `$ARGS.positional` 문자열이 됩니다. |
| `--jsonargs` | 나머지 인수가 `$ARGS.positional` JSON 값이 됩니다. |
| `-e`, `--exit-status` | 마지막 출력 값으로 종료 코드를 설정합니다. |
| `-b`, `--binary` | jq 호환을 위해 허용됩니다. |
| `-V`, `--version` | 버전을 출력합니다. |
| `--build-configuration` | 빌드 정보를 출력합니다. |
| `-h`, `--help` | 도움말을 출력합니다. |
| `--` | 옵션 구문 분석을 중지합니다. |
| `--run-tests [file]` | jq 테스트 스위트 형식을 실행합니다. |

이름 있는 인수는 `$ARGS.named`로도 사용할 수 있습니다. 위치 인수는 `$ARGS.positional`입니다.

## tq 형식 옵션

| 옵션 | 설명 |
|--------|-------------|
| `--input-format f` | `json`, `toml`, `yaml`, `csv` 또는 `auto`(기본). |
| `--output-format f` | `json`(기본), `toml`, `yaml` 또는 `csv`. |
| `--toml-input` | 다음과 같음 `--input-format toml`. |
| `--yaml-input` | 다음과 같음 `--input-format yaml`. |
| `--csv-input` | 다음과 같음 `--input-format csv`. |
| `--toml-output` | 다음과 같음 `--output-format toml`. |
| `--yaml-output` | 다음과 같음 `--output-format yaml`. |
| `--csv-output` | 다음과 같음 `--output-format csv`. |
| `--csv-no-header` | CSV를 객체가 아닌 배열로 취급합니다. |
| `-i`, `--in-place` | 입력 파일을 다시 씁니다. 같은 형식의 JSONC/TOML/YAML 출력은 주석을 유지합니다. |

## 환경

| 변수 | 의미 |
|----------|---------|
| `JQ_COLORS` | libjq가 사용하는 색 구성, jq와 같은 형식. |
| `NO_COLOR` | 설정되어 있고 비어 있지 않으면 `-C`가 없는 한 색을 끕니다. |

## 버전

```bash
tq --version
# tq-0.0.1 (jq-1.8.1)
```
