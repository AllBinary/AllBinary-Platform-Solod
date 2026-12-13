// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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

// jclass MyFontProcessor extends Object
var MyFontProcessor__sinit int64 = 0
var MyFontProcessor__sv_instance int64 = 0
func MyFontProcessor__sget_instance() int64 {
    MyFontProcessor__clinit()
    return MyFontProcessor__sv_instance
    return 0
}
func MyFontProcessor__sset_instance(v int64) int64 {
    MyFontProcessor__clinit()
    MyFontProcessor__sv_instance = v
    return v
    return 0
}
func MyFontProcessor__clinit() int64 {
    if (MyFontProcessor__sinit != 0) {
        return 0
    }
    MyFontProcessor__sinit = 1
    Object__clinit()
    MyFontProcessor__sv_instance = MyFontProcessor__new_0()
    return 0
    return 0
}
func MyFontProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func MyFontProcessor__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MyFontProcessor__initFields(this)
    return 0
}
func MyFontProcessor__new_0() int64 {
    MyFontProcessor__clinit()
    var this int64 = jnew(jcid_MyFontProcessor, jsize_MyFontProcessor)
    _ = this
    MyFontProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MyFontProcessor__s_defaultCharWidth_1__pO(p_font int64) int64 {
    MyFontProcessor__clinit()
    var l_font int64 = p_font
    _ = l_font
        return jm_charWidth_1__hC(l_font, 67)
    return 0
    return 0
}
func MyFontProcessor__s_defaultStringWidth_2__pOI(p_font int64, p_size int64) int64 {
    MyFontProcessor__clinit()
    var l_font int64 = p_font
    _ = l_font
    var l_size int64 = p_size
    _ = l_size
        return ji(MyFontProcessor__s_defaultCharWidth_1__hO__xFont(l_font) * l_size)
    return 0
    return 0
}
func MyFontProcessor__s_getInstance_0() int64 {
    MyFontProcessor__clinit()
        return MyFontProcessor__sget_instance()
    return 0
    return 0
}
func MyFontProcessor__m_process_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    return 0
    return 0
}

