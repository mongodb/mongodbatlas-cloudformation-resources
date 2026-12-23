#!/usr/bin/env bash
#
# Deregisters orphaned private CloudFormation resource types left behind by
# cancelled or timed-out E2E runs. See CLOUDP-481814.
#
# Age mode (the default) only considers a private type when its name is a
# resource type name from this repo plus a trailing run of digits, which is how
# the E2E harness names the type it registers per run
# (see cfn-resources/test/e2e/utility/util.go). Every other private type is
# reported and left alone, so hand-made types are never touched.
#
# Usage:
#   aws-cfn-orphaned-resource-type-cleaner.sh --region <r[,r...]> [options]
#
# Options:
#   --region <list>          AWS regions to scan. Required.
#   --type-names <list>      Explicit type names to deregister. Skips the
#                            name-pattern, age and cap checks.
#   --older-than-hours <n>   Age mode: only deregister types registered at least
#                            n hours ago. 0 means no age filter. Default 0.
#                            Must be at least 2 to delete, because the longest
#                            E2E job runs for 90 minutes.
#   --max-delete <n>         Cap on age-based deletions per region, oldest
#                            first. Default 50. 0 means unlimited.
#   --protected <list>       Type names that are never deregistered.
#   --dry-run[=true|false]   List candidates without deleting. Default true.
#   --no-dry-run             Same as --dry-run=false.
#   --help                   Show this help.
#
# Exit codes:
#   0  success, including a dry run and a run that found nothing
#   1  usage or configuration error
#   2  a type could not be deregistered, or a region could not be listed

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RESOURCE_TYPES_CLEANER="${SCRIPT_DIR}/aws-cfn-resource-type-cleaner.sh"
RESOURCES_DIR="${SCRIPT_DIR}/.."

REGIONS=""
TYPE_NAMES=""
TYPE_NAMES_GIVEN="false"
OLDER_THAN_HOURS="0"
MAX_DELETE="50"
PROTECTED=""
DRY_RUN="true"

_DATE_CMD=()
summary_rows=""
total_deleted=0
total_failed=0
exit_code=0

usage() {
	cat <<'EOF'
Deregisters orphaned private CloudFormation resource types (CLOUDP-481814).

Age mode (the default) only considers a private type when its name is a resource
type name from this repo plus a trailing run of digits, which is how the E2E
harness names the type it registers per run. Every other private type is
reported and left alone, so hand-made types are never touched.

Usage:
  aws-cfn-orphaned-resource-type-cleaner.sh --region <r[,r...]> [options]

Options:
  --region <list>          AWS regions to scan. Required.
  --type-names <list>      Explicit type names to deregister. Skips the
                           name-pattern, age and cap checks.
  --older-than-hours <n>   Age mode: only deregister types registered at least
                           n hours ago. 0 means no age filter. Default 0.
                           Must be at least 2 to delete, because the longest
                           E2E job runs for 90 minutes.
  --max-delete <n>         Cap on age-based deletions per region, oldest
                           first. Default 50. 0 means unlimited.
  --protected <list>       Type names that are never deregistered.
  --dry-run[=true|false]   List candidates without deleting. Default true.
  --no-dry-run             Same as --dry-run=false.
  --help                   Show this help.

Exit codes: 0 success, 1 usage or configuration error, 2 a type could not be
deregistered or a region could not be listed.
EOF
}

die() {
	echo "error: $*" >&2
	exit 1
}

