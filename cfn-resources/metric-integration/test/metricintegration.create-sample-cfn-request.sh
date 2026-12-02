#!/usr/bin/env bash
# metricintegration.create-sample-cfn-request.sh
#
# This tool generates text for a `cfn invoke` request json message.
#

set -o errexit
set -o nounset
set -o pipefail

function usage {
	echo "usage:$0 <project id> <endpoint api key>"
	echo "This creates a HEADER metric integration, you can edit the test/ inputs if needed."
}

if [ "$#" -ne 2 ]; then usage; exit 1; fi
if [[ "$*" == help ]]; then usage; exit 0; fi

projectID="${1}"
apiKey="${2}"

jq --arg projectID "$projectID" \
	--arg apiKey "$apiKey" \
	'.desiredResourceState.ProjectId?|=$projectID | .desiredResourceState.Headers[0].Value?|=$apiKey' \
	"$(dirname "$0")/metricintegration.sample-cfn-request.json"
