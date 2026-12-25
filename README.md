# HWPX Bridge

Google Docs 및 Google Drive 사이드 패널에서 **Google 문서 ↔ HWPX** 양방향 변환을 제공하는 Google Workspace 부가기능입니다.

| 항목 | 값 |
| --- | --- |
| 홈페이지 | `https://hwpx.none-labs.dev/` |
| 개인정보 처리방침 | `https://hwpx.none-labs.dev/privacy.html` |
| 이용약관 | `https://hwpx.none-labs.dev/terms.html` |
| 고객 지원 | `https://hwpx.none-labs.dev/support.html` |

## 주요 기능
- **Google 문서 → HWPX 저장**: 편집 중인 Google 문서를 `.hwpx` 파일로 변환하여 Google Drive에 저장합니다.
- **HWPX → Google 문서 가져오기**: Google Drive의 `.hwpx` 파일을 Google 문서로 변환합니다.
- HWPX 파싱 및 생성은 컨테이너 내 `rhwp` 엔진이 수행합니다.

## 배포 방법
```bash
GCP_PROJECT_ID="<YOUR_GCP_PROJECT_ID>" \
GCP_REGION="asia-northeast3" \
./deploy/marketplace.sh
```

- Cloud Run은 최소 인스턴스 `0`, 최대 `2`, CPU `1`, 메모리 `1GiB`로 구성되어 요청 시에만 동작합니다.
- 호출은 Google Workspace Add-ons 공식 서비스 계정의 `SYSTEM_ID_TOKEN` 인증으로만 허용됩니다.
