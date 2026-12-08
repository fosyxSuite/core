package hosts

import "net"

// url_DNS is een DNS-fout "naam bestaat niet", zoals de resolver die geeft (de sandbox heeft mogelijk geen DNS).
var url_DNS = net.DNSError{Err: "no such host", Name: "nope.invalid", IsNotFound: true}
