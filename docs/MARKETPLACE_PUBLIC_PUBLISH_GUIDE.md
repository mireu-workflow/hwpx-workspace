# HWPX Bridge 공개 게시 전체 가이드 (Google 인증 플랫폼부터 처음부터)

- **대상 GCP 프로젝트**: `optimum-treat-517613-b5` (`Google Docs 2 rhwp`, Project Number: `450173490971`)
- **리전**: `asia-northeast3`
- **Cloud Run URL**: `https://hwpx-bridge-450173490971.asia-northeast3.run.app`
- **Add-on Deployment**: `projects/450173490971/deployments/hwpx-bridge`
- **GitHub 저장소**: `https://github.com/mireu-workflow/hwpx-workspace` (Public)
- **지원/개발자 이메일**: `limmireu1214@gmail.com`

---

## 0단계: 배포 현황 및 공개 URL (완료)

### GitHub Pages 공개 URL (`.github/workflows/deploy-pages.yml`)
- **홈페이지**: `https://mireu-workflow.github.io/hwpx-workspace/`
- **개인정보처리방침**: `https://mireu-workflow.github.io/hwpx-workspace/privacy.html`
- **이용약관**: `https://mireu-workflow.github.io/hwpx-workspace/terms.html`
- **고객 지원**: `https://mireu-workflow.github.io/hwpx-workspace/support.html`
- **로고/아이콘**: `https://mireu-workflow.github.io/hwpx-workspace/logo.png` (`icon-32.png`, `icon-48.png`, `icon-96.png`, `icon-128.png`)

### GCP 사용 서비스 (`optimum-treat-517613-b5`)
| 구분 | 서비스 | 용도 |
| --- | --- | --- |
| 런타임 | Cloud Run (`hwpx-bridge`) | Docs/Drive 사이드패널 API 및 `rhwp` 변환 (`min-instances=0`) |
| 런타임 | Google Workspace Add-ons API | `deployments/hwpx-bridge` 부가기능 등록/호출 |
| 런타임 | Cloud Logging / IAM | 로그 기록 및 서비스 계정 인증 |
| 빌드/배포 | Cloud Build / Artifact Registry | Docker 이미지 빌드 및 저장 (`asia-northeast3`) |
| 에셋 (선택) | Cloud Storage (`hwpx-bridge-assets-450173490971`) | 백업용 정적 에셋 버킷 (GitHub Pages로 대체 가능) |

재배포 명령:
```bash
cd /workspace/hwpx-workspace
GCP_PROJECT_ID="optimum-treat-517613-b5" \
GCP_REGION="asia-northeast3" \
./deploy/marketplace.sh
```

---

## 1단계: Google 인증 플랫폼 (Google Auth Platform) 초기 구성
Google Cloud Console → **API 및 서비스 → Google 인증 플랫폼 (Google Auth Platform)** (프로젝트 `optimum-treat-517613-b5` 선택)

### 1-1. 시작하기 (Overview / Get Started)
1. **앱 이름**: `HWPX Bridge`
2. **사용자 지원 이메일**: `limmireu1214@gmail.com`
3. **대상 (Audience)**: **외부 (External)** 선택
4. **연락처 정보**: `limmireu1214@gmail.com`
5. 동의 체크 후 **만들기 (Create)** 클릭

### 1-2. 브랜딩 (Branding)
- **앱 이름**: `HWPX Bridge`
- **앱 로고**: `deploy/assets/icon-128.png` 업로드
- **앱 도메인**:
  - 애플리케이션 홈페이지: `https://mireu-workflow.github.io/hwpx-workspace/`
  - 개인정보처리방침 링크: `https://mireu-workflow.github.io/hwpx-workspace/privacy.html`
  - 서비스 약관 링크: `https://mireu-workflow.github.io/hwpx-workspace/terms.html`
- **승인된 도메인 (Authorized domains)**: `github.io` (또는 커스텀 도메인 연결 시 해당 루트 도메인)
- **저장**

