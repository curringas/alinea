/* Informes a Alinea y asistente «Ayúdanos a añadir tu antena». Común a las pantallas del ordenador. */
(function(){
  var css = '.inf-fondo{position:fixed;inset:0;background:rgba(3,7,15,.78);display:none;align-items:center;justify-content:center;padding:18px;z-index:50}'+
    '.inf-caja{background:#131c2e;border:1px solid #24324d;border-radius:18px;max-width:640px;width:100%;max-height:88vh;overflow:auto;padding:22px;color:#eef2f8;font-size:14px;line-height:1.55}'+
    '.inf-caja h3{margin:0 0 8px;font-size:17px}.inf-caja p{margin:6px 0 10px;color:#c5cfdf}'+
    '.inf-caja pre{background:#0b1220;border:1px solid #24324d;border-radius:10px;padding:10px;max-height:220px;overflow:auto;font-size:11px;white-space:pre-wrap;word-break:break-all;color:#9aa7bd}'+
    '.inf-caja label{display:block;font-size:13px;color:#9aa7bd;margin:12px 0 5px}'+
    '.inf-caja input,.inf-caja textarea{width:100%;padding:10px 12px;border-radius:10px;border:1px solid #24324d;background:#0e1626;color:#fff;font-size:14px;font-family:inherit;box-sizing:border-box}'+
    '.inf-caja textarea{min-height:80px}.inf-botones{display:flex;gap:10px;margin-top:16px;flex-wrap:wrap}'+
    '.inf-botones button{flex:1;min-width:140px;padding:12px;border:0;border-radius:12px;font-weight:700;font-size:15px;cursor:pointer;color:#fff;background:linear-gradient(145deg,#0a84ff,#0040d0)}'+
    '.inf-botones button.sec{background:#1b2740;border:1px solid #24324d}.inf-botones button:disabled{opacity:.5}'+
    '.inf-msg{margin-top:12px;font-weight:600}.inf-ok{color:#30d158}.inf-mal{color:#ff453a}.inf-aviso{color:#ffd60a}'+
    '.inf-cont{font-size:28px;font-weight:800;color:#38bdf8;text-align:center;margin:10px 0}';
  var st=document.createElement('style'); st.textContent=css; document.head.appendChild(st);
  var fondo=document.createElement('div'); fondo.className='inf-fondo'; fondo.innerHTML='<div class="inf-caja" id="infcaja"></div>';
  document.addEventListener('DOMContentLoaded',function(){ document.body.appendChild(fondo); });
  if(document.readyState!=='loading') document.body.appendChild(fondo);
  var caja=function(){ return document.getElementById('infcaja'); };
  function esc(s){var d=document.createElement('div');d.textContent=s==null?'':s;return d.innerHTML;}
  function abrir(h){ caja().innerHTML=h; fondo.style.display='flex'; }
  function cerrar(){ fondo.style.display='none'; if(sondeo){clearInterval(sondeo); sondeo=null;} }
  function post(url,obj){ return fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(obj||{})}).then(function(r){return r.json();}); }
  var sondeo=null;

  // Informe de error: prepara (limpio) y enseña lo que se enviará.
  window.alineaInforme=function(ctx){
    ctx=ctx||{};
    abrir('<h3>Enviar informe a Alinea</h3><p>Preparando el informe…</p>');
    post('/informe/preparar',{tipo:ctx.tipo||'error',pantalla:ctx.pantalla||'',error:ctx.error||'',marca:ctx.marca||'',ip:ctx.ip||'',clave:ctx.clave||''})
    .then(function(d){ vistaPrevia(d, ctx); })
    .catch(function(){ abrir('<h3>Enviar informe</h3><p class="inf-mal">No he podido preparar el informe.</p><div class="inf-botones"><button class="sec" onclick="alineaCerrarInforme()">Cerrar</button></div>'); });
  };
  function vistaPrevia(d, ctx){
    var captura=(ctx.tipo==='captura');
    abrir('<h3>'+(captura?'Enviar lo grabado del panel':'Enviar informe a Alinea')+'</h3>'+
      '<p>'+(captura?'Gracias: con esto podemos añadir tu antena a la app. ':'Nos ayuda a arreglar el problema. ')+
      'Incluye la versión de la app, el error y las respuestas de la antena. <b>Hemos quitado tus contraseñas, cookies, direcciones IP y MAC</b>; '+
      'esto es exactamente lo que se enviará ('+(d.peticiones||0)+' peticiones):</p>'+
      '<pre>'+esc(d.vista||'')+'</pre>'+
      (d.aviso?'<p class="inf-aviso">⚠️ '+esc(d.aviso)+'. Para enviarlo necesitas internet: conéctate y pulsa Enviar.</p>':'')+
      '<label>¿Qué ha pasado? (opcional)</label><textarea id="infcom" maxlength="5000" placeholder="'+(captura?'Marca y modelo de la antena, versión de firmware si la sabes…':'Qué intentabas hacer…')+'"></textarea>'+
      '<label>Tu correo (opcional, para responderte)</label><input id="infmail" type="email" maxlength="200">'+
      '<div class="inf-botones"><button id="infenv">Enviar</button><button class="sec" onclick="alineaCerrarInforme()">Cancelar</button></div>'+
      '<div class="inf-msg" id="infmsg"></div>');
    document.getElementById('infenv').onclick=function(){
      var b=this; b.disabled=true; b.textContent='Enviando…';
      var m=document.getElementById('infmsg');
      post('/informe/enviar',{id:d.id,comentario:document.getElementById('infcom').value,email:document.getElementById('infmail').value})
      .then(function(r){
        if(r.ok){ m.className='inf-msg inf-ok'; m.textContent='¡Enviado! Muchas gracias.'; b.textContent='Enviado';
          setTimeout(cerrar,2500); }
        else { m.className='inf-msg inf-mal'; m.textContent=r.error||'No se pudo enviar.'; b.disabled=false; b.textContent='Reintentar'; }
      }).catch(function(){ m.className='inf-msg inf-mal'; m.textContent='No se pudo enviar.'; b.disabled=false; b.textContent='Reintentar'; });
    };
  }
  window.alineaCerrarInforme=cerrar;

  // Asistente de captura: abre el panel de la antena a través de la app y graba.
  window.alineaAyudar=function(ip, marca){
    abrir('<h3>Ayúdanos a añadir tu antena</h3>'+
      '<p>La app aún no sabe leer la señal de esta antena. Si nos dejas grabar cómo funciona su panel web, podremos añadirla. Solo hay que entrar en el panel como haces siempre:</p>'+
      '<p><b>1.</b> Escribe aquí la contraseña de la antena. <b>No se envía</b>: solo sirve para borrarla de lo grabado.</p>'+
      '<input id="infclave" type="password" placeholder="Contraseña de la antena" autocomplete="off">'+
      '<p style="margin-top:12px"><b>2.</b> Pulsa <b>Abrir el panel</b>. Se abre en tu navegador.<br><b>3.</b> Entra con tu usuario y contraseña y ve a la página donde se ve la <b>señal</b> (suele llamarse Estado, Status o Wireless). Espera a que cargue.<br><b>4.</b> Vuelve aquí y pulsa <b>He terminado</b>.</p>'+
      '<div class="inf-botones"><button id="infabrir">Abrir el panel</button><button class="sec" onclick="alineaCancelarCaptura()">Cancelar</button></div>'+
      '<div class="inf-msg" id="infmsg"></div>');
    document.getElementById('infabrir').onclick=function(){
      var clave=document.getElementById('infclave').value, m=document.getElementById('infmsg');
      post('/captura/iniciar',{ip:ip}).then(function(r){
        if(!r.ok){ m.className='inf-msg inf-mal'; m.textContent=r.error||'No pude abrir el panel.'; return; }
        if(typeof openExt==='function') openExt(r.url); else window.open(r.url,'_blank');
        grabando(ip, marca, clave, r.url);
      });
    };
  };
  function grabando(ip, marca, clave, url){
    abrir('<h3>Grabando el panel de la antena…</h3>'+
      '<p>Entra en el panel que se ha abierto en tu navegador y ve a la página de la señal. Si no se ha abierto, escribe en tu navegador: <b>'+esc(url)+'</b></p>'+
      '<div class="inf-cont" id="infcont">0</div><p style="text-align:center">peticiones grabadas</p>'+
      '<div class="inf-botones"><button id="infterm">He terminado</button><button class="sec" onclick="alineaCancelarCaptura()">Cancelar</button></div>');
    sondeo=setInterval(function(){ fetch('/captura/estado',{cache:'no-store'}).then(function(r){return r.json();}).then(function(e){
      var c=document.getElementById('infcont'); if(c) c.textContent=e.peticiones; }).catch(function(){}); },1500);
    document.getElementById('infterm').onclick=function(){
      if(sondeo){clearInterval(sondeo); sondeo=null;}
      window.alineaInforme({tipo:'captura',pantalla:'Captura del panel',marca:marca||'',ip:ip,clave:clave});
    };
  }
  // ---- Acerca de y aviso de versión nueva
  var WEB='https://alinea.palabrea.com/';
  function abrirWeb(ruta){ var u=WEB+(ruta||''); if(typeof openExt==='function') openExt(u); else window.open(u,'_blank'); }
  window.alineaWeb=abrirWeb;
  function fechaBonita(f){ try{ var p=f.split('-'); return new Date(+p[0],p[1]-1,+p[2]).toLocaleDateString('es-ES',{day:'numeric',month:'short',year:'numeric'}); }catch(e){ return f||''; } }
  window.alineaAcerca=function(){
    fetch('/version',{cache:'no-store'}).then(function(r){return r.json();}).catch(function(){ return {}; }).then(function(v){
      var cat=v.catalogo||{};
      abrir('<div style="display:flex;gap:14px;align-items:center;margin-bottom:12px"><img src="/icono.svg" alt="" style="width:64px;height:64px">'+
        '<div><h3 style="margin:0;font-size:20px">Alinea</h3><div style="color:#9aa7bd;font-size:13px">Versión '+esc(v.nucleo||'?')+' · beta<br>'+
        'Marcas: catálogo del '+esc(fechaBonita(cat.fecha))+(cat.origen==='embebido'?' (incluido en la app)':'')+'</div></div></div>'+
        '<p>Alinea tus antenas guiándote por el sonido. Proyecto <b>sin ánimo de lucro</b>, gratis y sin publicidad: hecho para ayudar. ¡Espero que te sea útil!</p>'+
        (v.nueva?'<p class="inf-aviso">⬆️ Hay una versión nueva: <b>'+esc(v.nueva)+'</b>. '+(v.actualizable?'<a href="javascript:void(0)" onclick="alineaActualizar()" style="color:#38bdf8;font-weight:700">Actualizar ahora</a>':'<a href="javascript:void(0)" onclick="alineaWeb(\'#descargas\')" style="color:#38bdf8">Descargar</a>')+'</p>':'')+
        '<div class="inf-botones"><button onclick="alineaWeb(\'\')">🌐 Web de Alinea</button><button onclick="alineaWeb(\'#ayuda\')">✉️ Contacta</button></div>'+
        '<div class="inf-botones" style="margin-top:10px"><button class="sec" onclick="alineaInforme({pantalla:\'Acerca de\'})">📝 Enviar informe</button><button class="sec" onclick="alineaCerrarInforme()">Cerrar</button></div>');
    });
  };
  // Aviso discreto en la pantalla de inicio si hay versión nueva publicada.
  window.alineaAvisoVersion=function(){
    fetch('/version',{cache:'no-store'}).then(function(r){return r.json();}).then(function(v){
      if(!v.nueva || document.getElementById('avisoversion')) return;
      var d=document.createElement('div'); d.id='avisoversion';
      d.style.cssText='margin:0 0 14px;padding:10px 14px;border-radius:12px;background:rgba(56,189,248,.10);border:1px solid rgba(56,189,248,.35);font-size:14px;max-width:540px;width:100%';
      d.innerHTML='⬆️ Hay una versión nueva de Alinea (<b>'+esc(v.nueva)+'</b>). '+(v.actualizable
        ?'<button onclick="alineaActualizar()" style="margin-left:6px;padding:6px 14px;border:0;border-radius:10px;font-weight:700;font-size:14px;cursor:pointer;color:#fff;background:linear-gradient(145deg,#0a84ff,#0040d0)">Actualizar ahora</button>'
        :'<a href="javascript:void(0)" onclick="alineaWeb(\'#descargas\')" style="color:#38bdf8;font-weight:700">Descargar</a>');
      var c=document.getElementById('card'); if(c&&c.parentNode) c.parentNode.insertBefore(d,c);
    }).catch(function(){});
  };
  // ---- Informes automáticos: aviso visible y botón para desactivarlos (o volver a activarlos).
  function pintarAuto(e){
    var el=document.getElementById('infauto'); if(!el) return;
    if(!e||!e.disponible){ el.style.display='none'; return; }
    el.style.display='';
    el.innerHTML=e.activo
      ?'📨 Para mejorar la app, Alinea envía informes automáticos cuando algo falla o conecta y un aviso de uso anónimo, sin direcciones IP ni contraseñas. <a class=link href="javascript:void(0)" onclick="alineaInformesAuto(false)" style="margin:0">Desactivar</a>'
      :'Los informes automáticos y el aviso de uso están desactivados. <a class=link href="javascript:void(0)" onclick="alineaInformesAuto(true)" style="margin:0">Activarlos</a> para ayudar a mejorar Alinea.';
  }
  window.alineaInformesAuto=function(activo){
    var p=(activo===undefined)?fetch('/informe/auto',{cache:'no-store'}).then(function(r){return r.json();}):post('/informe/auto',{activo:activo});
    p.then(pintarAuto).catch(function(){});
  };
  function iniciarAuto(){ window.alineaInformesAuto(); }
  if(document.readyState!=='loading') iniciarAuto(); else document.addEventListener('DOMContentLoaded',iniciarAuto);
  // ---- Actualizar con un clic: descarga comprobada (firma y huella) e instalación.
  var sondeoAct=null;
  window.alineaActualizar=function(){
    fetch('/version',{cache:'no-store'}).then(function(r){return r.json();}).catch(function(){ return {}; }).then(function(v){
      var win=(v.sistema==='windows');
      abrir('<h3>Actualizar Alinea'+(v.nueva?' a la versión '+esc(v.nueva):'')+'</h3>'+
        '<p id="actmsg">Descargando la versión nueva…</p>'+
        '<div style="height:10px;border-radius:6px;background:#0b1220;border:1px solid #24324d;overflow:hidden"><div id="actbarra" style="height:100%;width:0;background:linear-gradient(90deg,#0a84ff,#38bdf8);transition:width .3s"></div></div>'+
        '<p style="font-size:13px;color:#9aa7bd;margin-top:12px">Alinea se cerrará y se volverá a abrir sola con la versión nueva. Tus contraseñas guardadas se conservan.'+
        (win?' <b>Windows te preguntará si permites que la app haga cambios: pulsa Sí.</b>':'')+'</p>'+
        '<div class="inf-botones" id="actbotones"></div>');
      post('/actualizar',{}).then(function(r){
        if(!r.ok){ fallo(r.error); return; }
        sondeoAct=setInterval(function(){
          fetch('/actualizar/estado',{cache:'no-store'}).then(function(x){return x.json();}).then(function(e){
            var b=document.getElementById('actbarra'), m=document.getElementById('actmsg'); if(!b||!m) return;
            if(e.fase==='descargando'){ b.style.width=(e.progreso||0)+'%'; m.textContent='Descargando la versión nueva… '+(e.progreso||0)+' %'; }
            else if(e.fase==='instalando'){ b.style.width='100%'; m.innerHTML='<b>Instalando…</b> '+(win?'Si Windows pregunta, pulsa <b>Sí</b>. ':'')+'Alinea se cerrará y se abrirá sola en unos segundos.'; }
            else if(e.fase==='error'){ fallo(e.error); }
          }).catch(function(){ /* la app se está cerrando para actualizarse */ });
        },700);
      }).catch(function(){ fallo('No se pudo empezar la actualización.'); });
    });
    function fallo(msg){
      if(sondeoAct){clearInterval(sondeoAct); sondeoAct=null;}
      var m=document.getElementById('actmsg'); if(m){ m.className='inf-mal'; m.textContent=msg||'No se pudo actualizar.'; }
      var b=document.getElementById('actbotones');
      if(b) b.innerHTML='<button onclick="alineaActualizar()">Reintentar</button><button class="sec" onclick="alineaWeb(\'#descargas\')">Descargar desde la web</button><button class="sec" onclick="alineaCerrarInforme()">Cerrar</button>';
    }
  };
  window.alineaCancelarCaptura=function(){ post('/captura/cancelar',{}).catch(function(){}); cerrar(); };
})();
