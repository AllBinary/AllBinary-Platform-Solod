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
// jpackage org.allbinary.game.configuration.event

// jclass BaseChangedGameFeatureListener extends Object implements GameFeatureListenerInterface
// jfield BaseChangedGameFeatureListener logUtil gameFeatureUtil list changed
var BaseChangedGameFeatureListener__sinit int64 = 0
func BaseChangedGameFeatureListener__clinit() int64 {
    if (BaseChangedGameFeatureListener__sinit != 0) {
        return 0
    }
    BaseChangedGameFeatureListener__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BaseChangedGameFeatureListener__initFields(this int64) int64 {
    BaseChangedGameFeatureListener__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BaseChangedGameFeatureListener__uset_gameFeatureUtil(this, GameFeatureUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BaseChangedGameFeatureListener__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    BaseChangedGameFeatureListener__uset_changed(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BaseChangedGameFeatureListener__initFields(this)
    return 0
}
func BaseChangedGameFeatureListener__new_0() int64 {
    BaseChangedGameFeatureListener__clinit()
    var this int64 = jnew(jcid_BaseChangedGameFeatureListener, jsize_BaseChangedGameFeatureListener)
    _ = this
    BaseChangedGameFeatureListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseChangedGameFeatureListener__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_NOT_IMPLEMENTED(CommonStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_onGameFeatureChange_1__pO(this int64, p_gameFeatureEvent int64) int64 {
    var l_gameFeatureEvent int64 = p_gameFeatureEvent
    _ = l_gameFeatureEvent
        jm_putF_3__hSOS(BaseChangedGameFeatureListener__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_GAME_FEATURE_CHANGED(BaseChangedGameFeatureListener__uget_gameFeatureUtil(this))), jm_getWhatChanged_0(l_gameFeatureEvent))), this, jgetf_ON_GAME_FEATURE_CHANGE(BaseChangedGameFeatureListener__uget_gameFeatureUtil(this)))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hU(BaseChangedGameFeatureListener__uget_list(this), jm_getGameOption_0(l_gameFeatureEvent))
        if (jexc != 0) {
    return 0
    }
        jm_setChanged_1__hZ(this, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_add_1__pO(this int64, p_gameFeature int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        jm_add_1__hO__xFeature(BaseChangedGameFeatureListener__uget_list(this), l_gameFeature)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_remove_1__pO(this int64, p_gameFeature int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        jm_remove_1__hO__xFeature(BaseChangedGameFeatureListener__uget_list(this), l_gameFeature)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_setChanged_1__pZ(this int64, p_initialized int64) int64 {
    var l_initialized int64 = p_initialized
    _ = l_initialized
        BaseChangedGameFeatureListener__uset_changed(this, l_initialized)
        if jt(jnot(jm_isChanged_0(this))) {
            jm_clear_0(BaseChangedGameFeatureListener__uget_list(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_isChangedFeature_1__pO(this int64, p_gameFeature int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        var l_isChanged int64 = jm_contains_1__hO__xFeature(BaseChangedGameFeatureListener__uget_list(this), l_gameFeature)
        _ = l_isChanged
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a1d40d07b62b, "GameFeature: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xFeature(StringUtil__s_getInstance_0(), l_gameFeature))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_65e2db700463, " isFeature: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isFeature_1__hO__xFeature(Features__s_getInstance_0(), l_gameFeature))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6cc04bbb9b46, " isChanged: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, l_isChanged)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(BaseChangedGameFeatureListener__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_e780bf7835c8, "isChanged"))
        if (jexc != 0) {
    return 0
    }
        return l_isChanged
    return 0
    return 0
}
func BaseChangedGameFeatureListener__m_isChanged_0(this int64) int64 {
        return BaseChangedGameFeatureListener__uget_changed(this)
    return 0
    return 0
}
var jls_a1d40d07b62b int64 = 0
var jls_65e2db700463 int64 = 0
var jls_6cc04bbb9b46 int64 = 0
var jls_e780bf7835c8 int64 = 0

