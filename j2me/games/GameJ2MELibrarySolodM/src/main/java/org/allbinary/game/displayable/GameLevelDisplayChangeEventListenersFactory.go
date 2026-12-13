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
// jpackage org.allbinary.game.displayable

// jclass GameLevelDisplayChangeEventListenersFactory extends Object
// jfield GameLevelDisplayChangeEventListenersFactory list
var GameLevelDisplayChangeEventListenersFactory__sinit int64 = 0
var GameLevelDisplayChangeEventListenersFactory__sv_instance int64 = 0
func GameLevelDisplayChangeEventListenersFactory__sget_instance() int64 {
    GameLevelDisplayChangeEventListenersFactory__clinit()
    return GameLevelDisplayChangeEventListenersFactory__sv_instance
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__sset_instance(v int64) int64 {
    GameLevelDisplayChangeEventListenersFactory__clinit()
    GameLevelDisplayChangeEventListenersFactory__sv_instance = v
    return v
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__clinit() int64 {
    if (GameLevelDisplayChangeEventListenersFactory__sinit != 0) {
        return 0
    }
    GameLevelDisplayChangeEventListenersFactory__sinit = 1
    Object__clinit()
    GameLevelDisplayChangeEventListenersFactory__sv_instance = GameLevelDisplayChangeEventListenersFactory__new_0()
    return 0
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__initFields(this int64) int64 {
    GameLevelDisplayChangeEventListenersFactory__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameLevelDisplayChangeEventListenersFactory__initFields(this)
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__new_0() int64 {
    GameLevelDisplayChangeEventListenersFactory__clinit()
    var this int64 = jnew(jcid_GameLevelDisplayChangeEventListenersFactory, jsize_GameLevelDisplayChangeEventListenersFactory)
    _ = this
    GameLevelDisplayChangeEventListenersFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__s_getInstance_0() int64 {
    GameLevelDisplayChangeEventListenersFactory__clinit()
        return GameLevelDisplayChangeEventListenersFactory__sget_instance()
    return 0
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__m_add_1__pO(this int64, p_displayChangeEventListener int64) int64 {
    var l_displayChangeEventListener int64 = p_displayChangeEventListener
    _ = l_displayChangeEventListener
        jm_add_1__hO__xDisplayChangeEventListener(GameLevelDisplayChangeEventListenersFactory__uget_list(this), l_displayChangeEventListener)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerInterface_1__hO__xDisplayChangeEventListener(DisplayChangeEventHandler__s_getInstance_0(), l_displayChangeEventListener)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameLevelDisplayChangeEventListenersFactory__m_clear_0(this int64) int64 {
        var l_displayChangeEventHandler int64 = DisplayChangeEventHandler__s_getInstance_0()
        _ = l_displayChangeEventHandler
        if (jexc != 0) {
    return 0
    }
        var l_displayChangeEventListener int64 = 0
        _ = l_displayChangeEventListener
        {
            var l_index int64 = jm_size_0(GameLevelDisplayChangeEventListenersFactory__uget_list(this))
        _ = l_index
            var jfirst_N67390 bool = true
_ = jfirst_N67390
            for {
                jfirst_N67390 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_displayChangeEventListener = jr_aget(jgetf_objectArray(GameLevelDisplayChangeEventListenersFactory__uget_list(this)), l_index)
            if (jexc != 0) {
    break
    }
            jm_removeListener_1__hO__xDisplayChangeEventListener(l_displayChangeEventHandler, l_displayChangeEventListener)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(GameLevelDisplayChangeEventListenersFactory__uget_list(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