parse_args() {
	while [ $# -gt 0 ]; do
		case "$1" in
		--region)
			[ $# -ge 2 ] || die "--region needs a value"
			REGIONS="${REGIONS:+${REGIONS},}$2"
			shift 2
			;;
		--type-names)
			[ $# -ge 2 ] || die "--type-names needs a value"
			TYPE_NAMES="${TYPE_NAMES:+${TYPE_NAMES},}$2"
			TYPE_NAMES_GIVEN="true"
			shift 2
			;;
		--older-than-hours)
			[ $# -ge 2 ] || die "--older-than-hours needs a value"
			OLDER_THAN_HOURS="$2"
			shift 2
			;;
		--max-delete)
			[ $# -ge 2 ] || die "--max-delete needs a value"
			MAX_DELETE="$2"
			shift 2
			;;
		--protected)
			[ $# -ge 2 ] || die "--protected needs a value"
			PROTECTED="${PROTECTED:+${PROTECTED},}$2"
			shift 2
			;;
		--dry-run)
			DRY_RUN="true"
			shift
			;;
		--dry-run=*)
			DRY_RUN="${1#--dry-run=}"
			shift
			;;
		--no-dry-run)
			DRY_RUN="false"
			shift
			;;
		--help | -h)
			usage
			exit 0
			;;
		*)
			die "unknown argument: $1"
			;;
		esac
	done
}