### 1-3. 데이터 액세스 (Data Access / Scopes)
- **범위 추가 또는 삭제** 클릭 후 아래 2개만 추가:
  - `https://www.googleapis.com/auth/drive.file`
  - `https://www.googleapis.com/auth/drive.install`
- **업데이트 → 저장**

### 1-4. 대상 (Audience) → 프로덕션 게시
- **게시 상태**: `테스트 중` → **앱 게시 (Publish App)** 클릭하여 **프로덕션**으로 전환
- `drive.file`, `drive.install`은 비민감(Non-sensitive) 범위이므로 유료 CASA 보안 심사 대상에서 제외됩니다.

---

## 2단계: Google Workspace Marketplace SDK 구성
Google Cloud Console → **API 및 서비스 → 사용 설정된 API 및 서비스 → Google Workspace Marketplace SDK** (미활성화 시 먼저 사용 설정)

### 2-1. 앱 구성 (App Configuration)
- **앱 공개 범위 (App Visibility)**: `공개 (Public)`
- **설치 설정**: `개별 + 관리자 설치`
- **앱 통합 (App Integrations)**:
  - **Google Workspace 부가기능** 체크
  - **Deployment ID**: `hwpx-bridge`
- **OAuth 범위**:
  - `https://www.googleapis.com/auth/drive.file`
  - `https://www.googleapis.com/auth/drive.install`
- **개발자 정보**:
  - 개발자 이름: `Mireu Workflow`
  - 개발자 웹사이트 URL: `https://mireu-workflow.github.io/hwpx-workspace/`
  - 개발자 이메일: `limmireu1214@gmail.com`
- **저장**

### 2-2. 스토어 등록정보 (Store Listing)

#### 앱 세부정보 (언어: Korean)
- **언어**: `Korean`
- **애플리케이션 이름**: `HWPX Bridge` (또는 `hwpx-bridge`)
- **짧은 설명** (80자 이내):
  > Google 문서와 한글 표준 포맷(HWPX)을 사이드 패널에서 간편하게 양방향 변환하는 부가기능입니다.
- **세부 설명**:
  > **HWPX Bridge**는 Google Docs와 Google Drive에서 한글 표준 문서 포맷(HWPX)을 별도 프로그램 설치 없이 간편하게 변환할 수 있는 Google Workspace 부가기능입니다.
  >
  > **주요 기능**
  > - **Google 문서 → HWPX 저장**: 편집 중인 Google 문서를 `.hwpx` 파일로 변환하여 Google Drive에 바로 저장합니다.
  > - **HWPX → Google 문서 가져오기**: Google Drive에 저장된 `.hwpx` 파일을 Google 문서로 변환해 즉시 편집할 수 있습니다.
  > - **최소 권한 및 메모리 내 처리**: `drive.file`, `drive.install` 권한만 요청하며, 사용자가 선택한 파일만 메모리 내에서 변환한 뒤 외부 서버에 보관하지 않습니다.
  >
  > **참고 사항**
  > - HWPX 파싱 및 생성은 오픈소스 `rhwp` 엔진을 사용합니다.
  > - 문단, 기본 서식, 단순 표 이외의 특수 개체나 복잡한 레이아웃은 변환 과정에서 일부 생략될 수 있으므로 제출 전 결과 파일을 확인해 주세요.

- **카테고리**: 생산성 / 문서 도구
- **그래픽 에셋 업로드** (`deploy/assets/`):
  - 애플리케이션 아이콘: `icon-32.png`, `icon-48.png`, `icon-96.png`, `icon-128.png`
  - 카드 배너: `banner-220x140.png`
  - 스크린샷: `screenshot-1280x800.png`
- **URL 입력**:
  - 서비스 약관 URL: `https://mireu-workflow.github.io/hwpx-workspace/terms.html`
  - 개인정보처리방침 URL: `https://mireu-workflow.github.io/hwpx-workspace/privacy.html`
  - 지원 URL: `https://mireu-workflow.github.io/hwpx-workspace/support.html`
- **저장 → 게시 (Publish)** 클릭 → Google 심사(통상 3~5영업일) 완료 시 공개 스토어에 등록됩니다.
