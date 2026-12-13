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

// jclass PopupCommandFormInputProcessor extends CommandFormInputProcessor
var PopupCommandFormInputProcessor__sinit int64 = 0
func PopupCommandFormInputProcessor__clinit() int64 {
    if (PopupCommandFormInputProcessor__sinit != 0) {
        return 0
    }
    PopupCommandFormInputProcessor__sinit = 1
    CommandFormInputProcessor__clinit()
    return 0
    return 0
}
func PopupCommandFormInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func PopupCommandFormInputProcessor__init_5(this int64, p_gameKeyEventList int64, p_playerInputId int64, p_gameCanvas int64, p_form int64, p_popupMenuInputProcessor int64) int64 {
    var l_gameKeyEventList int64 = p_gameKeyEventList
    _ = l_gameKeyEventList
    var l_playerInputId int64 = p_playerInputId
    _ = l_playerInputId
    var l_gameCanvas int64 = p_gameCanvas
    _ = l_gameCanvas
    var l_form int64 = p_form
    _ = l_form
    var l_popupMenuInputProcessor int64 = p_popupMenuInputProcessor
    _ = l_popupMenuInputProcessor
        CommandFormInputProcessor__init_4(this, l_gameKeyEventList, l_playerInputId, l_gameCanvas, l_form)
        if (jexc != 0) {
    return 0
    }
        PopupCommandFormInputProcessor__initFields(this)
    return 0
    return 0
}
func PopupCommandFormInputProcessor__new_5(p_gameKeyEventList int64, p_playerInputId int64, p_gameCanvas int64, p_form int64, p_popupMenuInputProcessor int64) int64 {
    PopupCommandFormInputProcessor__clinit()
    var this int64 = jnew(jcid_PopupCommandFormInputProcessor, jsize_PopupCommandFormInputProcessor)
    _ = this
    PopupCommandFormInputProcessor__init_5(this, p_gameKeyEventList, p_playerInputId, p_gameCanvas, p_form, p_popupMenuInputProcessor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PopupCommandFormInputProcessor__m_processInput_1__pI(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        return CommandFormInputProcessor__m_processInput_1__hI(this, l_key)
    return 0
    return 0
}
func PopupCommandFormInputProcessor__m_processMotionInput_1__pO(this int64, p_motionGestureEvent int64) int64 {
    var l_motionGestureEvent int64 = p_motionGestureEvent
    _ = l_motionGestureEvent
        CommandFormInputProcessor__m_processMotionInput_1__hO__xMotionGestureEvent(this, l_motionGestureEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

