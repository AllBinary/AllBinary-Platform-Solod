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

// jclass GameInitializedEventHandler extends BasicEventHandler
var GameInitializedEventHandler__sinit int64 = 0
var GameInitializedEventHandler__sv_gameKeyEventHandler int64 = 0
func GameInitializedEventHandler__sget_gameKeyEventHandler() int64 {
    GameInitializedEventHandler__clinit()
    return GameInitializedEventHandler__sv_gameKeyEventHandler
    return 0
}
func GameInitializedEventHandler__sset_gameKeyEventHandler(v int64) int64 {
    GameInitializedEventHandler__clinit()
    GameInitializedEventHandler__sv_gameKeyEventHandler = v
    return v
    return 0
}
func GameInitializedEventHandler__clinit() int64 {
    if (GameInitializedEventHandler__sinit != 0) {
        return 0
    }
    GameInitializedEventHandler__sinit = 1
    BasicEventHandler__clinit()
    GameInitializedEventHandler__sv_gameKeyEventHandler = GameInitializedEventHandler__new_0()
    return 0
    return 0
}
func GameInitializedEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func GameInitializedEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameInitializedEventHandler__initFields(this)
    return 0
    return 0
}
func GameInitializedEventHandler__new_0() int64 {
    GameInitializedEventHandler__clinit()
    var this int64 = jnew(jcid_GameInitializedEventHandler, jsize_GameInitializedEventHandler)
    _ = this
    GameInitializedEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInitializedEventHandler__s_getInstance_0() int64 {
    GameInitializedEventHandler__clinit()
        return GameInitializedEventHandler__sget_gameKeyEventHandler()
    return 0
    return 0
}
func GameInitializedEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_gameInitializedListenerInterface int64 = (l_eventListenerInterface)
        _ = l_gameInitializedListenerInterface
        jm_onGameInitialized_1__hO__xGameInitializedEvent(l_gameInitializedListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

