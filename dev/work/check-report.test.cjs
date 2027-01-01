const test = require("node:test");
const assert = require("node:assert/strict");
const {chooseLocalModels,exportMeasurement} = require("../../app/check.js");

test("only local Mini and Vision 8B, even when catalog order is reversed",()=>{
  const mini={id:"mini",Ready:true}, pro={id:"pro",Ready:false}, models=[{id:"nova",Ready:true}, pro, mini];
  assert.deepEqual(chooseLocalModels(models,"both"),{present:[mini],missing:[pro]});
  assert.deepEqual(chooseLocalModels(models,"pro"),{present:[],missing:[pro]});
  assert.deepEqual(chooseLocalModels(models,"mini"),{present:[mini],missing:[]});
  pro.Ready=true;
  assert.deepEqual(chooseLocalModels(models,"both").present,[mini,pro]);
});

test("export keeps measurements only, including zero used VRAM and missing samples",()=>{
  const data={RunID:"secret-run",Content:"secret-text",Phase:"partial",Platform:"windows/amd64",Rows:[
    {ID:"mini",Phase:"ok",CompletionTokens:53,GenerationTPS:0,EndToEndTPS:16.75,private:"secret",Cards:[
      {Name:"unit-test",Index:0,BeforeMiB:0,LoadedMiB:null,SampleMaxMiB:1025,Samples:1,Serial:"secret-id"}]},
    {ID:"pro",Phase:"missing",Cards:null,CompletionTokens:0}
  ]};
  const output=exportMeasurement(data);
  assert.doesNotMatch(output,/secret/);
  const {Rows}=JSON.parse(output);
  assert.equal(Rows[0].GenerationTPS,null);
  assert.equal(Rows[0].EndToEndTPS,16.75);
  assert.equal(Rows[0].Cards[0].BeforeMiB,0);
  assert.equal(Rows[0].Cards[0].LoadedMiB,null);
  assert.equal(Rows[0].Cards[0].SampleMaxMiB,1025);
  assert.equal(Rows[1].CompletionTokens,null);
  assert.deepEqual(Rows[1].Cards,[]);
  assert.equal(data.RunID,"secret-run");
});
test("no export before completion",()=>{
  assert.equal(exportMeasurement(null),null);
  assert.equal(exportMeasurement({Phase:"running"}),null);
});
