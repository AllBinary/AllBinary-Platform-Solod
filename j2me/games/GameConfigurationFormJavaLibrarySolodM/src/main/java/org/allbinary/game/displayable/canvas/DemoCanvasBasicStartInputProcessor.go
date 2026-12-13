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

// jclass DemoCanvasBasicStartInputProcessor extends BasicMenuInputProcessor
var DemoCanvasBasicStartInputProcessor__sinit int64 = 0
func DemoCanvasBasicStartInputProcessor__clinit() int64 {
    if (DemoCanvasBasicStartInputProcessor__sinit != 0) {
        return 0
    }
    DemoCanvasBasicStartInputProcessor__sinit = 1
    BasicMenuInputProcessor__clinit()
    return 0
    return 0
}
func DemoCanvasBasicStartInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func DemoCanvasBasicStartInputProcessor__init_2(this int64, p_gameKeyEventList int64, p_gameCanvas int64) int64 {
    var l_gameKeyEventList int64 = p_gameKeyEventList
    _ = l_gameKeyEventList
    var l_gameCanvas int64 = p_gameCanvas
    _ = l_gameCanvas
        BasicMenuInputProcessor__init_3(this, l_gameKeyEventList, (-1), l_gameCanvas)
        if (jexc != 0) {
    return 0
    }
        DemoCanvasBasicStartInputProcessor__initFields(this)
    return 0
    return 0
}
func DemoCanvasBasicStartInputProcessor__new_2(p_gameKeyEventList int64, p_gameCanvas int64) int64 {
    DemoCanvasBasicStartInputProcessor__clinit()
    var this int64 = jnew(jcid_DemoCanvasBasicStartInputProcessor, jsize_DemoCanvasBasicStartInputProcessor)
    _ = this
    DemoCanvasBasicStartInputProcessor__init_2(this, p_gameKeyEventList, p_gameCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoCanvasBasicStartInputProcessor__m_processInputList_0(this int64) int64 {
        var l_list int64 = jm_getGameKeyEventList_0(this)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_gameKeyEvent int64 = 0
        _ = l_gameKeyEvent
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N76742 bool = true
_ = jfirst_N76742
            for {
                if (!jfirst_N76742) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N76742 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_gameKeyEvent = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(DemoCanvasBasicStartInputProcessor__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_58656f33f455, "Start GameKey: ")), jm_toString_1__hO__xGameKeyEvent(StringUtil__s_getInstance_0(), l_gameKeyEvent))), this, jgetf_PROCESS_INPUT(GameInputStrings__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_commandAction_2__hUU(jm_getCustomCommandListener_0(jm_getCanvas_0(this)), jgetf_START_COMMAND(GameCommandsFactory__s_getInstance_0()), NullCanvas__sget_NULL_CANVAS())
        if (jexc != 0) {
    return 0
    }
        return l_size
    return 0
    return 0
}
var jls_58656f33f455 int64 = 0

