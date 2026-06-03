import{C as t,o as p,c as l,a3 as i,E as h}from"./chunks/framework.DT8DD0wK.js";const r=JSON.parse('{"title":"API 脚本接入教程","description":"使用 APITC.XYZ 调用 OpenAI 和 Anthropic 兼容接口的示例脚本。","frontmatter":{"title":"API 脚本接入教程","description":"使用 APITC.XYZ 调用 OpenAI 和 Anthropic 兼容接口的示例脚本。","outline":"deep"},"headers":[],"relativePath":"guides/api-scripts.md","filePath":"guides/api-scripts.md","lastUpdated":1780448012000}'),e={name:"guides/api-scripts.md"},d=Object.assign(e,{setup(k){const a=[{label:"Python",language:"python",code:`import json
import os
import urllib.request

api_key = os.environ["APITC_FUN_API_KEY"]

body = {
    "model": "gpt-5.5",
    "input": "Explain APITC.XYZ in one short paragraph.",
}

request = urllib.request.Request(
    "https://ai.apitc.xyz/v1/responses",
    data=json.dumps(body).encode("utf-8"),
    method="POST",
    headers={
        "Authorization": f"Bearer {api_key}",
        "Content-Type": "application/json",
    },
)

with urllib.request.urlopen(request) as response:
    result = json.loads(response.read().decode("utf-8"))

print(result.get("output_text") or json.dumps(result, indent=2))`},{label:"Node.js",language:"js",code:`const apiKey = process.env.APITC_FUN_API_KEY;

const response = await fetch("https://ai.apitc.xyz/v1/responses", {
  method: "POST",
  headers: {
    Authorization: "Bearer " + apiKey,
    "Content-Type": "application/json"
  },
  body: JSON.stringify({
    model: "gpt-5.5",
    input: "Explain APITC.XYZ in one short paragraph."
  })
});

const result = await response.json();
console.log(result.output_text ?? JSON.stringify(result, null, 2));`}];return(E,s)=>{const n=t("CodeTabs");return p(),l("div",null,[s[0]||(s[0]=i("",5)),h(n,{tabs:a}),s[1]||(s[1]=i("",18))])}}});export{r as __pageData,d as default};
