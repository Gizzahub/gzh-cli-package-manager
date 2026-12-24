# 갱신 대상 고르기

자주 갱신하는 도구를 묶음으로 저장하고, `--all`에서 뺄 패키지 관리자를 정합니다.
설정 파일의 위치와 `--config` 사용법은 [mise 도구 갱신 정책](mise-update.md)을 따릅니다.

```yaml
version: 1
managers:
  npm:
    enabled: false
groups:
  ai:
    brew: [claude-code@latest, codex]
    mise: [node]
```

## 묶음만 갱신

```sh
gz-pm update --group ai --dry-run
gz-pm update --group ai
```

- 묶음에 적은 패키지만 갱신을 요청합니다. Homebrew는 이때 필요한 의존 패키지도 함께 올릴 수 있습니다.
- `brew`와 `mise`만 지원합니다. `brew`에는 formula와 cask를 함께 적습니다.
- 갱신 정책은 `managers`의 값을 따르고, 대상 패키지만 묶음의 목록으로 바꿉니다.
- 설치되지 않은 Homebrew 패키지는 새로 설치하지 않고 건너뛴 항목으로 표시합니다.
- 하나가 실패해도 나머지 Homebrew 패키지는 계속 갱신하고, 끝에 실패로 보고합니다.
- `--all`, `--managers`, `--mise-tools`, `--bounded`와 함께 쓸 수 없습니다.

## 패키지 관리자 끄기

`enabled: false`인 관리자는 `--all`에서 빠지며 설치 여부도 확인하지 않습니다.
`--managers npm`이나 묶음으로 직접 지정하면 꺼져 있어도 실행합니다.

켠 관리자만 쓰려면 기본값을 끄고 필요한 것만 켭니다.

```yaml
version: 1
defaults:
  enabled: false
managers:
  brew:
    enabled: true
```
