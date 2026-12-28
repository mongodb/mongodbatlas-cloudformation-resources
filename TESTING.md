# Testing
This file contains the steps to follow to test any changes to the CFN resources.


## Manual QA

### Prerequisites
 - Install [AtlasCLI](https://www.mongodb.com/docs/atlas/cli/stable/install-atlas-cli/) and [configure the default profile](https://www.mongodb.com/docs/atlas/cli/stable/connect-atlas-cli/#select-a-connection-method) on your machine as the scripts use Atlas CLI
 - Ensure [AWS CLI](https://aws.amazon.com/cli/), [CFN CLI](https://docs.aws.amazon.com/cloudformation-cli/latest/userguide/what-is-cloudformation-cli.html), [SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html) are installed and configured correctly for your AWS account
 - Configure an Atlas profile secret in AWS account with your API keys. Refer to [README](README.md) for more information on how to do this
 - Have Docker running on your machine
 - Refer to the prerequisites for your resource in the `cfn-resources/[resource-folder]/test`
 - Export the Cloud Tag Policy variables required by the test input scripts (see CLOUDP-441536):

   ```bash
   export MONGODB_TAG_OWNER=<your-team-email>
   export MONGODB_TAG_ENV=test
   ```


### Steps

#### Contract tests
   - Run the following command to build the resource and start AWS SAM
```bash
   cd cfn-resources/[resource-folder] && make build && sam local start-lambda --skip-pull-image
```

   - Open a new terminal session
   - Generate the cfn test inputs file and required Atlas resources. Each resource may require specific environment variables to be defined, you will find this under `cfn-resources/[resource-folder]/test/cfn-test-create-inputs.sh`. Generated input files also assume you have a `default` profile defined which will be used.
```bash
   ./../../cfn-testing-helper.sh <resource-folder>
```

   > **Note:** When creating or modifying test input files, non-string values (booleans, integers) must be defined as strings. For example, use `"Enabled": "true"` instead of `"Enabled": true`.

   - Run cfn test
```bash
    cd cfn-resources/[resource-folder]
    cfn test --function-name TestEntrypoint --verbose 
```

#### Testing the resource in a CFN stack

##### Create a stack
- Ensure all steps above are complete
- Publish the resource to the AWS Private registry. Run this from the resource directory:
  ```bash
  cd cfn-resources/<resource-folder>
  make submit
  ```
  or from the repository root:
  ```bash
  make submit <resource-folder>
  ```

  `make submit` builds a release binary and runs `cfn-submit-helper.sh` with `SUBMIT_ONLY=true`. The helper deletes the previous execution-role stack, injects the required `mongodb-owner`/`mongodb-env` tags (see CLOUDP-441536) into `resource-role.yaml`, and submits with the flags configured in `cfn-submit-helper.config`.

  > **Notes:**
  > - Use `make submit` or `./cfn-submit-helper.sh <resource-folder>` (from `cfn-resources/`) instead of `cfn submit --set-default` directly. Raw `cfn submit` does not inject the Cloud Tag Policy tags into the role template.
  > - The resource is published to the private registry of your configured AWS region (the `AWS_DEFAULT_REGION` environment variable or the region in your AWS profile). Set it before submitting; the private registry is per-region.
  > - The submit requires the Cloud Tag Policy variables from the Prerequisites.
  > - The helper rewrites `resource-role.yaml` in the working tree when it injects the tags. Do not commit that change.
- Getting test parameters: 
  - Option 1 [Recommended]: Re-use params from `cfn-resources/[resource-folder]/inputs/inputs_1_create.template.json` generated as part of prerequisites
  - Option 2: Run again  `cfn-testing-helper` to create new parameters.  This will create some required resources for you in your configured Atlas account
- Update template in `examples/[resource-folder]/[resource-name].json` with your changes (if any) AND required params from last step
- Login to AWS account -> CloudFormation -> click on Create Stack dropdown and select (with new resources)
- Upload the updated template: You can either upload the updated file OR select Create template in Designer
- Add a Stack name on Specify stack details page and provide any required parameters for your resource, if any
- Click on Next and follow UI prompts to configure stack options if needed. Finally, click on Submit. Your stack should now be created and resource creation `IN_PROGRESS`

##### Update the stack
- In AWS CloudFormation, navigate to your stack and click on Update. You can use the current template or edit in designer
- Update any parameters or outputs for your template
- Follow UI prompts and Submit

##### Delete the stack
- In AWS CloudFormation, navigate to your stack and click on Delete

### Success criteria when testing the resource
- Refer to the success criteria for your resource first in the `cfn-resources/[resource-folder]/test`.
- Stack Outputs should show required data correctly based on the template
- Create: Stack should complete successfully and resource should be created and correctly configured in Atlas account as per template
- Update: Stack should complete successfully and resource should be updated and correctly configured in Atlas account as per template
- Delete: Stack should complete successfully and resource should be deleted from your Atlas account

## Cleaning up orphaned private resource types

The E2E tests register a private resource type per run in the test AWS account, then deregister it from an in-process `t.Cleanup`. A cancelled or timed-out run never reaches that cleanup, so the type stays registered. The private registry has a small per-region quota, and once it is full every E2E run in that region fails with `Maximum number of resource exceeded for this account`. See CLOUDP-481814.

Two things keep the registry clean:

- Each E2E job in `.github/workflows/e2e-testing.yaml` ends with a `Deregister E2E resource type` step carrying `if: always()`. A step defaults to `if: success()`, so a plain step is skipped whenever the test step fails, and `always()` is what makes this one run after a cancelled, failed or timed-out test, which is exactly when the test's own `t.Cleanup` is skipped. The step gets the type name from the `E2E_REGISTERED_TYPE_NAME` value that `publish_cfn_to_registry.sh` writes to `GITHUB_ENV` at registration time.
- `.github/workflows/cleanup-private-resource-types.yml` sweeps the registry every Monday at 06:00 UTC, and you can also dispatch it by hand. It is the backstop for the cases the per-job step cannot cover, such as the runner dying mid-run.

### Running the cleanup by hand

Dispatch **Cleanup orphaned private resource types** from the Actions tab. `dryRun` defaults to `true`, so the first run only lists what it would deregister:

- Leave `typeNames` empty to use age-based cleanup, which only considers types that are a resource type name from this repo plus a trailing run of digits, matching how the E2E harness names the type it registers per run. Types that do not match, such as a hand-made `MongoDB::Atlas::ProjectOverride`, are listed under `skipped (not test-generated)` and never deleted.
- Set `typeNames` to a comma-separated list to deregister exactly those types, whatever their age. This is how you remove a type the name pattern does not cover.
- Set `dryRun` to `false` to actually deregister. In age-based mode the tool refuses to delete when `olderThanHours` is below 2, so a mistyped run cannot remove a type that a running test still needs. Keep the value comfortably above the longest job, which is 90 minutes; the schedule uses 6.

You can run the same tool locally against the test account. It takes the region explicitly, so set your profile first:

```bash
cd cfn-resources
AWS_PROFILE=<your-test-account-profile> ./scripts/aws-cfn-orphaned-resource-type-cleaner.sh --region eu-west-1 --dry-run
AWS_PROFILE=<your-test-account-profile> ./scripts/aws-cfn-orphaned-resource-type-cleaner.sh --region eu-west-1 --dry-run --older-than-hours 6
AWS_PROFILE=<your-test-account-profile> ./scripts/aws-cfn-orphaned-resource-type-cleaner.sh --region eu-west-1 --no-dry-run --type-names "MongoDB::Atlas::Cluster4821"
```

Orphaned role stacks (`mongodb-atlas-*-role-stack`) and orphaned E2E test stacks are not covered by this tool. Use `scripts/aws-cfn-stack-cleaner.sh` for those.
