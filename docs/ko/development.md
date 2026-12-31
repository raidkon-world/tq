# 개발, 테스트, 릴리스

## 저장소 구성

```text
cmd/tq/                 CLI 진입점
internal/cli/           플래그 구문 분석과 런타임
internal/format/        JSON, TOML, YAML, CSV 변환
internal/libjq/         libjq로의 CGO 브리지
third_party/            포함된 jq 1.8.1 소스
docs/<lang>/            언어별 문서
install.sh              Unix 설치 프로그램
install.bat             Windows 설치 프로그램
```

## 빌드

```bash
make          # libjq와 bin/tq 빌드
make test     # 단위 테스트
make cover    # 테스트; 커버리지가 100% 미만이면 실패
make clean
```

`internal/libjq`는 `libjq`를 감쌉니다. `tq`가 실제 jq 엔진으로 필터를 실행하기 때문입니다. 이것이 언어를 jq 1.8.1과 호환되게 유지합니다.

## 테스트

프로젝트는 Go 패키지의 문장 커버리지 **100%**를 요구합니다:

```bash
make cover
```

CI는 `master`로의 모든 push와 pull request에서 같은 대상을 실행합니다.

## 릴리스

**Release** 워크플로는 `master`로의 모든 push에서 실행됩니다:

1. `internal/cli/help.go`에서 버전을 읽습니다.
2. 해당 버전의 GitHub Release가 이미 있으면 나머지를 건너뜁니다.
3. 테스트를 실행합니다.
4. Linux, macOS, Windows의 amd64 및 arm64용 릴리스 바이너리를 빌드합니다. Linux 바이너리는 Alpine Docker 컨테이너에서 빌드하고 musl에 정적 링크하므로 glibc가 필요 없습니다.
5. 다음을 포함한 GitHub Release를 게시합니다:
   - `tq.linux.amd64`, `tq.linux.arm64`
   - `tq.darwin.amd64`, `tq.darwin.arm64`
   - `tq.windows.amd64.exe`, `tq.windows.arm64.exe`
   - `tq-src.tar.gz`
   - `install.sh`, `install.bat`, `SHA256SUMS`

## 라이선스

`tq`는 **MIT 라이선스**로 배포됩니다. 참고: [LICENSE](../../LICENSE).

`tq`는 jq 1.8.1을 포함하며, 이 역시 MIT 라이선스입니다. 참고: [NOTICE](../../NOTICE).
