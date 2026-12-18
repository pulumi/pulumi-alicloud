const mysql = require("mysql2");
const fs = require("node:fs");
const server = mysql.createServer();
let live = false, id = 0;
server.on("connection", connection => {
  connection.on("error", e => { if (e.code !== "PROTOCOL_CONNECTION_LOST") console.error(e.message); });
  // Each command starts a new packet sequence in the mysql2 test server.
  connection.stream.prependListener("data", packet => {
    if (packet.length >= 4 && packet[3] === 0) connection.sequenceId = 0;
  });
  connection.on("quit",()=>connection.close());
  connection.serverHandshake({protocolVersion:10, serverVersion:"5.7.25-mock",
    connectionId:++id, statusFlags:2, characterSet:45, capabilityFlags:0x8201});
  connection.on("query", sql => {
    console.log(sql);
    if (!live && sql==="CREATE BRANCH `ci_1234` FROM `order_app` WITH DATA") {
      live=true;
      return connection.writeOk();
    }
    if (sql==="SHOW BRANCHES ON `order_app`") {
      const cols=["BRANCH_NAME","ENTRY_SCHEMA","STATUS","FORKED_FROM"].map(name=>({
        catalog:"def", schema:"", table:"", orgTable:"", name, orgName:name,
        characterSet:45, columnLength:255, columnType:253, flags:0, decimals:0}));
      connection.writeColumns(cols);
      if(live) connection.writeTextRow(["ci_1234","ci_1234","RUNNING","order_app"]);
      return connection.writeEof();
    }
    if (live && sql==="DROP BRANCH `ci_1234` FROM `order_app`") {
      live=false;
      return connection.writeOk();
    }
    return connection.writeError({code:1064,message:"Unexpected operation in local test"});
  });
});
server.listen(0,"127.0.0.1",()=>fs.writeFileSync(process.argv[2],String(server._server.address().port)));
