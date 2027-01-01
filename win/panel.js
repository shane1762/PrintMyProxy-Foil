(() => {
  const panel = document.createElement("dialog");
  panel.id="foilPanel";
  panel.setAttribute("aria-labelledby","foilHeading");
  panel.innerHTML=`<style>
  #foilPanel{color-scheme:dark;position:fixed;margin:auto;width:min(94vw,520px);max-height:90vh;overflow:auto;background:#191b22;color:#f1f4fa;border:1px solid #424754;border-radius:18px;padding:24px;font:14px/1.5 system-ui;box-shadow:0 24px 80px #0008}
  #foilPanel::backdrop{background:#080a10b3;backdrop-filter:blur(4px)}
  #foilPanel h2{font-size:22px;font-weight:650;letter-spacing:-.5px}
  #foilPanel .row{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap}
  #foilPanel button{background:#2c303c;color:#f3f6ff;border:1px solid #474e60;cursor:pointer;padding:8px 12px;border-radius:9px;font-weight:600}
  #foilPanel button:hover{filter:brightness(1.15)}
  #foilPanel button:disabled{opacity:.5;cursor:default}
  #foilPanel button:focus-visible{outline:2px solid #9ff4dc;outline-offset:3px}
  #foilPanel .go{background:#9de8d2;border-color:#9de8d2;color:#10251e}
  #foilPanel .msg{margin:18px 0;background:#222831;color:#abeed7;border-radius:10px;padding:14px}
  #foilPanel .msg.error{color:#ffc197}
  #foilPanel dl{display:grid;grid-template-columns: auto 1fr;gap:9px 18px;margin:16px 0}
  #foilPanel dd{text-align:right;font-variant-numeric:tabular-nums}
  #foilPanel dt,#foilPanel small{color:#b1b9cb;font-size:13px}
  #foilPanel details{padding:12px 0;border-block:1px solid #363b47;margin:18px 0}
  #foilPanel summary{cursor:pointer;font-weight:600}
  #foilPanel p{white-space:pre-wrap;margin-top:9px;font-size:13px;color:#c6cddd}
  #foilPanel progress{width:100%;accent-color:#99ebd1;margin-top:10px}
  #foilPanel [hidden]{display:none}
  @media(max-width:420px){#foilPanel dl{grid-template-columns:1fr;gap:2px}#foilPanel dd{text-align:left;margin-bottom:8px}}
  </style>
  <div class="row"><h2 id="foilHeading">Foil Edition updates</h2><button id="close" aria-label="Close">✕</button></div>
  <div class="msg"><div role="status" id="msg"></div><progress hidden aria-label="Update download"></progress><small id="amount"></small></div>
  <dl><dt>Installed</dt><dd id="local"></dd><dt>Latest available</dt><dd id="remote"></dd><dt>Print My Proxy</dt><dd id="base"></dd><dt>Last successful check</dt><dd id="time"></dd></dl>
  <details><summary>Release notes</summary><p id="notes"></p></details>
  <div class="row"><button id="check" class="go">Check for updates</button><button id="restart" class="go" hidden>Restart and update</button><small id="schedule">Checks on startup and hourly</small></div>
  <div style="margin-top:18px"><button id="back" disabled>Roll back</button> <small id="previous"></small></div>`;
  document.body.append(panel);
  const el=s=>panel.querySelector(s), set=(id,v)=>el('#'+id).textContent=v;
  el('#close').onclick=()=>panel.close();
  let timer,request=0;
  panel.onclose=()=>{if(panel.open)return;clearTimeout(timer); request++};
  window.addEventListener('foil-updates',()=>{panel.showModal();refresh()});
  async function refresh(action=''){
    const current=++request;
    clearTimeout(timer);
    try{
      if(action){
        for(const b of ['check','restart','back'])el('#'+b).disabled=true;
        set('msg',action==='check'?'Checking GitHub…':'Closing Foil Edition…');
        const r=await fetch('/native/update/'+action,{method:'POST',headers:{'X-Foil-Action':'1'}});
        if(!r.ok)throw Error();
        if(action!=='check')return;
      }
      const r=await fetch('/native/status',{cache:'no-store'});
      const s=await r.json();
      if(current!==request||!panel.open)return;
      const downloading=s.Phase==='downloading',ready=s.Phase==='ready',busy=downloading||s.Phase==='checking';
      el('.msg').classList.toggle('error',s.Phase==='error');
      set('msg',s.Message||'Waiting for update check…');
      set('local',s.Installed+' · build '+s.Build);
      set('remote',s.Latest?s.Latest+' · build '+s.Available:'Not checked yet');
      set('base',s.Upstream+(s.LatestBase&&s.LatestBase!==s.Upstream?' → '+s.LatestBase:''));
      set('time',s.Checked?new Date(s.Checked).toLocaleString():'Never');
      set('notes',s.Notes);
      const bar=el('progress');bar.hidden=!downloading;
      if(s.Total>0){bar.max=s.Total;bar.value=s.Bytes}else bar.removeAttribute('value');
      const mb=n=>(n/1048576).toFixed(1)+' MB';
      set('amount',downloading?mb(s.Bytes)+(s.Total>0?' of '+mb(s.Total)+' · '+Math.floor(s.Bytes*100/s.Total)+'%':''):'');
      el('#check').disabled=busy||s.Paused;el('#check').hidden=ready;
      el('#restart').hidden=!ready;el('#restart').disabled=!ready;
      el('#schedule').hidden=ready||s.Paused;
      el('#back').disabled=busy||ready||!s.Previous||s.Paused;
      set('previous',s.Previous||'No verified backup available');
      timer=setTimeout(()=>refresh(),busy?400:3500);
    }catch{
      if(current!==request||!panel.open)return;
      set('msg','Could not reach the desktop updater. Retrying…');
      timer=setTimeout(()=>refresh(),3000);
    }
  }
  el('#check').onclick=()=>refresh('check');
  const dirty=()=>document.querySelector('[data-foil-dirty="true"]')!==null;
  el('#restart').onclick=async()=>{
    if(dirty()&&!confirm('Your project has unsaved changes. Discard them and restart?'))return;
    el('#restart').disabled=true;
    set('msg','Saving a local backup before updating…');
    try {
      if(!await window.foilBeforeUpdate?.()){alert('Backup pending or unverified. Wait for backup to finish or check Recovery before restarting.');return;}
      await refresh('restart');
    }finally{el('#restart').disabled=false}
  };
  el('#back').onclick=()=>{if(confirm((dirty()?'You will lose unsaved changes. ':'')+'Close the app and use the previous version? On future launches, choose No to resume the current version and automatic updates.'))refresh('rollback')};
})();
