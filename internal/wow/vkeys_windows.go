//go:build windows

package wow

const (
	vkReturn    = 0x0D
	vkTab       = 0x09
	vkShift     = 0x10
	vkLShift    = 0xA0
	vkRShift    = 0xA1
	vkF         = 0x46
	vkG         = 0x47
	vkM         = 0x4D
	vkR         = 0x52
	vkControl   = 0x11
	vkLControl  = 0xA2
	vkRControl  = 0xA3
	vkMenu      = 0x12 // Alt
	vkUp        = 0x26
	vkDown      = 0x28
	vkSpace     = 0x20
	vkA         = 0x41
	vkD         = 0x44
	vkE         = 0x45
	vkQ         = 0x51
	vkS         = 0x53
	vkW         = 0x57
	vk0         = 0x30
	vkF1        = 0x70
	vkOEMPeriod = 0xBE
	vkOEMMinus  = 0xBD
	vkOEM2      = 0xBF
)

const (
	modAlt     = 0x0001
	modControl = 0x0002
	modShift   = 0x0004
)
