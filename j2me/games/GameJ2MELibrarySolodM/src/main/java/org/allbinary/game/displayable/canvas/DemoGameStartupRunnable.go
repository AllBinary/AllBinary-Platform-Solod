//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.game.displayable.canvas

// jclass DemoGameStartupRunnable extends ABRunnable
// jfield DemoGameStartupRunnable logUtil demoCanvas
var DemoGameStartupRunnable__sinit int64 = 0
var DemoGameStartupRunnable__sv_TYPE int64 = 0
func DemoGameStartupRunnable__sget_TYPE() int64 {
    DemoGameStartupRunnable__clinit()
    return DemoGameStartupRunnable__sv_TYPE
    return 0
}
func DemoGameStartupRunnable__sset_TYPE(v int64) int64 {
    DemoGameStartupRunnable__clinit()
    DemoGameStartupRunnable__sv_TYPE = v
    return v
    return 0
}
func DemoGameStartupRunnable__clinit() int64 {
    if (DemoGameStartupRunnable__sinit != 0) {
        return 0
    }
    DemoGameStartupRunnable__sinit = 1
    ABRunnable__clinit()
    DemoGameStartupRunnable__sv_TYPE = 4
    return 0
    return 0
}
func DemoGameStartupRunnable__initFields(this int64) int64 {
    DemoGameStartupRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DemoGameStartupRunnable__init_1(this int64, p_demoCanvas int64) int64 {
    var l_demoCanvas int64 = p_demoCanvas
    _ = l_demoCanvas
    ABRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DemoGameStartupRunnable__initFields(this)
        DemoGameStartupRunnable__uset_demoCanvas(this, l_demoCanvas)
    return 0
    return 0
}
func DemoGameStartupRunnable__new_1(p_demoCanvas int64) int64 {
    DemoGameStartupRunnable__clinit()
    var this int64 = jnew(jcid_DemoGameStartupRunnable, jsize_DemoGameStartupRunnable)
    _ = this
    DemoGameStartupRunnable__init_1(this, p_demoCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoGameStartupRunnable__m_run_0(this int64) int64 {
        for {
            jm_setRunning_1__hZ(this, 1)
            if (jexc != 0) {
    break
    }
            jm_stopGameDemo_0(DemoGameStartupRunnable__uget_demoCanvas(this))
            if (jexc != 0) {
    break
    }
            jm_create_0(DemoGameStartupRunnable__uget_demoCanvas(this))
            if (jexc != 0) {
    break
    }
            jm_start_0(DemoGameStartupRunnable__uget_demoCanvas(this))
            if (jexc != 0) {
    break
    }
            jm_setRunning_1__hZ(this, 0)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_setRunning_1__hZ(this, 0)
            if (jexc != 0) {
    return 0
    }
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(DemoGameStartupRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DemoGameStartupRunnable__m_getType_0(this int64) int64 {
        return DemoGameStartupRunnable__sget_TYPE()
    return 0
    return 0
}

