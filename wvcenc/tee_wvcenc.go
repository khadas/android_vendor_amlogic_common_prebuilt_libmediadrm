package tee_wvcenc

import (
    "android/soong/android"
    "android/soong/cc"
    "android/soong/etc"
    "github.com/google/blueprint/proptools"
    "android/soong/vendor/amlogic/common/prebuilt/libmediadrm/common"
)

func init() {
    android.RegisterModuleType("liboemcrypto_go_defaults", liboemcrypto_DefaultsFactory)
    android.RegisterModuleType("wvcenc_ta_prebuilt_go_defaults", wvcenc_ta_PrebuiltFirmwareFactory)
    android.RegisterModuleType("wvcenc_ta_lib_prebuilt_go_defaults", wvcenc_ta_lib_PrebuiltFirmwareFactory)
    android.RegisterModuleType("wvcenc_crypto_ta_lib_prebuilt_go_defaults", wvcenc_crypto_ta_lib_PrebuiltFirmwareFactory)
}

func liboemcrypto_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.Props
        info := common.Information{
            FileString: "liboemcrypto.so",
            SrcPath: "vendor/amlogic/common/widevine",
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

func wvcenc_ta_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "e043cde0-61d0-11e5-9c26-0002a5d5c51b.ta",
            SrcPath: "vendor/amlogic/common/widevine",
            System: false,
            MultiArch: false,
        }
        vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
        props.Enabled = proptools.BoolPtr(true)
        if vconfig.String("widevine_oemcrypto_level") != "1" {
            props.Enabled = proptools.BoolPtr(false)
        }
        common.SetPrebultProps(ctx, &props, info)
        p := &props
        ctx.AppendProperties(p)
    })
    return module
}

func wvcenc_ta_lib_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "e043cde0-61d0-11e5-9c26-0002a5d5c51b.ta",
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

func wvcenc_crypto_ta_lib_PrebuiltFirmwareFactory() (android.Module) {
    module := etc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        var props common.PrebuiltProps
        info := common.Information{
            FileString: "e014470e-e92a-3c26-1a0e-b8eae746ac07.ta",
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
