# HWPX Bridge

Google Workspace 부가기능입니다. `limmireu1214@gmail.com` 계정에 배포 `hwpx-bridge`가 설치되어 있습니다.

| 항목 | 값 |
| --- | --- |
| 프로젝트 | `optimum-treat-517613-b5` (`Google Docs 2 rhwp`, `#450173490971`) |
| 리전 | `asia-northeast3` |
| Cloud Run | `https://hwpx-bridge-450173490971.asia-northeast3.run.app` |
| 부가기능 배포 | `projects/450173490971/deployments/hwpx-bridge` |
| 설치 상태 | `installed: true` |
| 홈페이지 | `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/index.html` |
| 로고 | `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/logo.png` |
| 개인정보 | `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/privacy.html` |
| 이용 조건 | `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/terms.html` |
| 고객 지원 | `https://storage.googleapis.com/hwpx-bridge-assets-450173490971/support.html` |

Docs 또는 Drive 사이드 패널에서 **HWPX Bridge**를 엽니다. Google 문서는 HWPX로 저장하고, HWPX는 Google 문서로 가져옵니다. HWPX 변환은 컨테이너 안의 rhwp 0.9.2가 수행합니다.

Cloud Run은 최소 인스턴스 0, 최대 2, CPU 1, 메모리 1GiB입니다. 월 1만 요청·요청당 8초를 기준으로 하면 Cloud Run 무료 구간에 들어갑니다. 호출은 Marketplace 부가기능 서비스 계정만 할 수 있습니다.

Google Workspace Marketplace의 공개 스토어 목록은 배포 API에 게시 동작이 없습니다. 공개 검색 목록은 Cloud Console의 Google Workspace Marketplace SDK 스토어 등록정보에서 게시합니다.
