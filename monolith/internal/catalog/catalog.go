package catalog

import (
	bffbbsmodule "bff_bbs/module"
	bffbbsadminmodule "bff_bbs_admin/module"
	commonmodule "common/pkg/module"
	contentmodule "content/module"
	economymodule "economy/module"
	immodule "im/module"
	notifymodule "notify/module"
	platformmodule "platform/module"
	realtimehubmodule "realtime_hub/module"
	schedulermodule "scheduler/module"
	usermodule "user/module"
)

// Descriptors 声明单体当前装配的业务模块。
var Descriptors = []commonmodule.Descriptor{
	Named("bff_bbs", bffbbsmodule.Descriptor()),
	Named("bff_bbs_admin", bffbbsadminmodule.Descriptor()),
	Named("content", contentmodule.Descriptor()),
	Named("economy", economymodule.Descriptor()),
	Named("im", immodule.Descriptor()),
	Named("notify", notifymodule.Descriptor()),
	Named("platform", platformmodule.Descriptor()),
	Named("realtime_hub", realtimehubmodule.Descriptor()),
	Named("scheduler", schedulermodule.Descriptor()),
	Named("user", usermodule.Descriptor()),
}

// Named 用配置模块名覆盖模块描述中的默认名称。
func Named(name string, descriptor commonmodule.Descriptor) commonmodule.Descriptor {
	descriptor.Name = name
	return descriptor
}
