package edition

import "fosyx-platform/features/license"

// licenseFromKey controleert key: in testmodus eerst de vaste testsleutels, anders EvaluateKey met rt.Pub.
func licenseFromKey(rt *Runtime, key string, env Env) (license.Payload, bool, error) {
	if rt.TestMode {
		if p, known, err := TestKeyResult(key, env.Now()); known {
			return p, true, err
		}
	}
	p, err := EvaluateKey(key, rt.Pub, env.Now())
	return p, false, err
}
