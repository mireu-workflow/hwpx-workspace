<div align="center">
  <img src="./deploy/assets/icon-128.png" alt="HWPX Bridge Logo" width="96" height="96" />
  <h1>HWPX Bridge</h1>
  <p><strong>Google Docs &amp; Drive ↔ HWPX Bidirectional Converter Add-on</strong></p>
  <p>
    <a href="https://hwpx.none-labs.dev/"><img src="https://img.shields.io/badge/Website-hwpx.none--labs.dev-1A73E8?style=flat-square&logo=google-chrome&logoColor=white" alt="Website" /></a>
    <img src="https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
    <img src="https://img.shields.io/badge/Google%20Cloud-Cloud%20Run-4285F4?style=flat-square&logo=google-cloud&logoColor=white" alt="Cloud Run" />
    <img src="https://img.shields.io/badge/Engine-rhwp%200.9.2-0F9D58?style=flat-square" alt="rhwp" />
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow?style=flat-square" alt="MIT License" /></a>
  </p>
  <p>
    <a href="https://hwpx.none-labs.dev/">홈페이지</a> ·
    <a href="https://hwpx.none-labs.dev/privacy.html">개인정보 처리방침</a> ·
    <a href="https://hwpx.none-labs.dev/terms.html">이용약관</a> ·
    <a href="https://hwpx.none-labs.dev/support.html">고객 지원</a>
  </p>
</div>

---

## 개요 (Overview)

**HWPX Bridge**는 Google Docs 및 Google Drive 사이드 패널에서 **Google 문서 ↔ 한글 표준 포맷(HWPX)** 양방향 변환을 제공하는 Google Workspace 부가기능입니다. 별도의 데스크톱 프로그램 설치 없이 브라우저에서 바로 `.hwpx` 파일을 가져오거나 내보낼 수 있습니다.

## 주요 기능 (Features)

- **Google 문서 → HWPX 저장**: 편집 중인 Google 문서를 `.hwpx` 파일로 변환하여 Google Drive에 저장
- **HWPX → Google 문서 가져오기**: Google Drive의 `.hwpx` 파일을 Google 문서로 변환하여 즉시 편집
- **최소 권한 보안 설계**:
  - 비민감 OAuth 범위(`drive.file`, `drive.install`)만 요청
  - 변환은 Cloud Run 프로세스 메모리 내에서만 수행되며, 문서 내용을 외부 저장소에 보관하지 않음
  - Google Workspace Add-ons 공식 서비스 계정의 `SYSTEM_ID_TOKEN` 및 `audience` 검증 적용
- **서버리스 비용 최적화**: Cloud Run `min-instances=0`, `max-instances=2`, `1 vCPU / 1 GiB` 구성으로 요청 시에만 실행

## 아키텍처 (Architecture)

```mermaid
flowchart LR
    User["Google Docs / Drive<br/>(Side Panel)"] -->|Add-on Card Action| GW["Google Workspace<br/>Add-ons API"]
    GW -->|"HTTPS + SYSTEM_ID_TOKEN"| CR["Cloud Run<br/>(hwpx-bridge / Go)"]
    CR <-->|"In-Memory Conversion"| RHWP["rhwp 0.9.2<br/>(HWPX Engine)"]
    CR <-->|"drive.file OAuth"| Drive["Google Drive API"]
```

## 프로젝트 구조 (Project Structure)

```text
hwpx-workspace/
├── cmd/
│   ├── hwpxbridge/       # HTTP 서버 및 매니페스트 생성 진입점
│   └── genassets/        # Marketplace 아이콘·배너·스크린샷 PNG 생성기
├── internal/
│   ├── addon/            # Google Workspace Add-on 카드 UI 및 액션 핸들러
│   ├── bridge/           # Docs ↔ HWPX 변환 오케스트레이션
│   ├── convert/          # 문서 포맷 변환 로직
│   ├── docmodel/         # 중간 문서 모델
│   ├── drive/            # Google Drive API 클라이언트
│   ├── hml/              # HML 파싱/직렬화
│   ├── httpserver/       # HTTP 라우터 및 SYSTEM_ID_TOKEN 인증 미들웨어
│   ├── ooxml/            # OOXML(.docx) 파싱/직렬화
│   └── rhwp/             # rhwp 바이너리 실행 래퍼
├── deploy/
│   ├── assets/           # GitHub Pages 정적 웹 페이지 및 스토어 그래픽 에셋
│   └── marketplace.sh    # Cloud Build + Cloud Run + Add-on 배포 스크립트
├── scripts/              # rhwp 설치 스크립트
├── Dockerfile            # 멀티스테이지 Go + rhwp 런타임 이미지
└── cloudbuild.yaml       # Cloud Build 파이프라인
```

## 빠른 시작 (Quick Start)

### 1. 로컬 테스트
```bash
go test ./...
go vet ./...
```

### 2. Marketplace 그래픽 에셋 재생성
```bash
go run ./cmd/genassets -out deploy/assets
```

### 3. GCP Cloud Run 및 Add-on 배포
```bash
GCP_PROJECT_ID="<YOUR_GCP_PROJECT_ID>" \
GCP_REGION="asia-northeast3" \
./deploy/marketplace.sh
```

## 라이선스 (License)

This project is licensed under the [MIT License](./LICENSE).
