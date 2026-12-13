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

// jclass GameFeatureEventHandler extends BasicEventHandler
var GameFeatureEventHandler__sinit int64 = 0
var GameFeatureEventHandler__sv_gameKeyEventHandler int64 = 0
func GameFeatureEventHandler__sget_gameKeyEventHandler() int64 {
    GameFeatureEventHandler__clinit()
    return GameFeatureEventHandler__sv_gameKeyEventHandler
    return 0
}
func GameFeatureEventHandler__sset_gameKeyEventHandler(v int64) int64 {
    GameFeatureEventHandler__clinit()
    GameFeatureEventHandler__sv_gameKeyEventHandler = v
    return v
    return 0
}
func GameFeatureEventHandler__clinit() int64 {
    if (GameFeatureEventHandler__sinit != 0) {
        return 0
    }
    GameFeatureEventHandler__sinit = 1
    BasicEventHandler__clinit()
    GameFeatureEventHandler__sv_gameKeyEventHandler = GameFeatureEventHandler__new_0()
    return 0
    return 0
}
func GameFeatureEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func GameFeatureEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameFeatureEventHandler__initFields(this)
    return 0
    return 0
}
func GameFeatureEventHandler__new_0() int64 {
    GameFeatureEventHandler__clinit()
    var this int64 = jnew(jcid_GameFeatureEventHandler, jsize_GameFeatureEventHandler)
    _ = this
    GameFeatureEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameFeatureEventHandler__s_getInstance_0() int64 {
    GameFeatureEventHandler__clinit()
        return GameFeatureEventHandler__sget_gameKeyEventHandler()
    return 0
    return 0
}
func GameFeatureEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_gameFeatureListenerInterface int64 = (l_eventListenerInterface)
        _ = l_gameFeatureListenerInterface
        jm_onGameFeatureChange_1__hO__xGameFeatureEvent(l_gameFeatureListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

