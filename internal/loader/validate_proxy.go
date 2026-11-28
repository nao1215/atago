package loader

import (
	"github.com/nao1215/atago/internal/diag"
	"github.com/nao1215/atago/internal/security/proxyguard"
	"github.com/nao1215/atago/internal/spec"
)

func validateProxy(add addFunc, where string, ms *spec.MockServer) {
	if ms.Upstream == "" {
		if ms.AllowRemote {
			add(diag.RequiredKey, "%s.allow_remote requires upstream", where)
		}
		return
	}
	if len(ms.Routes) > 0 {
		add(diag.ExclusiveKeys, "%s.upstream cannot combine with routes", where)
	}
	if len(spec.VarRefs(ms.Upstream)) == 0 {
		if _, err := proxyguard.ProxyURL(ms.Upstream, ms.AllowRemote); err != nil {
			add(diag.BadFormat, "%s.upstream: %v", where, err)
		}
	}
}
