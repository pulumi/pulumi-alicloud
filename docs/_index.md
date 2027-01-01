---
# *** WARNING: This file was auto-generated. Do not edit by hand unless you're certain you know what you are doing! ***
title: Alibaba Cloud Provider
meta_desc: Provides an overview on how to configure the Pulumi Alibaba Cloud provider.
layout: package
---

## Installation

The Alibaba Cloud provider is available as a package in all Pulumi languages:

* JavaScript/TypeScript: [`@pulumi/alicloud`](https://www.npmjs.com/package/@pulumi/alicloud)
* Python: [`pulumi-alicloud`](https://pypi.org/project/pulumi-alicloud/)
* Go: [`github.com/pulumi/pulumi-alicloud/sdk/v4/go/alicloud`](https://github.com/pulumi/pulumi-alicloud)
* .NET: [`Pulumi.AliCloud`](https://www.nuget.org/packages/Pulumi.AliCloud)
* Java: [`com.pulumi/alicloud`](https://central.sonatype.com/artifact/com.pulumi/alicloud)

## Overview

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/pulumi?spm=docs.r.index&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

The Alibaba Cloud provider is used to interact with the
many resources supported by [Alibaba Cloud](https://www.alibabacloud.com). The provider needs to be configured
with the proper credentials before it can be used.

Use the navigation on the left to read about the available resources.
## Example Usage

```bash
pulumi config set alicloud:accessKey <access_key>
pulumi config set alicloud:secretKey <secret_key>
pulumi config set alicloud:region <region>
```

{{< chooser language "typescript,python,go,csharp,java,yaml,hcl" >}}
{{% choosable language typescript %}}
```typescript
import * as pulumi from "@pulumi/pulumi";
import * as alicloud from "@pulumi/alicloud";

const config = new pulumi.Config();
const name = config.get("name") || "terraform-example";
const _default = alicloud.getZones({
    availableDiskCategory: "cloud_essd",
    availableResourceCreation: "VSwitch",
});
// Create a new ECS instance for VPC
const vpc = new alicloud.vpc.Network("vpc", {
    vpcName: name,
    cidrBlock: "172.16.0.0/16",
});
const vswitch = new alicloud.vpc.Switch("vswitch", {
    vpcId: vpc.id,
    cidrBlock: "172.16.0.0/24",
    zoneId: _default.then(_default => _default.zones?.[0]?.id),
    vswitchName: name,
});
// Create a new Security in a VPC
const group = new alicloud.ecs.SecurityGroup("group", {
    name: name,
    description: "foo",
    vpcId: vpc.id,
});
// Create a kms to encrypt the disk
const key = new alicloud.kms.Key("key", {
    description: "Hello KMS",
    pendingWindowInDays: 7,
    status: "Enabled",
});
const instance = new alicloud.ecs.Instance("instance", {
    availabilityZone: _default.then(_default => _default.zones?.[0]?.id),
    securityGroups: [group].map(__item => __item.id),
    instanceType: "ecs.n4.large",
    systemDiskCategory: "cloud_essd",
    systemDiskName: name,
    systemDiskDescription: "system_disk_description",
    imageId: "ubuntu_22_04_x64_20G_alibase_20260828.vhd",
    instanceName: name,
    vswitchId: vswitch.id,
    internetMaxBandwidthOut: 10,
    dataDisks: [{
        name: "data-disk",
        size: 20,
        category: "cloud_essd",
        description: "disk-description",
        encrypted: true,
        kmsKeyId: key.id,
    }],
});
```

{{% /choosable %}}
{{% choosable language python %}}
```python
import pulumi
import pulumi_alicloud as alicloud

config = pulumi.Config()
name = config.get("name")
if name is None:
    name = "terraform-example"
default = alicloud.get_zones(available_disk_category="cloud_essd",
    available_resource_creation="VSwitch")
# Create a new ECS instance for VPC
vpc = alicloud.vpc.Network("vpc",
    vpc_name=name,
    cidr_block="172.16.0.0/16")
vswitch = alicloud.vpc.Switch("vswitch",
    vpc_id=vpc.id,
    cidr_block="172.16.0.0/24",
    zone_id=default.zones[0].id,
    vswitch_name=name)
# Create a new Security in a VPC
group = alicloud.ecs.SecurityGroup("group",
    name=name,
    description="foo",
    vpc_id=vpc.id)
# Create a kms to encrypt the disk
key = alicloud.kms.Key("key",
    description="Hello KMS",
    pending_window_in_days=7,
    status="Enabled")
instance = alicloud.ecs.Instance("instance",
    availability_zone=default.zones[0].id,
    security_groups=[__item.id for __item in [group]],
    instance_type="ecs.n4.large",
    system_disk_category="cloud_essd",
    system_disk_name=name,
    system_disk_description="system_disk_description",
    image_id="ubuntu_22_04_x64_20G_alibase_20260828.vhd",
    instance_name=name,
    vswitch_id=vswitch.id,
    internet_max_bandwidth_out=10,
    data_disks=[{
        "name": "data-disk",
        "size": 20,
        "category": "cloud_essd",
        "description": "disk-description",
        "encrypted": True,
        "kms_key_id": key.id,
    }])
```

{{% /choosable %}}
{{% choosable language csharp %}}
```csharp
using System.Collections.Generic;
using System.Linq;
using Pulumi;
using AliCloud = Pulumi.AliCloud;

return await Deployment.RunAsync(() =>
{
    var config = new Config();
    var name = config.Get("name") ?? "terraform-example";
    var @default = AliCloud.GetZones.Invoke(new()
    {
        AvailableDiskCategory = "cloud_essd",
        AvailableResourceCreation = "VSwitch",
    });

    // Create a new ECS instance for VPC
    var vpc = new AliCloud.Vpc.Network("vpc", new()
    {
        VpcName = name,
        CidrBlock = "172.16.0.0/16",
    });

    var vswitch = new AliCloud.Vpc.Switch("vswitch", new()
    {
        VpcId = vpc.Id,
        CidrBlock = "172.16.0.0/24",
        ZoneId = @default.Apply(@default => @default.Apply(getZonesResult => getZonesResult.Zones[0]?.Id)),
        VswitchName = name,
    });

    // Create a new Security in a VPC
    var @group = new AliCloud.Ecs.SecurityGroup("group", new()
    {
        Name = name,
        Description = "foo",
        VpcId = vpc.Id,
    });

    // Create a kms to encrypt the disk
    var key = new AliCloud.Kms.Key("key", new()
    {
        Description = "Hello KMS",
        PendingWindowInDays = 7,
        Status = "Enabled",
    });

    var instance = new AliCloud.Ecs.Instance("instance", new()
    {
        AvailabilityZone = @default.Apply(@default => @default.Apply(getZonesResult => getZonesResult.Zones[0]?.Id)),
        SecurityGroups = @group.Select(__item => __item.Id).ToList(),
        InstanceType = "ecs.n4.large",
        SystemDiskCategory = "cloud_essd",
        SystemDiskName = name,
        SystemDiskDescription = "system_disk_description",
        ImageId = "ubuntu_22_04_x64_20G_alibase_20260828.vhd",
        InstanceName = name,
        VswitchId = vswitch.Id,
        InternetMaxBandwidthOut = 10,
        DataDisks = new[]
        {
            new AliCloud.Ecs.Inputs.InstanceDataDiskArgs
            {
                Name = "data-disk",
                Size = 20,
                Category = "cloud_essd",
                Description = "disk-description",
                Encrypted = true,
                KmsKeyId = key.Id,
            },
        },
    });

});

```

{{% /choosable %}}
{{% choosable language go %}}
```go
package main

import (
	"github.com/pulumi/pulumi-alicloud/sdk/v4/go/alicloud"
	"github.com/pulumi/pulumi-alicloud/sdk/v4/go/alicloud/ecs"
	"github.com/pulumi/pulumi-alicloud/sdk/v4/go/alicloud/kms"
	"github.com/pulumi/pulumi-alicloud/sdk/v4/go/alicloud/vpc"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cfg := config.New(ctx, "")
		name := "terraform-example"
		if param := cfg.Get("name"); param != "" {
			name = param
		}
		_default, err := alicloud.GetZones(ctx, &alicloud.GetZonesArgs{
			AvailableDiskCategory:     pulumi.StringRef("cloud_essd"),
			AvailableResourceCreation: pulumi.StringRef("VSwitch"),
		}, nil)
		if err != nil {
			return err
		}
		// Create a new ECS instance for VPC
		vpc2, err := vpc.NewNetwork(ctx, "vpc", &vpc.NetworkArgs{
			VpcName:   pulumi.String(name),
			CidrBlock: pulumi.String("172.16.0.0/16"),
		})
		if err != nil {
			return err
		}
		vswitch, err := vpc.NewSwitch(ctx, "vswitch", &vpc.SwitchArgs{
			VpcId:       vpc2.ID(),
			CidrBlock:   pulumi.String("172.16.0.0/24"),
			ZoneId:      pulumi.String(_default.Zones[0].Id),
			VswitchName: pulumi.String(name),
		})
		if err != nil {
			return err
		}
		// Create a new Security in a VPC
		group, err := ecs.NewSecurityGroup(ctx, "group", &ecs.SecurityGroupArgs{
			Name:        pulumi.String(name),
			Description: pulumi.String("foo"),
			VpcId:       vpc2.ID(),
		})
		if err != nil {
			return err
		}
		// Create a kms to encrypt the disk
		key, err := kms.NewKey(ctx, "key", &kms.KeyArgs{
			Description:         pulumi.String("Hello KMS"),
			PendingWindowInDays: pulumi.Int(7),
			Status:              pulumi.String("Enabled"),
		})
		if err != nil {
			return err
		}
		splat0 := pulumi.IDArray{}
		{
			val0 := group
			splat0 = append(splat0, val0.ID())
		}
		_, err = ecs.NewInstance(ctx, "instance", &ecs.InstanceArgs{
			AvailabilityZone:        pulumi.String(_default.Zones[0].Id),
			SecurityGroups:          toPulumiIDArray(splat0),
			InstanceType:            pulumi.String("ecs.n4.large"),
			SystemDiskCategory:      pulumi.String("cloud_essd"),
			SystemDiskName:          pulumi.String(name),
			SystemDiskDescription:   pulumi.String("system_disk_description"),
			ImageId:                 pulumi.String("ubuntu_22_04_x64_20G_alibase_20260828.vhd"),
			InstanceName:            pulumi.String(name),
			VswitchId:               vswitch.ID(),
			InternetMaxBandwidthOut: pulumi.Int(10),
			DataDisks: ecs.InstanceDataDiskArray{
				&ecs.InstanceDataDiskArgs{
					Name:        pulumi.String("data-disk"),
					Size:        pulumi.Int(20),
					Category:    pulumi.String("cloud_essd"),
					Description: pulumi.String("disk-description"),
					Encrypted:   pulumi.Bool(true),
					KmsKeyId:    key.ID(),
				},
			},
		})
		if err != nil {
			return err
		}
		return nil
	})
}
func toPulumiIDArray(arr []pulumi.ID) pulumi.IDArray {
	var pulumiArr pulumi.IDArray
	for _, v := range arr {
		pulumiArr = append(pulumiArr, pulumi.ID(v))
	}
	return pulumiArr
}
```

{{% /choosable %}}
{{% choosable language yaml %}}
```yaml
Example currently unavailable in this language
```

{{% /choosable %}}
{{% choosable language java %}}
```java
package generated_program;

import com.pulumi.Context;
import com.pulumi.Pulumi;
import com.pulumi.core.Output;
import com.pulumi.alicloud.AlicloudFunctions;
import com.pulumi.alicloud.inputs.GetZonesArgs;
import com.pulumi.alicloud.vpc.Network;
import com.pulumi.alicloud.vpc.NetworkArgs;
import com.pulumi.alicloud.vpc.Switch;
import com.pulumi.alicloud.vpc.SwitchArgs;
import com.pulumi.alicloud.ecs.SecurityGroup;
import com.pulumi.alicloud.ecs.SecurityGroupArgs;
import com.pulumi.alicloud.kms.Key;
import com.pulumi.alicloud.kms.KeyArgs;
import com.pulumi.alicloud.ecs.Instance;
import com.pulumi.alicloud.ecs.InstanceArgs;
import com.pulumi.alicloud.ecs.inputs.InstanceDataDiskArgs;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Map;
import java.io.File;
import java.nio.file.Files;
import java.nio.file.Paths;

public class App {
    public static void main(String[] args) {
        Pulumi.run(App::stack);
    }

    public static void stack(Context ctx) {
        final var config = ctx.config();
        final var name = config.get("name").orElse("terraform-example");
        final var default = AlicloudFunctions.getZones(GetZonesArgs.builder()
            .availableDiskCategory("cloud_essd")
            .availableResourceCreation("VSwitch")
            .build());

        // Create a new ECS instance for VPC
        var vpc = new Network("vpc", NetworkArgs.builder()
            .vpcName(name)
            .cidrBlock("172.16.0.0/16")
            .build());

        var vswitch = new Switch("vswitch", SwitchArgs.builder()
            .vpcId(vpc.id())
            .cidrBlock("172.16.0.0/24")
            .zoneId(default_.zones()[0].id())
            .vswitchName(name)
            .build());

        // Create a new Security in a VPC
        var group = new SecurityGroup("group", SecurityGroupArgs.builder()
            .name(name)
            .description("foo")
            .vpcId(vpc.id())
            .build());

        // Create a kms to encrypt the disk
        var key = new Key("key", KeyArgs.builder()
            .description("Hello KMS")
            .pendingWindowInDays(7)
            .status("Enabled")
            .build());

        var instance = new Instance("instance", InstanceArgs.builder()
            .availabilityZone(default_.zones()[0].id())
            .securityGroups(group.stream().map(element -> element.id()).collect(toList()))
            .instanceType("ecs.n4.large")
            .systemDiskCategory("cloud_essd")
            .systemDiskName(name)
            .systemDiskDescription("system_disk_description")
            .imageId("ubuntu_22_04_x64_20G_alibase_20260828.vhd")
            .instanceName(name)
            .vswitchId(vswitch.id())
            .internetMaxBandwidthOut(10)
            .dataDisks(InstanceDataDiskArgs.builder()
                .name("data-disk")
                .size(20)
                .category("cloud_essd")
                .description("disk-description")
                .encrypted(true)
                .kmsKeyId(key.id())
                .build())
            .build());

    }
}
```

{{% /choosable %}}
{{% choosable language hcl %}}
```hcl
terraform {
  required_providers {
    alicloud = {
      source = "pulumi/alicloud"
    }
  }
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "VSwitch"
}

# Create a new ECS instance for VPC
resource "alicloud_vpc_network" "vpc" {
  lifecycle {
    create_before_destroy = true
  }
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vpc_switch" "vswitch" {
  lifecycle {
    create_before_destroy = true
  }
  vpc_id       = alicloud_vpc_network.vpc.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = var.name
}
# Create a new Security in a VPC
resource "alicloud_ecs_security_group" "group" {
  lifecycle {
    create_before_destroy = true
  }
  name        = var.name
  description = "foo"
  vpc_id      = alicloud_vpc_network.vpc.id
}
# Create a kms to encrypt the disk
resource "alicloud_kms_key" "key" {
  lifecycle {
    create_before_destroy = true
  }
  description            = "Hello KMS"
  pending_window_in_days = 7
  status                 = "Enabled"
}
resource "alicloud_ecs_instance" "instance" {
  lifecycle {
    create_before_destroy = true
  }
  availability_zone          = data.alicloud_zones.default.zones[0].id
  security_groups            = alicloud_ecs_security_group.group[*].id
  instance_type              = "ecs.n4.large"
  system_disk_category       = "cloud_essd"
  system_disk_name           = var.name
  system_disk_description    = "system_disk_description"
  image_id                   = "ubuntu_22_04_x64_20G_alibase_20260828.vhd"
  instance_name              = var.name
  vswitch_id                 = alicloud_vpc_switch.vswitch.id
  internet_max_bandwidth_out = 10
  data_disks {
    name        = "data-disk"
    size        = 20
    category    = "cloud_essd"
    description = "disk-description"
    encrypted   = true
    kms_key_id  = alicloud_kms_key.key.id
  }
}
variable "name" {
  type    = string
  default = "terraform-example"
}
```

{{% /choosable %}}
{{< /chooser >}}
## Authentication

The Alicloud provider accepts several ways to enter credentials for authentication.
The following methods are supported, in this order, and explained below:

* Static credentials
* Environment variables
* Shared credentials/configuration file
* ECS Instance Role
* Assuming A RAM Role
* Assuming A RAM Role With OIDC
* Sidecar Credentials
### Static credentials

Static credentials can be provided by adding `accessKey`, `secretKey` and `region` in-line in the
alicloud provider configuration:

Usage:

```bash
pulumi config set alicloud:accessKey <access_key>
pulumi config set alicloud:secretKey <secret_key>
pulumi config set alicloud:region <region>
```
### Environment variables

You can provide your credentials via `ALIBABA_CLOUD_ACCESS_KEY_ID`, `ALIBABA_CLOUD_ACCESS_KEY_SECRET` and optionally
`ALIBABA_CLOUD_SECURITY_TOKEN` environment variables. The Region can be set using the `ALIBABA_CLOUD_REGION` environment variables.

Usage:

```shell
$ export ALIBABA_CLOUD_ACCESS_KEY_ID="<Your-Access-Key-ID>"
$ export ALIBABA_CLOUD_ACCESS_KEY_SECRET="<Your-Access-Key-Secret>"
$ export ALIBABA_CLOUD_REGION="cn-beijing"
$ pulumi preview
```
### Shared Credentials File

You can use an [Alibaba Cloud credentials or configuration file](https://www.alibabacloud.com/help/doc-detail/110341.htm) to specify your credentials.
The default location is `$HOME/.aliyun/config.json` on Linux and macOS, or `"%USERPROFILE%\.aliyun/config.json"` on Windows.
You can optionally specify a different location in the Pulumi configuration by providing the `sharedCredentialsFile` argument
or using the `ALIBABA_CLOUD_CREDENTIALS_FILE` environment variable.
This method also supports a `profile` configuration and matching `ALIBABA_CLOUD_PROFILE` environment variable:

Usage:

```bash
pulumi config set alicloud:region cn-hangzhou
pulumi config set alicloud:sharedCredentialsFile /Users/tf_user/.aliyun/creds
pulumi config set alicloud:profile customprofile
```
### ECS Instance Role

If you're running Pulumi from an ECS instance with RAM Instance using RAM Role,
Pulumi will just access
the metadata URL: `http://100.100.100.200/latest/meta-data/ram/security-credentials/<ecs_role_name>`
to obtain the STS credential.
Refer to details [Access other Cloud Product APIs by the Instance RAM Role](https://www.alibabacloud.com/help/doc-detail/54579.htm).

This is a preferred approach over any other when running in ECS as you can avoid
hard coding credentials. Instead, these are leased on-the-fly by Pulumi
which reduces the chance of leakage.

The ECS Instance Role can be set using the `ALIBABA_CLOUD_ECS_METADATA` environment variables.

Usage:

```bash
pulumi config set alicloud:ecsRoleName pulumi-provider-alicloud
pulumi config set alicloud:region <region>
```
### Assuming A RAM Role

If provided with a role ARN, Pulumi will attempt to assume this role using the supplied credentials.
The role arn can be set using the `ALIBABA_CLOUD_ROLE_ARN` environment variables,
and the role session name using the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variables.

Usage:

```bash
pulumi config set alicloud:accessKey '<One-AccessKeyId-With-AssumeRole-Policy>'
pulumi config set alicloud:secretKey '<One-AccessKeySecret-With-AssumeRole-Policy>'
pulumi config set --path 'alicloud:assumeRoles[0].roleArn' acs:ram::ACCOUNT_ID:role/ROLE_NAME
pulumi config set --path 'alicloud:assumeRoles[0].policy' 'Policy Content'
pulumi config set --path 'alicloud:assumeRoles[0].sessionName' 'A Role Session Name'
pulumi config set --path 'alicloud:assumeRoles[0].sessionExpiration' 999
```
#### Chained Role Assumption

Multiple `assumeRole` blocks may be declared, and their order matters: the
first block is the primary role assumption as above, and every following block
is an additional hop. Each hop assumes its role using the session credentials
produced by the previous hop, so the provider finally operates with the
credentials of the last role. A single block keeps exactly the previous
behavior.

```bash
pulumi config set alicloud:accessKey '<One-AccessKeyId-With-AssumeRole-Policy>'
pulumi config set alicloud:secretKey '<One-AccessKeySecret-With-AssumeRole-Policy>'
pulumi config set --path 'alicloud:assumeRoles[0].roleArn' acs:ram::ACCOUNT_ID:role/FIRST_ROLE_NAME
pulumi config set --path 'alicloud:assumeRoles[0].sessionName' first-hop
pulumi config set --path 'alicloud:assumeRoles[0].sessionExpiration' 3600
pulumi config set --path 'alicloud:assumeRoles[1].roleArn' acs:ram::ANOTHER_ACCOUNT_ID:role/SECOND_ROLE_NAME
pulumi config set --path 'alicloud:assumeRoles[1].sessionName' second-hop
pulumi config set --path 'alicloud:assumeRoles[1].sessionExpiration' 3600
```

The second role must allow the first role to assume it. The environment
fallbacks (`ALICLOUD_ASSUME_ROLE_ARN` / `ALIBABA_CLOUD_ROLE_ARN` and
`ALICLOUD_ASSUME_ROLE_SESSION_NAME` / `ALIBABA_CLOUD_ROLE_SESSION_NAME`)
apply to the first block only, and only when the corresponding attribute is
omitted; they never fill a chained block. An explicitly empty `roleArn` in
the first block still means "do not perform role switching" and is not
replaced by the environment value, while a first block that omits
`roleArn` without any fallback is rejected. Every chained block must
declare its own `roleArn`; a chained block that omits it is rejected with
an error instead of silently re-assuming the primary role. A chained block
that omits `sessionName` uses `pulumi`, and its session expiration
defaults to 3600 seconds. The
`ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION` environment variable and the
profile's `expiredSeconds` are not applied to chained hops either.

When you declare two or more blocks, Pulumi must know all configured
values (`roleArn`, `sessionName`, `policy`, `externalId`, and
`sessionExpiration`) for every hop, including the first, when it configures
the provider. The provider resolves at most ten `assumeRole` blocks.

Chained `assumeRole` blocks require long-lived (static accessKey /
secret_key) base credentials. Declaring chained blocks together with
`ecsRoleName`, `assumeRoleWithOidc`, a profile session or an explicit
`securityToken` is rejected: the base session would expire before the chain
can be re-resolved. When a long-running apply outlives the final session,
the provider re-resolves the whole chain from the static credentials of the
primary hop, so earlier hops do not need to outlive the final one. The
session expiration of every hop is requested when the underlying credentials
library issues the AssumeRole call; the library rejects values below 900
seconds when the hop credential is built, and STS rejects values above the
role's maximum session duration.

Every hop of a chain shares the same HTTP timeouts for its STS calls. They
follow the provider-level `clientConnectTimeout` / `clientReadTimeout`
values, which default to 60 seconds; when either is explicitly configured as
0, the chain uses a 10-second default for that timeout instead, so a stalled
STS endpoint fails the chain fast. A single (unchained) `assumeRole` block
keeps the previous no-default behavior.
### Assuming A RAM Role With OIDC

If provided with a role ARN and a token from a service account OpenID Connect (OIDC),
the Alibaba Cloud Provider will attempt to assume this role using the supplied credentials.

> **NOTE:** Assuming-Role-With-OIDC is a no-AK auth type, and there is no need setting accessKey and secretKey while using it.

Usage:

```bash
pulumi config set --path 'alicloud:assumeRoleWithOidc.oidcProviderArn' acs:ram::ACCOUNT_ID:oidc-provider/ROLE_NAME
pulumi config set --path 'alicloud:assumeRoleWithOidc.roleArn' acs:ram::ACCOUNT_ID:role/ROLE_NAME
pulumi config set --path 'alicloud:assumeRoleWithOidc.oidcTokenFile' /Users/tf_user/secrets/rrsa-tokens/token
pulumi config set --path 'alicloud:assumeRoleWithOidc.roleSessionName' 'A Role Session Name'
```
### Sidecar Credentials

You can deploy a sidecar to storage alibaba cloud credentials.
Then, you can optionally specify a credentials URI in the Pulumi configuration by providing the `credentialsUri` argument
or using the `ALIBABA_CLOUD_CREDENTIALS_URI` environment variable to get the credentials automatically.
The Sidecar Credentials is available since v1.141.0.

Usage:

```bash
pulumi config set alicloud:region cn-hangzhou
pulumi config set alicloud:credentialsUri '<Your-Credential-URI>'
```
### Using an External Credentials Process

To use an external process to source credentials, the process must be configured in a named profile, including the default profile.
The profile is configured in a shared configuration file. For information on how to configure external access credentials, please refer to the [Alibaba Cloud CLI documentation](https://www.alibabacloud.com/help/en/cli/configure-credentials).

Usage:

```bash
pulumi config set alicloud:region cn-hangzhou
pulumi config set alicloud:sharedCredentialsFile '~/.aliyun/config.json'
pulumi config set alicloud:profile ExternalProfile
```
### Custom Product Sign Version

Use the `signVersion` block to configure request signing for a provider instance. Set `default = "v4"` for an EO provider instance with the station's product endpoints and physical signing region. A separate public cloud provider instance can keep its existing signing behavior by omitting this setting. Product-specific values take precedence.

Usage:

```bash
pulumi config set alicloud:region cn-hangzhou
pulumi config set --path 'alicloud:signVersion.oss' v4
pulumi config set --path 'alicloud:signVersion.sls' v4
```
### Network Proxy

The provider does not offer a proxy argument in the provider configuration. Instead, it honors the standard proxy environment variables for all Alibaba Cloud API calls:

* `HTTPS_PROXY` (or `httpsProxy`) - the proxy used for API calls when the provider `protocol` is `HTTPS` (the default).
* `HTTP_PROXY` (or `httpProxy`) - the proxy used for API calls when `protocol = "HTTP"` is set in the provider configuration.
* `NO_PROXY` (or `noProxy`) - a comma-separated list of hosts or domain suffixes (for example `.aliyuncs.com`) that bypass the proxy.

Usage:

```shell
$ export HTTPS_PROXY="http://proxy.example.com:3128"
$ export NO_PROXY="localhost,.internal.example.com"
```

Note: these variables control the provider's API calls only. The Pulumi state backend (for example `backend "oss"`) is handled by Pulumi core, not by the provider.
## Configuration Reference

In addition to generic `provider` arguments
(e.g. `alias` and `version`), the following arguments are supported in the Alibaba Cloud
provider configuration:

* `accessKey` - Alibaba Cloud access key. Required when using static credentials.
  Can also be set with the `ALIBABA_CLOUD_ACCESS_KEY_ID` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `secretKey`.
  Environment variable `ALICLOUD_ACCESS_KEY` and `ALIBABACLOUD_ACCESS_KEY_ID` have been deprecated since v1.228.0.

* `secretKey` - Alibaba Cloud secret key. Required when using static credentials.
  Can also be set with the `ALIBABA_CLOUD_ACCESS_KEY_SECRET` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `accessKey`.
  Environment variable `ALICLOUD_SECRET_KEY` and `ALIBABACLOUD_ACCESS_KEY_SECRET` have been deprecated since v1.228.0.

* `securityToken` - Alibaba Cloud [Security Token Service](https://www.alibabacloud.com/help/en/ram/product-overview/what-is-sts).
  Can also be set with the `ALIBABA_CLOUD_SECURITY_TOKEN` environment variable since v1.228.0,
  or via a shared credentials file if profile is specified. See also `accessKey`.
  Environment variable `ALICLOUD_SECURITY_TOKEN` and `ALIBABACLOUD_SECURITY_TOKEN` have been deprecated since v1.228.0.

* `ecsRoleName` - The RAM Role Name attached on a ECS instance for API operations.
  Can also be set with the `ALIBABA_CLOUD_ECS_METADATA` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ECS_ROLE_NAME` has been deprecated since v1.228.0.

* `region` - Alibaba Cloud region. No default value.
  Can also be set with the `ALIBABA_CLOUD_REGION` environment variable since v1.228.0.
  Environment variable `ALICLOUD_REGION` has been deprecated since v1.228.0.

* `accountId` - (Optional) Alibaba Cloud Account ID. It is used by the Function Compute service and to connect router interfaces.
  If not provided, the provider will attempt to retrieve it automatically with [STS GetCallerIdentity](https://www.alibabacloud.com/help/doc-detail/43767.htm).
  Can also be set with the `ALIBABA_CLOUD_ACCOUNT_ID` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ACCOUNT_ID` has been deprecated since v1.228.0.

* `accountType` - (Optional, Available since v1.240.0) Alibaba Cloud Account Type.
  It used to indicate caller identity's account type. Can also be set with the `ALIBABA_CLOUD_ACCOUNT_TYPE` environment variable. Valid values:
  - `Domestic`(Default): China-Site Account.
  - `International`: International-Site Account.

* `sharedCredentialsFile` - (Optional, Available since v1.49.0) This is the path to the shared credentials file.
  Can also be set with the `ALIBABA_CLOUD_CREDENTIALS_FILE` environment variable since v1.228.0.
  Environment variable `ALICLOUD_SHARED_CREDENTIALS_FILE` has been deprecated since v1.228.0.
  If this is not set and `profile` is specified, "~/.aliyun/config.json" will be used.

* `profile` - (Optional, Available since v1.49.0) This is the Alibaba Cloud profile name as set in the shared credentials file.
  Can also be set with the `ALIBABA_CLOUD_PROFILE` environment variable since v1.228.0.
  Environment variable `ALICLOUD_PROFILE` has been deprecated since v1.228.0.

* `assumeRole` - (Optional) One or more `assumeRole` blocks, assumed in declaration order. A single block keeps the historical behavior.

* `assumeRoleWithOidc` - (Optional, Available since v1.220.0) Configuration block for assuming an RAM role using an OIDC. See the `assumeRoleWithOidc` section below. Only one `assumeRoleWithOidc` block may be in the configuration.

* `credentialsUri` - (Optional, Available since v1.141.0) The URI of sidecar credentials service.
  Can also be set with the `ALIBABA_CLOUD_CREDENTIALS_URI` environment variable since v1.228.0.
  Environment variable `ALICLOUD_CREDENTIALS_URI` has been deprecated since v1.228.0.
  The provider requests this URI again before the returned STS token expires, so a rotating sidecar
  keeps a long-running apply authenticated. The refresh relies on the response carrying an RFC3339
  `Expiration` field; without it the credentials are read once at provider configuration.

* `endpoints` - (Optional) An `endpoints` block to support custom endpoints.

* `signVersion` - (Optional, Available since v1.215.0) A `signVersion` block to specify default and product-specific request signing. Only one block may be configured per provider instance.

* `skipRegionValidation` - (Optional, Available since v1.52.0) Skip static validation of region ID. Used by users of alternative AlibabaCloud-like APIs or users w/ access to regions that are not public (yet).
  Can also be set with the `ALICLOUD_SKIP_REGION_VALIDATION` environment variable since v1.287.0.

* `features` - (Optional, Available since v1.289.0) A `features` block that changes how certain resources behave. Only one `features` block may be in the configuration.

* `configurationSource` - (Optional, Available since v1.56.0) Use a string to mark a configuration file source, like `pulumi-alicloud-modules/pulumi-alicloud-ecs-instance` or `pulumi-provider-alicloud/examples/vpc`.
  The length should not more than 1024(Before 1.283.0, it should not more than 128. Before 1.207.2, it should not more than 64). Since the version 1.145.0, it supports to be set by environment variable `TF_APPEND_USER_AGENT`. See `Custom User-Agent Information`.

* `protocol` - (Optional, Available since v1.72.0) The Protocol of used by API request. Valid values: `HTTP` and `HTTPS`. Default to `HTTPS`.

* `clientReadTimeout` - (Optional, Available since v1.125.0) The maximum timeout in millisecond second of the client read request. Default to `60000`. The value must be non-negative.

* `clientConnectTimeout` - (Optional, Available since v1.125.0) The maximum timeout in millisecond second of the client connection server. Default to `60000`. The value must be non-negative.

* `maxRetryTimeout` - (Optional, Available since v1.183.0) The maximum retry timeout in second of the request. Default to `0`.

* `sourceIp` - (Optional, Available since v1.104.0) The source IP for the assume role invoking. Can also be set with the `ALIBABA_CLOUD_SOURCE_IP` or `ALICLOUD_SOURCE_IP` environment variable.

* `secureTransport` - (Optional, Available since v1.136.0) The security transport for the assume role invoking. Can also be set with the `ALIBABA_CLOUD_SECURE_TRANSPORT` or `ALICLOUD_SECURE_TRANSPORT` environment variable.

---
### `assumeRole`

The provider accepts multiple `assumeRole` blocks, and the declaration order
matters: the first block is the primary role assumption, and every following
block is a chained hop assumed with the session credentials produced by the
previous hop. See Chained Role Assumption above.
A configuration with a single block keeps the historical behavior: the
environment fallbacks apply when `roleArn` / `sessionName` are omitted, the
session name defaults to `pulumi`, and an explicitly empty `roleArn`
disables role switching. Omitting `roleArn` without any fallback is
rejected.

With a single block, `roleArn` can reference a role created in the same
apply, for example `roleArn = alicloud_ram_role.example.arn`. Until the
ARN is known, plan-time reads use the existing credentials. If the ARN is
known, the provider assumes that role with the arguments available during
planning. Make session policies available at plan time if they must restrict
those reads. Pulumi supplies the resolved values at apply. Use
`dependsOn` to defer a function that needs the new role or its policy
attachment.

* `roleArn` - (Optional) The ARN of the role to assume. If ARN is set to an empty string, it does not perform role switching.
  Can be set with the `ALIBABA_CLOUD_ROLE_ARN` environment variable since v1.228.0 when the attribute is omitted;
  `ALICLOUD_ASSUME_ROLE_ARN` is its deprecated synonym since v1.228.0.
  Pulumi executes configuration on account with provided credentials.
  These fallbacks apply to the first block only: every chained block must declare a non-empty
  `roleArn` of its own, known at configure time, and a first block that omits `roleArn` without
  any fallback is rejected.

* `policy` - (Optional) A more restrictive policy to apply to the temporary credentials. This gives you a way to further restrict the permissions for the resulting temporary
  security credentials. You cannot use the passed policy to grant permissions that are in excess of those allowed by the access policy of the role that is being assumed.

* `sessionName` - (Optional) The session name to use when assuming the role. If omitted, `pulumi` is passed to the AssumeRole call as session name.
  Can also be set with the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variable since v1.228.0.
  Environment variable `ALICLOUD_ASSUME_ROLE_SESSION_NAME` has been deprecated since v1.228.0.
  Both environment variables apply to the first block only and only when `sessionName` is omitted; a chained block that omits `sessionName` uses `pulumi`.

* `sessionExpiration` - (Optional) The time after which the established session for assuming role expires. Valid value range: [900-43200] seconds. Default to `3600` (in this case Alicloud use own default value). It supports environment variable `ALICLOUD_ASSUME_ROLE_SESSION_EXPIRATION`, which applies to the first block only.

* `externalId` - (Optional, Available since v1.207.1) The external ID of the RAM role.
  This parameter is provided by an external party and is used to prevent the confused deputy problem.
  The value must be 2 to 1,224 characters in length and can contain letters, digits, and the following special characters:`= , . @ : / - _`.

---
### `assumeRoleWithOidc`

The `assumeRoleWithOidc` configuration block supports the following arguments:

* `oidcProviderArn` - (Required) ARN of the OIDC IdP. Can also be set with the `ALIBABA_CLOUD_OIDC_PROVIDER_ARN` environment variable.
* `roleArn` - (Required) ARN of the RAM Role to assume. Can also be set with the `ALIBABA_CLOUD_ROLE_ARN` environment variable.
* `oidcToken` - (Optional) Value of a RRSA security token from an OIDC Idp. One of `oidcToken` or `oidcTokenFile` is required.
  Can also be set with the `ALIBABA_CLOUD_OIDC_TOKEN` environment variable.
  The token is exchanged for an STS token only once during provider configuration and is not refreshed afterwards;
  an apply that runs longer than the resulting STS session fails with `InvalidSecurityToken.Expired`. Prefer `oidcTokenFile` for long applies.
* `oidcTokenFile` - (Optional) File containing a RRSA security token from an OIDC. One of `oidcTokenFile` or `oidcToken` is required.
  Can also be set with the `ALIBABA_CLOUD_OIDC_TOKEN_FILE` environment variable.
  The file is re-read and the role is re-assumed whenever the STS session is about to expire, so applies longer than one session are supported
  as long as the file keeps containing a valid OIDC token.
* `roleSessionName` - (Optional) The session name to use when assuming the role. If omitted, `pulumi` is passed to the AssumeRoleWithOIDC call as session name.
  Can also be set with the `ALIBABA_CLOUD_ROLE_SESSION_NAME` environment variable.
* `sessionExpiration` - (Optional) The validity period of the STS token. Unit: seconds. Valid value range: 900 to 3600. Default value: `3600`.
* `policy` - (Optional) The policy that specifies the permissions of the returned STS token. You can use this parameter to grant the STS token fewer permissions than the permissions granted to the RAM role.
### `signVersion`

The `signVersion` configuration block applies to one provider instance. See Custom Product Sign Version for an example.

* `default` - (Optional) Set to `v4` to sign supported API requests with V4 using the configured physical region. Set the product endpoints for your EO station. For regions outside the built-in region list, use `skipRegionValidation = true`. Omitting this setting preserves existing signing behavior. Explicit `oss`, `sls` and `mns` settings override the default for their respective products. The `alicloud_fc_*` resources and functions built on the FC 1.0 client are signed with V4 as well. Calls that still use a legacy SDK send its original signature to the endpoint. An endpoint that requires V4 can reject those calls.

* `oss` - (Optional) The signature version used by the OSS SDK client. Valid values: `v1`, `v4`. Starting from v1.278.0, the default value is changed from `v1` to `v4`; in earlier versions the default was `v1`. Set this field to `v1` explicitly if you need to keep using the legacy signature.

  > **NOTE:** `v2` is no longer accepted starting from v1.278.0; the value will be treated as the default and the client will fall back to `v4`.

* `sls` - (Optional) The signature version used by the SLS (Log Service) SDK client. Valid values: `v1`, `v4`. Defaults to `v1`. Full v4 signature support across all `alicloud_sls_*` / `alicloud_log_*` resources is available since v1.276.0.

* `mns` - (Optional) The signature version used by the MNS message queue data plane requests. Valid values: `v1`, `v4`. Defaults to `v1`; setting `default = "v4"` (without an explicit `mns = "v1"`) signs the queue, topic, subscription and account-level (OpenService) operations of the deprecated `alicloud_mns_*` resources and functions with V4. The `mns` (or `mnsEndpoint`) endpoint and the provider `region` are used as the data plane endpoint and the physical signing region.

* `ecs` - (Optional) Overrides `default` for the ECS calls this provider makes (including the `alicloud.getRegions` function). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

* `cms` - (Optional) Overrides `default` for the CMS (Cloud Monitor) calls this provider makes (alarm contacts, contact groups and site monitors). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

* `nas` - (Optional) Overrides `default` for the NAS calls this provider makes (including the open-service call of the `alicloud.nas.getService` function). Valid values: `v1`, `v4`. Takes effect only when `default = "v4"`; with any other default the legacy `v1` signature is used.

  > **NOTE:** Unlike `oss` and `sls`, the `ecs`, `cms` and `nas` keys reject any other value at plan time — a misspelled version would otherwise silently fall back to the default signing path instead of the intended override.

* `ots` - (Optional) The signature version used by the OTS (Tablestore) request paths: the control plane, the REST data plane, the table client, and the tunnel client. Set `default = "v4"` to enable V4; set `ots = "v1"` to keep OTS on its legacy signature under that default. An explicit `ots = "v4"` requires `default = "v4"`. Valid values: `v1`, `v4`. Defaults to `v1`. Under `v4` the instance endpoint set in the `endpoints` block (`ots` key) or the deprecated `otsEndpoint` argument is also used for the REST data plane.

* `vpc` - (Optional) Overrides `default` for VPC requests, including cross-product VPC lookups. Set `v1` to keep legacy signing when `default = "v4"`, or `v4` to use V4. Other values fail validation.
### `features`

The `features` configuration block groups the arguments that change how a resource behaves, as opposed to which account, region or endpoint the provider talks to. Every argument in it is optional, so leaving the block out keeps the provider's default behavior. The arguments of this block have no environment variable equivalent, and can only be set in the provider configuration.

```bash
pulumi config set --path 'alicloud:features.ecsInstance.replaceOnImageUpdate' true
```

The following configuration inputs are supported:

* `ecsInstance` - (Optional) An `ecsInstance` block that changes how the `alicloud.ecs.Instance` resource behaves. Only one `ecsInstance` block may be in the configuration.
### `features-ecs_instance`

The `ecsInstance` configuration block applies to the alicloud.ecs.Instance resource only. The following configuration inputs are supported:

* `replaceOnImageUpdate` - (Optional) Whether a change to `imageId` is planned as a replacement of the instance instead of an in-place update. Default value: `false`. Valid values:
  - `false`: The instance is stopped if it is running, its system disk is replaced with a new one created from the new image, and the instance is started again. It keeps its ID, its private IP address and its data disks, and `pulumi preview` reports an in-place update.
  - `true`: The existing instance is destroyed and a new one is created from the new image, and `pulumi preview` reports `forces replacement`.

  > **NOTE:** The system disk is created anew from the image either way, so its data never survives an `imageId` change. Setting this argument to `true` gives up the instance ID, the private IP address and the data disks as well, and requires the instance to be destroyable: a `preventDestroy` lifecycle rule turns the planned replacement into an error, the provider refuses to destroy an instance whose `instanceChargeType` is `PrePaid` unless `forceDelete` is `true`, and ECS rejects the deletion itself while `deletionProtection` is `true`.

  > **NOTE:** A new `imageId` that is not known until apply time, because it is read from a resource or a function that has yet to be created, is applied in place: `pulumi preview` cannot report a replacement for a value it does not have. Run `pulumi up` again after the new image exists to get the replacement.
### `endpoints`

> **NOTE:** Due to certain API restrictions, the endpoints pointing to the area should be consistent with the `regionId`.

* `ecs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ECS endpoints.

* `rds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RDS endpoints.

* `slb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom SLB endpoints.

* `vpc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom VPC and VPN endpoints.

* `ess` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Autoscaling endpoints.

* `oss` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom OSS endpoints.

* `ons` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Ons endpoints.

* `alikafka` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom AliKafka endpoints.

* `dns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DNS endpoints.

* `ram` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom RAM endpoints.

* `cs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Service endpoints.

* `cr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Container Registry endpoints.

* `cdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CDN endpoints.

* `kms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom KMS endpoints.

* `ots` - (Optional) Use this to override the endpoint of the Table Store data requests. The endpoint is used exactly as given, so a custom DNS, CNAME, or reverse proxy endpoint such as `ots-proxy.example.com:8443/api` keeps its scheme, port, and path and is not modified; an endpoint that already addresses one instance must simply point at that instance. Two forms identify a shared regional host and are expanded for each instance instead: an endpoint containing the `{instance}` placeholder, so `https://{instance}.ots.example.com:8443/api` is used as `https://myinstance.ots.example.com:8443/api` for the instance `myinstance`, and the official regional shared host `{region}.ots.aliyuncs.com`, so `cn-hangzhou.ots.aliyuncs.com` is used as `myinstance.cn-hangzhou.ots.aliyuncs.com`. When this is not set, the endpoint is resolved from the `OTS_ENDPOINT` environment variable or the local endpoint file, and falls back to `{instance}.{region}.ots.aliyuncs.com` when neither provides one. Use `otsOpenapi` to override the OTS openapi endpoint. Without it, the VPC attachment calls of `alicloud.ots.InstanceAttachment` fall back to this endpoint, and the instance lifecycle calls also fall back to it whenever it names a custom site and they sign with V4 (`signVersion` default `v4` with `ots` not overridden to `v1`; the legacy V1 chain has no such fallback), so a private deployment whose openapi is reachable only through the site keeps working with only `ots` set; the two shared regional host forms described above — the `{instance}` template and the official regional shared host — address the data plane only, so they do not move the openapi, which keeps resolving its default `tablestore.{region}.aliyuncs.com` host. Set `otsOpenapi` to move all instance openapi calls to one host. When this endpoint is used as the OTS openapi fallback, only the host and an optional port are accepted, so path, query, fragment, and userinfo components are rejected with an error.

* `otsOpenapi` - (Optional) Use this to override the endpoint of the OTS openapi requests, which are published under the `tablestore` product code. It's typically used to connect to custom Table Store openapi endpoints. Only the host and an optional port are used, so a URL scheme is ignored, path, query, fragment, and userinfo components are rejected with an error, and an IPv4 or IPv6 endpoint is used unchanged without any instance name prefix. The same host-only rule applies when the endpoint is resolved from the `OTS_ENDPOINT` or `TABLESTORE_ENDPOINT` environment variables, the local endpoint file, or the `ots` endpoint fallback, so those components are rejected there as well. The Table Store data requests use the `ots` endpoint instead.

* `cms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud Monitor endpoints.

* `pvtz` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Private Zone endpoints.

* `sts` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom STS endpoints.

* `log` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Log Service endpoints.

* `drds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DRDS endpoints.

* `dds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MongoDB endpoints.

* `gpdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom GPDB endpoints.

* `kvstore` - (Optional, Deprecated) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `rKvstore` instead; this value still takes effect through the `rKvstore` fallback when `rKvstore` and `redisa` are not set.

* `polardb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom PolarDB endpoints.

* `fc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Function Computing endpoints.

* `apigateway` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Api Gateway endpoints.

* `datahub` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Datahub endpoints.

* `mns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom MNS endpoints.

* `location` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Location Service endpoints.

* `elasticsearch` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elasticsearch endpoints.

* `nas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom nas Service endpoints.

* `actiontrail` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom actiontrail Service endpoints.

* `bssopenapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom BSSOPENAPI endpoints.

* `ddoscoo` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Anti-DDoS Pro (DdosCoo) endpoints.

* `ddosbgp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Anti-DDoS Pro (DdosBgp) endpoints.

* `emr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom E-MapReduce (EMR) endpoints.

* `cas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CAS endpoints.

* `market` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Market endpoints.

* `adb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom AnalyticDB for MySQL (ADB) endpoints.

* `cbn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom CEN endpoints.

* `maxcompute` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Max Compute endpoints.

* `dmsEnterprise` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DMS Enterprise endpoints.

* `cddc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ApsaraDB for MyBase endpoints.

* `ehpc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elastic High Performance Computing endpoints.

* `hitsdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Lindorm endpoints.

* `sddp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Security Center endpoints.

* `sas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Security Center endpoints.

* `dts` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Transmission endpoints.

* `ens` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ens endpoints.

* `alidfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Apsara File Storage for HDFS endpoints.

* `arms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Application Real-Time Monitoring Service endpoints.

* `bastionhost` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Bastion Host endpoints.

* `waf` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Web Application Firewall endpoints.

* `alb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Application Load Balancer endpoints.

* `hbr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Hybrid Backup Recovery endpoints.

* `dataworkspublic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Data Works endpoints.

* `cloudfw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud Firewall endpoints.

* `dm` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Direct Mail endpoints.

* `eais` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Elastic Accelerated Computing Instances endpoints.

* `dg` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Database Gateway endpoints.

* `imm` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Intelligent Media Management endpoints.

* `iot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Internet of Things endpoints.

* `vod` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom VOD endpoints.

* `gds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Graph Database endpoints.

* `swas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Simple Application Server endpoints.

* `opensearch` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Open Search endpoints.

* `clickhouse` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Click House endpoints.

* `vs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Video Surveillance System endpoints.

* `quickbi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Quick BI endpoints.

* `cloudsso` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Cloud SSO endpoints.

* `edas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom EDAS endpoints.

* `dmsenterprise` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom DMS Enterprise endpoints.

* `servicemesh` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom Service Mesh endpoints.

* `computenest` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom computenest endpoints.

* `beebot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom beebot endpoints.

* `chatbot` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom chatbot endpoints.

* `eflo` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eflo endpoints.

* `efloController` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom efloctrl endpoints.

* `efloCnp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `efloCnp` endpoints.

* `srvcatalog` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom srvcatalog endpoints.

* `servicecatalog` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom servicecatalog endpoints.

* `cloudfirewall` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudfirewall endpoints.

* `das` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom das endpoints.

* `bpstudio` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom bpstudio endpoints.

* `ebs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ebs endpoints.

* `nlb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom nlb endpoints.

* `cbs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cbs endpoints.

* `dbs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dbs endpoints.

* `vpcpeer` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vpcpeer endpoints.

* `dysms` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dysms endpoints.

* `dysmsapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dysmsapi endpoints.

* `edasschedulerx` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edasschedulerx endpoints.

* `schedulerx2` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom schedulerx2 endpoints.

* `ehs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ehs endpoints.

* `tag` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom tag endpoints.

* `ddosbasic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ddosbasic endpoints.

* `antiddosPublic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `antiddosPublic` endpoints.

* `smartag` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom smartag endpoints.

* `oceanbase` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oceanbase endpoints.

* `oceanbasepro` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oceanbasepro endpoints.

* `gaplus` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gaplus endpoints.

* `edsuser` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom edsuser endpoints.

* `edsUser` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `edsUser` endpoints.

* `acr` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom acr endpoints.

* `imp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom imp endpoints.

* `cloudauth` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudauth endpoints.

* `mhub` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mhub endpoints.

* `quickbiPublic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `quickbiPublic` endpoints.

* `gdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gdb endpoints.

* `dbfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dbfs endpoints.

* `devopsrdc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom devopsrdc endpoints.

* `swasOpen` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `swasOpen` endpoints.

* `selectdb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom selectdb endpoints.

* `dfs` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dfs endpoints.

* `mscopensubscription` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mscopensubscription endpoints.

* `dataworksPublic` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `dataworksPublic` endpoints.

* `hcsSgw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `hcsSgw` endpoints.

* `cloudphone` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudphone endpoints.

* `redisa` - (Optional, Deprecated) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. Deprecated: use `rKvstore` instead; this value still takes effect through the `rKvstore` fallback when `rKvstore` is not set.

* `gwsecd` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gwsecd endpoints.

* `ecd` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ecd endpoints.

* `scdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom scdn endpoints.

* `serverless` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom serverless endpoints.

* `sae` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sae endpoints.

* `amqp` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom amqp endpoints.

* `onsproxy` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom onsproxy endpoints.

* `cds` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cds endpoints.

* `eventbridge` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `eventbridgeShare` endpoints.

* `sgw` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom sgw endpoints.

* `quotas` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom quotas endpoints.

* `ims` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ims endpoints.

* `brainIndustrial` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `brainIndustrial` endpoints.

* `ressharing` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ressharing endpoints.

* `resourcesharing` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcesharing endpoints.

* `ga` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ga endpoints.

* `privatelink` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom privatelink endpoints.

* `eipanycast` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eipanycast endpoints.

* `fnf` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom fnf endpoints.

* `ros` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom ros endpoints.

* `rKvstore` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom R-KVStore endpoints. The deprecated `kvstore` and `redisa` keys are accepted aliases with lower precedence.

* `config` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom config endpoints.

* `dcdn` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom dcdn endpoints.

* `mse` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom mse endpoints.

* `oos` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom oos endpoints.

* `eci` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom eci endpoints.

* `alidns` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom alidns endpoints.

* `resourcemanager` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom resourcemanager endpoints.

* `wafOpenapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `wafOpenapi` endpoints.

* `cassandra` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cassandra endpoints.

* `polardbx` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom polardbx endpoints.

* `fcOpen` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `fcOpen` endpoints.

* `cloudapi` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom cloudapi endpoints.

* `apig` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom apig endpoints.

* `devopsRdc` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `devopsRdc` endpoints.

* `mnsOpen` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom `mnsOpen` endpoints.

* `rocketmq` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom rocketmq endpoints.

* `aiworkspace` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom aiworkspace endpoints.

* `vpcipam` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom vpcipam endpoints.

* `gwlb` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom gwlb endpoints.

* `esa` - (Optional) Use this to override the default endpoint URL constructed from the `region`. It's typically used to connect to custom esa endpoints.