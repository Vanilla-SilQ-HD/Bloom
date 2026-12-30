// The daemon keeps "on" during an outage. Only use a fresh sample from this session.
const vpnHealth=(()=>{
    const {store,emit,on}=__store;
    let active,poll,sample;

    function watch(){
        const c=store.state?.connection;
        if(active&&c?.status==='on'&&active.since===c.since&&
            active.serverKey===c.serverKey&&active.subscriptionId===c.subscriptionId)return;
        clearTimeout(poll);
        active=sample=null;
        if(c?.status!=='on')return;
        active=c;
        let last=0;
        async function read(){
            let next;
            try{next=(await __api.api.netprobe())?.last?.sample;}catch{}
            if(active!==c)return;
            sample=next;
            poll=setTimeout(read,15000);
            if(last!==vpnHealth.status){
                last=vpnHealth.status;
                emit('state',store.state);
            }
        }
        read();
    }
    on('state',watch);
    return {watch,get status(){
        if(store.state?.warnings?.some(w=>['no_internet','vpn_unreachable','intercept_failed'].includes(w.code)))return -1;
        const age=Date.now()+(store.skew||0)-sample?.at;
        if(!active?.since||!(sample?.at>=active.since&&age>=0&&age<90000))return 0;
        return sample.vpnCut||sample.vpn===false?-1:sample.vpn===true?1:0;
    }};
})();
