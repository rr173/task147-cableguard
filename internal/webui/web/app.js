const output=document.getElementById('out');
async function refresh(){output.textContent='加载中…';try{const [health,topology]=await Promise.all([fetch('/health').then(r=>r.json()),fetch('/reports/topology').then(r=>r.json())]);output.textContent=JSON.stringify({health,topology},null,2)}catch(error){output.textContent=`请求失败：${error}`}}
document.getElementById('refresh').addEventListener('click',refresh);refresh();
