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
// jpackage org.allbinary.graphics.font

// jclass FontDebugFactory extends Object
var FontDebugFactory__sinit int64 = 0
var FontDebugFactory__sv_instance int64 = 0
func FontDebugFactory__sget_instance() int64 {
    FontDebugFactory__clinit()
    return FontDebugFactory__sv_instance
    return 0
}
func FontDebugFactory__sset_instance(v int64) int64 {
    FontDebugFactory__clinit()
    FontDebugFactory__sv_instance = v
    return v
    return 0
}
func FontDebugFactory__clinit() int64 {
    if (FontDebugFactory__sinit != 0) {
        return 0
    }
    FontDebugFactory__sinit = 1
    Object__clinit()
    FontDebugFactory__sv_instance = FontDebugFactory__new_0()
    return 0
    return 0
}
func FontDebugFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func FontDebugFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FontDebugFactory__initFields(this)
    return 0
}
func FontDebugFactory__new_0() int64 {
    FontDebugFactory__clinit()
    var this int64 = jnew(jcid_FontDebugFactory, jsize_FontDebugFactory)
    _ = this
    FontDebugFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FontDebugFactory__s_getInstance_0() int64 {
    FontDebugFactory__clinit()
        return FontDebugFactory__sget_instance()
    return 0
    return 0
}
func FontDebugFactory__m_setFont_2__pOO(this int64, p_font int64, p_graphics int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_setFont_1__hO__xFont(l_graphics, l_font)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

