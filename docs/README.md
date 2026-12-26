# 문서 색인

- [라이브러리 개요](../README.md)에서 패키지를 찾고 해당 디렉터리의 README와 예제를 확인한다.
- [모듈 설정](../go.mod)에서 Go 버전과 의존성을 확인한다.
- [CI 설정](../.github/workflows/ci.yml)에서 정적 분석과 경쟁 상태 검사에 쓰는 명령을 확인한다. 로컬에서는 변경한 패키지와 영향 범위에 맞게 검사를 선택한다.

## 에이전트 지침

저장소 루트에서 시작해 [작업 지침](../AGENTS.md)을 확인한다. Claude Code는 [진입 파일](../CLAUDE.md)에서 같은 지침을 가져온다.
[설정](../.agent-guidelines.toml)과 잠금 파일 `.agent-guidelines/lock.json`이 지정하는 규격을 사용한다. 관리 파일과 AGENTS.md의 관리 구역은 규격 도구로 동기화한다.
