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

// jclass GameCanvasRunnable extends GameRunnable
// jfield GameCanvasRunnable logUtil gameTickDisplayInfoSingleton allBinaryGameCanvas gameTickTimeDelayHelper
var GameCanvasRunnable__sinit int64 = 0
func GameCanvasRunnable__clinit() int64 {
    if (GameCanvasRunnable__sinit != 0) {
        return 0
    }
    GameCanvasRunnable__sinit = 1
    GameRunnable__clinit()
    return 0
    return 0
}
func GameCanvasRunnable__initFields(this int64) int64 {
    GameCanvasRunnable__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameCanvasRunnable__uset_gameTickDisplayInfoSingleton(this, GameTickDisplayInfoSingleton__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameCanvasRunnable__uset_gameTickTimeDelayHelper(this, GameTickTimeDelayHelperFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameCanvasRunnable__init_1(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    GameRunnable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameCanvasRunnable__initFields(this)
        GameCanvasRunnable__uset_allBinaryGameCanvas(this, l_allBinaryGameCanvas)
    return 0
    return 0
}
func GameCanvasRunnable__new_1(p_allBinaryGameCanvas int64) int64 {
    GameCanvasRunnable__clinit()
    var this int64 = jnew(jcid_GameCanvasRunnable, jsize_GameCanvasRunnable)
    _ = this
    GameCanvasRunnable__init_1(this, p_allBinaryGameCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameCanvasRunnable__m_run_0(this int64) int64 {
        for {
            jm_setStartTime_1__hL(jm_getLoopTimeHelperP_0(GameCanvasRunnable__uget_allBinaryGameCanvas(this)), jm_setStartTime_0(GameCanvasRunnable__uget_gameTickTimeDelayHelper(this)))
            if (jexc != 0) {
    break
    }
            jm_update_0(GameCanvasRunnable__uget_gameTickDisplayInfoSingleton(this))
            if (jexc != 0) {
    break
    }
            jm_processGame_0(GameCanvasRunnable__uget_allBinaryGameCanvas(this))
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
            jm_put_4__hSOSU(GameCanvasRunnable__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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
func GameCanvasRunnable__m_processLoopSleep_0(this int64) int64 {
        jm_processLoopSleep_0(GameCanvasRunnable__uget_allBinaryGameCanvas(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

