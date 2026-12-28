package droidlogic_jcas
import (
    "android/soong/android"
    "android/soong/cc"
    "github.com/google/blueprint/proptools"
)

func init() {
    android.RegisterModuleType("droidlogic_jcas_jni_go_defaults", jcas_jni_go_DefaultsFactory)
}

func jcas_jni_go_DefaultsFactory() (android.Module) {
    module := cc.DefaultsFactory()
    android.AddLoadHook(module, func(ctx android.LoadHookContext) {
        type props struct {
            Enabled *bool
        }
        p := &props{}

        srcPath := "vendor/amlogic/common/JCasLib"
        if android.ExistentPathForSource(ctx, srcPath).Valid() == true {
            p.Enabled = proptools.BoolPtr(false)
        } else {
            p.Enabled = proptools.BoolPtr(true)
        }
        ctx.AppendProperties(p)
    })
    return module
}
