package tee_secmem
import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/etc"
    "github.com/google/blueprint/proptools"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
)

func init() {
    android.RegisterModuleType("libsecmem_go_defaults",   libsecmem_DefaultsFactory)
    android.RegisterModuleType("libsecmem_sys_go_defaults", libsecmem_sys_DefaultsFactory)
    android.RegisterModuleType("secmem_ta_prebuilt_go_defaults", secmem_ta_PrebuiltFirmwareFactory)
}

func libsecmem_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libsecmem.so",
            SrcPath: "vendor/amlogic/common/libsecmem",
            System: false,
            MultiArch: true,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.Bool("omx_with_optee_tvp") == false {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func libsecmem_sys_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libsecmem_sys.so",
            SrcPath: "vendor/amlogic/common/libsecmem",
            System: true,
            MultiArch: true,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.Bool("omx_with_optee_tvp") == false {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func secmem_ta_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "2c1a33c0-44cc-11e5-bc3b-0002a5d5c51b.ta",
            SrcPath: "vendor/amlogic/common/libsecmem",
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
