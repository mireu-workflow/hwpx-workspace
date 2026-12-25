# GCP 결제 계정 프로젝트 할당량 증설 요청

Google Cloud 지원 폼 **Google Cloud Platform/API Project: Request Billing Quota Increase**에 붙여 넣는 문안이다. 대상은 Google 문서에서 HWP/HWPX를 열고, 보고, 편집한 뒤 HWPX로 다시 저장하는 Workspace 부가기능이다.

조직이 없는 개인 계정에 프로젝트가 이미 9개 있어 기본 프로젝트 한도에 걸려 있다. 요청 범위는 결제 계정에 연결할 프로젝트 수뿐이다.

| 항목 | 값 |
| --- | --- |
| 작성일 | 2026-12-13 |
| 신청자 | Mireu Lim |
| 로그인 이메일 | `limmireu1214@gmail.com` |
| 조직 | 없음 |
| 기존 프로젝트 | 9 |
| 추가 요청 | 5 |
| 요청 후 합계 | 14 |
| 서비스 구분 | Paid Services |
| 리전 | `asia-northeast3` |

## 폼 입력

**Name**

```
Mireu Lim
```

**Company name or website**

비운다. 빈 칸을 허용하지 않으면 아래만 넣는다.

```
Individual developer
```

**Email addresses that will be used to create projects**

```
limmireu1214@gmail.com
```

**How many projects are being requested?**

```
5
```

개발, 스테이징, 프로덕션과 여유분이다. 50개 이상은 추가 심사이므로 요청하지 않는다.

**What kind of services will these projects use?**

`Paid Services`

Cloud Run, Cloud Storage, Cloud Build, Artifact Registry는 결제 계정이 필요하다. 같은 프로젝트에서 Google Drive API, Google Docs, Workspace Add-ons API도 쓴다.

**Please select the best option for why you require more projects**

개발, 테스트, 프로덕션용 프로젝트를 나눈다는 보기를 고른다. 같은 뜻의 보기가 없으면 `Other`를 고르고 아래 본문을 넣는다.

리셀러, 고객사별 프로젝트, Organization project quota, OAuth rate limit, CPU·GPU·API QPS 같은 resource quota 보기는 고르지 않는다.

**Any other things we need to be aware of**

```
This Google account has no Cloud Organization. It already has 9 projects, so I cannot create another project for a new billable workload. I am requesting 5 additional projects (14 total) for one product: a Google Docs add-on that opens, views, and edits Korean HWP/HWPX word-processor files and saves a Google Doc back to HWPX.

The add-on needs its own development, staging, and production projects. A Workspace add-on, its OAuth client, and its Cloud Run backend are bound to one Google Cloud project, and this product must not be deployed inside the unrelated projects already on the account.

Existing projects on this account (no organization), for verification:
- autoarchiving-490205 (AutoProcessing)
- project-cozwo (COZWO)
- calendar-service-system (Calendar-Service-System)
- optimum-treat-517613-b5 (Google Docs 2 rhwp)
- nonelabs-ecocycling (Nonelabs-Ecocycling)
- rcy-network (RCY Network)
- vulnhound (VulnHound)
- class-session-2314a (class-session)
- testprojects-453622 (testProjects, project number 107375658642)

Paid usage already associated with this account includes testprojects-453622, which runs Cloud Run, Cloud Storage, Cloud Build, and Compute Engine, including the current HWPX bridge deployment projects/107375658642/deployments/hwpx-bridge. optimum-treat-517613-b5 is the existing project named for the Google Docs HWPX work. Please use those project IDs to verify billing history. I do not have a Google Cloud sales contact.

Services on the new projects: Cloud Run, Cloud Storage, Cloud Build, Artifact Registry, and Cloud Logging, plus the Google Workspace Add-ons API, Google Drive API, and Google Docs. Region: asia-northeast3 (Seoul). Cloud Run minimum instances 0, maximum instances 2. This request is only for more projects on the billing account. It is not an Organization project quota, an OAuth rate limit, or a resource quota.
```

결제 계정 ID를 알고 있으면 마지막 문단 앞에 `Billing account: <ID>.` 한 줄을 추가한다.

## 기존 프로젝트

| 표시 이름 | 프로젝트 ID |
| --- | --- |
| AutoProcessing | `autoarchiving-490205` |
| COZWO | `project-cozwo` |
| Calendar-Service-System | `calendar-service-system` |
| Google Docs 2 rhwp | `optimum-treat-517613-b5` |
| Nonelabs-Ecocycling | `nonelabs-ecocycling` |
| RCY Network | `rcy-network` |
| VulnHound | `vulnhound` |
| class-session | `class-session-2314a` |
| testProjects | `testprojects-453622` |

`testprojects-453622`의 프로젝트 번호는 `107375658642`이다. 현재 HWPX Bridge 배포는 `projects/107375658642/deployments/hwpx-bridge`이다. `optimum-treat-517613-b5`는 표시 이름이 Google Docs용 rhwp 작업인 기존 프로젝트이다.
