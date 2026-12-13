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
// jpackage org.allbinary.game.input.mapping.event

// jclass InputMappingEventHandler extends BasicEventHandler
var InputMappingEventHandler__sinit int64 = 0
var InputMappingEventHandler__sv_gameKeyEventHandler int64 = 0
func InputMappingEventHandler__sget_gameKeyEventHandler() int64 {
    InputMappingEventHandler__clinit()
    return InputMappingEventHandler__sv_gameKeyEventHandler
    return 0
}
func InputMappingEventHandler__sset_gameKeyEventHandler(v int64) int64 {
    InputMappingEventHandler__clinit()
    InputMappingEventHandler__sv_gameKeyEventHandler = v
    return v
    return 0
}
func InputMappingEventHandler__clinit() int64 {
    if (InputMappingEventHandler__sinit != 0) {
        return 0
    }
    InputMappingEventHandler__sinit = 1
    BasicEventHandler__clinit()
    InputMappingEventHandler__sv_gameKeyEventHandler = InputMappingEventHandler__new_0()
    return 0
    return 0
}
func InputMappingEventHandler__initFields(this int64) int64 {
    return 0
    return 0
}
func InputMappingEventHandler__init_0(this int64) int64 {
    BasicEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InputMappingEventHandler__initFields(this)
    return 0
    return 0
}
func InputMappingEventHandler__new_0() int64 {
    InputMappingEventHandler__clinit()
    var this int64 = jnew(jcid_InputMappingEventHandler, jsize_InputMappingEventHandler)
    _ = this
    InputMappingEventHandler__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputMappingEventHandler__s_getInstance_0() int64 {
    InputMappingEventHandler__clinit()
        return InputMappingEventHandler__sget_gameKeyEventHandler()
    return 0
    return 0
}
func InputMappingEventHandler__m_process_2__pOO(this int64, p_eventObject int64, p_eventListenerInterface int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
    var l_eventListenerInterface int64 = p_eventListenerInterface
    _ = l_eventListenerInterface
        var l_inputMappingEventListenerInterface int64 = l_eventListenerInterface
        _ = l_inputMappingEventListenerInterface
        jm_onInputMappingEvent_1__hO__xInputMappingEvent(l_inputMappingEventListenerInterface, l_eventObject)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

