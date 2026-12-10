chain tutorial_ping BF_HOOK_NF_LOCAL_OUT{priorities=101-102} ACCEPT
    rule
        ip4.daddr eq 127.0.0.1
        ip4.proto eq icmp
        icmp.type eq echo-request
        counter
        DROP
