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

// jclass RunnableCanvasSingleThreadStartRunnable extends GameRunnable
// jfield RunnableCanvasSingleThreadStartRunnable logUtil runnableCanvas
var RunnableCanvasSingleThreadStartRunnable__sinit int64 = 0
func RunnableCanvasSingleThreadStartRunnable__clinit() int64 {
    if (RunnableCanvasSingleThreadStartRunnable__sinit != 0) {
        return 0
    }
    RunnableCanvasSingleThreadStartRunnable__sinit = 1
    GameRunnable__clinit()
    return 0
    return 0
}
func RunnableCanvasSingleThreadStartRunnable__initFields(this int64) int64 {
    RunnableCanvasSingleThreadStartRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RunnableCanvasSingleThreadStartRunnable__init_1(this int64, p_demoCanvas int64) int64 {
    var l_demoCanvas int64 = p_demoCanvas
    _ = l_demoCanvas
    GameRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RunnableCanvasSingleThreadStartRunnable__initFields(this)
        RunnableCanvasSingleThreadStartRunnable__uset_runnableCanvas(this, l_demoCanvas)
    return 0
    return 0
}
func RunnableCanvasSingleThreadStartRunnable__new_1(p_demoCanvas int64) int64 {
    RunnableCanvasSingleThreadStartRunnable__clinit()
    var this int64 = jnew(jcid_RunnableCanvasSingleThreadStartRunnable, jsize_RunnableCanvasSingleThreadStartRunnable)
    _ = this
    RunnableCanvasSingleThreadStartRunnable__init_1(this, p_demoCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RunnableCanvasSingleThreadStartRunnable__m_run_0(this int64) int64 {
        for {
            jm_run_0(RunnableCanvasSingleThreadStartRunnable__uget_runnableCanvas(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(RunnableCanvasSingleThreadStartRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
func RunnableCanvasSingleThreadStartRunnable__m_processLoopSleep_0(this int64) int64 {
        jm_processLoopSleep_0(RunnableCanvasSingleThreadStartRunnable__uget_runnableCanvas(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

