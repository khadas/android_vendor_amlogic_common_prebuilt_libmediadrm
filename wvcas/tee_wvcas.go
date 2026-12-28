package tee_wvcas
import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/etc"
    "github.com/google/blueprint/proptools"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
)

func init() {
    android.RegisterModuleType("libwvmediacas_go_defaults", libwvmediacas_DefaultsFactory)
    android.RegisterModuleType("libdec_ca_wvcas_go_defaults", libdec_ca_wvcas_DefaultsFactory)
    android.RegisterModuleType("libdec_ca_wvcas_system_go_defaults", libdec_ca_wvcas_system_DefaultsFactory)
    android.RegisterModuleType("wvcas_ta_prebuilt_go_defaults", wvcas_ta_PrebuiltFirmwareFactory)
}

func libwvmediacas_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libwvmediacas.so",
            SrcPath: "vendor/widevine/libwvmediacas",
            System: false,
            MultiArch: true,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.String("widevine_oemcrypto_level") != "1" {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func libdec_ca_wvcas_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libdec_ca_wvcas.so",
            SrcPath: "vendor/amlogic/common/widevinecas",
            System: false,
            MultiArch: false,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.String("widevine_oemcrypto_level") != "1" {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func libdec_ca_wvcas_system_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "libdec_ca_wvcas.system.so",
            SrcPath: "vendor/amlogic/common/widevinecas",
            System: false,
            MultiArch: false,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.String("widevine_oemcrypto_level") != "1" {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func wvcas_ta_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "e043cde0-61d0-11e5-9c26-0002a5d5c5ca.ta",
            SrcPath: "vendor/amlogic/common/widevine",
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
