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
// jpackage org.allbinary.game.input.event

// jclass GameKeyEventHandler extends Object
// jfield GameKeyEventHandler logUtil commonStrings pressGameKeyEventHandler upGameKeyEventHandler downGameKeyEventHandler
var GameKeyEventHandler__sinit int64 = 0
var GameKeyEventHandler__sv_instance int64 = 0
func GameKeyEventHandler__sget_instance() int64 {
    GameKeyEventHandler__clinit()
    return GameKeyEventHandler__sv_instance
    return 0
}
func GameKeyEventHandler__sset_instance(v int64) int64 {
    GameKeyEventHandler__clinit()
    GameKeyEventHandler__sv_instance = v
    return v
    return 0
}
func GameKeyEventHandler__clinit() int64 {
    if (GameKeyEventHandler__sinit != 0) {
        return 0
    }
    GameKeyEventHandler__sinit = 1
    Object__clinit()
    GameKeyEventHandler__sv_instance = GameKeyEventHandler__new_0()
    return 0
    return 0
}
func GameKeyEventHandler__initFields(this int64) int64 {
    GameKeyEventHandler__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyEventHandler__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyEventHandler__uset_pressGameKeyEventHandler(this, PressGameKeyEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyEventHandler__uset_upGameKeyEventHandler(this, UpGameKeyEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameKeyEventHandler__uset_downGameKeyEventHandler(this, DownGameKeyEventHandler__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameKeyEventHandler__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameKeyEventHandler__initFields(this)
    return 0
}
func GameKeyEventHandler__new_0() int64 {
    GameKeyEventHandler__clinit()
    var this int64 = jnew(jcid_GameKeyEventHandler, jsize_GameKeyEventHandler)
    _ = this
    GameKeyEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKeyEventHandler__s_getInstance_0() int64 {
    GameKeyEventHandler__clinit()
        return GameKeyEventHandler__sget_instance()
    return 0
    return 0
}
func GameKeyEventHandler__m_removeAllListeners_0(this int64) int64 {
        jm_removeAllListeners_0(GameKeyEventHandler__uget_pressGameKeyEventHandler(this))
        if (jexc != 0) {
    return 0
    }
        jm_removeAllListeners_0(GameKeyEventHandler__uget_upGameKeyEventHandler(this))
        if (jexc != 0) {
    return 0
    }
        jm_removeAllListeners_0(GameKeyEventHandler__uget_downGameKeyEventHandler(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyEventHandler__m_addListenerForPlayer_2__pOI(this int64, p_eventListenerInterface int64, p_playerInputId int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
        jm_putF_3__hSOS(GameKeyEventHandler__uget_logUtil(this), jm_toString_0(l_eventListenerInterface), this, jgetf_ADD_LISTENER(GameKeyEventHandler__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_pressGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(jm_getInstanceForPlayer_1__hI(GameKeyEventHandler__uget_upGameKeyEventHandler(this), l_playerInputId), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(jm_getInstanceForPlayer_1__hI(GameKeyEventHandler__uget_downGameKeyEventHandler(this), l_playerInputId), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyEventHandler__m_addListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_putF_3__hSOS(GameKeyEventHandler__uget_logUtil(this), jm_toString_0(l_eventListenerInterface), this, jgetf_ADD_LISTENER(GameKeyEventHandler__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_pressGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_upGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_addListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_downGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyEventHandler__m_removeListener_1__pO(this int64, p_eventListenerInterface int64) int64 {
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        jm_putF_3__hSOS(GameKeyEventHandler__uget_logUtil(this), jm_toString_0(l_eventListenerInterface), this, jgetf_REMOVE_LISTENER(GameKeyEventHandler__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_pressGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_upGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
        jm_removeListenerSingleThreaded_1__hO__xEventListenerInterface(GameKeyEventHandler__uget_downGameKeyEventHandler(this), l_eventListenerInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

