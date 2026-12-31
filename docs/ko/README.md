# tq 문서

`tq` 는 [`jq`](https://jqlang.org/)와 같은 방식의 명령줄 처리기입니다. 구조화된 입력에 **jq 1.8.1** 필터를 적용하고 결과를 표준 출력에 씁니다.

`jq`와 달리 `tq`는 **JSON, TOML, YAML, CSV**를 읽을 수 있습니다. 필터 언어, 플래그, 종료 코드는 jq 1.8.1을 따릅니다. 엔진은 실제 `libjq` 라이브러리이므로 모듈, `inputs`, `halt_error`, `--stream` 및 기타 jq 기능이 `jq`와 같이 동작합니다.

## 목차

1. [설치](installation.md)
2. [사용법](usage.md)
3. [명령줄 참조](cli.md)
4. [개발, 테스트, 릴리스](development.md)

## tq가 하는 일

```bash
echo '{"foo": 0}' | tq .
```

```json
{
  "foo": 0
}
```

- 기본 입력은 `jq`와 같이 JSON입니다.
- `.toml`, `.yaml`, `.yml`, `.csv`로 끝나는 파일은 자동으로 감지됩니다.
- 기본 출력은 JSON입니다. YAML, TOML, CSV 출력은 플래그로 사용할 수 있습니다.
- JSON 입력은 JSONC 주석(`//` 및 `/* */`)을 허용합니다. 같은 형식의 JSONC/TOML/YAML 출력은 주석을 유지합니다. `-i`는 파일을 제자리에서 편집합니다.
- 필터 언어는 jq입니다. 언어 자체는 [jq 설명서](https://jqlang.org/manual/)를 보십시오.

## 빠른 예제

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

## 프로젝트 정보

| 항목 | 값 |
|------|--------|
| 언어 | Go 1.27+ with CGO |
| jq 엔진 | libjq 1.8.1 |
| 입력 형식 | JSON, TOML, YAML, CSV |
| 출력 형식 | JSON (기본), TOML, YAML, CSV |
| 라이선스 | MIT |
| 저장소 | https://github.com/raidkon-world/tq |

## 다른 언어

모든 번역은 [문서 색인](../README.md)을 보십시오.
