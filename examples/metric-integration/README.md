# MongoDB::Atlas::MetricIntegration examples

These examples configure push-based OpenTelemetry (OTLP) metrics export for an Atlas project. See [MongoDB Atlas OTel Integration](https://www.mongodb.com/docs/atlas/tutorial/otel-integration/) for the feature overview.

Activate or privately register `MongoDB::Atlas::MetricIntegration` in the stack's AWS account and Region, with an execution role such as [execution-role.yaml](../execution-role.yaml), and configure an [Atlas credential profile](../../README.md#mongodb-atlas-api-keys-credential-management). The OAuth 2.0 example also needs `MongoDB::Atlas::Project`. Each integration needs an HTTPS OTLP metrics endpoint that Atlas can reach. A project can hold a limited number of metric integrations, so delete unused integrations before creating new ones.

## Choose an authentication type

| `AuthType` | `Oauth.ClientAuthMethod` | Required properties | Validation at create |
| --- | --- | --- | --- |
| `HEADER` | Not used. | `Headers`, for example a `dd-api-key` header with a Datadog API key. | Atlas sends test metrics to `Endpoint` with the headers. Creation fails unless the endpoint is reachable and accepts the headers. |
| `OAUTH2` | `CLIENT_SECRET` | `ClientId`, `ClientSecret`, and `TokenEndpoint`. | Atlas accepts endpoints it cannot reach, so a wrong URL or credential shows up later as failed exports. |
| `OAUTH2` | `PRIVATE_KEY_JWT` | `ClientId` and `TokenEndpoint`. Atlas generates and manages the signing key, so the template handles no key material. | As for `CLIENT_SECRET`. After create, register the integration's JWKS URL with your identity provider. |

`Headers` and `Oauth.ClientSecret` are write-only. Atlas never returns them, so they cannot be read with `!GetAtt` or shown in stack outputs. Read returns `HeadersRedacted`, with each value masked. Both templates take these secrets as `NoEcho` parameters, so CloudFormation masks them in the console and API responses.

## Use header authentication on an existing project

[metric-integration-header.json](./metric-integration-header.json) creates only the integration, in an existing project. Its defaults target Datadog.

| Parameter | Value |
| --- | --- |
| `ProjectId` | Atlas project ID. |
| `HeaderValue` | Header value, for example a Datadog API key. |
| `Profile` | Atlas credential profile; defaults to `default`. |
| `ProviderType` | `CUSTOM`, `DATADOG`, `DYNATRACE`, or `NEW_RELIC`; defaults to `DATADOG`. |
| `Endpoint` | OTLP metrics endpoint; defaults to `https://otlp.datadoghq.com/v1/metrics`. For a Datadog organization on another site, use that site's OTLP intake. |
| `HeaderName` | Header name; defaults to `dd-api-key`. For another provider, set the header name it expects. |
| `AggregationTemporality` | `DELTA` or `CUMULATIVE`; defaults to `DELTA`. If `ProviderType` is `DATADOG`, Atlas accepts only `DELTA`. |
| `MetricSelection` | Comma-separated metric categories; defaults to `MONGODB_METRICS,HARDWARE_METRICS`. |

After setting the variables below to your values, deploy from this directory:

```bash
aws cloudformation deploy \
  --template-file metric-integration-header.json \
  --stack-name atlas-metric-integration-header \
  --region "$AWS_REGION" \
  --parameter-overrides \
    ProjectId="$ATLAS_PROJECT_ID" \
    Profile="$ATLAS_PROFILE" \
    HeaderValue="$DD_API_KEY"
```

Keep `Headers` in the template on every update. Atlas rejects an update that drops them while `AuthType` is `HEADER`. On update, `aws cloudformation deploy` reuses the stored `HeaderValue` when the parameter is omitted, so other parameters can change without supplying the key again:

```bash
aws cloudformation deploy \
  --template-file metric-integration-header.json \
  --stack-name atlas-metric-integration-header \
  --region "$AWS_REGION" \
  --parameter-overrides MetricSelection=MONGODB_METRICS,HARDWARE_METRICS,DB_STATS
```

## Create a project with OAuth 2.0 authentication

[metric-integration-oauth2-with-project.yaml](./metric-integration-oauth2-with-project.yaml) creates a project and an `OAUTH2` integration in it. `ClientAuthMethod` selects `CLIENT_SECRET` or `PRIVATE_KEY_JWT`.

| Parameter | Value |
| --- | --- |
| `OrgId` | Atlas organization in which to create the project. |
| `ProjectName` | Name of the new project. |
| `Endpoint` | HTTPS OTLP metrics endpoint that accepts the bearer token. |
| `TokenEndpoint` | HTTPS token endpoint of the identity provider. |
| `ClientId` | OAuth 2.0 client registered with the identity provider. |
| `ClientAuthMethod` | `CLIENT_SECRET` or `PRIVATE_KEY_JWT`; defaults to `CLIENT_SECRET`. |
| `ClientSecret` | Client secret. Set it for `CLIENT_SECRET` and leave it empty for `PRIVATE_KEY_JWT`; a template rule rejects any other combination. |
| `Profile` | Atlas credential profile; defaults to `default`. |
| `Scope` | Optional scope to request on the token. This template passes one scope; the resource accepts up to 20, so request more than one with a custom template. |
| `AggregationTemporality` | `DELTA` or `CUMULATIVE`; defaults to `DELTA`. |
| `MetricSelection` | Comma-separated metric categories; defaults to `MONGODB_METRICS,HARDWARE_METRICS`. |

The integration's `ProjectId` takes `!GetAtt AtlasProject.Id`, the 24-character Atlas project ID. That reference makes CloudFormation create the integration after the project and delete it before the project. Deleting the stack removes the integration and then the project.

To authenticate with a client secret:

```bash
aws cloudformation deploy \
  --template-file metric-integration-oauth2-with-project.yaml \
  --stack-name atlas-metric-integration-oauth2 \
  --region "$AWS_REGION" \
  --parameter-overrides \
    OrgId="$ATLAS_ORG_ID" \
    ProjectName=metrics-oauth2 \
    Profile="$ATLAS_PROFILE" \
    Endpoint="$OTLP_ENDPOINT" \
    TokenEndpoint="$TOKEN_ENDPOINT" \
    ClientId="$CLIENT_ID" \
    ClientSecret="$CLIENT_SECRET"
```

For an Atlas-managed private key, pass `ClientAuthMethod=PRIVATE_KEY_JWT` and omit `ClientSecret`. After the stack is created, register the `JwksUri` stack output with your identity provider as the client's key set:

```bash
aws cloudformation describe-stacks \
  --stack-name atlas-metric-integration-oauth2 \
  --region "$AWS_REGION" \
  --query "Stacks[0].Outputs[?OutputKey=='JwksUri'].OutputValue" \
  --output text
```

The JWKS URL stays the same for the life of the integration. Atlas rotates the key behind it and changes `Oauth.SigningKeyInfo.Kid` when it does, so configure the identity provider to fetch the key set from the URL rather than store a copy of the key. Other resources and outputs in the same template can also read `Oauth.SigningKeyInfo.Kid`, `Oauth.SigningKeyInfo.Algorithm`, and `Oauth.SigningKeyInfo.CreatedAt` with `!GetAtt`.

On update, `aws cloudformation deploy` reuses the stored `ClientSecret` parameter when it is omitted. To switch an existing stack from `CLIENT_SECRET` to `PRIVATE_KEY_JWT`, also pass `ClientSecret=""`, or the template rule rejects the update. A custom template can omit `Oauth.ClientSecret` on update, and Atlas keeps the stored secret.
