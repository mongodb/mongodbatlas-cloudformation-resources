#!/usr/bin/env bash
# cfn-test-delete-inputs.sh
#
# This tool deletes the mongodb resources used for `cfn test` as inputs. The resource
# under test creates nothing in AWS, so the project is the only thing to remove.

set -o errexit
set -o nounset
set -o pipefail

projectId=""
if [ -f inputs/project-id.txt ]; then
	projectId=$(cat inputs/project-id.txt)
fi
if [ -z "$projectId" ] && [ -f inputs/inputs_1_create.json ]; then
	projectId=$(jq -r '.ProjectId // empty' inputs/inputs_1_create.json)
fi

if [ -z "$projectId" ]; then
	echo "No project id found, nothing to delete" >&2
	exit 0
fi

if atlas projects delete "$projectId" --force; then
	echo "$projectId project deletion OK"
else
	echo "Failed cleaning project: $projectId" >&2
	exit 1
fi
