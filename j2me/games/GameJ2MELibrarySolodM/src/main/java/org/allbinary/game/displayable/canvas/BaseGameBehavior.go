// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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

// jclass BaseGameBehavior extends DemoGameBehavior
var BaseGameBehavior__sinit int64 = 0
var BaseGameBehavior__sv_instanceC int64 = 0
func BaseGameBehavior__sget_instanceC() int64 {
    BaseGameBehavior__clinit()
    return BaseGameBehavior__sv_instanceC
    return 0
}
func BaseGameBehavior__sset_instanceC(v int64) int64 {
    BaseGameBehavior__clinit()
    BaseGameBehavior__sv_instanceC = v
    return v
    return 0
}
func BaseGameBehavior__clinit() int64 {
    if (BaseGameBehavior__sinit != 0) {
        return 0
    }
    BaseGameBehavior__sinit = 1
    DemoGameBehavior__clinit()
    BaseGameBehavior__sv_instanceC = BaseGameBehavior__new_0()
    return 0
    return 0
}
func BaseGameBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func BaseGameBehavior__init_0(this int64) int64 {
    DemoGameBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BaseGameBehavior__initFields(this)
    return 0
}
func BaseGameBehavior__new_0() int64 {
    BaseGameBehavior__clinit()
    var this int64 = jnew(jcid_BaseGameBehavior, jsize_BaseGameBehavior)
    _ = this
    BaseGameBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseGameBehavior__s_getInstance_0() int64 {
    BaseGameBehavior__clinit()
        return BaseGameBehavior__sget_instanceC()
    return 0
    return 0
}
func BaseGameBehavior__m_init_0(this int64) int64 {
        var l_gameAdState int64 = jm_getCurrentInstance_0(GameAdStateFactory__s_getInstance_0())
        _ = l_gameAdState
        if (jexc != 0) {
    return 0
    }
        jm_playingAdState_0(l_gameAdState)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_pause_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL_AS_GAME_THREAD(OpenGLFeatureFactory__s_getInstance_0()))) {
            var l_currentDisplayableFactory int64 = CurrentDisplayableFactory__s_getInstance_0()
            _ = l_currentDisplayableFactory
            if (jexc != 0) {
    return 0
    }
            jm_setRunnable_1__hU(l_currentDisplayableFactory, jgetf_gamePauseRunnable(l_allBinaryGameCanvas))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseGameBehavior__m_unPause_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        if jt(jm_isDefault_1__hU(Features__s_getInstance_0(), jgetf_OPENGL_AS_GAME_THREAD(OpenGLFeatureFactory__s_getInstance_0()))) {
            var l_currentDisplayableFactory int64 = CurrentDisplayableFactory__s_getInstance_0()
            _ = l_currentDisplayableFactory
            if (jexc != 0) {
    return 0
    }
            jm_setRunnable_1__hU(l_currentDisplayableFactory, jgetf_gameRunnable(l_allBinaryGameCanvas))
            if (jexc != 0) {
    return 0
    }
            jm_setDisplayable_1__hO__xAllBinaryGameCanvas(l_currentDisplayableFactory, l_allBinaryGameCanvas)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseGameBehavior__m_updateTouch_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_updateTouch2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_updateScreenButtonPaintable_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_updateScreenButtonPaintable2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_setGameState_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_updateGameState_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_removeAllGameKeyInputListeners_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_removeAllGameKeyInputListeners2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_updateEndGameProcessor_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_updateEndGameProcessor2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_buildGame_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_buildGame2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_run_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        jm_run2_0(l_allBinaryGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseGameBehavior__m_setHighScore_6__pOOSLZZ(this int64, p_abeClientInformation int64, p_allBinaryGameCanvas int64, p_name int64, p_score int64, p_autoSubmit int64, p_isLast int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
    var l_name int64 = p_name
    _ = l_name
    var l_score int64 = p_score
    _ = l_score
    var l_autoSubmit int64 = p_autoSubmit
    _ = l_autoSubmit
    var l_isLast int64 = p_isLast
    _ = l_isLast
        jm_setHighScore2_5__hOSLZZ__xAbeClientInformationInterface_String_long_boolean_boolean(l_allBinaryGameCanvas, l_abeClientInformation, l_name, l_score, l_autoSubmit, l_isLast)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

