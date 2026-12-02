# MongoDB::Atlas::MetricIntegration

Configures a push-based OpenTelemetry (OTLP) metrics export integration for MongoDB Atlas. Atlas exports the metric categories you select to your OTLP endpoint, authenticated either with static HTTP headers or with OAuth 2.0. Requires your Project ID.

## Syntax

To declare this entity in your AWS CloudFormation template, use the following syntax:

### JSON

<pre>
{
    "Type" : "MongoDB::Atlas::MetricIntegration",
    "Properties" : {
        "<a href="#profile" title="Profile">Profile</a>" : <i>String</i>,
        "<a href="#projectid" title="ProjectId">ProjectId</a>" : <i>String</i>,
        "<a href="#integrationtype" title="IntegrationType">IntegrationType</a>" : <i>String</i>,
        "<a href="#providertype" title="ProviderType">ProviderType</a>" : <i>String</i>,
        "<a href="#authtype" title="AuthType">AuthType</a>" : <i>String</i>,
        "<a href="#endpoint" title="Endpoint">Endpoint</a>" : <i>String</i>,
        "<a href="#aggregationtemporality" title="AggregationTemporality">AggregationTemporality</a>" : <i>String</i>,
        "<a href="#metricselection" title="MetricSelection">MetricSelection</a>" : <i>[ String, ... ]</i>,
        "<a href="#headers" title="Headers">Headers</a>" : <i>[ <a href="header.md">Header</a>, ... ]</i>,
        "<a href="#oauth" title="Oauth">Oauth</a>" : <i><a href="oauth.md">Oauth</a></i>
    }
}
</pre>

### YAML

<pre>
Type: MongoDB::Atlas::MetricIntegration
Properties:
    <a href="#profile" title="Profile">Profile</a>: <i>String</i>
    <a href="#projectid" title="ProjectId">ProjectId</a>: <i>String</i>
    <a href="#integrationtype" title="IntegrationType">IntegrationType</a>: <i>String</i>
    <a href="#providertype" title="ProviderType">ProviderType</a>: <i>String</i>
    <a href="#authtype" title="AuthType">AuthType</a>: <i>String</i>
    <a href="#endpoint" title="Endpoint">Endpoint</a>: <i>String</i>
    <a href="#aggregationtemporality" title="AggregationTemporality">AggregationTemporality</a>: <i>String</i>
    <a href="#metricselection" title="MetricSelection">MetricSelection</a>: <i>
      - String</i>
    <a href="#headers" title="Headers">Headers</a>: <i>
      - <a href="header.md">Header</a></i>
    <a href="#oauth" title="Oauth">Oauth</a>: <i><a href="oauth.md">Oauth</a></i>
</pre>

## Properties

#### Profile

The profile is defined in AWS Secret manager. See [Secret Manager Profile setup](../../../examples/profile-secret.yaml).

_Required_: No

_Type_: String

_Update requires_: [Replacement](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-replacement)

#### ProjectId

Unique 24-hexadecimal digit string that identifies your project, also known as `groupId` in the official documentation.

_Required_: Yes

_Type_: String

_Minimum Length_: <code>24</code>

_Maximum Length_: <code>24</code>

_Pattern_: <code>^([a-f0-9]{24})$</code>

_Update requires_: [Replacement](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-replacement)

#### IntegrationType

Type of metric integration. Identifies which protocol will be used for the integration. This value cannot be modified after the integration is created.

_Required_: Yes

_Type_: String

_Allowed Values_: <code>OTEL</code>

_Update requires_: [Replacement](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-replacement)

#### ProviderType

The provider type for the metric integration. Identifies the third-party service provider.

_Required_: Yes

_Type_: String

_Allowed Values_: <code>CUSTOM</code> | <code>DATADOG</code> | <code>DYNATRACE</code> | <code>NEW_RELIC</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### AuthType

Authentication method the integration uses when exporting metrics to the endpoint. `HEADER` authenticates with the static HTTP headers provided in the `Headers` field, which must be set when this value is used. `OAUTH2` acquires a bearer token from an OAuth 2.0 token endpoint using the `Oauth` field.

_Required_: Yes

_Type_: String

_Allowed Values_: <code>HEADER</code> | <code>OAUTH2</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### Endpoint

OpenTelemetry collector endpoint URL. Must use HTTPS.

_Required_: Yes

_Type_: String

_Maximum Length_: <code>2048</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### AggregationTemporality

The temporality to send to the metric integration. When `ProviderType` is `DATADOG`, this value must be `DELTA`.

_Required_: Yes

_Type_: String

_Allowed Values_: <code>DELTA</code> | <code>CUMULATIVE</code>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### MetricSelection

Array of metric categories to export. Determines which types of metrics are sent to the integration.

_Required_: Yes

_Type_: List of String

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### Headers

Required for AuthType: HEADER. HTTP headers for authentication and configuration. Total size limit 2KB.

_Required_: No

_Type_: List of <a href="header.md">Header</a>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

#### Oauth

OAuth 2.0 client credentials configuration. Required when AuthType is `OAUTH2`. Secrets are never returned.

_Required_: No

_Type_: <a href="oauth.md">Oauth</a>

_Update requires_: [No interruption](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-update-behaviors.html#update-no-interrupt)

## Return Values

### Fn::GetAtt

The `Fn::GetAtt` intrinsic function returns a value for a specified attribute of this type. The following are the available attributes and sample return values.

For more information about using the `Fn::GetAtt` intrinsic function, see [Fn::GetAtt](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference-getatt.html).

#### MetricIntegrationId

Unique identifier of the metric integration configuration.

#### HeadersRedacted

HTTP headers for authentication and configuration. Values are redacted and never returned in plaintext.

#### Algorithm

Returns the <code>Algorithm</code> value.

#### CreatedAt

Returns the <code>CreatedAt</code> value.

#### JwksUri

Returns the <code>JwksUri</code> value.

#### Kid

Returns the <code>Kid</code> value.

