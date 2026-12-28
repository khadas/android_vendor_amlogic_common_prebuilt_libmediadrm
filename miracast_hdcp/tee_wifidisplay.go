package wifidisplay

import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/etc"
    "github.com/google/blueprint/proptools"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
)

func init() {
    android.RegisterModuleType("wifidisplay_go_defaults",
        wifidisplay_DefaultsFactory)
    android.RegisterModuleType("wfd_hdcp_ta_prebuilt_go_defaults",
        wfd_hdcp_ta_PrebuiltFirmwareFactory)
}

func wifidisplay_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "android.hardware.drm-service.wifidisplay",
            SrcPath: "vendor/amlogic/common/miracast-hdcp2",
            System: false,
            MultiArch: true,
        }
        proptools.BoolPtr(true)
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func wfd_hdcp_ta_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "807798e0-f011-11e5-a5fe-0002a5d5c51b.ta",
            SrcPath: "vendor/amlogic/common/miracast-hdcp2",
            System: false,
            MultiArch: false,
        }
        props.Enabled = proptools.BoolPtr(true)
        props.Filename = &info.FileString
        common.SetPrebultProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}
