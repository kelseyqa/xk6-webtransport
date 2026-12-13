// Package wt adds WebTransport support to k6 as k6/x/webtransport.
package wt

import (
	"go.k6.io/k6/v2/js/common"
	"go.k6.io/k6/v2/js/modules"
)

func init() {
	modules.Register("k6/x/webtransport", new(RootModule))
}

type RootModule struct{}

var (
	_ modules.Module   = &RootModule{}
	_ modules.Instance = &Connection{}
)

func (*RootModule) NewModuleInstance(vu modules.VU) modules.Instance {
	m, err := registerMetrics(vu)
	if err != nil {
		common.Throw(vu.Runtime(), err)
	}

	return &Connection{vu: vu, metrics: m}
}

func (c *Connection) Exports() modules.Exports {
	return modules.Exports{Default: c}
}
