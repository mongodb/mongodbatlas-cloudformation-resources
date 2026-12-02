# cfn-resources

## MongoDB Atlas AWS CloudFormation Custom Resource Type

This folder contains the source code for each of the AWS CloudFormation 
MongoDB Atlas Resources. 

Note these are also hosted on AWS CloudFormation Public Registry under Third Party Extensions. 

### Resource Status Table

| Resource                                                    | Status                                          | Examples                                                                                                                                            | Local Testing Scripts                                                                                                                    |
|-------------------------------------------------------------|-------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|
| alert-configuration                                         | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/alert-configuration/alert-configuration-email.json)                                                                                 | [./alert-configuration/test](./alert-configuration/test)                                                                                 |
| auditing                                                    | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/auditing/auditing.json)                                                                                                       | [./auditing/test](./auditing/test)                                                                                                       |
| cloud-backup-restore-jobs                                   | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-backup-restore-jobs/restore.json)                                                                                       | [./cloud-backup-restore-jobs/test](./cloud-backup-restore-jobs/test)                                                                     |
| cloud-backup-schedule                                       | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-backup-schedule/cloudBackupSchedule.json)                                                                               | [./cloud-backup-schedule/test](./cloud-backup-schedule/test)                                                                             |
| cloud-backup-snapshot                                       | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-backup-snapshot/snapshot.json)                                                                                          | [./cloud-backup-snapshot/test](./cloud-backup-snapshot/test)                                                                             |
| cloud-backup-snapshot-export-bucket                         | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-backup-snapshot-export-bucket/CloudBackupSnapshotExportBucket.json)                                                     | [./cloud-backup-snapshot-export-bucket/test](./cloud-backup-snapshot-export-bucket/test)                                                 |
| cloud-provider-access-authorization                         | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-provider-access-authorization/cloud-provider-access-authorization.json)                                          | [./cloud-provider-access-authorization/test](./cloud-provider-access-authorization/test)                                                 |
| cluster                                                     | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cluster/cluster.json)                                                                                                         | [./cluster/test](./cluster/test)                                                                                                         |
| custom-dns-configuration-cluster-aws                        | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/custom-dns-configuration-cluster-aws/CustomDnsConfigurationClusterAws.json)                                                   | [./custom-db-role/test](./custom-db-role/test)                                                                                           |
| custom-db-role                                              | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/custom-db-role/custom-db-role.json)                                                                                           | [./custom-dns-configuration-cluster-aws/test](./custom-dns-configuration-cluster-aws/test)                                               |
| database-user                                               | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/database-user/awsIamUser.json)                                                                                                      | [./database-user/test](./database-user/test)                                                                                             |
| encryption-at-rest                                          | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/encryption-at-rest/encryption-at-rest.json)                                                                                   | [./encryption-at-rest/test](./encryption-at-rest/test)                                                                                   |
| federated-settings-org-role-mapping                         | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/federated-settings-org-role-mapping/federatedSettingsOrgRoleMapping.json)                                                     | [./federated-settings-org-role-mapping/test](./federated-settings-org-role-mapping/test)                                                 |
| global-cluster-config                                       | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/global-cluster-config/global-cluster-config.json)                                                                             | [./global-cluster-config/test](./global-cluster-config/test)                                                                             |
| ldap-configuration                                          | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/ldap-configuration/LDAPConfiguration.json)                                                                                    | [./ldap-configuration/test](./ldap-configuration/test)                                                                                   |
| ldap-verify                                                 | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/LDAPVerify/LDAPVerify.json)                                                                                                   | [./ldap-verify/test](./ldap-verify/test)                                                                                                 |
| maintenance-window                                          | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/maintenance-window/maintenance-window.json)                                                                                   | [./maintenance-window/test](./maintenance-window/test)                                                                                   |
| network-container                                           | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/network-container/container.json)                                                                                             | [./network-container/test](./network-container/test)                                                                                     |
| network-peering                                             | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/network-peering/peering.json)                                                                                                 | [./network-peering/test](./network-peering/test)                                                                                         |
| online-archive                                              | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/online-archive/online-archive.json)                                                                                           | [./online-archive/test](./online-archive/test)                                                                                           |
| org-invitation                                              | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/org-invitation/org-invitation.json)                                                                                           | [./org-invitation/test](./org-invitation/test)                                                                                           |
| private-endpoint                                            | ![Build](https://img.shields.io/badge/Deprecated-red) | [example](../examples/private-endpoint/privateEndpoint.json)                                                                                        | [./private-endpoint/test](./private-endpoint/test)                                                                                       |
| private-endpoint-regional-mode                              | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/private-endpoint-regional-mode/privateEndpointRegionalMode.json)                                                              | [./private-endpoint-regional-mode/test](./private-endpoint-regional-mode/test)                                                           |
| project                                                     | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/project/project.json)                                                                                                         | [./project/test](./project/test)                                                                                                         |
| project-invitation                                          | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/project-invitation/project-invitation.json)                                                                                   | [./project-invitation/test](./project-invitation/test)                                                                                   |
| project-ip-access-list                                      | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/project-ip-access-list/ip-access-list.yaml)                                                                                   | [./project-ip-access-list/test](./project-ip-access-list/test)                                                                           |
| search-index                                                | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/search-index/searchIndex.json)                                                                                                | [./search-index/test](./search-index/test)                                                                                           |
| teams                                                       | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/teams/teams.json)                                                                                                             | [./teams/test](./teams/test)                                                                                                             |
| third-party-integration                                     | ![Build](https://img.shields.io/badge/GA-green) | [example files](../examples/thirdpartyintegrations)                                                                                                 | [./third-party-integration/test](./third-party-integration/test)                                                                         |
| trigger                                                     | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/trigger/trigger.json)                                                                                                         | [./trigger/test](./trigger/test)                                                                                                         |
| X509AuthenticationDatabaseUser                              | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/x509-authentication-db-user/x509-authentication-db-user.json)                                                                 | [./x509-authentication-database-user/test](./x509-authentication-database-user/test)                                                     |
| federated-database-instance                                 | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/federated-database-instance/federatedDatabaseInstance.json)                                                                   | [./federated-database-instance/test](./federated-database-instance/test)                                                                 |
| privatelink-endpoint-service-data-federation-online-archive | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/privatelink-endpoint-service-data-federation-online-archive/privatelink-endpoint-service-data-federation-online-archive.json) | [./privatelink-endpoint-service-data-federation-online-archive/test](./privatelink-endpoint-service-data-federation-online-archive/test) |
| federated-query-limit                                       | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/federated-query-limit/federatedQueryLimit.json)                                                                               | [./federated-query-limit/test](./federated-query-limit/test)                                                                             |
| api-key                                                     | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/api-key/api-key.json)                                                                                                         | [./api-key/test](./api-key/test)                                                                                                         |
| access-list-api-key                                         | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/access-list-api-key/access-list-ip-address.json)                                                                                 | [./access-list-api-key/test](./access-list-api-key/test)                                                                                 |
| organization                                                | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/organization/organization.json)                                                                                               | [./organization/test](./organization/test)                                                                                               |
| cluster-outage-simulation                                   | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cluster-outage-simulation/cluster-outage-simulation.json)                                                                     | [./cluster-outage-simulation/test](./cluster-outage-simulation/test)                                                                            |
| private-endpoint-service                                    | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/private-endpoint/privateEndpointV2.json)                                                                                      | [./private-endpoint-service/test](./private-endpoint-service/test)                                                                       |
| private-endpoint-aws                                        | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/private-endpoint/privateEndpointV2.json)                                                                                      | [./private-endpoint-aws/test](./private-endpoint-aws/test)                                                                               |
| search-deployment                                           | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/search-deployment/search-deployment.json)                                                                                     | [./search-deployment/test](./search-deployment/test)                                                                                     |
| stream-instance                                             | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/atlas-streams/stream-instance/stream-instance.json)                                                                           | [./stream-instance/test](./stream-instance/test)                                                                                         |
| stream-connection                                           | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/atlas-streams/stream-connection/README.md)                                                                       | [./stream-connection/test](./stream-connection/test)                                                                                     |
| resource-policy                                             | ![Build](https://img.shields.io/badge/Beta-yellow) | [example](../examples/resource-policy/resource-policy.json)                                                                                          | [./resource-policy/test](./resource-policy/test)                                                                                          |
| cloud-provider-access-setup                                 | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/cloud-provider-access-setup/cloud-provider-access-setup.json)                                                                 | [./cloud-provider-access-setup/test](./cloud-provider-access-setup/test)                                                                  |
| metric-integration                                          | ![Build](https://img.shields.io/badge/GA-green) | [example](../examples/metric-integration/README.md)                                                                                                 | [./metric-integration/test](./metric-integration/test)                                                                                   |

## Resource Import Operations

MongoDB Atlas AWS CloudFormation resources can be imported when their resource type is provisionable, allowing you to bring existing Atlas resources under CloudFormation management. A resource type is provisionable when it declares create, read, and delete handlers. When importing resources, please consider the following:

### Import Requirements and Considerations

1. **DeletionPolicy Attribute**: Your resource template must include the [DeletionPolicy](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html) attribute in order to specify what happens to the resource when it is removed from the stack.

2. **Provisionable Resource Type**: Import is supported for provisionable resource types, which are those with a provisioning type of `FULLY_MUTABLE` or `IMMUTABLE`. An update handler is not required: `IMMUTABLE` types declare no update handler and are still importable. A resource type that does not declare create, read, or delete handlers is not provisionable and cannot be imported. For more details, see [Resource type support](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/resource-import-supported-resources.html) and [Import AWS resources into a CloudFormation stack](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/resource-import.html).

3. **Auto-import Identifier**: Automatic import additionally requires the resource type's primary identifier or an additional identifier to be present in the template, and identifiers that contain read-only properties cannot be used. A resource whose identifier includes a read-only property can still be imported manually by supplying the identifier values, but not with auto-import. For more details, see [Import AWS resources into a CloudFormation stack automatically](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/import-resources-automatically.html).

4. **Outputs Restrictions**: You cannot modify or add [Outputs](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/outputs-section-structure.html) to the template during the import operation. However, you can add outputs after the import is complete.

For more details, refer to the [official AWS Resource Import documentation](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/resource-import.html).

Legend
---
| Badge | Meaning |
| --- | --- |
| ![Build](https://img.shields.io/badge/GA-green) | GA, production ready |
| ![Build](https://img.shields.io/badge/Beta-yellow) | Beta status, stable dev/testing |
| ![Build](https://img.shields.io/badge/Unstable-orange) | Not fully tested |
| ![Build](https://img.shields.io/badge/Beta-Admin-grey) | Beta status, stable for dev/testing but not only for advanced use |
| ![Build](https://img.shields.io/badge/Deprecated-red) | Deprecated |

## Test framework

### Requirements for local dev testing

* aws cli
* cfn cli
* python
* go
* bash
* [atlascli](https://github.com/mongodb/mongodb-atlas-cli) (you don't *need* this but will make testing easier)

### How we handle ApiKeys

All apikey are injected through environment variables. 
We have a helper script which can export your `mongocli` profile, so this makes it very easy to switch Atlas environments.

To use this, first download and install [mongocli](https://www.mongodb.com/docs/mongocli/stable/).
Next, run `mongocli config` and then;

```bash
$source <(./quickstart-mongodb-atlas/scripts/export-mongocli-config.py)
$env | grep ATLAS
MONGODB_ATLAS_PUBLIC_KEY=XXXXXX
MONGODB_ATLAS_PRIVATE_KEY=XXXXXX
MONGODB_ATLAS_ORG_ID=XXXXXX
```

### Deployment.template.yaml
Note: section for project example line #145 contains an s3 bucket  configuration string please edit value to S3 bucket that you require -->  (SchemaHandlerPackage="s3://replace-placeholder-bucket-name-here/resources/mongodb-atlas-project.zip",)

### How tests are structured

Each resource has a folder called `test` with 3 items:

1. *<resource_name>*.sample-cfn-request.json
        Sample JSON template request to use for local testing with `cfn invoke`

2. *<resource_name>*.create-sample-cfn-request.sh
        The create-sample-cfn-request script injects parameters into the sample json template. You run this script, passing resource specific parameters, and the tooling will inject ApiKeys based upon the exported configuration from above. 
        _See each resource README for specific testing documentation._

3. *<resource_name>*.sample-template.yaml
        Sample real cloudformation template you can run with `aws cloudformation create-stack` or using  [../../quickstart-mongodb-atlas/scripts/launch-x-quickstart.sh]( ../../quickstart-mongodb-atlas/scripts/launch-x-quickstart.sh) 
        _See each resource README for specific testing documentation._
