# PolarDB-X branch prototype

This prototype extends the Alibaba Cloud plugin and its Node.js SDK. Use both builds from this checkout together. The public 4.0.1 package lacks the new resource.

## Existing instance

Run the Pulumi program from a network that can reach the PolarDB-X CN. The database user needs permission to create, list and drop branches on the source database. The server must support these statements. TLS is enabled by default and requires a trusted certificate matching the endpoint.

```ts
import * as pulumi from "@pulumi/pulumi";
import * as alicloud from "@pulumi/alicloud";

const c = new pulumi.Config();
const db = new alicloud.Provider("branches", {
    polardbxEndpoint: c.require("endpoint"),
    polardbxUsername: c.require("username"),
    polardbxPassword: c.requireSecret("password"),
});
const branch = new alicloud.drds.PolardbxBranch("ci", {
    sourceDatabase: c.require("sourceDatabase"),
    branchName: c.require("branchName"),
}, { provider: db });

export const database = branch.branchDbName;
export const status = branch.status;
```

Set the password with `pulumi config set --secret password` and enter it at the prompt. Use project-level configuration keys for these values. Set endpoint to the CN host and port, e.g. `db.example.com:3306`. Keep other Alibaba Cloud resources on their existing provider. Each provider configuration selects one backend. Use a new provider for a different endpoint.

| Operation | Result |
| --- | --- |
| First preview | Plan the branch without opening a database connection. |
| First update | Create a branch with data and wait for a running entry schema. |
| Refresh | Look up the branch under the original source database. |
| Rename | Plan a replacement. Review the deletion of the old branch before applying. |
| Remove the resource and dependent outputs, then update | Drop the managed branch. This discards writes made on that branch. |

Set `withData: false` for schema only. Filter by `includeTables` and `excludeTables` with disjoint lists. Replacing a branch with the same explicit name can encounter a naming conflict. Prefer a new name for replacement. A shared stack can include other infrastructure, so avoid destroying the entire stack just to remove a branch.

## Local verification

Run from the repository root with Go, Node.js, npm and Pulumi available.

```sh
bash provider/pkg/branch/testdata/smoke.sh
(cd provider && go test ./...)
```

The script builds a local prerelease SDK and plugin. It starts a loopback MySQL test double that accepts only the expected branch statements. The fixture disables TLS for that local connection. The database lifecycle runs on a temporary file backend with an isolated environment. Cloud and mixed configurations use placeholder credentials and preview only. The test double cannot verify server-side data copying, permissions, TLS negotiation, or isolation between branches.
