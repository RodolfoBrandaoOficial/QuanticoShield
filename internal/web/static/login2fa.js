// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
(function(){
  var c=document.getElementById('code'), b=document.getElementById('go'), m=document.getElementById('msg');
  function go(){
    m.textContent='';
    fetch('/login2fa',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({code:c.value})})
      .then(function(r){return r.json().then(function(j){return [r.status,j];});})
      .then(function(x){ if(x[0]===200){location.href='/';} else {m.textContent=x[1].error||'erro'; c.value=''; c.focus();} })
      .catch(function(){m.textContent='falha de conexão';});
  }
  b.addEventListener('click',go);
  c.addEventListener('keydown',function(e){if(e.key==='Enter')go();});
})();
