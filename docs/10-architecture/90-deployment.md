# 9. Deployment Architecture

> gzh-cli-package-manager 아키텍처 문서 · [인덱스](README.md) · [ARCHITECTURE.md](../../ARCHITECTURE.md)

### 9.1 Build Artifacts

단일 플랫폼 빌드는 `build/gz-pm`을 만든다. 교차 빌드 파일명과 대상 플랫폼은
[빌드 규칙](../../.make/build.mk)의 `build-all`에서 확인한다.

### 9.2 Installation Methods

[Go Install](../../README.md#go-install)과 [소스 설치](../../README.md#from-source)의
설치 경로는 다르다. 소스 빌드를 배포할 때는 `BINDIR` 설정을 확인한다.
Homebrew와 [릴리스 바이너리](../../README.md#binary-releases)의 제공 상태는 README에서 관리한다.

### 9.3 Configuration Files

```
~/.config/gz-pm/
├── config.yml                   # User configuration
├── state/
│   ├── manager_cache.json      # Manager detection cache
│   └── last_update.json        # Last update metadata
└── logs/
    └── gz-pm.log               # Application logs
```
