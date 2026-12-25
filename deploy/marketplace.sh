#!/usr/bin/env bash
# Publish the HWPX bridge to Cloud Run and the Google Workspace add-on deployment API.
set -euo pipefail

GCP_PROJECT_ID="${GCP_PROJECT_ID:?GCP_PROJECT_ID is required}"
GCP_REGION="${GCP_REGION:?GCP_REGION is required}"
SERVICE_NAME="${SERVICE_NAME:-hwpx-bridge}"
DEPLOYMENT_ID="${DEPLOYMENT_ID:-hwpx-bridge}"
REPOSITORY_ID="${REPOSITORY_ID:-hwpx-bridge}"
IMAGE_TAG="${IMAGE_TAG:-$(date -u +%Y%m%d%H%M%S)}"
RHWP_URL="${RHWP_URL:-https://github.com/edwardkim/rhwp/releases/download/v0.9.2/rhwp-v0.9.2-linux-x86_64.tar.gz}"
RHWP_SHA256="${RHWP_SHA256:-a5d764a7e0849d9fa4baf9d2649a1eb6d6ba0218a04d058997794cc35b617248}"
RUNTIME_SA_ID="${RUNTIME_SA_ID:-hwpx-bridge}"

PROJECT_NUMBER="$(gcloud projects describe "$GCP_PROJECT_ID" --format='value(projectNumber)')"
ADDONS_SA="service-${PROJECT_NUMBER}@gcp-sa-gsuiteaddons.iam.gserviceaccount.com"
RUNTIME_SA="${RUNTIME_SA_ID}@${GCP_PROJECT_ID}.iam.gserviceaccount.com"
IMAGE="${GCP_REGION}-docker.pkg.dev/${GCP_PROJECT_ID}/${REPOSITORY_ID}/${SERVICE_NAME}:${IMAGE_TAG}"
ASSET_BUCKET="${ASSET_BUCKET:-hwpx-bridge-assets-${PROJECT_NUMBER}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "project=${GCP_PROJECT_ID} region=${GCP_REGION} image=${IMAGE}"

gcloud services enable \
	gsuiteaddons.googleapis.com \
	run.googleapis.com \
	artifactregistry.googleapis.com \
	cloudbuild.googleapis.com \
	--project="$GCP_PROJECT_ID" \
	--quiet

if ! gcloud artifacts repositories describe "$REPOSITORY_ID" --location="$GCP_REGION" --project="$GCP_PROJECT_ID" >/dev/null 2>&1; then
	gcloud artifacts repositories create "$REPOSITORY_ID" \
		--repository-format=docker \
		--location="$GCP_REGION" \
		--project="$GCP_PROJECT_ID" \
		--description="HWPX Workspace Marketplace bridge"
fi

if ! gcloud iam service-accounts describe "$RUNTIME_SA" --project="$GCP_PROJECT_ID" >/dev/null 2>&1; then
	gcloud iam service-accounts create "$RUNTIME_SA_ID" \
		--project="$GCP_PROJECT_ID" \
		--display-name="HWPX Marketplace bridge"
fi

gcloud projects add-iam-policy-binding "$GCP_PROJECT_ID" \
	--member="serviceAccount:${RUNTIME_SA}" \
	--role="roles/logging.logWriter" \
	--condition=None \
	--quiet >/dev/null

gcloud builds submit "$ROOT" \
	--project="$GCP_PROJECT_ID" \
	--region="$GCP_REGION" \
	--config="$ROOT/cloudbuild.yaml" \
	--substitutions="_IMAGE=${IMAGE},_RHWP_URL=${RHWP_URL},_RHWP_SHA256=${RHWP_SHA256}"

