import * as pulumi from "@pulumi/pulumi";
import * as alicloud from "@pulumi/alicloud";
if (!pulumi.runtime.isDryRun()) throw new Error("Preview only");
const cloud = new alicloud.Provider("cloud", {
  region:"ap-southeast-1",accessKey:"mock-only",secretKey:pulumi.secret("testing-only"),
  accountId:"1000000000000000",skipRegionValidation:true,
  endpoints:[{polardbx:"127.0.0.1:1",drds:"127.0.0.1:1",sts:"127.0.0.1:1"}],
});
new alicloud.drds.PolardbxInstance("instance",{
    topologyType: "3azones",vswitchId:"vsw-test",vpcId:"vpc-test",
    primaryZone:"ap-southeast-1a",secondaryZone:"ap-southeast-1b",tertiaryZone:"ap-southeast-1c",
    cnNodeCount:2,dnNodeCount:2,dnClass:"mysql.n4.medium.25",cnClass:"polarx.x4.medium.2e",
},{provider:cloud});
if (process.env.MIXED === "true") {
 const db=new alicloud.Provider("db",{polardbxEndpoint:"127.0.0.1:1",polardbxUsername:"demo",polardbxPassword:pulumi.secret("fixture")});
 new alicloud.drds.PolardbxBranch("ci",{sourceDatabase:"order_app",branchName:"ci_1234"},{provider:db});
}
