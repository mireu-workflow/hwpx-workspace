# HWPX Bridge 공개 게시 전체 가이드 (Google 인증 플랫폼부터 처음부터)

- **대상 GCP 프로젝트**: `optimum-treat-517613-b5` (`Google Docs 2 rhwp`, Project Number: `450173490971`)
- **리전**: `asia-northeast3`
- **지원/개발자 이메일**: `limmireu1214@gmail.com`

---

## 0단계: Cloud Run, GCS 에셋, Add-on 배포 실행 (CLI)
```bash
cd /workspace/hwpx-workspace
GCP_PROJECT_ID="optimum-treat-517613-b5" \
GCP_REGION="asia-northeast3" \
./deploy/marketplace.sh
```
배포 완료 후 생성되는 공개 에셋 URL (`gs://hwpx-bridge-assets-450173490971`):
- 홈페이지: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/index.html`
- 개인정보처리방침: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/privacy.html`
- 이용약관: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/terms.html`
- 고객 지원: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/support.html`
- 로고/아이콘: `icon-32.png`, `icon-48.png`, `icon-96.png`, `icon-128.png`, `logo.png`
- 배너/스크린샷: `banner-220x140.png`, `screenshot-1280x800.png`

> **도메인 팁**: 공개 OAuth 인증 심사 시 `storage.googleapis.com`은 도메인 소유권 확인이 불가하므로, 가능하면 `deploy/assets/*.html`을 본인 소유 도메인(예: `https://hwpx.none-labs.dev/`)에 올리고 Google Search Console에서 도메인 소유권을 먼저 확인하세요.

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
  - 애플리케이션 홈페이지: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/index.html` (또는 커스텀 도메인)
  - 개인정보처리방침 링크: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/privacy.html`
  - 서비스 약관 링크: `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/terms.html`
- **승인된 도메인 (Authorized domains)**: 커스텀 도메인 사용 시 해당 루트 도메인(예: `none-labs.dev`) 추가
- **저장**

### 1-3. 데이터 액세스 (Data Access / Scopes)
- **범위 추가 또는 삭제** 클릭 후 아래 2개만 추가:
  - `https://www.googleapis.com/auth/drive.file`
  - `https://www.googleapis.com/auth/drive.install`
- **업데이트 → 저장**

### 1-4. 대상 (Audience) → 프로덕션 게시
- **게시 상태**: `테스트 중` → **앱 게시 (Publish App)** 클릭하여 **프로덕션**으로 전환
- (필요 시 **인증 센터(Verification Center)**에서 앱 인증 제출 — `drive.file`/`drive.install`은 비민감(Non-sensitive) 범위라 절차가 간소함)

---

## 2단계: Google Workspace Marketplace SDK 구성
Google Cloud Console → **API 및 서비스 → 사용 설정된 API 및 서비스 → Google Workspace Marketplace SDK** (미활성화 시 먼저 사용 설정)

### 2-1. 앱 구성 (App Configuration)
- **앱 공개 범위 (App Visibility)**: `공개 (Public)`
- **설치 설정**: `개별 + 관리자 설치`
- **앱 통합 (App Integrations)**:
  - **Google Workspace 부가기능** 체크
  - **Deployment ID**: `hwpx-bridge` (이미 `marketplace.sh`로 생성됨)
- **OAuth 범위**:
  - `https://www.googleapis.com/auth/drive.file`
  - `https://www.googleapis.com/auth/drive.install`
- **개발자 정보**:
  - 개발자 이름: `Mireu Lab` (또는 원하는 이름)
  - 개발자 웹사이트 URL: 홈페이지 URL
  - 개발자 이메일: `limmireu1214@gmail.com`
- **저장**

### 2-2. 스토어 등록정보 (Store Listing)
- **언어**: 한국어 (기본)
- **카테고리**: 생산성 / 문서 도구
- **그래픽 에셋 업로드** (`deploy/assets/`):
  - 애플리케이션 아이콘: `icon-32.png`, `icon-48.png`, `icon-96.png`, `icon-128.png`
  - 카드 배너: `banner-220x140.png`
  - 스크린샷: `screenshot-1280x800.png`
- **URL 입력**:
  - 서비스 약관 URL: `.../terms.html`
  - 개인정보처리방침 URL: `.../privacy.html`
  - 지원 URL: `.../support.html`
- **저장 → 게시 (Publish)** 클릭 → Google 심사(통상 3~5영업일) 후 공개 스토어에 등록됩니다.
