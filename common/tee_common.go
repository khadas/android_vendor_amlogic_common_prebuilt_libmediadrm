package common

import (
    "fmt"
    "strings"
    "android/soong/etc"
    "android/soong/android"
    "github.com/google/blueprint/proptools"
)

type Props struct {
    Enabled *bool
    system_ext_specific *bool
    Arch struct {
        Arm struct {
            Srcs []string
        }
        Arm64 struct {
            Srcs []string
        }
    }
}

type PrebuiltProps struct {
    Enabled *bool
    Src *string
    Filename *string
}

type Information struct {
    FileString string
    SrcPath string
    System bool
    MultiArch bool
}

func stringToSlice(input string) []string {
    result := strings.Split(input, " ")
    return result
}

func init() {
    RegisterPrebuiltTaBuildComponents(android.InitRegistrationContext)
}

func RegisterPrebuiltTaBuildComponents(ctx android.RegistrationContext) {
    ctx.RegisterModuleType("prebuilt_ta", PrebuiltTAFactory)
}

func PrebuiltTAFactory() android.Module {
    module := &etc.PrebuiltEtc{}
    etc.InitPrebuiltEtcModule(module, "lib/teetz")
    android.InitAndroidArchModule(module, android.DeviceSupported, android.MultilibFirst)
    android.InitDefaultableModule(module)
    return module
}

func SetProps(ctx android.LoadHookContext, props *Props, info Information) {
    vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
    tdk_ver := vconfig.String("tdk_version")
    if android.ExistentPathForSource(ctx, info.SrcPath).Valid() == true {
        props.Enabled = proptools.BoolPtr(false)
    }
    if (info.System) {
        sdkVersion := ctx.Config().PlatformSdkVersion()
        if (sdkVersion.FinalOrFutureInt() > 30) {
            props.system_ext_specific = proptools.BoolPtr(true)
        }
    }
    if tdk_ver == "TDK24" || tdk_ver == "TDK38" {
        tdk_ver = "v3.8.0"
    } else if tdk_ver == "TDK318" {
        tdk_ver = "v3.18.0"
    } else if tdk_ver == "TDK44" {
        tdk_ver = "v4.4.0"
    } else {
        tdk_ver = "v3.8.0"
    }
    props.Arch.Arm.Srcs = stringToSlice(fmt.Sprintf("%s/%s/%s", tdk_ver,
                                                           "arm",info.FileString))
    if (info.MultiArch) {
        props.Arch.Arm64.Srcs = stringToSlice(fmt.Sprintf("%s/%s/%s", tdk_ver,
                                                                 "arm64", info.FileString))
    }
}

func SetPrebultProps(ctx android.LoadHookContext, props *PrebuiltProps, info Information) {
    vconfig := ctx.Config().VendorConfig("amlogic_vendorconfig")
    tdk_ver := vconfig.String("tdk_version")
    soc_type := vconfig.String("aml_soc_type")
    var src_ta string = ""

    if android.ExistentPathForSource(ctx, info.SrcPath).Valid() == true {
        props.Enabled = proptools.BoolPtr(false)
    }

    if tdk_ver == "TDK24" {
        src_ta = fmt.Sprintf("ta/v2/signed/%s", info.FileString)
    } else {
        if soc_type == "" {
            src_ta = fmt.Sprintf("ta/v3/signed/%s", info.FileString)
        } else {
            src_ta = fmt.Sprintf("ta/v3/dev/%s/%s", soc_type, info.FileString)
        }
    }

    props.Src = &src_ta
}
