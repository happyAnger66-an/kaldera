package main

// chatHTML is a self-contained chat page that talks to the local /api/v1/chat
// proxy. It deliberately avoids any build step so the page works without the
// React UI being built.
const chatHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Kaldera · 模型对话</title>
<style>
  :root{--bg:#0f1420;--panel:#171d2d;--me:#2563eb;--ai:#1e2736;--line:#2a3350;--txt:#e6ebf5;--dim:#93a1bd}
  *{box-sizing:border-box}
  body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",Roboto,"PingFang SC","Microsoft YaHei",sans-serif;background:var(--bg);color:var(--txt);height:100vh;display:flex;flex-direction:column}
  header{padding:12px 18px;border-bottom:1px solid var(--line);display:flex;align-items:center;gap:12px;background:var(--panel)}
  header h1{font-size:16px;margin:0;font-weight:600}
  header .sub{color:var(--dim);font-size:12px}
  select,input[type=text]{background:#0f1524;color:var(--txt);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font-size:13px}
  main{flex:1;overflow-y:auto;padding:20px;display:flex;flex-direction:column;gap:14px;max-width:900px;width:100%;margin:0 auto}
  .msg{display:flex;gap:10px;max-width:85%;line-height:1.55;font-size:14px;white-space:pre-wrap;word-break:break-word}
  .msg .bub{padding:10px 14px;border-radius:12px}
  .user{align-self:flex-end;flex-direction:row-reverse}
  .user .bub{background:var(--me);color:#fff;border-bottom-right-radius:2px}
  .ai{align-self:flex-start}
  .ai .bub{background:var(--ai);border:1px solid var(--line);border-bottom-left-radius:2px}
  .avatar{width:30px;height:30px;border-radius:50%;display:flex;align-items:center;justify-content:center;font-size:13px;flex-shrink:0;background:#2a3550}
  .user .avatar{background:var(--me)}
  footer{border-top:1px solid var(--line);padding:14px 18px;background:var(--panel)}
  .row{display:flex;gap:10px;max-width:900px;margin:0 auto}
  .row input{flex:1}
  button{background:var(--me);color:#fff;border:0;border-radius:8px;padding:9px 20px;font-size:14px;cursor:pointer;font-weight:600}
  button:disabled{opacity:.5;cursor:not-allowed}
  .thinking{color:var(--dim);font-style:italic}
  .empty{color:var(--dim);text-align:center;margin-top:40px;font-size:13px}
  .status{font-size:12px;color:var(--dim)}
</style>
</head>
<body>
<header>
  <h1>Kaldera 模型对话</h1>
  <select id="model"></select>
  <span class="status" id="status"></span>
  <span class="sub" style="margin-left:auto">via Kthena router · Volcano 调度</span>
</header>
<main id="chat">
  <div class="empty">从 Kaldera 部署的模型里挑一个开始对话吧。</div>
</main>
<footer>
  <div class="row">
    <input type="text" id="inp" placeholder="输入消息，回车发送…" autocomplete="off">
    <button id="send">发送</button>
  </div>
</footer>
<script>
const chat=document.getElementById('chat'),inp=document.getElementById('inp'),send=document.getElementById('send'),modelSel=document.getElementById('model'),status=document.getElementById('status');
let history=[];
async function loadModels(){
  try{
    const r=await fetch('/api/v1/chat/models');const d=await r.json();
    modelSel.innerHTML='';
    (d.models||[]).forEach(m=>{const o=document.createElement('option');o.value=o.textContent=m;modelSel.appendChild(o);});
    status.textContent=(d.models&&d.models.length)?'已连接集群':'未找到模型';
  }catch(e){status.textContent='模型列表获取失败';}
}
function addMsg(role,text){
  if(chat.querySelector('.empty'))chat.innerHTML='';
  const div=document.createElement('div');div.className='msg '+(role==='user'?'user':'ai');
  const av=document.createElement('div');av.className='avatar';av.textContent=role==='user'?'你':'AI';
  const b=document.createElement('div');b.className='bub';b.textContent=text;
  div.appendChild(av);div.appendChild(b);chat.appendChild(div);chat.scrollTop=chat.scrollHeight;
  return b;
}
async function sendMsg(){
  const text=inp.value.trim();if(!text)return;
  const model=modelSel.value;if(!model){alert('没有可用模型');return;}
  inp.value='';send.disabled=true;
  addMsg('user',text);history.push({role:'user',content:text});
  const bub=addMsg('assistant','');bub.classList.add('thinking');bub.textContent='思考中…';
  try{
    const r=await fetch('/api/v1/chat/completions',{method:'POST',headers:{'Content-Type':'application/json'},
      body:JSON.stringify({model:model,messages:history,stream:true,max_tokens:512})});
    if(!r.ok){const t=await r.text();throw new Error(r.status+' '+t);}
    bub.classList.remove('thinking');bub.textContent='';
    const reader=r.body.getReader();const dec=new TextDecoder();let acc='',buf='';
    while(true){
      const {done,value}=await reader.read();if(done)break;
      buf+=dec.decode(value,{stream:true});
      const lines=buf.split('\n');buf=lines.pop();
      for(const ln of lines){
        const s=ln.trim();if(!s.startsWith('data:'))continue;
        const payload=s.slice(5).trim();if(payload==='[DONE]')break;
        try{const j=JSON.parse(payload);const d=j.choices&&j.choices[0]&&j.choices[0].delta;
          if(d&&d.content){acc+=d.content;bub.textContent=acc;chat.scrollTop=chat.scrollHeight;}}catch(e){}
      }
    }
    history.push({role:'assistant',content:acc});
  }catch(e){
    bub.classList.remove('thinking');bub.textContent='⚠️ '+e.message;
  }
  send.disabled=false;inp.focus();
}
send.onclick=sendMsg;
inp.addEventListener('keydown',e=>{if(e.key==='Enter'&&!send.disabled)sendMsg();});
loadModels();inp.focus();
</script>
</body>
</html>`
