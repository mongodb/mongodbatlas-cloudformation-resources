# MongoDB::Atlas::MetricIntegration

## Description

The metric integration resource creates, updates, and deletes push-based OpenTelemetry (OTLP) metrics export integrations for MongoDB Atlas. It uses the `/groups/{groupId}/metricIntegrations` API to export the metrics you select to an OTLP-compatible endpoint.

See [MongoDB Atlas OTel Integration](https://www.mongodb.com/docs/atlas/tutorial/otel-integration/) for the feature overview.

## Requirements

To securely give CloudFormation access to your Atlas credentials, you must
set up an [AWS Profile](/README.md#mongodb-atlas-api-keys-credential-management).

`Endpoint` must be an HTTPS OTLP URL that Atlas can reach.

Authentication is configured with `AuthType`:

- `HEADER` sends the `Headers` you supply with every export. Each header has a `Name` and a `Value`.
- `OAUTH2` authenticates against a token endpoint using `Oauth`. `ClientAuthMethod` is either `CLIENT_SECRET` or `PRIVATE_KEY_JWT`. For `PRIVATE_KEY_JWT`, Atlas manages the signing key and returns its metadata in `Oauth.SigningKeyInfo`; register the returned `JwksUri` with your identity provider.

`Headers[].Value` and `Oauth.ClientSecret` are secrets. They are write-only: Atlas accepts them but never returns them, so they are not available in resource outputs or drift detection. On update, omit `Oauth.ClientSecret` to keep the stored secret, but keep `Headers` in the template: Atlas rejects an update that drops them while `AuthType` is `HEADER`.

`IntegrationType` cannot be changed after creation.

A project can hold a limited number of metric integrations. Delete integrations you no longer need before creating new ones.

## Attributes and Parameters

See the [resource docs](docs/README.md).

## CloudFormation Examples

See the [examples](/examples/metric-integration/README.md) for a header-authenticated (Datadog) template on an existing project, and an OAuth 2.0 template that creates a project and supports both `CLIENT_SECRET` and `PRIVATE_KEY_JWT`.