# The first revision cannot know its own URL. Deploy, then set the audience to that URL.
deploy_run() {
	local base_url="$1"
	gcloud run deploy "$SERVICE_NAME" \
		--project="$GCP_PROJECT_ID" \
		--region="$GCP_REGION" \
		--quiet \
		--image="$IMAGE" \
		--service-account="$RUNTIME_SA" \
		--allow-unauthenticated \
		--min-instances=0 \
		--max-instances=2 \
		--concurrency=1 \
		--cpu=1 \
		--memory=1Gi \
		--timeout=120 \
		--port=8080 \
		--set-env-vars="AUTH_MODE=iam,RHWP_BIN=/usr/local/bin/rhwp,EXPECTED_SERVICE_ACCOUNT=${ADDONS_SA},PUBLIC_BASE_URL=${base_url},ADDON_AUDIENCE=${base_url},LOGO_URL=https://storage.googleapis.com/${ASSET_BUCKET}/logo.png"
}

deploy_run "https://placeholder.invalid"
SERVICE_URL="$(gcloud run services describe "$SERVICE_NAME" --project="$GCP_PROJECT_ID" --region="$GCP_REGION" --format='value(status.url)')"
deploy_run "$SERVICE_URL"

gcloud run services add-iam-policy-binding "$SERVICE_NAME" \
	--project="$GCP_PROJECT_ID" \
	--region="$GCP_REGION" \
	--member="serviceAccount:${ADDONS_SA}" \
	--role="roles/run.invoker" \
	--condition=None \
	--quiet >/dev/null

if ! gcloud storage buckets describe "gs://${ASSET_BUCKET}" >/dev/null 2>&1; then
	gcloud storage buckets create "gs://${ASSET_BUCKET}" \
		--project="$GCP_PROJECT_ID" \
		--location="$GCP_REGION" \
		--uniform-bucket-level-access
fi
gcloud storage cp "$ROOT/deploy/assets/"* "gs://${ASSET_BUCKET}/"
gcloud storage buckets add-iam-policy-binding "gs://${ASSET_BUCKET}" \
	--member=allUsers \
	--role=roles/storage.objectViewer \
	--condition=None \
	--quiet >/dev/null

(
	cd "$ROOT"
	unset CONFIG_PATH
	PUBLIC_BASE_URL="$SERVICE_URL" \
		LOGO_URL="https://storage.googleapis.com/${ASSET_BUCKET}/logo.png" \
		go run ./cmd/hwpxbridge manifest >"$ROOT/deploy/deployment.json"
)

token="$(gcloud auth print-access-token)"
create_status="$(curl -sS -o /tmp/hwpx-deployment.json -w '%{http_code}' \
	-X POST \
	-H "Authorization: Bearer ${token}" \
	-H 'Content-Type: application/json' \
	"https://gsuiteaddons.googleapis.com/v1/projects/${GCP_PROJECT_ID}/deployments?deploymentId=${DEPLOYMENT_ID}" \
	--data-binary @"$ROOT/deploy/deployment.json")"
if [[ "$create_status" != "200" ]]; then
	curl -sS -o /tmp/hwpx-deployment.json -w '%{http_code}' \
		-X POST \
		-H "Authorization: Bearer ${token}" \
		-H 'Content-Type: application/json' \
		"https://gsuiteaddons.googleapis.com/v1/projects/${GCP_PROJECT_ID}/deployments/${DEPLOYMENT_ID}:replaceDeployment" \
		--data-binary @"$ROOT/deploy/deployment.json" >/tmp/hwpx-replace.status
	echo "replace_http=$(cat /tmp/hwpx-replace.status)"
else
	echo "create_http=${create_status}"
fi
install_status="$(curl -sS -o /tmp/hwpx-install.json -w '%{http_code}' \
	-X POST \
	-H "Authorization: Bearer ${token}" \
	-H 'Content-Type: application/json' \
	"https://gsuiteaddons.googleapis.com/v1/projects/${GCP_PROJECT_ID}/deployments/${DEPLOYMENT_ID}:install" \
	-d '{}')"
unset token
echo "service_url=${SERVICE_URL}"
echo "addons_sa=${ADDONS_SA}"
echo "install_http=${install_status}"
echo "deployment_file=${ROOT}/deploy/deployment.json"
