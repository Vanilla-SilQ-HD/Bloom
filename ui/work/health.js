// The daemon keeps "on" during an outage. Only use a fresh sample from this session.
const vpnHealth=(()=>{
    const {store,emit,on}=__store;
    let active,poll,sample,initialDns,warningAt;
    const observed=[];
    let recent=[];

    // Keep the new messages together. The original en.json slot is full.
    const messages={
        retry:['Переподключить','Reconnect'],
        stillOn:['Отключение не подтверждено. Проверьте состояние VPN.','Disconnect not confirmed. Check the VPN status.'],
        checking:['Проверяем доступ…','Checking access…'],
        confirmed:['Подключено','Connected'],
        main:['Основной DNS','Primary DNS'],
        reserve:['Запасной DNS','Backup DNS'],
        both:['DNS параллельно','Parallel DNS'],
        local:['DNS устройств не перехватывается','Device DNS is not intercepted'],
        waiting:['DNS ещё не выбран','Waiting for DNS'],
        delayed:['Последняя проверка доступа через VPN прошла, но в отчёте ещё есть ошибка. Обновите диагностику.','The latest VPN check passed, but this report still shows an error. Refresh diagnostics.'],
        noBackup:['Сначала добавьте запасной DNS.','Add a backup DNS server first.'],
        no_wan:['Нет подключения к провайдеру. Проверьте WAN.','No connection to your ISP. Check the WAN link.'],
        isp_down:['Роутер не видит интернет. Проверьте связь с провайдером.','The router cannot reach the internet. Check your ISP connection.'],
        whitelist:['Напрямую открываются только некоторые сайты.','Only some sites are reachable without the VPN.'],
        direct_broken:['Прямые соединения прерываются. Проверьте доступ через VPN.','Direct connections drop. Check access through the VPN.'],
        vpn_server_down:['VPN-сервер не отвечает. Попробуйте другой сервер.','The VPN server is unreachable. Try another server.'],
        vpn_broken:['Нет доступа через VPN. Попробуйте переподключиться.','No internet access through the VPN. Try reconnecting.'],
        vpn_cut:['Передача данных через VPN обрывается. Попробуйте другой сервер.','Data transfer through the VPN is interrupted. Try another server.'],
        intercept_failed:['Не удалось направить трафик в VPN. Проверьте правила перехвата.','Could not route traffic through the VPN. Check interception rules.'],
        ok:['Сеть работает','Network is available'],
        other:['Состояние сети изменилось. Проверьте диагностику.','Network status changed. Check diagnostics.']
    };
    function word(code){
        return (Object.hasOwn(messages,code)?messages[code]:messages.other)[__i18n.lang()==='en'?1:0];
    }
    function explain(code,original){
        const key=({no_internet:'isp_down',isp_no_internet:'isp_down',vpn_unreachable:'vpn_broken'})[code]||code;
        return Object.hasOwn(messages,key)?word(key):original||word('other');
    }
    const now=()=>Date.now()+(store.skew||0);
    const warned=code=>store.state?.warnings?.some(w=>w.code===code);
    function probeStatus(){
        const age=now()-sample?.at;
        if(!active?.since||!(sample?.at>=active.since&&age>=0&&age<90000))return 0;
        return sample.vpnCut||sample.vpn===false?-1:sample.vpn===true?1:0;
    }
    // The router can report a problem on the direct path while the same
    // sample also shows a VPN failure. Keep the missing event for this tab.
    function history(events){
        const saved=(events||recent).filter(e=>e.verdict!=='ok');
        const extra=observed.filter(f=>!saved.some(e=>e.at===f.at&&e.verdict===f.verdict));
        return extra.concat(saved).sort((a,b)=>b.at-a.at).slice(0,5);
    }
    function check(c){
        return c.id==='vpn'&&!c.ok&&warned('vpn_unreachable')&&vpnHealth.status===1
            ?{...c,message:word('delayed')}:c;
    }
    function resolvers(){
        const state=store.state,d=store.settings?.dns||initialDns;
        if(state?.connection?.status!=='on'||d?.interceptLan===false)return [];
        const current=state?.dnsActive||state?.dnsNow;
        if(!current)return [];
        const backup=d?.fallbacks?.[0];
        return d?.parallel&&backup&&!state.dnsActive&&current===d.remote?[current,backup]:[current];
    }
    function dns(label,short=false){
        if((store.settings?.dns||initialDns)?.interceptLan===false)return word('local');
        const [current,backup]=resolvers();
        if(!current)return word('waiting');
        // Never show credentials, query strings or a DoH path on the dashboard.
        const show=addr=>label(String(addr).split(/[?#]/)[0].replace(/^([a-z]+:\/\/)[^/]*@/i,'$1'));
        if(store.state.dnsActive)return (short?'DNS':word('reserve'))+' · '+show(current);
        if(backup)return word('both')+' · '+show(current)+' + '+show(backup);
        return word('main')+' · '+show(current);
    }

    // Keep the result of a local start for a simultaneous manual stop.
    // The dashboard may still show the previous session or an idle state.
    let starting;
    async function connect(force){
        const job=starting={};
        try{
            const result=await __api.api.connect(force);
            job.connection=result?.connection;
            return result;
        }finally{
            if(starting===job)starting=null;
        }
    }

    // At startup the daemon can finish connecting while handling Disconnect.
    // Only retry a confirmed conflict on the very same VPN session.
    async function disconnect(current){
        const api=__api.api,requested=store.state.connection,job=starting;
        const reply=await api.disconnect(),c=reply?.connection;
        if(!current()||c?.status!=='on'||!c.since||!c.subscriptionId||!c.serverKey)return reply;
        const target=d=>d?.subscriptionId===c.subscriptionId&&d.serverKey===c.serverKey;
        const same=d=>target(d)&&d.status==='on'&&d.since===c.since;
        const pending=d=>target(d)&&(d.status==='connecting'||d.status==='reconnecting');
        const fresh=await api.state();
        if(!current())return fresh;
        const latest=store.state.connection;
        const local=same(job?.connection)&&(requested?.status==='off'||target(requested));
        if((local||same(requested)||pending(requested))&&same(fresh?.connection)&&
           (latest===requested||same(latest)||pending(requested)&&pending(latest)))return api.disconnect();
        return fresh;
    }

    async function reconnect(){
        if(store.pending||store.state?.connection?.status!=='on')return;
        const session=store.session;
        store.pending='reconnecting';
        emit('state',store.state);
        const current=()=>store.pending==='reconnecting'&&session===store.session&&store.state;
        try{
            const next=await connect(false);
            if(current()&&store.state.connection?.status!=='off'){
                store.pending=null;
                __model.setState(next);
            }
        }catch(e){
            if(current())__ui.toastError(e);
        }finally{
            if(store.pending==='reconnecting'&&session===store.session){
                store.pending=null;
                if(store.state)emit('state',store.state);
            }
        }
    }

    function watch(){
        const c=store.state?.connection;
        if(!store.state){
            observed.length=0;
            recent=[];
            starting=null;
            store.pending=null;
        }
        const same=active&&c?.status==='on'&&active.since===c.since&&
            active.serverKey===c.serverKey&&active.subscriptionId===c.subscriptionId;
        if(!same||!warned('vpn_unreachable'))warningAt=null;
        if(warned('vpn_unreachable'))warningAt??=now();
        if(same)return;
        clearTimeout(poll);
        active=sample=initialDns=null;
        if(c?.status!=='on')return;
        active=c;
        // The dashboard may be opened before Settings has ever loaded.
        // Keep only DNS for display, without overwriting a later settings edit.
        if(!store.settings?.dns)__api.api.settings().then(value=>{
            if(active!==c||store.settings?.dns||!value?.dns)return;
            initialDns=value.dns;
            emit('state',store.state);
        }).catch(()=>{});
        let last,failed=false;
        async function read(){
            let next;
            try{next=await __api.api.netprobe();}catch{}
            if(active!==c)return;
            const previous=vpnHealth.status;
            // A slow diagnostics request can time out. Reuse just the event
            // metadata, never a successful check or the router's full report.
            if(next?.events)recent=next.events.filter(e=>e.verdict!=='ok').slice(0,5)
                .map(({at,prevMs,verdict})=>({at,prevMs,verdict}));
            sample=next?.last?.sample;
            const result=probeStatus();
            if(result<0&&!failed&&!['vpn_server_down','vpn_broken','vpn_cut'].includes(next.last.verdict)){
                observed.unshift({at:sample.at,verdict:sample.vpnCut?'vpn_cut':'vpn_broken'});
                if(observed.length>5)observed.pop();
            }
            if(result)failed=result<0;
            const state=vpnHealth.checking?'checking':vpnHealth.status;
            poll=setTimeout(read,state===1?15000:5000);
            if(last!==state||previous!==vpnHealth.status){
                last=state;
                emit('state',store.state);
            }
        }
        read();
    }
    on('state',watch);
    return {watch,word,explain,history,check,dns,resolvers,connect,reconnect,disconnect,get checking(){
        const elapsed=now()-active?.since;
        return this.status===0&&elapsed>=0&&elapsed<90000;
    },get status(){
        if(warned('no_internet')||warned('intercept_failed'))return -1;
        const result=probeStatus();
        // A reachability warning can lag a successful check by a minute.
        // A success from before the warning must never hide a new outage.
        if(warned('vpn_unreachable')&&!(warningAt&&result===1&&sample.at>warningAt))return -1;
        return result;
    }};
})();
