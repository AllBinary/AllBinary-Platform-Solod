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
// jpackage org.allbinary.graphics.displayable.screen

// jclass ScreenRepaintProcessor extends Processor
// jfield ScreenRepaintProcessor displayable
var ScreenRepaintProcessor__sinit int64 = 0
func ScreenRepaintProcessor__clinit() int64 {
    if (ScreenRepaintProcessor__sinit != 0) {
        return 0
    }
    ScreenRepaintProcessor__sinit = 1
    Processor__clinit()
    return 0
    return 0
}
func ScreenRepaintProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func ScreenRepaintProcessor__init_1(this int64, p_displayable int64) int64 {
    var l_displayable int64 = p_displayable
    _ = l_displayable
    Processor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScreenRepaintProcessor__initFields(this)
        ScreenRepaintProcessor__uset_displayable(this, l_displayable)
    return 0
    return 0
}
func ScreenRepaintProcessor__new_1(p_displayable int64) int64 {
    ScreenRepaintProcessor__clinit()
    var this int64 = jnew(jcid_ScreenRepaintProcessor, jsize_ScreenRepaintProcessor)
    _ = this
    ScreenRepaintProcessor__init_1(this, p_displayable)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScreenRepaintProcessor__m_process_0(this int64) int64 {
        ScreenRepaintUtil__s_repaint_1__hO(ScreenRepaintProcessor__uget_displayable(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