validate_args() {
	REGIONS="$(normalize_list "${REGIONS}")"
	[ -n "${REGIONS}" ] || die "--region is required"
	TYPE_NAMES="$(normalize_list "${TYPE_NAMES}")"
	# An empty --type-names must not fall through to age mode and sweep the registry.
	if [ "${TYPE_NAMES_GIVEN}" = "true" ] && [ -z "${TYPE_NAMES}" ]; then
		die "--type-names was given but names no types"
	fi
	case "${OLDER_THAN_HOURS}" in
	'' | *[!0-9]*) die "--older-than-hours must be a non-negative integer, got '${OLDER_THAN_HOURS}'" ;;
	esac
	case "${MAX_DELETE}" in
	'' | *[!0-9]*) die "--max-delete must be a non-negative integer, got '${MAX_DELETE}'" ;;
	esac
	# Bound the length so Bash arithmetic cannot overflow, then force base 10 so a
	# leading zero such as 08 is not read as octal.
	[ ${#OLDER_THAN_HOURS} -le 6 ] || die "--older-than-hours is too large, got '${OLDER_THAN_HOURS}'"
	[ ${#MAX_DELETE} -le 6 ] || die "--max-delete is too large, got '${MAX_DELETE}'"
	OLDER_THAN_HOURS=$((10#${OLDER_THAN_HOURS}))
	MAX_DELETE=$((10#${MAX_DELETE}))
	case "${DRY_RUN}" in
	true | false) ;;
	*) die "--dry-run must be true or false, got '${DRY_RUN}'" ;;
	esac
	if [ "${DRY_RUN}" = "false" ] && [ -z "${TYPE_NAMES}" ] && [ "${OLDER_THAN_HOURS}" -lt 2 ]; then
		die "refusing to delete in age mode with --older-than-hours below 2; the longest E2E job runs for 90 minutes, so a younger type may belong to a running test"
	fi
	if [ -z "${TYPE_NAMES}" ] && [ "${OLDER_THAN_HOURS}" -gt 0 ]; then
		resolve_date_cmd
	fi
	[ -x "${RESOURCE_TYPES_CLEANER}" ] || die "cannot execute ${RESOURCE_TYPES_CLEANER}"
	command -v aws >/dev/null 2>&1 || die "aws CLI not found on PATH"
	command -v jq >/dev/null 2>&1 || die "jq not found on PATH"
}

comma_to_lines() {
	printf '%s\n' "$1" | tr ',' '\n' | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//'
}

# Trims, drops empty entries and duplicates, and joins the list back with commas.
normalize_list() {
	comma_to_lines "$1" | awk 'NF && !seen[$0]++' | paste -sd, -
}

comma_to_spaces() {
	printf '%s' "$1" | tr ',' ' '
}

count_lines() {
	local count
	count="$(printf '%s' "$1" | grep -c . || true)"
	printf '%s' "${count:-0}"
}

# The typeName of every resource in this repo. Stripping trailing digits keeps
# the set usable when a run died between 'cfn submit' and the .rpdk-config
# revert in publish_cfn_to_registry.sh and left a per-run name behind.
read_known_type_names() {
	local config
	for config in "${RESOURCES_DIR}"/*/.rpdk-config; do
		[ -f "${config}" ] || continue
		jq -r '.typeName // empty' "${config}"
	done
}

escape_ere() {
	printf '%s' "$1" | sed -e 's/[][\\.^$*+?(){}|]/\\&/g'
}

# One alternation of the base names, so a candidate is a base name plus a suffix
# the E2E harness can generate: 0 to 9999, without leading zeros.
build_pattern_regex() {
	local bases="$1" regex="" base
	while IFS= read -r base; do
		[ -n "${base}" ] || continue
		if [ -n "${regex}" ]; then
			regex="${regex}|"
		fi
		regex="${regex}$(escape_ere "${base}")"
		:
	done <<<"${bases}"
	printf '^(%s)(0|[1-9][0-9]{0,3})$' "${regex}"
}

is_listed() {
	local list="$1" item="$2" line
	while IFS= read -r line; do
		if [ "${line}" = "${item}" ]; then
			return 0
		fi
		:
	done <<<"${list}"
	return 1
}

resolve_date_cmd() {
	[ ${#_DATE_CMD[@]} -gt 0 ] && return 0
	if date -u -d "1970-01-01T00:00:00" +%s >/dev/null 2>&1; then
		_DATE_CMD=(date -u -d)
	elif date -u -j -f "%Y-%m-%dT%H:%M:%S" "1970-01-01T00:00:00" +%s >/dev/null 2>&1; then
		_DATE_CMD=(date -u -j -f "%Y-%m-%dT%H:%M:%S")
	else
		die "age filtering needs GNU date ('date -d') or BSD date ('date -j -f')"
	fi
}

# CloudFormation reports LastUpdated in UTC. Normalize to YYYY-MM-DDTHH:MM:SS so
# both GNU and BSD date can parse it. Returns non-zero for an offset that is not
# UTC, which we will not silently misread.
normalize_timestamp() {
	local timestamp="$1"
	timestamp="${timestamp%Z}"
	timestamp="${timestamp%+00:00}"
	timestamp="${timestamp%-00:00}"
	case "${timestamp}" in
	*[+-][0-9][0-9]:[0-9][0-9]) return 1 ;;
	esac
	timestamp="${timestamp%%.*}"
	printf '%s' "${timestamp}"
}

# The AWS CLI emits ISO-8601 in JSON output; older versions emit epoch seconds.
# Handle both so the age filter is not format-fragile.
to_epoch() {
	local timestamp="$1" normalized
	[ -n "${timestamp}" ] || return 1
	if [[ "${timestamp}" =~ ^[0-9]+(\.[0-9]+)?$ ]]; then
		printf '%.0f' "${timestamp}"
		return 0
	fi
	resolve_date_cmd
	normalized="$(normalize_timestamp "${timestamp}")" || return 1
	"${_DATE_CMD[@]}" "${normalized}" +%s
}

age_hours() {
	local now="$1" epoch="$2"
	printf '%.1f' "$(echo "${now} ${epoch}" | awk '{print ($1 - $2) / 3600}')"
}

# Emits "name<TAB>epoch" for every private resource type in a region. The epoch
# is empty when CloudFormation reports no LastUpdated.
list_private_types() {
	local region="$1"
	aws cloudformation list-types --region "${region}" --visibility PRIVATE --type RESOURCE --output json |
		jq -r '.TypeSummaries[] | [.TypeName, (.LastUpdated // "")] | @tsv'
}

# Emits the selection for one region as TSV, one record per line, with the kind
# in the first field:
#   C  candidate, followed by name and LastUpdated
#   N  skipped, not test-generated
#   P  skipped, protected
#   U  skipped, unknown age
#   M  requested by name but not registered
#   E  the listing itself failed, so nothing is known about this region
#   S  number of private types scanned
select_candidates() {
	local region="$1" known_raw="$2" pattern_regex="$3" now="$4"
	local requested protected_names found="" listing
	local name last_updated epoch cutoff scanned=0

	requested="$(comma_to_lines "${TYPE_NAMES}")"
	protected_names="$(comma_to_lines "${PROTECTED}")"
	cutoff=$((now - OLDER_THAN_HOURS * 3600))

	# Captured rather than streamed through a process substitution, because a
	# failed listing would otherwise look like an empty registry and turn a
	# credential or region problem into a silent no-op.
	if ! listing="$(list_private_types "${region}")"; then
		printf 'E\t%s\n' "${region}"
		return 1
	fi

	while IFS=$'\t' read -r name last_updated; do
		[ -n "${name}" ] || continue
		scanned=$((scanned + 1))

		if [ -n "${TYPE_NAMES}" ]; then
			is_listed "${requested}" "${name}" || continue
			found="${found}${name}"$'\n'
		fi

		if is_listed "${protected_names}" "${name}"; then
			printf 'P\t%s\n' "${name}"
			continue
		fi

		if [ -n "${TYPE_NAMES}" ]; then
			printf 'C\t%s\t%s\n' "${name}" "${last_updated}"
			continue
		fi

		# A name that is an exact resource type name is never a candidate, even
		# when the name happens to end in digits.
		if is_listed "${known_raw}" "${name}"; then
			printf 'N\t%s\n' "${name}"
			continue
		fi

		if ! [[ "${name}" =~ ${pattern_regex} ]]; then
			printf 'N\t%s\n' "${name}"
			continue
		fi

		if [ "${OLDER_THAN_HOURS}" -gt 0 ]; then
			epoch="$(to_epoch "${last_updated}" || true)"
			if [ -z "${epoch}" ]; then
				printf 'U\t%s\n' "${name}"
				continue
			fi
			[ "${epoch}" -lt "${cutoff}" ] || continue
		fi

		printf 'C\t%s\t%s\n' "${name}" "${last_updated}"
		:
	done <<<"${listing}"

	if [ -n "${TYPE_NAMES}" ]; then
		while IFS= read -r name; do
			[ -n "${name}" ] || continue
			is_listed "${found}" "${name}" || printf 'M\t%s\n' "${name}"
			:
		done <<<"${requested}"
	fi

	printf 'S\t%s\n' "${scanned}"
}

# Deregisters one type. A per-run E2E registration has a single version, and that
# version is the default version, so CloudFormation rejects the version ARN and
# only accepts the name form. Fall back to the shared cleaner, which walks every
# version, for a type that has more than one.
deregister_type() {
	local region="$1" name="$2"
	if aws cloudformation deregister-type --region "${region}" --type RESOURCE --type-name "${name}"; then
		return 0
	fi
	echo "  name form failed for ${name}; falling back to the per-version cleaner"
	"${RESOURCE_TYPES_CLEANER}" "${name}" "${region}" || true
	# The cleaner cannot remove the default version while others remain, so retry
	# the name form once it has removed them.
	aws cloudformation deregister-type --region "${region}" --type RESOURCE --type-name "${name}" || true
	return 0
}

report_list() {
	local title="$1" list="$2" line
	[ -n "${list}" ] || return 0
	echo "  ${title}:"
	while IFS= read -r line; do
		if [ -n "${line}" ]; then
			echo "    ${line}"
		fi
		:
	done <<<"${list}"
	return 0
}

record_summary() {
	local region="$1" scanned="$2" deleted="$3" failed="$4" not_test="$5" protected="$6" unknown="$7"
	summary_rows="${summary_rows}${region}	${scanned}	${deleted}	${failed}	${not_test}	${protected}	${unknown}"$'\n'
}

write_step_summary() {
	[ -n "${GITHUB_STEP_SUMMARY:-}" ] || return 0
	{
		echo "## Orphaned private resource type cleanup"
		echo
		echo "- Mode: $([ -n "${TYPE_NAMES}" ] && echo 'named types' || echo 'age-based')"
		echo "- Regions: $(comma_to_spaces "${REGIONS}")"
		echo "- Dry run: ${DRY_RUN}"
		[ -n "${TYPE_NAMES}" ] || echo "- Older than: ${OLDER_THAN_HOURS}h"
		echo
		echo "| Region | Scanned | Deleted | Failed | Skipped (not test-generated) | Skipped (protected) | Skipped (unknown age) |"
		echo "| --- | --- | --- | --- | --- | --- | --- |"
		local row
		while IFS= read -r row; do
			[ -n "${row}" ] || continue
			echo "${row}" | awk -F'\t' '{printf "| %s | %s | %s | %s | %s | %s | %s |\n", $1, $2, $3, $4, $5, $6, $7}'
			:
		done <<<"${summary_rows}"
	} >>"${GITHUB_STEP_SUMMARY}"
	return 0
}

process_region() {
	local region="$1" known_raw="$2" pattern_regex="$3"
	local now scanned="" name last_updated epoch kind a b age_text
	local not_test="" protected_skipped="" unknown_age="" missing="" scan_failed=""
	local sorted="" planned_names=""
	local deleted_count=0 failed_count=0 remaining
	local -a candidates=()
	local -a planned=()

	now="$(date -u +%s)"
	echo "region=${region} scanning private resource types"

	while IFS=$'\t' read -r kind a b; do
		case "${kind}" in
		C) candidates+=("${a}"$'\t'"${b}") ;;
		N) not_test="${not_test}${a}"$'\n' ;;
		P) protected_skipped="${protected_skipped}${a}"$'\n' ;;
		U) unknown_age="${unknown_age}${a}"$'\n' ;;
		M) missing="${missing}${a}"$'\n' ;;
		E) scan_failed="${a}" ;;
		S) scanned="${a}" ;;
		esac
		:
	done < <(select_candidates "${region}" "${known_raw}" "${pattern_regex}" "${now}")

	# A scan that ends without its S record died part way, so treat it as failed.
	if [ -n "${scan_failed}" ] || [ -z "${scanned}" ]; then
		echo "  error: could not list private resource types in ${region}; nothing was changed" >&2
		exit_code=2
		record_summary "${region}" "scan failed" 0 0 "-" "-" "-"
		return 0
	fi

	echo "  scanned=${scanned} candidates=${#candidates[@]}"
	report_list "skipped (not test-generated)" "${not_test}"
	report_list "skipped (protected)" "${protected_skipped}"
	report_list "skipped (unknown age)" "${unknown_age}"
	report_list "requested but not registered" "${missing}"

	if [ ${#candidates[@]} -gt 0 ]; then
		# LastUpdated is ISO-8601 in UTC, so a text sort orders it oldest first.
		sorted="$(printf '%s\n' "${candidates[@]}" | sort -t$'\t' -k2,2)"
		# The cap guards age-based selection, where the candidates are chosen by a
		# rule. Named mode is an explicit list, so capping it would silently drop
		# types the operator asked for.
		if [ "${MAX_DELETE}" -gt 0 ] && [ -z "${TYPE_NAMES}" ]; then
			sorted="$(printf '%s\n' "${sorted}" | head -n "${MAX_DELETE}")"
		fi
		while IFS=$'\t' read -r name last_updated; do
			[ -n "${name}" ] || continue
			age_text=""
			if [ -z "${TYPE_NAMES}" ] && [ -n "${last_updated}" ]; then
				epoch="$(to_epoch "${last_updated}" || true)"
				[ -n "${epoch}" ] && age_text=" age=$(age_hours "${now}" "${epoch}")h"
			fi
			echo "  candidate${age_text} ${name}"
			planned+=("${name}")
			planned_names="${planned_names} ${name}"
			:
		done <<<"${sorted}"
	fi

	if [ "${DRY_RUN}" = "true" ]; then
		if [ ${#planned[@]} -gt 0 ]; then
			if [ -z "${TYPE_NAMES}" ]; then
				if [ "${MAX_DELETE}" -gt 0 ]; then
					echo "  dry run: would deregister ${#planned[@]} type(s), capped at ${MAX_DELETE} per region"
				else
					echo "  dry run: would deregister ${#planned[@]} type(s), no cap"
				fi
			else
				echo "  dry run: would deregister ${#planned[@]} named type(s)"
			fi
		else
			echo "  nothing to deregister"
		fi
		record_summary "${region}" "${scanned}" "0 (dry run)" 0 \
			"$(count_lines "${not_test}")" "$(count_lines "${protected_skipped}")" "$(count_lines "${unknown_age}")"
		return 0
	fi

	if [ ${#planned[@]} -eq 0 ]; then
		echo "  nothing to deregister"
		record_summary "${region}" "${scanned}" 0 0 \
			"$(count_lines "${not_test}")" "$(count_lines "${protected_skipped}")" "$(count_lines "${unknown_age}")"
		return 0
	fi

	echo "  deregistering:${planned_names}"
	for name in "${planned[@]}"; do
		deregister_type "${region}" "${name}" || true
	done

	# An empty re-listing is not proof of deletion: if the listing itself failed,
	# every planned type would be counted as deleted and the run would claim
	# success it cannot support.
	if ! remaining="$(list_private_types "${region}")"; then
		echo "  error: could not re-list private resource types in ${region}; the outcome is unknown" >&2
		exit_code=2
		for name in "${planned[@]}"; do
			echo "  unknown ${name}"
			failed_count=$((failed_count + 1))
		done
		total_failed=$((total_failed + failed_count))
		record_summary "${region}" "${scanned}" 0 "${failed_count}" \
			"$(count_lines "${not_test}")" "$(count_lines "${protected_skipped}")" "$(count_lines "${unknown_age}")"
		return 0
	fi
	remaining="$(printf '%s' "${remaining}" | cut -f1)"
	for name in "${planned[@]}"; do
		if is_listed "${remaining}" "${name}"; then
			echo "  failed ${name}"
			failed_count=$((failed_count + 1))
		else
			echo "  deleted ${name}"
			deleted_count=$((deleted_count + 1))
		fi
	done

	total_deleted=$((total_deleted + deleted_count))
	total_failed=$((total_failed + failed_count))
	[ "${failed_count}" -eq 0 ] || exit_code=2

	record_summary "${region}" "${scanned}" "${deleted_count}" "${failed_count}" \
		"$(count_lines "${not_test}")" "$(count_lines "${protected_skipped}")" "$(count_lines "${unknown_age}")"
}

main() {
	parse_args "$@"
	validate_args

	local known_raw known_bases pattern_regex region
	known_raw="$(read_known_type_names)"
	known_bases="$(printf '%s\n' "${known_raw}" | sed -E 's/[0-9]+$//' | sort -u)"

	if [ -z "${known_bases}" ]; then
		die "no resource type names found under ${RESOURCES_DIR}; run this from the repository checkout"
	fi
	pattern_regex="$(build_pattern_regex "${known_bases}")"

	echo "mode=$([ -n "${TYPE_NAMES}" ] && echo named || echo age-based) dry_run=${DRY_RUN} regions=$(comma_to_spaces "${REGIONS}")"
	echo "known resource type names: $(count_lines "${known_bases}")"

	while IFS= read -r region; do
		[ -n "${region}" ] || continue
		process_region "${region}" "${known_raw}" "${pattern_regex}"
		:
	done < <(comma_to_lines "${REGIONS}")

	write_step_summary

	echo "done: deleted=${total_deleted} failed=${total_failed}"
	exit "${exit_code}"
}

main "$@"
