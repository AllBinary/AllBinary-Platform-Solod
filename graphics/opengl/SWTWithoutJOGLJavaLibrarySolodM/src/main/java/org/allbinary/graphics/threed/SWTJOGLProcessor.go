// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.graphics.threed

// jclass SWTJOGLProcessor extends Object implements Runnable
// jfield SWTJOGLProcessor glHolder
var SWTJOGLProcessor__sinit int64 = 0
var SWTJOGLProcessor__sv_instance int64 = 0
func SWTJOGLProcessor__sget_instance() int64 {
    SWTJOGLProcessor__clinit()
    return SWTJOGLProcessor__sv_instance
    return 0
}
func SWTJOGLProcessor__sset_instance(v int64) int64 {
    SWTJOGLProcessor__clinit()
    SWTJOGLProcessor__sv_instance = v
    return v
    return 0
}
func SWTJOGLProcessor__clinit() int64 {
    if (SWTJOGLProcessor__sinit != 0) {
        return 0
    }
    SWTJOGLProcessor__sinit = 1
    Object__clinit()
    SWTJOGLProcessor__sv_instance = SWTJOGLProcessor__new_0()
    return 0
    return 0
}
func SWTJOGLProcessor__initFields(this int64) int64 {
    SWTJOGLProcessor__uset_glHolder(this, SWTJOGLProcessor_1__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SWTJOGLProcessor__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SWTJOGLProcessor__initFields(this)
    return 0
}
func SWTJOGLProcessor__new_0() int64 {
    SWTJOGLProcessor__clinit()
    var this int64 = jnew(jcid_SWTJOGLProcessor, jsize_SWTJOGLProcessor)
    _ = this
    SWTJOGLProcessor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SWTJOGLProcessor__s_getInstance_0() int64 {
    SWTJOGLProcessor__clinit()
        return SWTJOGLProcessor__sget_instance()
    return 0
    return 0
}
func SWTJOGLProcessor__m_init_2__pOO(this int64, p_display int64, p_comp int64) int64 {
    var l_display int64 = p_display
    _ = l_display
    var l_comp int64 = p_comp
    _ = l_comp
    return 0
    return 0
}
func SWTJOGLProcessor__m_isHolderCreated_0(this int64) int64 {
        return jgetf_isCreated(SWTJOGLProcessor__uget_glHolder(this))
    return 0
    return 0
}
func SWTJOGLProcessor__m_setRenderer_1__pO(this int64, p_renderer int64) int64 {
    var l_renderer int64 = p_renderer
    _ = l_renderer
    return 0
    return 0
}
func SWTJOGLProcessor__m_isJOGL_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func SWTJOGLProcessor__m_createSurface_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_onSurfaceCreated_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_onSurfaceChangedForEvent_1__pO(this int64, p_event int64) int64 {
    var l_event int64 = p_event
    _ = l_event
    return 0
    return 0
}
func SWTJOGLProcessor__m_onSurfaceChanged_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_onSurfaceChangedWH_2__pII(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    return 0
    return 0
}
func SWTJOGLProcessor__m_addListener_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_addListeners_1__pO(this int64, p_midlet int64) int64 {
    var l_midlet int64 = p_midlet
    _ = l_midlet
    return 0
    return 0
}
func SWTJOGLProcessor__m_run_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_clear_0(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor__m_setCustom_3__pIID(this int64, p_width int64, p_height int64, p_ratio int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_ratio int64 = p_ratio
    _ = l_ratio
    return 0
    return 0
}
func SWTJOGLProcessor__m_setRatioProcessor_1__pO(this int64, p_ratioProcessor int64) int64 {
    var l_ratioProcessor int64 = p_ratioProcessor
    _ = l_ratioProcessor
    return 0
    return 0
}
func SWTJOGLProcessor__m_charWidth_2__pOC(this int64, p_font int64, p_ch int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_ch int64 = p_ch
    _ = l_ch
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SWTJOGLProcessor__m_charsWidth_4__pOAII(this int64, p_font int64, p_ch int64, p_offset int64, p_length int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_ch int64 = p_ch
    _ = l_ch
    var l_offset int64 = p_offset
    _ = l_offset
    var l_length int64 = p_length
    _ = l_length
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SWTJOGLProcessor__m_stringWidth_2__pOS(this int64, p_font int64, p_str int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_str int64 = p_str
    _ = l_str
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SWTJOGLProcessor__m_substringWidth_4__pOSII(this int64, p_font int64, p_str int64, p_offset int64, p_len int64) int64 {
    var l_font int64 = p_font
    _ = l_font
    var l_str int64 = p_str
    _ = l_str
    var l_offset int64 = p_offset
    _ = l_offset
    var l_len int64 = p_len
    _ = l_len
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

// jclass SWTJOGLProcessor_1 extends GLHolder
// jfield SWTJOGLProcessor_1 jouter
// jouter SWTJOGLProcessor_1 SWTJOGLProcessor
func SWTJOGLProcessor_1__clinit() int64 {
    return 0
    return 0
}
func SWTJOGLProcessor_1__initFields(this int64) int64 {
    return 0
    return 0
}
func SWTJOGLProcessor_1__new_1(p_jouter int64) int64 {
    var this int64 = jnew(jcid_SWTJOGLProcessor_1, jsize_SWTJOGLProcessor_1)
    _ = this
    SWTJOGLProcessor_1__uset_jouter(this, p_jouter)
    GLHolder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SWTJOGLProcessor_1__initFields(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SWTJOGLProcessor_1__m_run_1__pO(this int64, p_renderer int64) int64 {
    var l_renderer int64 = p_renderer
    _ = l_renderer
    return 0
    return 0
}

