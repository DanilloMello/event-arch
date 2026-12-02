#"/usr/bin/env bash"
set -euo pipefail
cd "$(dirname "$0")"

terraform -chdir=../terraform/00-cluster destroy -auto-approve -input=false

rm -f   ../terraform/10-platform/terraform.tfstate* \
        ../terraform/20-aws/terraform.tfstate* \
        ../terraform/30-apps/terraform.tfstate*
