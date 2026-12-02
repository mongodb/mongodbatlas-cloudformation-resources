# MongoDB::Atlas::MetricIntegration

## Impact

The following components use this resource and are potentially impacted by any changes. They should also be validated to ensure the changes do not cause a regression.

- Metric integration L1 CDK constructor.

## Prerequisites

### Resources needed to run the manual QA

- An Atlas project. The contract test script creates one and deletes it afterwards.
- A reachable HTTPS OTLP endpoint, and a credential for it. Atlas sends a validation metric to the endpoint when the integration is created, so a URL that cannot be reached fails with `Sending validation metric to endpoint ... timed out`. The contract test uses `https://otlp.datadoghq.com/v1/metrics` with a Datadog API key sent as the `dd-api-key` header.

The test input script reads two environment variables and exits with a message when either is unset: `MONGODB_ATLAS_METRIC_INTEGRATION_ENDPOINT`, the OTLP endpoint, and `MONGODB_ATLAS_METRIC_INTEGRATION_API_KEY`, the value sent as the `dd-api-key` header. In CI the endpoint is a repository variable and the API key is a repository secret, so the key is masked in the Actions log. `MONGODB_ATLAS_PROFILE` selects the Atlas CLI profile and defaults to `default`.

## Manual QA

Please follow the steps in [TESTING.md](../../../TESTING.md).

### Success criteria when testing the resource

- Create with `AuthType: HEADER` returns `MetricIntegrationId`, and the plaintext header value is not returned.
- Read returns the endpoint, temporality, metric selection, and `HeadersRedacted` with the value masked. Neither the plaintext header value nor the client secret appears in outputs.
- Update changes `AggregationTemporality` and `MetricSelection` in place with no replacement, and requires `Headers` to be present while `AuthType` is `HEADER`.
- Update that omits `Oauth.ClientSecret` keeps the stored secret.
- Delete removes the integration, and a delete for one that is already gone reports NotFound rather than succeeding. Creating it again with the same inputs succeeds.
- List returns the project's integrations.
- Changing `IntegrationType` is rejected by CloudFormation during property validation, before the handler runs, because the schema allows only `OTEL`. `createOnlyProperties` is the backstop if a second value is ever added, since the change would then force a replacement rather than an in-place update.
- All input values are strings.

### Contract tests

`make create-test-resources` renders three input pairs into `inputs/`, and `cfn test` runs the contract suite against each of them.

| Pair | Authentication | Notes |
|---|---|---|
| `inputs_1_*` | `HEADER` | Endpoint and key from the environment. The update keeps `Headers`, because Atlas rejects an update that drops them while `AuthType` is `HEADER`. |
| `inputs_2_*` | `OAUTH2` with `CLIENT_SECRET` | Unreachable RFC 5737 endpoints. The update omits `ClientSecret`, which exercises the omit-keeps-stored path, and drops `Scopes`, which Atlas clears because the update sends an empty list. |
| `inputs_3_*` | `OAUTH2` with `PRIVATE_KEY_JWT` | Unreachable RFC 5737 endpoints, plus `TokenRequestParams`. |

The OAUTH2 pairs need no OAuth server. Atlas does not reach the collector or the token endpoint while validating an OAUTH2 integration, which is why those addresses can be the RFC 5737 test ranges that never resolve. This mirrors what the Terraform acceptance tests do.

The two secrets behave differently on update, and the pairs reflect that. Omitting `Oauth.ClientSecret` is accepted and keeps the stored secret. Omitting `Headers` is not: Atlas rejects it with `INVALID_ATTRIBUTE`, so a `HEADER` integration must send its headers on every update.

What the contract suite therefore does not prove for OAUTH2 is a real token exchange. The unit tests cover the request shape and the validation rules for both client authentication methods.

## Important Links

- [API Documentation](https://www.mongodb.com/docs/api/doc/atlas-admin-api-v2/operation/operation-creategroupmetricintegration)
- [Resource Usage Documentation](https://www.mongodb.com/docs/atlas/tutorial/otel-integration/)

## Local Testing

The local tests are integrated with the AWS `sam local` and `cfn invoke` tooling features:

```
sam local start-lambda --skip-pull-image
```
then in another shell:
```bash
cd ${repo_root}/cfn-resources/metric-integration
./test/metricintegration.create-sample-cfn-request.sh <project id> <endpoint api key> > test.request.json
echo "Sample request:"
cat test.request.json
cfn invoke CREATE test.request.json

# CREATE returns a MetricIntegrationId, which DELETE requires and the request file cannot
# carry because it is read-only. Add it to a copy of the request before invoking DELETE.
jq --arg id <metric integration id from the CREATE response> \
  '.desiredResourceState.MetricIntegrationId?|=$id' test.request.json > delete.request.json
cfn invoke DELETE delete.request.json
```

Both CREATE & DELETE tests must pass.
