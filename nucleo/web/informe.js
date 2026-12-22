/* Informes a Alinea y asistente «Ayúdanos a añadir tu antena». Común a las pantallas del ordenador. */
(function(){
  // Estilo de las ventanas: el mismo de la app (/estilo.css).
  var css = '.inf-fondo{position:fixed;inset:0;background:rgba(13,13,13,.6);display:none;align-items:center;justify-content:center;padding:18px;z-index:50}'+
    '.inf-caja{background:var(--papel,#fff);color:var(--tinta,#0d0d0d);border:3px solid var(--tinta,#0d0d0d);border-radius:4px;max-width:640px;width:100%;max-height:88vh;overflow:auto;padding:22px;font-size:16px;line-height:1.5}'+
    '.inf-caja h3{margin:0 0 10px;font:800 24px/1.1 var(--rotulo,sans-serif);text-transform:uppercase;letter-spacing:.03em}.inf-caja p{margin:6px 0 10px}'+
    '.inf-caja pre{background:var(--fondo,#f4f6f2);border:2px solid var(--tinta,#0d0d0d);border-radius:4px;padding:10px;max-height:220px;overflow:auto;font-size:12px;white-space:pre-wrap;word-break:break-all;color:var(--tinta2,#3a3c37)}'+
    '.inf-caja label{margin:14px 0 6px}'+
    '.inf-caja input,.inf-caja textarea{width:100%;padding:10px 12px;border-radius:4px;border:2px solid var(--tinta,#0d0d0d);background:#fff;color:var(--tinta,#0d0d0d);font-size:16px;font-family:inherit;box-sizing:border-box}'+
    '.inf-caja textarea{min-height:90px}.inf-botones{display:flex;gap:10px;margin-top:18px;flex-wrap:wrap}'+
    '.inf-botones button{flex:1;min-width:150px;min-height:52px;padding:10px 14px;border:3px solid var(--tinta,#0d0d0d);border-radius:4px;font:700 16px/1.2 var(--letra,sans-serif);cursor:pointer;color:var(--tinta,#0d0d0d);background:var(--fluor,#d7f500)}'+
    '.inf-botones button:hover{background:var(--fluor2,#c3df00)}'+
    '.inf-botones button.sec{background:#fff}.inf-botones button.sec:hover{background:var(--papel2,#e9ece4)}.inf-botones button:disabled{opacity:.5;cursor:not-allowed}'+
    '.inf-msg{margin-top:12px;font-weight:700}.inf-ok{color:var(--verde,#00703c)}.inf-mal{color:var(--rojo,#d0003c)}'+
    '.inf-aviso{padding:10px 12px;background:var(--ambar-fondo,#fff1cc);border:2px solid var(--tinta,#0d0d0d);border-radius:4px;font-weight:700}'+
    '.inf-cont{font:800 44px/1 var(--rotulo,sans-serif);text-align:center;margin:12px 0}'+
    '.inf-caja:focus{outline:none}';
  var st=document.createElement('style'); st.textContent=css; document.head.appendChild(st);
  var fondo=document.createElement('div'); fondo.className='inf-fondo';
  fondo.innerHTML='<div class="inf-caja" id="infcaja" role="dialog" aria-modal="true" tabindex="-1"></div>';
  document.addEventListener('DOMContentLoaded',function(){ document.body.appendChild(fondo); });
  if(document.readyState!=='loading') document.body.appendChild(fondo);
  var caja=function(){ return document.getElementById('infcaja'); };
  function esc(s){var d=document.createElement('div');d.textContent=s==null?'':s;return d.innerHTML;}
  var focoAntes=null;
  function abrir(h){ var c=caja(), abierta=fondo.style.display==='flex';
    if(!abierta) focoAntes=document.activeElement;
    c.innerHTML=h; fondo.style.display='flex';
    var t=c.querySelector('h3'); if(t){ t.id='inftit'; c.setAttribute('aria-labelledby','inftit'); }
    c.focus(); }
  function cerrar(){ fondo.style.display='none'; if(sondeo){clearInterval(sondeo); sondeo=null;}
    if(focoAntes&&focoAntes.focus){ try{ focoAntes.focus(); }catch(e){} } focoAntes=null; }
  // Esc cierra (si se estaba grabando el panel, cancela la grabación); el foco no sale de la ventana.
  document.addEventListener('keydown',function(e){
    if(fondo.style.display!=='flex') return;
    if(e.key==='Escape'){ e.preventDefault(); if(sondeo) window.alineaCancelarCaptura(); else cerrar(); return; }
    if(e.key==='Tab'){ var f=caja().querySelectorAll('button:not([disabled]),a[href],input,textarea'); if(!f.length) return;
      var a=f[0], z=f[f.length-1];
      if(e.shiftKey&&(document.activeElement===a||document.activeElement===caja())){ e.preventDefault(); z.focus(); }
      else if(!e.shiftKey&&document.activeElement===z){ e.preventDefault(); a.focus(); } }
  });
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
      (d.aviso?'<p class="inf-aviso">'+esc(d.aviso)+'. Para enviarlo necesitas internet: conéctate y pulsa Enviar.</p>':'')+
      '<label for="infcom">¿Qué ha pasado? (opcional)</label><textarea id="infcom" maxlength="5000" placeholder="'+(captura?'Marca y modelo de la antena, versión de firmware si la sabes…':'Qué intentabas hacer…')+'"></textarea>'+
      '<label for="infmail">Tu correo (opcional, para responderte)</label><input id="infmail" type="email" maxlength="200">'+
      '<div class="inf-botones"><button id="infenv">Enviar</button><button class="sec" onclick="alineaCerrarInforme()">Cancelar</button></div>'+
      '<div class="inf-msg" id="infmsg" role="status"></div>');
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
      '<input id="infclave" type="password" placeholder="Contraseña de la antena" aria-label="Contraseña de la antena" autocomplete="off">'+
      '<p style="margin-top:12px"><b>2.</b> Pulsa <b>Abrir el panel</b>. Se abre en tu navegador.<br><b>3.</b> Entra con tu usuario y contraseña y ve a la página donde se ve la <b>señal</b> (suele llamarse Estado, Status o Wireless). Espera a que cargue.<br><b>4.</b> Vuelve aquí y pulsa <b>He terminado</b>.</p>'+
      '<div class="inf-botones"><button id="infabrir">Abrir el panel</button><button class="sec" onclick="alineaCancelarCaptura()">Cancelar</button></div>'+
      '<div class="inf-msg" id="infmsg" role="status"></div>');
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
  // Idioma: el del aparato; este enlace lo cambia a mano y se recuerda (cookie que lee el núcleo).
  window.alineaIdioma=function(){ var en=(window.ALINEA&&window.ALINEA.idioma)==='en';
    document.cookie='alinea_idioma='+(en?'es':'en')+'; path=/; max-age=31536000; SameSite=Lax'; location.reload(); };
  function fechaBonita(f){ try{ var p=f.split('-'); return new Date(+p[0],p[1]-1,+p[2]).toLocaleDateString('es-ES',{day:'numeric',month:'short',year:'numeric'}); }catch(e){ return f||''; } }
  window.alineaAcerca=function(){
    fetch('/version',{cache:'no-store'}).then(function(r){return r.json();}).catch(function(){ return {}; }).then(function(v){
      var cat=v.catalogo||{};
      abrir('<div style="display:flex;gap:14px;align-items:center;margin-bottom:12px"><img src="/icono.svg" alt="" style="width:64px;height:64px">'+
        '<div><h3 style="margin:0;font-size:20px">Alinea</h3><div style="color:var(--tinta2);font-size:15px">Versión '+esc(v.nucleo||'?')+' · beta<br>'+
        'Marcas: catálogo del '+esc(fechaBonita(cat.fecha))+(cat.origen==='embebido'?' (incluido en la app)':'')+'</div></div></div>'+
        '<p>Alinea tus antenas guiándote por el sonido. Proyecto <b>sin ánimo de lucro</b>, gratis y sin publicidad: hecho para ayudar. ¡Espero que te sea útil!</p>'+
        (v.nueva?'<p class="inf-aviso">Hay una versión nueva: <b>'+esc(v.nueva)+'</b>. '+(v.actualizable?'<button type="button" class="link" onclick="alineaActualizar()" style="font-weight:700">Actualizar ahora</button>':'<button type="button" class="link" onclick="alineaWeb(\'#descargas\')">Descargar</button>')+'</p>':'')+
        '<div class="inf-botones"><button onclick="alineaWeb(\'\')">Web de Alinea</button><button onclick="alineaWeb(\'#ayuda\')">Contacta</button></div>'+
        '<div class="inf-botones" style="margin-top:10px"><button class="sec" onclick="alineaInforme({pantalla:\'Acerca de\'})">Enviar informe</button><button class="sec" onclick="alineaCerrarInforme()">Cerrar</button></div>');
    });
  };
  // Aviso discreto en la pantalla de inicio si hay versión nueva publicada.
  window.alineaAvisoVersion=function(){
    fetch('/version',{cache:'no-store'}).then(function(r){return r.json();}).then(function(v){
      if(!v.nueva || document.getElementById('avisoversion')) return;
      var d=document.createElement('div'); d.id='avisoversion';
      d.style.cssText='margin:0 auto 14px;padding:10px 14px;border-radius:4px;background:var(--papel);border:3px solid var(--tinta);font-size:16px;font-weight:500;max-width:600px;width:calc(100% - 36px)';
      d.innerHTML='Hay una versión nueva de Alinea (<b>'+esc(v.nueva)+'</b>). '+(v.actualizable
        ?'<button onclick="alineaActualizar()" style="margin-left:6px;padding:6px 14px;border:2px solid var(--tinta);border-radius:4px;font-weight:700;font-size:15px;cursor:pointer;color:var(--fluor);background:var(--tinta)">Actualizar ahora</button>'
        :'<button type="button" class="link" onclick="alineaWeb(\'#descargas\')" style="font-weight:700">Descargar</button>');
      var c=document.getElementById('card'); if(c&&c.parentNode) c.parentNode.insertBefore(d,c);
    }).catch(function(){});
  };
  // ---- Informes automáticos: aviso visible y botón para desactivarlos (o volver a activarlos).
  function pintarAuto(e){
    var el=document.getElementById('infauto'); if(!el) return;
    if(!e||!e.disponible){ el.style.display='none'; return; }
    el.style.display='';
    el.innerHTML=e.activo
      ?'Para mejorar la app, Alinea envía informes automáticos cuando algo falla o conecta y un aviso de uso anónimo, sin direcciones IP ni contraseñas. <button type="button" class="link" onclick="alineaInformesAuto(false)">Desactivar</button>'
      :'Los informes automáticos y el aviso de uso están desactivados. <button type="button" class="link" onclick="alineaInformesAuto(true)">Activarlos</button> para ayudar a mejorar Alinea.';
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
        '<div style="height:18px;border-radius:4px;background:#fff;border:3px solid var(--tinta);overflow:hidden"><div id="actbarra" style="height:100%;width:0;background:var(--fluor);transition:width .3s"></div></div>'+
        '<p style="font-size:15px;color:var(--tinta2);margin-top:12px">Alinea se cerrará y se volverá a abrir sola con la versión nueva. Tus contraseñas guardadas se conservan.'+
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
