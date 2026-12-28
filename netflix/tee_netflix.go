package tee_netflix
import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
    "github.com/google/blueprint/proptools"
)

func init() {
    android.RegisterModuleType("libtee_hal_go_defaults", libtee_hal_DefaultsFactory)
    android.RegisterModuleType("libtee_hal_aidl_go_defaults", libtee_hal_aidl_DefaultsFactory)
}

func libtee_hal_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libtee-hal.so",
            SrcPath: "vendor/amlogic/common/netflix",
            System: false,
            MultiArch: true,
        }

        sdkVersion := ctx.Config().PlatformSdkVersion()
        if (sdkVersion.FinalOrFutureInt() >= 35) {
            info.FileString = "aidl/libtee-hal.so"
        }

        props.Enabled = proptools.BoolPtr(true)
        common.SetProps(ctx, &props, info)
        p := &props
        if(ctx.DeviceConfig().DeviceArch() != "arm" && ctx.DeviceConfig().DeviceArch() != "arm64"){
           p.Enabled = proptools.BoolPtr(false)
        }
        ctx.AppendProperties(p)
    })
    return module
}

func libtee_hal_aidl_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        sdkVersion := ctx.Config().PlatformSdkVersion()
        if (sdkVersion.FinalOrFutureInt() < 35) {
            return
        }

        var props common.Props
        info := common.Information{
            FileString: "aidl/libtee-hal-aidl-static.a",
            SrcPath: "vendor/amlogic/common/netflix",
            System: false,
            MultiArch: true,
        }

        props.Enabled = proptools.BoolPtr(true)
        common.SetProps(ctx, &props, info)
        p := &props
        if(ctx.DeviceConfig().DeviceArch() != "arm" && ctx.DeviceConfig().DeviceArch() != "arm64"){
           p.Enabled = proptools.BoolPtr(false)
        }
        ctx.AppendProperties(p)
    })
    return module
}


