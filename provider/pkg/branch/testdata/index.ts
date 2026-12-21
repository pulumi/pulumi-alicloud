import * as pulumi from "@pulumi/pulumi";
import * as alicloud from "@pulumi/alicloud";
const config = new pulumi.Config();
const db = new alicloud.Provider("db", {
    polardbxEndpoint: config.require("endpoint"),
    polardbxUsername: "demo",
    polardbxPassword: config.requireSecret("password"),
    polardbxTls: false,
});
const branch = new alicloud.drds.PolardbxBranch("ci", {
    sourceDatabase: "order_app",
    branchName: "ci_1234",
}, {provider: db});
export const database = branch.branchDbName;
export const status = branch.status;
