if (Number(process.versions.node.split(".")[0]) < 22) {
  console.error(`This program needs Node 22 or later. This is ${process.version}.`);
  process.exit(1);
}
