package hostperms

import "fosyx-platform/features/hosts"

// ConnLike is de Proxmox-verbinding van de hosts-feature (met ontsleuteld token; verbergt het geheim in tekst).
type ConnLike = hosts.Conn
