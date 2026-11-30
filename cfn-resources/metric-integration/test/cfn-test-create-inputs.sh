#!/usr/bin/env bash
# cfn-test-create-inputs.sh
#
# This tool generates json files in the inputs/ for `cfn test`.
#
# Atlas sends a validation metric to the OTLP endpoint when a metric integration is
# created, so the HEADER inputs need a routable endpoint and a credential for it. The
# OAUTH2 inputs use RFC 5737 addresses that never resolve, mirroring the Terraform
# acceptance tests: Atlas does not reach the collector or the token endpoint during
# validation for those, so no OAuth server is needed.

set -o errexit
set -o nounset
set -o pipefail

function usage {
	echo "usage:$0 <project_name>"
	echo "Creates a project and generates the metric integration inputs for contract testing"
}

if [ "$#" -ne 1 ]; then usage; fi
if [[ "$*" == help ]]; then usage; fi

rm -rf inputs
mkdir inputs

# set profile - relevant for contract tests which define a custom profile
profile="default"
if [ -n "${MONGODB_ATLAS_PROFILE:-}" ]; then
	echo "profile set to ${MONGODB_ATLAS_PROFILE}"
	profile=${MONGODB_ATLAS_PROFILE}
fi

endpoint="${MONGODB_ATLAS_METRIC_INTEGRATION_ENDPOINT:-}"
apiKey="${MONGODB_ATLAS_METRIC_INTEGRATION_API_KEY:-}"
if [ -z "$endpoint" ] || [ -z "$apiKey" ]; then
	echo "MONGODB_ATLAS_METRIC_INTEGRATION_ENDPOINT and MONGODB_ATLAS_METRIC_INTEGRATION_API_KEY must both be set" >&2
	exit 1
fi

projectName="${1}"
# shellcheck source=/dev/null
source "$(dirname "$0")/../../project-resolution.sh"

projectId=$(resolve_project_id "${projectName}")
if [ -z "$projectId" ]; then
	echo "Failed to create or find project ${projectName}" >&2
	exit 1
fi

# Kept so cleanup can still find the project if rendering fails part way through.
printf '%s\n' "$projectId" >inputs/project-id.txt

# The HEADER templates take the endpoint and the header value. The guards are load
# bearing: jq's update assignment creates a missing path, and the update template
# deliberately carries no Headers so the suite exercises the omit-keeps-stored path.
# The OAUTH2 templates carry their own unreachable endpoints and only take the project.
renderHeader() {
	local template="$1"
	jq --arg profile "$profile" \
		--arg projectId "$projectId" \
		--arg endpoint "$endpoint" \
		--arg apiKey "$apiKey" \
		'.Profile?|=$profile
		 | .ProjectId?|=$projectId
		 | if has("Endpoint") then .Endpoint=$endpoint else . end
		 | if has("Headers") then .Headers[0].Value=$apiKey else . end' \
		"$(dirname "$0")/${template}" >"inputs/${template%%.template.json}.json"
}

renderOauth() {
	local template="$1"
	jq --arg profile "$profile" \
		--arg projectId "$projectId" \
		'.Profile?|=$profile | .ProjectId?|=$projectId' \
		"$(dirname "$0")/${template}" >"inputs/${template%%.template.json}.json"
}

renderHeader inputs_1_create.template.json
renderHeader inputs_1_update.template.json
renderOauth inputs_2_create.template.json
renderOauth inputs_2_update.template.json
renderOauth inputs_3_create.template.json
renderOauth inputs_3_update.template.json

ls -l inputs
