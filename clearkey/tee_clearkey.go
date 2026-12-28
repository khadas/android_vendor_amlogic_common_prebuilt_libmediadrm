package tee_clearkey
import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/etc"
    "github.com/google/blueprint/proptools"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
)

func init() {
    android.RegisterModuleType("libclearkeydrm_go_defaults",
                                      libclearkeydrm_DefaultsFactory)
    android.RegisterModuleType("tee_clearkey_go_defaults",
                                      tee_clearkey_DefaultsFactory)
    android.RegisterModuleType("clearkey_ta_prebuilt_go_defaults",
                                      clearkey_ta_PrebuiltFirmwareFactory)
}

func libclearkeydrm_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libclearkeydrm.so",
            SrcPath: "vendor/amlogic/common/clearkey",
            System: false,
            MultiArch: true,
        }
        props.Enabled = proptools.BoolPtr(true)
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func tee_clearkey_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "android.hardware.drm-service.clearkey.secure",
            SrcPath: "vendor/amlogic/common/clearkey",
            System: false,
            MultiArch: true,
        }
        props.Enabled = proptools.BoolPtr(true)
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func clearkey_ta_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "1077efec-c0b2-4d02-ace3-3c1e52e2fb4b.ta",
            SrcPath: "vendor/amlogic/common/clearkey",
            System: false,
            MultiArch: false,
        }
        props.Filename = &info.FileString
        props.Enabled = proptools.BoolPtr(true)
        common.SetPrebultProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}
