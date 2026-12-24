const $=s=>document.querySelector(s)
const base='https://github.com/paco0x/ticker/releases'
let zh=/^zh(?:-|$)/i.test(navigator.languages?.[0]||navigator.language||'en')
let data=[]
const labels=[...document.querySelectorAll('[data-zh]')].map(el=>[el,el.textContent])
const tr=(en,cn)=>zh?cn:en
$('#windows').onclick=()=>$('#installer').showModal()
$('.shot').onclick=$('#expand').onclick=()=>$('#gallery').showModal()
document.querySelectorAll('.close').forEach(b=>b.onclick=()=>b.closest('dialog').close())
$('#language').onclick=()=>{zh=!zh;translate()}
function translate(){
  document.documentElement.lang=tr('en','zh-CN')
  document.title='Ticker · '+tr('Markets at a glance','市场行情，抬眼即见')
  labels.forEach(([el,en])=>el.textContent=tr(en,el.dataset.zh))
  $('#language').textContent=tr('中文','English')
  document.querySelectorAll('.close').forEach(b=>b.ariaLabel=tr('Close','关闭'))
  $('.shot').ariaLabel=$('#expand').textContent
  for(const img of document.querySelectorAll('.shot img,#gallery img')){
    img.src=tr('watchlist-en.png','watchlist-zh-Hans.png')
    img.alt=tr('Ticker watchlist and Bitcoin chart','Ticker 自选列表与比特币走势')
  }
  render()
}
function notes(body){
  const sections=(body||'').replaceAll('\r','').split(/^#{1,6}\s+/m)
  const cn=sections.find(s=>/^(本次更新|更新内容|更新日志|新版变化|新功能)/.test(s))
  const en=sections.find(s=>/^(what.s (new|changed)|changes|release notes|changelog)/i.test(s))
  const section=(zh?cn||en:en||cn)||sections[0]
  return section.split('\n').slice(section===sections[0]?0:1)
    .filter(s=>!/^\s*(?:\*\*)?(?:full changelog|macOS|windows|ticker checks for signed)/i.test(s))
    .map(s=>s.replace(/^\s*[-*+]\s+/,'').replace(/\[([^\]]+)\]\([^)]+\)/g,'$1').replace(/\*\*|`/g,'').trim())
    .filter(Boolean)
}
function render(){
  if(!data.length){$('.version').href=base+'/latest';return}
  const current=data[0]
  const latest=base+'/latest'
  $('.version').textContent=current.tag_name
  $('.version').href='#updates'
  for(const [id,pattern] of [['mac',/\.dmg$/i],['amd',/-(amd64|x64)-setup\.exe$/i],['arm',/-arm64-setup\.exe$/i]]){
    const asset=current.assets.find(url=>url.startsWith(base+'/download/'+current.tag_name+'/')&&pattern.test(url))
    $('#'+id).href=asset||latest
  }
  const list=$('#history')
  list.replaceChildren()
  data.forEach((r,i)=>{
    const row=document.createElement('details')
    row.open=i===0
    const title=document.createElement('summary')
    title.textContent=r.tag_name
    const date=document.createElement('time')
    date.textContent=r.published_at?.slice(0,10)||''
    title.append(date)
    row.append(title)
    for(const line of notes(r.body)){
      const p=document.createElement('p')
      p.textContent=line
      row.append(p)
    }
    const link=document.createElement('a')
    link.href=base+'/tag/'+encodeURIComponent(r.tag_name)
    link.textContent=tr('Release notes on GitHub','查看 GitHub 发布说明')
    row.append(link)
    list.append(row)
  })
}
async function sync(){
  try{
    const response=await fetch('releases.json',{cache:'no-store'})
    if(!response.ok)throw Error('Unavailable')
    const rows=await response.json()
    if(!rows[0]?.tag_name)throw Error('Empty')
    if(JSON.stringify(rows)===JSON.stringify(data))return
    data=rows
  }catch{
    return
  }
  render()
}
translate()
sync()
setInterval(()=>{if(!document.hidden)sync()},300000)
document.addEventListener('visibilitychange',()=>{if(!document.hidden)sync()})
