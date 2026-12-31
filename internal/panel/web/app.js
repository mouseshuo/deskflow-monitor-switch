'use strict';
const $ = id => document.getElementById(id);
const pair = {
 connecting:['正在连接本机控制器…','Connecting to the local controller…'],
 demo:['演示模式','Demo mode'],demoHelp:['这是虚拟显示器，不会切换真实屏幕或保存设置。','Virtual display only. No physical inputs or saved settings will change.'],
 try:['体验演示','Try demo'],back:['退出演示','Exit demo'],
 switcher:['切换输入源','Switch inputs'],settings:['设置','Settings'],
 probe:['读取状态','Read input'],confirm:['确认切换','Confirm'],pause:['暂停自动切换','Pause'],resume:['恢复自动切换','Resume'],
 local:['本机','This computer'],remote:['另一台电脑','Other computer'],move:['模拟鼠标移到','Simulate moving to'],
 setup:['连接显示器','Connect your monitor'],setupHint:['在连接键鼠的电脑上设置。先打开显示器菜单中的 DDC/CI。','Set up on the computer with the mouse and keyboard. Enable DDC/CI in the monitor menu.'],
 monitor:['外接显示器','External monitor'],scan:['重新检测','Scan again'],scanning:['正在查找显示器…','Looking for monitors…'],
 select:['选择一台显示器','Choose a monitor'],noMonitor:['未找到可用的外接显示器。请检查视频线和 DDC/CI 设置。','No external display found. Check the cable and DDC/CI.'],
 missingMonitor:['已保存的显示器离线，请重新选择。','Saved display not found. Select a connected display.'],
 localLabel:['本机名称','Local label'],remoteLabel:['另一台电脑的名称','Remote label'],
 localPort:['本机接口','Local input'],remotePort:['另一台电脑的接口','Remote input'],custom:['自定义输入值（1–255）','Custom input code (1–255)'],customOption:['其他输入值','Custom code'],
 codesHint:['括号内为十进制 VCP 值。请按实际接线选择，保存设置只会读取当前输入源。','Values in parentheses are decimal VCP codes. Match the connected ports. Saving only reads the current input.'],
 trigger:['切换方式','Switching mode'],click:['跨屏后单击','Click after crossing'],follow:['跟随鼠标','Follow pointer'],manual:['手动切换','Manual'],
 clickHelp:['等 Deskflow 将键鼠转交给另一台电脑，再单击左键切屏。左键仍会作用于目标窗口。','After Deskflow hands off the pointer, click to switch. The target window still receives the click.'],
 followHelp:['Deskflow 切换电脑时，显示器自动切换输入源。','Switch video as soon as Deskflow changes computers.'],
 manualHelp:['仅在面板、托盘或命令行发出指令时切换。无需运行 Deskflow。','Switch from the panel, tray or CLI. Deskflow is optional in this mode.'],
 log:['Deskflow 服务端日志','Deskflow server log'],logHelp:['在 Deskflow 中启用文件日志，级别选 Info。指定本机日志的完整路径。','Enable logging to a file in Deskflow at Info level. Enter the absolute path on this computer.'],
 host:['Deskflow 本机名','Deskflow server name'],client:['限定客户端（可选）','Client filter (optional)'],anyPeer:['任意客户端','Any client'],
 cool:['两次切换的最短间隔','Minimum time between switches'],guard:['UU 远程在前台时暂停自动切换','Pause automatic switching while UU is in front'],
 keys:['启用 Ctrl + Alt + F11 / F12（另一台 / 本机）','Enable Ctrl + Alt + F11 / F12 (remote / local)'],
 save:['保存设置','Save settings'],saving:['正在验证显示器…','Checking monitor…'],saved:['设置已保存','Settings saved'],demoSaved:['演示配置已更新','Demo updated'],
 login:['登录后在后台启动','Start in the background at login'],quit:['退出程序','Quit app'],exitAsk:['退出后将停止自动切换，已保存的登录启动设置不变。确认退出？','Quit the controller and stop automatic switching? Your login preference will be kept.'],
 offline:['控制器已关闭。请重新运行程序，或从托盘打开面板。','Controller unavailable. Relaunch the app or open the panel from its tray icon.'],
 notAuthorized:['请从应用托盘重新打开面板，或运行 deskflow-switch url 获取本机地址。','Open the panel from the tray or run deskflow-switch url on this computer.'],
 legacy:['原有 KTC 托盘正在运行。这里仅允许查看和配置。请先退出原托盘，再重新打开本程序。','The original KTC tray is active. This panel is read-only for switching. Exit the original tray, then restart this app.'],
 absentLog:['尚未读取到 Deskflow 日志。请检查文件日志设置，或选择手动切换。','Deskflow log unavailable. Check file logging or choose manual mode.'],
 noClick:['无法全局接收左键。可以在此确认，或绑定系统快捷键运行 deskflow-switch confirm。','Global clicks unavailable. Confirm here or bind deskflow-switch confirm to a system shortcut.'],
 noKeys:['全局快捷键不可用，请检查是否被其他程序占用。','Global hotkeys unavailable. Check for conflicting shortcuts.'],
 noTray:['此桌面无法显示托盘。重新运行程序即可打开面板。','Tray unavailable. Launch the app again to reopen the panel.'],
 active:['使用中','Active'],choose:['切换至','Select'],changing:['正在处理','Working'],unavailable:['未配置','Not set up'],
 idle:['等待跨屏','Waiting for a handoff'],working:['正在读取显示器…','Reading the monitor…'],pending:['已跨屏，请单击确认','Handoff pending confirmation'],paused:['自动切换已暂停','Automatic switching paused'],
 switched:['已验证输入源','Input verified'],unchanged:['已经是目标输入源','Input already selected'],read:['已读取当前输入源','Current input detected'],
 unverified:['已发送切换命令，暂时无法确认结果','Switch sent, waiting for reliable readback'],error:['未能完成操作','Operation failed'],guarded:['UU 前台保护已生效','UU foreground guard active'],
 connected:['日志可读，等待新的跨屏事件','Log ready. Waiting for a new handoff.'],noFocus:['尚未检测到光标位置','No fresh pointer events yet'],
 handoff:['光标所在电脑','Pointer computer'],mode:['方式','Mode'],input:['已读输入源','Reported input'],target:['正在切换至','Switching to'],
 needLog:['请输入 Deskflow 日志路径或改用手动模式。','Enter a log path or select manual mode.'],different:['两台电脑需要不同的输入值。','Select two different input codes.'],
 exitDone:['控制器已退出，可以关闭此页面。','Controller stopped. You can close this page.'],
 label:['显示器','Monitor'],ready:['请选择显示器并保存。','Select a display and save your settings.'],clickMode:['单击确认','Click to confirm'],
 installed:['已更新登录设置','Login preference updated'],retry:['操作失败，请重试。','Action failed. Try again.'],
 practiceHint:['先模拟跨屏，再观察待确认状态。演示里的操作只控制虚拟显示器。','Simulate a handoff to try the current mode. Only the virtual monitor responds.'],
};
let lang = localStorage.getItem('lang') || (/^zh/i.test(navigator.language) ? 'zh' : 'en');
const t = k => pair[k]?.[lang === 'zh' ? 0 : 1] || k;
const codeList = {1:'VGA 1',2:'VGA 2',3:'DVI 1',4:'DVI 2',15:'DisplayPort 1',16:'DisplayPort 2',17:'HDMI 1',18:'HDMI 2',27:'USB-C'};
const port = n => codeList[n] || 'VCP ' + n;
const key = location.hash.slice(1) || sessionStorage.getItem('session') || '';
if (location.hash) {
 sessionStorage.setItem('session',key);
 history.replaceState(null,'',location.pathname);
}
let snapshot, monitors=[], view='main', preview=false, seq=0, closed=false, scanning=false, scanError='', isSaving=false, toastTimer;
let revision=0, errors=0, loading=false;
const set=(id,value)=>{$(id).textContent=value};
const show=(id,visible)=>{$(id).hidden=!visible};
const labelFor=(c,s)=>c[s+'Label']||t(s);
function toast(msg){
 set('toast',msg);show('toast',true);clearTimeout(toastTimer);
 toastTimer=setTimeout(()=>show('toast',false),4700);
}
async function api(path,body){
 const headers={Authorization:'Bearer '+key};
 if (body!==undefined) headers['Content-Type']='application/json';
 if (preview) headers['X-Deskflow-Demo']='1';
 const resp=await fetch('/api/'+path,{method:body===undefined?'GET':'POST',headers,cache:'no-store',referrerPolicy:'no-referrer',body:body===undefined?undefined:JSON.stringify(body)});
 if (resp.status===403) throw new Error(t('notAuthorized'));
 const data=await resp.json();
 if (!resp.ok) throw new Error(data.error||t('retry'));
 return data;
}
function localize(){
 document.documentElement.lang=lang==='zh'?'zh-CN':'en';
 document.querySelectorAll('[data-t]').forEach(el=>{el.textContent=t(el.dataset.t)});
 set('language',lang==='zh'?'EN':'中文');
 $('language').lang=lang==='zh'?'en':'zh-CN';
 $('local-label').placeholder=t('local');
 $('remote-label').placeholder=t('remote');
 $('peer').placeholder=t('anyPeer');
 for(const side of ['local','remote']){
   const s=$(side+'-code');
   if (!s.options.length){
     for(const [n,name] of Object.entries(codeList))s.add(new Option(name+' ('+n+')',n));
     s.add(new Option('', 'custom'));
   }
   s.options[s.options.length-1].text=t('customOption');
 }
 if(snapshot){displayOptions(false);triggerChanged();draw()}
}
function tab(id){
 if(!snapshot)return;
 if(id==='main'&&!snapshot.config.monitor){toast(t('ready'));id='edit'}
 view=id;
 for(const k of ['main','edit']){
    show(k+'-view',k===id);
    $('go-'+k).classList.toggle('selected',k===id);
    $('go-'+k).setAttribute('aria-current',k===id?'page':'false');
 }
 if(id==='edit')show('save-message',true);
}
function triggerChanged(){
 const value=$('setup').elements.trigger.value;
 set('trigger-help',t(value+'Help'));
 show('automatic',value!=='manual'&&!snapshot?.demo);
}
function codeChanged(side){
 const custom=$(side+'-code').value==='custom';
 show(side+'-extra',custom);
 $(side+'-custom').disabled=!custom;
 $(side+'-custom').required=custom;
}
function resetForm(){
 const c=snapshot.config;
 for(const k of ['local','remote']){
    $(k+'-label').value=c[k+'Label'];
    $(k+'-code').value=codeList[c[k]]?String(c[k]):'custom';
    $(k+'-custom').value=c[k];
    codeChanged(k);
 }
 $('setup').elements.trigger.value=c.mode;
 $('log').value=c.log;
 $('host').value=c.localName;
 $('peer').value=c.remoteName;
 $('guard').checked=c.guard;
 $('keys').checked=c.hotkeys;
 $('cool').value=c.cooldownMs;
 $('login').checked=snapshot.atLogin;
 show('login-row',snapshot.loginAvailable);
 show('guard-row',snapshot.platform==='windows'&&!snapshot.demo);
 show('keys-row',snapshot.platform==='windows'&&!snapshot.demo);
 triggerChanged();
 set('save-message','');
}
function displayOptions(useSaved){
 const select=$('display');
 const wanted=useSaved?snapshot.config.monitor:select.value;
 select.replaceChildren(new Option(t('select'),''));
 for (const m of monitors) select.add(new Option(m.name+' · '+m.id,m.id));
 select.value=monitors.some(m=>m.id===wanted)?wanted:'';
 const missing=snapshot.config.monitor&&!monitors.some(m=>m.id===snapshot.config.monitor);
 set('scan-message',scanning?t('scanning'):scanError||(!monitors.length?t('noMonitor'):missing?t('missingMonitor'):''));
 $('save').disabled=scanning||isSaving||!select.value;
 $('scan').disabled=scanning;
}
async function scan(useSaved){
 if(scanning)return;
 const id=seq;
 scanning=true;scanError='';displayOptions(useSaved);
 try{
   const data=await api('monitors');
   if(seq===id)monitors=data.monitors||[];
 }catch(err){if(seq===id){monitors=[];scanError=err.message}}
 finally{if(id===seq){scanning=false;displayOptions(useSaved);draw()}}
}
function draw(){
 const s=snapshot,c=s.config;
 const live=!!c.monitor&&!s.legacy;
 set('os',({darwin:'macOS',windows:'Windows',linux:'Linux'})[s.platform]||s.platform);
 set('version','Deskflow Monitor Switch · '+s.appVersion);
 // Let a live automatic watcher finish or pause before practicing. It
 // observes physical clicks independently of the virtual control surface.
 show('try',preview||(!s.demo&&(!live||s.paused||c.mode==='manual'))); set('try',t(preview?'back':'try'));
 show('sandbox',s.demo);show('play',s.demo&&c.mode!=='manual');
 show('quit',!preview);
 const warnings=[];
 if(s.legacy)warnings.push(t('legacy'));
 if(s.logError)warnings.push(t('absentLog'));
 if(s.clickError)warnings.push(t('noClick'));
 if(s.hotkeyError)warnings.push(t('noKeys'));
 if(s.trayIssue)warnings.push(t('noTray'));
 const text=warnings.join('\n');
 if($('notices').dataset.last!==text){
   $('notices').dataset.last=text;
   $('notices').replaceChildren(...warnings.map(item=>{const el=document.createElement('div');el.className='notice';el.textContent=item;return el}));
 }
 const selected=monitors.find(m=>m.id===c.monitor);
 set('display-name',selected?.name || (c.monitor?t('label')+' · '+c.monitor:t('setup')));
 set('mode',t('mode')+' · '+t(c.mode==='click'?'clickMode':c.mode)+(s.input?'　/　'+t('input')+' · '+port(s.input):''));
 for(const side of ['local','remote']){
    const b=$(side),active=s.input===c[side],waiting=s.busy&&s.target===c[side];
    b.disabled=!live||waiting;
    b.classList.toggle('selected',active);
    b.setAttribute('aria-pressed',String(active));
    b.querySelector('.state').textContent=t(!c.monitor?'unavailable':waiting?'changing':active?'active':'choose');
    b.querySelector('.label').textContent=labelFor(c,side);
    b.querySelector('.port').textContent=codeList[c[side]]?port(c[side])+' · '+c[side]:port(c[side]);
 }
 $('probe').disabled=!c.monitor||s.busy;
 const warn=s.result==='error'||s.result==='unverified'||s.result==='guarded';
 $('session').classList.toggle('warn',warn);
 $('session').classList.toggle('muted',!s.busy&&(s.paused||!live));
 set('feedback',s.busy&&s.target?t('target')+' '+port(s.target):s.armed?t('pending'):s.paused?t('paused'):t(s.result));
 const pointer=s.side!=='unknown'?t('handoff')+' · '+labelFor(c,s.side):s.logReady?t('connected'):t('noFocus');
 set('focus',s.detail || (c.mode==='manual'?t('manualHelp'):pointer));
 show('confirm',s.armed&&!s.paused);show('pause',c.mode!=='manual');
 set('pause',t(s.paused?'resume':'pause'));
 $('pause').disabled=!live;
 set('guide',t(s.demo&&c.mode!=='manual'?'practiceHint':c.mode+'Help'));
 if(!$('login').disabled)$('login').checked=s.atLogin;
}
async function refresh(initial=false){
 if(closed||loading)return;
 if(!/^[a-f0-9]{64}$/.test(key)){set('waiting',t('notAuthorized'));return}
 const id=seq,rev=revision;
 loading=true;
 try{
    const next=await api('state');
    if(id!==seq||rev!==revision||closed)return;
    const first=initial||!snapshot;
    snapshot=next;
    errors=0;
    show('waiting',false);show('content',true);
    if(first){resetForm();tab(snapshot.config.monitor?'main':'edit');scan(true)}
    draw();
 }catch(err){
    if(seq===id && !closed && (++errors>=3||!snapshot)){
       show('content',false);show('waiting',true);set('waiting',err.message===t('notAuthorized')?err.message:t('offline'));
    }
 }finally{if(seq===id)loading=false}
}
async function command(action){
 const id=seq,rev=++revision;
 try{
    const result=await api('action',{action});
    if(id!==seq||closed||rev!==revision)return;
    snapshot=result;draw();
 }catch(err){if(seq===id)toast(err.message)}
}
$('setup').addEventListener('submit',async e=>{
 e.preventDefault(); if(isSaving)return;
 const id=seq;
 const c={...snapshot.config,monitor:$('display').value,mode:$('setup').elements.trigger.value,log:$('log').value.trim(),
    localName:$('host').value.trim(),remoteName:$('peer').value.trim(),guard:$('guard').checked,hotkeys:$('keys').checked,cooldownMs:Number($('cool').value)};
 for(const k of ['local','remote']){
   c[k+'Label']=$(k+'-label').value.trim();
   c[k]=Number($(k+'-code').value==='custom'?$(k+'-custom').value:$(k+'-code').value);
 }
 if(c.local===c.remote){set('save-message',t('different'));return}
 if(c.mode!=='manual'&&!c.log&&!snapshot.demo){set('save-message',t('needLog'));return}
 set('save-message',t('saving'));isSaving=true;$('save').disabled=true;
 ++revision;
 try{
    const next=await api('config',c);
    if(id!==seq||closed)return;
    ++revision;snapshot=next;resetForm();tab('main');draw();toast(t(snapshot.demo?'demoSaved':'saved'));
 }catch(err){if(seq===id)set('save-message',err.message)}
 finally{if(seq===id){isSaving=false;$('save').disabled=!$('display').value}}
});
$('language').onclick=()=>{show('toast',false);lang=lang==='zh'?'en':'zh';localStorage.setItem('lang',lang);localize()};
$('try').onclick=()=>{
 if(isSaving)return;
 show('toast',false);preview=!preview;seq++;revision++;snapshot=null;loading=false;monitors=[];scanError='';scanning=false;
 show('content',false);show('waiting',true);set('waiting',t('connecting'));show('try',false);
 refresh(true);
};
$('go-edit').onclick=()=>tab('edit');
$('go-main').onclick=()=>tab('main');
$('display').onchange=()=>{$('save').disabled=isSaving||scanning||!$('display').value};
$('scan').onclick=()=>scan(false);
$('trigger').onchange=triggerChanged;
for(const k of ['local','remote'])$(k+'-code').onchange=()=>codeChanged(k);
for(const cmd of ['local','remote','confirm','probe','demo-local','demo-remote'])$(cmd).onclick=()=>command(cmd);
$('pause').onclick=()=>command(snapshot.paused?'resume':'pause');
$('login').onchange=async()=>{
 const id=seq;const value=$('login').checked;
 $('login').disabled=true;
 try{const s=await api('login',{enabled:value});if(seq===id){snapshot=s;toast(t('installed'))}}
 catch(err){if(seq===id){$('login').checked=!value;toast(err.message)}}
 finally{$('login').disabled=false;if(seq===id)draw()}
};
$('quit').onclick=async()=>{
 if(preview||!window.confirm(t('exitAsk')))return;
 try{await api('quit',{})}catch(err){toast(err.message);return}
 closed=true;show('try',false);show('content',false);show('waiting',true);set('waiting',t('exitDone'));
};
localize();refresh(true);
setInterval(()=>{if(!document.hidden)refresh()},900);
document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh()});
